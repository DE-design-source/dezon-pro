import { checkAll, format } from './lib.mjs';

const problems = checkAll();
if (problems.length) {
  console.error(problems.map(format).join('\n'));
  console.error(`\n✗ ${problems.length} vi phạm quy tắc.`);
  process.exit(1);
}
console.log('✓ Giao diện theo tab QS, kiến trúc và thư viện đều đúng quy tắc.');
