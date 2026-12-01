// Khóa kiến trúc Go của backend/: ranh giới module, nơi được dùng pgx / SQL, JSON, biến môi trường.
export function goImports(source) {
  const out = [];
  for (const m of source.matchAll(/(?:^|;)\s*import\s*(?:[\w.]+\s+)?["`]([^"`]+)["`]/gm))
    out.push(m[1]);
  for (const block of source.matchAll(/(?:^|;)\s*import\s*\(([\s\S]*?)\n?\s*\)/gm))
    for (const m of block[1].matchAll(/["`]([^"`\n]+)["`]/g)) out.push(m[1]);
  return out;
}

const SQL =
  /"\s*(?:SELECT\s[^"]*(?:\sFROM\b|")|INSERT\s+INTO\b|UPDATE\s+[\w.]+(?:\s+\w+)?\s+SET\b|DELETE\s+FROM\b|TRUNCATE\s+\w|ALTER\s+TABLE\b)|`\s*(?:--[^\n]*\n\s*)*(?:WITH\s+\w+\s+AS\b|SELECT\s[^`]*\sFROM\b|INSERT\s+INTO\b|UPDATE\s+[\w.]+(?:\s+\w+)?\s+SET\b|DELETE\s+FROM\b|TRUNCATE\s+\w|ALTER\s+TABLE\b)/i;
const GIN_JSON =
  /\b\w+\.(?:(?:Indented|Pure|Secure|Ascii)?JSONP?\((?:http\.Status|\d|status|code)|AbortWithStatusJSON\()|json\.NewEncoder\(\w+\.Writer\)/;
// Nơi được dùng pgx / SQL thô: tầng dữ liệu, lệnh migrate và các ngoại lệ có sẵn.
const DB_OK =
  /^backend\/(?:internal\/platform\/database\/|cmd\/migrate\/|internal\/modules\/chat\/|internal\/modules\/users\/postgres\.go$)/;
// Gói dữ liệu thuần mọi module được import.
const SHARED_MODULES = new Set(['categories']);

export function checkGo(source, file) {
  const path = file.replaceAll('\\', '/');
  const problems = [];
  const add = (rule, message) => problems.push({ file: path, line: 1, rule, message });
  const own = path.match(/internal\/modules\/([^/]+)\//)?.[1];
  const lower = path.match(/internal\/(platform|shared|middleware|jobs|config)\//)?.[1];
  const isTest = path.endsWith('_test.go') || /\/modules\/(\w+)\/\1test\/[^/]+\.go$/.test(path);
  if (isTest) return problems;
  for (const imp of goImports(source)) {
    const target = imp.match(/internal\/modules\/([^/]+)/)?.[1];
    if (own && target && target !== own && !SHARED_MODULES.has(target))
      add('ARCH-MODULE', `Module "${own}" không import module "${target}": dùng shared/contracts`);
    if (lower && target) add('ARCH-PLATFORM', `${lower} không được import modules`);
    if (/jackc\/pgx|^database\/sql/.test(imp) && !DB_OK.test(path))
      add('ARCH-DB', 'pgx chỉ ở platform/database: module dùng *database.DB');
  }
  if (!own) return problems;
  if (SQL.test(source) && !DB_OK.test(path))
    add('ARCH-SQL', 'Không viết SQL thô trong module: dùng Select / Insert / Update / Remove');
  if (/\.Pool\(\)/.test(source) && !DB_OK.test(path))
    add('ARCH-DB', 'DB.Pool() bỏ qua lọc công ty: chỉ chat và users/postgres.go được dùng');
  if (GIN_JSON.test(source)) add('ARCH-JSON', 'Trả JSON qua gói response, không dùng c.JSON');
  if (/\bos\.(?:Getenv|LookupEnv)\(/.test(source))
    add('ARCH-ENV', 'Đọc biến môi trường ở internal/config, module lấy qua Deps.Cfg');
  return problems;
}
