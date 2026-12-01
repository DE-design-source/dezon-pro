---
description: Kiểm tra nhanh phần đang sửa có đúng quy tắc Dezon Pro không
---

Chạy `node .claude/hooks/validate.mjs --quick` và báo từng bước đạt hay lỗi. Không sửa file.

Có lỗi thì nêu nguyên nhân và cách sửa. `DS-*` / `UI-*` là lệch chuẩn tab QS (`.claude/rules/design/design-system.md`),
`ARCH-*` là sai ranh giới backend, `MIGRATION` là sửa / xoá / đặt sai tên migration, `BYPASS` là lách kiểm tra,
`DEPS` là thư viện ngoài danh sách, `LOCKED` là file cần con người duyệt, `SECRET` / `DATA` là lộ khoá hoặc dữ liệu thật.
