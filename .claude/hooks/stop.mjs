// Claude Code gọi khi chuẩn bị kết thúc lượt. Sai quy tắc => không cho dừng (một lần).
import { spawnSync } from 'node:child_process';
import { ROOT } from './config/build-tokens.mjs';

let input = '';
for await (const chunk of process.stdin) input += chunk;
if (JSON.parse(input || '{}')?.stop_hook_active) process.exit(0);
const opts = { cwd: ROOT, encoding: 'utf8' };
const watched = ['frontend', 'backend', 'infra', '.claude'];
const status = spawnSync('git', ['status', '--porcelain', '--', ...watched], opts);
if (status.status === 0 && !status.stdout.trim()) process.exit(0);
const r = spawnSync(process.execPath, ['.claude/hooks/validate.mjs', '--quick'], opts);
if (r.status !== 0) {
  console.error(
    `node .claude/hooks/validate.mjs --quick thất bại, chưa được coi là hoàn thành:\n${(r.stdout + r.stderr).slice(-6000)}`,
  );
  process.exit(2);
}
