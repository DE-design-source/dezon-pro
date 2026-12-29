import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../ui/Icon'
import StatusView from '../ui/StatusView'
import { isAbort } from '../api/http'
import { fmtDate, money, qbNorm_ } from '../lib/format'
import { qsAlert, qsAsk, qsToast } from '../ui/dialogs'
import { declineQuote, listQuotes } from '../api/quotes'
import { FILTERS, isOpen, statusOf } from './quoteModel'

/* Bảng điều khiển: đếm theo trạng thái (bấm để lọc) + danh sách yêu cầu báo giá công ty nhận được, từ chối ngay trên dòng.
   Props: view {status, q}, setView, canEdit (quyền Sửa: được từ chối), onOpen(id) */
export default function QuoteList({ view, setView, canEdit, onOpen }) {
  const [rows, setRows] = useState(null)
  const [err, setErr] = useState('')
  const [seq, setSeq] = useState(0)

  useEffect(() => {
    const ac = new AbortController()
    setErr('')
    listQuotes(ac.signal).then(
      r => { if (!ac.signal.aborted) setRows((r && r.requests) || []) },
      e => { if (!isAbort(e)) { setRows(null); setErr(e.message) } })
    return () => ac.abort()
  }, [seq])

  const [busy, setBusy] = useState('')
  const lock = useRef(false)   // chặn bấm hai lần từ lúc mở hộp hỏi tới khi máy chủ trả lời
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  async function decline(r) {
    if (lock.current) return
    lock.current = true
    try {
      const reason = await qsAsk({
        title: 'Từ chối báo giá "' + r.projectName + '"', label: 'Lý do từ chối', placeholder: 'VD: Không còn sản xuất mẫu này', confirmText: 'Từ chối',
        note: 'Bên gửi sẽ nhận được lý do. Sau khi từ chối bạn không gửi báo giá cho yêu cầu này được nữa.',
        check: v => (v.length > 500 ? 'Lý do tối đa 500 ký tự.' : ''),
      })
      if (!reason || !alive.current) return
      setBusy(r.id)
      await declineQuote(r.id, r.version, reason)
      if (!alive.current) return
      qsToast('Đã từ chối yêu cầu báo giá')
      setSeq(n => n + 1)
    } catch (e) {
      if (isAbort(e) || !alive.current) return
      if (e.status === 409) setSeq(n => n + 1)
      qsAlert({ title: e.status === 409 ? 'Yêu cầu báo giá đã thay đổi' : 'Chưa từ chối được', note: e.message + (e.status === 409 ? '\nDanh sách đã được tải lại, xem lại rồi từ chối nếu vẫn cần.' : '') })
    } finally {
      lock.current = false
      if (alive.current) setBusy('')
    }
  }

  const count = useMemo(() => {
    const m = { '': (rows || []).length }
    ;(rows || []).forEach(r => { m[r.status] = (m[r.status] || 0) + 1 })
    return m
  }, [rows])
  const shown = useMemo(() => {
    const q = qbNorm_(view.q).trim()
    return (rows || []).filter(r => (!view.status || r.status === view.status)
      && (!q || qbNorm_([r.projectName, r.senderCompany, r.senderName].join(' ')).includes(q)))
  }, [rows, view])

  let body
  if (err) body = <StatusView kind="error" message={err} onRetry={() => setSeq(n => n + 1)} />
  else if (!rows) body = <StatusView kind="loading" />
  else if (!rows.length) body = <StatusView kind="empty" icon="fileText" title="Chưa có yêu cầu báo giá" message="Khi có công ty gửi yêu cầu báo giá cho bạn, yêu cầu sẽ hiện ở đây và ở chuông thông báo." />
  else if (!shown.length) {
    body = (
      <StatusView kind="empty" icon="search" title="Không tìm thấy yêu cầu phù hợp" message="Thử từ khoá khác hoặc bỏ lọc trạng thái.">
        <button type="button" className="qsc-btn" onClick={() => setView({ status: '', q: '' })}>Bỏ lọc</button>
      </StatusView>
    )
  } else {
    body = (
      <div className="bgn-frame">
        <table className="bgn-tbl">
          <thead>
            <tr>
              <th className="ct">STT</th><th>Dự án</th><th>Bên gửi yêu cầu</th><th>Ngày gửi</th><th>Hạn báo giá</th>
              <th className="num">Dòng đã có giá</th><th className="num">Giá trị báo giá (đ)</th><th>Trạng thái</th>{canEdit && <th className="act" aria-label="Thao tác" />}
            </tr>
          </thead>
          <tbody>
            {shown.map((r, i) => {
              const [label, tone] = statusOf(r)
              return (
                <tr key={r.id} className={'row' + (r.viewedAt ? '' : ' new')} onClick={() => onOpen(r.id)}>
                  <td className="ct mut">{i + 1}</td>
                  <td><button type="button" className="bgn-link" title={'Mở yêu cầu báo giá ' + r.projectName} onClick={e => { e.stopPropagation(); onOpen(r.id) }}>{r.projectName}</button>
                    {!r.viewedAt && <span className="bgn-tag info">Mới</span>}</td>
                  <td>{r.senderCompany || '—'}{r.senderName && <small>{r.senderName}</small>}</td>
                  <td>{fmtDate(r.createdAt)}</td>
                  <td>{r.deadline ? fmtDate(r.deadline) : '—'}{r.late && <span className="bgn-tag bad">Trễ hạn</span>}</td>
                  <td className="num">{(r.pricedCount || 0) + '/' + (r.itemCount || 0)}</td>
                  <td className="num b">{r.pricedCount > 0 && r.total != null ? money(r.total) : '—'}</td>
                  <td><span className={'bgn-tag ' + tone}>{label}</span></td>
                  {canEdit && <td className="act" onClick={e => e.stopPropagation()}>{isOpen(r) && (
                    <button type="button" className="bgn-no" disabled={!!busy} title={'Từ chối yêu cầu báo giá ' + r.projectName} aria-label={'Từ chối yêu cầu báo giá ' + r.projectName} onClick={() => decline(r)}><Icon name="x" size={14} /></button>
                  )}</td>}
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    )
  }

  return (
    <div className="bgn-dash">
      <header className="qs-pd-band bgn-band">
        <div className="qs-pd-bt"><div className="nm"><h1>Yêu cầu báo giá</h1></div></div>
        <div className="bgn-filters" role="group" aria-label="Lọc theo trạng thái">
          {FILTERS.map(([k, label]) => (
            <button type="button" key={k} aria-pressed={view.status === k} className={view.status === k ? 'on' : ''} onClick={() => setView({ ...view, status: k })}>
              <span>{label}</span><b>{rows ? count[k] || 0 : '…'}</b>
            </button>
          ))}
        </div>
        <label className="bgn-search"><Icon name="search" size={14} />
          <input value={view.q} onChange={e => setView({ ...view, q: e.target.value })} placeholder="Tìm dự án, bên gửi" aria-label="Tìm dự án, bên gửi" /></label>
        <button type="button" className="qs-pd-bbtn" title="Tải lại danh sách yêu cầu" aria-label="Tải lại danh sách yêu cầu" onClick={() => setSeq(n => n + 1)}><Icon name="refresh" size={14} /></button>
      </header>
      {body}
    </div>
  )
}
