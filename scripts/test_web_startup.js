// Execute the scripts from the generated page with manually controlled I/O.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const vm = require('node:vm');
const {execFileSync} = require('node:child_process');
const {ReadableStream, TransformStream} = require('node:stream/web');

function buildFixture() {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gallery-startup-'));
  process.on('exit', () => fs.rmSync(tmp, {recursive: true, force: true}));
  const output = execFileSync('python3', ['-c', [
    'import sys; from pathlib import Path',
    'sys.path.insert(0, "scripts")',
    'from test_publish_web import LocalPreviewTest',
    'print(LocalPreviewTest().build_local_preview(Path(sys.argv[1])) / "public")',
  ].join('; '), tmp], {
    cwd: path.dirname(__dirname),
    env: {...process.env, PYTHONDONTWRITEBYTECODE: '1'},
    encoding: 'utf8',
  });
  return output.trim().split('\n').at(-1);
}

const publicDir = process.argv[2] || buildFixture();
const html = fs.readFileSync(path.join(publicDir, 'index.html'), 'utf8');
const typefacePath = html.match(/src="(assets\/typeface\.[^"]+\.js)"/)[1];
const typeface = fs.readFileSync(path.join(publicDir, typefacePath), 'utf8');
const bootstrap = html.match(/<script>([\s\S]*?)<\/script>/)[1];
const wasmPath = bootstrap.match(/fetch\('(assets\/app\.[^']+)'\)/)[1];
const stored = fs.readFileSync(path.join(publicDir, wasmPath));
const baseURI = 'https://example.test/preview/index.html';
const tick = () => new Promise(resolve => setImmediate(resolve));
const mb = bytes => (bytes / 1048576).toFixed(1);

function deferred() {
  let resolve, reject;
  const promise = new Promise((ok, fail) => { resolve = ok; reject = fail; });
  return {promise, resolve, reject};
}

function start(search = '', {
  runtimeError, missingTypeface, earlyExit, storedBytes, timing = [],
  documentURL = baseURI, missingPerformance = false,
} = {}) {
  const download = deferred();
  const compile = deferred();
  const fontSetReady = deferred();
  const registered = new Set();
  const fontRequests = [];
  const events = [];
  const metrics = [];
  const streamed = [];
  const program = {};
  const imports = {};
  let error, timer, currentWindow, observer, disconnected = 0, removed = 0;
  const elements = {
    loading: {remove() { removed++; }},
    'progress-fill': {style: {}},
    'loading-stage': {},
    'loading-metric': {
      get textContent() { return metrics.at(-1); },
      set textContent(text) { metrics.push(text); },
    },
    'typeface-status': {},
  };

  const context = {
    location: {search}, URL, URLSearchParams, TransformStream,
    performance: missingPerformance ? undefined : {now: () => events.length, getEntriesByType: () => timing},
    fetch(url) {
      assert.match(url, /^assets\/app\.[a-f0-9]+\.wasm\.gz$/);
      events.push('fetch');
      return download.promise;
    },
    FontFace: class {
      constructor(_family, source) { this.source = source; }
      async load() {
        const request = {source: this.source, ...deferred()};
        fontRequests.push(request);
        await request.promise;
        this.status = 'loaded';
        return this;
      }
    },
    setTimeout(callback, delay) {
      assert.equal(delay, 30000);
      timer = callback;
      return 1;
    },
    clearTimeout() { timer = undefined; },
    MutationObserver: class {
      constructor(check) { this.check = check; }
      observe() { observer = this.check; }
      disconnect() { observer = undefined; disconnected++; }
    },
    document: {
      baseURI: documentURL,
      getElementById: id => elements[id],
      querySelector: selector => {
        assert.equal(selector, '.mygo-window');
        return currentWindow;
      },
      fonts: {
        add: face => registered.add(face),
        delete: face => registered.delete(face),
        ready: fontSetReady.promise,
        check: () => true,
      },
      createElement: tag => ({tag}),
      body: {replaceChildren: element => { error = element; }},
    },
    DecompressionStream: class {
      constructor(format) {
        assert.equal(format, 'gzip');
        const stream = new TransformStream();
        this.readable = stream.readable;
        this.writable = stream.writable;
      }
    },
    Response: class {
      constructor(body, {headers}) {
        this.body = body;
        assert.equal(headers['Content-Type'], 'application/wasm');
      }
    },
    WebAssembly: {
      async instantiateStreaming(source, importObject) {
        assert.ok(source instanceof context.Response);
        assert.equal(importObject, imports);
        events.push('compile');
        for await (const chunk of source.body) streamed.push(chunk);
        return compile.promise;
      },
    },
    Go: class {
      constructor() { this.importObject = imports; }
      async run(instance) {
        assert.equal(instance, program);
        assert.ok(missingTypeface || context.milaTypeface.ready);
        events.push('run');
        if (runtimeError) throw new Error(runtimeError);
        if (!earlyExit) {
          currentWindow = {style: {display: 'none'}};
          context.milaBootReady();
          assert.ok(observer, 'a hidden window must not finish boot');
          currentWindow.style.display = '';
          observer();
        }
      }
    },
  };
  context.window = context;
  const startup = storedBytes === undefined ? bootstrap :
    bootstrap.replace(/const storedBytes = \d+;/, `const storedBytes = ${storedBytes};`);
  vm.runInNewContext((missingTypeface ? '' : typeface) + '\n' + startup, context);
  return {
    events, fontRequests, registered, compile, download, fontSetReady, elements, metrics, streamed,
    get font() { return context.milaTypeface; },
    get error() { return error; },
    get disconnected() { return disconnected; },
    get removed() { return removed; },
    expireFonts() { timer(); },
    deliverProgram(chunks = [stored]) {
      download.resolve({
        ok: true,
        // An outer HTTP encoding can report a different length.
        headers: {get: () => String(stored.length * 2)},
        body: new ReadableStream({start(controller) {
          for (const chunk of chunks) controller.enqueue(chunk);
          controller.close();
        }}),
      });
    },
    finishCompile() { compile.resolve({instance: program}); },
    finishFontTransfers() { for (const request of fontRequests) request.resolve(); },
  };
}

async function test() {
  const page = start();
  await tick();
  assert.equal(page.fontRequests.length, 3);
  assert.match(page.fontRequests[0].source, /^local\("Geist-Regular"\).*url\("assets\/geist\./);
  assert.match(page.fontRequests[2].source, /^local\("NotoSansSC-Thin"\).*url\("assets\/noto-sc\./);
  assert.deepEqual(page.events, ['fetch'], 'Wasm fetch must start while fonts are pending');
  const firstChunk = stored.subarray(0, Math.floor(stored.length / 2));
  const emptyChunk = new Uint8Array(0);
  const lastChunk = stored.subarray(firstChunk.length);
  page.deliverProgram([firstChunk, emptyChunk, lastChunk]);
  page.finishCompile();
  await tick();
  assert.deepEqual(page.events, ['fetch', 'compile']);
  const pct = Math.round(firstChunk.length / stored.length * 100);
  assert.deepEqual(page.metrics, [
    `0.0 / ${mb(stored.length)} MB`,
    `${mb(firstChunk.length)} / ${mb(stored.length)} MB · ${pct}%`,
    `${mb(stored.length)} / ${mb(stored.length)} MB · 99%`,
    `${mb(stored.length)} MB · 100%`,
  ]);
  assert.equal(page.streamed[0], firstChunk);
  assert.equal(page.streamed[1], emptyChunk);
  assert.equal(page.streamed[2], lastChunk);
  assert.equal(page.registered.size, 0);
  page.finishFontTransfers();
  await tick();
  assert.equal(page.registered.size, 3);
  assert.deepEqual(page.events, ['fetch', 'compile'], 'Go must wait for the fonts to be ready');
  page.fontSetReady.resolve();
  await tick();
  assert.equal(page.font.selected, 'geist');
  assert.equal(page.font.assetTransferObserved, false);
  assert.doesNotMatch(page.elements['typeface-status'].textContent, /0 KB|命中/);
  assert.deepEqual(page.events, ['fetch', 'compile', 'run']);
  assert.equal(page.disconnected, 1);
  assert.equal(page.removed, 1);
  assert.equal(page.error, undefined);

  const face = typeface.match(/"asset": "(assets\/[^"]+)"/)[1];
  const requestedFont = new URL(face, baseURI);
  requestedFont.searchParams.set('revision', '1');
  const timed = start('', {timing: [{name: requestedFont.href, transferSize: 640}]});
  timed.finishFontTransfers();
  timed.fontSetReady.resolve();
  await tick();
  assert.equal(timed.font.assetTransferObserved, true);
  assert.doesNotMatch(timed.elements['typeface-status'].textContent, /0 KB|命中/);

  for (const [scenario, options] of [
    ['malformed timing URL', {timing: [{name: 'http://[bad', transferSize: 100}]}],
    ['opaque base URL', {documentURL: 'about:srcdoc'}],
    ['missing performance API', {missingPerformance: true}],
  ]) {
    const diagnostics = start('', options);
    diagnostics.deliverProgram();
    diagnostics.finishCompile();
    diagnostics.finishFontTransfers();
    diagnostics.fontSetReady.resolve();
    await tick();
    assert.equal(diagnostics.font.selected, 'geist', scenario);
    assert.equal(diagnostics.font.error, null, scenario);
    assert.equal(diagnostics.registered.size, 3, scenario);
    assert.equal(diagnostics.font.assetTransferObserved, false, scenario);
    assert.deepEqual(diagnostics.events, ['fetch', 'compile', 'run'], scenario);
  }

  for (const total of [0, stored.length - 1, stored.length + 1]) {
    const uncertain = start('?font=system', {storedBytes: total});
    uncertain.deliverProgram();
    await tick();
    assert.equal(uncertain.metrics.at(-1), `${mb(stored.length)} MB`);
    assert.equal(uncertain.elements['progress-fill'].style.width, '35%');
    uncertain.finishCompile();
    await tick();
    assert.equal(uncertain.disconnected, 1);
  }

  for (const mode of ['system', 'missing script', 'font failure', 'font timeout', 'font set timeout']) {
    const fallback = start(mode === 'system' ? '?font=system' : mode === 'font failure' ? '?font-fail=1' : '',
                           {missingTypeface: mode === 'missing script'});
    await tick();
    assert.deepEqual(fallback.events, ['fetch']);
    if (mode === 'font failure') {
      assert.match(fallback.fontRequests[0].source, /intentionally-missing-font/);
      fallback.fontRequests[0].reject(new Error('Font download failed'));
    } else if (mode === 'font timeout' || mode === 'font set timeout') {
      if (mode === 'font set timeout') {
        fallback.finishFontTransfers();
        await tick();
        assert.equal(fallback.registered.size, 3);
      }
      fallback.expireFonts();
    } else {
      assert.equal(fallback.fontRequests.length, 0);
    }
    await tick();
    assert.equal(fallback.registered.size, 0, mode);
    if (mode !== 'missing script') {
      assert.equal(fallback.font.ready, true, mode);
      assert.equal(fallback.font.selected, 'system', mode);
    }
    fallback.deliverProgram();
    await tick();
    assert.deepEqual(fallback.events, ['fetch', 'compile']);
    fallback.finishCompile();
    fallback.finishFontTransfers();
    fallback.fontSetReady.resolve();
    await tick();
    assert.deepEqual(fallback.events, ['fetch', 'compile', 'run']);
    assert.equal(fallback.registered.size, 0, mode);
  }

  for (const failure of ['HTTP 503', 'network failure', 'compile failure', 'runtime failure', 'early exit']) {
    const runtimeError = failure === 'runtime failure' ? failure : undefined;
    const earlyExit = failure === 'early exit';
    const runsGo = runtimeError || earlyExit;
    const broken = start(runsGo ? '?font=system' : '', {runtimeError, earlyExit});
    if (failure === 'HTTP 503') broken.download.resolve({ok: false, status: 503});
    if (failure === 'network failure') broken.download.reject(new Error(failure));
    if (failure === 'compile failure' || runsGo) {
      broken.deliverProgram();
      await tick();
      if (runsGo) broken.finishCompile();
      else broken.compile.reject(new Error(failure));
    }
    await tick();
    assert.equal(broken.error?.id, 'error', `${failure} must surface without waiting for fonts`);
    assert.match(broken.error.textContent, /请刷新重试。\nError:/);
    assert.ok(broken.error.textContent.includes(earlyExit ? '就绪前退出' : failure.replace('HTTP ', '')));
    assert.equal(broken.disconnected, 1);
    assert.equal(broken.removed, 0);
    if (!runsGo) {
      assert.equal(broken.events.includes('run'), false);
      for (const request of broken.fontRequests) request.reject(new Error('later font failure'));
      await tick();
    }
  }
}

test().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
