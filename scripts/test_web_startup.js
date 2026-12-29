// Execute the scripts from the generated page with controlled and real Wasm I/O.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const vm = require('node:vm');
const zlib = require('node:zlib');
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
const wasmRawBytes = Number(bootstrap.match(/const wasmRawBytes = (\d+);/)[1]);
const wasmPaths = JSON.parse(bootstrap.match(/const wasmPaths = (.+);/)[1]);
const brotliPaths = JSON.parse(bootstrap.match(/const brotliPaths = (.+);/)[1]);
const parts = wasmPaths.map(file => {
  assert.match(file, /^assets\/app\.[a-f0-9]+\.wasm\.(gz|part)$/);
  return fs.readFileSync(path.join(publicDir, file));
});
const stored = Buffer.concat(parts);
const brotliParts = brotliPaths.map(file => {
  assert.match(file, /^assets\/app\.[a-f0-9]+\.wasm\.(br|part)$/);
  return fs.readFileSync(path.join(publicDir, file));
});
const storedBrotli = Buffer.concat(brotliParts);
const decodedWasm = zlib.gunzipSync(stored);
assert.equal(decodedWasm.length, wasmRawBytes);
if (storedBrotli.length > 0) {
  assert.deepEqual(zlib.brotliDecompressSync(storedBrotli), decodedWasm);
}
const supportsNativeBrotli = (() => {
  try {
    new globalThis.DecompressionStream('brotli');
    return true;
  } catch {
    return false;
  }
})();

const baseURI = 'https://example.test/preview/index.html';
const tick = () => new Promise(resolve => setImmediate(resolve));
const mb = bytes => (bytes / 1048576).toFixed(1);

async function waitUntil(predicate, label, timeoutMs = 3000) {
  const deadline = Date.now() + timeoutMs;
  while (!predicate()) {
    if (Date.now() > deadline) throw new Error(`timed out waiting for ${label}`);
    await new Promise(resolve => setTimeout(resolve, 5));
  }
}

function deferred() {
  let resolve, reject;
  const promise = new Promise((ok, fail) => { resolve = ok; reject = fail; });
  return {promise, resolve, reject};
}

function makeHeaders(map = {}) {
  const lower = Object.fromEntries(Object.entries(map).map(([k, v]) => [k.toLowerCase(), v]));
  return {get: name => lower[String(name).toLowerCase()] ?? null};
}

function start(search = '', {
  runtimeError,
  missingTypeface,
  earlyExit,
  storedBytes,
  brotliMode = 'fallback', // 'http-br' | 'stream-br' | 'fallback' | 'stripped-br' | 'br-503' | 'disabled'
  supportsBrotliStream = false,
  realWasm = false,
  onChunk,
  timing = [],
  documentURL = baseURI,
  missingPerformance = false,
  language,
  savedLocale,
} = {}) {
  const useHttpBr = brotliMode === 'http-br' && brotliPaths.length === 1;
  const useStreamBr = brotliMode === 'stream-br' && brotliPaths.length > 0 && (realWasm ? supportsNativeBrotli : supportsBrotliStream);
  const rejectBrFirst = brotliPaths.length === 1 && (brotliMode === 'fallback' || brotliMode === 'stripped-br' || brotliMode === 'br-503');
  const activePaths = (useHttpBr || useStreamBr) ? brotliPaths : wasmPaths;
  const downloads = activePaths.map(deferred);
  const requests = [];
  const brotliRequests = [];
  const download = downloads[0];
  const compile = deferred();
  const fontSetReady = deferred();
  const registered = new Set();
  const allFontFaces = [];
  const fontRequests = [];
  const events = [];
  const dispatchedEvents = [];
  const metrics = [];
  const stages = [];
  const streamed = [];
  const decodersCreated = [];
  const timers = new Map();
  let nextTimerId = 1;
  let timerCount = 0;
  let wasmInstance = null;
  const program = {};
  const imports = {};
  let error, currentWindow, bodyObserver, langObserver;
  let disconnected = 0, removed = 0, brotliCancelled = 0;
  const elements = {
    loading: {remove() { removed++; }},
    'progress-fill': {style: {}},
    'loading-stage': {
      get textContent() { return stages.at(-1) ?? ''; },
      set textContent(text) { stages.push(text); },
    },
    'loading-metric': {
      get textContent() { return metrics.at(-1) ?? ''; },
      set textContent(text) { metrics.push(text); },
    },
    'typeface-status': {},
  };

  class TrackedDecompressionStream {
    constructor(format) {
      if (realWasm) {
        if (format === 'brotli' && !supportsBrotliStream) {
          throw new TypeError('Unsupported compression format: brotli');
        }
        const real = new globalThis.DecompressionStream(format);
        decodersCreated.push(format);
        this.readable = real.readable;
        this.writable = real.writable;
        return;
      }
      if (format === 'brotli' && !supportsBrotliStream) {
        throw new TypeError('Unsupported compression format: brotli');
      }
      assert.ok(format === 'gzip' || format === 'brotli', `unexpected format: ${format}`);
      decodersCreated.push(format);
      const stream = new TransformStream();
      this.readable = stream.readable;
      this.writable = stream.writable;
    }
  }

  const context = {
    location: {search}, URL, URLSearchParams, TransformStream, ReadableStream, AbortController, Event,
    navigator: language === undefined ? undefined : {language, languages: [language]},
    localStorage: savedLocale === undefined ? undefined : {getItem: k => k === 'mygo:locale' ? savedLocale : null},
    performance: missingPerformance ? undefined : {now: () => events.length, getEntriesByType: () => timing},
    dispatchEvent(ev) { dispatchedEvents.push(ev); },
    fetch(url, {signal}) {
      requests.push(url);
      if (rejectBrFirst && url === brotliPaths[0]) {
        brotliRequests.push({url, signal});
        const ok = brotliMode !== 'br-503';
        const status = ok ? 200 : 503;
        const headers = brotliMode === 'stripped-br'
          ? makeHeaders({'content-type': 'application/wasm'})
          : makeHeaders({'content-type': 'application/octet-stream'});
        return Promise.resolve({
          ok,
          status,
          headers,
          body: {
            cancel() { brotliCancelled++; return Promise.resolve(); },
          },
        });
      }
      const index = requests.filter(u => !(rejectBrFirst && u === brotliPaths[0])).length - 1;
      assert.equal(url, activePaths[index]);
      if (index === 0) events.push('fetch');
      downloads[index].signal = signal;
      return downloads[index].promise;
    },
    FontFace: class {
      constructor(family, source, descriptors = {}) {
        this.family = family;
        this.source = source;
        this.descriptors = descriptors;
        this.status = 'unloaded';
        this._loaded = deferred();
        this.loaded = this._loaded.promise;
        // Browsers do not raise unhandledrejection for an unread FontFace.loaded.
        this.loaded.catch(() => {});
        allFontFaces.push(this);
      }
      async load() {
        if (this._pending) return this._pending;
        this.status = 'loading';
        const request = {family: this.family, source: this.source, descriptors: this.descriptors, ...deferred()};
        fontRequests.push(request);
        this._pending = (async () => {
          try {
            await request.promise;
            this.status = 'loaded';
            this._loaded.resolve(this);
            return this;
          } catch (err) {
            this.status = 'error';
            this._loaded.reject(err);
            throw err;
          }
        })();
        return this._pending;
      }
      triggerLazyLoad() {
        this.status = 'loaded';
        this._loaded.resolve(this);
      }
    },
    setTimeout(callback, delay) {
      assert.equal(delay, 30000);
      const id = nextTimerId++;
      timerCount++;
      timers.set(id, callback);
      return id;
    },
    clearTimeout(id) { timers.delete(id); },
    MutationObserver: class {
      constructor(check) { this.check = check; }
      observe(target) {
        if (target === context.document.documentElement) langObserver = this.check;
        else bodyObserver = this.check;
      }
      disconnect() {
        if (this.check === langObserver) langObserver = undefined;
        if (this.check === bodyObserver) {
          bodyObserver = undefined;
          disconnected++;
        }
      }
    },
    document: {
      baseURI: documentURL,
      documentElement: {lang: 'en'},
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
    DecompressionStream: TrackedDecompressionStream,
    Response: realWasm ? globalThis.Response : class {
      constructor(body, {headers}) {
        this.body = body;
        assert.equal(headers['Content-Type'], 'application/wasm');
      }
    },
    WebAssembly: realWasm ? {
      async instantiateStreaming(source, importObject) {
        assert.ok(source instanceof globalThis.Response);
        assert.equal(importObject, imports);
        events.push('compile');
        return globalThis.WebAssembly.instantiateStreaming(source, importObject);
      },
    } : {
      async instantiateStreaming(source, importObject) {
        assert.ok(source instanceof context.Response);
        assert.equal(importObject, imports);
        events.push('compile');
        for await (const chunk of source.body) {
          streamed.push(chunk);
          if (onChunk) await onChunk();
        }
        return compile.promise;
      },
    },
    Go: class {
      constructor() { this.importObject = imports; }
      async run(instance) {
        wasmInstance = instance;
        if (realWasm) {
          assert.ok(instance instanceof globalThis.WebAssembly.Instance);
          assert.equal(instance.exports.answer(), 42);
        } else {
          assert.equal(instance, program);
        }
        assert.ok(missingTypeface || context.milaTypeface.ready);
        events.push('run');
        if (runtimeError) throw new Error(runtimeError);
        if (!earlyExit) {
          currentWindow = {style: {display: 'none'}};
          context.milaBootReady();
          assert.ok(bodyObserver, 'a hidden window must not finish boot');
          currentWindow.style.display = '';
          bodyObserver();
        }
      }
    },
  };
  context.window = context;
  let startup = bootstrap;
  if (storedBytes !== undefined) {
    startup = startup.replace(/const storedBytes = \d+;/, `const storedBytes = ${storedBytes};`);
  }
  if (brotliMode === 'disabled') {
    startup = startup.replace(/const brotliPaths = .+;/, 'const brotliPaths = [];');
  }
  vm.runInNewContext((missingTypeface ? '' : typeface) + '\n' + startup, context);
  return {
    events, fontRequests, allFontFaces, registered, compile, download, downloads, requests,
    brotliRequests, fontSetReady, elements, metrics, stages, streamed, decodersCreated,
    dispatchedEvents, timers,
    documentElement: context.document.documentElement,
    get font() { return context.milaTypeface; },
    get preview() { return context.milaPreview; },
    get error() { return error; },
    get disconnected() { return disconnected; },
    get removed() { return removed; },
    get brotliCancelled() { return brotliCancelled; },
    get timerCount() { return timerCount; },
    get hasLangObserver() { return Boolean(langObserver); },
    get wasmInstance() { return wasmInstance; },
    triggerLangMutation(lang) {
      context.document.documentElement.lang = lang;
      if (langObserver) langObserver();
    },
    fireTimer(index = 0) {
      const entries = [...timers.entries()];
      assert.ok(entries[index], `expected active timer at index ${index}, got ${entries.length}`);
      const [id, fn] = entries[index];
      timers.delete(id);
      fn();
    },
    fireAllTimers() {
      const entries = [...timers.entries()];
      timers.clear();
      for (const [, fn] of entries) fn();
    },
    deliverProgram(chunks) {
      const sourceParts = useStreamBr ? brotliParts : (useHttpBr ? [decodedWasm] : parts);
      const firstChunks = chunks || [sourceParts[0]];
      const responseHeaders = useHttpBr
        ? makeHeaders({'content-encoding': 'br', 'content-type': 'application/wasm', 'content-length': String(storedBrotli.length)})
        : (useStreamBr
          ? makeHeaders({'content-type': 'application/octet-stream'})
          : makeHeaders({'content-length': String(stored.length * 2)}));
      for (let i = 1; i < sourceParts.length; ++i) {
        downloads[i].resolve({ok: true, headers: responseHeaders, body: new ReadableStream({
          start(controller) {
            controller.enqueue(sourceParts[i]);
            controller.close();
          },
        })});
      }
      download.resolve({
        ok: true,
        headers: responseHeaders,
        body: new ReadableStream({start(controller) {
          for (const chunk of firstChunks) controller.enqueue(chunk);
          controller.close();
        }}),
      });
    },
    finishCompile() { compile.resolve({instance: program}); },
    finishFontTransfers() { for (const request of fontRequests) request.resolve(); },
  };
}

async function testCompileCancellation(stage) {
  const compileStep = deferred();
  const page = start('', {onChunk: () => compileStep.promise, brotliMode: 'disabled'});
  const reading = stage === 'body';
  const pending = reading ? deferred() : page.downloads[1];
  let waitingForRead = false;
  page.download.resolve({ok: true, headers: makeHeaders(), body: new ReadableStream({
    start(controller) {
      controller.enqueue(parts[0]);
      if (!reading) controller.close();
    },
    pull() {
      waitingForRead = true;
      return pending.promise;
    },
  }, {highWaterMark: 0})});
  await tick();

  const requested = wasmPaths.slice(0, reading ? 1 : 2);
  assert.deepEqual(page.requests, requested);
  assert.deepEqual(page.streamed, [parts[0]]);
  assert.equal(waitingForRead, reading);
  const signal = page.downloads[requested.length - 1].signal;
  assert.equal(signal.aborted, false);
  signal.addEventListener('abort', () => pending.reject(signal.reason), {once: true});
  compileStep.reject(new Error('early compile failure'));
  await tick();

  assert.equal(signal.aborted, true, `pending ${stage} was not aborted`);
  await assert.rejects(pending.promise, {name: 'AbortError'});
  assert.match(page.error?.textContent, /early compile failure/);
  assert.equal(page.disconnected, 1);
  assert.equal(page.events.includes('run'), false);
  assert.deepEqual(page.requests, requested);
}

async function testRealDecompressionPipelines() {
  // Real gzip decompression + real Response + real WebAssembly.instantiateStreaming
  // (exercises single .wasm.gz or split .part depending on publicDir).
  const gz = start('?font=system', {brotliMode: 'disabled', realWasm: true});
  await tick();
  gz.deliverProgram();
  await waitUntil(() => gz.events.includes('run'), 'real gzip run');
  assert.equal(gz.preview.wasmEncoding, 'stream-gzip');
  assert.deepEqual(gz.requests, wasmPaths);
  assert.deepEqual(gz.decodersCreated, ['gzip']);
  assert.equal(gz.wasmInstance.exports.answer(), 42);
  assert.equal(gz.timers.size, 0, 'idle timer must disarm after stream completes');
  assert.equal(gz.error, undefined);

  // Corrupt gzip body must fail cleanly and never run Go.
  const badGz = start('?font=system', {brotliMode: 'disabled', realWasm: true});
  await tick();
  badGz.deliverProgram([Buffer.from('corrupt-gzip-payload')]);
  await waitUntil(() => badGz.error !== undefined, 'corrupt gzip error');
  assert.equal(badGz.events.includes('run'), false);
  assert.equal(badGz.error.id, 'error');

  if (brotliPaths.length === 1) {
    // Real single-file HTTP Brotli: no client DecompressionStream, real Wasm compilation,
    // honest decoded percentage + package size (never fabricated proportional MB).
    const httpBr = start('?font=system', {brotliMode: 'http-br', realWasm: true});
    await tick();
    assert.equal(httpBr.metrics.length, 0, 'metric must stay empty until transport is selected');
    const rawHalf = Math.floor(decodedWasm.length / 2);
    httpBr.deliverProgram([decodedWasm.subarray(0, rawHalf), decodedWasm.subarray(rawHalf)]);
    await waitUntil(() => httpBr.events.includes('run'), 'real http-br run');
    assert.equal(httpBr.preview.wasmEncoding, 'http-br');
    assert.deepEqual(httpBr.requests, brotliPaths);
    assert.equal(httpBr.decodersCreated.length, 0);
    assert.equal(httpBr.wasmInstance.exports.answer(), 42);
    assert.ok(httpBr.stages.includes('Downloading & decoding…'));
    assert.equal(httpBr.metrics[0], `0% · ${mb(storedBrotli.length)} MB`);
    const midPct = Math.min(99, Math.round(rawHalf / decodedWasm.length * 100));
    assert.equal(httpBr.metrics[1], `${midPct}% · ${mb(storedBrotli.length)} MB`);
    assert.equal(httpBr.metrics.at(-1), `100% · ${mb(storedBrotli.length)} MB`);
    for (const metric of httpBr.metrics) {
      assert.doesNotMatch(metric, /\//, `http-br must not fabricate downloaded/total MB: ${metric}`);
    }

    // Chinese HTTP-br uses localized decoding stage label.
    const zhBr = start('?font=system&lang=zh-Hans', {brotliMode: 'http-br', realWasm: true});
    await tick();
    zhBr.deliverProgram();
    await waitUntil(() => zhBr.events.includes('run'), 'real zh http-br run');
    assert.ok(zhBr.stages.includes('正在下载并解码…'));

    // Corrupt HTTP-br body fails Wasm compilation cleanly.
    const badHttpBr = start('?font=system', {brotliMode: 'http-br', realWasm: true});
    await tick();
    badHttpBr.deliverProgram([Buffer.from('not-valid-wasm-binary')]);
    await waitUntil(() => badHttpBr.error !== undefined, 'corrupt http-br error');
    assert.equal(badHttpBr.events.includes('run'), false);

    // Abandoned .wasm.br responses (503 with body, unencoded, stripped header) must abort
    // their fetch signal AND cancel their body before falling back to real gzip Wasm.
    for (const mode of ['fallback', 'stripped-br', 'br-503']) {
      const fb = start('?font=system', {brotliMode: mode, supportsBrotliStream: false, realWasm: true});
      await tick();
      assert.equal(fb.brotliRequests.length, 1, mode);
      assert.equal(fb.brotliRequests[0].signal.aborted, true, `${mode} must abort abandoned .wasm.br`);
      assert.equal(fb.brotliCancelled, 1, `${mode} must cancel abandoned .wasm.br body`);
      fb.deliverProgram();
      await waitUntil(() => fb.events.includes('run'), `real fallback (${mode})`);
      assert.equal(fb.preview.wasmEncoding, 'stream-gzip', mode);
      assert.deepEqual(fb.requests, [brotliPaths[0], ...wasmPaths], mode);
      assert.equal(fb.wasmInstance.exports.answer(), 42, mode);
    }
  }

  // Real client-side DecompressionStream('brotli') (single or split .part).
  if (brotliPaths.length > 0) {
    if (supportsNativeBrotli) {
      const streamBr = start('?font=system', {brotliMode: 'stream-br', supportsBrotliStream: true, realWasm: true});
      await tick();
      streamBr.deliverProgram();
      await waitUntil(() => streamBr.events.includes('run'), 'real stream-br run');
      assert.equal(streamBr.preview.wasmEncoding, 'stream-br');
      assert.deepEqual(streamBr.requests, brotliPaths);
      assert.equal(streamBr.decodersCreated.at(-1), 'brotli');
      assert.equal(streamBr.wasmInstance.exports.answer(), 42);
      assert.equal(streamBr.metrics.at(-1), `${mb(storedBrotli.length)} MB · 100%`);

      const badBr = start('?font=system', {brotliMode: 'stream-br', supportsBrotliStream: true, realWasm: true});
      await tick();
      badBr.deliverProgram([Buffer.from('corrupt-brotli-payload')]);
      await waitUntil(() => badBr.error !== undefined, 'corrupt brotli error');
      assert.equal(badBr.events.includes('run'), false);
    } else {
      console.log('SKIP: runtime lacks DecompressionStream("brotli")');
    }
  }
}

async function testStallTimeoutAndSlowReset() {
  // 1. Stall before headers on gzip aborts and renders timeout error card.
  const headerStall = start('?font=system', {brotliMode: 'disabled'});
  await tick();
  const headerSignal = headerStall.download.signal;
  headerSignal.addEventListener('abort', () => headerStall.download.reject(headerSignal.reason), {once: true});
  assert.equal(headerStall.timers.size, 1);
  headerStall.fireTimer(0);
  await tick();
  assert.equal(headerSignal.aborted, true);
  assert.match(headerStall.error?.textContent, /Download timed out waiting for data\./);
  assert.equal(headerStall.events.includes('run'), false);

  // 2. Stall before headers on single .wasm.br fails directly at first idle timeout.
  if (brotliPaths.length === 1) {
    const brStall = start('?font=system&lang=zh-Hans', {brotliMode: 'http-br'});
    await tick();
    const brSignal = brStall.download.signal;
    brSignal.addEventListener('abort', () => brStall.download.reject(brSignal.reason), {once: true});
    brStall.fireTimer(0);
    await tick();
    assert.equal(brSignal.aborted, true);
    assert.match(brStall.error?.textContent, /下载超时：长时间未收到数据。/);
    assert.deepEqual(brStall.requests, brotliPaths);
  }

  // 3. Stall mid-body after delivering chunk 1 aborts and renders timeout error card.
  const bodyStall = start('?font=system', {brotliMode: 'disabled'});
  await tick();
  const secondChunk = deferred();
  const bodySignal = bodyStall.download.signal;
  bodySignal.addEventListener('abort', () => secondChunk.reject(bodySignal.reason), {once: true});
  let pulled = 0;
  bodyStall.download.resolve({
    ok: true,
    headers: makeHeaders(),
    body: new ReadableStream({
      pull(controller) {
        pulled++;
        if (pulled === 1) {
          controller.enqueue(parts[0].subarray(0, 4));
          return;
        }
        return secondChunk.promise;
      },
    }),
  });
  await tick();
  assert.equal(bodyStall.timers.size, 1);
  bodyStall.fireTimer(0);
  await tick();
  assert.equal(bodySignal.aborted, true);
  assert.match(bodyStall.error?.textContent, /Download timed out waiting for data\./);
  assert.equal(bodyStall.events.includes('run'), false);

  // 4. Slow chunked stream resets the idle timer on each non-empty chunk (not on
  //    empty chunks), succeeds without any total-duration limit, and disarms at EOF.
  const slow = start('?font=system', {brotliMode: 'disabled'});
  await tick();
  const gates = [deferred(), deferred(), deferred(), deferred()];
  const stepChunks = [
    parts[0].subarray(0, 2),
    new Uint8Array(0),
    parts[0].subarray(2, 4),
    parts[0].subarray(4),
  ];
  let step = 0;
  for (let i = 1; i < parts.length; ++i) {
    slow.downloads[i].resolve({
      ok: true,
      headers: makeHeaders(),
      body: new ReadableStream({
        start(controller) {
          controller.enqueue(parts[i]);
          controller.close();
        },
      }),
    });
  }
  slow.download.resolve({
    ok: true,
    headers: makeHeaders(),
    body: new ReadableStream({
      async pull(controller) {
        if (step >= stepChunks.length) return controller.close();
        const idx = step++;
        await gates[idx].promise;
        controller.enqueue(stepChunks[idx]);
      },
    }),
  });
  await tick();
  const beforeChunk0 = slow.timerCount;
  gates[0].resolve();
  await tick();
  const afterChunk0 = slow.timerCount;
  assert.ok(afterChunk0 > beforeChunk0, 'non-empty chunk 0 must reset idle timer');

  gates[1].resolve(); // empty 0-byte chunk must NOT reset idle timer
  await tick();
  assert.equal(slow.timerCount, afterChunk0, '0-byte chunk must not reset idle timer');

  gates[2].resolve();
  await tick();
  assert.ok(slow.timerCount > afterChunk0, 'non-empty chunk 2 must reset idle timer');

  gates[3].resolve();
  slow.finishCompile();
  await tick();
  assert.deepEqual(slow.events, ['fetch', 'compile', 'run']);
  assert.equal(slow.timers.size, 0, 'all idle timers must be disarmed after EOF');
}

async function testCJKBackgroundLifecycle() {
  // 1. Slow background Noto (>30s): startup 30s timeout MUST NOT apply to background Noto;
  //    Noto stays registered and completes cleanly via face.loaded once it arrives.
  const slowNoto = start('', {brotliMode: 'disabled', language: 'en-US'});
  await tick();
  slowNoto.deliverProgram();
  slowNoto.finishCompile();
  slowNoto.finishFontTransfers();
  slowNoto.fontSetReady.resolve();
  await tick();
  assert.equal(slowNoto.timers.size, 0, 'no timer should remain after startup completes');
  assert.equal(slowNoto.registered.size, 3);
  assert.equal(slowNoto.hasLangObserver, true);

  // Switch to Chinese: explicit loadMilaCJKTypeface() calls load() on the registered face
  // with NO 30s timer that deletes it.
  slowNoto.triggerLangMutation('zh-Hans');
  await tick();
  assert.equal(slowNoto.fontRequests.length, 3);
  assert.equal(slowNoto.timers.size, 0, 'background Noto download must not arm a 30s deletion timer');
  assert.equal(slowNoto.registered.size, 3);
  assert.equal(slowNoto.font.cjkStatus, 'loading');
  assert.equal(slowNoto.font.cjkReady, false);

  // Resolve long after startup (>30s elapsed): completes once via face.loaded and disconnects observer.
  slowNoto.fontRequests[2].resolve();
  await tick();
  assert.equal(slowNoto.registered.size, 3);
  assert.equal(slowNoto.font.cjkReady, true);
  assert.equal(slowNoto.font.cjkStatus, 'ready');
  assert.equal(slowNoto.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif');
  assert.equal(slowNoto.dispatchedEvents.length, 1);
  assert.equal(slowNoto.dispatchedEvents[0].type, 'mila:typeface-change');
  assert.equal(slowNoto.hasLangObserver, false, 'langObserver disconnects once CJK succeeds');

  // 2. Genuine Noto failure removes failed face, keeps system fallback & langObserver;
  //    switching away to English and back to Chinese re-registers and succeeds.
  const retryNoto = start('', {brotliMode: 'disabled', language: 'en-US'});
  await tick();
  retryNoto.deliverProgram();
  retryNoto.finishCompile();
  retryNoto.finishFontTransfers();
  retryNoto.fontSetReady.resolve();
  await tick();

  retryNoto.triggerLangMutation('zh-Hans');
  await tick();
  assert.equal(retryNoto.fontRequests.length, 3);
  retryNoto.fontRequests[2].reject(new Error('network drop'));
  await tick();
  assert.equal(retryNoto.registered.size, 2, 'failed Noto face must be removed from document.fonts');
  assert.equal(retryNoto.font.cjkReady, false);
  assert.equal(retryNoto.font.cjkStatus, 'failed');
  assert.match(retryNoto.font.cjkError, /network drop/);
  assert.equal(retryNoto.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui');
  assert.equal(retryNoto.dispatchedEvents.length, 0);
  assert.equal(retryNoto.hasLangObserver, true, 'langObserver must remain attached after failure');

  // Switch to English: stays failed without starting a new download.
  retryNoto.triggerLangMutation('en');
  await tick();
  assert.equal(retryNoto.fontRequests.length, 3);

  // Switch back to Chinese: re-registers a fresh Noto face and retries.
  retryNoto.triggerLangMutation('zh-Hans');
  await tick();
  assert.equal(retryNoto.registered.size, 3, 'retry must re-register Noto face');
  assert.equal(retryNoto.fontRequests.length, 4, 'retry must issue a new load() request');
  assert.equal(retryNoto.font.cjkStatus, 'loading');
  retryNoto.fontRequests[3].resolve();
  await tick();
  assert.equal(retryNoto.registered.size, 3);
  assert.equal(retryNoto.font.cjkReady, true);
  assert.equal(retryNoto.font.cjkStatus, 'ready');
  assert.equal(retryNoto.font.cjkError, null);
  assert.equal(retryNoto.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif');
  assert.equal(retryNoto.dispatchedEvents.length, 1);
  assert.equal(retryNoto.hasLangObserver, false, 'langObserver disconnects after retry succeeds');
}

async function test() {
  await testRealDecompressionPipelines();
  await testStallTimeoutAndSlowReset();
  await testCJKBackgroundLifecycle();

  // 1. Default English startup waits only for Geist (2 faces), registers Noto lazily
  //    with unicodeRange, starts Go without downloading Noto, and dispatches
  //    mila:typeface-change when Noto loads on demand.
  const page = start('', {brotliMode: 'disabled', language: 'en-US'});
  await tick();
  assert.equal(page.fontRequests.length, 2, 'startup must wait only for Geist faces');
  assert.match(page.fontRequests[0].source, /^local\("Geist-Regular"\).*url\("assets\/geist\./);
  assert.match(page.fontRequests[1].source, /^local\("Geist-Italic"\).*url\("assets\/geist-italic\./);
  assert.deepEqual(page.events, ['fetch'], 'Wasm fetch must start while fonts are pending');
  const firstChunk = parts[0].subarray(0, Math.floor(parts[0].length / 2));
  const emptyChunk = new Uint8Array(0);
  const lastChunk = parts[0].subarray(firstChunk.length);
  page.deliverProgram([firstChunk, emptyChunk, lastChunk]);
  page.finishCompile();
  await tick();
  assert.deepEqual(page.events, ['fetch', 'compile']);
  assert.deepEqual(page.requests, wasmPaths);
  assert.deepEqual(Buffer.concat(page.streamed), stored);
  assert.equal(page.preview.wasmEncoding, 'stream-gzip');
  let received = 0;
  const updates = [firstChunk, lastChunk, ...parts.slice(1)].map(chunk => {
    received += chunk.length;
    const pct = Math.min(99, Math.round(received / stored.length * 100));
    return `${mb(received)} / ${mb(stored.length)} MB · ${pct}%`;
  });
  assert.deepEqual(page.metrics, [
    `0.0 / ${mb(stored.length)} MB`,
    ...updates,
    `${mb(stored.length)} MB · 100%`,
  ]);
  assert.equal(page.registered.size, 0);
  page.finishFontTransfers();
  await tick();
  assert.equal(page.registered.size, 2);
  assert.deepEqual(page.events, ['fetch', 'compile'], 'Go must wait for Geist font set ready');
  page.fontSetReady.resolve();
  await tick();
  assert.equal(page.font.selected, 'geist');
  assert.equal(page.font.cjkReady, false);
  assert.equal(page.font.cjkStatus, 'idle');
  assert.equal(page.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui');
  assert.equal(page.registered.size, 3, 'Noto face is registered lazily after Geist ready');
  const lazyNoto = page.allFontFaces.find(f => f.family === 'Mila UI Noto Sans SC');
  assert.ok(lazyNoto, 'lazy Noto FontFace must be created');
  assert.match(lazyNoto.descriptors.unicodeRange, /U\+4E00-9FFF/);
  assert.equal(lazyNoto.status, 'unloaded', 'English startup must not eagerly download Noto');
  assert.deepEqual(page.events, ['fetch', 'compile', 'run']);
  assert.equal(page.disconnected, 1);
  assert.equal(page.removed, 1);
  assert.equal(page.error, undefined);
  assert.equal(page.dispatchedEvents.length, 0);

  // Trigger on-demand CJK load via Canvas unicodeRange (lazy FontFace resolves).
  lazyNoto.triggerLazyLoad();
  await tick();
  assert.equal(page.font.cjkReady, true);
  assert.equal(page.font.cjkStatus, 'ready');
  assert.equal(page.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif');
  assert.equal(page.dispatchedEvents.length, 1);
  assert.equal(page.dispatchedEvents[0].type, 'mila:typeface-change');

  // 2. Explicit ?font-cjk=block waits for all 3 faces before Go runs.
  const blocked = start('?font-cjk=block', {brotliMode: 'disabled', language: 'zh-CN'});
  await tick();
  assert.equal(blocked.fontRequests.length, 3);
  blocked.deliverProgram();
  blocked.finishCompile();
  blocked.finishFontTransfers();
  blocked.fontSetReady.resolve();
  await tick();
  assert.equal(blocked.font.cjkReady, true);
  assert.equal(blocked.font.family, 'Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif');
  assert.deepEqual(blocked.events, ['fetch', 'compile', 'run']);

  // 3. Resource timing & diagnostics resilience.
  const face = typeface.match(/"asset": "(assets\/[^"]+)"/)[1];
  const requestedFont = new URL(face, baseURI);
  requestedFont.searchParams.set('revision', '1');
  const timed = start('', {brotliMode: 'disabled', timing: [{name: requestedFont.href, transferSize: 640}]});
  timed.finishFontTransfers();
  timed.fontSetReady.resolve();
  await tick();
  assert.equal(timed.font.assetTransferObserved, true);
  assert.doesNotMatch(timed.elements['typeface-status'].textContent, /0 KB|命中/);

  for (const [scenario, options] of [
    ['malformed timing URL', {brotliMode: 'disabled', timing: [{name: 'http://[bad', transferSize: 100}]}],
    ['opaque base URL', {brotliMode: 'disabled', documentURL: 'about:srcdoc'}],
    ['missing performance API', {brotliMode: 'disabled', missingPerformance: true}],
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
    const uncertain = start('?font=system', {brotliMode: 'disabled', storedBytes: total});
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
                           {brotliMode: 'disabled', missingTypeface: mode === 'missing script'});
    await tick();
    assert.deepEqual(fallback.events, ['fetch']);
    if (mode === 'font failure') {
      assert.match(fallback.fontRequests[0].source, /intentionally-missing-font/);
      fallback.fontRequests[0].reject(new Error('Font download failed'));
    } else if (mode === 'font timeout' || mode === 'font set timeout') {
      if (mode === 'font set timeout') {
        fallback.finishFontTransfers();
        await tick();
        assert.equal(fallback.registered.size, 2);
      }
      // Timer 0 is the Wasm fetch idle timer; timer 1 is the startup font timeout.
      fallback.fireTimer(fallback.timers.size - 1);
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

  if (parts.length > 1) {
    await testCompileCancellation('body');
    await testCompileCancellation('fetch');
    const broken = start('', {brotliMode: 'disabled'});
    broken.download.resolve({ok: true, headers: makeHeaders(), body: new ReadableStream({
      start(controller) {
        controller.enqueue(parts[0]);
        controller.close();
      },
    })});
    await tick();
    assert.deepEqual(broken.requests, wasmPaths.slice(0, 2));
    assert.deepEqual(broken.streamed, [parts[0]]);
    broken.downloads[1].resolve({ok: false, status: 503});
    await tick();
    assert.match(broken.error?.textContent, /503/);
    assert.equal(broken.disconnected, 1);
    assert.equal(broken.events.includes('run'), false);
    assert.deepEqual(broken.requests, wasmPaths.slice(0, 2));
  }

  for (const failure of ['HTTP 503', 'network failure', 'compile failure', 'runtime failure', 'early exit']) {
    const runtimeError = failure === 'runtime failure' ? failure : undefined;
    const earlyExit = failure === 'early exit';
    const runsGo = runtimeError || earlyExit;
    const broken = start(runsGo ? '?font=system' : '', {brotliMode: 'disabled', runtimeError, earlyExit});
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
    assert.match(broken.error.textContent, /Please refresh and try again\.\nError:/);
    assert.ok(broken.error.textContent.includes(earlyExit ? 'before the gallery became ready' : failure.replace('HTTP ', '')));
    assert.equal(broken.disconnected, 1);
    assert.equal(broken.removed, 0);
    if (!runsGo) {
      assert.equal(broken.events.includes('run'), false);
      for (const request of broken.fontRequests) request.reject(new Error('later font failure'));
      await tick();
    }
  }

  for (const [label, search, language, savedLocale, expectLang, expectFont, expectError] of [
    ['english default', '?font=system', 'en-US', undefined, 'en', /Fonts: system fallback/, /Please refresh and try again\./],
    ['chinese navigator', '?font=system', 'zh-CN', undefined, 'zh-CN', /字体：系统字体/, /请刷新重试。/],
    ['chinese saved locale', '?font=system', 'en-US', 'zh-Hans', 'zh-CN', /字体：系统字体/, /请刷新重试。/],
    ['chinese query override', '?font=system&lang=zh-Hans', 'en-US', 'en', 'zh-CN', /字体：系统字体/, /请刷新重试。/],
  ]) {
    const localized = start(search, {brotliMode: 'disabled', language, savedLocale, earlyExit: true});
    localized.deliverProgram();
    await tick();
    localized.finishCompile();
    await tick();
    assert.equal(localized.documentElement.lang, expectLang, label);
    assert.match(localized.elements['typeface-status'].textContent, expectFont, label);
    assert.match(localized.error?.textContent, expectError, label);
  }
}

test().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
