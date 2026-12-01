// Quy tắc giao diện React (.js/.jsx trong frontend/src), chỉ xét dòng mới thêm.
import { badColors, colorWord } from './css.mjs';

// Nơi được tự gọi mạng: lớp API và các chỗ tải file nhị phân theo đường dẫn.
const FETCH_OK =
  /^frontend\/src\/pages\/(?:QS\/api\/(?:http|files)\.js|Chat\/api\/[^/]+\.js|KinhDoanh\/(?:customerApi\.js|components\/AttachBox\.jsx)|QS\/components\/(?:importer\/BulkImport|importer\/pt\/PtFileImport|supplier\/SupplierInfo|supplier\/SupplierPage)\.jsx)$/;
const FETCH =
  /(?:\b(?:window|globalThis|self)\.|(?<![.\w]))fetch\s*\(|=\s*fetch\b|\bXMLHttpRequest\b|\bsendBeacon\s*\(/;
const STYLE = /\b(?:style|color|background|border|fill|stroke|boxShadow|outline|shadow)\b|Color\b/;

// Bỏ chú thích khối trong dòng và chú thích cuối dòng (không đụng https://).
const code = (text) =>
  /^\s*\*/.test(text)
    ? ''
    : text.replace(/\/\*.*?(?:\*\/|$)/g, ' ').replace(/(?<![:'"`\w])\/\/.*$/, ' ');

// added: [{ line, text }] của một file.
export function checkJs(added, file, { tokens }) {
  const path = file.replaceAll('\\', '/');
  if (!/^frontend\/src\/.*\.(?:jsx?|tsx?|mjs)$/.test(path)) return [];
  const problems = [];
  const inQS = path.includes('/pages/QS/');
  for (const { line, text: raw } of added) {
    const text = code(raw);
    const add = (rule, message) => problems.push({ file: path, line, rule, message });
    if (FETCH.test(text) && !FETCH_OK.test(path))
      add('UI-FETCH', 'Gọi máy chủ qua request / enc của pages/QS/api/http.js, không fetch thẳng');
    if (
      /\bwindow\.(?:alert|confirm|prompt)\s*\(|(?<![.\w])(?:alert|prompt)\s*\(/.test(text) ||
      (!inQS && /(?<![.\w])confirm\s*\(/.test(text))
    )
      add('UI-DIALOG', 'Dùng qsAlert / qsConfirm / qsAsk (QS) hoặc hộp thoại của trang');
    if (/\bconsole\.(?:log|debug|info)\(/.test(text)) add('UI-LOG', 'Không để console.log');
    if (path.endsWith('x') && STYLE.test(text))
      for (const [, , str] of text.matchAll(/(['"`])((?:(?!\1).)*)\1/g)) {
        const bad = badColors(str, tokens.colorAllow);
        const word = /^[a-z]+$/i.test(str) && /\b(?:color|background\w*)\b|Color\b/.test(text);
        if (bad.length) add('DS-COLOR', `Màu viết cứng ${bad.join(', ')}: dùng var(--...)`);
        else if (word && colorWord(str)) add('DS-COLOR', `Dùng tên màu ${str}: dùng var(--...)`);
      }
    for (const [, n] of text.matchAll(/\bfontSize\s*:\s*['"]?(\d*\.?\d+)(?:px)?['"]?\s*[,}\n]/g))
      if (!tokens.fontSize.includes(Number(n))) add('DS-SCALE', `Cỡ chữ ${n}px ngoài thang QS`);
    if (/\bfontFamily\s*:\s*['"`](?!inherit|var\(|ui-monospace)/.test(text))
      add('DS-FONT', 'fontFamily phải là inherit hoặc var(--qs-font)');
    if (inQS && /createPortal\(.*document\.body|^\s*document\.body\s*,?\s*\)?$/.test(text))
      add('UI-PORTAL', 'Trong QS bọc <MrootPortal>, không portal ra document.body');
  }
  return problems;
}
