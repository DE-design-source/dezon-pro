/* Hộp Tạo task (Head giao việc cho 1 người, thêm người ở ngăn chi tiết; thêm page của công ty tại chỗ; máy chủ kiểm lại mọi
   trường), hộp xác nhận xóa, ô thông báo, dòng báo nhanh. */
import { useEffect, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { TEAMN, addD, codeOf, dm, hm, todayDate, ymd } from '../lib/mktEngine'
import { addMktPage, createMktTask, listMktMembers } from '../api'
import { isAbort } from '../../QS/api/http'
import { fitsPage } from '../lib/taskModel'

const blank = pages => ({
  title: '', page: pages[0]?.id || '', type: 'post', who: '', deadline: ymd(addD(todayDate(), 2)), pubD: ymd(addD(todayDate(), 3)), pubT: '19:30', shootT: '09:00', place: '', desc: '',
})

/* Gắn vào trang khi mở, gỡ khi đóng: mỗi lần mở là một biểu mẫu mới */
/* posOf(username) -> chức danh hiện sau tên; onAdded('pages', page vừa thêm); onStale: người khác vừa thêm mục cùng tên */
export function CreateTaskDialog({ pages, types, posOf, onClose, onCreated, onAdded, onStale }) {
  const [first] = useState(() => blank(pages))
  const [f, setF] = useState(first)
  const [people, setPeople] = useState({ status: 'loading', list: [], error: '' })
  const [err, setErr] = useState('')
  const [pg0] = useState(() => (pages.length ? null : { name: '', team: 'BRANDS', code: '' }))   // công ty chưa có page: mở sẵn ô thêm page
  const [newPg, setNewPg] = useState(pg0)   // null = đang chọn trong danh sách
  const [sending, setSending] = useState(false)
  const [asking, setAsking] = useState(false)
  const boxRef = useRef(null)
  const titleRef = useRef(null)
  const sendRef = useRef(false)
  const [saving, setSaving] = useState(false)   // đang thêm page / loại
  const set = patch => { setErr(''); setF(prev => ({ ...prev, ...patch })) }

  const loadPeople = signal => {
    setPeople({ status: 'loading', list: [], error: '' })
    listMktMembers(signal).then(
      ({ members, ctvs }) => setPeople({ status: 'ready', list: [...members, ...ctvs], error: '' }),
      e => { if (!isAbort(e)) setPeople({ status: 'error', list: [], error: e.message }) },
    )
  }
  useEffect(() => {
    const ctl = new AbortController()
    loadPeople(ctl.signal)
    titleRef.current?.focus()
    return () => ctl.abort()
  }, [])

  const page = f.page || pages[0]?.id || ''   // hộp mở lúc công ty chưa có page, sau đó người khác thêm
  // người cùng team với page lên trước, người team khác xếp nhóm riêng; chưa chọn ai thì lấy người đầu cùng team
  const pgRow = pages.find(p => p.id === page)
  const near = people.list.filter(p => fitsPage(p, pgRow))
  const far = people.list.filter(p => !near.includes(p))
  const who = f.who || near[0]?.id || people.list[0]?.id || ''
  const adding = !!newPg
  const dirty = newPg !== pg0 || JSON.stringify(f) !== JSON.stringify(first)
  const add = (key, call, reset, pick) => {
    if (sendRef.current) return
    sendRef.current = true
    setSaving(true)
    setErr('')
    call().then(x => { onAdded(key, x); reset(null); set({ [pick]: x.id }) }, e => {
      setErr(e.message || 'Không thêm được')
      if (e.status === 409) onStale()
    }).finally(() => { sendRef.current = false; setSaving(false) })
  }
  const addPage = () => { if (newPg.name.trim()) add('pages', () => addMktPage(newPg), setNewPg, 'page') }
  const onEnter = fn => e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); fn() } }
  const askClose = () => {
    if (sending) return
    if (dirty) setAsking(true)
    else onClose()
  }
  useEffect(() => {
    const onKey = e => {
      // lịch đang mở thì Esc chỉ đóng lịch
      if (e.key !== 'Escape' || boxRef.current?.querySelector('.dp-pop')) return
      if (asking) setAsking(false)
      else askClose()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })

  const submit = e => {
    e.preventDefault()
    if (sendRef.current || adding) return
    if (!f.title.trim()) { setErr('Thiếu tên việc'); titleRef.current?.focus(); return }
    if (!who) return
    sendRef.current = true
    setSending(true)
    setErr('')
    setAsking(false)
    createMktTask({
      title: f.title.trim(), page, type: f.type, assignees: [who], deadline: f.deadline, description: f.desc,
      ...(shoot ? { shootTime: f.shootT, shootPlace: f.place.trim() } : { publishDate: f.pubD, publishTime: f.pubT }),
    }).then(onCreated, ex => {
      sendRef.current = false
      setSending(false)
      setErr(ex.message || 'Không tạo được việc')
    })
  }

  const noPeople = people.status === 'ready' && !people.list.length
  const shoot = f.type === 'quay'
  return (
    <>
      <div className="mk-backdrop on" onClick={askClose} />
      <div ref={boxRef} className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Tạo task">
        <h2>Tạo task</h2>
        <form onSubmit={submit}>
          <label>
            {shoot ? 'Tên buổi quay' : 'Tên task'}
            <input
              ref={titleRef} type="text" required maxLength={300} value={f.title} onChange={e => set({ title: e.target.value })}
              placeholder={shoot ? '[D.F] Quay tiến độ Villa Cao Thắng' : '[D.F] Post tiến độ Villa Cao Thắng'}
            />
          </label>
          <div className="mk-row">
            <label style={{ flex: 1 }}>
              Page
              <select
                value={newPg ? '__new' : page}
                onChange={e => { if (e.target.value === '__new') setNewPg({ name: '', team: 'BRANDS', code: '' }); else { setNewPg(null); set({ page: e.target.value }) } }}
              >
                {pages.map(p => <option key={p.id} value={p.id}>{p.name} · {TEAMN[p.team]}</option>)}
                <option value="__new">+ Thêm page mới…</option>
              </select>
            </label>
            <label style={{ flex: 1 }}>
              Loại
              <select value={f.type} onChange={e => set({ type: e.target.value })}>
                {types.map(t => <option key={t.id} value={t.id}>{t.name}</option>)}
              </select>
            </label>
          </div>
          {newPg && (
            <div className="mk-row">
              <input
                type="text" autoFocus maxLength={60} placeholder="Tên page mới" aria-label="Tên page mới" style={{ flex: '2 1 160px' }}
                value={newPg.name} onChange={e => setNewPg({ ...newPg, name: e.target.value })} onKeyDown={onEnter(addPage)}
              />
              <select aria-label="Team của page mới" style={{ flex: '1 1 120px' }} value={newPg.team} onChange={e => setNewPg({ ...newPg, team: e.target.value })}>
                {Object.entries(TEAMN).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
              </select>
              <input
                type="text" maxLength={10} placeholder={`Mã, vd ${codeOf(newPg.name || 'Decox')}`} aria-label="Mã page mới" style={{ flex: '1 1 90px' }}
                value={newPg.code} onChange={e => setNewPg({ ...newPg, code: e.target.value })} onKeyDown={onEnter(addPage)}
              />
              <button type="button" className="mk-btn pri" disabled={saving || !newPg.name.trim()} onClick={addPage}>Thêm</button>
              {pages.length > 0 && <button type="button" className="mk-btn" disabled={saving} onClick={() => setNewPg(null)}>Bỏ</button>}
            </div>
          )}
          <label>
            Người thực hiện
            <select value={who} onChange={e => set({ who: e.target.value })}>
              {people.status === 'loading' && <option value="">Đang tải…</option>}
              {near.map(p => <option key={p.id} value={p.id}>{p.name}{p.ctv ? ' · CTV' : posOf(p.username) ? ` · ${posOf(p.username)}` : ''}</option>)}
              {far.length > 0 && (
                <optgroup label="Người team khác">
                  {far.map(p => <option key={p.id} value={p.id}>{p.name}{p.ctv ? ' · CTV' : posOf(p.username) ? ` · ${posOf(p.username)}` : ''}</option>)}
                </optgroup>
              )}
            </select>
            {noPeople && <span className="mk-small mk-muted">Chưa có tài khoản phòng Marketing. Đặt phòng ban Marketing cho tài khoản ở Cài đặt, Công ty.</span>}
          </label>
          {people.status === 'error' && (
            <div className="mk-row" role="alert">
              <span className="mk-late">Không tải được danh sách người: {people.error}</span>
              <button type="button" className="mk-btn sm" onClick={() => loadPeople()}>Thử lại</button>
            </div>
          )}
          <div className="mk-row">
            <div className="mk-fld" style={{ flex: 1 }}>
              <span>{shoot ? 'Ngày quay' : 'Deadline gửi duyệt'}</span>
              <DatePicker value={f.deadline} ariaLabel={shoot ? 'Ngày quay' : 'Deadline gửi duyệt'} onChange={v => { if (v) set({ deadline: v }) }} />
            </div>
            {shoot && (
              <label style={{ flex: 1 }}>
                Giờ quay
                <input type="time" value={f.shootT} onChange={e => set({ shootT: e.target.value })} />
              </label>
            )}
          </div>
          {shoot ? (
            <label>
              Địa điểm
              <input type="text" maxLength={300} placeholder="Công trình, studio…" value={f.place} onChange={e => set({ place: e.target.value })} />
            </label>
          ) : (
            <div className="mk-row">
              <div className="mk-fld" style={{ flex: 1 }}>
                <span>Ngày đăng</span>
                <DatePicker value={f.pubD} ariaLabel="Ngày đăng" onChange={v => { if (v) set({ pubD: v }) }} />
              </div>
              <label style={{ flex: 1 }}>
                Giờ đăng
                <input type="time" value={f.pubT} onChange={e => set({ pubT: e.target.value })} />
              </label>
            </div>
          )}
          <label>
            Mô tả / brief
            <textarea rows={3} maxLength={5000} value={f.desc} onChange={e => set({ desc: e.target.value })} />
          </label>
          <p className="mk-small mk-muted" style={{ margin: 0 }}>
            Content của team được tự gắn vào task. Người thực hiện nhận thông báo ngay.
          </p>
          {err && <p className="mk-small mk-late" role="alert" style={{ margin: 0 }}>{err}</p>}
          {/* key riêng: không để React dùng lại nút "Nhập tiếp" làm nút gửi "Tạo" ngay trong lúc bấm */}
          {asking ? (
            <div key="hoi" className="mk-row" role="alert">
              <span>Bỏ nội dung đang nhập?</span>
              <span className="mk-sp" />
              <button type="button" className="mk-btn" onClick={() => setAsking(false)}>Nhập tiếp</button>
              <button type="button" className="mk-btn bad" onClick={onClose}>Bỏ và đóng</button>
            </div>
          ) : (
            <div key="nut" className="mk-row">
              <span className="mk-sp" />
              <button type="button" className="mk-btn" disabled={sending} onClick={askClose}>Hủy</button>
              <button type="submit" className="mk-btn pri" disabled={sending || !who || adding}>{sending ? 'Đang tạo…' : 'Tạo'}</button>
            </div>
          )}
        </form>
      </div>
    </>
  )
}

export function DeleteTaskDialog({ task, onClose, onConfirm }) {
  const okRef = useRef(null)
  useEffect(() => { okRef.current.focus() }, [])
  const done = ['approved', 'posted'].includes(task.status)
  return (
    <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Xóa task">
      <h2>Xóa task này?</h2>
      <p style={{ margin: '0 0 8px' }}><b>{task.title}</b></p>
      <p className="mk-small mk-muted" style={{ margin: '0 0 14px' }}>
        Bấm giờ, trao đổi và sản phẩm gửi duyệt của task sẽ bị xóa cùng.
        {done ? ' Task đã được duyệt nên sẽ không còn trong Hiệu suất và Chi phí.' : ''} Sau khi xóa còn 10 giây để hoàn tác.
      </p>
      <div className="mk-row">
        <span className="mk-sp" />
        <button type="button" className="mk-btn" onClick={onClose}>Hủy</button>
        <button
          ref={okRef} type="button" className="mk-btn pri"
          style={{ background: 'var(--mk-bad)', borderColor: 'var(--mk-bad)' }} onClick={onConfirm}
        >
          Xóa task
        </button>
      </div>
    </div>
  )
}

/* list, onRetry: lib/useNotifs; onPick(n): bấm 1 thông báo */
export function NotifPopover({ list, onPick, onRetry }) {
  return (
    <div className="mk-pop on" role="dialog" aria-label="Thông báo">
      {list.st === 'loading' && <div className="mk-pop-it mk-muted" role="status">Đang tải…</div>}
      {list.st === 'error' && (
        <div className="mk-pop-it mk-row" role="alert">
          <span className="mk-late">Không tải được thông báo: {list.err}</span>
          <button type="button" className="mk-btn sm" onClick={onRetry}>Thử lại</button>
        </div>
      )}
      {list.st === 'ready' && !list.items.length && <div className="mk-pop-it mk-muted">Chưa có thông báo.</div>}
      {list.items.map(n => (
        <div
          key={n.id} role="button" tabIndex={0} className={`mk-pop-it${n.read ? '' : ' u'}`}
          onClick={() => onPick(n)} onKeyDown={e => { if (e.key === 'Enter') onPick(n) }}
        >
          {n.body || n.title}
          <div className="mk-small mk-muted">{n.title && n.body ? `${n.title} · ` : ''}{dm(+new Date(n.at))} {hm(n.at)}</div>
        </div>
      ))}
    </div>
  )
}

/* undos: các việc vừa xóa [{id, title}], mỗi việc một dòng có nút Hoàn tác riêng */
export function Toast({ msg, undos, onUndo }) {
  const many = undos.length > 1 || !!msg
  return (
    <div className={`mk-toast on${many ? ' many' : ''}`} role="status">
      {msg && <span>{msg}</span>}
      {undos.map(x => (
        <div key={x.id} className="mk-toast-row">
          <span>{many ? `Đã xóa task "${x.title}"` : 'Đã xóa task'}</span>
          <button type="button" className="mk-btn sm" aria-label={`Hoàn tác xóa ${x.title}`} onClick={() => onUndo(x)}>Hoàn tác</button>
        </div>
      ))}
    </div>
  )
}
