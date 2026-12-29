import { useEffect, useState } from 'react'
import StatusView from '../ui/StatusView'
import { isAbort } from '../api/http'
import { listQuotes } from '../api/quotes'

/* Tab Bảng báo giá khi chưa chọn yêu cầu: tự mở yêu cầu đầu tiên còn chờ báo giá, không có thì yêu cầu mới nhất (máy chủ trả mới trước).
   Props: onPick(id) */
export default function QuoteSheetPick({ onPick }) {
  const [empty, setEmpty] = useState(false)
  const [err, setErr] = useState('')
  const [seq, setSeq] = useState(0)

  useEffect(() => {
    const ac = new AbortController()
    setErr('')
    listQuotes(ac.signal).then(r => {
      if (ac.signal.aborted) return
      const rows = (r && r.requests) || []
      const x = rows.find(q => q.status === 'sent') || rows[0]
      if (x) onPick(x.id); else setEmpty(true)
    }, e => { if (!isAbort(e)) setErr(e.message) })
    return () => ac.abort()
  }, [seq])   // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="bgn-dash">
      <header className="qs-pd-band bgn-band"><div className="qs-pd-bt"><div className="nm"><h1>Bảng báo giá</h1></div></div></header>
      {err ? <StatusView kind="error" message={err} onRetry={() => setSeq(n => n + 1)} />
        : empty ? <StatusView kind="empty" icon="fileText" title="Chưa có yêu cầu báo giá" message="Khi có công ty gửi yêu cầu báo giá cho bạn, bảng báo giá của yêu cầu đó sẽ hiện ở đây." />
          : <StatusView kind="loading" />}
    </div>
  )
}
