# Vibe coding Dezon Pro

```
dezon-pro/
├─ CLAUDE.md         kiến trúc, lệnh, bất biến của dự án
├─ .claude/          vibe coding
│  ├─ CLAUDE.md      cách làm việc · AGENTS.md dành cho AI khác
│  ├─ commands/      architecture · business-flow · check
│  ├─ rules/
│  │  ├─ agent/      permissions · workflow · token · multi-agent
│  │  ├─ code/       folder-structure · naming-conventions · coding-rules · api-rules
│  │  ├─ design/     design-system · ui-rules · components  (chuẩn: tab QS)
│  │  └─ docs/       docs-placement · roadmap-sync
│  ├─ skills/        new-feature · validate · thiet-bi-ve-sinh · database-schema-designer · diagram-design
│  ├─ hooks/         kiểm tra tự động (không cần mở hằng ngày)
│  └─ settings.json
├─ frontend/         React + Vite
├─ backend/          Go + Gin
├─ infra/            database, Docker, triển khai
└─ docs/             tài liệu
```

## Muốn sửa gì thì vào đâu

| Muốn đổi | File |
| --- | --- |
| Quyền hạn của AI | `.claude/rules/agent/permissions.md` |
| Cách viết code, đặt tên, API | `.claude/rules/code/` |
| Quy tắc giao diện, component | `.claude/rules/design/` |
| Giá trị màu | Khối `.qs-page` trong `frontend/src/pages/QS/QS.css`, rồi chạy `build-tokens.mjs` |
| Thang cỡ chữ, khoảng cách, bo góc | `.claude/hooks/config/tokens.json` |
| Thư viện được phép dùng | `.claude/hooks/config/allowed-deps.json` |
| File bị khoá | `.claude/hooks/config/locked-paths.json` |

## Lệnh (chạy tại gốc dự án)

| Lệnh | Việc |
| --- | --- |
| `cd .claude/hooks` rồi `npm install` | Cài công cụ kiểm tra, một lần sau khi tải dự án về (đồng thời bật git hook) |
| `node .claude/hooks/validate.mjs` | Kiểm tra đầy đủ: guard, build frontend, test HR, gofmt, vet, build, test Go |
| `node .claude/hooks/validate.mjs --quick` | Chỉ kiểm phần đang sửa (Claude tự chạy cuối mỗi lượt) |
| `node .claude/hooks/config/build-tokens.mjs` | Chép lại màu từ QS.css vào `tokens.json` sau khi đã duyệt đổi màu |

Guard giao diện chỉ xét **khai báo mới** so với commit gần nhất; giá trị cũ trên cùng dòng không bị báo lại.
Muốn guard chạy cả lúc commit / push: `npm install` trong `.claude/hooks` (đặt `core.hooksPath`). Trên Linux / macOS cần `git update-index --chmod=+x .claude/hooks/git-hooks/*`.

Muốn đổi file bị khoá: con người tự chạy commit với `ALLOW_GOVERNANCE_CHANGE=1`.

Dùng GitHub: chép `.claude/hooks/ci/validate.yml` vào `.github/workflows/` để bật kiểm tra trên pull request; gắn nhãn `governance-approved` khi duyệt đổi file bị khoá.
