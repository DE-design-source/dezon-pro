import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import './TicketPane.css'
import { PRIO_LABEL, PRIO_COLOR, categoryOf, isOpenTicket } from '../../../data/itData'
import { CATEGORY, GROUP, dueInfo, ageText, avColor, initials, norm } from './ticketView'
import { mediaUrl } from '../../QS/api/files'
import { safeUrl_ } from '../../QS/lib/format'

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

/* Bộ chọn trạng thái yêu cầu (đặt 1 lần ở header bảng xử lý, không lặp trong khối thông tin) */
const ST_ORDER = ['moi', 'dangxuly', 'chodoi', 'hoanthanh', 'dong']
export function StatusSwitch({ ticket: t, onMove }) {
  const g = GROUP[t.status]
  if (!onMove) return g ? <span className="it-pill dot" style={{ '--c': g.color }}>{g.label}</span> : null
  const statuses = ST_ORDER.filter(k => GROUP[k])
  return (
    <div className="it-td-sts" role="group" aria-label={`Đổi trạng thái yêu cầu #${t.id}`}>
      {statuses.map(k => (
        <button type="button" key={k} className={k === t.status ? 'on' : ''} style={{ '--c': GROUP[k].color }} aria-pressed={k === t.status}
          disabled={k === t.status} title={k === t.status ? 'Trạng thái hiện tại' : `Chuyển #${t.id} sang ${GROUP[k].label}`}
          onClick={() => onMove(k)}><i />{GROUP[k].label}</button>
      ))}
    </div>
  )
}

/* Cột thông tin yêu cầu (tab Yêu cầu - phương án A): mô tả, ảnh, người liên quan, thuộc tính.
   Không lặp trạng thái / tiến độ / tiêu đề của header; thẻ người có avatar, thuộc tính dạng ô gọn. */
export function TicketInfo({ ticket: t, canAssign = false, staff = [], onAssign }) {
  const [view, setView] = useState(-1)
  const [descOpen, setDescOpen] = useState(false)
  const [assignOpen, setAssignOpen] = useState(false)
  const [assignQ, setAssignQ] = useState('')
  const [assignSel, setAssignSel] = useState([])
  const desc = cleanDesc(t).trim()
  const images = t.images || []
  const page = t.page ? pageOf(t.page) : null
  const due = dueInfo(t)
  const fromReport = t.reported || t.source === 'report'
  const creatorDisplay = t.createdByName || 'Không rõ'
  const creatorExtra = t.createdByDepartment || ''
  const oldRequester = t.requester && t.requester.trim().toLowerCase() !== creatorDisplay.trim().toLowerCase() ? t.requester.trim() : ''
  const roles = t.roles?.length ? t.roles : [{ label: 'Phụ trách', people: [t.assignee].filter(Boolean) }]
  const longDesc = desc.length > 320 || desc.split('\n').length > 5
  /* Danh sách người liên quan: mỗi người 1 dòng (avatar + vai trò + tên), giống mẫu demo */
  const personRows = [{ key: 'creator', avatar: creatorDisplay, label: 'Người tạo / Người báo', name: `${creatorDisplay}${t.mine ? ' (bạn)' : ''}`, meta: creatorExtra }]
  if (oldRequester) personRows.push({ key: 'old-requester', avatar: oldRequester, label: 'Người yêu cầu (cũ)', name: oldRequester })
  roles.forEach((r, i) => {
    if (r.people?.length) r.people.forEach((p, j) => personRows.push({ key: `role-${i}-${j}`, avatar: p, label: r.label, name: p }))
    else personRows.push({ key: `role-${i}`, label: r.label, name: 'Chưa giao', nil: true })
  })
  const execRole = (t.roles || []).find(r => /thực thi/i.test(r.label))
  const execUsers = execRole?.peopleUsers?.map(p => p.username).filter(Boolean) || []
  const openAssign = () => { setAssignQ(''); setAssignSel(execUsers); setAssignOpen(true) }
  const toggleAssign = u => setAssignSel(s => (s.includes(u) ? s.filter(x => x !== u) : [...s, u]))
  const assignList = staff.filter(e => {
    const q = norm(assignQ.trim())
    return !q || norm(`${e.name || ''} ${e.username || ''} ${e.department || ''}`).includes(q)
  })

  return (
    <>
      <div className="it-rq-info">
        <div className="it-rq-top">
          <div className="it-rq-tags">
            {fromReport && <em className="it-tag bug">Báo lỗi</em>}
            {!t.received && isOpenTicket(t) && <em className="it-tag new">Chưa tiếp nhận</em>}
          </div>
          <span className="it-rq-when">{ageText(t.createdAt) || t.date}</span>
        </div>

        <section className="it-rq-sec">
          <h4>Mô tả</h4>
          {desc
            ? (
              <>
                <div className={longDesc && !descOpen ? 'it-rq-clamp' : ''}>
                  <DescText className="it-rq-desc" text={desc} />
                </div>
                {longDesc && <button type="button" className="it-rq-more" onClick={() => setDescOpen(v => !v)}>{descOpen ? 'Thu gọn' : 'Xem thêm'}</button>}
              </>
            )
            : <div className="it-rq-desc it-rq-desc-empty">Không có mô tả.</div>}
        </section>

        {images.length > 0 && (
          <section className="it-rq-sec">
            <h4>Ảnh đính kèm <small>({images.length})</small></h4>
            <div className="it-rq-imgs">
              {images.map((im, i) => (
                <button type="button" key={im.url + i} className="it-rq-img" title={`Xem ảnh ${im.name || i + 1}`} onClick={() => setView(i)}>
                  <TicketImg src={mediaUrl(im.url)} alt={im.name || ''} lazy />
                </button>
              ))}
            </div>
          </section>
        )}

        <section className="it-rq-sec">
          <div className="it-rq-sechead">
            <h4>Người liên quan</h4>
            {canAssign && (
              <button type="button" className="it-rq-assignbtn" onClick={() => (assignOpen ? setAssignOpen(false) : openAssign())}>
                {assignOpen ? 'Thu gọn' : execUsers.length ? 'Đổi phân công' : 'Phân công'}
              </button>
            )}
          </div>
          <div className="it-rq-people">
            {personRows.map(p => (
              <div key={p.key} className="it-rq-person">
                <i className={`it-av it-rq-pav${p.nil ? ' nil' : ''}`} style={p.nil ? undefined : { background: avColor(p.avatar) }}>
                  {p.nil ? '—' : initials(p.avatar)}
                </i>
                <div className="it-rq-pbody">
                  <span>{p.label}</span>
                  <b>{p.name}</b>
                  {p.meta && <em>{p.meta}</em>}
                </div>
              </div>
            ))}
          </div>
          {canAssign && assignOpen && (
            <div className="it-asg-box">
              <div className="it-asg-h">
                <b>Phân công người xử lý</b>
                <span>Chọn nhân sự thực thi — người được chọn nhận thông báo ngay.</span>
              </div>
              {assignSel.length > 0 && (
                <div className="it-asg-chips">
                  {assignSel.map(u => {
                    const e = staff.find(x => x.username === u)
                    const nm = e?.name || u
                    return (
                      <span key={u} className="it-asg-chip">
                        <i className="it-av" style={{ background: avColor(nm) }}>{initials(nm)}</i>
                        {nm}
                        <button type="button" title={`Bỏ ${nm}`} aria-label={`Bỏ ${nm}`} onClick={() => toggleAssign(u)}>✕</button>
                      </span>
                    )
                  })}
                </div>
              )}
              <input className="it-asg-q" value={assignQ} onChange={e => setAssignQ(e.target.value)} placeholder="Tìm nhân sự theo tên / phòng ban…" aria-label="Tìm nhân sự phân công" />
              <div className="it-asg-list" role="listbox" aria-multiselectable="true" aria-label="Chọn người xử lý">
                {!staff.length && <div className="it-asg-note">Đang tải danh sách nhân sự…</div>}
                {staff.length > 0 && !assignList.length && <div className="it-asg-note">Không tìm thấy nhân sự phù hợp.</div>}
                {assignList.map(e => {
                  const on = assignSel.includes(e.username)
                  return (
                    <button type="button" key={e.username} role="option" aria-selected={on} className={`it-asg-item${on ? ' on' : ''}`} onClick={() => toggleAssign(e.username)}>
                      <i className="it-av" style={{ background: avColor(e.name || e.username) }}>{initials(e.name || e.username)}</i>
                      <span>
                        <b>{e.name || e.username}{e.it ? ' · IT' : ''}</b>
                        <em>{e.department || 'Chưa có phòng ban'} · {e.username}</em>
                      </span>
                      <i className="it-asg-check" aria-hidden="true">{on ? '✓' : '+'}</i>
                    </button>
                  )
                })}
              </div>
              <div className="it-asg-foot">
                <button type="button" className="it-btn" onClick={() => setAssignOpen(false)}>Huỷ</button>
                <button type="button" className="it-btn primary" onClick={() => { onAssign?.(t, assignSel); setAssignOpen(false) }}>Lưu phân công</button>
              </div>
            </div>
          )}
        </section>

        <section className="it-rq-sec">
          <h4>Thông tin</h4>
          <div className="it-rq-tiles">
            <div className="it-rq-tile">
              <span>Mức độ</span>
              <b><i className="it-td-dot" style={{ '--c': PRIO_COLOR[t.priority] }} />{PRIO_LABEL[t.priority] || '—'}</b>
            </div>
            <div className="it-rq-tile"><span>Hạng mục</span><b>{CATEGORY[categoryOf(t)] || 'Khác'}</b></div>
            <div className="it-rq-tile"><span>Hạn xử lý</span><b className={due?.cls}>{due?.cls ? `${due.text} · ${t.deadline}` : (t.deadline || 'Chưa đặt')}</b></div>
            <div className="it-rq-tile"><span>Ngày tạo</span><b>{t.date || '—'}</b></div>
            <div className="it-rq-tile"><span>Nguồn</span><b>{fromReport ? 'Nút Báo lỗi' : 'Tạo tay'}</b></div>
            {page && (
              <div className="it-rq-tile wide">
                <span>Trang báo lỗi</span>
                <b>{page.path
                  ? <Link className="it-td-page" to={page.path} title={`Mở trang ${page.label}`}><Ic d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" size={14} />{page.label}{page.label !== page.path && <small>{page.path}</small>}</Link>
                  : page.label}</b>
              </div>
            )}
          </div>
        </section>
      </div>
      {view >= 0 && <TicketImageViewer images={images} index={view} onIndex={setView} onClose={() => setView(-1)} />}
    </>
  )
}
