import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money, ptQty } from '../../lib/format.js'
import StatusView from '../common/StatusView'
import { bySupplier, colOf, errMsg, vnd } from './rfqModel'

/* So sánh các nhà cung cấp cùng một lần gửi (batchId): đơn giá từng dòng và tổng, đánh dấu giá thấp nhất.
   Cùng lần gửi thì mọi yêu cầu chép từ cùng danh sách dòng, cùng thứ tự, nên khớp theo vị trí dòng.
   Tổng thấp nhất chỉ xét nhà cung cấp đã báo đủ mọi dòng (báo thiếu dòng thì tổng nhỏ không có nghĩa là rẻ hơn).
   Yêu cầu đã từ chối (hai bên) vẫn hiện nhưng không xét thấp nhất. Yêu cầu vừa bị xoá thì bỏ khỏi bảng và gọi onStale.
   Props: list (thẻ cùng lần gửi, >= 2), current (id đang mở), onOpen(id), onStale() */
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
  const items = data[0].items || []
  const out = d => d.status === 'rejected'
  const price = (d, i) => { const x = (d.items || [])[i]; return x && x.unitPrice != null ? Number(x.unitPrice) : null }
  const missing = d => (d.items || []).filter(x => x.unitPrice == null).length
  const full = data.filter(d => !out(d) && d.total != null && !missing(d)).map(d => Number(d.total))
  const best = full.length > 1 ? Math.min(...full) : null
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
          {items.map((it, i) => {
            const ps = data.map(d => price(d, i)), have = ps.filter((p, k) => p != null && !out(data[k]))
            const low = have.length > 1 ? Math.min(...have) : null
            return (
              <tr key={it.id}>
                <td className="stt">{i + 1}</td>
                <td className="nm">{it.productName || it.productCode}</td>
                <td className="r sl">{ptQty(it.quantity)}{it.unit ? ' ' + it.unit : ''}</td>
                {ps.map((p, k) => {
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
            {data.map(d => {
              const t = missing(d), low = best != null && !out(d) && !t && Number(d.total) === best
              return (
                <td key={d.id} className={'r' + (low ? ' low' : out(d) ? ' out' : '')}>{vnd(d.total)}
                  <small>{out(d) ? (bySupplier(d) ? 'Nhà cung cấp đã từ chối' : 'Bên mình đã đóng') : d.total == null ? (d.quotedAt ? 'Có giá bị ẩn với bạn' : 'Chưa báo giá') : t ? 'Thiếu giá ' + t + ' dòng' : low ? 'Thấp nhất' : 'Đủ mọi dòng'}</small></td>
              )
            })}
          </tr>
        </tfoot>
      </table>
    </div>
  )
}
