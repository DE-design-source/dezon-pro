import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { MrootPortal } from '../common/Mroot'
import { getLarkChanges } from '../../api/qsApi'
import { fmtDate, pad2 } from '../../lib/format'
import '../common/common.css'
import './LarkChangesDialog.css'

/* Hộp "Nội dung cập nhật" của link thẻ Lark có khoảng thời gian (cf / ct): liệt kê thay đổi của một dự án / sản phẩm
   (GET /lark-reports/changes). qsLink.js (không phải component) gọi openLarkChanges sau khi mở xong đối tượng;
   QS.jsx gắn <LarkChangesHost/> một lần. Mở lần mới thì hộp cũ được thay (key mới -> request cũ bị huỷ). */
let cur = null
let seqN = 0
const subs = new Set()
const emit = () => subs.forEach(fn => fn())
const subscribe = fn => { subs.add(fn); return () => subs.delete(fn) }
const getCur = () => cur

/* req: { da } hoặc { spid }, from / to = giây unix (chuỗi), name = tên tạm hiện khi máy chủ chưa trả tiêu đề */
export function openLarkChanges(req) { cur = { ...req, id: ++seqN }; emit() }
export function closeLarkChanges() { if (cur) { cur = null; emit() } }

export function LarkChangesHost() {
  const r = useSyncExternalStore(subscribe, getCur, getCur)
  useEffect(() => () => closeLarkChanges(), [])
  return r ? <LarkChangesDialog key={r.id} req={r} onClose={closeLarkChanges} /> : null
}

/* Giây / mili giây unix hoặc chuỗi ngày -> Date (null khi không đọc được) */
function toDate(v) {
  if (v == null || v === '') return null
  if (typeof v === 'number' || /^\d+$/.test(String(v))) {
    const n = Number(v)
    return new Date(n < 1e12 ? n * 1000 : n)
  }
  const d = new Date(v)
  return isNaN(d.getTime()) ? null : d
}
function fmtAt(v) {
  const d = toDate(v)
  if (!d) return '—'
  return fmtDate(d.toISOString()) + ' ' + pad2(d.getHours()) + ':' + pad2(d.getMinutes())
}
const cell = v => (v == null || String(v).trim() === '' ? '—' : String(v))

/* Chi tiết giữ xuống dòng, hiện tối đa 3 dòng; dài hơn thì rê chuột xem đủ */
function Detail({ v }) {
  const s = cell(v).trim()
  const long = s.length > 60 || s.includes('\n')
  return <div className="qslkc-det" title={long ? s : undefined}>{s}</div>
}

export default function LarkChangesDialog({ req, onClose }) {
  const [data, setData] = useState(null)
  const [err, setErr] = useState(null)
  const [seq, setSeq] = useState(0)
  const closeRef = useRef(onClose)
  closeRef.current = onClose

  useEffect(() => {
    const ctl = new AbortController()
    setData(null); setErr(null)
    getLarkChanges({ da: req.da, spid: req.spid, from: req.from, to: req.to }, ctl.signal)
      .then(r => { if (!ctl.signal.aborted) setData(r || { changes: [] }) })
      .catch(e => { if (!ctl.signal.aborted && !(e && e.name === 'QsAbortError')) setErr(e || new Error('Lỗi không rõ')) })
    return () => ctl.abort()
  }, [req, seq])

  /* Bắt Esc ở pha capture rồi chặn lan: hộp này nằm trên hộp Thông tin sản phẩm, Esc chỉ đóng hộp này */
  useEffect(() => {
    const key = e => { if (e.key === 'Escape') { e.stopPropagation(); closeRef.current() } }
    window.addEventListener('keydown', key, true)
    return () => window.removeEventListener('keydown', key, true)
  }, [])

  const changes = (data && data.changes) || []
  const name = (data && data.title) || req.name || ''
  const fromD = toDate(data && data.from != null ? data.from : req.from)
  const toD = toDate(data && data.to != null ? data.to : req.to)
  const range = fromD || toD ? `${fmtAt(fromD)} – ${fmtAt(toD)}` : ''

  let body
  if (err) {
    /* 403 / 404 (dự án, sản phẩm đã xoá hoặc thuộc công ty khác): thử lại cũng vậy nên không có nút Thử lại */
    if (err.status === 403) body = <StatusView kind="forbidden" title="Không có quyền xem" message={err.message} />
    else if (err.status === 404) body = <StatusView kind="error" title="Không tìm thấy" message={err.message} />
    else body = <StatusView kind="error" message={err.message} onRetry={() => setSeq(s => s + 1)} />
  } else if (!data) body = <StatusView kind="loading" />
  else if (!changes.length) body = <StatusView kind="empty" icon="clock" title="Không có thay đổi nào trong khoảng này" />
  else {
    body = (
      <table className="qslkc-tbl">
        <thead>
          <tr>
            <th className="qslkc-at">Thời gian</th>
            <th className="qslkc-who">Người sửa</th>
            <th className="qslkc-what">Nội dung</th>
            <th>Chi tiết</th>
          </tr>
        </thead>
        <tbody>
          {changes.map((c, i) => (
            <tr key={i}>
              <td className="qslkc-at">{fmtAt(c.at)}</td>
              <td className="qslkc-who">{cell(c.who)}</td>
              <td className="qslkc-what">{cell(c.what)}</td>
              <td>{c.hidden ? <span className="qslkc-hid">Ẩn theo quyền</span> : <Detail v={c.detail} />}</td>
            </tr>
          ))}
        </tbody>
      </table>
    )
  }

  const title = 'Nội dung cập nhật' + (name ? ' - ' + name : '')
  return (
    <MrootPortal>
      <div className="qsc-ov qslkc-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qslkc-dlg" role="dialog" aria-modal="true" aria-label={title}>
          <div className="qslkc-h">
            <span className="qslkc-hic" aria-hidden="true"><QsIcon name="clock" size={16} /></span>
            <div className="qslkc-hd">
              <h3 title={title}>{title}</h3>
              {range ? <div className="qslkc-sub">{range}</div> : null}
            </div>
            <button type="button" className="qsc-x" title="Đóng" aria-label="Đóng nội dung cập nhật" onClick={onClose}><QsIcon name="x" size={13} /></button>
          </div>
          <div className="qslkc-b">{body}</div>
          <div className="qsc-xn-f">
            <button type="button" className="qsc-btn" onClick={onClose}>Đóng</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
