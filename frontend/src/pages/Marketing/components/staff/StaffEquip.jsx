/* Thiết bị khấu hao của tháng đang chọn, lưu ở máy chủ (items = useMktItems). onAskRemove({name, note, remove}) mở hộp hỏi xoá */
import { useRef, useState } from 'react'
import { fmt } from '../../lib/mktEngine'
import { MoneyInput } from '../MktCommon'
import MktCard from '../MktCard'
import ItemCell from './ItemCell'
import ItemsState, { staleNote } from './ItemsState'

const NEW = { name: '', qty: 1, price: 0, years: 3, shoot: true }

export default function StaffEquip({ items, onAskRemove, say }) {
  const [draft, setDraft] = useState(NEW)
  const [adding, setAdding] = useState(false)
  const lock = useRef(false)
  const list = items.data ? items.data.equipment : []

  const save = (e, key) => (v, seen) => items.edit(e.id, { [key]: v }, seen)
  const add = () => {
    if (lock.current) return
    const name = draft.name.trim()
    if (!name) { say('Chưa nhập tên thiết bị'); return }
    if (!draft.price) { say('Chưa nhập đơn giá thiết bị'); return }
    lock.current = true
    setAdding(true)
    items.add({ kind: 'equipment', name, qty: Number(draft.qty), price: draft.price, years: Number(draft.years), shoot: draft.shoot })
      .then(() => setDraft(NEW), e => say(e.message || 'Chưa thêm được, thử lại.'))
      .finally(() => { lock.current = false; setAdding(false) })
  }
  const askRemove = e => onAskRemove({
    name: e.name,
    note: `Khấu hao ${fmt(e.monthly)} đ / tháng sẽ không còn tính. Xóa rồi không hoàn tác được.`,
    remove: () => items.remove(e.id, e.updatedAt),
  })

  const count = list.reduce((a, e) => a + e.qty, 0)
  const value = list.reduce((a, e) => a + e.qty * e.price, 0)
  const dep = list.reduce((a, e) => a + e.monthly, 0)

  return (
    <MktCard icon="laptop" title="Thiết bị" note={staleNote(items)}>
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr>
            <th>Thiết bị</th><th className="n">Số lượng</th><th className="n">Đơn giá</th>
            <th className="n">Số năm</th><th className="n">Khấu hao/tháng</th><th className="mk-set-ck">Dùng khi quay</th><th />
          </tr>
        </thead>
        <tbody>
          {!items.data && <ItemsState items={items} cols={7} />}
          {items.data && !list.length && <tr><td colSpan={7} className="mk-muted">Chưa có thiết bị nào.</td></tr>}
          {list.map(e => (
            <tr key={e.id}>
              <td>
                <ItemCell className="mk-set-name" maxLength={100} value={e.name} seen={e.updatedAt} label="Tên thiết bị" say={say} onSave={save(e, 'name')} />
              </td>
              <td className="n">
                <ItemCell kind="num" min="1" step="1" className="mk-set-num" value={e.qty} seen={e.updatedAt} label={`Số lượng ${e.name}`} say={say} onSave={save(e, 'qty')} />
              </td>
              <td className="n">
                <ItemCell kind="money" className="mk-money" value={e.price} seen={e.updatedAt} label={`Đơn giá ${e.name}`} say={say} onSave={save(e, 'price')} />
              </td>
              <td className="n">
                <ItemCell kind="num" step="0.5" min="0.5" className="mk-set-num" value={e.years} seen={e.updatedAt} label={`Số năm khấu hao ${e.name}`} say={say} onSave={save(e, 'years')} />
              </td>
              <td className="n">{fmt(e.monthly)}</td>
              <td className="mk-set-ck">
                <input
                  type="checkbox" checked={e.shoot} aria-label={`Dùng khi quay: ${e.name}`}
                  onChange={ev => save(e, 'shoot')(ev.target.checked, e.updatedAt).catch(x => say(x.message || 'Chưa lưu được, thử lại.'))}
                />
              </td>
              <td>
                <button type="button" className="mk-btn sm" aria-label={`Xóa thiết bị ${e.name}`} onClick={() => askRemove(e)}>Xóa</button>
              </td>
            </tr>
          ))}
          {items.data && <tr className="mk-addrow">
            <td><input type="text" className="mk-set-name" placeholder="Thêm thiết bị mới…" aria-label="Tên thiết bị mới" value={draft.name} onChange={e => setDraft(p => ({ ...p, name: e.target.value }))} /></td>
            <td className="n"><input type="number" min="1" step="1" className="mk-set-num" aria-label="Số lượng thiết bị mới" value={draft.qty} onChange={e => setDraft(p => ({ ...p, qty: e.target.value }))} /></td>
            <td className="n"><MoneyInput placeholder="Đơn giá" aria-label="Đơn giá thiết bị mới" value={draft.price} onChangeValue={val => setDraft(p => ({ ...p, price: val }))} /></td>
            <td className="n"><input type="number" step="0.5" min="0.5" className="mk-set-num" aria-label="Số năm khấu hao thiết bị mới" value={draft.years} onChange={e => setDraft(p => ({ ...p, years: e.target.value }))} /></td>
            <td />
            <td className="mk-set-ck"><input type="checkbox" checked={draft.shoot} aria-label="Thiết bị mới dùng khi quay" onChange={e => setDraft(p => ({ ...p, shoot: e.target.checked }))} /></td>
            <td><button type="button" className="mk-btn sm pri" disabled={adding} onClick={add}>Thêm</button></td>
          </tr>}
          {items.data && <tr className="mk-total">
            <td colSpan={4}>
              <b>Tổng</b>{' '}
              <span className="mk-small mk-muted">· {fmt(count)} món, giá trị mua {fmt(value)} đ</span>
            </td>
            <td className="n"><b>{fmt(dep)}</b></td>
            <td colSpan={2} />
          </tr>}
        </tbody>
      </table>
    </MktCard>
  )
}
