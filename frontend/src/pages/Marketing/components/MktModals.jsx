/* Hộp Tạo task: lead giao việc cho một hay nhiều người của phòng Marketing. Máy chủ kiểm lại mọi trường. */
import { useEffect, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { TEAMN, addD, todayDate, ymd } from '../lib/mktEngine'
import { createMktTask, listMktMembers } from '../api'
import { isAbort } from '../../QS/api/http'

const blank = pages => ({
  title: '', page: pages[0]?.id || '', type: 'post', who: [], content: '', deadline: ymd(addD(todayDate(), 2)), pubD: '', pubT: '', desc: '',
})

/* Gắn vào trang khi mở, gỡ khi đóng: mỗi lần mở là một biểu mẫu mới */
export function CreateTaskDialog({ pages, types, onClose, onCreated }) {
  const [first] = useState(() => blank(pages))
  const [f, setF] = useState(first)
  const [people, setPeople] = useState({ status: 'loading', list: [], error: '' })
  const [err, setErr] = useState('')
  const [sending, setSending] = useState(false)
  const [asking, setAsking] = useState(false)
  const boxRef = useRef(null)
  const titleRef = useRef(null)
  const sendRef = useRef(false)
  const set = patch => { setErr(''); setF(prev => ({ ...prev, ...patch })) }

  const loadPeople = signal => {
    setPeople({ status: 'loading', list: [], error: '' })
    listMktMembers(signal).then(
      list => setPeople({ status: 'ready', list, error: '' }),
      e => { if (!isAbort(e)) setPeople({ status: 'error', list: [], error: e.message }) },
    )
  }
  useEffect(() => {
    const ctl = new AbortController()
    loadPeople(ctl.signal)
    titleRef.current?.focus()
    return () => ctl.abort()
  }, [])

  const dirty = JSON.stringify(f) !== JSON.stringify(first)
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
    if (sendRef.current) return
    if (!f.title.trim()) { setErr('Thiếu tên việc'); titleRef.current?.focus(); return }
    if (!f.who.length) { setErr('Chọn ít nhất 1 người làm'); return }
    sendRef.current = true
    setSending(true)
    setErr('')
    setAsking(false)
    createMktTask({
      title: f.title.trim(), page: f.page, type: f.type, assignees: f.who, contentBy: f.content || null,
      deadline: f.deadline, publishDate: f.pubD, publishTime: f.pubD ? f.pubT : '', description: f.desc,
    }).then(onCreated, ex => {
      sendRef.current = false
      setSending(false)
      setErr(ex.message || 'Không tạo được việc')
    })
  }

  const noPeople = people.status === 'ready' && !people.list.length
  return (
    <>
      <div className="mk-backdrop on" onClick={askClose} />
      <div ref={boxRef} className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Tạo task">
        <h2>Tạo task</h2>
        <form onSubmit={submit}>
          <label>
            Tên task
            <input
              ref={titleRef} type="text" required maxLength={300} value={f.title} onChange={e => set({ title: e.target.value })}
              placeholder="[D.F] Post tiến độ Villa Cao Thắng"
            />
          </label>
          <div className="mk-row">
            <label style={{ flex: 1 }}>
              Page
              <select value={f.page} onChange={e => set({ page: e.target.value })}>
                {pages.map(p => <option key={p.id} value={p.id}>{p.name} · {TEAMN[p.team]}</option>)}
              </select>
            </label>
            <label style={{ flex: 1 }}>
              Loại
              <select value={f.type} onChange={e => set({ type: e.target.value })}>
                {types.map(t => <option key={t.id} value={t.id}>{t.name}</option>)}
              </select>
            </label>
          </div>
          <div className="mk-fld" role="group" aria-label="Người làm">
            <span>Người làm (chọn được nhiều người)</span>
            {people.status === 'loading' && <span role="status">Đang tải danh sách người…</span>}
            {people.status === 'error' && (
              <div className="mk-row" role="alert">
                <span className="mk-late">Không tải được danh sách người: {people.error}</span>
                <button type="button" className="mk-btn sm" onClick={() => loadPeople()}>Thử lại</button>
              </div>
            )}
            {noPeople && <span className="mk-late">Chưa có tài khoản phòng Marketing. Quản trị công ty đặt phòng ban Marketing cho tài khoản ở Cài đặt, Công ty.</span>}
            <div className="mk-chips">
              {people.list.map(p => (
                <label key={p.id}>
                  <input
                    type="checkbox" checked={f.who.includes(p.id)}
                    onChange={e => set({ who: e.target.checked ? [...f.who, p.id] : f.who.filter(x => x !== p.id) })}
                  />
                  {p.name}
                </label>
              ))}
            </div>
          </div>
          <div className="mk-row">
            <label style={{ flex: 1 }}>
              Người viết content
              <select value={f.content} disabled={!people.list.length} onChange={e => set({ content: e.target.value })}>
                <option value="">Không cần</option>
                {people.list.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
              </select>
            </label>
            <div className="mk-fld" style={{ flex: 1 }}>
              <span>Deadline gửi duyệt</span>
              <DatePicker value={f.deadline} ariaLabel="Deadline gửi duyệt" onChange={v => { if (v) set({ deadline: v }) }} />
            </div>
          </div>
          <div className="mk-row">
            <div className="mk-fld" style={{ flex: 1 }}>
              <span>Ngày đăng (không bắt buộc)</span>
              <DatePicker value={f.pubD} clearable ariaLabel="Ngày đăng" onChange={v => set({ pubD: v || '', pubT: v ? f.pubT || '19:30' : '' })} />
            </div>
            <label style={{ flex: 1 }}>
              Giờ đăng
              <input type="time" value={f.pubT} disabled={!f.pubD} onChange={e => set({ pubT: e.target.value })} />
            </label>
          </div>
          <label>
            Mô tả / brief
            <textarea rows={3} maxLength={5000} value={f.desc} onChange={e => set({ desc: e.target.value })} />
          </label>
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
              <button type="submit" className="mk-btn pri" disabled={sending || !people.list.length}>{sending ? 'Đang tạo…' : 'Tạo'}</button>
            </div>
          )}
        </form>
      </div>
    </>
  )
}
