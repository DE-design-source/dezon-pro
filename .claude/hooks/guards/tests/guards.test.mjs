import test from 'node:test';
import assert from 'node:assert/strict';
import { readColors, loadTokens, qsColors } from '../../config/build-tokens.mjs';
import { checkCss, declKeys } from '../css.mjs';
import { checkJs } from '../js.mjs';
import { checkGo } from '../go.mjs';
import { inspect, parseAdded, parseNameStatus } from '../git-diff.mjs';

const tokens = {
  color: { '--dash-accent': { light: '#13406E', dark: '#0088FF' } },
  colorAllow: { any: ['#fff'], rgb: ['255,255,255', '15,23,42'] },
  fontFamilyVars: ['--qs-font'],
  fontSize: [12, 12.5, 13],
  fontWeight: [400, 500, 600, 700],
  space: [4, 8, 12],
  radius: [8, 12, 99],
};
const vars = new Set(['--dash-accent', '--border', '--qs-font']);
const QS = 'frontend/src/pages/QS/components/a/a.css';
const rules = (css, file = QS, lines) =>
  checkCss(css, file, { tokens, vars, lines }).map((p) => p.rule);
const has = (css, rule, file) => assert.ok(rules(css, file).includes(rule), `${css} → ${rule}`);

test('chặn màu viết cứng ở mọi dạng', () => {
  for (const v of [
    '#f00',
    '#FF0000',
    'rgb(255 0 0)',
    'hsl(0 100% 50%)',
    'red',
    'oklch(0.6 0.2 20)',
    'var(--dash-accent, #13406e)',
  ])
    has(`.a{color:${v}}`, 'DS-COLOR');
  has('.a{border:1px solid red}', 'DS-COLOR');
  has('.a{background:linear-gradient(red, blue)}', 'DS-COLOR');
});
test('chặn font, cỡ chữ, khoảng cách, bo góc ngoài thang QS', () => {
  has('.a{padding:13px}', 'DS-SCALE');
  has('.a{margin:0 -15px}', 'DS-SCALE');
  has('.a{font-size:19px}', 'DS-SCALE');
  has('.a{border-radius:11px}', 'DS-SCALE');
  has('.a{font-weight:650}', 'DS-FONT');
  has('.a{font-family:Arial}', 'DS-FONT');
  has('.a{font:700 12px Arial}', 'DS-FONT');
  has('.a{width:1px !important}', 'DS-IMPORTANT');
  has("@import 'x.css';", 'DS-FONT');
  has('@font-face{font-family:X}', 'DS-FONT');
});
test('biến màu: phải có thật, đúng giá trị QS, khai ở lớp gốc', () => {
  has('.a{color:var(--khong-co)}', 'DS-TOKEN');
  has('.a{--x:#123456}', 'DS-TOKEN');
  has('.mh-page{--dash-accent:#0088FF}', 'DS-SYNC');
  assert.deepEqual(rules('.mh-page{--dash-accent:#13406e; --moi:#123456}'), []);
  assert.deepEqual(rules('html[data-theme="dark"] .mh-page{--dash-accent:#0088FF}'), []);
  assert.deepEqual(rules('.a{--rong:120px}'), []);
});
test('vw/vh trong QS phải chia --qs-vz', () => {
  has('.a{width:92vw}', 'DS-ZOOM');
  assert.deepEqual(rules('.a{width:calc(92vw / var(--qs-vz, .75))}'), []);
  assert.deepEqual(rules('.a{width:92vw}', 'frontend/src/pages/IT/IT.css'), []);
});
test('cho phép CSS đúng quy tắc', () => {
  const css =
    '.a{color:var(--dash-accent);padding:0 8px;border:1px solid var(--border);margin:auto;font-size:12.5px;font-weight:600;border-radius:50%;background:rgba(255,255,255,.08);box-shadow:0 1px 3px rgba(15,23,42,.06);font-family:var(--qs-font);white-space:nowrap}.b{color:#FFF}@media print{.a{color:#000 !important}}';
  assert.deepEqual(rules(css), []);
});
test('chỉ xét dòng mới', () => {
  const css = '.cu{color:#f00}\n.moi{color:#f00}\n';
  assert.deepEqual(rules(css, QS, new Set([2])), ['DS-COLOR']);
  assert.deepEqual(rules(css, QS, new Set([3])), []);
});
test('sửa một thuộc tính không bị bắt sửa giá trị cũ cùng dòng', () => {
  const base = declKeys('.a{border-radius:11px}');
  const on = (css) =>
    checkCss(css, QS, { tokens, vars, lines: new Set([1]), base }).map((p) => p.rule);
  assert.deepEqual(on('.a{border-radius:11px; cursor:pointer}'), []);
  assert.deepEqual(on('.a{border-radius:13px}'), ['DS-SCALE']);
  assert.deepEqual(on('.b{border-radius:11px}'), ['DS-SCALE']);
});
test('các cách lách màu, cỡ chữ, in ấn', () => {
  for (const css of [
    '.a{color:steelblue}',
    '.a{color:var(--dash-accent, red)}',
    '.a{filter:drop-shadow(0 0 2px red)}',
    '.a{color:#ff000080}',
    '@media screen, print{.a{color:#f00}}',
  ])
    has(css, 'DS-COLOR');
  for (const css of ['.a{font-size:1.3rem}', '.a{font-size:clamp(19px,2px,19px)}'])
    has(css, 'DS-SCALE');
  has('.a{width:100svh}', 'DS-ZOOM');
  has('.zz-page .a{--moi:#123456}', 'DS-TOKEN');
  assert.deepEqual(rules("html[data-theme='dark'] .mh-page{--dash-accent:#0088FF}"), []);
  assert.deepEqual(rules('.a{color:#fff8}'), []);
});
test('React: fetch, hộp thoại, màu, font, portal', () => {
  const j = (text, file = 'frontend/src/pages/QS/components/A.jsx') =>
    checkJs([{ line: 1, text }], file, { tokens }).map((p) => p.rule);
  assert.deepEqual(j("const r = await fetch('/x')"), ['UI-FETCH']);
  assert.deepEqual(j('const r = await fetch(u)', 'frontend/src/pages/QS/api/http.js'), []);
  assert.deepEqual(j('if (window.confirm(x)) return'), ['UI-DIALOG']);
  assert.deepEqual(j('const r = window.fetch(u)'), ['UI-FETCH']);
  assert.deepEqual(j('if (await confirm(x)) return'), []);
  assert.deepEqual(j("style={{ border: '1px solid #f00' }}"), ['DS-COLOR']);
  assert.deepEqual(j('style={{ fontSize: 19 }}'), ['DS-SCALE']);
  assert.deepEqual(j("style={{ color: '#13406E' }}"), ['DS-COLOR']);
  assert.deepEqual(j("style={{ color: '#fff' }}"), []);
  assert.deepEqual(j("fontFamily: 'Arial'"), ['DS-FONT']);
  assert.deepEqual(j('console.log(1)'), ['UI-LOG']);
  assert.deepEqual(j('return createPortal(x, document.body)'), ['UI-PORTAL']);
  assert.deepEqual(j("// fetch('#f00')"), []);
  assert.deepEqual(j('api.refetch(1)'), []);
});
test('ranh giới kiến trúc Go', () => {
  const g = (src, f = 'backend/internal/modules/sales/service.go') =>
    checkGo(src, f).map((p) => p.rule);
  const imp = (m) => `package p\nimport "qspro-backend/internal/modules/${m}"\n`;
  assert.deepEqual(g(imp('hr')), ['ARCH-MODULE']);
  assert.deepEqual(g(imp('categories')), []);
  assert.deepEqual(g(imp('hr'), 'backend/internal/modules/sales/access_fake_test.go'), []);
  assert.deepEqual(g(imp('hr'), 'backend/internal/platform/database/x.go'), ['ARCH-PLATFORM']);
  const pgx = 'package p\nimport (\n\t"github.com/jackc/pgx/v5"\n)\n';
  assert.deepEqual(g(pgx), ['ARCH-DB']);
  assert.deepEqual(g(pgx, 'backend/internal/platform/database/postgres.go'), []);
  assert.deepEqual(g(pgx, 'backend/internal/modules/chat/postgres.go'), []);
  assert.deepEqual(g('package p\nconst q = "SELECT id FROM products"\n'), ['ARCH-SQL']);
  assert.deepEqual(g('package p\nfunc f() { c.JSON(200, x) }\n'), ['ARCH-JSON']);
  assert.deepEqual(g('package p\nvar x = os.Getenv("A")\n'), ['ARCH-ENV']);
  assert.deepEqual(g('package p\nvar x = db.Pool()\n'), ['ARCH-DB']);
});
test('git diff: khóa file, migration, dữ liệu, lách kiểm tra, lộ khóa', () => {
  const config = {
    locked: ['.claude/', 'backend/go.mod'],
    appendOnly: ['infra/db/migrations/'],
    forbidden: ['infra/export/'],
  };
  const run = (changes, added = [], allowGovernance = false) =>
    inspect({ changes, added, config, allowGovernance }).map((p) => p.rule);
  const line = (path, text) => run([], [{ path, line: 1, text }]);
  const mig = (status, name) => run([{ status, path: `infra/db/migrations/${name}` }], [], true);
  assert.deepEqual(run([{ status: 'M', path: '.claude/CLAUDE.md' }]), ['LOCKED']);
  assert.deepEqual(run([{ status: 'M', path: '.claude/CLAUDE.md' }], [], true), []);
  assert.deepEqual(mig('M', '0001_a.sql'), ['MIGRATION']);
  assert.deepEqual(mig('A', '0062_bang_moi.sql'), []);
  assert.deepEqual(mig('A', '0062_bang.down.sql'), ['MIGRATION']);
  assert.deepEqual(run([{ status: 'A', path: 'infra/export/a.sql' }]), ['DATA']);
  assert.deepEqual(run([{ status: 'A', path: 'backend/.env' }]), ['SECRET']);
  assert.deepEqual(run([{ status: 'A', path: 'backend/.env.example' }]), []);
  assert.deepEqual(line('frontend/src/a.js', '// @ts-ignore'), ['BYPASS']);
  assert.deepEqual(line('backend/a_test.go', 't.SkipNow()'), ['BYPASS']);
  assert.deepEqual(line('backend/a_test.go', 't.Skip("hỏng")'), ['BYPASS']);
  assert.deepEqual(line('backend/a_test.go', 't.Skip("cần TEST_DATABASE_URL")'), []);
  const deps = '}, [a]) // eslint-disable-line react-hooks/exhaustive-deps';
  assert.deepEqual(line('frontend/src/a.jsx', deps), []);
  assert.deepEqual(line('frontend/src/a.jsx', '/* eslint-disable */'), ['BYPASS']);
  assert.deepEqual(line('frontend/src/a.js', 'const a = 1;'), []);
  const hook = ['https://open.larksuite.com/open-apis/bot/v2/hook', 'a'.repeat(36)].join('/');
  assert.deepEqual(line('docs/a.md', hook), ['SECRET']);
});
test('phân tích git diff', () => {
  assert.deepEqual(parseNameStatus('M\0a b.js\0A\0c.js\0'), [
    { status: 'M', path: 'a b.js' },
    { status: 'A', path: 'c.js' },
  ]);
  const diff = 'diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -0,0 +3,2 @@\n+one\n+++ two\n';
  assert.deepEqual(parseAdded(diff), [
    { path: 'x', line: 3, text: 'one' },
    { path: 'x', line: 4, text: '++ two' },
  ]);
});
test('đọc token màu từ QS.css', () => {
  const css =
    '.qs-page{--bg:#F3F4F7; --w:10px}html[data-theme="dark"] .qs-page{--bg:#12151C}.qs-page .x{--bg:#000}';
  assert.deepEqual(readColors(css), { '--bg': { light: '#F3F4F7', dark: '#12151C' } });
  assert.deepEqual(loadTokens().color, qsColors());
});
