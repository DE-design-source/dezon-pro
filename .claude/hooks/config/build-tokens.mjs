// Tab QS là chuẩn màu: đọc khối token trong QS.css và ghi phần "color" của tokens.json.
// Chạy tay: node .claude/hooks/config/build-tokens.mjs (chỉ khi người dùng đã duyệt đổi token ở QS.css).
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import postcss from 'postcss';

export const ROOT = join(dirname(fileURLToPath(import.meta.url)), '../../..');
export const QS_CSS = join(ROOT, 'frontend/src/pages/QS/QS.css');
export const TOKENS_JSON = join(ROOT, '.claude/hooks/config/tokens.json');

const COLOR_VALUE = /^(?:#[0-9a-f]{3,8}|rgba?\(.+\)|linear-gradient\(.+\))$/i;
const LIGHT = '.qs-page';
const DARK = 'html[data-theme="dark"] .qs-page';

// Mọi biến màu khai trên .qs-page (sáng) và html[data-theme="dark"] .qs-page (tối).
export function readColors(css) {
  const out = {};
  postcss.parse(css).walkRules((rule) => {
    if (rule.parent?.type === 'atrule') return;
    const theme = rule.selector === LIGHT ? 'light' : rule.selector === DARK ? 'dark' : null;
    if (!theme) return;
    rule.walkDecls(/^--/, (decl) => {
      const value = decl.value.trim();
      if (!COLOR_VALUE.test(value)) return;
      out[decl.prop] = { ...out[decl.prop], [theme]: value };
    });
  });
  for (const entry of Object.values(out)) entry.dark ??= entry.light;
  return out;
}

export const qsColors = () => readColors(readFileSync(QS_CSS, 'utf8'));

export const loadTokens = () => JSON.parse(readFileSync(TOKENS_JSON, 'utf8'));

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const tokens = { ...loadTokens(), color: qsColors() };
  const { format } = await import('prettier');
  const opts = JSON.parse(readFileSync(join(ROOT, '.claude/hooks/prettier.json'), 'utf8'));
  const text = await format(JSON.stringify(tokens, null, 2), { ...opts, parser: 'json' });
  writeFileSync(TOKENS_JSON, text);
  console.log(`Đã ghi ${Object.keys(tokens.color).length} biến màu từ QS.css vào tokens.json`);
}
