/* Phần mềm, còn là bản trong trình duyệt. onChange(hàm danh sách cũ -> mới); onAskRemove({name, note, remove}) mở hộp hỏi xoá */
import { useState } from 'react'
import { fmt } from '../../lib/mktEngine'
import { MoneyInput } from '../MktCommon'
import MktCard from '../MktCard'

const NEW = { name: '', cost: 0, cyc: 'm' }
const perMonth = (cost, cyc) => Math.round(cyc === 'y' ? cost / 12 : cost)

export default function StaffSoft({ list, onChange, onAskRemove, say }) {
  const [draft, setDraft] = useState(NEW)

  const patch = (i, next) => onChange(l => l.map((x, j) => (j === i ? { ...x, ...next(x) } : x)))
  const add = () => {
    const name = draft.name.trim()
    if (!name) { say('Chưa nhập tên phần mềm'); return }
    if (!draft.cost) { say('Chưa nhập chi phí phần mềm'); return }
    const item = { name, cost: draft.cost, cyc: draft.cyc, m: perMonth(draft.cost, draft.cyc) }
    onChange(l => [...l, item])
    setDraft(NEW)
  }
  const askRemove = (x, i) => onAskRemove({
    name: x.name,
    note: `Chi phí ${fmt(x.m)} đ / tháng sẽ không còn tính. Xóa rồi không hoàn tác được.`,
    remove: () => onChange(l => l.filter((_, j) => j !== i)),
  })
  const total = list.reduce((a, x) => a + (+x.m || 0), 0)
  const cycles = <><option value="m">Tháng</option><option value="y">Năm</option></>

  return (
    <MktCard icon="layers" title="Phần mềm">
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr><th>Phần mềm</th><th className="n">Chi phí</th><th>Chu kỳ</th><th className="n">Chi phí/tháng</th><th /></tr>
        </thead>
        <tbody>
          {list.map((x, i) => (
            // khoá theo vị trí: khoá có tên thì mỗi chữ gõ vào ô tên sẽ dựng lại dòng và mất con trỏ
            <tr key={i}>
              <td>
                <input type="text" className="mk-set-name" value={x.name} aria-label="Tên phần mềm" onChange={ev => patch(i, () => ({ name: ev.target.value }))} />
              </td>
              <td className="n">
                <MoneyInput value={x.cost || 0} aria-label={`Chi phí ${x.name}`} onCommit={val => patch(i, z => ({ cost: val, m: perMonth(val, z.cyc) }))} />
              </td>
              <td>
                <select aria-label={`Chu kỳ thanh toán ${x.name}`} value={x.cyc || 'm'} onChange={ev => patch(i, z => ({ cyc: ev.target.value, m: perMonth(+z.cost || 0, ev.target.value) }))}>
                  {cycles}
                </select>
              </td>
              <td className="n">{fmt(x.m)}</td>
              <td>
                <button type="button" className="mk-btn sm" aria-label={`Xóa phần mềm ${x.name}`} onClick={() => askRemove(x, i)}>Xóa</button>
              </td>
            </tr>
          ))}
          <tr className="mk-addrow">
            <td><input type="text" className="mk-set-name" placeholder="Thêm phần mềm mới…" aria-label="Tên phần mềm mới" value={draft.name} onChange={e => setDraft(p => ({ ...p, name: e.target.value }))} /></td>
            <td className="n"><MoneyInput placeholder="Chi phí" aria-label="Chi phí phần mềm mới" value={draft.cost} onChangeValue={val => setDraft(p => ({ ...p, cost: val }))} /></td>
            <td>
              <select aria-label="Chu kỳ phần mềm mới" value={draft.cyc} onChange={e => setDraft(p => ({ ...p, cyc: e.target.value }))}>
                {cycles}
              </select>
            </td>
            <td />
            <td><button type="button" className="mk-btn sm pri" onClick={add}>Thêm</button></td>
          </tr>
          <tr className="mk-total">
            <td colSpan={3}><b>Tổng</b></td>
            <td className="n"><b>{fmt(total)}</b></td>
            <td />
          </tr>
        </tbody>
      </table>
    </MktCard>
  )
}
