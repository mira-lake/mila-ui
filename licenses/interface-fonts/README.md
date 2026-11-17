# Optional gallery interface fonts

These SIL Open Font License 1.1 fonts belong to the gallery host's opt-in
`--font=geist` / Web `?font=geist` trial. Importing `ui/theme` does not include
these assets or select them. The system font remains the library default.

- **Geist**: [official v1.9.2 release](https://github.com/vercel/geist-font/releases/tag/v1.9.2),
  `Geist/variable/Geist[wght].ttf` and `Geist-Italic[wght].ttf` in the official archive.
  Internal version is 1.900; the archive tag and internal version are distinct.
  Copyright 2026 The Geist Project Authors. [Original OFL](geist-OFL.txt).
- **Noto Sans SC**: [Google Fonts pinned source](https://github.com/google/fonts/tree/a85815a42757630ce188fdad368c2dfc444d4773/ofl/notosanssc),
  `NotoSansSC[wght].ttf`, internal version 2.004-H2. Copyright 2014–2021 Adobe,
  with Reserved Font Name “Source”. [Original OFL](noto-OFL.txt).

All inputs retain their complete upstream glyph coverage, variable weight axes,
OpenType tables and hinting. The WOFF2 files are format conversions, not specimen
subsets. App-private family aliases are assigned at runtime without editing the
font names. Native apps register the original TTFs through MyGo; Web loads WOFF2
before starting Wasm. No font is installed into the operating system's fonts.
MyGo on Linux may create its normal app font cache.

| Native file | Bytes | Web file | Bytes |
| --- | ---: | --- | ---: |
| `geist.ttf` | 169,056 | `geist.woff2` | 69,828 |
| `geist-italic.ttf` | 174,584 | `geist-italic.woff2` | 73,044 |
| `noto-sc.ttf` | 17,772,300 | `noto-sc.woff2` | 7,782,072 |

Web font payload: 7,924,944 bytes, separate from Wasm.
The system-font route downloads no font payload. Native embedded TTF payload:
18,115,940 bytes. See the
[asset manifest](../../internal/galleryfont/manifest.json) for exact source and
Web hashes and version metadata.

To reproduce the format conversion, use FontTools 4.61.1 with Brotli 1.2.0:
load each original with `TTFont(path, recalcTimestamp=False)`, set
`font.flavor = "woff2"`, then save its same-named WOFF2. No glyph subsetting,
name rewriting or font instancing is applied.
