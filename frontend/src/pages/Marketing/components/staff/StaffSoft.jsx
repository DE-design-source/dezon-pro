/* Phần mềm của tháng đang chọn, lưu ở máy chủ (items = useMktItems). onAskRemove({name, note, remove}) mở hộp hỏi xoá */
import { useRef, useState } from 'react'
import { fmt } from '../../lib/mktEngine'
import { MoneyInput } from '../MktCommon'
import MktCard from '../MktCard'
import ItemCell from './ItemCell'
import ItemsState, { staleNote } from './ItemsState'

const NEW = { name: '', cost: 0, cyc: 'month' }

export default function StaffSoft({ items, onAskRemove, say }) {
  const [draft, setDraft] = useState(NEW)
  const [adding, setAdding] = useState(false)
  const lock = useRef(false)
  const list = items.data ? items.data.software : []

  const save = (x, key) => (v, seen) => items.edit(x.id, { [key]: v }, seen)
  const add = () => {
    if (lock.current) return
    const name = draft.name.trim()
    if (!name) { say('Chưa nhập tên phần mềm'); return }
    if (!draft.cost) { say('Chưa nhập chi phí phần mềm'); return }
    lock.current = true
    setAdding(true)
    items.add({ kind: 'software', name, price: draft.cost, cycle: draft.cyc })
      .then(() => setDraft(NEW), e => say(e.message || 'Chưa thêm được, thử lại.'))
      .finally(() => { lock.current = false; setAdding(false) })
  }
  const askRemove = x => onAskRemove({
    name: x.name,
    note: `Chi phí ${fmt(x.monthly)} đ / tháng sẽ không còn tính. Xóa rồi không hoàn tác được.`,
    remove: () => items.remove(x.id, x.updatedAt),
  })
  const total = list.reduce((a, x) => a + x.monthly, 0)
  const cycles = <><option value="month">Tháng</option><option value="year">Năm</option></>

  return (
    <MktCard icon="layers" title="Phần mềm" note={staleNote(items)}>
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr><th>Phần mềm</th><th className="n">Chi phí</th><th>Chu kỳ</th><th className="n">Chi phí/tháng</th><th /></tr>
        </thead>
        <tbody>
          {!items.data && <ItemsState items={items} cols={5} />}
          {items.data && !list.length && <tr><td colSpan={5} className="mk-muted">Chưa có phần mềm nào.</td></tr>}
          {list.map(x => (
            <tr key={x.id}>
              <td>
                <ItemCell className="mk-set-name" maxLength={100} value={x.name} seen={x.updatedAt} label="Tên phần mềm" say={say} onSave={save(x, 'name')} />
              </td>
              <td className="n">
                <ItemCell kind="money" className="mk-money" value={x.price} seen={x.updatedAt} label={`Chi phí ${x.name}`} say={say} onSave={save(x, 'price')} />
              </td>
              <td>
                <select
                  aria-label={`Chu kỳ thanh toán ${x.name}`} value={x.cycle}
                  onChange={ev => save(x, 'cycle')(ev.target.value, x.updatedAt).catch(e => say(e.message || 'Chưa lưu được, thử lại.'))}
                >
                  {cycles}
                </select>
              </td>
              <td className="n">{fmt(x.monthly)}</td>
              <td>
                <button type="button" className="mk-btn sm" aria-label={`Xóa phần mềm ${x.name}`} onClick={() => askRemove(x)}>Xóa</button>
              </td>
            </tr>
          ))}
          {items.data && <tr className="mk-addrow">
            <td><input type="text" className="mk-set-name" placeholder="Thêm phần mềm mới…" aria-label="Tên phần mềm mới" value={draft.name} onChange={e => setDraft(p => ({ ...p, name: e.target.value }))} /></td>
            <td className="n"><MoneyInput placeholder="Chi phí" aria-label="Chi phí phần mềm mới" value={draft.cost} onChangeValue={val => setDraft(p => ({ ...p, cost: val }))} /></td>
            <td>
              <select aria-label="Chu kỳ phần mềm mới" value={draft.cyc} onChange={e => setDraft(p => ({ ...p, cyc: e.target.value }))}>
                {cycles}
              </select>
            </td>
            <td />
            <td><button type="button" className="mk-btn sm pri" disabled={adding} onClick={add}>Thêm</button></td>
          </tr>}
          {items.data && <tr className="mk-total">
            <td colSpan={3}><b>Tổng</b></td>
            <td className="n"><b>{fmt(total)}</b></td>
            <td />
          </tr>}
        </tbody>
      </table>
    </MktCard>
  )
}
