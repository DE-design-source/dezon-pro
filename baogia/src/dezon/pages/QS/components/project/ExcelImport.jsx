import { useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { MrootPortal } from '../common/Mroot'
import { useQsStore, getState, reloadProjects, ownProjs } from '../../state/store'
import { useQsCan } from '../../state/qsAccess'
import { qsToast as toast } from '../common/dialogs'
import { sameNameGroups_, projNameKey_ } from '../../lib/dashModel.js'
import * as api from '../../api/qsApi'
import './dezonImport.css'

/* Nút "Nhập Excel" (phiếu IT #61) cạnh "Nhập dự án": nhập hàng loạt dự án từ file Excel / CSV (vd xuất từ Lark Base).
   Máy chủ đọc sheet đầu + dò cột theo tiêu đề (POST /projects/excel-parse, không ghi gì); hộp này xem trước, bỏ tên đã có
   (trùng tên dự án trong danh sách hoặc trùng dòng trước trong file), rồi tạo từng dự án qua POST /projects như form Nhập dự án. */
const COLS = [['ten', 'Tên dự án'], ['diaChi', 'Địa điểm'], ['kienTrucSu', 'Kiến trúc sư'], ['studio', 'Công ty'], ['loaiHinh', 'Loại hình'], ['namHoanThien', 'Năm'], ['trangThai', 'Trạng thái']]
const KEY_LABEL = {
  ten: 'Tên dự án', diaChi: 'Địa điểm', khuVuc: 'Khu vực (ghép vào Địa điểm)', kienTrucSu: 'Kiến trúc sư', studio: 'Công ty', nhomThietKe: 'Nhóm thiết kế',
  nhiepAnhGia: 'Nhiếp ảnh gia', nhaThauThiCong: 'Nhà thầu thi công', namHoanThien: 'Năm hoàn thiện', chuDauTu: 'Khách hàng', sdt: 'Điện thoại',
  loaiHinh: 'Loại hình dự án', phanKhuc: 'Phân khúc', quyMo: 'Quy mô', tongDT: 'Tổng diện tích', trangThai: 'Trạng thái', linkDezon: 'Link Dezon',
  maBaoGia: 'Mã báo giá', nhuCau: 'Nhu cầu', ghiChu: 'Ghi chú',
}
const readB64 = f => new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(String(r.result).split(',')[1] || ''); r.onerror = rej; r.readAsDataURL(f) })
const errMsg = e => (e && e.message) || String(e)

function ExcelImportModal({ onClose }) {
  const tatCa = useQsStore(s => s.projects)
  const projects = useMemo(() => ownProjs(tatCa), [tatCa])   // không báo trùng tên với dự án chung của công ty khác
  const fileRef = useRef(null)
  const [fileName, setFileName] = useState('')
  const [res, setRes] = useState(null)        // kết quả đọc file {mapped, rows, skipped}
  const [pick, setPick] = useState({})        // dong -> true (được chọn nhập)
  const [busy, setBusy] = useState('')        // 'read' | 'save'
  const [err, setErr] = useState('')
  const [prog, setProg] = useState(null)      // {done, total, ok, fail: [{ten, msg}]}

  /* Trạng thái từng dòng: 'have' = đã có dự án cùng tên, 'file' = trùng dòng trước trong file, 'near' = gần giống dự án đã có */
  const info = useMemo(() => {
    const out = {}
    const seen = {}
    ;((res && res.rows) || []).forEach(r => {
      const k = projNameKey_(r.ten)
      const same = sameNameGroups_(projects, r.ten)
      if (same.exact) out[r.dong] = { st: 'have', note: 'Đã có: ' + same.exact.name }
      else if (seen[k]) out[r.dong] = { st: 'file', note: 'Trùng dòng ' + seen[k] + ' trong file' }
      else if (same.similar.length) out[r.dong] = { st: 'near', note: 'Gần giống: ' + same.similar.slice(0, 2).map(g => g.name).join(', ') }
      else out[r.dong] = { st: 'new', note: '' }
      if (!seen[k]) seen[k] = r.dong
    })
    return out
  }, [res, projects])

  async function readFile(f) {
    if (!f) return
    const ext = (/\.([a-z0-9]+)$/i.exec(f.name) || [])[1] || ''
    if (!/^(xlsx|csv)$/i.test(ext)) { setErr('Chỉ nhận file .xlsx hoặc .csv (file .xls cũ: mở bằng Excel rồi lưu lại dạng .xlsx)'); return }
    setErr(''); setRes(null); setProg(null); setFileName(f.name); setBusy('read')
    try {
      const r = await api.projectExcelParse(await readB64(f), ext.toLowerCase())
      const p = {}
      const seen = {}
      ;(r.rows || []).forEach(x => {
        const k = projNameKey_(x.ten)
        p[x.dong] = !seen[k] && !sameNameGroups_(projects, x.ten).exact
        seen[k] = 1
      })
      setRes(r); setPick(p)
    } catch (e) { setErr(errMsg(e)) }
    setBusy('')
  }

  const rows = (res && res.rows) || []
  const chosen = rows.filter(r => pick[r.dong] && info[r.dong] && info[r.dong].st !== 'have' && info[r.dong].st !== 'file')
  const nHave = rows.filter(r => info[r.dong] && info[r.dong].st === 'have').length

  async function save() {
    if (!chosen.length || busy) return
    setBusy('save'); setErr('')
    const st = { done: 0, total: chosen.length, ok: 0, fail: [] }
    setProg({ ...st })
    for (const r of chosen) {
      const d = { ...r, vat: 0 }
      delete d.dong
      try { await api.createProject(d); st.ok++ } catch (e) {
        if (e && (e.forbidden || e.status === 401 || e.name === 'QsAuthError')) { st.fail.push({ ten: r.ten, msg: errMsg(e) }); break }
        st.fail.push({ ten: r.ten, msg: errMsg(e) })
      }
      st.done++
      setProg({ ...st, fail: st.fail.slice() })
    }
    try { await reloadProjects() } catch (e) { /* danh sách giữ như cũ */ }
    setBusy('')
    toast('Đã nhập ' + st.ok + '/' + st.total + ' dự án từ Excel' + (st.fail.length ? ' - ' + st.fail.length + ' dự án lỗi' : '')
      + (st.ok && getState().projects.some(p => p.duyetDS) ? '. Dự án mới nằm ở Bảng điều khiển của Dezon Pro, bấm Gửi duyệt để hiện ở Danh sách dự án' : ''))
  }

  const allOn = chosen.length > 0 && rows.every(r => !info[r.dong] || info[r.dong].st === 'have' || info[r.dong].st === 'file' || pick[r.dong])
  const toggleAll = () => {
    const p = {}
    rows.forEach(r => { const s = info[r.dong] && info[r.dong].st; p[r.dong] = !allOn && s !== 'have' && s !== 'file' })
    setPick(p)
  }

  return (
    <MrootPortal>
      <div className="qs-dzi-ov" onMouseDown={e => { if (e.target === e.currentTarget && !busy) onClose() }}>
        <div className="qs-dzi qs-xli" role="dialog" aria-modal="true" aria-label="Nhập dự án từ Excel">
          <div className="qs-dzi-head">
            <h3><Icon name="upload" size={17} /> Nhập dự án từ Excel</h3>
            <button type="button" className="qs-dzi-x" title="Đóng" disabled={busy === 'save'} onClick={onClose}><Icon name="x" size={15} /></button>
          </div>
          <div className="qs-dzi-note">
            <p>Chọn file <b>.xlsx</b> hoặc <b>.csv</b> (vd bảng dự án xuất từ <b>Lark</b>: Xuất - Excel). Hệ thống đọc sheet đầu, tự dò cột theo tiêu đề:
              Tên dự án (bắt buộc), Địa điểm, Khu vực, Kiến trúc sư, Công ty / Studio, Chủ đầu tư, Năm hoàn thiện, Loại hình, Trạng thái, Link…</p>
            <p>Dự án <b>trùng tên</b> với dự án đã có hoặc trùng dòng trước trong file sẽ bị <b>bỏ qua</b>; tên gần giống thì cảnh báo, bạn tự chọn.</p>
          </div>

          <div className="qs-dzi-form">
            <input ref={fileRef} type="file" accept=".xlsx,.csv" hidden onChange={e => { readFile(e.target.files && e.target.files[0]); e.target.value = '' }} />
            <button type="button" className="qs-dzi-btn" disabled={!!busy} onClick={() => fileRef.current && fileRef.current.click()}>
              <Icon name="upload" size={15} />{busy === 'read' ? 'Đang đọc file…' : fileName ? 'Chọn file khác' : 'Chọn file Excel'}
            </button>
            {fileName && <span className="qs-dzi-muted">{fileName}</span>}
          </div>

          {err && <div className="qs-dzi-err">{err}</div>}

          {res && (
            <>
              <div className="qs-dzi-muted">
                Cột nhận được: {(res.mapped || []).map(m => m.header + ' -> ' + (KEY_LABEL[m.key] || m.key)).join(' · ') || '(không)'}
              </div>
              <div className="qs-dzi-sum">
                <b>{rows.length} dòng có tên dự án</b>
                <span>{chosen.length} sẽ nhập{nHave ? ' · ' + nHave + ' đã có (bỏ qua)' : ''}{res.skipped ? ' · ' + res.skipped + ' dòng không có tên' : ''}</span>
              </div>
              <div className="qs-xli-tbl">
                <table>
                  <thead>
                    <tr>
                      <th><input type="checkbox" checked={allOn} onChange={toggleAll} disabled={busy === 'save'} title="Chọn / bỏ chọn tất cả" /></th>
                      <th>Dòng</th>
                      {COLS.map(c => <th key={c[0]}>{c[1]}</th>)}
                      <th>Kiểm tra</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map(r => {
                      const i = info[r.dong] || { st: 'new' }
                      const lock = i.st === 'have' || i.st === 'file'
                      return (
                        <tr key={r.dong} className={i.st}>
                          <td><input type="checkbox" checked={!lock && !!pick[r.dong]} disabled={lock || busy === 'save'} onChange={e => setPick(p => ({ ...p, [r.dong]: e.target.checked }))} /></td>
                          <td className="n">{r.dong}</td>
                          {COLS.map(c => <td key={c[0]} className={c[0] === 'ten' ? 'b' : ''}>{r[c[0]] || ''}</td>)}
                          <td className="ck">{i.st === 'new' ? 'Mới' : i.note}</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            </>
          )}

          {prog && (
            <div className="qs-dzi-run">
              <div className="qs-dzi-sum"><b>{busy === 'save' ? 'Đang nhập' : 'Đã nhập xong'}</b><span>{prog.done} / {prog.total} · thành công {prog.ok}</span></div>
              <div className={'qs-dzi-bar' + (busy === 'save' ? ' on' : '')}><i style={{ width: (prog.total ? Math.round(prog.done * 100 / prog.total) : 0) + '%' }} /></div>
              {prog.fail.length > 0 && (
                <div className="qs-dzi-errs">
                  <div className="lb">Dự án lỗi ({prog.fail.length})</div>
                  <ul>{prog.fail.map((x, k) => <li key={k}><b>{x.ten}</b><span>{x.msg}</span></li>)}</ul>
                </div>
              )}
            </div>
          )}

          <div className="qs-dzi-foot">
            <button type="button" className="qs-dzi-btn" disabled={busy === 'save'} onClick={onClose}>Đóng</button>
            {res && (
              <button type="button" className="qs-dzi-btn pri" disabled={!!busy || !chosen.length} onClick={save}>
                <Icon name="check" size={15} />{busy === 'save' ? 'Đang nhập…' : 'Nhập ' + chosen.length + ' dự án'}
              </button>
            )}
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}

/* Nút đặt cạnh "Nhập dự án" ở trang Danh sách dự án; cần quyền QS > Dự án > Thêm (N21, như tạo dự án) */
export default function ExcelImportButton() {
  const canCreate = useQsCan()('duan', 'create')
  const [open, setOpen] = useState(false)
  if (!canCreate) return null
  return (
    <>
      <button type="button" className="qs-pg-new qs-dzi-open" title="Nhập hàng loạt dự án từ file Excel / CSV (vd xuất từ Lark)" aria-label="Nhập Excel" onClick={() => setOpen(true)}>
        <Icon name="upload" size={15} stroke={2.6} /><span className="lb">Nhập Excel</span>
      </button>
      {open && <ExcelImportModal onClose={() => setOpen(false)} />}
    </>
  )
}
