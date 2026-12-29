/* Cột thông tin của ngăn chi tiết task: page, loại, người, deadline, lịch đăng, mô tả. Head sửa tại chỗ (lib/useTaskEdit), người khác chỉ xem. */
import { useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { FLEX, TEAMN } from '../lib/mktEngine'
import { avatarOf, fitsPage } from '../lib/taskModel'
import { Avatar } from './MktCommon'

/* Người giao được + người đang có trong việc (có thể đã khoá, đổi phòng) */
const withCurrent = (members, current) => [...members, ...current.filter(p => p && p.id && !members.some(m => m.id === p.id))]

/* locked: chỉ xem; people = {list: tài khoản, ctvs: cộng tác viên không có tài khoản, error} người giao được */
export default function MktTaskFields({ task, edit, locked, pages, types, people, onLoadPeople }) {
  const { val, save, type, commit } = edit
  const who = val('assignees')
  const toggle = (id, on) => {
    const next = on ? [...who, id] : who.filter(x => x !== id)
    if (next.length) save({ assignees: next })
    else edit.setErr('Chọn ít nhất 1 người thực hiện')
  }
  const by = avatarOf({ id: task.createdBy, name: task.createdByName })
  const content = task.contentBy && avatarOf(task.contentBy)
  const pg = pages.find(p => p.id === val('page'))
  const team = TEAMN[(pg || {}).team]
  const [allPeople, setAllPeople] = useState(false)   // hiện cả người team khác
  // người cùng team với page (và người đang có trong việc) trước; người team khác ẩn sau nút
  const everyone = withCurrent([...people.list, ...people.ctvs], task.assignees)
  const near = everyone.filter(p => fitsPage(p, pg) || who.includes(p.id))
  const far = everyone.filter(p => !near.includes(p))
  const shoot = val('type') === 'quay'
  return (
    <div className="mk-meta">
      <fieldset className="mk-meta-fs" disabled={locked}>
      <span>Page</span>
      <select aria-label="Page" value={val('page')} onChange={e => save({ page: e.target.value })}>
        {pages.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
      </select>
      <span>Loại</span>
      <select aria-label="Loại" value={val('type')} onChange={e => save({ type: e.target.value })}>
        {types.map(t => <option key={t.id} value={t.id}>{t.name}</option>)}
      </select>
      <span>Người thực hiện</span>
      <div className="mk-chips">
        {(allPeople ? [...near, ...far] : near).map(p => (
          <label key={p.id}>
            <input type="checkbox" checked={who.includes(p.id)} onChange={e => toggle(p.id, e.target.checked)} />
            {p.name}{p.ctv && ' · CTV'}
          </label>
        ))}
        {task.assignees.filter(p => !p.id).map(p => <label key={p.name}><input type="checkbox" checked disabled readOnly />{p.name}</label>)}
        {!locked && far.length > 0 && (
          <button type="button" className="mk-btn sm" aria-expanded={allPeople} onClick={() => setAllPeople(v => !v)}>
            {allPeople ? 'Ẩn người team khác' : `+ ${far.length} người team khác`}
          </button>
        )}
        {people.error && (
          <span className="mk-small" role="alert">
            <span className="mk-late">Không tải được danh sách người: {people.error}</span>{' '}
            <button type="button" className="mk-btn sm" onClick={() => onLoadPeople()}>Thử lại</button>
          </span>
        )}
      </div>
      <span>Content</span>
      <div>
        {FLEX.includes(val('page')) ? (
          <>
            <select aria-label="Content" value={val('contentBy')} onChange={e => save({ contentBy: e.target.value })}>
              {withCurrent(people.list, [task.contentBy]).map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
              <option value="">{task.contentBy && !task.contentBy.id ? task.contentBy.name : 'Không cần content'}</option>
            </select>{' '}
            <span className="mk-small mk-muted">page Dezon chọn linh hoạt</span>
          </>
        ) : content ? (
          <><Avatar id={content.id} staff={[content]} /> {content.name} <span className="mk-small mk-muted">tự gắn vào mọi task {team}</span></>
        ) : '—'}
      </div>
      <span>{shoot ? 'Ngày quay' : 'Deadline gửi duyệt'}</span>
      <DatePicker value={val('deadline')} ariaLabel={shoot ? 'Ngày quay' : 'Deadline gửi duyệt'} onChange={v => { if (v && v !== val('deadline')) save({ deadline: v }) }} />
      {!shoot && (
        <>
          <span>Lịch đăng</span>
          <div className="mk-row">
            <div className="mk-dp-wrap">
              <DatePicker
                value={val('publishDate')} clearable ariaLabel="Ngày đăng"
                onChange={v => save({ publishDate: v || '', publishTime: v ? val('publishTime') || '19:30' : '' })}
              />
            </div>
            <input
              type="time" aria-label="Giờ đăng" disabled={!val('publishDate')} value={val('publishTime')}
              onChange={e => type('publishTime', e.target.value)} onBlur={() => commit('publishTime')}
            />
          </div>
        </>
      )}
      <span>Người giao</span>
      <div className="mk-row" style={{ gap: 6 }}><Avatar id={by.id} staff={[by]} /> {by.name}</div>
      </fieldset>
      <span>Mô tả</span>
      <textarea
        rows={3} maxLength={5000} aria-label="Mô tả" readOnly={locked} value={val('description')}
        onChange={e => type('description', e.target.value)} onBlur={() => commit('description')}
      />
    </div>
  )
}
