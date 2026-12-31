import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { fmtDate } from '../../lib/format'
import { qsToast, qsConfirm } from '../common/dialogs'
import DatePicker from '../../../../components/ui/DatePicker'
import { CT_GROUPS, ctType } from '../../lib/companyTypes'
import { ctStatus } from './CongTyMatrix'

/* Sửa nhanh ngay trên bảng Danh sách công ty (nút "Sửa bảng" ở đầu bảng, chỉ super): Tên, Khách hàng, Người phụ trách, Phân loại, Hạn dùng.
   Mã, gói, phân quyền vẫn sửa trong hộp công ty (đổi mã còn đổi tên đăng nhập nên không cho sửa ở đây).
   Bản nháp chỉ giữ ô khác giá trị đang lưu (chữ so sau khi gộp khoảng trắng); Lưu gửi PATCH /companies/:id từng công ty, chỉ các khoá đã đổi
   (máy chủ chỉ đụng khoá gửi lên). Công ty lưu được: bỏ bản nháp, báo onSaved(các công ty máy chủ trả về) để bảng hiện ngay giá trị mới;
   công ty lưu lỗi giữ bản nháp + câu lỗi trên dòng. */

const KEYS = ['ten', 'khachHang', 'nguoiPhuTrach', 'phanLoai', 'hanDung']
const CHU = { ten: true, khachHang: true }
const gon = x => String(x).trim().replace(/\s+/g, ' ')
const goc = (c, k) => (k === 'hanDung' ? String(c.hanDung || '').slice(0, 10) : String(c[k] == null ? '' : c[k]))
const giong = (c, k, v) => (CHU[k] ? gon(v) === gon(goc(c, k)) : v === goc(c, k))
export const tenTrong = dr => 'ten' in dr && !gon(dr.ten)

export function useCtEdit(list, onSaved) {
  const [on, setOn] = useState(false)
  const [drafts, setDrafts] = useState({})   // {[id]: {khoá: giá trị mới}} chỉ ô đã đổi
  const [errs, setErrs] = useState({})       // {[id]: câu lỗi máy chủ}
  const [saving, setSaving] = useState(false)
  const [pf, setPf] = useState({ phase: 'idle', list: [] })
  const ac = useRef(null)
  useEffect(() => () => { if (ac.current) ac.current.abort() }, [])
  const byId = id => list.filter(c => String(c.id) === String(id))[0] || null

  function loadPf() {
    if (ac.current) ac.current.abort()
    const a = new AbortController()
    ac.current = a
    setPf({ phase: 'loading', list: [] })
    api.listPlatformUsers(a.signal).then(r => { if (!a.signal.aborted) setPf({ phase: 'ready', list: ((r && r.admins) || []).concat((r && r.mods) || []) }) },
      e => { if (!isAbort(e) && !a.signal.aborted) setPf({ phase: 'error', list: [] }) })
  }
  function start() { setOn(true); setDrafts({}); setErrs({}); if (pf.phase !== 'ready') loadPf() }
  async function stop() {
    if (saving) return
    if (Object.keys(drafts).length && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Các ô đã sửa trên bảng chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true }))) return
    setOn(false); setDrafts({}); setErrs({})
  }
  function set(c, k, v) {
    const id = String(c.id)
    setDrafts(d => {
      const row = { ...(d[id] || {}) }
      if (giong(c, k, v)) delete row[k]
      else row[k] = v
      const n = { ...d }
      if (Object.keys(row).length) n[id] = row
      else delete n[id]
      return n
    })
    setErrs(e => { if (!e[id]) return e; const n = { ...e }; delete n[id]; return n })
  }
  function undo(c) {
    const id = String(c.id)
    setDrafts(d => { const n = { ...d }; delete n[id]; return n })
    setErrs(e => { const n = { ...e }; delete n[id]; return n })
  }
  async function save() {
    if (saving) return
    const ids = Object.keys(drafts)
    if (!ids.length) return
    const trong = ids.filter(id => tenTrong(drafts[id])).length
    if (trong) { qsToast('Còn ' + trong + ' dòng chưa nhập tên công ty'); return }
    setSaving(true)
    const loi = {}, xong = []
    for (const id of ids) {
      const c = byId(id)
      if (!c) { loi[id] = 'Không còn thấy công ty này, tải lại danh sách rồi sửa lại'; continue }
      const d = {}
      KEYS.forEach(k => { if (k in drafts[id]) d[k] = CHU[k] ? gon(drafts[id][k]) : drafts[id][k] })
      try { const r = await api.updateCongTy(c.id, d); xong.push(r && r.id != null ? r : { ...c, ...d }) }
      catch (e) { loi[id] = e.message || 'Lưu không được' }
    }
    setDrafts(d => { const n = {}; Object.keys(loi).forEach(id => { if (d[id]) n[id] = d[id] }); return n })
    setErrs(loi)
    setSaving(false)
    if (xong.length) onSaved(xong)
    const nLoi = Object.keys(loi).length
    if (!nLoi) { setOn(false); qsToast('Đã lưu ' + xong.length + ' công ty') }
    else qsToast((xong.length ? 'Đã lưu ' + xong.length + ' công ty, ' : '') + nLoi + ' công ty chưa lưu được: xem dòng báo lỗi')
  }

  const keep = c => on && (!!drafts[String(c.id)] || !!errs[String(c.id)])
  return { on, start, stop, set, undo, save, drafts, errs, saving, n: Object.keys(drafts).length, pf, loadPf, keep }
}

/* Một dòng công ty ở chế độ sửa bảng: cùng cột với CtRow; ini = ô logo, mods = ô Phân hệ (chỉ xem) */
export function CtEditRow({ c, ed, mods, ini }) {
  const id = String(c.id)
  const dr = ed.drafts[id] || {}
  const err = ed.errs[id] || ''
  const val = k => (k in dr ? dr[k] : goc(c, k))
  const doi = k => (k in dr ? 'doi' : undefined)
  const off = ed.saving
  const stt = ctStatus(c)   // pending = Chờ duyệt, rejected = Đã từ chối
  const cho = stt[0] === 'pending'
  const tenBad = tenTrong(dr)
  // người phụ trách đang lưu / đang chọn không có trong danh sách tài khoản Dezon Pro (hoặc danh sách lỗi): vẫn hiện để không mất
  const npt = val('nguoiPhuTrach')
  const opts = ed.pf.list.map(u => [u.username, String(u.hoTen || u.username).trim() + ' (' + u.username + ')'])
  ;[goc(c, 'nguoiPhuTrach'), npt].forEach(un => {
    if (un && !opts.some(o => o[0] === un)) opts.unshift([un, un === c.nguoiPhuTrach && c.nguoiPhuTrachTen ? c.nguoiPhuTrachTen + ' (' + un + ')' : un])
  })
  // phân loại đang lưu không còn trong danh sách loại (loại đã xoá / chưa tải): giữ một dòng riêng để chọn "Chưa phân loại" vẫn là thay đổi
  const loaiLa = goc(c, 'phanLoai') && !ctType(goc(c, 'phanLoai')) ? goc(c, 'phanLoai') : ''
  return (
    <div className={`qsco-row qsco-er${c.active || cho ? '' : ' off'}${Object.keys(dr).length ? ' doi' : ''}${err ? ' bad' : ''}`}>
      {ini}
      <span className="qsco-er-c">
        <input className={tenBad ? 'bad' : doi('ten')} value={val('ten')} maxLength={120} disabled={off} aria-label={'Tên công ty ' + c.ma} aria-invalid={tenBad || undefined}
          onChange={e => ed.set(c, 'ten', e.target.value)} />
        {tenBad ? <small className="qsco-er-ferr">Nhập tên công ty</small>
          : <small><em>{c.ma}</em>{stt[0] !== 'ok' ? <span className={`qsco-badge ${stt[0]}`}>{stt[1]}</span> : null}</small>}
      </span>
      <span className="qsco-er-c">
        <input className={doi('khachHang')} value={val('khachHang')} maxLength={120} disabled={off} placeholder="Chưa có"
          aria-label={'Khách hàng của ' + c.ten} onChange={e => ed.set(c, 'khachHang', e.target.value)} />
      </span>
      <span className="qsco-er-c">
        <select className={doi('nguoiPhuTrach')} value={npt} disabled={off || cho} aria-label={'Người phụ trách của ' + c.ten}
          title={cho ? 'Công ty chờ duyệt: người bấm Duyệt sẽ thành người phụ trách' : undefined} onChange={e => ed.set(c, 'nguoiPhuTrach', e.target.value)}>
          <option value="">Chưa giao</option>
          {opts.map(([un, lb]) => <option key={un} value={un}>{lb}</option>)}
        </select>
        {ed.pf.phase === 'loading' ? <small className="qsco-er-hint">Đang tải danh sách tài khoản…</small> : null}
        {ed.pf.phase === 'error' ? <small className="qsco-er-hint">Không tải được danh sách tài khoản <button type="button" className="qsa-btn xs" onClick={ed.loadPf}>Thử lại</button></small> : null}
      </span>
      <span className="qsco-er-c">
        <select className={doi('phanLoai')} value={val('phanLoai')} disabled={off} aria-label={'Phân loại của ' + c.ten}
          onChange={e => ed.set(c, 'phanLoai', e.target.value)}>
          <option value="">Chưa phân loại</option>
          {loaiLa ? <option value={loaiLa} disabled>Loại không còn ({loaiLa})</option> : null}
          {CT_GROUPS.filter(g => g.items.length).map(g => (
            <optgroup key={g.key} label={g.ten}>{g.items.map(([k, ten]) => <option key={k} value={k}>{ten}</option>)}</optgroup>
          ))}
        </select>
      </span>
      {mods}
      <span className={`qsco-er-c qsco-er-dp${doi('hanDung') ? ' doi' : ''}`}>
        {off ? <input value={val('hanDung') ? fmtDate(val('hanDung')) : 'Không giới hạn'} disabled readOnly aria-label={'Hạn dùng của ' + c.ten} />
          : <DatePicker value={val('hanDung')} clearable placeholder="Không giới hạn" ariaLabel={'Hạn dùng của ' + c.ten} onChange={v => ed.set(c, 'hanDung', v || '')} />}
      </span>
      <span className="qsco-dt">{c.ngayTao ? fmtDate(c.ngayTao) : '-'}</span>
      <span className="qsco-ra">
        {Object.keys(dr).length ? <button type="button" className="qsa-btn xs" disabled={off} title={'Bỏ các ô đã sửa của ' + c.ten} onClick={() => ed.undo(c)}>Hoàn tác</button> : null}
      </span>
      {err ? <div className="qsco-er-err" role="alert">{c.ten}: {err}</div> : null}
    </div>
  )
}
