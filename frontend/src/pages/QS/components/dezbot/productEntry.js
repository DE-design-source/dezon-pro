/* Bảng nhập sản phẩm mới của Dezbot - phần không vẽ: dựng dòng từ câu chat (productForm của /assistant/qs/chat) hoặc từ file Excel,
   cột / ô bắt buộc theo ngành và hạng mục, kiểm dòng, ghi vào danh mục qua cùng route với tab Nhập dữ liệu (/product-imports/commit).
   Dòng = {id, raw: {nhãn cột: chữ}, anh, nguon, loi}; dòng bất biến (sửa = object mới) nên kết quả kiểm được nhớ theo dòng. */
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { getState, reloadProducts } from '../../state/store'
import { denyQs } from '../../state/qsAccess'
import { qsConfirm, qsToast } from '../common/dialogs'
import { CB_NG, coSpec_, giaErr_, hmOfNg_, IMP_LOAI, IMP_TRUC, impGon_, ngDB_, specNganh_ } from '../../lib/productFields'
import { qbNorm_ } from '../../lib/format'
import { impDoc_, impVsCheck_, ckTile_ } from '../importer/importActions'
import { impFlat_, impTrungSP_ } from '../importer/importLogic'
import { readB64_ } from '../importer/imgUpload'
import { sessionAdd_ } from '../importer/importStore'
import { impHideLabel, impStrip_, impStripProd_ } from '../products/list/spItems'

export const TEN = 'TÊN SẢN PHẨM'
export const MA = 'MÃ SẢN PHẨM'
export const HM = 'HẠNG MỤC'
export const GIA = 'GIÁ BÁN LẺ'
export const CK = 'CHIẾT KHẤU ĐẠI LÝ (%)'
const DVT = 'ĐƠN VỊ TÍNH'
const TH = 'THƯƠNG HIỆU'
const NCC = 'NHÀ CUNG CẤP'
/* cột chung mọi ngành, luôn hiện và đứng đầu */
const CHUNG = [TEN, MA, HM, TH, NCC, 'DÒNG SẢN PHẨM', GIA, CK]
const VI_DU = '[VÍ DỤ]'      // máy chủ bỏ qua dòng ví dụ của file mẫu
const LO = 50                // số dòng mỗi lần ghi
export const MAX_ROWS = 2000
export const NGANH = IMP_LOAI.filter(x => x[0] !== 'pt')
export const nganhLabel = loai => (NGANH.find(x => x[0] === loai) || ['', ''])[1]

const val = (r, lb) => String(r.raw[lb] == null ? '' : r.raw[lb]).trim()
const khoa = v => String(v || '').normalize('NFC').toLowerCase().replace(/\s+/g, ' ').trim()
let seq = 0
export const newRow = (raw, nguon) => ({ id: 'r' + (++seq), raw: raw || {}, anh: '', nguon: nguon || '', loi: '' })
export const rowEmpty = r => !r.anh && Object.keys(r.raw).every(k => k === HM || !val(r, k))
export const companyKey = () => { const s = getState(); return (s.me ? String(s.me.id || s.me.username || '') : '') + '|' + (s.viewAs || '') }

/* hạng mục đúng tên của ngành ('' = không thuộc ngành) */
export function hmOf(v, loai, specs) {
  if (!loai || !String(v || '').trim()) return ''
  const SP = coSpec_(loai) ? specNganh_(loai, specs) : null
  if (SP) {
    const h = SP.chuanHM(v) || (loai === 'son2' ? SP.chuanHM('Sơn ' + v) : '')
    return h && hmOfNg_(loai, specs).indexOf(h) >= 0 ? h : ''
  }
  return hmOfNg_('den', specs).find(h => qbNorm_(h) === qbNorm_(v)) || ''
}
/* đổi ngành: sửa tên hạng mục về đúng tên của ngành mới, không khớp thì giữ chữ cũ để người dùng chọn lại */
export const applyNganh = (rows, loai, specs) => rows.map(r => {
  const h = hmOf(r.raw[HM], loai, specs)
  return h && h !== r.raw[HM] ? { ...r, raw: { ...r.raw, [HM]: h } } : r
})

const DOAN = [['vs', /bon cau|lavabo|sen (tam|cay|voi)|voi (rua|sen|lavabo)|bon tam|bon tieu|ve sinh/], ['son2', /(^| )son( |$)|dulux|jotun|bot tret|chong tham/],
  [CB_NG, /aptomat|mccb|mcb|rcbo|tu dien|(^| )cb( |$)/], ['ct', /cong tac|o cam/], ['dl', /dieu hoa|may lanh|dien lanh|quat hut/],
  ['gach', /(^| )gach/], ['cua', /(^| )(cua|ban le|khoa cua)( |$)/], ['sp', /(^| )(den|led|downlight|spotlight)( |$)/]]
/* đoán ngành theo chữ khi máy chủ không nhận ra; '' = để người dùng chọn */
function guessNganh(rows, text) {
  const n = {}
  rows.slice(0, 100).forEach(r => {
    const t = qbNorm_([val(r, HM), val(r, 'DÒNG SẢN PHẨM'), val(r, TEN)].join(' ')), d = DOAN.find(x => x[1].test(t))
    if (d) n[d[0]] = (n[d[0]] || 0) + 1
  })
  const top = Object.keys(n).sort((a, b) => n[b] - n[a])[0]
  if (top && n[top] * 2 >= Math.min(rows.length, 100)) return top
  const t = qbNorm_(String(text || '').replace(/[._-]+/g, ' ')), d = DOAN.find(x => x[1].test(t))
  return d ? d[0] : ''
}

/* productForm của máy chủ -> bảng nhập */
export function formFromServer(pf, specs, text) {
  const list = Array.isArray(pf && pf.rows) ? pf.rows : []
  let rows = list.map(x => {
    const raw = {}
    Object.entries((x && x.raw) || {}).forEach(([k, v]) => { if (v != null && String(v).trim()) raw[k] = String(v) })
    return newRow(impStrip_(raw), x && x.nguon)
  })
  if (!rows.length && pf && pf.loai === 'tay') rows = [newRow()]
  const ng = String((pf && pf.nganh) || ''), loai = ng === 'den' ? 'sp' : (nganhLabel(ng) ? ng : guessNganh(rows, text))
  return { loai, rows: applyNganh(rows, loai, specs), fileName: (pf && pf.fileName) || '', canhBao: ((pf && pf.canhBao) || []).map(String) }
}

/* file theo mẫu của tab Nhập dữ liệu: có cột TÊN SẢN PHẨM và phần lớn tiêu đề là nhãn trường */
function isTemplate(headers, specs) {
  const biet = new Set(['NGÀNH HÀNG', 'GIÁ ĐẠI LÝ', 'ẢNH SẢN PHẨM', 'STT'])
  NGANH.forEach(x => impFlat_(x[0], specs).forEach(f => biet.add(f[0])))
  return headers.indexOf(TEN) >= 0 && headers.filter(h => biet.has(h)).length >= Math.max(3, headers.length * 0.6)
}

/* File Excel / CSV -> {form, remaining}. File theo mẫu: đọc như tab Nhập dữ liệu, không tốn lượt trợ lý; file khác: trợ lý đọc */
export async function readProductFile(file, note, tab, specs, signal) {
  const ext = (file.name.split('.').pop() || '').toLowerCase()
  let doc = null
  try {
    doc = await impDoc_(String(await readB64_(file)).split(',')[1], ext, '', specs)
  } catch (e) {
    if (isAbort(e) || (e && e.name === 'QsAuthError')) throw e   // lỗi khác (không có cột Tên sản phẩm...): để trợ lý đọc
  }
  if (signal.aborted) throw new DOMException('Đã huỷ', 'AbortError')
  if (doc && doc.res.count && isTemplate(doc.res.headers || [], specs)) {
    const ps = (doc.res.products || []).map(impStripProd_)
    ckTile_(ps)
    const rows = ps.map(p => {
      const raw = {}
      Object.entries(p._raw || {}).forEach(([k, v]) => { if (k !== 'NGÀNH HÀNG' && k !== 'ẢNH SẢN PHẨM' && String(v == null ? '' : v).trim()) raw[k] = String(v) })
      return newRow(raw, p._sheet || '')
    })
    const loai = doc.nganh || (rows.some(r => hmOf(r.raw[HM], 'sp', specs)) ? 'sp' : guessNganh(rows, note + ' ' + file.name))
    const canhBao = rows.length >= MAX_ROWS ? ['Mỗi lần chỉ đọc tối đa 2.000 sản phẩm đầu của file, phần còn lại (nếu có) hãy tách sang file khác'] : []
    return { form: { loai, rows: applyNganh(rows, loai, specs), fileName: file.name, canhBao } }
  }
  const r = (await api.readProductExcel(file, note, tab, signal)) || {}
  const form = formFromServer(r.productForm, specs, note + ' ' + file.name)
  const cks = form.rows.map(x => ({ _raw: x.raw }))
  if (ckTile_(cks)) form.canhBao = form.canhBao.concat('Cột chiết khấu trong file là dạng phần trăm (0,6 = 60%), đã đổi về số %')
  return { form: { ...form, fileName: file.name }, remaining: r.remaining }
}

/* ───── cột và ô ───── */
/* trường nhập được của ngành (chưa chọn ngành: chỉ cột chung), cột chung đứng đầu */
export function fieldsOf(loai, specs) {
  const all = impFlat_(loai || 'sp', specs).filter(f => f[2] !== 'calc' && !impHideLabel(f[0]))
    .map(f => (!loai && f[0] === HM ? [HM, f[1], 'text', 1] : f))
  const dau = CHUNG.map(lb => all.find(f => f[0] === lb)).filter(Boolean)
  return loai ? dau.concat(all.filter(f => CHUNG.indexOf(f[0]) < 0)) : dau
}
const specOf = (loai, specs) => (coSpec_(loai) ? specNganh_(loai, specs) : null)
/* ô f của dòng r: na = không thuộc hạng mục, req = có dấu *, opts = danh sách chọn */
export function cellOf(f, r, loai, specs) {
  if (f[6] !== 'vs') return { na: false, req: !!f[3], opts: f[0] === HM && loai ? hmOfNg_(coSpec_(loai) ? loai : 'den', specs) : f[4] || [] }
  const SP = specOf(loai, specs), hm = SP ? SP.chuanHM(r.raw[HM] || '') : ''
  if (!hm) return { na: false, req: false, opts: [] }
  return { na: SP.labelsOf(hm).indexOf(f[0]) < 0, req: SP.isReq(hm, f[0]), opts: SP.optsOf(hm, f[0]) }
}
export function colsOf(fields, rows, loai, specs, all) {
  if (all) return fields
  return fields.filter(f => CHUNG.indexOf(f[0]) >= 0 || rows.some(r => val(r, f[0]) || (f[2] !== 'doc' && cellOf(f, r, loai, specs).req)))
}

/* Kiểm 1 dòng: loi = chặn ghi (máy chủ cũng từ chối), do = nhãn ô phải sửa, thieu = trường có * còn trống (hỏi lại, vẫn ghi được) */
const memo = new WeakMap()
export function checkRow(r, loai, specs) {
  const m = memo.get(r)
  if (m && m.loai === loai) return m
  const out = { loai, loi: [], do: {}, thieu: [] }
  if (!val(r, TEN)) { out.loi.push('chưa có tên sản phẩm'); out.do[TEN] = 1 }
  else if (val(r, TEN).indexOf(VI_DU) === 0) { out.loi.push('là dòng ví dụ của file mẫu'); out.do[TEN] = 1 }
  if (loai) {
    if (coSpec_(loai)) {
      const k = impVsCheck_({ _raw: r.raw }, loai, specs)
      out.loi.push(...k.loi)
      Object.assign(out.do, k.thieu)
      if (!k.hm) out.do[HM] = 1
    } else {
      const e = giaErr_(r.raw)
      if (e) { out.loi.push(e); out.do[/^Giá/.test(e) ? GIA : CK] = 1 }
    }
    fieldsOf(loai, specs).forEach(f => { if (f[3] && f[6] !== 'vs' && f[0] !== DVT && f[0] !== TEN && !out.do[f[0]] && !val(r, f[0])) out.thieu.push(f[1]) })
  }
  memo.set(r, out)
  return out
}

/* ───── ghi ───── */
const trungKey = r => [MA, TH, NCC].map(k => khoa(val(r, k))).concat(IMP_TRUC.map(t => impGon_(val(r, t[0])))).join('|')
const nameOf = r => val(r, TEN) + (val(r, MA) ? ' (' + val(r, MA) + ')' : '')

function toProduct(r, loai, fields, specs) {
  const raw = {}
  fields.forEach(f => { const v = val(r, f[0]); if (v && !cellOf(f, r, loai, specs).na) raw[f[0]] = v })
  /* thương hiệu / NCC gõ khác hoa thường so với giá trị đã có: dùng đúng chính tả đã có (như form Nhập dữ liệu) */
  ;[[TH, 'thuongHieu'], [NCC, 'ncc']].forEach(([lb, pk]) => {
    const m = raw[lb] && (getState().products || []).find(p => khoa(p[pk]) === khoa(raw[lb]))
    if (m) raw[lb] = String(m[pk]).trim()
  })
  const ng = coSpec_(loai) ? ngDB_(loai) : 'den'
  raw['NGÀNH HÀNG'] = ng
  return { _raw: impStrip_(raw), _nganh: ng, ten: raw[TEN], ma: raw[MA] || '', hinhAnh: r.anh || '', dvt: raw[DVT] || (loai === 'son2' ? 'Thùng' : '') }
}

/* Hỏi lại rồi ghi các dòng vào danh mục. Trả null (người dùng huỷ / bị chặn, chưa ghi gì) hoặc {xong: dòng đã ghi, them, sua, conLai: dòng lỗi kèm loi} */
export async function saveRows(form, specs, onProgress) {
  if (denyQs('import', 'create')) return null
  if (form.ct !== companyKey()) { qsToast('Đã đổi công ty hoặc tài khoản nên bảng nhập này hết hiệu lực, không ghi gì'); return null }
  const rows = form.rows.filter(r => !rowEmpty(r)), loai = form.loai
  const thieu = rows.filter(r => checkRow(r, loai, specs).thieu.length)
  if (thieu.length && !await qsConfirm({ title: thieu.length + ' sản phẩm còn thiếu thông tin có dấu *', ok: 'Vẫn thêm', huy: 'Nhập tiếp',
    note: 'Vẫn thêm được, bổ sung sau ở Danh sách sản phẩm.', dong: thieu.map(r => (nameOf(r)) + ': ' + checkRow(r, loai, specs).thieu.join(', ')) })) return null
  const fields = fieldsOf(loai, specs), co = {}, trung = []
  rows.forEach(r => {
    const cu = impTrungSP_({ data: r.raw, ma: val(r, MA) }, getState().products)
    if (cu) trung.push(nameOf(r) + ': đã có trong danh mục')
    else if (val(r, MA)) { const k = trungKey(r); if (co[k]) trung.push(nameOf(r) + ': trùng dòng khác trong bảng'); co[k] = 1 }
  })
  if (trung.length && !await qsConfirm({ title: trung.length + ' sản phẩm bị trùng', ok: 'Vẫn lưu (cập nhật đè)', huy: 'Xem lại',
    note: 'Trùng mã và thông số biến thể: lưu có thể CẬP NHẬT ĐÈ lên sản phẩm cũ. Muốn tạo sản phẩm riêng thì đổi mã, màu, kích thước hoặc công suất.', dong: trung })) return null
  if (form.ct !== companyKey()) { qsToast('Đã đổi công ty nên không ghi gì'); return null }

  const xong = [], conLai = []
  let them = 0, sua = 0, dung = ''
  for (let i = 0; i < rows.length; i += LO) {
    const lo = rows.slice(i, i + LO)
    if (!dung && form.ct !== companyKey()) dung = 'Chưa lưu: đã đổi công ty giữa lúc ghi'
    if (dung) { lo.forEach(r => conLai.push({ ...r, loi: dung })); continue }
    onProgress(i, rows.length)
    try {
      const kq = (await api.importCommit(lo.map(r => toProduct(r, loai, fields, specs)))) || {}, bad = {}
      ;(kq.errors || []).forEach(e => { if (e.i != null) bad[e.i] = String(e.error || 'Không lưu được') })
      them += Number(kq.inserted) || 0
      sua += Number(kq.updated) || 0
      lo.forEach((r, k) => {
        if (bad[k] != null) { conLai.push({ ...r, loi: bad[k] }); return }
        xong.push(r)
        sessionAdd_({ ten: val(r, TEN), ma: val(r, MA), thuongHieu: val(r, TH), ncc: val(r, NCC), hinhAnh: r.anh })
      })
    } catch (e) {
      /* máy chủ trả lỗi rõ ràng = chưa ghi lô này; mất kết nối = có thể đã ghi một phần */
      const loi = e && e.status ? String(e.message || 'Không lưu được') : 'Mất kết nối khi lưu, xem lại Danh sách sản phẩm trước khi thêm lại dòng này'
      lo.forEach(r => conLai.push({ ...r, loi }))
      dung = 'Chưa lưu: dừng lại vì lô trước bị lỗi'
    }
  }
  await reloadProducts()
  return { xong, them, sua, conLai }
}
export const rowName = nameOf
