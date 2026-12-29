// The host owns font loading. Startup waits only for the primary Latin faces
// by default; Noto Sans SC registers lazily by Unicode range for on-demand
// CJK loading and notifies Go to refresh typography when it arrives.
(function () {
  const GEIST_FAMILY = 'Mila UI Geist';
  const NOTO_FAMILY = 'Mila UI Noto Sans SC';
  const PRIMARY_STACK = `${GEIST_FAMILY}, system-ui`;
  const LAZY_STACK = `${GEIST_FAMILY}, ${NOTO_FAMILY}, system-ui`;
  const FULL_STACK = `${GEIST_FAMILY}, ${NOTO_FAMILY}, system-ui, sans-serif`;
  const TYPEFACE_CHANGE_EVENT = 'mila:typeface-change';
  const STARTUP_TIMEOUT_MS = 30000;
  const CHECK_WEIGHTS = [400, 500, 600, 700];
  // Covers CJK ideographs, radicals, punctuation, and fullwidth forms without
  // overlapping ASCII/Latin punctuation already provided by Geist.
  const CJK_UNICODE_RANGE = [
    'U+2E80-2EFF', 'U+2F00-2FDF', 'U+3000-303F', 'U+31C0-31EF',
    'U+3200-32FF', 'U+3300-33FF', 'U+3400-4DBF', 'U+4E00-9FFF',
    'U+F900-FAFF', 'U+FE30-FE4F', 'U+FF00-FFEF', 'U+20000-2A6DF',
  ].join(', ');
  const LOCAL_CANDIDATES = {
    'Mila UI Geist|normal': ['Geist-Regular', 'Geist Regular', 'Geist'],
    'Mila UI Geist|italic': ['Geist-Italic', 'Geist Italic'],
    'Mila UI Noto Sans SC|normal': ['NotoSansSC-Thin', 'Noto Sans SC Thin', 'Noto Sans SC', 'NotoSansSC-Regular'],
  };

  const isChineseTag = tag => typeof tag === 'string' && tag.trim().toLowerCase().startsWith('zh');
  const isCJKFace = item => Boolean(item && item.family === NOTO_FAMILY);
  const nowMs = () => (typeof performance !== 'undefined' && typeof performance.now === 'function' ? performance.now() : null);

  function observeAssetTransfer(items) {
    if (typeof performance === 'undefined' || typeof performance.getEntriesByType !== 'function') return false;
    const normalizePath = name => {
      if (typeof name !== 'string') return null;
      try {
        const url = new URL(name, document.baseURI);
        return url.origin === 'null' ? null : url.origin + url.pathname;
      } catch {
        return null;
      }
    };
    const assets = new Set(items.map(item => normalizePath(item.asset)).filter(Boolean));
    const entries = performance.getEntriesByType('resource') || [];
    return entries.some(entry => entry?.transferSize > 0 && assets.has(normalizePath(entry.name)));
  }

  function ensureFaceRow(state, item, status) {
    let row = state.faces.find(f => f.family === item.family && f.weight === item.weight && f.style === item.style);
    if (!row) {
      row = {family: item.family, weight: item.weight, style: item.style, status};
      state.faces.push(row);
    } else {
      row.status = status;
    }
    return row;
  }

  function checkFamiliesAvailable(families) {
    for (const weight of CHECK_WEIGHTS) {
      for (const family of families) {
        const sample = family === NOTO_FAMILY ? '\u4e2d' : 'Hg';
        if (!document.fonts.check(`${weight} 14px "${family}"`, sample)) {
          throw new Error(`Font weight unavailable: ${family} ${weight}`);
        }
      }
    }
  }

  let activeContext = null;
  let langObserver = null;

  async function loadStartupFaces(items, state, buildSource) {
    const faces = [];
    let timer;
    try {
      const deadline = new Promise((_, reject) => {
        timer = setTimeout(() => reject(new Error('Font loading timed out')), STARTUP_TIMEOUT_MS);
      });
      await Promise.race([
        Promise.all(items.map(async item => {
          const row = ensureFaceRow(state, item, 'loading');
          const face = new FontFace(item.family, buildSource(item), {weight: item.weight, style: item.style});
          faces.push(face);
          try {
            await face.load();
            row.status = face.status || 'loaded';
          } catch (error) {
            row.status = 'error';
            throw error;
          }
        })),
        deadline,
      ]);
      faces.forEach(face => document.fonts.add(face));
      await Promise.race([document.fonts.ready, deadline]);
      checkFamiliesAvailable([...new Set(items.map(item => item.family))]);
    } catch (error) {
      faces.forEach(face => document.fonts.delete(face));
      throw error;
    } finally {
      clearTimeout(timer);
    }
  }

  function registerLazyCJKFaces(ctx) {
    const {cjkFaces, allFaces, state, buildSource, copy, show, syncLabelTitle} = ctx;
    if (!cjkFaces.length || ctx.lazyFaces.length) return;
    const faces = cjkFaces.map(item => {
      ensureFaceRow(state, item, 'deferred');
      const face = new FontFace(item.family, buildSource(item), {
        weight: item.weight,
        style: item.style,
        unicodeRange: CJK_UNICODE_RANGE,
      });
      document.fonts.add(face);
      return face;
    });
    ctx.lazyFaces = faces;
    const fail = error => {
      if (ctx !== activeContext || ctx.lazyFaces !== faces || state.cjkReady) return state;
      faces.forEach(face => document.fonts.delete(face));
      ctx.lazyFaces = [];
      ctx.lazyDone = null;
      ctx.cjkLoading = false;
      state.cjkStatus = 'failed';
      state.cjkError = String(error);
      for (const item of cjkFaces) ensureFaceRow(state, item, 'error');
      syncLabelTitle();
      return state;
    };
    ctx.lazyDone = Promise.all(faces.map(face => face.loaded)).then(async () => {
      if (ctx !== activeContext || ctx.lazyFaces !== faces || state.cjkReady) return state;
      try {
        await document.fonts.ready;
        if (ctx !== activeContext || ctx.lazyFaces !== faces || state.cjkReady) return state;
        checkFamiliesAvailable([NOTO_FAMILY]);
      } catch (error) {
        return fail(error);
      }
      ctx.cjkLoading = false;
      state.cjkReady = true;
      state.cjkStatus = 'ready';
      state.cjkError = null;
      state.cjkReadyAt = nowMs();
      state.family = FULL_STACK;
      state.assetTransferObserved = state.assetTransferObserved || observeAssetTransfer(allFaces);
      for (const item of cjkFaces) ensureFaceRow(state, item, 'loaded');
      if (langObserver) {
        langObserver.disconnect();
        langObserver = null;
      }
      show(copy.readyFull);
      syncLabelTitle();
      window.dispatchEvent?.(new Event(TYPEFACE_CHANGE_EVENT));
      return state;
    }, fail);
  }

  window.prepareMilaTypeface = async function () {
    const params = new URLSearchParams(location.search);
    const isZh = isChineseTag(document.documentElement?.lang);
    const copy = isZh ? {
      system: '字体：系统字体',
      unknown: '字体：未知选项 · 已回退系统字体',
      loadingLocal: '字体：正在检查本机 / 载入 Geist…',
      loadingRemote: '字体：正在载入 Geist…',
      loadingFullLocal: '字体：正在检查本机 / 载入 Geist + Noto Sans SC…',
      loadingFullRemote: '字体：正在载入 Geist + Noto Sans SC…',
      ready: '字体：Geist 已就绪',
      readyFull: '字体：Geist + Noto Sans SC 已就绪',
      failed: '字体：加载失败 · 已回退系统字体',
    } : {
      system: 'Fonts: system fallback',
      unknown: 'Fonts: unknown option · fell back to system',
      loadingLocal: 'Fonts: checking local / loading Geist…',
      loadingRemote: 'Fonts: loading Geist…',
      loadingFullLocal: 'Fonts: checking local / loading Geist + Noto Sans SC…',
      loadingFullRemote: 'Fonts: loading Geist + Noto Sans SC…',
      ready: 'Fonts: Geist ready',
      readyFull: 'Fonts: Geist + Noto Sans SC ready',
      failed: 'Fonts: load failed · fell back to system',
    };
    const requested = params.get('font') || 'geist';
    const failProbe = params.get('font-fail') === '1';
    const allowLocal = !failProbe && params.get('font-local') !== '0';
    const blockOnCJK = params.get('font-cjk') === 'block';
    const allFaces = Array.isArray(window.milaFontFaces) ? window.milaFontFaces : [];
    const primaryFaces = allFaces.filter(item => !isCJKFace(item));
    const cjkFaces = allFaces.filter(isCJKFace);

    const state = window.milaTypeface = {
      requested,
      selected: 'system',
      family: '',
      ready: false,
      cjkStatus: cjkFaces.length ? 'idle' : 'skipped',
      cjkReady: false,
      cjkReadyAt: null,
      assetTransferObserved: false,
      faces: [],
      error: null,
      cjkError: null,
    };
    if (langObserver) {
      langObserver.disconnect();
      langObserver = null;
    }

    const label = document.getElementById('typeface-status');
    const show = text => { if (label) label.textContent = text; };
    const syncLabelTitle = () => { if (label) label.title = JSON.stringify(state, null, 2); };
    const finish = () => {
      state.ready = true;
      const t = nowMs();
      if (t !== null) state.readyAt = t;
      syncLabelTitle();
    };
    const buildSource = item => {
      const file = failProbe ? 'assets/intentionally-missing-font.woff2' : item.asset;
      const remote = `url("${file}")`;
      if (!allowLocal) return remote;
      const locals = LOCAL_CANDIDATES[`${item.family}|${item.style}`] || [];
      return locals.length ? locals.map(name => `local("${name}")`).join(', ') + ', ' + remote : remote;
    };

    const ctx = activeContext = {
      isZh, copy, allFaces, cjkFaces, state, buildSource, show, syncLabelTitle,
      lazyFaces: [], lazyDone: null, cjkLoading: false,
    };

    if (requested === 'system' || requested !== 'geist') {
      state.cjkStatus = 'skipped';
      if (requested !== 'system') state.error = 'Unknown interface font';
      show(requested === 'system' ? copy.system : copy.unknown);
      finish();
      return state;
    }

    const startupFaces = blockOnCJK ? allFaces : primaryFaces;
    show(blockOnCJK
      ? (allowLocal ? copy.loadingFullLocal : copy.loadingFullRemote)
      : (allowLocal ? copy.loadingLocal : copy.loadingRemote));
    if (!blockOnCJK) {
      for (const item of cjkFaces) ensureFaceRow(state, item, 'deferred');
    }

    try {
      await loadStartupFaces(startupFaces, state, buildSource);
      state.assetTransferObserved = observeAssetTransfer(allFaces);
      state.selected = 'geist';
      if (blockOnCJK || !cjkFaces.length) {
        state.family = cjkFaces.length ? FULL_STACK : PRIMARY_STACK;
        state.cjkReady = cjkFaces.length > 0;
        state.cjkStatus = cjkFaces.length > 0 ? 'ready' : 'skipped';
        state.cjkReadyAt = state.cjkReady ? nowMs() : null;
        show(cjkFaces.length ? copy.readyFull : copy.ready);
      } else {
        state.family = LAZY_STACK;
        registerLazyCJKFaces(ctx);
        show(copy.ready);
      }
    } catch (error) {
      state.selected = 'system';
      state.family = '';
      state.cjkStatus = 'skipped';
      state.error = String(error);
      show(copy.failed);
    } finally {
      finish();
    }
    return state;
  };

  window.loadMilaCJKTypeface = function () {
    const ctx = activeContext;
    if (!ctx) return Promise.resolve(window.milaTypeface || null);
    const {state, cjkFaces, syncLabelTitle} = ctx;
    if (state.selected !== 'geist' || state.cjkReady || !cjkFaces.length) {
      return Promise.resolve(state);
    }
    if (!ctx.lazyFaces.length) registerLazyCJKFaces(ctx);
    if (!ctx.cjkLoading) {
      ctx.cjkLoading = true;
      state.cjkStatus = 'loading';
      for (const item of cjkFaces) ensureFaceRow(state, item, 'loading');
      syncLabelTitle();
      for (const face of ctx.lazyFaces) {
        Promise.resolve(face.load()).catch(() => {});
      }
    }
    return ctx.lazyDone || Promise.resolve(state);
  };

  window.scheduleMilaCJKTypeface = function () {
    const ctx = activeContext;
    if (!ctx) return;
    const {state, cjkFaces} = ctx;
    if (state.selected !== 'geist' || state.cjkReady || !cjkFaces.length) return;
    const root = document.documentElement;
    if (!langObserver && root && typeof MutationObserver === 'function') {
      langObserver = new MutationObserver(() => {
        if (isChineseTag(root.lang)) window.loadMilaCJKTypeface();
      });
      langObserver.observe(root, {attributes: true, attributeFilter: ['lang']});
    }
    if (ctx.isZh || (root && isChineseTag(root.lang))) {
      window.loadMilaCJKTypeface();
    }
  };
})();
