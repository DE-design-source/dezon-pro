import { useEffect, useMemo, useRef, useState } from 'react'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { MrootPortal } from '../common/Mroot'
import { larkReportItems } from '../../api/qsApi'
import { qbNorm_ } from '../../lib/format'
import { openQsLink } from '../../state/qsLink'
import { qsToast } from '../common/dialogs'
import '../common/common.css'
import './LarkItemsDialog.css'

/* Nút "Xem tất cả N mục" trong thẻ Lark (/qs?lark=<khoá>&from=<giây>&to=<giây>): hộp liệt kê toàn bộ mục của phần đó.
   Props: lkey, from, to (giây unix, chuỗi), onClose(). Máy chủ trả tối đa 2000 mục mới nhất, count là tổng thật. */
const VN = new Intl.DateTimeFormat('vi-VN', {
  timeZone: 'Asia/Ho_Chi_Minh', day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
})

/* dd/mm/yyyy HH:MM theo giờ Việt Nam; v = chuỗi ISO, Date hoặc số mili giây */
function fmtVn(v) {
  if (v == null || v === '') return '—'
  const d = v instanceof Date ? v : new Date(v)
  if (isNaN(d.getTime())) return '—'
  const p = {}
  VN.formatToParts(d).forEach(x => { p[x.type] = x.value })
  return `${p.day}/${p.month}/${p.year} ${p.hour}:${p.minute}`
}

const secToDate = s => (/^\d+$/.test(String(s || '')) ? new Date(Number(s) * 1000) : null)
const cell = v => (v == null || String(v).trim() === '' ? '—' : String(v))
/* Mục có cột "Nội dung cập nhật" (item.changes = nhãn ngắn các phần đã sửa trong khoảng báo cáo) */
const CHANGE_KEYS = { du_an_cap_nhat: 1, sp_cap_nhat: 1 }
const changesOf = it => (it && Array.isArray(it.changes) ? it.changes.filter(x => x != null && String(x).trim() !== '').join(', ') : '')

export default function LarkItemsDialog({ lkey, from, to, onClose }) {
  const [data, setData] = useState(null)
  const [err, setErr] = useState(null)
  const [seq, setSeq] = useState(0)
  const [q, setQ] = useState('')
  const closeRef = useRef(onClose)
  closeRef.current = onClose

  useEffect(() => {
    const ctl = new AbortController()
    setData(null); setErr(null)
    larkReportItems(lkey, from, to, ctl.signal)
      .then(r => { if (!ctl.signal.aborted) setData(r || { items: [] }) })
      .catch(e => { if (!ctl.signal.aborted && !(e && e.name === 'QsAbortError')) setErr(e || new Error('Lỗi không rõ')) })
    return () => ctl.abort()
  }, [lkey, from, to, seq])

  useEffect(() => {
    const key = e => { if (e.key === 'Escape') closeRef.current() }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  }, [])

  const items = (data && data.items) || []
  const cols = (data && data.cols) || []
  const count = data ? Number(data.count) || items.length : 0
  const hasCh = !!(data && (CHANGE_KEYS[data.key || lkey] || items.some(it => changesOf(it))))
  const shown = useMemo(() => {
    const t = qbNorm_(q.trim())
    if (!t) return items
    return items.filter(it => qbNorm_([it.title, it.extra, it.who, changesOf(it)].join(' ')).includes(t))
  }, [items, q])

  const fromD = (data && data.from) || secToDate(from)
  const toD = (data && data.to) || secToDate(to)
  const range = fromD || toD ? `${fmtVn(fromD)} – ${fmtVn(toD)}` : ''

  /* Cùng đường mở với link trong thẻ Lark (qsLink.js): sp=<mã>&spid=<id> mở hộp thông tin đúng sản phẩm, ncc=, da=&tab=;
     link mục cập nhật có cf=&ct= nên qsLink tự hiện hộp "Nội dung cập nhật" sau khi mở */
  function open(it) {
    if (!openQsLink(new URLSearchParams(it.link))) { qsToast('Mục này không có đối tượng để mở'); return }
    onClose()
  }
  /* Mục "Sản phẩm được ghi danh vào dự án": cột Dự án (extra) mở dự án qua projectLink ("da=..&tab=duan") */
  function openProject(it) {
    if (!openQsLink(new URLSearchParams(it.projectLink))) { qsToast('Dự án này không còn để mở'); return }
    onClose()
  }

  let body
  if (err) {
    body = err.status === 403
      ? <StatusView kind="forbidden" title="Không có quyền xem" message={err.message} />
      : <StatusView kind="error" message={err.message} onRetry={() => setSeq(s => s + 1)} />
  } else if (!data) body = <StatusView kind="loading" />
  else if (!items.length) body = <StatusView kind="empty" icon="list" title="Không có mục nào trong khoảng này" />
  else if (!shown.length) body = <StatusView kind="empty" icon="search" title="Không tìm thấy mục nào khớp" message="Thử từ khoá khác hoặc xoá ô tìm." />
  else {
    body = (
      <table className="qslki-tbl">
        <thead>
          <tr>
            <th className="qslki-stt">#</th>
            <th>{cols[0] || 'Tên'}</th>
            <th>{cols[1] || 'Chi tiết'}</th>
            <th>{cols[2] || 'Người thực hiện'}</th>
            <th>{cols[3] || 'Thời gian'}</th>
            {hasCh ? <th className="qslki-ch">Nội dung cập nhật</th> : null}
            <th className="qslki-lk">Link</th>
          </tr>
        </thead>
        <tbody>
          {shown.map((it, i) => (
            <tr key={i}>
              <td className="qslki-stt">{i + 1}</td>
              <td className="qslki-ttl">{cell(it.title)}</td>
              <td>
                {it.projectLink && cell(it.extra) !== '—'
                  ? <button type="button" className="qslki-plink" title={'Mở dự án ' + cell(it.extra)} onClick={() => openProject(it)}>{cell(it.extra)}</button>
                  : cell(it.extra)}
              </td>
              <td>{cell(it.who)}</td>
              <td className="qslki-at">{fmtVn(it.at)}</td>
              {hasCh ? <td className="qslki-ch">{changesOf(it) || '—'}</td> : null}
              <td className="qslki-lk">
                {it.link ? <button type="button" className="qsc-btn qslki-open" title={'Mở ' + cell(it.title)} onClick={() => open(it)}>Mở</button>
                  : <span title="Không có đối tượng để mở (đã bị xoá hoặc bạn không có quyền xem)">—</span>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    )
  }

  const label = (data && data.label) || 'Danh sách mục'
  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qslki-dlg" role="dialog" aria-modal="true" aria-label={label}>
          <div className="qslki-h">
            <span className="qslki-hic" aria-hidden="true"><QsIcon name="list" size={16} /></span>
            <div className="qslki-hd">
              <h3>{label}</h3>
              <div className="qslki-sub">
                {data ? <span>Số lượng: <b>{count.toLocaleString('vi-VN')}</b></span> : null}
                {range ? <span>{range}</span> : null}
              </div>
            </div>
            <button type="button" className="qsc-x" title="Đóng" aria-label="Đóng danh sách" onClick={onClose}><QsIcon name="x" size={13} /></button>
          </div>
          {data && items.length ? (
            <div className="qslki-tb">
              <label className="qslki-search">
                <QsIcon name="search" size={14} />
                <input type="text" value={q} placeholder={hasCh ? 'Tìm theo tên, chi tiết, người thực hiện, nội dung…' : 'Tìm theo tên, chi tiết, người thực hiện…'} aria-label="Tìm trong danh sách" onChange={e => setQ(e.target.value)} />
              </label>
              <span className="qslki-note">
                {q.trim() ? `Khớp ${shown.length.toLocaleString('vi-VN')} mục` : ''}
                {q.trim() && count > items.length ? ' · ' : ''}
                {count > items.length ? `Hiện ${items.length.toLocaleString('vi-VN')} / ${count.toLocaleString('vi-VN')} mục mới nhất` : ''}
              </span>
            </div>
          ) : null}
          <div className="qslki-b">{body}</div>
        </div>
      </div>
    </MrootPortal>
  )
}
