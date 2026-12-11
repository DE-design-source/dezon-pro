import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import './TicketPane.css'
import { PRIO_LABEL, PRIO_COLOR, IT_STAGES, categoryOf, isOpenTicket } from '../../../data/itData'
import { CATEGORY, GROUP, ageText, dueInfo } from './ticketView'
import { mediaUrl } from '../../QS/api/files'
import { safeUrl_ } from '../../QS/lib/format'
import TicketComments from './TicketComments'

const URL_RE = /(https?:\/\/[^\s<>"']+)/g
const Ic = ({ d, size = 16 }) => <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d={d} /></svg>

/* Phiếu Báo lỗi cũ ghép dòng "Trang: ... · gửi từ Dezbot" vào mô tả: đã có ô "Trang báo lỗi" nên bỏ */
export const cleanDesc = t => {
  const d = String((t && t.desc) || '')
  return t && t.reported ? d.replace(/\n*Trang: [^\n]*· gửi từ Dezbot\s*$/, '') : d
}

/* Mô tả giữ xuống dòng, link http(s) bấm được (qua safeUrl_) */
export function DescText({ text, className }) {
  const parts = String(text || '').split(URL_RE)
  return <p className={className}>{parts.map((s, i) => (i % 2 ? <a key={i} href={safeUrl_(s)} target="_blank" rel="noreferrer noopener">{s}</a> : s))}</p>
}

/* "Tên trang · /duong-dan" (BugReport) -> { label, path } */
function pageOf(page) {
  const s = String(page || '').trim()
  const m = /(\/[^\s·]*)\s*$/.exec(s)
  const path = m ? m[1] : ''
  const label = (path ? s.slice(0, m.index) : s).replace(/[\s·]+$/, '').trim()
  return { label: label || path, path }
}

/* yyyy-mm-dd hoặc dd/mm/yyyy -> Date (0h giờ máy), không đọc được -> null */
function dayOf(v) {
  const s = String(v || '').trim()
  let m = /^(\d{4})-(\d{2})-(\d{2})/.exec(s)
  if (m) return new Date(+m[1], +m[2] - 1, +m[3])
  m = /^(\d{2})\/(\d{2})\/(\d{4})/.exec(s)
  return m ? new Date(+m[3], +m[2] - 1, +m[1]) : null
}
export function isLate(deadline, status) {
  if (status === 'hoanthanh' || status === 'dong') return false
  const d = dayOf(deadline)
  if (!d) return false
  const now = new Date()
  return d < new Date(now.getFullYear(), now.getMonth(), now.getDate())
}

/* Ảnh đính kèm: tải lỗi (file thiếu / đã xoá) thì hiện ô "Không tải được ảnh" thay khung vỡ + chữ alt */
export function TicketImg({ src, alt, lazy }) {
  const [bad, setBad] = useState('')
  if (bad === src) return <span className="it-td-imgbad" role="img" aria-label={`Không tải được ảnh${alt ? ' ' + alt : ''}`} title={alt || undefined}><Ic d="M3 3l18 18M21 15V5a2 2 0 0 0-2-2H9M3 7v12a2 2 0 0 0 2 2h12M10.4 10.4 5 16" size={18} /><small>Không tải được ảnh</small></span>
  return <img src={src} alt={alt} loading={lazy ? 'lazy' : undefined} onError={() => setBad(src)} />
}

/* Xem ảnh cỡ lớn trong trang (không mở tab mới): Trước / Sau bằng nút hoặc phím ← →, Esc hoặc bấm nền để đóng.
   images: [{name, url}] (url chưa qua mediaUrl) */
export function TicketImageViewer({ images, index, onIndex, onClose }) {
  const n = images.length
  const i = Math.min(Math.max(index, 0), n - 1)
  useEffect(() => {
    // bắt ở pha capture để Esc chỉ đóng ảnh, không đóng hộp / bảng phía sau
    const key = e => {
      if (e.key === 'Escape') { e.stopPropagation(); onClose() }
      else if (e.key === 'ArrowLeft' && n > 1) { e.stopPropagation(); onIndex((i - 1 + n) % n) }
      else if (e.key === 'ArrowRight' && n > 1) { e.stopPropagation(); onIndex((i + 1) % n) }
    }
    document.addEventListener('keydown', key, true)
    return () => document.removeEventListener('keydown', key, true)
  }, [i, n, onIndex, onClose])
  if (!n) return null
  const im = images[i]
  return (
    <div className="it-iv" role="dialog" aria-label="Xem ảnh đính kèm" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
      <TicketImg key={im.url + i} src={mediaUrl(im.url)} alt={im.name || ''} />
      {n > 1 && <button type="button" className="it-iv-nav prev" title="Ảnh trước (←)" aria-label="Ảnh trước" onClick={() => onIndex((i - 1 + n) % n)}><Ic d="m15 18-6-6 6-6" size={18} /></button>}
      {n > 1 && <button type="button" className="it-iv-nav next" title="Ảnh sau (→)" aria-label="Ảnh sau" onClick={() => onIndex((i + 1) % n)}><Ic d="m9 18 6-6-6-6" size={18} /></button>}
      <span className="it-iv-cap">{im.name ? im.name + ' · ' : ''}{i + 1} / {n}</span>
      <button type="button" className="it-iv-x" title="Đóng (Esc)" aria-label="Đóng xem ảnh" onClick={onClose}><Ic d="M18 6 6 18M6 6l12 12" size={18} /></button>
    </div>
  )
}

/* Ảnh đính kèm: 1 ảnh lớn nhìn rõ (cả ảnh, không cắt) + dải ảnh nhỏ bên dưới để đổi ảnh lớn; bấm ảnh lớn xem toàn màn hình.
   images: [{name, url}] (url chưa qua mediaUrl) */
export function TicketGallery({ images, onView }) {
  const [cur, setCur] = useState(0)
  const i = Math.min(cur, images.length - 1)
  if (!images.length) return null
  const im = images[i]
  return (
    <div className="it-gal">
      <button type="button" className="it-gal-hero" title={`Xem ảnh ${im.name || i + 1} cỡ lớn`} onClick={() => onView(i)}>
        <TicketImg key={im.url} src={mediaUrl(im.url)} alt={im.name || ''} />
        <span className="it-gal-zoom"><Ic d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7" size={14} />Xem lớn</span>
      </button>
      {images.length > 1 && (
        <div className="it-gal-strip" role="group" aria-label="Chọn ảnh">
          {images.map((x, k) => (
            <button type="button" key={x.url + k} className={k === i ? 'on' : ''} aria-pressed={k === i} title={`Ảnh ${x.name || k + 1}`} onClick={() => setCur(k)}>
              <TicketImg src={mediaUrl(x.url)} alt={x.name || ''} lazy />
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

/* Khung chi tiết yêu cầu (cột phải bàn xử lý IT, kiểu helpdesk): đầu khung (mã, nhãn, tiêu đề, đổi trạng thái, Mở bảng xử lý),
   bảng thuộc tính (mức độ, hạn, người yêu cầu, người phụ trách, tiến độ), rồi mô tả, ảnh, trang báo lỗi, công việc theo công đoạn, bình luận.
   onTasksChange(fn): fn(tasks) -> tasks mới (trang IT tính lại trạng thái / tiến độ và lưu)
   onMove(trạng thái): đổi trạng thái như kéo thẻ sang cột (chỉ người sửa được yêu cầu IT; sang Đóng trang IT hỏi lại)
   inBoard: nằm ở cột trái trang bảng xử lý (bỏ tiêu đề, nút đóng, nút Mở bảng xử lý, danh sách công việc: bảng đã có) */
const ST_ORDER = ['moi', 'dangxuly', 'chodoi', 'hoanthanh', 'dong']
export default function TicketPane({ ticket: t, canManage, onClose, onOpenBoard, onTasksChange, onMove, commentRev, inBoard }) {
  const [view, setView] = useState(-1)
  const g = GROUP[t.status]
  const desc = cleanDesc(t).trim()
  const images = t.images || []
  const page = t.page ? pageOf(t.page) : null
  const stages = t.stages || IT_STAGES
  const byKey = Object.fromEntries(stages.map(s => [s.key, s]))
  const tasks = t.tasks || []
  const live = tasks.filter(x => !byKey[x.stage]?.closed)
  const doneN = live.filter(x => byKey[x.stage]?.done).length
  const doneStage = stages.find(s => s.done)
  const backStage = [...stages].reverse().find(s => !s.done && !s.closed)
  const groups = stages.map(s => ({ s, items: tasks.filter(x => x.stage === s.key) })).filter(x => x.items.length)
  const orphans = tasks.filter(x => !byKey[x.stage])
  const progress = Math.max(0, Math.min(100, Math.round(t.progress || 0)))
  const due = dueInfo(t)
  const fromReport = t.reported || t.source === 'report'
  const statuses = ST_ORDER.filter(k => GROUP[k])

  const toggle = it => {
    const to = byKey[it.stage]?.done ? backStage : doneStage
    if (!to) return
    onTasksChange(list => list.map(x => (x.id === it.id ? { ...x, stage: to.key } : x)))
  }
  const taskRow = (it, s) => {
    const closed = !!s?.closed
    const done = !!s?.done
    return (
      <li key={it.id} className={`it-td-task${done ? ' done' : ''}${closed ? ' closed' : ''}`}>
        <input type="checkbox" checked={done} disabled={!canManage || closed || !s}
          title={!canManage ? 'Chỉ phòng IT cập nhật được tiến độ' : closed ? 'Công việc đã huỷ' : done ? `Bỏ đánh dấu xong ${it.code}` : `Đánh dấu xong ${it.code}`}
          aria-label={`${done ? 'Bỏ đánh dấu xong' : 'Đánh dấu xong'} ${it.code} ${it.title}`}
          onChange={() => toggle(it)} />
        <span className="it-td-code">{it.code}</span>
        <span className="it-td-ttl">{it.title}</span>
        {(it.assignees || []).length > 0 && <span className="it-td-who" title={it.assignees.join(', ')}>{it.assignees.join(', ')}</span>}
        {it.due && <span className={`it-td-due${isLate(it.due, done || closed ? 'hoanthanh' : '') ? ' late' : ''}`}>{it.due}</span>}
      </li>
    )
  }
  const roles = t.roles?.length ? t.roles : [{ label: 'Phụ trách', people: [t.assignee].filter(Boolean) }]
  const row = (label, value, cls) => <div className="it-td-row"><span>{label}</span><b className={cls}>{value}</b></div>

  return (
    <aside className={`it-td${inBoard ? ' board' : ''}`} aria-label={`Chi tiết yêu cầu #${t.id}`}>
      <div className="it-td-head">
        <div className="it-td-kicker">
          <span className="it-td-id">#{t.id}</span>
          {fromReport && <em className="it-tag bug">Báo lỗi</em>}
          {!t.received && isOpenTicket(t) && <em className="it-tag new">Chưa tiếp nhận</em>}
          <span className="it-td-age">{t.requester || '—'} · {ageText(t.createdAt) || t.date}</span>
          {!inBoard && <button type="button" className="it-x" title="Đóng khung chi tiết" aria-label={`Đóng chi tiết yêu cầu #${t.id}`} onClick={onClose}><Ic d="M18 6 6 18M6 6l12 12" size={18} /></button>}
        </div>
        {!inBoard && <h3>{t.issue}</h3>}
        <div className="it-td-acts">
          {onMove ? (
            <div className="it-td-sts" role="group" aria-label={`Đổi trạng thái yêu cầu #${t.id}`}>
              {statuses.map(k => (
                <button type="button" key={k} className={k === t.status ? 'on' : ''} style={{ '--c': GROUP[k].color }} aria-pressed={k === t.status}
                  disabled={k === t.status} title={k === t.status ? 'Trạng thái hiện tại' : `Chuyển #${t.id} sang ${GROUP[k].label}`}
                  onClick={() => onMove(k)}><i />{GROUP[k].label}</button>
              ))}
            </div>
          ) : g && <span className="it-pill dot" style={{ '--c': g.color }}>{g.label}</span>}
          {!inBoard && <button type="button" className="it-btn primary" onClick={() => onOpenBoard(t)} title="Chia việc theo công đoạn, giao người, đặt hạn">
            <Ic d="M3 3h7v18H3zM14 3h7v10h-7z" size={14} />Mở bảng xử lý
          </button>}
        </div>
      </div>

      <div className="it-td-body">
        {images.length > 0 && (
          <section className="it-td-sec">
            <h4>Ảnh đính kèm <small>{images.length}</small></h4>
            <TicketGallery images={images} onView={setView} />
          </section>
        )}

        <section className="it-td-sec">
          <h4>Mô tả</h4>
          {desc ? <DescText className="it-td-desc" text={desc} /> : <div className="it-td-nil">Không có mô tả.</div>}
        </section>

        <div className="it-td-props">
          {row('Mức độ', <><i className="it-td-dot" style={{ '--c': PRIO_COLOR[t.priority] }} />{PRIO_LABEL[t.priority] || '—'}</>)}
          {row('Hạng mục', CATEGORY[categoryOf(t)])}
          {row('Hạn xử lý', due?.cls ? due.text + ' · ' + t.deadline : t.deadline || 'Chưa đặt', due?.cls)}
          {row('Ngày tạo', t.date || '—')}
          {row('Người yêu cầu', t.requester || '—')}
          {roles.map((r, i) => <div key={r.label + i} className="it-td-row"><span>{r.label}</span><b>{r.people?.length ? r.people.join(', ') : <em className="it-td-nil">Chưa giao</em>}</b></div>)}
          {row('Nguồn', fromReport ? 'Nút Báo lỗi' : 'Tạo tay')}
          <div className="it-td-row">
            <span>Tiến độ</span>
            <b className="it-td-prog"><span className={`it-td-bar${progress >= 100 ? ' full' : ''}`}><i style={{ width: `${progress}%` }} /></span>{progress}%</b>
          </div>
        </div>

        {page && (
          <section className="it-td-sec">
            <h4>Trang báo lỗi</h4>
            {page.path
              ? <Link className="it-td-page" to={page.path} title={`Mở trang ${page.label}`}><Ic d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" size={14} />{page.label}{page.label !== page.path && <small>{page.path}</small>}</Link>
              : <span className="it-td-pagetxt">{page.label}</span>}
          </section>
        )}

        {!inBoard && <section className="it-td-sec">
          <h4>Công việc <small>{live.length ? `${doneN}/${live.length} xong` : ''}</small></h4>
          {tasks.length === 0
            ? <div className="it-td-nil">Chưa có công việc nào.{canManage ? ' Bấm "Mở bảng xử lý" để chia việc theo công đoạn.' : ''}</div>
            : (
              <div className="it-td-tasks">
                {groups.map(({ s, items }) => (
                  <div key={s.key} className="it-td-stage">
                    <div className="it-td-stage-h" style={{ '--c': s.color }}><i />{s.label}<small>{items.length}</small></div>
                    <ul>{items.map(it => taskRow(it, s))}</ul>
                  </div>
                ))}
                {orphans.length > 0 && (
                  <div className="it-td-stage">
                    <div className="it-td-stage-h"><i />Chưa xếp công đoạn<small>{orphans.length}</small></div>
                    <ul>{orphans.map(it => taskRow(it, null))}</ul>
                  </div>
                )}
              </div>
            )}
        </section>}

        <TicketComments ticketId={t.id} rev={commentRev} />
      </div>
      {view >= 0 && <TicketImageViewer images={images} index={view} onIndex={setView} onClose={() => setView(-1)} />}
    </aside>
  )
}
