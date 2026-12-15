/* ═══ CỬA NỘI THẤT (đề mục 3.2.8.2 "Cửa nội thất", cha 3.2.8 "Cửa") — BỘ THÔNG SỐ THEO HẠNG MỤC (nguồn DUY NHẤT) ═══
   Cùng khuôn với gach-spec.js / dl-spec.js. Dùng chung cho form Nhập dữ liệu / modal Sửa SP, file mẫu nhập hàng loạt
   (/api/v1/product-templates/cua), server (map cột DB, lọc thông số khi nhập, cột "Thông tin chính" /
   "Thông số thiết kế" của bảng bóc tách) và trang thông tin SP.
   Bộ trường lấy theo file mẫu An Cường "Du_Lieu_Mau_Cua_Giau_Khuon_An_Cuong.xlsx", 2 sheet = 2 hạng mục:
     · "Cua giau khuon" -> Cửa nội thất: cốt cánh · bề mặt · khung bao · kiểu mở · màu (Biến thể 1-5) + kích thước, ô chờ, độ dày, khe hở...
     · "Phu kien cua giau khuon" -> Phụ kiện cửa: loại · tải trọng · chất liệu · màu (Biến thể 1-4) + kích thước, lỗ khoét, góc mở, độ bền...
   Trường chung của file: Mã SKU = MÃ SẢN PHẨM, Tính năng nổi bật = TÍNH NĂNG, Link hình ảnh = ẢNH SẢN PHẨM, Link Catalogue = LINK DATASHEET
   (ALIAS bên dưới: server đổi tiêu đề file về nhãn khi đọc).
   Nhãn trùng ngành khác trỏ cùng cột: XUẤT XỨ (xuat_xu), THỜI GIAN BẢO HÀNH (thoi_gian_bh, chữ "12 tháng"; số năm vẫn ở BẢO HÀNH (năm)),
   BỀ MẶT HOÀN THIỆN (be_mat), MÀU SẮC (mau_sac), KÍCH THƯỚC PHỦ BÌ (kt_phu_bi), KÍCH THƯỚC LỖ KHOÉT ÂM (kt_lo_khoet),
   CHẤT LIỆU (chat_lieu), PHỤ KIỆN ĐI KÈM (phu_kien), LƯU Ý (luu_y), TRỌNG LƯỢNG (trong_luong); QUY CÁCH ĐÓNG GÓI (cái/hộp) dùng chung nhãn + cột quy_cach của ct (tiêu đề "Quy cách đóng gói" vẫn khớp: phần trong ngoặc được bỏ khi so).
   Cột riêng: bảng product_door_specs (migration 0090).
   bt = các trục biến thể của hạng mục ("Biến thể n" trong file), theo đúng thứ tự file. */
(function (root) {
  'use strict';
  // Nhãn cột (= tiêu đề cột trong file Excel) -> [cột DB, nhãn hiển thị, kiểu, gợi ý nhập]
  var METRIC = {
    'XUẤT XỨ':                 ['xuat_xu', 'Xuất xứ', 'sel', 'VD: Việt Nam'],
    'THỜI GIAN BẢO HÀNH':      ['thoi_gian_bh', 'Thời gian bảo hành', 'sel', 'VD: 12 tháng'],
    // Cửa nội thất
    'CHẤT LIỆU CỐT CÁNH':      ['cot_canh', 'Chất liệu cốt cánh', 'sel', 'VD: MDF lõi xanh chống ẩm'],
    'BỀ MẶT HOÀN THIỆN':       ['be_mat', 'Bề mặt hoàn thiện', 'sel', 'VD: Melamine'],
    'HỆ KHUNG BAO':            ['khung_bao', 'Hệ khung bao', 'sel', 'VD: Khung nhôm định hình âm tường 6063-T5'],
    'KIỂU MỞ':                 ['kieu_mo', 'Kiểu mở', 'sel', 'VD: Mở quay vào trong (Push)'],
    'MÀU SẮC':                 ['mau_sac', 'Màu sắc / Mã màu', 'text', 'VD: Vân gỗ sồi (MS 388 EV)'],
    'KÍCH THƯỚC PHỦ BÌ':       ['kt_phu_bi', 'Kích thước phủ bì', 'text', 'VD: W900 x H2200 (mm)'],
    'KÍCH THƯỚC Ô CHỜ TƯỜNG':  ['kt_o_cho', 'Kích thước ô chờ tường', 'text', 'VD: W920 x H2215 (mm)'],
    'ĐỘ DÀY CÁNH':             ['day_canh', 'Độ dày cánh', 'sel', 'VD: 45mm'],
    'ĐỘ DÀY TƯỜNG ÁP DỤNG':    ['day_tuong', 'Độ dày tường áp dụng', 'sel', 'VD: Tường 100mm'],
    'KHE HỞ KỸ THUẬT':         ['khe_ho', 'Khe hở kỹ thuật', 'text', 'VD: Hông & đỉnh 3mm; Chân cánh 8mm'],
    'TIÊU CHUẨN VẬT LIỆU':     ['tieu_chuan_vl', 'Tiêu chuẩn vật liệu', 'sel', 'VD: Chuẩn E1 An Cường'],
    // Phụ kiện cửa
    'LOẠI PHỤ KIỆN':           ['loai_pk_cua', 'Loại phụ kiện', 'sel', 'VD: Bản lề âm 3D'],
    'TẢI TRỌNG / THÔNG SỐ':    ['tai_trong', 'Tải trọng / Thông số', 'sel', 'VD: 80kg (cho 3 bản lề)'],
    'CHẤT LIỆU':               ['chat_lieu', 'Chất liệu', 'sel', 'VD: Hợp kim kẽm (Zamak)'],
    'KÍCH THƯỚC LỖ KHOÉT ÂM':  ['kt_lo_khoet', 'Kích thước lỗ khoét âm', 'text', 'VD: L112 x W29 x Sâu 21 (mm)'],
    'ĐỘ DÀY CÁNH ÁP DỤNG':     ['day_canh_ad', 'Độ dày cánh áp dụng', 'text', 'VD: Tối thiểu 40 mm'],
    'GÓC MỞ TỐI ĐA':           ['goc_mo', 'Góc mở tối đa', 'sel', 'VD: 180°'],
    'ĐỘ BỀN ĐÓNG MỞ':          ['do_ben_mo', 'Độ bền đóng mở', 'text', 'VD: 200.000 lần đóng mở'],
    // Chung 2 hạng mục
    'PHỤ KIỆN ĐI KÈM':         ['phu_kien', 'Phụ kiện đi kèm', 'text', 'VD: Khung nhôm âm tường, ron giảm chấn EPDM'],
    'LƯU Ý':                   ['luu_y', 'Lưu ý kỹ thuật', 'text', 'VD: Lắp khung nhôm trước khi trát / bả hoàn thiện tường'],
    'QUY CÁCH ĐÓNG GÓI (cái/hộp)': ['quy_cach', 'Quy cách đóng gói', 'text', 'VD: 1 bộ/kiện (Cánh + Khung bao rời)'],
    'TRỌNG LƯỢNG':             ['trong_luong', 'Trọng lượng', 'text', 'VD: 42 kg']
  };
  // Danh sách chọn: lấy theo dòng gợi ý (dòng 2) của file mẫu, tách theo " / "
  var OPT = {
    'XUẤT XỨ': ['Việt Nam', 'Đức', 'Áo', 'Trung Quốc', 'Ý', 'Malaysia'],
    'THỜI GIAN BẢO HÀNH': ['12 tháng', '24 tháng', '36 tháng'],
    'CHẤT LIỆU CỐT CÁNH': ['MDF lõi xanh chống ẩm', 'Nhựa đặc WPB chống nước', 'Honeycomb'],
    'BỀ MẶT HOÀN THIỆN': ['Melamine', 'Laminate Kingdom', 'Lacquered Laminate', 'Veneer'],
    'HỆ KHUNG BAO': ['Khung nhôm định hình âm tường 6063-T5', 'Khung thép mạ kẽm'],
    'KIỂU MỞ': ['Mở quay vào trong (Push)', 'Mở quay ra ngoài (Pull)'],
    'ĐỘ DÀY CÁNH': ['42mm', '45mm'],
    'ĐỘ DÀY TƯỜNG ÁP DỤNG': ['Tường 100mm', 'Tường 200mm', 'Tường 100mm - 200mm', 'Vách thạch cao'],
    'TIÊU CHUẨN VẬT LIỆU': ['E1', 'E2', 'Chuẩn E1 An Cường', 'Chống nước tuyệt đối WPB'],
    'LOẠI PHỤ KIỆN': ['Bản lề âm', 'Khóa từ', 'Tay co âm', 'Chốt âm', 'Chặn cửa'],
    'TẢI TRỌNG / THÔNG SỐ': ['40kg', '60kg', '80kg', '120kg'],
    'CHẤT LIỆU': ['Hợp kim kẽm (Zamak)', 'Inox 304', 'Nhôm đúc'],
    'GÓC MỞ TỐI ĐA': ['180°', 'Không áp dụng']
  };
  // Màu của phụ kiện là màu hoàn thiện kim loại (cửa: mã màu ván, gõ tự do)
  var MAU_PK = ['Đen mờ', 'Bạc mờ', 'Vàng đồng', 'Xám Titan'];
  // Trường CHUNG của mọi SP cửa — cột nào ngoài CHUNG + thông số của hạng mục đều bị bỏ khi nhập
  var CHUNG = ['THƯƠNG HIỆU', 'NHÀ CUNG CẤP', 'HẠNG MỤC', 'DÒNG SẢN PHẨM', 'NHÓM SẢN PHẨM', 'TÊN SẢN PHẨM', 'MÃ SẢN PHẨM',
    'GIÁ BÁN LẺ', 'CHIẾT KHẤU ĐẠI LÝ (%)', 'TÍNH NĂNG', 'BẢO HÀNH (năm)', 'ĐƠN VỊ TÍNH', 'TRẠNG THÁI',
    'LINK DATASHEET', 'THÔNG SỐ KỸ THUẬT', 'HƯỚNG DẪN CÀI ĐẶT', 'FILE BẢN VẼ', 'GHI CHÚ', 'ẢNH SẢN PHẨM', 'NGÀNH HÀNG'];
  /* Tiêu đề cột của file mẫu An Cường khác tên nhãn nhưng cùng 1 thông số: server đổi về nhãn khi đọc file.
     Khoá = tiêu đề đã bỏ dấu, chữ hoa, bỏ phần trong ngoặc ("(Biến thể 1)", "(W x H)"), chỉ giữ chữ / số. */
  var ALIAS = {
    'MA SKU': 'MÃ SẢN PHẨM', 'TINH NANG NOI BAT': 'TÍNH NĂNG', 'LINK CATALOGUE': 'LINK DATASHEET', 'LINK HINH ANH': 'ẢNH SẢN PHẨM',
    'MAU SAC MA MAU': 'MÀU SẮC', 'MAU SAC HOAN THIEN': 'MÀU SẮC', 'LUU Y KY THUAT': 'LƯU Ý'
  };

  // Khối thông số ở trang thông tin SP / form — "Tiếng Anh|Tiếng Việt"
  var KHOI = [['chinh', 'Key Product Info|Thông tin chính'], ['tk', 'Design Specifications|Thông số thiết kế']];

  /* chinh = cột "Thông tin chính" của bảng bóc tách, tk = "Thông số thiết kế"; bt = trục biến thể (Biến thể 1..n của file) */
  function hm(dong, chinh, tk, bt, req, opt, mau) {
    return { kem: [], nhom: { chinh: chinh, tk: tk }, dong: dong, chinh: chinh, tk: tk, bt: bt, req: req, opt: opt, mau: mau };
  }
  function vd(dong, ten, ma, them) {
    return Object.assign({ 'DÒNG SẢN PHẨM': dong, 'TÊN SẢN PHẨM': ten, 'MÃ SẢN PHẨM': ma, 'THƯƠNG HIỆU': 'An Cường', 'ĐƠN VỊ TÍNH': 'Bộ' }, them || {});
  }
  /* Tên hạng mục phải KHÔNG trùng hạng mục ngành khác (ngành đoán theo tên hạng mục). Cả hai thuộc đề mục 3.2.8.2. */
  var HM = {
    'Cửa nội thất': hm(['Cửa giấu khuôn (Flush Door)', 'Cửa kịch trần giấu khuôn', 'Cửa WC giấu khuôn'],
      ['CHẤT LIỆU CỐT CÁNH', 'BỀ MẶT HOÀN THIỆN', 'HỆ KHUNG BAO', 'KIỂU MỞ', 'MÀU SẮC', 'XUẤT XỨ', 'THỜI GIAN BẢO HÀNH'],
      ['KÍCH THƯỚC PHỦ BÌ', 'KÍCH THƯỚC Ô CHỜ TƯỜNG', 'ĐỘ DÀY CÁNH', 'ĐỘ DÀY TƯỜNG ÁP DỤNG', 'KHE HỞ KỸ THUẬT', 'PHỤ KIỆN ĐI KÈM',
        'TIÊU CHUẨN VẬT LIỆU', 'LƯU Ý', 'QUY CÁCH ĐÓNG GÓI (cái/hộp)', 'TRỌNG LƯỢNG'],
      ['CHẤT LIỆU CỐT CÁNH', 'BỀ MẶT HOÀN THIỆN', 'HỆ KHUNG BAO', 'KIỂU MỞ', 'MÀU SẮC'],
      ['KÍCH THƯỚC PHỦ BÌ'], OPT,
      vd('Cửa giấu khuôn (Flush Door)', 'Cửa giấu khuôn An Cường MDF chống ẩm phủ Melamine 900x2200mm', 'AC-CGK-MDF-MEL-9022', {
        'XUẤT XỨ': 'Việt Nam', 'THỜI GIAN BẢO HÀNH': '12 tháng', 'BẢO HÀNH (năm)': 1,
        'TÍNH NĂNG': 'Thiết kế giấu khuôn không nẹp chỉ, mặt cánh đồng phẳng với tường; cốt MDF lõi xanh chống ẩm, hạn chế cong vênh',
        'CHẤT LIỆU CỐT CÁNH': 'MDF lõi xanh chống ẩm', 'BỀ MẶT HOÀN THIỆN': 'Melamine', 'HỆ KHUNG BAO': 'Khung nhôm định hình âm tường 6063-T5',
        'KIỂU MỞ': 'Mở quay vào trong (Push)', 'MÀU SẮC': 'Vân gỗ sồi (MS 388 EV)', 'KÍCH THƯỚC PHỦ BÌ': 'W900 x H2200 (mm)',
        'KÍCH THƯỚC Ô CHỜ TƯỜNG': 'W920 x H2215 (mm)', 'ĐỘ DÀY CÁNH': '45mm', 'ĐỘ DÀY TƯỜNG ÁP DỤNG': 'Tường 100mm - 200mm',
        'KHE HỞ KỸ THUẬT': 'Hông & đỉnh 3mm; Chân cánh 8mm', 'PHỤ KIỆN ĐI KÈM': 'Khung nhôm âm tường, ron giảm chấn EPDM, ke góc liên kết',
        'TIÊU CHUẨN VẬT LIỆU': 'Chuẩn E1 An Cường', 'LƯU Ý': 'Tường trát phẳng sai số ≤ 2mm; dùng tối thiểu 3 bản lề âm 3D',
        'QUY CÁCH ĐÓNG GÓI (cái/hộp)': '1 bộ/kiện (bọc xốp PE & carton)', 'TRỌNG LƯỢNG': '42 kg' })),
    'Phụ kiện cửa': hm(['Bản lề âm 3D', 'Khóa từ âm (Magnetic Lock)', 'Tay co thủy lực âm', 'Chặn cửa nam châm âm sàn'],
      ['LOẠI PHỤ KIỆN', 'TẢI TRỌNG / THÔNG SỐ', 'CHẤT LIỆU', 'MÀU SẮC', 'XUẤT XỨ', 'THỜI GIAN BẢO HÀNH'],
      ['KÍCH THƯỚC PHỦ BÌ', 'KÍCH THƯỚC LỖ KHOÉT ÂM', 'ĐỘ DÀY CÁNH ÁP DỤNG', 'GÓC MỞ TỐI ĐA', 'ĐỘ BỀN ĐÓNG MỞ', 'PHỤ KIỆN ĐI KÈM',
        'LƯU Ý', 'QUY CÁCH ĐÓNG GÓI (cái/hộp)', 'TRỌNG LƯỢNG'],
      ['LOẠI PHỤ KIỆN', 'TẢI TRỌNG / THÔNG SỐ', 'CHẤT LIỆU', 'MÀU SẮC'],
      ['LOẠI PHỤ KIỆN'], Object.assign({}, OPT, { 'MÀU SẮC': MAU_PK }),
      vd('Bản lề âm 3D', 'Bản lề âm 3D cửa giấu khuôn Häfele chịu tải 80kg Đen mờ', 'HF-BL3D-80KG-BLK', {
        'THƯƠNG HIỆU': 'Häfele', 'ĐƠN VỊ TÍNH': 'Cái', 'XUẤT XỨ': 'Đức', 'THỜI GIAN BẢO HÀNH': '24 tháng', 'BẢO HÀNH (năm)': 2,
        'TÍNH NĂNG': 'Lắp âm hoàn toàn vào khung và cánh; căn chỉnh 3 chiều (Cao ±3mm, Ngang ±2mm, Sâu ±1mm)',
        'LOẠI PHỤ KIỆN': 'Bản lề âm 3D', 'TẢI TRỌNG / THÔNG SỐ': '80kg (cho 3 bản lề)', 'CHẤT LIỆU': 'Hợp kim kẽm đúc nguyên khối',
        'MÀU SẮC': 'Đen mờ (Matt Black)', 'KÍCH THƯỚC PHỦ BÌ': 'L112 x W29 x H21 (mm)', 'KÍCH THƯỚC LỖ KHOÉT ÂM': 'L112 x W29 x Sâu 21 (mm)',
        'ĐỘ DÀY CÁNH ÁP DỤNG': 'Tối thiểu 40 mm', 'GÓC MỞ TỐI ĐA': '180°', 'PHỤ KIỆN ĐI KÈM': 'Vít gỗ chuyên dụng, 04 nắp chụp che vít',
        'ĐỘ BỀN ĐÓNG MỞ': '200.000 lần đóng mở', 'LƯU Ý': 'Khoét âm bằng máy CNC để đạt độ chính xác tuyệt đối',
        'QUY CÁCH ĐÓNG GÓI (cái/hộp)': '1 cái/hộp, 20 cái/thùng', 'TRỌNG LƯỢNG': '0.48 kg' }))
  };
  var HANG_MUC = Object.keys(HM);

  function bo_dau(s) {
    return String(s == null ? '' : s).normalize('NFD').replace(/[̀-ͯ]/g, '')
      .replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase().replace(/\s+/g, ' ').trim();
  }
  function chuanHM(v) {
    var k = bo_dau(v); if (!k) return '';
    for (var i = 0; i < HANG_MUC.length; i++) if (bo_dau(HANG_MUC[i]) === k) return HANG_MUC[i];
    return '';
  }
  function hmOf(v) { return HM[chuanHM(v)] || null; }
  var ALL = Object.keys(METRIC);
  function labelsOf(v) { var h = hmOf(v); return h ? h.chinh.concat(h.tk) : ALL.slice(); }
  function gom(k) {
    var out = [];
    HANG_MUC.forEach(function (x) { HM[x][k].forEach(function (lb) { if (out.indexOf(lb) < 0) out.push(lb); }); });
    return out;
  }
  var CHINH_ALL = gom('chinh'), TK_ALL = gom('tk').filter(function (lb) { return CHINH_ALL.indexOf(lb) < 0; });
  function optsOf(v, lb) { var h = hmOf(v); return (h && h.opt[lb]) || OPT[lb] || []; }
  function isReq(v, lb) { var h = hmOf(v); return !!(h && h.req.indexOf(lb) >= 0); }
  // 1 dòng [nhãn, giá trị] cho bảng / panel; get(col) = giá trị thô của cột DB. '@BH' = bảo hành (số năm).
  function dong(lb, get) {
    if (lb === '@BH') { var bh = String(get('bao_hanh_nam') || '').trim(); return bh && bh !== '0' ? ['Bảo hành', bh + ' năm'] : null; }
    var m = METRIC[lb]; if (!m) return null;
    var v = String(get(m[0]) == null ? '' : get(m[0])).trim();
    return v ? [m[1], v] : null;
  }

  var api = { METRIC: METRIC, HM: HM, HANG_MUC: HANG_MUC, ALL: ALL, CHUNG: CHUNG, OPT: OPT, ALIAS: ALIAS, KHOI: KHOI,
    gom: gom, CHINH_ALL: CHINH_ALL, TK_ALL: TK_ALL,
    chuanHM: chuanHM, hmOf: hmOf, labelsOf: labelsOf, optsOf: optsOf, isReq: isReq, dong: dong,
    MUC: 'Cửa nội thất',                          // tên đề mục 3.2.8.2 trên cây
    TEN: 'CỬA NỘI THẤT', VD: '[VÍ DỤ]' };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.CUA_SPEC = api;
})(typeof window !== 'undefined' ? window : this);
