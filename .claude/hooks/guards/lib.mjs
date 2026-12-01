import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { join, relative, extname } from 'node:path';
import postcss from 'postcss';
import { ROOT, loadTokens, qsColors } from '../config/build-tokens.mjs';
import { checkCss, declKeys } from './css.mjs';
import { checkGo } from './go.mjs';
import { checkJs } from './js.mjs';
import { baseRef, collect, isStaged, showAt } from './git-diff.mjs';

const SKIP = new Set(['node_modules', 'dist', '.git', 'uploads', 'tmp', 'coverage']);
const FRONTEND = join(ROOT, 'frontend/src');
const BACKEND = join(ROOT, 'backend');
const TOKENS_FILE = '.claude/hooks/config/tokens.json';

export function walk(dir) {
  if (!existsSync(dir)) return [];
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    if (SKIP.has(e.name)) return [];
    const full = join(dir, e.name);
    return e.isDirectory() ? walk(full) : [full];
  });
}

const relOf = (full) => relative(ROOT, full).replaceAll('\\', '/');
const read = (full) => readFileSync(full, 'utf8').replaceAll('\r\n', '\n');

// Mọi biến CSS có thật: khai trong .css hoặc gán từ .js/.jsx ('--x').
export function knownVars(files = walk(FRONTEND)) {
  const out = new Set();
  for (const f of files) {
    if (/\.css$/.test(f))
      for (const m of read(f).matchAll(/(?<![\w-])(--[\w-]+)\s*:/g)) out.add(m[1]);
    else if (/\.jsx?$/.test(f))
      for (const m of read(f).matchAll(/['"`](--[\w-]+)['"`]/g)) out.add(m[1]);
  }
  return out;
}

// Màu trong tokens.json phải khớp QS.css; mọi trang khai lại --dash-* phải cùng giá trị.
export function checkTokensSync(files = walk(FRONTEND)) {
  const { color } = loadTokens();
  const problems = [];
  const add = (file, message, line = 1) => problems.push({ file, line, rule: 'DS-SYNC', message });
  const real = qsColors();
  for (const name of new Set([...Object.keys(color), ...Object.keys(real)]))
    for (const theme of ['light', 'dark'])
      if (color[name]?.[theme] !== real[name]?.[theme])
        add(
          TOKENS_FILE,
          `${name} (${theme}): tokens.json ${color[name]?.[theme]} khác QS.css ${real[name]?.[theme]}. ` +
            'Đổi token phải được người dùng duyệt, rồi chạy build-tokens.mjs',
        );
  for (const f of files.filter((x) => x.endsWith('.css'))) {
    const rel = relOf(f);
    if (rel === 'frontend/src/pages/QS/QS.css' || !read(f).includes('--dash-')) continue;
    postcss.parse(read(f)).walkDecls(/^--dash-/, (decl) => {
      const theme = decl.parent?.selector?.includes('data-theme="dark"') ? 'dark' : 'light';
      const std = color[decl.prop]?.[theme];
      if (std && decl.value.toLowerCase() !== std.toLowerCase())
        add(rel, `${decl.prop} (${theme}) phải là ${std} như tab QS`, decl.source.start.line);
    });
  }
  return problems;
}

export function checkDeps() {
  const allowed = JSON.parse(
    readFileSync(join(ROOT, '.claude/hooks/config/allowed-deps.json'), 'utf8'),
  );
  const problems = [];
  const add = (file, name) =>
    problems.push({
      file,
      line: 1,
      rule: 'DEPS',
      message: `${name} chưa có trong .claude/hooks/config/allowed-deps.json`,
    });
  for (const [scope, file] of [
    ['hooks', '.claude/hooks/package.json'],
    ['frontend', 'frontend/package.json'],
  ]) {
    const pkg = JSON.parse(readFileSync(join(ROOT, file), 'utf8'));
    for (const kind of ['dependencies', 'devDependencies', 'optionalDependencies'])
      for (const name of Object.keys(pkg[kind] ?? {}))
        if (!(allowed[scope][kind] ?? []).includes(name)) add(file, name);
  }
  for (const line of read(join(BACKEND, 'go.mod')).split('\n')) {
    const m = line.match(/^(?:require\s+|\s+)([\w.-]+\.[\w./-]+)\s+v/);
    if (m && !line.includes('// indirect') && !allowed.backend.includes(m[1]))
      add('backend/go.mod', m[1]);
  }
  return problems;
}

// Luật cấu trúc: quét cả kho (code hiện tại đang đạt).
export function checkStructure(full) {
  const rel = relOf(full);
  if (/^frontend\/src\/.*\.(?:scss|sass|less|styl)$/.test(rel))
    return [{ file: rel, line: 1, rule: 'DS-CSS', message: 'Chỉ dùng file .css cạnh component' }];
  if (extname(full) === '.go' && rel.startsWith('backend/')) return checkGo(read(full), rel);
  return [];
}

// Số thứ tự migration phải duy nhất, file nằm thẳng trong thư mục.
export function checkMigrations() {
  const dir = join(ROOT, 'infra/db/migrations');
  const seen = new Map();
  const problems = [];
  for (const full of walk(dir)) {
    const name = relative(dir, full).replaceAll('\\', '/');
    const no = name.slice(0, 4);
    const message = name.includes('/')
      ? 'Migration không nằm trong thư mục con'
      : seen.has(no) && `Trùng số ${no} với ${seen.get(no)}`;
    if (message) problems.push({ file: relOf(full), line: 1, rule: 'MIGRATION', message });
    seen.set(no, name);
  }
  return problems;
}

// Luật phong cách: chỉ xét khai báo / dòng mới thêm.
export function checkAdded(diff, vars = knownVars()) {
  if (!diff) return [];
  const tokens = loadTokens();
  const byFile = new Map();
  for (const a of diff.added) {
    if (!a.path.startsWith('frontend/src/')) continue;
    if (!byFile.has(a.path)) byFile.set(a.path, []);
    byFile.get(a.path).push(a);
  }
  return [...byFile].flatMap(([path, added]) => {
    if (path.endsWith('.css')) {
      const full = join(ROOT, path);
      if (!existsSync(full)) return [];
      const source = isStaged() ? showAt('', path).replaceAll('\r\n', '\n') : read(full);
      const lines = new Set(added.map((a) => a.line));
      const base = declKeys(showAt(baseRef(), path));
      return checkCss(source, path, { tokens, vars, lines, base });
    }
    return checkJs(added, path, { tokens });
  });
}

export function checkFile(full) {
  const rel = relOf(full);
  const out = checkStructure(full);
  if (rel.startsWith('frontend/src/')) out.push(...checkAdded(collect({ only: [rel] })));
  if (rel.endsWith('.css')) out.push(...checkTokensSync());
  return out;
}

export function checkAll() {
  const front = walk(FRONTEND);
  return [
    ...checkTokensSync(front),
    ...checkDeps(),
    ...checkMigrations(),
    ...[...front, ...walk(BACKEND)].flatMap(checkStructure),
    ...checkAdded(collect(), knownVars(front)),
  ];
}

export const format = (p) => `${p.file}:${p.line}  [${p.rule}] ${p.message}`;
