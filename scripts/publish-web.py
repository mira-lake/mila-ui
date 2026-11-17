#!/usr/bin/env python3
"""Build and publish the real MyGo component gallery to an existing Pages account."""
import argparse
import base64
from datetime import datetime, timezone
import fcntl
import gzip
import hashlib
import json
import mimetypes
import os
import shutil
from pathlib import Path
import subprocess
import time
import urllib.error
import urllib.request
import uuid
import sys
import tempfile
sys.dont_write_bytecode = True
from build_job import active_job, run_owned

ROOT = Path(__file__).resolve().parents[1]


def next_build_number(output_root):
    """Reserve a persistent build number, including build-only/failed attempts."""
    output_root.mkdir(parents=True, exist_ok=True)
    with (output_root/'build-counter.json').open('a+') as counter:
        fcntl.flock(counter, fcntl.LOCK_EX)
        counter.seek(0)
        previous = counter.read()
        last = json.loads(previous)['last_build'] if previous else len(list(output_root.glob('*/public/version.json')))
        number = last + 1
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
        except (ValueError, AttributeError):
            codes = []
        raise RuntimeError(f'Cloudflare HTTP {error.code}, codes={codes}') from None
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


def copy_typeface_assets(public):
    """Package full, licensed host fonts separately from the Wasm module."""
    source = ROOT / 'internal/galleryfont'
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
    shutil.copytree(ROOT / 'licenses/interface-fonts', public / 'font-licenses')
    script = 'window.milaFontFaces=' + json.dumps(faces) + ';\n'
    script += (ROOT / 'scripts/web-typeface.js').read_text()
    filename = 'typeface.' + hashlib.sha256(script.encode()).hexdigest()[:12] + '.js'
    (public / 'assets' / filename).write_text(script)
    return filename


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--font-trial', action='store_true', help='include optional Geist/Noto host fonts and a system-font comparison')
    parser.add_argument('--build-only', action='store_true', help='build without publishing')
    parser.add_argument('--config', type=Path, help='optional local configuration; required for publishing')
    parser.add_argument('--output', type=Path, help='preview records/output directory')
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
    env = dict(os.environ)
    if config.get('go_binary'):
        env['PATH'] = str(Path(config['go_binary']).parent) + os.pathsep + env.get('PATH', '')
    # Validate the same embedded messages used by direct Go/Wasm compilation,
    # before consuming a build number or uploading anything.
    subprocess.run(['python3', str(ROOT/'scripts/check-locales.py')], cwd=ROOT, env=env, check=True)
    commit = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    dirty = bool(subprocess.check_output(['git', 'status', '--porcelain'], cwd=ROOT).strip())
    now = datetime.now(timezone.utc)
    build_number = next_build_number(Path(config['output']))
    version = 'build-' + str(build_number)
    record = Path(config['output']) / version
    record.mkdir()
    # Published payloads are disposable; only explicit build-only output persists.
    output = record if args.build_only else Path(tempfile.mkdtemp(prefix="preview-", dir=os.environ["TMPDIR"]))
    public = output / 'public'
    assets = public / 'assets'
    assets.mkdir(parents=True)
    print('Building component preview', version, flush=True)
    build_env = dict(env, GOOS='js', GOARCH='wasm')
    subprocess.run(['python3', str(ROOT/'enhancements/mygo-v0.8.3/build.py'), 'build', '-trimpath', '-tags=mygo_noinspector', '-ldflags=-s -w -X main.previewVersion='+version+' -X main.previewCommit='+commit, '-o', str(output/'app.wasm'), './cmd/gallery'], cwd=ROOT, env=build_env, check=True)
    wasm = (output/'app.wasm').read_bytes()
    compressed = gzip.compress(wasm, compresslevel=6, mtime=0)
    wasm_name = 'app.' + hashlib.sha256(wasm).hexdigest()[:12] + '.wasm.gz'
    (assets/wasm_name).write_bytes(compressed)
    goroot = Path(subprocess.check_output(['go', 'env', 'GOROOT'], cwd=ROOT, env=env, text=True).strip())
    runtime = (goroot/'lib/wasm/wasm_exec.js').read_bytes()
    runtime_name = 'wasm_exec.' + hashlib.sha256(runtime).hexdigest()[:12] + '.js'
    (assets/runtime_name).write_bytes(runtime)
    # Gzip keeps the asset below Pages' per-file limit. Decode the stored gzip
    # stream explicitly, independent of HTTP transport compression.
    html = '''<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Mila UI · VERSION</title><style>html,body{margin:0;height:100%;background:#1e1e1e;color:#ccc;font:14px system-ui}#loading{padding:24px}#error{padding:24px;white-space:pre-wrap}</style><body><div id="loading">Mila UI · 正在载入组件展厅…</div><script src="assets/RUNTIME"></script><script>
(async()=>{try{
const response=await fetch('assets/WASM');
if(!response.ok)throw new Error('组件载入失败：'+response.status);
const source=new Response(response.body.pipeThrough(new DecompressionStream('gzip')),{headers:{'Content-Type':'application/wasm'}});
const go=new Go();const app=await WebAssembly.instantiateStreaming(source,go.importObject);await go.run(app.instance);
}catch(error){const p=document.createElement('div');p.id='error';p.textContent='组件展厅暂时未能载入，请刷新重试。\\n'+error;document.body.replaceChildren(p)}})();
</script></body></html>'''.replace('VERSION', version).replace('RUNTIME', runtime_name).replace('WASM', wasm_name)
    if args.font_trial:
        typeface_name = copy_typeface_assets(public)
        bar = '<aside id="font-trial"><span id="typeface-status"></span> · <a id="font-system">系统</a> / <a id="font-geist">方案 2</a> · <a href="fonts.json" target="_blank" rel="noopener">字体来源</a></aside>'
        style = '#font-trial{position:fixed;bottom:0;right:8px;z-index:999;font:11px/20px system-ui;background:#1e1e1e;color:#ccc;padding:0 6px}#font-trial a{color:#a8c9f0}'
        html = html.replace('</style>', style + '</style>').replace('<body>', '<body>' + bar)
        html = html.replace('<script>\n', '<script src="assets/' + typeface_name + '"></script><script>\n', 1)
        links = "for(const name of ['system','geist']){const u=new URL(location.href);u.searchParams.set('font',name);u.searchParams.delete('font-fail');document.getElementById('font-'+name).href=u.href;}\n"
        html = html.replace('(async()=>{try{', links + '(async()=>{try{\nawait window.prepareMilaTypeface();', 1)
    (public/'index.html').write_text(html)
    info = {'version': version, 'build_number': build_number, 'commit': commit, 'built_at': now.isoformat(), 'scope': 'components-only', 'wasm_sha256': hashlib.sha256(wasm).hexdigest(), 'wasm_bytes': len(wasm), 'download_bytes': len(compressed), 'working_tree_dirty': dirty, 'font_trial': args.font_trial}
    (public/'version.json').write_text(json.dumps(info, indent=2)+'\n')
    if not args.build_only:
        (record/'version.json').write_text(json.dumps(info, indent=2)+'\n')
    (public/'_headers').write_text('/\n  Cache-Control: no-cache\n/index.html\n  Cache-Control: no-cache\n/version.json\n  Cache-Control: no-store\n/assets/*\n  Cache-Control: public, max-age=31536000, immutable\n')
    (record/'README.md').write_text('Mila UI preview '+version+'. Source and version metadata are persistent. Published payload/compiler scratch are reclaimed by the owning build job; deployment.json retains the immutable URL and hashes. Explicit --build-only output is retained as a requested local artifact.\n')
    print('Built:', len(wasm), 'Wasm bytes;', len(compressed), 'download bytes', flush=True)
    if args.build_only:
        print(public)
        return
    settings = {}
    for line in Path(config['credentials']).read_text().splitlines():
        if '=' in line and not line.lstrip().startswith('#'):
            key, value = line.split('=', 1)
            settings[key.strip()] = value.strip().strip('\"\'')
    account, token = settings['CLOUDFLARE_ACCOUNT_ID'], settings['CLOUDFLARE_API_TOKEN']
    project = config['project']
    base = f'/accounts/{account}/pages/projects'
    projects = api(base, token)
    if not any(x['name'] == project for x in projects):
        api(base, token, 'POST', {'name': project, 'production_branch': 'main'})
    target = base + '/' + project
    jwt = api(target+'/upload-token', token)['jwt']
    uploads, manifest = [], {}
    for file in sorted(public.rglob('*')):
        if not file.is_file() or file.name == '_headers':
            continue
        content = file.read_bytes()
        if len(content) > 25*1024*1024:
            raise RuntimeError('Pages asset exceeds 25 MiB: '+file.name)
        key = hashlib.blake2b(content+file.suffix.encode(), digest_size=16).hexdigest()
        manifest['/'+file.relative_to(public).as_posix()] = key
        uploads.append({'key': key, 'value': base64.b64encode(content).decode(), 'metadata': {'contentType': ('application/gzip' if file.name.endswith('.gz') else mimetypes.guess_type(file.name)[0]) or 'application/octet-stream'}, 'base64': True})
    missing = api('/pages/assets/check-missing', jwt, 'POST', {'hashes': list(manifest.values())})
    pending = [x for x in uploads if x['key'] in missing]
    if pending:
        api('/pages/assets/upload', jwt, 'POST', pending, timeout=180)
    api('/pages/assets/upsert-hashes', jwt, 'POST', {'hashes': list(manifest.values())})
    boundary = 'mila-'+uuid.uuid4().hex
    fields = {'manifest': json.dumps(manifest), 'branch': config.get('branch', 'main'), 'commit_hash': commit, 'commit_message': 'Component preview '+version, 'commit_dirty': str(dirty).lower()}
    parts = [(f'--{boundary}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{value}\r\n').encode() for name, value in fields.items()]
    parts.append((f'--{boundary}\r\nContent-Disposition: form-data; name="_headers"; filename="_headers"\r\nContent-Type: application/octet-stream\r\n\r\n').encode()+(public/'_headers').read_bytes()+b'\r\n')
    parts.append(f'--{boundary}--\r\n'.encode())
    deployment = api(target+'/deployments', token, 'POST', b''.join(parts), 'multipart/form-data; boundary='+boundary)
    for _ in range(15):
        deployment = api(target+'/deployments/'+deployment['id'], token)
        status = deployment.get('latest_stage', {}).get('status')
        if status in ('success', 'failure', 'canceled'):
            break
        time.sleep(1)
    if status != 'success':
        raise RuntimeError('Deployment did not reach success; inspect before retrying')
    public_url = (config.get('public_url') or ('https://'+project+'.pages.dev/')).rstrip('/') + '/'
    info.update(project=project, deployment_id=deployment['id'], deployment_url=deployment['url'], url=public_url, files={str(p.relative_to(public)): hashlib.sha256(p.read_bytes()).hexdigest() for p in public.rglob('*') if p.is_file()})
    (record/'deployment.json').write_text(json.dumps(info, indent=2)+'\n')
    Path(config['output']).joinpath('latest.json').write_text(json.dumps(info, indent=2)+'\n')
    verified = False
    for _ in range(15):
        try:
            verified = (confirms_version(info['deployment_url'], info)
                        and confirms_version(info['url'], info))
            if verified:
                break
        except (urllib.error.URLError, ValueError):
            pass
        time.sleep(1)
    if not verified:
        raise RuntimeError('Published, but public version is not yet confirmed; inspect latest.json before publishing again')
    print('Latest:', info['url'], flush=True)
    print('Review:', info['deployment_url'], flush=True)
    print('Version:', version, flush=True)


if __name__ == '__main__':
    if active_job():
        main()
    else:
        try:
            raise SystemExit(run_owned([sys.executable, str(Path(__file__).resolve()), *sys.argv[1:]]))
        except KeyboardInterrupt:
            raise SystemExit(130)
