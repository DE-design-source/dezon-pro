---
name: validate
description: Chạy toàn bộ kiểm tra của Dezon Pro (chuẩn giao diện QS, kiến trúc, build frontend, test Go) và sửa lỗi vi phạm. Dùng trước khi báo hoàn thành hoặc khi người dùng muốn kiểm tra code.
---

1. Chạy `node .claude/hooks/validate.mjs`. Không đặt `TEST_DATABASE_URL` trừ khi cần test database, và chỉ trỏ database thử.
2. Bước nào lỗi thì sửa nguyên nhân trong code. Không sửa guard, test hay tài liệu để cho qua.
3. Lỗi `DS-*`: đổi sang biến màu / thang của tab QS (`.claude/rules/design/design-system.md`), không nới thang.
4. Lỗi `LOCKED` trên file người dùng đã yêu cầu sửa: để nguyên và nhờ người dùng tự duyệt khi commit.
5. Test Go hỏng: so với HEAD sạch (worktree riêng) để biết lỗi có sẵn hay do thay đổi mới, và nói rõ. Lỗi có sẵn đã biết trên máy Go 1.27:
   `TestJSCaseBang` (gói `quotations`, bảng Unicode mới hơn bản Node của golden).
6. Chạy lại tới khi đạt, rồi báo số bước đạt. Nếu không đạt được, báo nguyên văn lỗi.
