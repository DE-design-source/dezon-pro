import { useMemo, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { fmtDate, qbNorm_ } from '../../lib/format.js'
import { COLS, colOf, vnd } from './rfqModel'
import { RfqTags } from './RfqBoard'

/* Kiểu xem Danh sách: mỗi yêu cầu một dòng, bấm đầu cột để sắp xếp, bấm dòng để mở chi tiết.
   Props: cards (đã lọc), canPrice, onOpen(card), empty (câu khi không có dòng) */
const HEADS = [
  ['supplierName', 'Nhà cung cấp'], ['projectName', 'Dự án'], ['status', 'Trạng thái'], ['itemCount', 'Số dòng', 'r'], ['total', 'Tổng báo giá', 'r'],
  ['deadline', 'Hạn trả lời'], ['createdAt', 'Ngày gửi'], ['createdByName', 'Người gửi'],
]
const val = (c, k) => {
  if (k === 'status') return COLS.findIndex(x => x.key === c.status)
  const v = c[k]
  if (v == null || v === '') return null
  return k === 'itemCount' || k === 'total' ? Number(v) : qbNorm_(v)
}

export default function RfqList({ cards, canPrice, onOpen, empty }) {
  const [sort, setSort] = useState({ k: 'createdAt', d: -1 })
  const rows = useMemo(() => cards.slice().sort((a, b) => {
    const x = val(a, sort.k), y = val(b, sort.k)
    if (x === y) return 0
    if (x === null) return 1   // ô trống luôn ở cuối
    if (y === null) return -1
    return (x < y ? -1 : 1) * sort.d
  }), [cards, sort])
  const heads = HEADS.filter(h => canPrice || h[0] !== 'total')
  return (
    <div className="qsrq-list">
      <table className="qsrq-tbl">
        <thead>
          <tr>
            <th className="stt">STT</th>
            {heads.map(([k, lb, r]) => (
              <th key={k} className={(r || '') + (sort.k === k ? ' on' : '')} aria-sort={sort.k === k ? (sort.d > 0 ? 'ascending' : 'descending') : undefined}>
                <button type="button" title={'Sắp xếp theo ' + lb.toLowerCase()} onClick={() => setSort(s => ({ k, d: s.k === k ? -s.d : 1 }))}>
                  {lb}{sort.k === k && <Icon name={sort.d > 0 ? 'chevronUp' : 'chevronDown'} size={13} />}
                </button>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((c, i) => (
            <tr key={c.id} tabIndex={0} title="Bấm để xem chi tiết" onClick={() => onOpen(c)} onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); onOpen(c) } }}>
              <td className="stt">{i + 1}</td>
              <td className="nm">{c.supplierName}</td>
              <td>{c.projectName || c.projectCode}</td>
              <td><span className="qsrq-st" style={{ '--lane': colOf(c.status).color }}>{colOf(c.status).label}</span> <RfqTags c={c} /></td>
              <td className="r">{c.itemCount}</td>
              {canPrice && <td className="r nm">{c.total == null ? '—' : vnd(c.total).replace(' đ', '')}</td>}
              <td>{fmtDate(c.deadline)}</td>
              <td>{fmtDate(c.createdAt)}</td>
              <td>{c.createdByName || '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {!rows.length && <div className="qsrq-none">{empty}</div>}
    </div>
  )
}
