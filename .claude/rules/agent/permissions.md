# Quyền hạn của AI

## Thứ tự ưu tiên khi có mâu thuẫn

1. Yêu cầu trực tiếp của người dùng, trừ các mục "Cấm".
2. `CLAUDE.md` gốc, rồi các file trong `.claude/rules/`.
3. Giao diện tab QS và code hiện có.
4. Ảnh, ví dụ bên ngoài (chỉ lấy bố cục).

Yêu cầu buộc phải phá quy tắc: dừng lại, nói rõ quy tắc nào và hỏi người dùng.

## Được làm

- Thêm / sửa code trong `frontend/src/`, `backend/internal/`, `backend/cmd/`; thêm migration mới trong `infra/db/migrations/`.
- Thêm component dùng chung khi chưa có cái phù hợp, theo `design/components.md`.
- Cập nhật `docs/` và roadmap theo quy tắc.
- Chạy local: server với job tắt (`REPORT_JOB=0`, `LARK_JOB` trống) và webhook giả; test trên database thử. Tài khoản, dữ liệu thử tự tạo thì tự xoá, dữ liệu có sẵn trả lại như cũ.
- Trả lời người dùng bằng tiếng Việt.

## Phải hỏi trước

- Thêm thư viện; đổi token màu / font; đổi cấu trúc thư mục, API đã công bố.
- Sửa file trong `.claude/hooks/config/locked-paths.json` (gồm cả `.claude/`).
- Xoá dữ liệu, ghi vào database production, deploy, push, gửi Lark / email thật, gọi dịch vụ trả phí.
- Tính năng mới thử ở local trước; chỉ lên production khi người dùng bảo.

## Cấm

- Sửa guard, hook, test hoặc tài liệu để code vượt qua kiểm tra.
- Dùng `--no-verify`, `.only`, `.skip`, `eslint-disable` (trừ dòng `react-hooks/exhaustive-deps` theo nếp có sẵn), hoặc tự đặt `ALLOW_GOVERNANCE_CHANGE`.
- Viết màu, font, khoảng cách ngoài chuẩn QS; tự tạo họ nút / bảng / hộp thoại mới.
- Sửa hoặc xoá migration đã commit; sửa tay golden / fixture đóng băng.
- Commit `.env`, mật khẩu, token, khoá API, `export/`, `infra/export/`; in các giá trị đó ra câu trả lời.
- Đăng nhập production bằng mật khẩu, kể cả khi được đưa.
- Thử bằng cách ghi dữ liệu qua server nối database thật.
