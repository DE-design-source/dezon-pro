/* Các bước "Hướng dẫn nhập" (phiếu IT #126), tính lại theo ngành hàng + hạng mục + ô đã điền; hàm thuần (node scripts/check-import-form.mjs).
   Mỗi ô bắt buộc = 1 bước; ô không bắt buộc của 1 khối gom thành 1 bước. at = data-tour hoặc selector của chỗ cần chỉ.
   groups: impGroups_ · vs: vsApply_ · form: importStore.form · an(nhãn): ô bị ẩn theo quyền · co: {combo, bienThe, ghi, bulk} khối được dùng. */
const GOI_Y = {
  'THƯƠNG HIỆU': 'Gõ vài chữ rồi chọn hãng đã có. Hãng mới thì gõ đủ tên, hệ thống tự tạo thêm.',
  'NHÀ CUNG CẤP': 'Nơi bán / báo giá sản phẩm này. Chọn tên đã có để không bị tách thành hai nhà cung cấp.',
  'HẠNG MỤC': 'Chọn trước khi nhập thông số: mỗi hạng mục hiện một bộ thông số riêng ở các khối bên dưới.',
  'DÒNG SẢN PHẨM': 'Loại sản phẩm trong hạng mục.',
  'TÊN SẢN PHẨM': 'Ghi tên như trên báo giá của hãng. Có nhiều biến thể thì ghi tên chung.',
  'MÃ SẢN PHẨM': 'Chép đúng mã trên catalogue. Mã đã có trong danh mục sẽ báo đỏ ngay dưới ô.',
  'GIÁ BÁN LẺ': 'Giá niêm yết, chỉ gõ số. Ví dụ 185000.',
  'CHIẾT KHẤU ĐẠI LÝ (%)': 'Phần trăm hãng chiết khấu, từ 0 đến 100. Giá đại lý tự tính, không phải gõ.',
  'ĐƠN VỊ TÍNH': 'Cái, bộ, mét, thùng... Để trống thì hệ thống lấy đơn vị mặc định của ngành.',
}
const co_ = v => String(v == null ? '' : v).trim() !== ''

export function tourSteps_({ groups, vs, form, an, co }) {
  const F = form || {}, vals = F.vals || {}, V = vs || {}, HM = V.SPEC && V.hm ? V.SPEC.HM[V.hm] : null, mau = (HM && HM.mau) || {}
  // ô bắt buộc điền đủ ở mọi dòng của bảng Biến thể cũng tính là đã nhập (như tdSave_)
  const rows = F.varRows || [], oDong = (r, lb) => (lb === 'MÃ SẢN PHẨM' ? r.ma : lb === 'GIÁ BÁN LẺ' ? r.gia : (r.v || {})[lb])
  const du = lb => co_(vals[lb]) || (!!co.bienThe && rows.length > 0 && rows.every(r => co_(oDong(r, lb))))
  const out = [
    { key: 'nganh', at: '.qsi-hm-wrap', t: 'Chọn ngành hàng', d: 'Bấm ô này để đổi ngành. Chọn đúng ngành thì form mới hiện đúng ô cần nhập.' },
    { key: 'anh', at: '.qsi-dbwrap > .qsi-dbcard', t: 'Thêm ảnh sản phẩm', d: 'Kéo ảnh vào, bấm để chọn file, hoặc dán bằng Ctrl+V. Ảnh đầu tiên là ảnh chính.', ok: !!(F.imgMain || (F.imgList || []).length) },
  ]
  ;(groups || []).forEach(gr => {
    const fs = gr.f.filter(f => f[2] !== 'calc' && !an(f[0]) && (!gr.vs || (V.cho || []).indexOf(f[0]) >= 0))
    const req = f => (f[6] === 'vs' ? !!(V.hm && V.SPEC.isReq(V.hm, f[0])) : !!f[3])
    const ten = f => (f[6] === 'vs' ? V.SPEC.METRIC[f[0]][1] : f[1])
    fs.filter(req).forEach(f => {
      const vd = co_(mau[f[0]]) ? String(mau[f[0]]) : ''
      const goi = f[5] && f[5] !== f[1] ? f[5] : ''
      out.push({ key: 'f:' + f[0], at: 'f:' + f[0], t: 'Nhập ' + ten(f), d: GOI_Y[f[0]] || (f[6] === 'vs' ? 'Thông số bắt buộc của hạng mục ' + V.hm + '.' : ''),
        vd: vd || goi.replace(/^VD:\s*/, ''), req: true, ok: du(f[0]) })
    })
    const opt = fs.filter(f => !req(f))
    if (opt.length) out.push({ key: 'g:' + gr.g, at: 'g:' + gr.g, t: gr.g, d: 'Các ô không bắt buộc, có thông tin nào điền thông tin đó.', ds: opt.map(ten), ok: opt.some(f => co_(vals[f[0]])) })
  })
  if (co.combo) out.push({ key: 'combo', at: 'g:Sản phẩm đi kèm (combo)', t: 'Sản phẩm đi kèm', d: 'Chỉ dùng khi sản phẩm luôn bán chung với món khác. Không có thì bỏ qua.', ok: (F.combo || []).length > 0 })
  if (co.bienThe) out.push({ key: 'bienthe', at: 'g:Biến thể (tuỳ chọn)', t: 'Biến thể', d: co.cb
    ? 'Cùng một dòng CB có nhiều dòng điện định mức (6A, 10A, 16A...): mỗi dòng điện một dòng, kèm mã và giá riêng.'
    : 'Cùng sản phẩm nhưng khác màu, kích thước...: mỗi loại một dòng, kèm mã và giá riêng. Ô để trống lấy theo giá trị chung ở trên.', ok: (F.varRows || []).length > 0 })
  if (co.ghi) out.push({ key: 'ghi', at: 'g:Ghi danh vào dự án', t: 'Ghi danh vào dự án', d: 'Chọn dự án nếu muốn đưa sản phẩm vào bóc tách ngay sau khi lưu.' })
  out.push({ key: 'dua', at: '.qsi-savebar', t: 'Đưa vào danh sách chờ', d: 'Kiểm lại rồi bấm nút xanh. Sản phẩm vào danh sách chờ, chưa lưu vào Database.' })
  out.push({ key: 'luu', at: '.qsi-recent', t: 'Lưu vào Database', d: 'Mở danh sách này, tích sản phẩm rồi bấm "Thêm sản phẩm" để lưu.' + (co.bulk ? ' Có nhiều sản phẩm thì dùng khối nhập từ file Excel ở cuối form.' : '') })
  return out
}
