/* Các hộp thoại (Tạo task / Đặt lịch quay, Hủy buổi quay, Xác nhận xóa), Popover thông báo và Toast hoàn tác */
import { useEffect, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { CANCEL_R, DOW, PAGES, TEAMN, TYPES, active, addD, dm, fullOf, hm, todayDate, ymd } from '../lib/mktEngine'

export function CreateTaskDialog({ open, initialType, staff, me, onClose, onCreate }) {
  const isShootInit = initialType === 'quay'
  const defTeam = me?.team === 'THAU' ? 'THAU' : 'BRANDS'
  const defPage = defTeam === 'THAU' ? 'dc' : 'decox'
  const eligible = staff.filter(s => (s.role === 'prod' || s.role === 'ctv') && active(s))

  const [title, setTitle] = useState('')
  const [page, setPage] = useState(defPage)
  const [type, setType] = useState(isShootInit ? 'quay' : 'post')
  const [who, setWho] = useState(eligible[0]?.id || '')
  const [dl, setDl] = useState(ymd(addD(todayDate(), 2)))
  const [pubD, setPubD] = useState(ymd(addD(todayDate(), 3)))
  const [pubT, setPubT] = useState('19:30')
  const [shootTime, setShootTime] = useState('09:00')
  const [place, setPlace] = useState('')
  const [desc, setDesc] = useState('')
  const titleRef = useRef(null)

  useEffect(() => {
    if (open) {
      setTitle('')
      setPage(defPage)
      setType(initialType === 'quay' ? 'quay' : 'post')
      setWho(eligible[0]?.id || '')
      setDl(ymd(addD(todayDate(), 2)))
      setPubD(ymd(addD(todayDate(), 3)))
      setPubT('19:30')
      setShootTime('09:00')
      setPlace('')
      setDesc('')
      setTimeout(() => titleRef.current?.focus(), 0)
    }
  }, [open, initialType]) // eslint-disable-line react-hooks/exhaustive-deps

  if (!open) return null
  const isShoot = type === 'quay'
  const typeChoices = Object.entries(TYPES).filter(([k]) => (initialType === 'quay' ? k === 'quay' : k !== 'quay'))

  return (
    <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label={isShoot ? 'Đặt lịch quay' : 'Tạo task'}>
      <h2>{isShoot ? 'Đặt lịch quay' : 'Tạo task'}</h2>
      <form onSubmit={e => {
        e.preventDefault()
        if (!title.trim()) return
        onCreate({ title: title.trim(), page, type, who, dl, pubD, pubT, shootTime, place, desc })
      }}>
        <label>
          {isShoot ? 'Tên buổi quay' : 'Tên task'}
          <input
            ref={titleRef} type="text" required value={title} onChange={e => setTitle(e.target.value)}
            placeholder={isShoot ? '[D.F] Quay tiến độ Villa Cao Thắng' : '[D.F] Post tiến độ Villa Cao Thắng'}
          />
        </label>
        <div className="mk-row">
          <label style={{ flex: 1 }}>
            Page
            <select value={page} onChange={e => setPage(e.target.value)}>
              {PAGES.map(p => <option key={p.id} value={p.id}>{p.name} · {TEAMN[p.team]}</option>)}
            </select>
          </label>
          <label style={{ flex: 1 }}>
            Loại
            <select value={type} onChange={e => setType(e.target.value)}>
              {typeChoices.map(([k, v]) => <option key={k} value={k}>{v}</option>)}
            </select>
          </label>
        </div>
        <label>
          Người thực hiện
          <select value={who} onChange={e => setWho(e.target.value)}>
            {eligible.map(s => <option key={s.id} value={s.id}>{fullOf(s)} · {s.pos}</option>)}
          </select>
        </label>
        <div className="mk-row">
          <label style={{ flex: 1 }}>
            <span>{isShoot ? 'Ngày quay' : 'Deadline gửi duyệt'}</span>
            <DatePicker value={dl} ariaLabel={isShoot ? 'Ngày quay' : 'Deadline gửi duyệt'} onChange={val => { if (val) setDl(val) }} />
          </label>
          {isShoot && (
            <label style={{ flex: 1 }}>
              Giờ quay
              <input type="time" value={shootTime} onChange={e => setShootTime(e.target.value)} />
            </label>
          )}
        </div>
        {!isShoot && (
          <div className="mk-row">
            <label style={{ flex: 1 }}>
              Ngày đăng
              <DatePicker value={pubD} ariaLabel="Ngày đăng" onChange={val => { if (val) setPubD(val) }} />
            </label>
            <label style={{ flex: 1 }}>
              Giờ đăng
              <input type="time" value={pubT} onChange={e => setPubT(e.target.value)} />
            </label>
          </div>
        )}
        {isShoot && (
          <label>
            Địa điểm
            <input type="text" placeholder="Công trình, studio…" value={place} onChange={e => setPlace(e.target.value)} />
          </label>
        )}
        <label>
          Mô tả / brief
          <textarea rows={3} value={desc} onChange={e => setDesc(e.target.value)} />
        </label>
        <p className="mk-small mk-muted" style={{ margin: 0 }}>
          Content của team được tự gắn vào task. Người thực hiện nhận thông báo ngay.
        </p>
        <div className="mk-row">
          <span className="mk-sp" />
          <button type="button" className="mk-btn" onClick={onClose}>Hủy</button>
          <button type="submit" className="mk-btn pri">Tạo</button>
        </div>
      </form>
    </div>
  )
}

export function CancelShootDialog({ task, onClose, onConfirm }) {
  const [reasonSel, setReasonSel] = useState('')
  const [extra, setExtra] = useState('')
  const [placeholder, setPlaceholder] = useState('Ghi rõ thêm (bắt buộc nếu chọn Lý do khác)')
  const selRef = useRef(null)

  useEffect(() => {
    if (task) {
      setReasonSel('')
      setExtra('')
      setPlaceholder('Ghi rõ thêm (bắt buộc nếu chọn Lý do khác)')
      setTimeout(() => selRef.current?.focus(), 0)
    }
  }, [task])

  if (!task) return null
  const dow = DOW[new Date(task.dl + 'T00:00:00').getDay()]

  return (
    <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Hủy buổi quay">
      <h2>Hủy buổi quay?</h2>
      <p style={{ margin: '0 0 10px' }}>
        <b>{task.title}</b><br />
        <span className="mk-small mk-muted">{dow} {dm(task.dl)} · {task.shoot?.time} · {task.shoot?.place || ''}</span>
      </p>
      <form onSubmit={e => {
        e.preventDefault()
        const x = extra.trim()
        const reason = reasonSel === 'khac' || !reasonSel ? x : (x ? `${reasonSel}. ${x}` : reasonSel)
        if (!reason) { setPlaceholder('Cần chọn hoặc ghi lý do hủy'); selRef.current?.focus(); return }
        onConfirm(task.id, reason)
      }}>
        <label>
          Lý do hủy (bắt buộc)
          <select ref={selRef} value={reasonSel} onChange={e => setReasonSel(e.target.value)}>
            <option value="">Chọn lý do…</option>
            {CANCEL_R.map(r => <option key={r} value={r}>{r}</option>)}
            <option value="khac">Lý do khác</option>
          </select>
        </label>
        <textarea rows={2} placeholder={placeholder} value={extra} onChange={e => setExtra(e.target.value)} />
        <p className="mk-small mk-muted" style={{ margin: 0 }}>
          Người đi quay nhận thông báo. Booking đã nhập vẫn tính vào phát sinh; xóa trong task nếu không mất tiền.
        </p>
        <div className="mk-row">
          <span className="mk-sp" />
          <button type="button" className="mk-btn" onClick={onClose}>Không hủy</button>
          <button type="submit" className="mk-btn pri" style={{ background: 'var(--mk-bad)', borderColor: 'var(--mk-bad)' }}>Hủy buổi quay</button>
        </div>
      </form>
    </div>
  )
}

export function DeleteTaskDialog({ task, onClose, onConfirm }) {
  const okRef = useRef(null)
  useEffect(() => { if (task) setTimeout(() => okRef.current?.focus(), 0) }, [task])
  if (!task) return null
  const done = ['approved', 'posted'].includes(task.st)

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
          style={{ background: 'var(--mk-bad)', borderColor: 'var(--mk-bad)' }}
          onClick={() => onConfirm(task.id)}
        >
          Xóa task
        </button>
      </div>
    </div>
  )
}

export function NotifPopover({ open, notes, meId, onPick }) {
  if (!open) return null
  const items = notes.map((n, i) => ({ n, i })).filter(x => x.n.to === meId).slice(0, 30)
  return (
    <div className="mk-pop on" role="menu" aria-label="Thông báo">
      {items.length ? items.map(({ n, i }) => (
        <div
          key={`${n.at}-${i}`}
          className={`mk-pop-it${n.read ? '' : ' u'}`}
          onClick={() => onPick(i)}
        >
          {n.txt}
          <div className="mk-small mk-muted">{dm(n.at)} {hm(n.at)}</div>
        </div>
      )) : <div className="mk-pop-it mk-muted">Chưa có thông báo.</div>}
    </div>
  )
}

export function UndoToast({ toast, onUndo }) {
  if (!toast) return null
  return (
    <div className="mk-toast on" role="status">
      <span>{toast.msg}</span>
      {toast.canUndo && <button type="button" className="mk-btn sm" onClick={onUndo}>Hoàn tác</button>}
    </div>
  )
}
