// The host owns font loading. MyGo's Canvas engine starts only after this gate.
window.prepareMilaTypeface = async function () {
  const params = new URLSearchParams(location.search);
  const requested = params.get('font') || 'geist';
  const state = window.milaTypeface = {requested, selected: 'system', ready: false, faces: [], error: null};
  const label = document.getElementById('typeface-status');
  const show = text => { if (label) label.textContent = text; };
  const finish = () => {
    state.ready = true;
    state.readyAt = performance.now();
    if (label) label.title = JSON.stringify(state, null, 2);
  };
  if (requested === 'system') {
    show('系统字体'); finish(); return state;
  }
  if (requested !== 'geist') {
    state.error = 'Unknown interface font';
    show('未知字体选项 · 已使用系统字体'); finish(); return state;
  }
  show('正在加载 Geist + Noto Sans SC…');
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
        const file = params.get('font-fail') === '1' ? 'assets/intentionally-missing-font.woff2' : item.asset;
        const face = new FontFace(item.family, `url("${file}")`, {weight: item.weight, style: item.style});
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
    state.selected = 'geist';
    show('Geist + Noto Sans SC · 已加载');
  } catch (error) {
    faces.forEach(face => document.fonts.delete(face));
    state.error = String(error);
    show('字体加载失败 · 已使用系统字体');
  } finally {
    clearTimeout(timer);
    finish();
  }
  return state;
};
