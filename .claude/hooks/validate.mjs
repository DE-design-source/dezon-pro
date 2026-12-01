// Cổng kiểm tra duy nhất. --quick: chỉ kiểm phần đang sửa. --format: tự định dạng file của .claude.
import { spawnSync } from 'node:child_process';
import { existsSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { ROOT } from './config/build-tokens.mjs';

const quick = process.argv.includes('--quick');
const fix = process.argv.includes('--format');
const hooks = join(ROOT, '.claude/hooks');
const frontend = join(ROOT, 'frontend');
const backend = join(ROOT, 'backend');
const node = (...args) => [process.execPath, args, ROOT];
const npm = (script) => ['npm', ['run', '--silent', script], frontend];

// Test Go ghi và xóa dữ liệu: chỉ chấp nhận database thử.
const dbName = process.env.TEST_DATABASE_URL?.match(/\/([^/?]+)(?:\?|$)/)?.[1];
if (process.env.TEST_DATABASE_URL && !/test|tmp/.test(dbName ?? '')) {
  console.error('TEST_DATABASE_URL không trỏ database thử (tên phải chứa test hoặc tmp): dừng.');
  process.exit(1);
}

const changed = (dir) =>
  spawnSync(
    'git',
    ['-c', 'core.quotepath=off', 'status', '--porcelain', '-z', '-uall', '--no-renames', dir],
    { cwd: ROOT, encoding: 'utf8' },
  )
    .stdout.split('\0')
    .filter(Boolean)
    .map((row) => row.slice(3));

// Gói Go chứa file đã đổi (kể cả json nhúng): đi ngược lên thư mục gần nhất có .go.
function goPackages() {
  const out = new Set();
  // Gói nền, spec nhúng, fixture: mọi gói đều dựa vào nên test hết.
  const wide = /^backend\/(?:internal\/(?:shared|platform|server|middleware|config)|tests)\//;
  for (const path of changed('backend')) {
    if (wide.test(path)) return ['./...'];
    let dir = dirname(path);
    const hasGo = (d) =>
      existsSync(join(ROOT, d)) && readdirSync(join(ROOT, d)).some((f) => f.endsWith('.go'));
    while (dir.startsWith('backend/') && !hasGo(dir)) dir = dirname(dir);
    if (dir.startsWith('backend/') && hasGo(dir)) out.add(`./${dir.slice('backend/'.length)}`);
  }
  return [...out];
}

const steps = [
  ['Guard: giao diện QS · kiến trúc · thư viện', ...node(join(hooks, 'guards/run.mjs'))],
  ['Guard: Git Diff', ...node(join(hooks, 'guards/git-diff.mjs'))],
  ['Test của guard', ...node('--test', '.claude/hooks/guards/tests/*.test.mjs')],
  [
    'Định dạng .claude',
    ...node(
      join(hooks, 'node_modules/prettier/bin/prettier.cjs'),
      fix ? '--write' : '--check',
      '--config',
      join(hooks, 'prettier.json'),
      '.claude/**/*.{json,mjs,yml}',
      '!**/package-lock.json',
      '!**/settings.local.json',
    ),
  ],
];
const gofmt = ['Go: gofmt', 'gofmt', ['-l', '.'], backend, (out) => out.trim() === ''];
const vet = ['Go: vet', 'go', ['vet', './...'], backend];
if (quick) {
  if (changed('frontend').length) steps.push(['Build frontend', ...npm('build')]);
  else console.log('• frontend không đổi: bỏ qua build.');
  const packages = goPackages();
  if (changed('backend').length) steps.push(gofmt, vet);
  if (packages.length)
    steps.push([
      'Go: test gói đã sửa',
      'go',
      ['test', '-count=1', '-p', '1', ...packages],
      backend,
    ]);
  else console.log('• backend không đổi gói Go nào: bỏ qua test.');
} else
  steps.push(
    ['Build frontend', ...npm('build')],
    ['Test HR', ...npm('test:hr')],
    gofmt,
    vet,
    ['Go: build', 'go', ['build', './...'], backend],
    ['Go: test', 'go', ['test', '-count=1', '-p', '1', './...'], backend],
  );

const failed = [];
for (const [name, cmd, args, cwd, ok] of steps) {
  const started = Date.now();
  const shell = cmd === 'npm' && process.platform === 'win32';
  const opts = { cwd, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 };
  const r = shell
    ? spawnSync(`${cmd} ${args.join(' ')}`, { ...opts, shell })
    : spawnSync(cmd, args, opts);
  const pass = r.status === 0 && (!ok || ok(r.stdout));
  console.log(`${pass ? '✓' : '✗'} ${name} (${((Date.now() - started) / 1000).toFixed(1)}s)`);
  if (!pass) {
    failed.push(name);
    const out = `${r.stdout ?? ''}${r.stderr ?? ''}${r.error?.message ?? ''}`;
    console.log(out.trim().replace(/^/gm, '    '));
  }
}
console.log(
  failed.length
    ? `\nTHẤT BẠI: ${failed.join(', ')}`
    : `\nĐẠT: ${steps.length}/${steps.length} bước.`,
);
process.exit(failed.length ? 1 : 0);
