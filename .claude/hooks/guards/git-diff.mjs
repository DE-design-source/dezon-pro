// Chặn thay đổi file bị khóa, sửa migration cũ, lộ dữ liệu / khóa và các cách "lách" kiểm tra.
import { execFileSync } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { ROOT } from '../config/build-tokens.mjs';

const BYPASS =
  /@ts-(?:ignore|nocheck|expect-error)|eslint-disable|prettier-ignore|\b(?:it|test|describe)\.(?:only|skip)\(|\/\/\s*nolint|\bt\.Skip(?:Now|f)?\(/;
// Test Go được tự bỏ qua khi thiếu môi trường, nhưng phải nêu tên biến ngay trên dòng đó.
const ENV_SKIP =
  /\bt\.Skipf?\(\s*"[^"]*\b(?:TEST_DATABASE_URL|TEST_S3_\w+|DIFF_GOLDEN|INTEROP_OUT|\w+_XLSX_OUT)\b/;
// Nếp có sẵn trong code (dự án chưa có ESLint nên chú thích này không tắt gì).
const HOOK_DEPS = /eslint-disable(?:-next)?-line react-hooks\/exhaustive-deps/;
const SECRET =
  /-----BEGIN (?:[A-Z]+ )?PRIVATE KEY-----|\bAKIA[0-9A-Z]{16}\b|\bAIza[0-9A-Za-z_-]{35}|\bgh[pousr]_[A-Za-z0-9]{36,}|\bgithub_pat_\w{30,}|postgres(?:ql)?:\/\/[^:\s/]+:[^@\s<>$*{}]{6,}@(?!127\.|localhost|db[:/]|postgres[:/])|\bsk-(?:ant-)?[A-Za-z0-9_-]{24,}|open\.(?:larksuite|feishu)\.(?:com|cn)\/open-apis\/bot\/v2\/hook\/[0-9a-f-]{30,}/;

// changes: [{ status, path }], added: [{ path, line, text }]
export function inspect({ changes, added, config, allowGovernance }) {
  const problems = [];
  const add = (file, line, rule, message) => problems.push({ file, line, rule, message });
  const under = (path, list = []) =>
    list.some((p) => (p.endsWith('/') ? path.startsWith(p) : path === p));
  for (const { status, path } of changes) {
    if (!allowGovernance && under(path, config.locked))
      add(
        path,
        1,
        'LOCKED',
        'File quản trị bị khóa: cần con người duyệt (ALLOW_GOVERNANCE_CHANGE=1)',
      );
    if (under(path, config.appendOnly)) {
      if (status !== 'A') add(path, 1, 'MIGRATION', 'Không sửa/xóa migration đã có; tạo file mới');
      else if (!/migrations\/\d{4}_[a-z0-9_]+\.sql$/.test(path))
        add(path, 1, 'MIGRATION', 'Tên migration phải là NNNN_ten.sql, không có .down.sql');
    }
    if (under(path, config.forbidden) && status !== 'D')
      add(path, 1, 'DATA', 'Dump dữ liệu thật: không commit');
    if (/(?:^|\/)\.env(?:\.(?!example$).+)?$/.test(path) && status !== 'D')
      add(path, 1, 'SECRET', 'Không commit file .env');
  }
  for (const { path, line, text } of added) {
    if (SECRET.test(text)) add(path, line, 'SECRET', 'Nghi ngờ lộ khóa bí mật');
    if (
      !/^(?:frontend|backend)\/.*\.(?:tsx?|jsx?|mjs|go)$/.test(path) ||
      !BYPASS.test(text.replace(HOOK_DEPS, ''))
    )
      continue;
    if (path.endsWith('.go') && ENV_SKIP.test(text)) continue;
    add(path, line, 'BYPASS', `Không được lách kiểm tra: ${text.trim().slice(0, 80)}`);
  }
  return problems;
}

export function parseNameStatus(raw) {
  const parts = raw.split('\0').filter(Boolean);
  const out = [];
  for (let i = 0; i + 1 < parts.length; i += 2)
    out.push({ status: parts[i][0], path: parts[i + 1] });
  return out;
}

export function parseAdded(diff) {
  const out = [];
  let path = null;
  let line = 0;
  let inHunk = false;
  for (const row of diff.split('\n')) {
    if (row.startsWith('diff --git')) inHunk = false;
    else if (!inHunk && row.startsWith('+++ '))
      path = row.startsWith('+++ b/') ? row.slice(6).trimEnd() : null;
    else if (row.startsWith('@@')) {
      inHunk = true;
      line = Number(row.match(/\+(\d+)/)?.[1] ?? 1);
    } else if (inHunk && row.startsWith('+') && path)
      out.push({ path, line: line++, text: row.slice(1) });
  }
  return out;
}

const git = (...args) =>
  execFileSync('git', ['-c', 'core.quotepath=off', ...args], {
    cwd: ROOT,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
    stdio: ['ignore', 'pipe', 'pipe'],
  });

// Nội dung file ở mốc so sánh ('' khi chưa có) và ở chỉ mục khi chạy --staged.
export function showAt(ref, path) {
  try {
    return git('show', `${ref}:${path}`);
  } catch {
    return '';
  }
}
export const isStaged = () => process.argv.includes('--staged');
export const baseRef = () =>
  option('base') ? git('merge-base', option('base'), 'HEAD').trim() : 'HEAD';

const option = (name) =>
  process.argv.find((a) => a.startsWith(`--${name}=`))?.slice(name.length + 3);

// Thay đổi so với HEAD (mặc định, gồm file chưa theo dõi), --staged hoặc --base=<nhánh>.
// Trả null khi kho chưa có commit nào.
export function collect({ base = option('base'), only = [] } = {}) {
  const staged = isStaged();
  try {
    git('rev-parse', '--verify', 'HEAD');
  } catch {
    return null;
  }
  const range = base ? [`${base}...HEAD`] : staged ? ['--cached'] : ['HEAD'];
  const opts = [
    '--no-renames',
    '--no-ext-diff',
    '--no-color',
    '--src-prefix=a/',
    '--dst-prefix=b/',
  ];
  const at = only.length ? ['--', ...only] : [];
  const changes = parseNameStatus(git('diff', ...opts, '--name-status', '-z', ...range, ...at));
  const added = parseAdded(git('diff', ...opts, '--unified=0', ...range, ...at));
  if (!base && !staged)
    for (const path of git('ls-files', '--others', '--exclude-standard', '-z', ...at)
      .split('\0')
      .filter((p) => p && statSync(join(ROOT, p)).isFile())) {
      changes.push({ status: 'A', path });
      readFileSync(join(ROOT, path), 'utf8')
        .split('\n')
        .forEach((text, i) => added.push({ path, line: i + 1, text }));
    }
  return { changes, added };
}

function main() {
  const diff = collect();
  if (!diff) {
    console.log('• Chưa có commit đầu tiên nên chưa có mốc so sánh: bỏ qua Git Diff.');
    return 0;
  }
  const config = JSON.parse(
    readFileSync(join(ROOT, '.claude/hooks/config/locked-paths.json'), 'utf8'),
  );
  const allowGovernance = process.env.ALLOW_GOVERNANCE_CHANGE === '1';
  const problems = inspect({ ...diff, config, allowGovernance });
  if (!problems.length) {
    console.log('✓ Git Diff hợp lệ.');
    return 0;
  }
  console.error(problems.map((p) => `${p.file}:${p.line}  [${p.rule}] ${p.message}`).join('\n'));
  return 1;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) process.exit(main());
