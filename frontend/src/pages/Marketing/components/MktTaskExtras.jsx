/* Các khối của ngăn chi tiết task: duyệt / trả lại, đã đăng, kết quả bài, trao đổi, chi phí phát sinh, lịch sử.
   Máy chủ chưa có số reach và tương tác: hiện "—". */
import { useLayoutEffect, useRef, useState } from 'react'
import { safeUrl_ } from '../../QS/lib/format'
import { dm, fmt, hm } from '../lib/mktEngine'
import { avatarOf, bd, splitMentions, starsOf } from '../lib/taskModel'
import { Avatar, MoneyInput } from './MktCommon'

/* Máy chủ chỉ nhận đúng các tên này (costLabels ở service_cost.go) */
const COST_LABELS = ['Booking diễn viên', 'Booking quay chụp', 'CTV dựng video', 'Thuê địa điểm', 'Khác']

export function Stars({ value, onChange }) {
  return (
    <span className="mk-stars">
      {[1, 2, 3, 4, 5].map(i => (
        <button key={i} type="button" className={i <= value ? 'on' : undefined} aria-label={`${i} sao`} onClick={() => onChange(i)}>★</button>
      ))}
    </span>
  )
}

/* onApprove(số sao); busy = đang gửi hoặc chưa tải xong sản phẩm; noStars = việc chưa có bản nộp nên không chấm sao;
   was = số sao đã chấm cho bản này (việc được đưa về Chờ duyệt), để không vô tình đổi điểm */
export function ReviewButtons({ busy, noStars, was, onApprove, onReturn }) {
  const [picked, setStar] = useState(0)
  const star = picked || was || 4
  return (
    <>
      {!noStars && <Stars value={star} onChange={setStar} />}
      <button type="button" className="mk-btn ok" disabled={busy} onClick={() => onApprove(star)}>Duyệt</button>
      <button type="button" className="mk-btn bad" disabled={busy} onClick={onReturn}>Trả lại sửa</button>
    </>
  )
}

/* link / setLink ở ngăn chi tiết để hỏi lại khi đóng lúc đang gõ dở */
export function PostButtons({ busy, link, setLink, onPost }) {
  const ref = useRef(null)
  return (
    <>
      <input
        ref={ref} type="text" placeholder="Dán link bài đã đăng" aria-label="Link bài đã đăng" style={{ flex: '1 1 200px' }}
        value={link} onChange={e => setLink(e.target.value)}
      />
      <button type="button" className="mk-btn ok" disabled={busy} onClick={() => (link.trim() ? onPost(link.trim()) : ref.current.focus())}>Đã đăng</button>
    </>
  )
}

/* detail = chi tiết việc đã đăng (có post, submissions kèm review) */
export function ResultBox({ detail }) {
  const { post, submissions } = detail
  const stars = starsOf(detail)
  const returns = submissions.filter(v => v.review && v.review.decision === 'returned').length
  return (
    <div className="mk-box">
      <h3>Kết quả bài</h3>
      <div className="mk-kpis" style={{ margin: 0 }}>
        <div><small>Reach</small><b>—</b></div>
        <div><small>Tương tác</small><b>—</b></div>
        <div><small>Duyệt</small><b>{'★'.repeat(stars) || '—'}</b>{stars > 0 && <span>{returns ? `sửa ${returns} lần` : 'duyệt lần đầu'}</span>}</div>
      </div>
      <p className="mk-small mk-muted" style={{ margin: '8px 0 0' }}>
        Đăng {dm(new Date(post.at))} · {post.url ? <a className="mk-post-link" href={safeUrl_(post.url)} target="_blank" rel="noopener noreferrer">{post.url}</a> : 'không có link bài'}.
        Reach và tương tác IT lấy tự động qua Meta API từ link. Lead tính theo page ở tab Hiệu suất và Chi phí, không tách theo bài.
      </p>
    </div>
  )
}

function Comment({ c }) {
  const by = avatarOf(c.by)
  return (
    <div className="mk-cm">
      <Avatar id={by.id} staff={[by]} />
      <div>
        <b>{by.name}</b>{' '}
        <span className="mk-small mk-muted">{dm(+new Date(c.at))} {hm(c.at)}</span>
        <p>{splitMentions(c.text, c.mentions).map((x, i) => (x.at ? <span key={i} className="mk-at">{x.text}</span> : x.text))}</p>
      </div>
    </div>
  )
}

/* comments = null khi chi tiết việc chưa tải xong; people = người gọi được bằng @ (dạng Avatar, call = chữ điền sau @).
   text / setText ở ngăn chi tiết vì nút Trả lại sửa lấy lý do từ ô này; err: gửi lỗi, chữ còn nguyên */
export function ChatBox({ comments, people, text, setText, hint, inputRef, busy, err, onSend }) {
  const [atQ, setAtQ] = useState(null)
  const [atIdx, setAtIdx] = useState(0)
  const listRef = useRef(null)
  const stick = useRef(true)   // đang xem tới cuối: có tin mới thì cuộn theo; đang kéo lên đọc tin cũ thì giữ chỗ
  const count = comments ? comments.length : -1
  useLayoutEffect(() => {
    const el = listRef.current
    if (el && stick.current) el.scrollTop = el.scrollHeight
  }, [count])
  const onScroll = e => {
    const el = e.currentTarget
    stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40
  }
  const send = () => { stick.current = true; onSend() }
  const atList = atQ ? people.filter(s => bd(s.name).includes(bd(atQ.q))).slice(0, 8) : []
  const readAt = (v, caret) => {
    const hit = /(^|\s)@([^\s@]{0,20})$/.exec(v.slice(0, caret))
    setAtQ(hit ? { start: caret - hit[2].length - 1, end: caret, q: hit[2] } : null)
    setAtIdx(0)
  }
  const pickAt = s => {
    const pos = atQ.start + s.call.length + 2
    setText(`${text.slice(0, atQ.start)}@${s.call} ${text.slice(atQ.end)}`)
    setAtQ(null)
    requestAnimationFrame(() => { const el = inputRef.current; if (el) { el.focus(); el.setSelectionRange(pos, pos) } })
  }
  const onKey = e => {
    if (!atList.length || e.nativeEvent.isComposing) return
    if (e.key === 'ArrowDown') { e.preventDefault(); setAtIdx(i => (i + 1) % atList.length) }
    else if (e.key === 'ArrowUp') { e.preventDefault(); setAtIdx(i => (i - 1 + atList.length) % atList.length) }
    else if (e.key === 'Enter' || e.key === 'Tab') { e.preventDefault(); pickAt(atList[Math.min(atIdx, atList.length - 1)]) }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); setAtQ(null) }
  }
  return (
    <div className="mk-box mk-chat">
      <h3>Trao đổi</h3>
      <div ref={listRef} className="mk-chat-list" onScroll={onScroll}>
        {comments && comments.map(c => <Comment key={c.id} c={c} />)}
        {comments && !comments.length && <p className="mk-small mk-muted">Chưa có trao đổi. Gõ @tên để gọi người khác.</p>}
      </div>
      <div className="mk-row mk-chat-send">
        <div className="mk-cmw">
          <textarea
            ref={inputRef} rows={2} maxLength={2000} placeholder={hint} aria-label="Trao đổi" value={text}
            onChange={e => { setText(e.target.value); readAt(e.target.value, e.target.selectionStart) }}
            onKeyDown={onKey}
            onClick={e => readAt(e.target.value, e.target.selectionStart)}
            onBlur={() => setTimeout(() => setAtQ(null), 150)}
          />
          {atList.length > 0 && (
            <div className="mk-atl" role="listbox" aria-label="Chọn người để gọi">
              {atList.map((s, i) => (
                <button
                  key={s.id} type="button" role="option" aria-selected={i === atIdx}
                  className={`mk-atl-it${i === atIdx ? ' on' : ''}`}
                  onMouseDown={e => { e.preventDefault(); pickAt(s) }}
                  onMouseEnter={() => setAtIdx(i)}
                >
                  <Avatar id={s.id} staff={[s]} /> <b>{s.name}</b>{s.call !== s.name && <span className="mk-small mk-muted">{s.call}</span>}
                </button>
              ))}
            </div>
          )}
        </div>
        <button type="button" className="mk-btn pri" disabled={busy || !comments} onClick={send}>Gửi</button>
      </div>
      {err && <div className="mk-small mk-late" role="alert">{err}</div>}
    </div>
  )
}

/* detail = null khi chi tiết việc chưa tải xong; amt / setAmt ở ngăn chi tiết để hỏi lại khi đóng lúc đang gõ dở.
   onAdd({label, amount}), onRemove(id) -> true khi máy chủ đã lưu; err: lỗi của lần vừa bấm, số đang gõ còn nguyên */
export function CostBox({ detail, amt, setAmt, busy, err, onAdd, onRemove }) {
  const [label, setLabel] = useState(COST_LABELS[0])
  const [asking, setAsking] = useState(null)   // mã khoản đang hỏi xoá
  const costs = detail ? detail.costs : []
  const total = costs.reduce((s, c) => s + c.amount, 0)
  return (
    <div className="mk-box">
      <h3>Chi phí phát sinh</h3>
      {!detail && <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa tải được.</p>}
      {detail && !costs.length && <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa có.</p>}
      {costs.map(c => (
        <div key={c.id} className="mk-cost">
          <div>
            <span>{c.label}</span>
            <small className="mk-muted">{c.by.name} · {dm(+new Date(c.at))}</small>
          </div>
          <b>{fmt(c.amount)} đ</b>
          {c.canRemove && asking !== c.id && (
            <button type="button" className="mk-btn sm" disabled={busy} aria-label={`Xóa khoản ${c.label} ${fmt(c.amount)} đ`} onClick={() => setAsking(c.id)}>Xóa</button>
          )}
          {asking === c.id && (
            <div className="mk-cost-ask" role="alert">
              <span>Xóa khoản này?</span>
              <button type="button" className="mk-btn sm" autoFocus onClick={() => setAsking(null)}>Hủy</button>
              <button type="button" className="mk-btn sm bad" disabled={busy} onClick={() => onRemove(c.id).then(() => setAsking(null))}>Xóa</button>
            </div>
          )}
        </div>
      ))}
      {costs.length > 1 && <div className="mk-cost sum"><div>Tổng</div><b>{fmt(total)} đ</b></div>}
      {detail && detail.canAddCost && (
        <div className="mk-row" style={{ marginTop: 10 }}>
          <select aria-label="Khoản phát sinh" value={label} onChange={e => setLabel(e.target.value)}>
            {COST_LABELS.map(l => <option key={l} value={l}>{l}</option>)}
          </select>
          <MoneyInput placeholder="Số tiền" aria-label="Số tiền" value={amt} onChangeValue={setAmt} />
          <button type="button" className="mk-btn sm" disabled={busy || !amt} onClick={() => onAdd({ label, amount: amt })}>{busy ? 'Đang lưu…' : 'Thêm'}</button>
        </div>
      )}
      {err && <div className="mk-small mk-late" role="alert" style={{ marginTop: 6 }}>{err}</div>}
    </div>
  )
}

/* history: mới trước, 200 dòng gần nhất; null khi chi tiết việc chưa tải xong */
export function HistoryBox({ history }) {
  return (
    <details className="mk-box">
      <summary><b>Lịch sử hoạt động</b></summary>
      <div className="mk-hist">
        {(history || []).map((l, i) => (
          <div key={history.length - i} className="mk-small" style={{ marginTop: 6, overflowWrap: 'anywhere' }}>
            {dm(+new Date(l.at))} {hm(l.at)} · <b>{l.by.name}</b> {l.text}
          </div>
        ))}
        {history && !history.length && <p className="mk-small mk-muted" style={{ margin: '6px 0 0' }}>Chưa có lịch sử.</p>}
      </div>
    </details>
  )
}
