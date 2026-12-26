/* Khối "Content theo team" của tab Nhân sự & thiết lập: người viết content tự gắn vào việc tạo sau khi chọn */
import { useState } from 'react'
import { TEAMN } from '../lib/mktEngine'
import { useMktWriters } from '../lib/useMktWriters'

export default function MktTeamWriters({ scope, say }) {
  const box = useMktWriters(scope)
  const [busy, setBusy] = useState('') // team đang lưu
  const d = box.data

  const pick = (x, userId) => {
    setBusy(x.team)
    box.save({ team: x.team, userId, was: x.userId })
      .catch(e => say(e.message || 'Không lưu được'))
      .finally(() => setBusy(''))
  }

  return (
    <>
      <h2 className="mk-sec">Content theo team</h2>
      <div className="mk-card mk-scroll">
        <table className="mk-tbl">
          <thead>
            <tr><th>Team</th><th>Người viết content</th></tr>
          </thead>
          <tbody>
            {!d && (
              <tr>
                <td colSpan={2} className="mk-muted">
                  {box.status !== 'error' ? 'Đang tải…' : <>Không tải được content theo team: {box.error} <button type="button" className="mk-btn sm" onClick={() => box.reload(false)}>Thử lại</button></>}
                </td>
              </tr>
            )}
            {d && d.teams.map(x => (
              <tr key={x.team}>
                <td>{TEAMN[x.team]}</td>
                <td>
                  <select aria-label={`Người viết content ${TEAMN[x.team]}`} value={x.userId} disabled={!d.canEdit || !!busy} onChange={e => pick(x, e.target.value)}>
                    <option value="">Chưa chọn</option>
                    {x.userId && !x.available && <option value={x.userId}>{x.name || 'Tài khoản cũ'} (không còn giao được)</option>}
                    {d.members.map(m => <option key={m.id} value={m.id}>{m.name}</option>)}
                  </select>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mk-small mk-muted">Việc tạo sau khi chọn tự gắn người này làm content theo team của page, việc cũ giữ nguyên.</p>
    </>
  )
}
