// Khóa Design System trong CSS theo chuẩn tab QS. Chỉ xét khai báo mới (lines + base), code cũ giữ nguyên.
import postcss from 'postcss';

const COLOR_PROP =
  /^(?:-webkit-text-(?:fill|stroke)(?:-color)?|color|background(?:-color|-image)?|border(?:-(?:top|right|bottom|left|inline|block)(?:-start|-end)?)?(?:-color)?|border-image(?:-source)?|outline(?:-color)?|fill|stroke|stop-color|flood-color|accent-color|caret-color|scrollbar-color|column-rule(?:-color)?|text-decoration(?:-color)?|box-shadow|text-shadow|filter|backdrop-filter)$/;
const COLOR_WORD = new RegExp(
  `(?<![\\w-])(?:${'aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan darkblue darkcyan darkgoldenrod darkgr[ae]y darkgreen darkkhaki darkmagenta darkolivegreen darkorange darkorchid darkred darksalmon darkseagreen darkslateblue darkslategr[ae]y darkturquoise darkviolet deeppink deepskyblue dimgr[ae]y dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gr[ae]y green greenyellow honeydew hotpink indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral lightcyan lightgoldenrodyellow lightgr[ae]y lightgreen lightpink lightsalmon lightseagreen lightskyblue lightslategr[ae]y lightsteelblue lightyellow lime limegreen linen magenta maroon mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple rebeccapurple red rosybrown royalblue saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategr[ae]y snow springgreen steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke yellow yellowgreen'.replaceAll(' ', '|')})(?![\\w-])`,
  'i',
);
const OTHER_COLOR = /\b(?:hsla?|hwb|lab|lch|oklab|oklch|color)\(/i;
const SPACE_PROP = /^(?:(?:margin|padding)(?:-.+)?|gap|row-gap|column-gap)$/;
const RADIUS_PROP = /^border(?:-.+)?-radius$/;
// Nơi được khai biến màu: lớp gốc trang, vùng popup của QS, :root, html.
const TOKEN_ROOT =
  /^(?:html(?:\[[^\]]+\])*\s+)?(?:body\s+)?\.(?:[\w-]+-page|qs-mroot)(?:\.[\w-]+)?$|^(?::root|html)(?:\[[^\]]+\])*$/;
const FONTS_CSS = 'frontend/src/assets/styles/fonts.css';

const px = (value) => [...value.matchAll(/(-?\d*\.?\d+)px\b/gi)].map((m) => Math.abs(Number(m[1])));
const isFn = (value) => /\b(?:calc|clamp|min|max)\(/.test(value);
const squash = (value) => value.toLowerCase().replaceAll(/\s+/g, '');
const bare = (value) => value.replace(/url\([^)]*\)|"[^"]*"|'[^']*'/g, ' ');

// #rgba / #rrggbbaa: so phần màu, bỏ độ trong.
function baseHex(hex) {
  const h = hex.toLowerCase();
  if (h.length === 5) return h.slice(0, 4);
  return h.length === 9 ? h.slice(0, 7) : h;
}

// Các màu viết cứng không nằm trong danh sách cho phép.
export function badColors(raw, allow) {
  const value = bare(raw);
  const bad = [];
  for (const [hex] of value.matchAll(/#[0-9a-f]{3,8}\b/gi))
    if (!allow.any.includes(baseHex(hex))) bad.push(hex);
  for (const [full, body] of value.matchAll(/\brgba?\(([^)]*)\)/gi)) {
    const rgb = body
      .split(/[\s,/]+/)
      .filter(Boolean)
      .slice(0, 3)
      .join(',');
    if (!allow.rgb.includes(rgb)) bad.push(full);
  }
  if (OTHER_COLOR.test(value)) bad.push(value.trim().slice(0, 40));
  return bad;
}

// Tên màu CSS (red, steelblue...), kể cả trong giá trị dự phòng của var().
export const colorWord = (value) =>
  bare(value)
    .replace(/--[\w-]+/g, ' ')
    .match(COLOR_WORD)?.[0];

const keyOf = (decl) =>
  `${squash(decl.parent?.selector ?? decl.parent?.params ?? '')}|${decl.prop}|${squash(decl.value)}|${decl.important ? 1 : 0}`;

// Khai báo đã có ở bản trước: không báo lại khi chỉ sửa chỗ khác trên cùng dòng.
export function declKeys(source) {
  const out = new Set();
  try {
    postcss.parse(source).walkDecls((decl) => out.add(keyOf(decl)));
  } catch {
    return out;
  }
  return out;
}

// tokens: tokens.json; vars: biến CSS có thật; lines: Set dòng mới (bỏ trống = mọi dòng); base: declKeys của bản trước.
export function checkCss(source, file, { tokens, vars, lines, base }) {
  const path = file.replaceAll('\\', '/');
  const problems = [];
  let root;
  try {
    root = postcss.parse(source, { from: path });
  } catch (error) {
    return [{ file: path, line: error.line ?? 1, rule: 'CSS-PARSE', message: error.reason }];
  }
  const touched = (node) => {
    if (!lines) return true;
    for (let i = node.source.start.line; i <= node.source.end.line; i++)
      if (lines.has(i)) return true;
    return false;
  };
  const add = (node, rule, message) =>
    problems.push({ file: path, line: node.source?.start?.line ?? 1, rule, message });
  const inPrint = (node) => {
    for (let p = node.parent; p; p = p.parent)
      if (p.type === 'atrule' && /^media$/i.test(p.name) && /^(?:only\s+)?print$/i.test(p.params))
        return true;
    return false;
  };

  root.walkDecls((decl) => {
    if (!touched(decl) || base?.has(keyOf(decl)) || inPrint(decl) || path === FONTS_CSS) return;
    const prop = decl.prop.startsWith('--') ? decl.prop : decl.prop.toLowerCase();
    const value = decl.value;
    const selector = decl.parent?.selector ?? '';
    const dark = /data-theme=["']?dark/.test(selector);

    for (const [, name, rest] of value.matchAll(/var\(\s*(--[\w-]+)\s*([,)])/g))
      if (rest === ')' && !vars.has(name)) add(decl, 'DS-TOKEN', `Biến ${name} chưa khai ở đâu`);

    if (prop.startsWith('--')) {
      const std = tokens.color[prop]?.[dark ? 'dark' : 'light'];
      const literal =
        badColors(value, { any: [], rgb: [] }).length > 0 ||
        (!/[\s(]/.test(value.trim()) && colorWord(value));
      if (std && literal && !selector.includes('data-accent') && squash(value) !== squash(std))
        add(decl, 'DS-SYNC', `${prop} phải là ${std} như tab QS, đang là: ${value}`);
      if (
        literal &&
        (badColors(value, tokens.colorAllow).length || colorWord(value)) &&
        !selector.split(',').every((s) => TOKEN_ROOT.test(s.trim()))
      )
        add(decl, 'DS-TOKEN', `Biến màu ${prop} chỉ khai trên lớp gốc .xx-page, :root hoặc html`);
      return;
    }

    const bad = badColors(value, tokens.colorAllow);
    if (bad.length) add(decl, 'DS-COLOR', `Màu viết cứng ở ${prop}: ${bad.join(', ')}`);
    else if (COLOR_PROP.test(prop) && colorWord(value))
      add(decl, 'DS-COLOR', `Dùng tên màu ở ${prop}: ${value}`);

    if (prop === 'font-family') {
      const first = value.match(/^var\(\s*(--[\w-]+)/)?.[1];
      if (!/^inherit$|^ui-monospace\b/.test(value) && !tokens.fontFamilyVars.includes(first))
        add(decl, 'DS-FONT', `font-family phải là inherit hoặc var(--qs-font), đang là: ${value}`);
    }
    if (prop === 'font' && value !== 'inherit')
      add(decl, 'DS-FONT', 'Không dùng shorthand font (Vite không nhân --fs vào shorthand)');
    if (prop === 'font-size') {
      for (const n of px(value))
        if (!tokens.fontSize.includes(n)) add(decl, 'DS-SCALE', `Cỡ chữ ${n}px ngoài thang QS`);
      if (/\d(?:rem|pt|cm|mm)\b|\b(?:x+-)?(?:small|large)\b|\bmedium\b/i.test(value))
        add(decl, 'DS-SCALE', `Cỡ chữ ghi bằng px trong thang QS, đang là: ${value}`);
    }
    if (prop === 'font-weight' && /\d/.test(value) && !/var\(/.test(value))
      if (!tokens.fontWeight.includes(Number(value)))
        add(decl, 'DS-FONT', `Độ đậm ${value} ngoài thang QS (${tokens.fontWeight.join(', ')})`);
    if (SPACE_PROP.test(prop) && !isFn(value))
      for (const n of px(value))
        if (n && !tokens.space.includes(n))
          add(decl, 'DS-SCALE', `${prop}: ${n}px ngoài thang khoảng cách QS`);
    if (RADIUS_PROP.test(prop))
      for (const n of px(value))
        if (n && !tokens.radius.includes(n))
          add(decl, 'DS-SCALE', `Bo góc ${n}px ngoài thang QS (${tokens.radius.join(', ')})`);
    if (
      path.includes('/pages/QS/') &&
      /\d[sld]?v(?:w|h|min|max)\b/i.test(value) &&
      !/\/\s*var\(--qs-vz/.test(value)
    )
      add(decl, 'DS-ZOOM', `${prop}: vw/vh trong QS phải chia var(--qs-vz), đang là: ${value}`);
    if (decl.important) add(decl, 'DS-IMPORTANT', 'Không dùng !important');
  });
  root.walkAtRules(/^import$/, (rule) => add(rule, 'DS-FONT', 'Không dùng @import'));
  root.walkAtRules(/^font-face$/, (rule) => {
    if (path !== FONTS_CSS) add(rule, 'DS-FONT', `@font-face chỉ ở ${FONTS_CSS}`);
  });
  return problems;
}
