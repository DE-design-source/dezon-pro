import { Fragment, useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money } from '../../lib/format.js'
import StatusView from '../common/StatusView'
import { askedQty, byLine, diffText, isAdded, isExcluded, missingOf, priceOf, qty, qtyChanged } from './rfqAnswer'
import { bySupplier, colOf, errMsg, vnd } from './rfqModel'

/* So sánh các nhà cung cấp cùng một lần gửi (batchId): đơn giá từng dòng và tổng, đánh dấu giá thấp nhất.
   Mỗi nhà cung cấp có thể nhận một danh sách dòng riêng: khớp theo lineId (mã dòng gốc), dòng thiếu lineId đứng riêng.
   Hàng: các dòng của yêu cầu đang mở trước, rồi các dòng chỉ có ở nhà cung cấp khác. "Không gửi" = không được hỏi dòng đó, "—" = chưa có giá.
   Cột Số lượng là số bên gửi yêu cầu; nhà cung cấp báo theo số khác thì ghi dưới đơn giá. Đơn giá vẫn so được, tổng thì không.
   Dòng nhà cung cấp tự thêm liệt kê riêng ở cuối theo từng nhà cung cấp, không so với ai.
   Tổng thấp nhất chỉ xét các nhà cung cấp nhận đúng cùng danh sách dòng với yêu cầu đang mở, báo đủ mọi dòng, không thêm / bỏ dòng, không đổi số lượng.
   Yêu cầu có dòng hoặc giá bị ẩn với người xem thì máy chủ trả total = null, nên không bao giờ được xét tổng.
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
  const maps = data.map((d, k) => byLine(d.items || [], k)), cur = maps[Math.max(0, data.findIndex(d => String(d.id) === String(current)))]
  if (!maps.some(m => m !== cur && [...cur.keys()].some(k => m.has(k)))) {
    return <StatusView kind="empty" title="Không có dòng chung để so sánh" message="Các nhà cung cấp trong cùng lần gửi có thể nhận dòng khác nhau. Trong các dòng bạn xem được, không dòng nào của yêu cầu này cũng được gửi cho nhà cung cấp khác." />
  }
  const lines = new Map(cur)
  maps.forEach(m => m.forEach((x, k) => { if (!lines.has(k)) lines.set(k, x) }))
  const same = maps.map(m => m.size === cur.size && [...cur.keys()].every(k => m.has(k)))
  const out = d => d.status === 'rejected'
  const missing = d => missingOf(d.items || []), diff = data.map(d => diffText(d.items || []))
  const adds = data.map((d, k) => ({ d, k, list: (d.items || []).filter(isAdded) })).filter(a => a.list.length)
  const full = data.filter((d, k) => same[k] && !diff[k] && !out(d) && d.total != null && !missing(d)).map(d => Number(d.total))
  const best = full.length > 1 ? Math.min(...full) : null
  const note = (d, k, low) => {
    if (out(d)) return bySupplier(d) ? 'Nhà cung cấp đã từ chối' : 'Bên mình đã đóng'
    if (d.total == null) return d.quotedAt ? 'Có giá bị ẩn với bạn' : 'Chưa báo giá'
    const t = missing(d), ds = [!same[k] && 'khác danh sách dòng', diff[k], t > 0 && 'thiếu giá ' + t + ' dòng'].filter(Boolean).join(', ')
    return ds ? ds[0].toUpperCase() + ds.slice(1) : low ? 'Thấp nhất' : 'Đủ mọi dòng'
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
            const ps = maps.map(m => priceOf(m.get(key))), have = ps.filter((p, k) => p != null && !out(data[k]))
            const low = have.length > 1 ? Math.min(...have) : null
            return (
              <tr key={key}>
                <td className="stt">{i + 1}</td>
                <td className="nm">{it.productName || it.productCode}</td>
                <td className="r sl">{qty(askedQty(it))}{it.unit ? ' ' + it.unit : ''}</td>
                {ps.map((p, k) => {
                  if (!maps[k].has(key)) return <td key={data[k].id} className="r out" title={'Không gửi dòng này cho ' + data[k].supplierName}>Không gửi</td>
                  const x = maps[k].get(key)
                  if (isExcluded(x)) return <td key={data[k].id} className="r out" title={data[k].supplierName + ' không báo giá dòng này'}>Không báo giá</td>
                  const min = p != null && p === low && !out(data[k])
                  return <td key={data[k].id} className={'r' + (min ? ' low' : out(data[k]) ? ' out' : '')} title={min ? 'Đơn giá thấp nhất' : undefined}>{p == null ? '—' : money(p)}{qtyChanged(x) && <small className="dif">Số lượng: {qty(x.quantity)}</small>}</td>
                })}
              </tr>
            )
          })}
          {adds.map(a => (
            <Fragment key={a.d.id}>
              <tr className="grp"><td colSpan={3 + data.length}>{a.d.supplierName} thêm<small>{a.list.length} dòng, không có trong yêu cầu, không so sánh</small></td></tr>
              {a.list.map((x, i) => (
                <tr key={x.id}>
                  <td className="stt">{i + 1}</td>
                  <td className="nm">{x.productName || x.productCode}</td>
                  <td className="r sl">{qty(x.quantity)}{x.unit ? ' ' + x.unit : ''}</td>
                  {data.map((d, k) => <td key={d.id} className={'r' + (out(d) ? ' out' : '')}>{k !== a.k ? '' : isExcluded(x) ? 'Không báo giá' : priceOf(x) == null ? '—' : money(x.unitPrice)}</td>)}
                </tr>
              ))}
            </Fragment>
          ))}
        </tbody>
        <tfoot>
          <tr>
            <td colSpan={3}>Tổng gồm VAT</td>
            {data.map((d, k) => {
              const low = best != null && same[k] && !diff[k] && !out(d) && !missing(d) && d.total != null && Number(d.total) === best
              return <td key={d.id} className={'r' + (low ? ' low' : out(d) ? ' out' : '')}>{vnd(d.total)}<small>{note(d, k, low)}</small></td>
            })}
          </tr>
        </tfoot>
      </table>
    </div>
  )
}
