/* ═══ SƠN NƯỚC TEST · SẢN PHẨM — BỘ THÔNG SỐ THEO TỪNG HẠNG MỤC (nguồn DUY NHẤT, ngành "son2", chỉ bản Go) ═══
   Bản thử của son-spec.js (Sơn nước): CÙNG hạng mục, CÙNG mọi thông số của Sơn nước, thêm khối định mức / độ phủ
   theo file "sơn nước v2.xlsx" của Dezon (khối "Key Product Info"): Phân khúc · Vai trò · Độ phủ min / max ·
   Đơn vị độ phủ · Cơ sở độ phủ · Độ phủ dùng tính · Định mức (/m²) · Đơn vị định mức · Số lớp min / max.
   "ĐỘ PHỦ" cũ ở đây là "Độ phủ gốc (TDS)" (cùng cột do_phu).
   Dùng chung cho:
     · Form Nhập dữ liệu / modal Sửa SP -> chỉ hiện thông số của hạng mục đang chọn
     · File mẫu nhập hàng loạt (GET /api/v1/product-templates/son-nuoc-test) — 1 sheet "San pham" phẳng
     · Server -> map cột DB, lọc thông số khi nhập, ghép cột "Thông tin chính" / "Thông số thiết kế"
   Nhãn TRÙNG với son-spec.js / vs-spec.js thì DÙNG CHUNG cột DB — nhãn là khoá duy nhất toàn hệ thống.
   Cột DB mới (product_paint_specs): infra/db/migrations/0073_son_nuoc_test.sql                    */
(function (root) {
  'use strict';
  // Nhãn cột (cũng là tiêu đề cột trong file Excel) -> [cột DB, nhãn hiển thị, kiểu, gợi ý nhập]
  var METRIC = {
    // ----- Key Product Info (Thông tin chính) -----
    'MÀU SẮC':            ['mau_sac', 'Màu sắc', 'text', 'VD: Màu trắng'],
    'BỀ MẶT HOÀN THIỆN':  ['be_mat', 'Bề mặt hoàn thiện', 'sel', 'VD: Bề mặt bóng'],
    'ĐỘ PHỦ':             ['do_phu', 'Độ phủ gốc (TDS)', 'text', 'VD: 11 - 13 m²/lít/lớp'],
    'THỜI GIAN KHÔ':      ['thoi_gian_kho', 'Thời gian khô', 'text', 'VD: 30 phút (khô bề mặt)'],
    'SỐ LỚP':             ['so_lop', 'Số lớp', 'sel', 'VD: 2'],
    'KÍCH THƯỚC':         ['kich_thuoc', 'Kích thước', 'sel', 'VD: 18L'],
    // ----- Key Product Info: định mức / độ phủ dùng để tính khối lượng (file "sơn nước v2.xlsx") -----
    'PHÂN KHÚC':          ['phan_khuc_son', 'Phân khúc', 'sel', 'VD: Cao cấp'],
    'VAI TRÒ':            ['vai_tro', 'Vai trò', 'sel', 'VD: phủ'],
    'ĐỘ PHỦ MIN':         ['do_phu_min', 'Độ phủ min', 'text', 'VD: 11'],
    'ĐỘ PHỦ MAX':         ['do_phu_max', 'Độ phủ max', 'text', 'VD: 13'],
    'ĐƠN VỊ ĐỘ PHỦ':      ['dv_do_phu', 'Đơn vị độ phủ', 'sel', 'VD: m2/L'],
    'CƠ SỞ ĐỘ PHỦ':       ['co_so_do_phu', 'Cơ sở độ phủ', 'sel', 'VD: Mỗi lớp'],
    'ĐỘ PHỦ DÙNG TÍNH':   ['do_phu_tinh', 'Độ phủ dùng tính', 'text', 'VD: 11'],
    'ĐỊNH MỨC (/M²)':     ['dinh_muc_m2', 'Định mức (/m²)', 'text', 'VD: 0.182'],
    'ĐƠN VỊ ĐỊNH MỨC':    ['dv_dinh_muc', 'Đơn vị định mức', 'sel', 'VD: L/m2'],
    'SỐ LỚP MIN':         ['so_lop_min', 'Số lớp min', 'sel', 'VD: 2'],
    'SỐ LỚP MAX':         ['so_lop_max', 'Số lớp max', 'sel', 'VD: 2'],
    // ----- IX. Các tính chất vật lý và hoá học -----
    'TRẠNG THÁI VẬT LÝ':  ['trang_thai_vat_ly', 'Trạng thái vật lý', 'sel', 'VD: Chất lỏng'],
    'MÙI':                ['mui', 'Mùi', 'text', 'VD: Đặc tính'],
    'NGƯỠNG VỀ MÙI':      ['nguong_mui', 'Ngưỡng về mùi', 'text', 'VD: Không có sẵn'],
    'ĐỘ PH':              ['do_ph', 'pH', 'text', 'VD: 9'],
    'ĐIỂM CHẢY / ĐÔNG':   ['diem_dong', 'Điểm chảy/điểm đông', 'text', 'VD: Không có sẵn'],
    'ĐIỂM SÔI':           ['diem_soi', 'Điểm sôi, điểm sôi ban đầu, và dải sôi', 'text', 'VD: 100°C (212°F)'],
    'ĐIỂM BÙNG CHÁY':     ['diem_bung_chay', 'Điểm bùng cháy', 'text', 'VD: Cốc đậy kín: Không áp dụng'],
    'KHẢ NĂNG CHÁY':      ['kha_nang_chay', 'Khả năng cháy', 'text', 'VD: Không có sẵn'],
    'GIỚI HẠN NỔ':        ['gioi_han_no', 'Giới hạn nổ dưới và trên', 'text', 'VD: Thấp hơn 2.6%'],
    'ÁP SUẤT HÓA HƠI':    ['ap_suat_hoa_hoi', 'Áp suất hóa hơi', 'text', 'VD: Không có sẵn'],
    'MẬT ĐỘ HƠI':         ['mat_do_hoi', 'Mật độ hơi tương đối', 'text', 'VD: Không có sẵn'],
    'MẬT ĐỘ TƯƠNG ĐỐI':   ['mat_do_tuong_doi', 'Mật độ tương đối', 'text', 'VD: 1.195'],   // khác "mật độ HƠI tương đối" (bảng IX của SDS)
    'ĐỘ HÒA TAN TRONG NƯỚC': ['do_hoa_tan', 'Độ hòa tan trong nước', 'text', 'VD: Không có sẵn'],
    'TÍNH DẺO':           ['tinh_deo', 'Tính dẻo', 'text', 'VD: 2477 mm²/s ở nhiệt độ phòng'],
    'ĐẶC TÍNH HẠT':       ['dac_tinh_hat', 'Đặc tính hạt', 'text', 'VD: Không có sẵn'],
    'LƯU Ý':              ['luu_y', 'Lưu ý', 'text', 'VD: Không thi công khi bề mặt còn ẩm']
  };

  var BE_MAT = ['Bề mặt bóng', 'Siêu bóng', 'Bóng mờ', 'Bán bóng', 'Mờ', 'Siêu mờ'];
  var QUY_CACH = ['0.75L', '0.8L', '1L', '2.5L', '3L', '5L', '15L', '17L', '18L', '20L', '25kg', '40kg'];
  var SO_LOP = ['1', '2', '3'];
  var TRANG_THAI_VL = ['Chất lỏng', 'Bột', 'Sệt'];
  // Khối tính chất lý hoá dùng chung cho mọi hạng mục sơn (theo mục IX của bảng dữ liệu an toàn)
  // Thứ tự + cách chia khối theo ĐÚNG file "sơn nước.xlsx" của Dezon: Màu sắc nằm ở khối IX (sau Trạng thái vật lý),
  // khối Key Product Info chỉ có Bề mặt · Độ phủ · Thời gian khô · Số lớp · Kích thước.
  var LY_HOA = ['TRẠNG THÁI VẬT LÝ', 'MÀU SẮC', 'MÙI', 'NGƯỠNG VỀ MÙI', 'ĐỘ PH', 'ĐIỂM CHẢY / ĐÔNG', 'ĐIỂM SÔI',
    'ĐIỂM BÙNG CHÁY', 'KHẢ NĂNG CHÁY', 'GIỚI HẠN NỔ', 'ÁP SUẤT HÓA HƠI', 'MẬT ĐỘ HƠI', 'MẬT ĐỘ TƯƠNG ĐỐI',
    'ĐỘ HÒA TAN TRONG NƯỚC', 'TÍNH DẺO', 'ĐẶC TÍNH HẠT', 'LƯU Ý'];
  var PHAN_KHUC = ['Phổ thông', 'Trung cấp', 'Cao cấp', 'Siêu cao cấp'];
  var VAI_TRO = ['lót', 'phủ', 'bả', 'chống thấm', 'dung môi'];
  var DV_DO_PHU = ['m2/L', 'm2/kg'];
  var CO_SO_DO_PHU = ['Mỗi lớp', 'Tổng các lớp'];
  var DV_DINH_MUC = ['L/m2', 'kg/m2'];
  // Khối định mức / độ phủ (thêm so với Sơn nước), nối sau CHINH của Sơn nước
  var DINH_MUC = ['PHÂN KHÚC', 'VAI TRÒ', 'ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐƠN VỊ ĐỘ PHỦ', 'CƠ SỞ ĐỘ PHỦ', 'ĐỘ PHỦ DÙNG TÍNH',
    'ĐỊNH MỨC (/M²)', 'ĐƠN VỊ ĐỊNH MỨC', 'SỐ LỚP MIN', 'SỐ LỚP MAX'];
  // Thông số chỉ có nghĩa với lớp sơn (độ phủ, định mức, số lớp): dung môi / phụ gia bỏ cả khối này
  var DINH_MUC_LOP = ['ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐƠN VỊ ĐỘ PHỦ', 'CƠ SỞ ĐỘ PHỦ', 'ĐỘ PHỦ DÙNG TÍNH',
    'ĐỊNH MỨC (/M²)', 'ĐƠN VỊ ĐỊNH MỨC', 'SỐ LỚP MIN', 'SỐ LỚP MAX'];
  // Thứ tự nhập (form, file mẫu) = thứ tự khối Key Product Info của file v2 (KPI bên dưới); "SỐ LỚP" cũ của Sơn nước xếp cuối
  var CHINH = ['BỀ MẶT HOÀN THIỆN', 'ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐƠN VỊ ĐỘ PHỦ', 'CƠ SỞ ĐỘ PHỦ', 'ĐỘ PHỦ DÙNG TÍNH',
    'ĐỊNH MỨC (/M²)', 'ĐƠN VỊ ĐỊNH MỨC', 'ĐỘ PHỦ', 'THỜI GIAN KHÔ', 'SỐ LỚP MIN', 'SỐ LỚP MAX', 'KÍCH THƯỚC',
    'PHÂN KHÚC', 'VAI TRÒ', 'SỐ LỚP'];
  // Bố cục hiển thị theo ĐÚNG file "sơn nước v2.xlsx" ("@HẠNG MỤC" = hạng mục của SP, không phải thông số):
  //   KPI  = khối Key Product Info trên trang thông tin SP (hiện cả dòng trống)
  //   TTC  = cột "Thông tin chính" ở Bóc tách / báo giá
  //   TSKT = cột "Thông số kỹ thuật" ở Bóc tách / báo giá; DV = nhãn đơn vị in liền sau giá trị
  var KPI = ['BỀ MẶT HOÀN THIỆN', 'ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐƠN VỊ ĐỘ PHỦ', 'CƠ SỞ ĐỘ PHỦ', 'ĐỘ PHỦ DÙNG TÍNH',
    'ĐỊNH MỨC (/M²)', 'ĐƠN VỊ ĐỊNH MỨC', 'ĐỘ PHỦ', 'THỜI GIAN KHÔ', 'SỐ LỚP MIN', 'SỐ LỚP MAX', 'KÍCH THƯỚC',
    '@HẠNG MỤC', 'PHÂN KHÚC', 'VAI TRÒ'];
  var TTC = ['PHÂN KHÚC', '@HẠNG MỤC', 'KÍCH THƯỚC', 'VAI TRÒ', 'BỀ MẶT HOÀN THIỆN'];
  var TSKT = ['ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐỊNH MỨC (/M²)', 'ĐỘ PHỦ', 'SỐ LỚP MIN', 'SỐ LỚP MAX', 'THỜI GIAN KHÔ',
    'MÙI', 'NGƯỠNG VỀ MÙI', 'ĐỘ PH', 'ĐIỂM CHẢY / ĐÔNG', 'ĐIỂM SÔI', 'ĐIỂM BÙNG CHÁY', 'KHẢ NĂNG CHÁY', 'GIỚI HẠN NỔ',
    'ÁP SUẤT HÓA HƠI', 'MẬT ĐỘ HƠI', 'ĐỘ HÒA TAN TRONG NƯỚC', 'TÍNH DẺO', 'ĐẶC TÍNH HẠT',
    // trường cũ của Sơn nước không có trong file v2: chỉ hiện khi có giá trị
    'TRẠNG THÁI VẬT LÝ', 'MẬT ĐỘ TƯƠNG ĐỐI', 'LƯU Ý'];
  // Riêng cột "Thông số kỹ thuật" trên bảng Bóc tách: chỉ 7 trường này; nơi khác (thông tin SP, báo giá...) vẫn theo TSKT đủ
  var TSKT_BT = ['ĐỘ PHỦ MIN', 'ĐỘ PHỦ MAX', 'ĐỊNH MỨC (/M²)', 'ĐỘ PHỦ', 'SỐ LỚP MIN', 'SỐ LỚP MAX', 'THỜI GIAN KHÔ'];
  var DV = { 'ĐỘ PHỦ MIN': 'ĐƠN VỊ ĐỘ PHỦ', 'ĐỘ PHỦ MAX': 'ĐƠN VỊ ĐỘ PHỦ', 'ĐỊNH MỨC (/M²)': 'ĐƠN VỊ ĐỊNH MỨC' };
  var OPT_CHUNG = { 'BỀ MẶT HOÀN THIỆN': BE_MAT, 'KÍCH THƯỚC': QUY_CACH, 'SỐ LỚP': SO_LOP,
    'TRẠNG THÁI VẬT LÝ': TRANG_THAI_VL, 'PHÂN KHÚC': PHAN_KHUC, 'VAI TRÒ': VAI_TRO, 'ĐƠN VỊ ĐỘ PHỦ': DV_DO_PHU,
    'CƠ SỞ ĐỘ PHỦ': CO_SO_DO_PHU, 'ĐƠN VỊ ĐỊNH MỨC': DV_DINH_MUC, 'SỐ LỚP MIN': SO_LOP, 'SỐ LỚP MAX': SO_LOP };

  function bo(ds, thua) { return ds.filter(function (x) { return (thua || []).indexOf(x) < 0; }); }
  function hm(mau, them) {
    them = them || {};
    return { kem: them.kem || [],
      chinh: bo(CHINH, them.boChinh), tk: bo(LY_HOA, them.boTk),
      req: them.req || ['MÀU SẮC', 'ĐỘ PHỦ', 'KÍCH THƯỚC'],
      opt: OPT_CHUNG, mau: mau };
  }
  // Ví dụ khối định mức: [phân khúc, vai trò, độ phủ min, max, đơn vị, cơ sở, độ phủ dùng tính, định mức, đơn vị định mức, số lớp min, max]
  function dm(mau, v) {
    DINH_MUC.forEach(function (lb, i) { if (v[i] != null) mau[lb] = v[i]; });
    return mau;
  }
  /* Mỗi hạng mục: chinh = khối "Key Product Info (Thông tin chính)", tk = "Thông số thiết kế"
     (ở sơn nước là khối tính chất lý hoá), req = bắt buộc, opt = danh sách chọn, mau = dòng ví dụ. */
  var HM = {
    'Sơn nội thất': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn nội thất', 'TÊN SẢN PHẨM': 'Sơn nội thất Dulux EasyClean Lau Chùi Hiệu Quả',
      'MÃ SẢN PHẨM': 'Dulux EasyClean', 'MÀU SẮC': 'Màu trắng', 'BỀ MẶT HOÀN THIỆN': 'Mờ',
      'ĐỘ PHỦ': 'Lên đến 14 m²/lít/lớp', 'THỜI GIAN KHÔ': '30 phút', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '18L',
      'TRẠNG THÁI VẬT LÝ': 'Chất lỏng', 'GIÁ BÁN LẺ': 2150000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Cao cấp', 'phủ', '12', '14', 'm2/L', 'Mỗi lớp', '12', '0.167', 'L/m2', '2', '2'])),
    'Sơn ngoại thất': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn ngoại thất', 'TÊN SẢN PHẨM': 'Sơn ngoại thất Dulux Weathershield Royal Shine',
      'MÃ SẢN PHẨM': 'Dulux Weathershield Royal Shine', 'MÀU SẮC': 'Màu trắng', 'BỀ MẶT HOÀN THIỆN': 'Bề mặt bóng',
      'ĐỘ PHỦ': 'Lên đến 13 m²/lít/lớp', 'THỜI GIAN KHÔ': '30 phút', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '18L',
      'TRẠNG THÁI VẬT LÝ': 'Chất lỏng', 'ĐỘ PH': '9', 'ĐIỂM SÔI': '100°C (212°F)',
      'MẬT ĐỘ HƠI': 'Không có sẵn', 'MẬT ĐỘ TƯƠNG ĐỐI': '1.195', 'TÍNH NĂNG': '• Chống nấm mốc\n• Chống bám bụi\n• Bề mặt sáng đẹp\n• Sắc màu bền đẹp',
      'GIÁ BÁN LẺ': 2890000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Siêu cao cấp', 'phủ', '11', '13', 'm2/L', 'Mỗi lớp', '11', '0.182', 'L/m2', '2', '2'])),
    'Sơn lót': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn lót', 'TÊN SẢN PHẨM': 'Sơn lót chống kiềm nội thất',
      'MÃ SẢN PHẨM': 'Maxilite Primer', 'MÀU SẮC': 'Màu trắng', 'BỀ MẶT HOÀN THIỆN': 'Mờ',
      'ĐỘ PHỦ': 'Lên đến 12 m²/lít/lớp', 'THỜI GIAN KHÔ': '1 giờ', 'SỐ LỚP': '1', 'KÍCH THƯỚC': '18L',
      'GIÁ BÁN LẺ': 1250000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Trung cấp', 'lót', '10', '12', 'm2/L', 'Mỗi lớp', '10', '0.1', 'L/m2', '1', '1'])),
    'Sơn chống thấm': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn chống thấm', 'TÊN SẢN PHẨM': 'Chống thấm pha xi măng',
      'MÃ SẢN PHẨM': 'Weathershield Waterproof', 'MÀU SẮC': 'Màu trắng', 'ĐỘ PHỦ': 'Lên đến 6 m²/lít/lớp',
      'THỜI GIAN KHÔ': '2 giờ', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '20L', 'GIÁ BÁN LẺ': 2450000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Cao cấp', 'chống thấm', '5', '6', 'm2/L', 'Mỗi lớp', '5', '0.4', 'L/m2', '2', '2'])),
    'Sơn dầu': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn dầu cho gỗ và kim loại', 'TÊN SẢN PHẨM': 'Sơn dầu cho gỗ và kim loại Maxilite từ Dulux',
      'MÃ SẢN PHẨM': 'A360', 'MÀU SẮC': 'Màu trắng', 'BỀ MẶT HOÀN THIỆN': 'Bề mặt bóng',
      'ĐỘ PHỦ': 'Lên đến 12 m²/lít/lớp', 'THỜI GIAN KHÔ': '6 giờ', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '5L',
      'TRẠNG THÁI VẬT LÝ': 'Chất lỏng', 'GIÁ BÁN LẺ': 546000, 'ĐƠN VỊ TÍNH': 'Lon' }, ['Phổ thông', 'phủ', '10', '12', 'm2/L', 'Mỗi lớp', '10', '0.2', 'L/m2', '2', '2'])),
    'Bả matit': hm(dm({ 'DÒNG SẢN PHẨM': 'Bả matit', 'TÊN SẢN PHẨM': 'Bột bả nội thất',
      'MÃ SẢN PHẨM': 'Dulux Skimcoat', 'MÀU SẮC': 'Màu trắng', 'ĐỘ PHỦ': 'Lên đến 2 m²/kg/lớp',
      'THỜI GIAN KHÔ': '2 giờ', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '40kg', 'TRẠNG THÁI VẬT LÝ': 'Bột',
      'GIÁ BÁN LẺ': 320000, 'ĐƠN VỊ TÍNH': 'Bao' }, ['Phổ thông', 'bả', '1.5', '2', 'm2/kg', 'Mỗi lớp', '1.5', '1.333', 'kg/m2', '2', '2']),
      // bột bả không có độ bóng bề mặt
      { req: ['MÀU SẮC', 'KÍCH THƯỚC'], boChinh: ['BỀ MẶT HOÀN THIỆN'] }),
    'Sơn hiệu ứng': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn hiệu ứng', 'TÊN SẢN PHẨM': 'Sơn hiệu ứng bê tông',
      'MÃ SẢN PHẨM': 'Effect Concrete', 'MÀU SẮC': 'Xám bê tông', 'BỀ MẶT HOÀN THIỆN': 'Siêu mờ',
      'ĐỘ PHỦ': 'Lên đến 5 m²/lít/lớp', 'THỜI GIAN KHÔ': '1 giờ', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '5L',
      'GIÁ BÁN LẺ': 3200000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Cao cấp', 'phủ', '4', '5', 'm2/L', 'Mỗi lớp', '4', '0.5', 'L/m2', '2', '2'])),
    'Sơn sàn epoxy': hm(dm({ 'DÒNG SẢN PHẨM': 'Sơn sàn epoxy', 'TÊN SẢN PHẨM': 'Sơn sàn epoxy hệ lăn',
      'MÃ SẢN PHẨM': 'KCC ET5660', 'MÀU SẮC': 'Xám xanh', 'BỀ MẶT HOÀN THIỆN': 'Bề mặt bóng',
      'ĐỘ PHỦ': 'Lên đến 8 m²/lít/lớp', 'THỜI GIAN KHÔ': '6 giờ', 'SỐ LỚP': '2', 'KÍCH THƯỚC': '20L',
      'GIÁ BÁN LẺ': 4200000, 'ĐƠN VỊ TÍNH': 'Bộ' }, ['Cao cấp', 'phủ', '6', '8', 'm2/L', 'Mỗi lớp', '6', '0.333', 'L/m2', '2', '2'])),
    'Dung môi & phụ gia': hm(dm({ 'DÒNG SẢN PHẨM': 'Dung môi', 'TÊN SẢN PHẨM': 'Dung môi pha sơn epoxy',
      'MÃ SẢN PHẨM': 'Thinner EP', 'MÀU SẮC': 'Trong suốt', 'KÍCH THƯỚC': '5L', 'TRẠNG THÁI VẬT LÝ': 'Chất lỏng',
      'GIÁ BÁN LẺ': 450000, 'ĐƠN VỊ TÍNH': 'Thùng' }, ['Phổ thông', 'dung môi']),
      // dung môi / phụ gia không phải lớp sơn: bỏ độ phủ · thời gian khô · số lớp · bề mặt · khối định mức (giữ phân khúc, vai trò)
      { req: ['KÍCH THƯỚC'], boChinh: ['BỀ MẶT HOÀN THIỆN', 'ĐỘ PHỦ', 'THỜI GIAN KHÔ', 'SỐ LỚP'].concat(DINH_MUC_LOP) })
  };
  var HANG_MUC = Object.keys(HM);
  // Trường CHUNG của mọi SP sơn nước test — cột nào ngoài CHUNG + thông số của hạng mục đều bị bỏ khi nhập
  var CHUNG = ['THƯƠNG HIỆU', 'NHÀ CUNG CẤP', 'HẠNG MỤC', 'DÒNG SẢN PHẨM', 'NHÓM SẢN PHẨM', 'TÊN SẢN PHẨM', 'MÃ SẢN PHẨM',
    'GIÁ BÁN LẺ', 'CHIẾT KHẤU ĐẠI LÝ (%)', 'TÍNH NĂNG', 'BẢO HÀNH (năm)', 'ĐƠN VỊ TÍNH', 'TRẠNG THÁI',
    'LINK DATASHEET', 'THÔNG SỐ KỸ THUẬT', 'HƯỚNG DẪN CÀI ĐẶT', 'FILE BẢN VẼ', 'GHI CHÚ', 'ẢNH SẢN PHẨM', 'NGÀNH HÀNG'];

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
  function optsOf(v, lb) { var h = hmOf(v); return (h && h.opt[lb]) || []; }
  function isReq(v, lb) { var h = hmOf(v); return !!(h && h.req.indexOf(lb) >= 0); }

  var api = { METRIC: METRIC, HM: HM, HANG_MUC: HANG_MUC, ALL: ALL, CHUNG: CHUNG,
    gom: gom, CHINH_ALL: CHINH_ALL, TK_ALL: TK_ALL, KPI: KPI, TTC: TTC, TSKT: TSKT, TSKT_BT: TSKT_BT, DV: DV,
    chuanHM: chuanHM, hmOf: hmOf, labelsOf: labelsOf, optsOf: optsOf, isReq: isReq,
    MUC: 'Sơn test',                              // giá trị dòng "Hạng mục" trên bảng dự toán / trang thông tin SP
    TEN_TK: 'Các tính chất vật lý và hóa học và đặc tính an toàn',   // Sơn test bỏ số "IX." (Sơn nước giữ)
    VD: '[VÍ DỤ]' };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.SON2_SPEC = api;
})(typeof window !== 'undefined' ? window : this);
