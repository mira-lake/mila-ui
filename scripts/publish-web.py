#!/usr/bin/env python3
"""Build and publish the real MyGo component gallery to an existing Pages account."""
import argparse
import base64
from contextlib import contextmanager, nullcontext
from datetime import datetime, timezone
import fcntl
import hashlib
import http.client
import json
import mimetypes
import os
import shutil
from pathlib import Path
import ssl
import subprocess
import time
import urllib.error
import urllib.request
import uuid
import sys
import tempfile
from typing import NamedTuple
sys.dont_write_bytecode = True
from build_job import active_job, run_owned
from wasm_build import (
    build_wasm,
    check_wasm_module_paths,
    compress_brotli,
    compress_gzip,
    validate_goflags,
    wasm_build_env,
)

ROOT = Path(__file__).resolve().parents[1]
PAGE_ASSET_LIMIT = 25 * 1024 * 1024
UPLOAD_BATCH_BYTES = 8 * 1024 * 1024
UPLOAD_RETRY_DELAYS = (1, 2, 4)


class PagesHTTPError(RuntimeError):
    def __init__(self, status, codes):
        super().__init__(f'Cloudflare HTTP {status}, codes={codes}')
        self.status = status


def next_build_number(output_root):
    """Reserve a persistent build number, including build-only/failed attempts."""
    output_root.mkdir(parents=True, exist_ok=True)
    with (output_root/'build-counter.json').open('a+') as counter:
        fcntl.flock(counter, fcntl.LOCK_EX)
        counter.seek(0)
        # Published, local and failed builds all reserve their record directory.
        # Reserve before changing the counter so an interrupted rewrite remains recoverable.
        last = max((int(p.name[6:]) for p in output_root.glob('build-*')
                    if p.name[6:].isascii() and p.name[6:].isdigit()), default=0)
        try:
            saved = json.load(counter)
        except ValueError:
            saved = None
        if isinstance(saved, dict) and type(saved.get('last_build')) is int:
            last = max(last, saved['last_build'])
        number = last + 1
        (output_root/f'build-{number}').mkdir()
        counter.seek(0)
        counter.truncate()
        json.dump({'last_build': number}, counter)
        counter.write('\n')
        counter.flush()
        os.fsync(counter.fileno())
    return number


def api(path, token, method='GET', payload=None, content_type=None, timeout=60):
    if isinstance(payload, (dict, list)):
        payload = json.dumps(payload).encode()
        content_type = 'application/json'
    headers = {'Authorization': 'Bearer ' + token, 'User-Agent': 'MilaUI-Publisher/1.0'}
    if content_type:
        headers['Content-Type'] = content_type
    request = urllib.request.Request('https://api.cloudflare.com/client/v4' + path, data=payload, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            data = json.load(response)
    except urllib.error.HTTPError as error:
        try:
            codes = [x.get('code') for x in json.loads(error.read()).get('errors', [])]
        except (ValueError, AttributeError, OSError, http.client.IncompleteRead):
            codes = []
        raise PagesHTTPError(error.code, codes) from None
    if not data.get('success'):
        raise RuntimeError('Cloudflare did not accept the request')
    return data.get('result')


def confirms_version(url, expected):
    """Confirm an immutable deployment or latest alias against this artifact."""
    request = urllib.request.Request(url.rstrip('/')+'/version.json?check='+expected['version'],
                                     headers={'Cache-Control': 'no-cache', 'User-Agent': 'MilaUI-Publisher/1.0'})
    with urllib.request.urlopen(request, timeout=15) as response:
        served = json.load(response)
    return all(served.get(key) == expected[key]
               for key in ('version', 'commit', 'working_tree_dirty', 'wasm_sha256'))


def copy_typeface_assets(public, source_root=ROOT):
    """Package full, licensed host fonts separately from the Wasm module."""
    source = source_root / 'internal/galleryfont'
    faces = json.loads((source / 'manifest.json').read_text())
    for face in faces:
        data = (source / 'assets' / face['file']).read_bytes()
        digest = hashlib.sha256(data).hexdigest()
        if digest != face['sha256']:
            raise RuntimeError('Font checksum mismatch: ' + face['file'])
        filename = Path(face['file']).stem + '.' + digest[:12] + '.woff2'
        face['asset'] = 'assets/' + filename
        (public / face['asset']).write_bytes(data)
    (public / 'fonts.json').write_text(json.dumps(faces, indent=2) + '\n')
    shutil.copytree(source_root / 'licenses/interface-fonts', public / 'font-licenses')
    script = 'window.milaFontFaces=' + json.dumps(faces) + ';\n'
    script += (source_root / 'scripts/web-typeface.js').read_text()
    filename = 'typeface.' + hashlib.sha256(script.encode()).hexdigest()[:12] + '.js'
    (public / 'assets' / filename).write_text(script)
    return filename


def source_revision():
    commit = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    changes = subprocess.check_output(['git', 'status', '--porcelain', '--untracked-files=all',
                                       '--ignore-submodules=none'], cwd=ROOT)
    return commit, bool(changes.strip())


def verify_main_source(expected=None):
    commit, dirty = source_revision()
    if dirty:
        raise RuntimeError('Shared publication requires a clean checkout, including untracked files.')
    if expected is not None and commit != expected:
        raise RuntimeError('The source revision changed during the build. Start again from the new main.')
    ref = 'refs/heads/main'
    remote = subprocess.check_output(['git', 'ls-remote', '--exit-code', 'origin', ref],
                                     cwd=ROOT, text=True).splitlines()
    if remote != [commit + '\t' + ref]:
        raise RuntimeError('Shared publication requires HEAD to match the live origin/main.')
    return commit


@contextmanager
def main_build(project):
    # Coordinate shared publishes across worktrees and output directories on this host.
    locks = Path(os.environ.get('XDG_CACHE_HOME') or Path.home()/'.cache')/'mila-ui/publish-locks'
    locks.mkdir(parents=True, exist_ok=True)
    lock_name = hashlib.sha256(project.encode()).hexdigest() + '.lock'
    with (locks/lock_name).open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        commit = verify_main_source()
        # Build the committed tree, including when the caller has ignored local inputs.
        with tempfile.TemporaryDirectory(prefix='main-source-') as directory:
            source = Path(directory)
            subprocess.run(['git', 'clone', '--quiet', '--local', '--no-checkout', '--', str(ROOT), str(source)], check=True)
            subprocess.run(['git', 'checkout', '--quiet', '--detach', commit], cwd=source, check=True)
            yield source, commit, False


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--build-only', action='store_true', help='build without publishing')
    mode.add_argument('--publish-main', action='store_true', help='publish the live origin/main to the shared Gallery')
    parser.add_argument('--config', type=Path, help='optional local configuration; required for publishing')
    parser.add_argument('--output', type=Path, help='preview records/output directory')
    parser.add_argument('--wasm-mode', choices=('selective', 'default'), default='selective',
                        help='Wasm compilation inlining mode (default: selective)')
    parser.add_argument('--write-brotli', action='store_true',
                        help='write pre-compressed .wasm.br sidecar assets when Brotli is available')
    args = parser.parse_args()
    config_path = args.config or Path.home()/'.config/mila-ui-preview.json'
    config = {}
    if args.config is not None or config_path.is_file():
        try:
            config = json.loads(config_path.read_text())
        except (OSError, ValueError) as error:
            parser.error(f'cannot read preview configuration: {error}')
        if not isinstance(config, dict):
            parser.error('preview configuration must be a JSON object')
    if args.output is not None:
        config['output'] = str(args.output)
    if args.build_only:
        config.setdefault('output', str(Path.home()/'.cache/mila-ui/web-preview'))
    else:
        missing = [key for key in ('output', 'credentials', 'project') if not config.get(key)]
        if missing:
            parser.error('publishing requires configuration keys: '+', '.join(missing)
                         +'; use --build-only for a local preview without credentials')
        if not args.publish_main and (config.get('branch') or 'main') == 'main':
            parser.error('configure a named preview branch or use --publish-main for the shared Gallery')
    if args.publish_main:
        source_context = main_build(config['project'])
    else:
        commit, dirty = source_revision()
        source_context = nullcontext((ROOT, commit, dirty))
    with source_context as (source, commit, dirty):
        build_and_publish(
            config,
            args.build_only,
            args.publish_main,
            source,
            commit,
            dirty,
            wasm_mode=args.wasm_mode,
            write_brotli=args.write_brotli,
        )


def pages_destination(config, publish_main):
    settings = {}
    for line in Path(config['credentials']).read_text().splitlines():
        if '=' in line and not line.lstrip().startswith('#'):
            key, value = line.split('=', 1)
            settings[key.strip()] = value.strip().strip('\"\'')
    account, token = settings['CLOUDFLARE_ACCOUNT_ID'], settings['CLOUDFLARE_API_TOKEN']
    project = config['project']
    base = f'/accounts/{account}/pages/projects'
    target = base + '/' + project
    try:
        existing = api(target, token)
    except PagesHTTPError as error:
        if error.status != 404:
            raise
        api(base, token, 'POST', {'name': project, 'production_branch': 'main'})
        existing = api(target, token)
    production = existing['production_branch']
    branch = production if publish_main else config['branch']
    if not publish_main and branch == production:
        raise RuntimeError('This is the Pages production branch. Use --publish-main for the shared Gallery.')
    return target, token, production, branch


def build_and_publish(config, build_only, publish_main, source, commit, dirty, *,
                      wasm_mode='selective', write_brotli=False):
    destination = None if build_only else pages_destination(config, publish_main)
    public, record, info = _stage_public_site(
        config, build_only, source, commit, dirty,
        wasm_mode=wasm_mode, write_brotli=write_brotli,
    )
    if build_only:
        print(public)
        return
    _upload_and_deploy(config, publish_main, destination, public, record, info)


def write_wasm_assets(assets, compressed, single_suffix='gz'):
    """Split one compressed stream into the fewest equally sized immutable assets."""
    count = (len(compressed) + PAGE_ASSET_LIMIT - 1) // PAGE_ASSET_LIMIT
    size = (len(compressed) + count - 1) // count
    suffix = single_suffix if count == 1 else 'part'
    paths = []
    for offset in range(0, len(compressed), size):
        chunk = compressed[offset:offset+size]
        name = 'app.' + hashlib.sha256(chunk).hexdigest()[:12] + '.wasm.' + suffix
        (assets/name).write_bytes(chunk)
        paths.append('assets/' + name)
    return paths


def _stage_public_site(config, build_only, source, commit, dirty, *,
                       wasm_mode='selective', write_brotli=False):
    env = dict(os.environ, GOWORK=str(source.resolve()/'go.work'))
    if config.get('go_binary'):
        env['PATH'] = str(Path(config['go_binary']).parent) + os.pathsep + env.get('PATH', '')
    # Build the selected checkout, including when invoked from a Go workspace.
    validate_goflags(env)
    # Use the same source and checksum check as the repository build.
    subprocess.run(['python3', str(source/'scripts/check-sdk.py')], cwd=source, env=env, check=True)
    # Validate the same embedded messages used by direct Go/Wasm compilation,
    # before consuming a build number or uploading anything.
    subprocess.run(['python3', str(source/'scripts/check-locales.py')], cwd=source, env=env, check=True)
    now = datetime.now(timezone.utc)
    build_number = next_build_number(Path(config['output']))
    version = 'build-' + str(build_number)
    record = Path(config['output']) / version
    # Published payloads are disposable; only explicit build-only output persists.
    output = record if build_only else Path(tempfile.mkdtemp(prefix='preview-', dir=os.environ.get('TMPDIR')))
    public = output / 'public'
    assets = public / 'assets'
    assets.mkdir(parents=True)
    print('Building component preview', version, flush=True)
    build_env = wasm_build_env(env, cwd=source)
    wasm = build_wasm(
        './cmd/gallery',
        output/'app.wasm',
        cwd=source,
        env=env,
        mode=wasm_mode,
        runner=subprocess.run,
    )
    gzip6 = compress_gzip(wasm, level=6)
    compressed = compress_gzip(wasm, level=9)
    brotli_data = compress_brotli(wasm) if write_brotli else None
    wasm_paths = write_wasm_assets(assets, compressed)
    brotli_paths = None
    if write_brotli and brotli_data is not None:
        brotli_paths = write_wasm_assets(assets, brotli_data, single_suffix='br')
    goroot = Path(subprocess.check_output(['go', 'env', 'GOROOT'], cwd=source, env=build_env, text=True).strip())
    runtime = (goroot/'lib/wasm/wasm_exec.js').read_bytes()
    runtime_name = 'wasm_exec.' + hashlib.sha256(runtime).hexdigest()[:12] + '.js'
    (assets/runtime_name).write_bytes(runtime)
    typeface_name = copy_typeface_assets(public, source)
    html = r'''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Mila UI · VERSION</title><style>
:root{color-scheme:light dark;--bg:#f7f5f2;--card:#ffffff;--border:#e5e1d8;--ink:#1c1b19;--muted:#6e6a62;--track:#ebe7df;--accent:#2563eb}
@media (prefers-color-scheme:dark){:root{--bg:#141416;--card:#1b1b1f;--border:#2b2b31;--ink:#ececef;--muted:#9898a2;--track:#27272d;--accent:#60a5fa}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--ink);font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",system-ui,sans-serif}
#loading{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;padding:24px;background:var(--bg);transition:opacity .18s ease}
.loader-card{width:min(360px,calc(100vw - 40px));padding:22px 24px;border-radius:14px;background:var(--card);border:1px solid var(--border);box-shadow:0 8px 30px rgba(0,0,0,.06)}
.loader-head{display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:14px}
.loader-title{font-size:15px;font-weight:600;letter-spacing:-.01em}
.loader-ver{font:12px/1.2 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;color:var(--muted)}
.loader-track{height:4px;border-radius:999px;background:var(--track);overflow:hidden}
.loader-fill{height:100%;width:0%;border-radius:999px;background:var(--accent);transition:width .12s linear}
.loader-meta{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:10px;font-size:12px;color:var(--muted)}
#loading-metric{font-variant-numeric:tabular-nums;white-space:nowrap}
#typeface-status{margin-top:8px;font-size:12px;color:var(--muted);opacity:.85}
#error{padding:24px;white-space:pre-wrap;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
</style><body><div id="loading" role="status" aria-live="polite"><div class="loader-card"><div class="loader-head"><span class="loader-title">Mila UI</span><span class="loader-ver">VERSION</span></div><div class="loader-track"><div id="progress-fill" class="loader-fill"></div></div><div class="loader-meta"><span id="loading-stage">Downloading component gallery…</span><span id="loading-metric">0.0 / WASM_MB MB</span></div><div id="typeface-status">Fonts: checking local system…</div></div></div><script src="assets/RUNTIME"></script><script src="assets/TYPEFACE"></script><script>
(async () => {
  window.milaPreview = PREVIEW_CONFIG;
  const langParam = new URLSearchParams(location.search).get('lang');
  const navLang = typeof navigator !== 'undefined' && typeof navigator.language === 'string' ? navigator.language : '';
  const isZh = (langParam || navLang).toLowerCase().startsWith('zh');
  if (document.documentElement) document.documentElement.lang = isZh ? 'zh-CN' : 'en';
  const copy = isZh ? {
    downloading: '正在下载组件展厅…',
    compiling: '正在编译组件模块…',
    starting: '正在启动渲染引擎…',
    entering: '正在进入组件展厅…',
    loadFailed: '组件载入失败：',
    earlyExit: '渲染引擎在展厅就绪前退出。',
    errorHeader: '组件展厅暂时未能载入，请刷新重试。\n',
  } : {
    downloading: 'Downloading component gallery…',
    compiling: 'Compiling WebAssembly module…',
    starting: 'Starting rendering engine…',
    entering: 'Opening component gallery…',
    loadFailed: 'Failed to load gallery asset: ',
    earlyExit: 'Rendering engine exited before the gallery became ready.',
    errorHeader: 'The component gallery could not load. Please refresh and try again.\n',
  };
  const storedBytes = WASM_BYTES;
  const fillEl = document.getElementById('progress-fill');
  const stageEl = document.getElementById('loading-stage');
  const metricEl = document.getElementById('loading-metric');
  if (stageEl) stageEl.textContent = copy.downloading;
  const formatMB = bytes => (bytes / 1048576).toFixed(1);
  const setProgress = (stage, pct, metric) => {
    if (stageEl && stageEl.textContent !== stage) stageEl.textContent = stage;
    const width = pct === null ? '35%' : pct.toFixed(0) + '%';
    if (fillEl && fillEl.style.width !== width) fillEl.style.width = width;
    if (metricEl && metric !== undefined && metricEl.textContent !== metric) metricEl.textContent = metric;
  };
  const cleanupLoading = () => {
    const el = document.getElementById('loading');
    if (el && typeof el.remove === 'function') el.remove();
  };
  let observer, ready = false, observing = true;
  const stopWatching = () => {
    if (!observing) return;
    observing = false;
    observer?.disconnect();
    delete window.milaBootReady;
  };
  const checkReady = () => {
    if (!observing) return;
    const win = document.querySelector('.mygo-window');
    if (!win || win.style.display === 'none') return;
    ready = true;
    stopWatching();
    if (typeof requestAnimationFrame === 'function') requestAnimationFrame(cleanupLoading);
    else cleanupLoading();
  };
  window.milaBootReady = checkReady;
  const wasmPaths = WASM_PATHS;
  async function downloadWasm() {
    const abort = new AbortController();
    let next = 0;
    async function fetchPart() {
      const response = await fetch(wasmPaths[next++], {signal: abort.signal});
      if (!response.ok || !response.body) throw new Error(copy.loadFailed + response.status);
      return response.body;
    }
    const first = await fetchPart();
    if (wasmPaths.length === 1) return first;

    // Keep a single gzip decoder and respect backpressure across asset boundaries.
    let reader = first.getReader();
    return new ReadableStream({
      async pull(controller) {
        for (;;) {
          const {done, value} = await reader.read();
          if (!done) return controller.enqueue(value);
          reader.releaseLock();
          if (next === wasmPaths.length) return controller.close();
          reader = (await fetchPart()).getReader();
        }
      },
      cancel() { abort.abort(); },
    });
  }
  async function instantiateGallery(imports) {
    let streamBody = await downloadWasm();
    if (streamBody && typeof TransformStream === 'function' && typeof streamBody.pipeThrough === 'function') {
      let loaded = 0;
      setProgress(copy.downloading, storedBytes > 0 ? 0 : null,
                  storedBytes > 0 ? '0.0 / ' + formatMB(storedBytes) + ' MB' : '0.0 MB');
      streamBody = streamBody.pipeThrough(new TransformStream({
        transform(chunk, controller) {
          loaded += chunk.byteLength;
          const pct = storedBytes > 0 && loaded <= storedBytes ? Math.min(99, Math.round(loaded / storedBytes * 100)) : null;
          const metric = pct === null ? `${formatMB(loaded)} MB` : `${formatMB(loaded)} / ${formatMB(storedBytes)} MB · ${pct}%`;
          setProgress(copy.downloading, pct, metric);
          controller.enqueue(chunk);
        },
        flush() {
          const complete = storedBytes > 0 && loaded === storedBytes;
          setProgress(copy.compiling, complete ? 100 : null,
                      formatMB(loaded) + (complete ? ' MB · 100%' : ' MB'));
        },
      }));
    }
    // Decode the stored gzip stream independently of HTTP transport compression.
    const source = new Response(streamBody.pipeThrough(new DecompressionStream('gzip')),
                                {headers: {'Content-Type': 'application/wasm'}});
    const compiled = await WebAssembly.instantiateStreaming(source, imports);
    setProgress(copy.starting, 100);
    return compiled;
  }
  try {
    if (typeof MutationObserver === 'function') {
      observer = new MutationObserver(checkReady);
      observer.observe(document.body, {childList: true, subtree: true, attributes: true, attributeFilter: ['style']});
    }
    const go = new Go();
    const [app] = await Promise.all([
      instantiateGallery(go.importObject),
      window.prepareMilaTypeface?.(),
    ]);
    setProgress(copy.entering, 100);
    await go.run(app.instance);
    checkReady();
    if (!ready) throw new Error(copy.earlyExit);
  } catch (error) {
    stopWatching();
    const message = document.createElement('div');
    message.id = 'error';
    message.textContent = copy.errorHeader + error;
    document.body.replaceChildren(message);
  }
})();
</script></body></html>'''.replace('VERSION', version).replace('RUNTIME', runtime_name).replace('TYPEFACE', typeface_name).replace('WASM_BYTES', str(len(compressed))).replace('WASM_MB', f'{len(compressed)/1048576:.1f}').replace('WASM_PATHS', json.dumps(wasm_paths))
    boot_config = json.dumps({'version': version, 'commit': commit}).replace('<', r'\u003c')
    html = html.replace('PREVIEW_CONFIG', boot_config)
    (public/'index.html').write_text(html)
    info = {
        'version': version,
        'build_number': build_number,
        'commit': commit,
        'built_at': now.isoformat(),
        'scope': 'components-only',
        'wasm_sha256': hashlib.sha256(wasm).hexdigest(),
        'wasm_bytes': len(wasm),
        'wasm_gzip6_bytes': len(gzip6),
        'wasm_brotli_bytes': len(brotli_data) if brotli_data is not None else None,
        'wasm_build_mode': wasm_mode,
        'download_bytes': len(compressed),
        'working_tree_dirty': dirty,
        'interface_font': 'geist-noto-sc',
    }
    if brotli_paths is not None:
        info['wasm_brotli_paths'] = brotli_paths
    (public/'version.json').write_text(json.dumps(info, indent=2)+'\n')
    if not build_only:
        (record/'version.json').write_text(json.dumps(info, indent=2)+'\n')
    (public/'_headers').write_text('/\n  Cache-Control: no-cache\n/index.html\n  Cache-Control: no-cache\n/version.json\n  Cache-Control: no-store\n/assets/*\n  Cache-Control: public, max-age=31536000, immutable\n')
    (record/'README.md').write_text('Mila UI preview '+version+'. Source and version metadata are persistent. Published payload/compiler scratch are reclaimed by the owning build job; deployment.json retains the immutable URL and hashes. Explicit --build-only output is retained as a requested local artifact.\n')
    brotli_note = f'; {len(brotli_data)} brotli bytes' if brotli_data is not None else ''
    print('Built:', len(wasm), 'Wasm bytes;', len(gzip6), 'gzip-6 bytes;', len(compressed), 'download bytes' + brotli_note, flush=True)
    return public, record, info


class PageAsset(NamedTuple):
    path: Path
    mime: str
    size: int


def page_assets(public):
    assets, manifest = {}, {}
    for file in sorted(public.rglob('*')):
        if not file.is_file() or file.name == '_headers':
            continue
        size = file.stat().st_size
        if size > PAGE_ASSET_LIMIT:
            raise RuntimeError('Pages asset exceeds 25 MiB: '+file.name)
        with file.open('rb') as content:
            digest = hashlib.blake2b(digest_size=16)
            for chunk in iter(lambda: content.read(1024*1024), b''):
                digest.update(chunk)
        digest.update(file.suffix.encode())
        key = digest.hexdigest()
        manifest['/'+file.relative_to(public).as_posix()] = key
        if file.suffix == '.gz':
            mime = 'application/gzip'
        elif file.suffix == '.br':
            mime = 'application/octet-stream'
        else:
            mime = mimetypes.guess_type(file.name)[0]
        assets.setdefault(key, PageAsset(file, mime or 'application/octet-stream', size))
    return assets, manifest


def asset_payload(key, asset, value):
    return {'key': key, 'value': value, 'metadata': {'contentType': asset.mime}, 'base64': True}


def upload_batches(assets, missing):
    batch, size = [], 2  # JSON array brackets.
    for key, asset in assets.items():
        if key not in missing:
            continue
        # json.dumps uses ", " between items and base64 needs no JSON escaping.
        item_bytes = len(json.dumps(asset_payload(key, asset, '')).encode()) + 4*((asset.size+2)//3)
        if batch and size + 2 + item_bytes > UPLOAD_BATCH_BYTES:
            yield batch
            batch, size = [], 2
        size += item_bytes + (2 if batch else 0)
        batch.append(key)
    if batch:
        yield batch


def missing_assets(jwt, hashes):
    return set(api('/pages/assets/check-missing', jwt, 'POST', {'hashes': hashes}))


def is_transient_pages_error(error):
    if isinstance(error, PagesHTTPError):
        return error.status in (408, 429) or 500 <= error.status < 600
    if isinstance(error, urllib.error.URLError):
        return not isinstance(error.reason, ssl.SSLCertVerificationError)
    if isinstance(error, ssl.SSLCertVerificationError):
        return False
    return isinstance(error, (ConnectionError, TimeoutError, http.client.IncompleteRead, ssl.SSLError))


def upload_batch(jwt, batch, assets):
    retry_count = len(UPLOAD_RETRY_DELAYS)
    for attempt in range(retry_count + 1):
        if attempt:
            time.sleep(UPLOAD_RETRY_DELAYS[attempt - 1])
            # An ambiguous upload must be reconciled before sending more bytes.
            try:
                missing = missing_assets(jwt, batch)
            except (RuntimeError, OSError, http.client.IncompleteRead) as error:
                if attempt == retry_count or not is_transient_pages_error(error):
                    raise
                continue
            batch = [key for key in batch if key in missing]
            if not batch:
                return
        try:
            payload = [asset_payload(key, assets[key], base64.b64encode(assets[key].path.read_bytes()).decode('ascii'))
                       for key in batch]
        except OSError as error:
            raise RuntimeError(f'Cannot read Pages asset: {error}') from error
        try:
            api('/pages/assets/upload', jwt, 'POST', payload, timeout=180)
            return
        except (RuntimeError, OSError, http.client.IncompleteRead) as error:
            if not is_transient_pages_error(error):
                raise
            del payload
            if attempt == retry_count:
                if missing_assets(jwt, batch):
                    raise
                return


def _upload_and_deploy(config, publish_main, destination, public, record, info):
    target, token, production, branch = destination
    commit, version, dirty = info["commit"], info["version"], info["working_tree_dirty"]
    project = config['project']
    jwt = api(target+'/upload-token', token)['jwt']
    assets, manifest = page_assets(public)
    hashes = sorted(assets)
    missing = missing_assets(jwt, hashes)
    for batch in upload_batches(assets, missing):
        upload_batch(jwt, batch, assets)
    api('/pages/assets/upsert-hashes', jwt, 'POST', {'hashes': hashes})
    boundary = 'mila-'+uuid.uuid4().hex
    fields = {'manifest': json.dumps(manifest), 'branch': branch, 'commit_hash': commit, 'commit_message': 'Component preview '+version, 'commit_dirty': str(dirty).lower()}
    parts = [(f'--{boundary}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{value}\r\n').encode() for name, value in fields.items()]
    parts.append((f'--{boundary}\r\nContent-Disposition: form-data; name="_headers"; filename="_headers"\r\nContent-Type: application/octet-stream\r\n\r\n').encode()+(public/'_headers').read_bytes()+b'\r\n')
    parts.append(f'--{boundary}--\r\n'.encode())
    # Project settings and the live main can both change while assets are uploading.
    if api(target, token)['production_branch'] != production:
        raise RuntimeError('The Pages production branch changed during publication. Check the target and retry.')
    if publish_main:
        verify_main_source(commit)
    deployment = api(target+'/deployments', token, 'POST', b''.join(parts), 'multipart/form-data; boundary='+boundary)
    deployment_path = target+'/deployments/'+deployment['id']
    status = None
    for attempt in range(15):
        if attempt:
            time.sleep(1)
        try:
            deployment = api(deployment_path, token)
        except (RuntimeError, OSError, http.client.IncompleteRead) as error:
            if attempt == 14 or not is_transient_pages_error(error):
                raise
            continue
        status = deployment.get('latest_stage', {}).get('status')
        if status in ('success', 'failure', 'canceled'):
            break
    if status != 'success':
        raise RuntimeError('Deployment did not reach success; inspect before retrying')
    if publish_main:
        public_url = config.get('main_url') or (config.get('public_url') if config.get('branch', production) == production else None)
        public_url = public_url or f'https://{project}.pages.dev/'
    else:
        aliases = deployment.get('aliases') or []
        public_url = config.get('public_url') or next(iter(aliases), f'https://{branch}.{project}.pages.dev/')
    public_url = public_url.rstrip('/') + '/'
    info.update(project=project, branch=branch, deployment_id=deployment['id'], deployment_url=deployment['url'], url=public_url, files={str(p.relative_to(public)): hashlib.sha256(p.read_bytes()).hexdigest() for p in public.rglob('*') if p.is_file()})
    receipt = json.dumps(info, indent=2)+'\n'
    (record/'deployment.json').write_text(receipt)
    verified = False
    for _ in range(15):
        try:
            verified = (confirms_version(info['deployment_url'], info)
                        and confirms_version(info['url'], info))
            if verified:
                break
        except (urllib.error.URLError, OSError, http.client.HTTPException, ValueError):
            pass
        time.sleep(1)
    if not verified:
        raise RuntimeError(f'Published, but public version is not yet confirmed; inspect {record/"deployment.json"} before publishing again')
    output = Path(config['output'])
    with tempfile.NamedTemporaryFile(mode='w', encoding='utf-8', dir=output,
                                     prefix='.latest-', delete=False) as stream:
        pending = Path(stream.name)
        try:
            stream.write(receipt)
            stream.close()
            pending.replace(output/'latest.json')
        finally:
            pending.unlink(missing_ok=True)
    print('Latest:', info['url'], flush=True)
    print('Review:', info['deployment_url'], flush=True)
    print('Version:', version, flush=True)


if __name__ == '__main__':
    if active_job():
        try:
            main()
        except RuntimeError as error:
            sys.exit(str(error))
    else:
        try:
            raise SystemExit(run_owned([sys.executable, str(Path(__file__).resolve()), *sys.argv[1:]]))
        except KeyboardInterrupt:
            raise SystemExit(130)
