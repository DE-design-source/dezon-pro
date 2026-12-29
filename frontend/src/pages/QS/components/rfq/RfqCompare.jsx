import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money, ptQty } from '../../lib/format.js'
import StatusView from '../common/StatusView'
import { bySupplier, colOf, errMsg, vnd } from './rfqModel'

/* So sánh các nhà cung cấp cùng một lần gửi (batchId): đơn giá từng dòng và tổng, đánh dấu giá thấp nhất.
   Mỗi nhà cung cấp có thể nhận một danh sách dòng riêng: khớp theo lineId (mã dòng gốc), thiếu lineId thì theo vị trí.
   Hàng: các dòng của yêu cầu đang mở trước, rồi các dòng chỉ có ở nhà cung cấp khác. "Không gửi" = không được hỏi dòng đó, "—" = chưa có giá.
   Tổng thấp nhất chỉ xét các nhà cung cấp nhận đúng cùng danh sách dòng với yêu cầu đang mở và đã báo đủ mọi dòng.
   Yêu cầu có dòng hoặc giá bị ẩn với người xem thì máy chủ trả total = null, nên không bao giờ được xét tổng.
   Yêu cầu đã từ chối (hai bên) vẫn hiện nhưng không xét thấp nhất. Yêu cầu vừa bị xoá thì bỏ khỏi bảng và gọi onStale.
   Props: list (thẻ cùng lần gửi, >= 2), current (id đang mở), onOpen(id), onStale() */
const keyOf = (x, i) => x.lineId == null || x.lineId === '' ? 'vt' + i : 'd' + x.lineId
const byLine = d => new Map((d.items || []).map((x, i) => [keyOf(x, i), x]))

export default function RfqCompare({ list, current, onOpen, onStale }) {
  const [data, setData] = useState(null)
  const [err, setErr] = useState('')
  const [again, setAgain] = useState(0)
  const key = list.map(c => c.id + ':' + c.version).join(',')
  useEffect(() => {
    const ac = new AbortController()
    setErr('')
    Promise.allSettled(list.map(c => api.getQuoteRequest(c.id, ac.signal))).then(rs => {
      if (ac.signal.aborted) return
      const gone = x => x.status === 'rejected' && x.reason && x.reason.status === 404
      const bad = rs.find(x => x.status === 'rejected' && !gone(x))
      if (bad) { if (!isAbort(bad.reason)) setErr(errMsg(bad.reason)); return }
      setData(rs.filter(x => x.status === 'fulfilled').map(x => x.value))
      if (rs.some(gone)) onStale()
    })
    return () => ac.abort()
  }, [key, again])   // eslint-disable-line react-hooks/exhaustive-deps

  if (err) return <StatusView kind="error" title="Không tải được phần so sánh" message={err} onRetry={() => setAgain(n => n + 1)} />
  if (!data) return <StatusView kind="loading" message="Đang tải báo giá của các nhà cung cấp…" />
  if (!data.length) return <StatusView kind="empty" title="Không còn yêu cầu nào để so sánh" message="Các yêu cầu của lần gửi này đã bị xoá." />
  const maps = data.map(byLine), cur = maps[Math.max(0, data.findIndex(d => String(d.id) === String(current)))]
  if (!maps.some(m => m !== cur && [...cur.keys()].some(k => m.has(k)))) {
    return <StatusView kind="empty" title="Không có dòng chung để so sánh" message="Các nhà cung cấp trong cùng lần gửi có thể nhận dòng khác nhau. Trong các dòng bạn xem được, không dòng nào của yêu cầu này cũng được gửi cho nhà cung cấp khác." />
  }
  const lines = new Map(cur)
  maps.forEach(m => m.forEach((x, k) => { if (!lines.has(k)) lines.set(k, x) }))
  const same = maps.map(m => m.size === cur.size && [...cur.keys()].every(k => m.has(k)))
  const out = d => d.status === 'rejected'
  const missing = d => (d.items || []).filter(x => x.unitPrice == null).length
  const full = data.filter((d, k) => same[k] && !out(d) && d.total != null && !missing(d)).map(d => Number(d.total))
  const best = full.length > 1 ? Math.min(...full) : null
  const note = (d, k, low) => {
    if (out(d)) return bySupplier(d) ? 'Nhà cung cấp đã từ chối' : 'Bên mình đã đóng'
    if (d.total == null) return d.quotedAt ? 'Có giá bị ẩn với bạn' : 'Chưa báo giá'
    const t = missing(d)
    if (!same[k]) return 'Khác danh sách dòng' + (t ? ', thiếu giá ' + t + ' dòng' : '')
    return t ? 'Thiếu giá ' + t + ' dòng' : low ? 'Thấp nhất' : 'Đủ mọi dòng'
  }
  return (
    <div className="qsrq-sc">
      <table className="qsrq-tbl cmp">
        <thead>
          <tr>
            <th className="stt">STT</th><th>Sản phẩm</th><th className="r">Số lượng</th>
            {data.map(d => (
              <th key={d.id} className={'r' + (d.id === current ? ' on' : '')}>
                <button type="button" title={'Mở yêu cầu gửi ' + d.supplierName} onClick={() => onOpen(d.id)}>{d.supplierName}</button>
                <small>{colOf(d.status).label}</small>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {[...lines].map(([key, it], i) => {
            const ps = maps.map(m => { const x = m.get(key); return x && x.unitPrice != null ? Number(x.unitPrice) : null }), have = ps.filter((p, k) => p != null && !out(data[k]))
            const low = have.length > 1 ? Math.min(...have) : null
            return (
              <tr key={key}>
                <td className="stt">{i + 1}</td>
                <td className="nm">{it.productName || it.productCode}</td>
                <td className="r sl">{ptQty(it.quantity)}{it.unit ? ' ' + it.unit : ''}</td>
                {ps.map((p, k) => {
                  if (!maps[k].has(key)) return <td key={data[k].id} className="r out" title={'Không gửi dòng này cho ' + data[k].supplierName}>Không gửi</td>
                  const min = p != null && p === low && !out(data[k])
                  return <td key={data[k].id} className={'r' + (min ? ' low' : out(data[k]) ? ' out' : '')} title={min ? 'Đơn giá thấp nhất' : undefined}>{p == null ? '—' : money(p)}</td>
                })}
              </tr>
            )
          })}
        </tbody>
        <tfoot>
          <tr>
            <td colSpan={3}>Tổng gồm VAT</td>
            {data.map((d, k) => {
              const low = best != null && same[k] && !out(d) && !missing(d) && d.total != null && Number(d.total) === best
              return <td key={d.id} className={'r' + (low ? ' low' : out(d) ? ' out' : '')}>{vnd(d.total)}<small>{note(d, k, low)}</small></td>
            })}
          </tr>
        </tfoot>
      </table>
    </div>
  )
}
