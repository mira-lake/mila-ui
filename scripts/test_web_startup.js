// Execute the scripts from the generated page with manually controlled I/O.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const publicDir = process.argv[2];
const html = fs.readFileSync(path.join(publicDir, 'index.html'), 'utf8');
const typefacePath = html.match(/src="(assets\/typeface\.[^"]+\.js)"/)[1];
const typeface = fs.readFileSync(path.join(publicDir, typefacePath), 'utf8');
const bootstrap = html.match(/<script>([\s\S]*?)<\/script>/)[1];
const tick = () => new Promise(resolve => setImmediate(resolve));

function deferred() {
  let resolve, reject;
  const promise = new Promise((ok, fail) => { resolve = ok; reject = fail; });
  return {promise, resolve, reject};
}

function start(search = '', {runtimeError, missingTypeface} = {}) {
  const download = deferred();
  const compile = deferred();
  const fontSetReady = deferred();
  const registered = new Set();
  const fontRequests = [];
  const events = [];
  const program = {};
  const imports = {};
  let error, timer;

  const context = {
    location: {search}, URLSearchParams,
    performance: {now: () => events.length},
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
    document: {
      getElementById: () => null,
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
      constructor(format) { assert.equal(format, 'gzip'); }
    },
    Response: class {
      constructor(body, {headers}) {
        assert.equal(body, program);
        assert.equal(headers['Content-Type'], 'application/wasm');
      }
    },
    WebAssembly: {
      instantiateStreaming(source, importObject) {
        assert.ok(source instanceof context.Response);
        assert.equal(importObject, imports);
        events.push('compile');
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
      }
    },
  };
  context.window = context;
  vm.runInNewContext((missingTypeface ? '' : typeface) + '\n' + bootstrap, context);
  return {
    events, fontRequests, registered, compile, download, fontSetReady,
    get font() { return context.milaTypeface; },
    get error() { return error; },
    expireFonts() { timer(); },
    deliverProgram() {
      download.resolve({ok: true, body: {pipeThrough(filter) {
        assert.ok(filter instanceof context.DecompressionStream);
        return program;
      }}});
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
  page.deliverProgram();
  page.finishCompile();
  await tick();
  assert.deepEqual(page.events, ['fetch', 'compile']);
  assert.equal(page.registered.size, 0);
  page.finishFontTransfers();
  await tick();
  assert.equal(page.registered.size, 3);
  assert.deepEqual(page.events, ['fetch', 'compile'], 'Go must wait for the fonts to be ready');
  page.fontSetReady.resolve();
  await tick();
  assert.equal(page.font.selected, 'geist');
  assert.deepEqual(page.events, ['fetch', 'compile', 'run']);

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

  for (const failure of ['HTTP 503', 'network failure', 'compile failure', 'runtime failure']) {
    const runtimeError = failure === 'runtime failure' ? failure : undefined;
    const broken = start(runtimeError ? '?font=system' : '', {runtimeError});
    if (failure === 'HTTP 503') broken.download.resolve({ok: false, status: 503});
    if (failure === 'network failure') broken.download.reject(new Error(failure));
    if (failure === 'compile failure' || runtimeError) {
      broken.deliverProgram();
      await tick();
      if (runtimeError) broken.finishCompile();
      else broken.compile.reject(new Error(failure));
    }
    await tick();
    assert.equal(broken.error?.id, 'error', `${failure} must surface without waiting for fonts`);
    assert.match(broken.error.textContent, /请刷新重试/);
    assert.ok(broken.error.textContent.includes(failure.replace('HTTP ', '')));
    if (!runtimeError) {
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
