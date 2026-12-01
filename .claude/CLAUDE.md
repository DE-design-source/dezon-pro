# CLAUDE.md (vibe coding Dezon Pro)

Kiến trúc, lệnh, bất biến của dự án nằm ở [CLAUDE.md gốc](../CLAUDE.md); file này chỉ nói cách làm việc.

- Sản phẩm: `frontend/` (React + Vite, JavaScript), `backend/` (Go + Gin, PostgreSQL), `infra/`, `docs/`. Không tạo file / thư mục khác ở gốc.
- **Tab QS là chuẩn giao diện.** Màu, font, cỡ chữ, bố cục của mọi trang theo `rules/design/`; ảnh người dùng gửi chỉ để tham khảo bố cục.
- Luôn trả lời bằng tiếng Việt.

Claude Code tự nạp mọi file trong `.claude/rules/`:

- `agent/`: quyền hạn, quy trình, tiết kiệm token, nhiều agent
- `code/`: cấu trúc thư mục, đặt tên, cách viết code, API và database
- `design/`: màu, font, bố cục, component dùng chung theo tab QS
- `docs/`: nơi đặt tài liệu, cập nhật roadmap

Lệnh: `/architecture`, `/business-flow`, `/check`.
Skill: `new-feature`, `validate`, `thiet-bi-ve-sinh`, `database-schema-designer`, `diagram-design`.
