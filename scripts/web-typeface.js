// The host owns font loading. MyGo's Canvas engine starts only after this gate.
window.prepareMilaTypeface = async function () {
  const params = new URLSearchParams(location.search);
  const langParam = params.get('lang');
  const navLang = typeof navigator !== 'undefined' && typeof navigator.language === 'string' ? navigator.language : '';
  const isZh = (langParam || navLang).toLowerCase().startsWith('zh');
  const copy = isZh ? {
    system: '字体：系统字体',
    unknown: '字体：未知选项 · 已回退系统字体',
    loadingLocal: '字体：正在检查本机 / 载入 Geist + Noto Sans SC…',
    loadingRemote: '字体：正在载入 Geist + Noto Sans SC…',
    ready: '字体：Geist + Noto Sans SC 已就绪',
    failed: '字体：加载失败 · 已回退系统字体',
  } : {
    system: 'Fonts: system fallback',
    unknown: 'Fonts: unknown option · fell back to system',
    loadingLocal: 'Fonts: checking local / loading Geist + Noto Sans SC…',
    loadingRemote: 'Fonts: loading Geist + Noto Sans SC…',
    ready: 'Fonts: Geist + Noto Sans SC ready',
    failed: 'Fonts: load failed · fell back to system',
  };
  const requested = params.get('font') || 'geist';
  const failProbe = params.get('font-fail') === '1';
  const allowLocal = !failProbe && params.get('font-local') !== '0';
  const localCandidates = {
    'Mila UI Geist|normal': ['Geist-Regular', 'Geist Regular', 'Geist'],
    'Mila UI Geist|italic': ['Geist-Italic', 'Geist Italic'],
    'Mila UI Noto Sans SC|normal': ['NotoSansSC-Thin', 'Noto Sans SC Thin', 'Noto Sans SC', 'NotoSansSC-Regular'],
  };
  const state = window.milaTypeface = {
    requested, selected: 'system', ready: false, assetTransferObserved: false, faces: [], error: null,
  };
  const label = document.getElementById('typeface-status');
  const show = text => { if (label) label.textContent = text; };
  const finish = () => {
    state.ready = true;
    if (typeof performance !== 'undefined' && typeof performance.now === 'function') {
      state.readyAt = performance.now();
    }
    if (label) label.title = JSON.stringify(state, null, 2);
  };
  const buildSource = item => {
    const file = failProbe ? 'assets/intentionally-missing-font.woff2' : item.asset;
    const remote = `url("${file}")`;
    if (!allowLocal) return remote;
    const locals = localCandidates[`${item.family}|${item.style}`] || [];
    if (!locals.length) return remote;
    return locals.map(name => `local("${name}")`).join(', ') + ', ' + remote;
  };
  const assetTransferObserved = () => {
    if (typeof performance === 'undefined' || typeof performance.getEntriesByType !== 'function') return false;
    const path = name => {
      if (typeof name !== 'string') return null;
      try {
        const url = new URL(name, document.baseURI);
        return url.origin === 'null' ? null : url.origin + url.pathname;
      } catch {
        return null;
      }
    };
    const assets = new Set(window.milaFontFaces.map(item => path(item.asset)).filter(Boolean));
    const entries = performance.getEntriesByType('resource') || [];
    return entries.some(entry => entry?.transferSize > 0 && assets.has(path(entry.name)));
  };

  if (requested === 'system') {
    show(copy.system); finish(); return state;
  }
  if (requested !== 'geist') {
    state.error = 'Unknown interface font';
    show(copy.unknown); finish(); return state;
  }
  show(allowLocal ? copy.loadingLocal : copy.loadingRemote);
  const faces = [];
  let timer;
  try {
    const deadline = new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error('Font loading timed out')), 30000);
    });
    await Promise.race([
      Promise.all(window.milaFontFaces.map(async item => {
        const row = {family: item.family, weight: item.weight, style: item.style, status: 'loading'};
        state.faces.push(row);
        const face = new FontFace(item.family, buildSource(item), {weight: item.weight, style: item.style});
        faces.push(face);
        try { await face.load(); row.status = face.status; }
        catch (error) { row.status = 'error'; throw error; }
      })),
      deadline,
    ]);
    // Atomic adoption: no partially loaded candidate is visible to the SDK.
    faces.forEach(face => document.fonts.add(face));
    await Promise.race([document.fonts.ready, deadline]);
    for (const weight of [400, 500, 600, 700]) {
      for (const family of ['Mila UI Geist', 'Mila UI Noto Sans SC']) {
        if (!document.fonts.check(`${weight} 14px "${family}"`)) throw new Error(`Font weight unavailable: ${family} ${weight}`);
      }
    }
    state.assetTransferObserved = assetTransferObserved();
    state.selected = 'geist';
    show(copy.ready);
  } catch (error) {
    faces.forEach(face => document.fonts.delete(face));
    state.selected = 'system';
    state.error = String(error);
    show(copy.failed);
  } finally {
    clearTimeout(timer);
    finish();
  }
  return state;
};
