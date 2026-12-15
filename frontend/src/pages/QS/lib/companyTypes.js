/* Phân loại người dùng (bảng của chủ sản phẩm, 2026-12-15): mỗi công ty trong hệ thống mang một hạng mục.
   Cá nhân = công ty một người; Người dùng cuối (Khách mua hàng) dùng trang riêng cho khách (làm sau).
   Khoá hạng mục lưu ở công ty (trường phanLoai, máy chủ làm sau); nhóm suy từ hạng mục. */
export const CT_GROUPS = [
  { key: 'to-chuc', ten: 'Tổ chức', items: [['ncc', 'Nhà cung cấp'], ['xay-dung', 'Công ty xây dựng'], ['thiet-ke', 'Công ty thiết kế'],
    ['tk-xd', 'Công ty thiết kế xây dựng'], ['cty-khac', 'Công ty (khác)']] },
  { key: 'ca-nhan', ten: 'Cá nhân', items: [['kts', 'Kiến trúc sư'], ['ntk', 'Nhà thiết kế'], ['qs', 'QS (Nhân viên dự toán)']] },
  { key: 'end-user', ten: 'Người dùng cuối', items: [['khach', 'Khách mua hàng']] },
]

export const CT_TYPES = CT_GROUPS.reduce((a, g) => a.concat(g.items.map(([key, ten]) => ({ key, ten, group: g.key, groupTen: g.ten }))), [])

/* Hạng mục theo khoá; null = chưa phân loại / khoá lạ */
export const ctType = key => CT_TYPES.filter(t => t.key === key)[0] || null

export const ctGroup = key => CT_GROUPS.filter(g => g.key === key)[0] || null

/* Nhãn ngắn hiện trên thẻ / cột công ty */
export const ctTypeTen = key => { const t = ctType(key); return t ? t.ten : 'Chưa phân loại' }
