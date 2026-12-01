# Quy trình làm việc

Áp dụng cho mọi thay đổi code:

1. Đọc quy tắc liên quan, tài liệu của phần sắp sửa (`backend/docs/`, `docs/`) và module / tab tương tự đã có.
2. Tìm component, hàm, API đã có trước khi viết mới. Làm giao diện: mở tab QS tương ứng làm mẫu trước khi viết CSS.
3. Làm đúng phạm vi yêu cầu; không refactor lan sang chỗ khác.
4. Viết test cho hành vi mới (backend) và thử bằng trình duyệt thật (giao diện, sáng + tối).
5. Chạy `node .claude/hooks/validate.mjs` (nhanh: thêm `--quick`). Chỉ báo "xong" khi các bước đạt; chưa đạt thì báo nguyên văn lỗi,
   nói rõ lỗi nào có sẵn từ trước.
6. Cập nhật roadmap theo [roadmap-sync.md](../docs/roadmap-sync.md).
7. Commit khi người dùng yêu cầu hoặc theo nếp của phiên; không push, không deploy nếu chưa được bảo.

Chức năng mới: skill `new-feature`. Kiểm tra: `/check` hoặc skill `validate`. Hook báo lỗi thì sửa code, không sửa hook.
