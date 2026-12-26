/* Thiết bị khấu hao, còn là bản trong trình duyệt. onChange(hàm danh sách cũ -> mới); onAskRemove({name, note, remove}) mở hộp hỏi xoá */
import { useState } from 'react'
import { fmt } from '../../lib/mktEngine'
import { MoneyInput } from '../MktCommon'
import MktCard from '../MktCard'

const NEW = { name: '', qty: 1, price: 0, years: 3, shoot: true }
const depOf = (qty, price, years) => Math.round(qty * price / (years * 12))

export default function StaffEquip({ list, onChange, onAskRemove, say }) {
  const [draft, setDraft] = useState(NEW)

  const patch = (i, next) => onChange(l => l.map((x, j) => (j === i ? { ...x, ...next(x) } : x)))
  const add = () => {
    const name = draft.name.trim()
    if (!name) { say('Chưa nhập tên thiết bị'); return }
    if (!draft.price) { say('Chưa nhập đơn giá thiết bị'); return }
    const qty = Math.max(1, Math.round(+draft.qty || 1))
    const years = +draft.years || 3
    const item = { id: 'eq' + Date.now(), name, qty, price: draft.price, years, dep: depOf(qty, draft.price, years), shoot: draft.shoot }
    onChange(l => [...l, item])
    setDraft(NEW)
  }
  const askRemove = (e, i) => onAskRemove({
    name: e.name,
    note: `Khấu hao ${fmt(e.dep)} đ / tháng sẽ không còn tính. Xóa rồi không hoàn tác được.`,
    remove: () => onChange(l => l.filter((_, j) => j !== i)),
  })

  const count = list.reduce((a, e) => a + (e.qty || 1), 0)
  const value = list.reduce((a, e) => a + (e.qty || 1) * (+e.price || 0), 0)
  const dep = list.reduce((a, e) => a + (+e.dep || 0), 0)

  return (
    <MktCard icon="laptop" title="Thiết bị">
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr>
            <th>Thiết bị</th><th className="n">Số lượng</th><th className="n">Đơn giá</th>
            <th className="n">Số năm</th><th className="n">Khấu hao/tháng</th><th>Dùng khi quay</th><th />
          </tr>
        </thead>
        <tbody>
          {list.map((e, i) => (
            <tr key={e.id || i}>
              <td>
                <input type="text" className="mk-set-name" value={e.name} aria-label="Tên thiết bị" onChange={ev => patch(i, () => ({ name: ev.target.value }))} />
              </td>
              <td className="n">
                <input
                  type="number" min="1" step="1" className="mk-set-num" value={e.qty || 1} aria-label={`Số lượng ${e.name}`}
                  onChange={ev => patch(i, x => { const q = Math.max(1, Math.round(+ev.target.value || 1)); return { qty: q, dep: depOf(q, +x.price || 0, +x.years || 1) } })}
                />
              </td>
              <td className="n">
                <MoneyInput value={e.price || 0} aria-label={`Đơn giá ${e.name}`} onCommit={val => patch(i, x => ({ price: val, dep: depOf(x.qty || 1, val, +x.years || 1) }))} />
              </td>
              <td className="n">
                <input
                  type="number" step="0.5" min="0.5" className="mk-set-num" value={e.years || 3} aria-label={`Số năm khấu hao ${e.name}`}
                  onChange={ev => patch(i, x => { const y = +ev.target.value || 1; return { years: y, dep: depOf(x.qty || 1, +x.price || 0, y) } })}
                />
              </td>
              <td className="n">{fmt(e.dep)}</td>
              <td>
                <input type="checkbox" checked={!!e.shoot} aria-label={`Dùng khi quay: ${e.name}`} onChange={ev => patch(i, () => ({ shoot: ev.target.checked }))} />
              </td>
              <td>
                <button type="button" className="mk-btn sm" aria-label={`Xóa thiết bị ${e.name}`} onClick={() => askRemove(e, i)}>Xóa</button>
              </td>
            </tr>
          ))}
          <tr className="mk-addrow">
            <td><input type="text" className="mk-set-name" placeholder="Thêm thiết bị mới…" aria-label="Tên thiết bị mới" value={draft.name} onChange={e => setDraft(p => ({ ...p, name: e.target.value }))} /></td>
            <td className="n"><input type="number" min="1" step="1" className="mk-set-num" aria-label="Số lượng thiết bị mới" value={draft.qty} onChange={e => setDraft(p => ({ ...p, qty: e.target.value }))} /></td>
            <td className="n"><MoneyInput placeholder="Đơn giá" aria-label="Đơn giá thiết bị mới" value={draft.price} onChangeValue={val => setDraft(p => ({ ...p, price: val }))} /></td>
            <td className="n"><input type="number" step="0.5" min="0.5" className="mk-set-num" aria-label="Số năm khấu hao thiết bị mới" value={draft.years} onChange={e => setDraft(p => ({ ...p, years: e.target.value }))} /></td>
            <td />
            <td><input type="checkbox" checked={draft.shoot} aria-label="Thiết bị mới dùng khi quay" onChange={e => setDraft(p => ({ ...p, shoot: e.target.checked }))} /></td>
            <td><button type="button" className="mk-btn sm pri" onClick={add}>Thêm</button></td>
          </tr>
          <tr className="mk-total">
            <td colSpan={4}>
              <b>Tổng</b>{' '}
              <span className="mk-small mk-muted">· {fmt(count)} món, giá trị mua {fmt(value)} đ</span>
            </td>
            <td className="n"><b>{fmt(dep)}</b></td>
            <td colSpan={2} />
          </tr>
        </tbody>
      </table>
    </MktCard>
  )
}
