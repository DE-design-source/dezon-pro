/* Trạng thái form Nhập công tác Phần thô (S._ctPending / S._ctPendEdit / S._ctSessionAdded / S._ctGhi / S._ctGrp.imp / S._imgMain /
   S._imgList / S._committing của bản gốc, PUB/nhap.js:872-1025), giữ ở cấp module như importStore: rời tab / rời /qs rồi quay lại vẫn còn
   form đang gõ, danh sách chờ, danh sách vừa lưu. Đổi tài khoản / công ty xem hoặc đăng xuất thì xoá sạch (cùng khoá với importStore).
   Số công tác đang chờ ghi sang importStore.ctPendingN để cảnh báo rời trang (beforeunload ở ImportTab). */
import { useSyncExternalStore } from 'react'
import { getState as qsGet, subscribe as qsSub } from '../../../state/store'
import { money, ptN, ptR2, ptMoneyN_ } from '../../../lib/format.js'
import { ptLoaiGop_, ptDgntTuCost_, ptDgTuMk_, ptMkTuDg_, ptMkPct_ } from '../../../lib/phantho.js'
import { impSet } from '../importStore'

let formSeq = 0
const s_ = v => (v == null ? '' : String(v))
const pctS_ = n => String(n).replace('.', ',')
const empRows = () => [{ k: '', v: '' }]
const tien_ = n => (n ? money(n) : '')

/* Mô tả · việc con (thongSo): mỗi dòng 1 việc con, dòng "## ..." mở 1 đề mục lớn (không bắt buộc).
   Dòng thụt vào / dạng "Nhãn: giá trị" vẫn là 1 dòng việc con riêng, giữ nguyên chữ. */
export function moTaParse_(txt) {
  const out = []; let cur = null
  String(txt || '').split(/\r?\n/).forEach(raw => {
    const l = raw.trim(); if (!l) return
    const m = l.match(/^##\s*(.*)$/)
    if (m) { cur = { t: m[1].trim(), rows: [] }; out.push(cur); return }
    if (!cur) { cur = { t: '', rows: [] }; out.push(cur) }
    cur.rows.push({ k: '', v: l })
  })
  out.forEach(g => { if (!g.rows.length) g.rows.push({ k: '', v: '' }) })
  return out
}
export function moTaText_(grps) {
  const out = []
  for (const g of grps || []) {
    const rows = (g.rows || []).map(r => String(r.v || '').replace(/\s*\r?\n\s*/g, ' ').trim()).filter(Boolean)
    const t = String(g.t || '').trim()
    if (!t && !rows.length) continue
    // nhóm đầu không đề mục = việc con: ghi "## Thông tin chính" như file nhập, để panel Bóc tách và cột Mô tả hiểu giống nhau
    if (t) out.push('## ' + t)
    else if (!out.length) out.push('## Thông tin chính')
    rows.forEach(r => out.push(r))
  }
  return out.join('\n')
}

/* Giá theo bảng Phần thô của Bóc tách (ptEdit, lib/phantho.js): Giá cost × (1 − CK nhà thầu) = Giá đại lý;
   Giá đại lý × (1 + LN/giá vốn mục tiêu) = Đơn giá (MROUND 1000); Đơn giá × (1 − CK khách) = Đơn giá sau CK (chỉ xem).
   Gõ Giá đại lý (khi có Giá cost) -> tính lại CK nhà thầu; gõ Đơn giá -> tính lại LN mục tiêu; đổi giá vốn -> giữ LN mục tiêu.
   prev = form trước khi gõ, k = ô vừa gõ ('' = chỉ chuẩn hoá), v = chữ vừa gõ. Ô đang gõ giữ nguyên chữ, ô tự tính định dạng lại. */
export function ctGiaSync_(prev, k, v) {
  const o = k ? { ...prev, [k]: v } : { ...prev }
  const cost = ptMoneyN_(o.giaNCC), dg = ptMoneyN_(o.dg)
  let nt = ptMoneyN_(o.dgnt), doiVon = false
  if ((k === 'giaNCC' || k === 'ckNT') && cost) {
    nt = ptDgntTuCost_({ giaNCC: cost, ckNT: o.ckNT }); o.dgnt = tien_(nt); doiVon = true
  } else if (k === 'dgnt') {
    if (cost && nt) o.ckNT = pctS_(ptR2((1 - nt / cost) * 100))
    doiVon = true
  }
  const mkTrong = String(o.mkPct == null ? '' : o.mkPct).trim() === ''
  if (k === 'mkPct') { if (!mkTrong && nt) o.dg = tien_(ptDgTuMk_(nt, o.mkPct)) }
  else if (k === 'dg') { if (nt && dg) o.mkPct = pctS_(ptR2(ptMkTuDg_(nt, dg))) }
  // LN mục tiêu trống: giữ Đơn giá, không suy % từ số đang gõ dở (mỗi phím sẽ nhân Đơn giá lên); bảng tự tính % khi hiện
  else if (doiVon && nt && !mkTrong) o.dg = tien_(ptDgTuMk_(nt, o.mkPct))
  if (!k) { o.giaNCC = tien_(cost); o.dgnt = tien_(nt); o.dg = tien_(dg) }
  return o
}

/* Form mới từ 1 công tác c (rỗng = form trống): ctFormHtml2_ + ctFormInit_ ('imp') */
// trong = dòng nhập từ file còn lỗi (M5.1): Loại báo giá / Cách tính đọc không được thì để TRỐNG, bắt người dùng chọn lại
export function newForm_(c, ghi, trong) {
  c = c || {}
  const pct = x => (x == null || String(x).trim() === '' ? '' : pctS_(ptN(x)))
  const cost = ptMoneyN_(c.giaNCC), dgnt = ptMoneyN_(c.dgnt), dg = ptMoneyN_(c.dg)
  let ckNT = pct(c.ckNT), mkPct = pct(c.mkPct)
  if (ckNT === '' && cost && dgnt) ckNT = pctS_(ptR2((1 - dgnt / cost) * 100))
  if (mkPct === '' && dgnt && dg) mkPct = pctS_(ptR2(ptMkPct_({ dgnt, dg })))
  const anh = String(c.hinhAnh || '').split('\n').map(x => x.trim()).filter(Boolean)
  let grps = moTaParse_(c.thongSo || '')
  if (!grps.length) grps = [{ t: '', rows: empRows() }]
  const d = ctGiaSync_({
    ten: s_(c.ten), ncc: s_(c.ncc), hangMuc: s_(c.hangMuc), deMuc: s_(c.deMuc), maSP: s_(c.maSP), dvt: s_(c.dvt),
    giaNCC: tien_(cost), ckNT, dgnt: tien_(dgnt), mkPct, dg: tien_(dg), ckKH: pct(c.ckKH),
    loai: (trong && !c.loai) ? '' : ptLoaiGop_(c.loai), loaiGoc: s_(c.loai), mode: c.mode || (trong ? '' : 'item'), maNhom: s_(c.maNhom),
    kl: c.kl == null ? '' : s_(c.kl), dt: c.dt == null ? '' : s_(c.dt), hs: c.hs == null ? '' : s_(c.hs),
    gc: s_(c.gc), phamVi: s_(c.phamVi), linkTaiLieu: s_(c.linkTaiLieu), thuTu: c.thuTu == null ? '' : s_(c.thuTu),
  }, '')
  return { seq: ++formSeq, d, grps, main: anh[0] || '', list: anh.slice(1), ghi: !!ghi }
}

function initial(key) {
  return { key, form: newForm_(null, false), ghiAll: false, pending: [], pendEdit: null, sessionAdded: [], committing: false, commitText: '' }
}
const sessKey_ = q => (q.me ? String(q.me.id || q.me.username || '') + '|' + (q.viewAs || '') : '')
let S = initial(sessKey_(qsGet()))
const subs = new Set()
export function ctGet() { return S }
export function ctSet(patch) {
  const prevN = (S.pending || []).length
  S = { ...S, ...(typeof patch === 'function' ? patch(S) : patch) }
  const n = (S.pending || []).length
  if (n !== prevN) impSet({ ctPendingN: n })
  subs.forEach(fn => fn())
}
export function ctForm(fn) { ctSet(s => ({ form: { ...s.form, ...fn(s.form) } })) }
export function useCtImp(sel) {
  return useSyncExternalStore(fn => { subs.add(fn); return () => subs.delete(fn) }, () => sel(S), () => sel(S))
}
qsSub(() => {
  const k = sessKey_(qsGet())
  if (k !== S.key) { S = initial(k); subs.forEach(fn => fn()) }
})
let pendSeq = 0
export const ctPendUid_ = () => 'c' + (++pendSeq)
