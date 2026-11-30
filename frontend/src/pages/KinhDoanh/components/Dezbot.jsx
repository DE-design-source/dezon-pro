import { useEffect, useRef, useState } from 'react'
import { BugChip } from '../../../components/ui/BugReport'
import { CaptureChips } from '../../../components/ui/CaptureTools'
import { AI_KB, AI_TOPIC_PROMPTS, AI_SUGGESTS } from '../../../data/kinhDoanhData'
import MatBangOverlay from './matbang/MatBang'
import CdAiChat from './customer/CdAiChat'
import { listActivities } from '../api'
import { noDau } from '../utils'
import { STAGE_LABEL } from '../../../data/kinhDoanhData'

/* ===================== Dezbot — trợ lý ảo =====================
   Hỏi AI (CdAiChat) nằm trong khung này, chỉ có ở trang Kinh doanh: đang mở trang khách nào thì hỏi về khách đó, không thì chọn khách.
   canAsk = có quyền xem + sửa Pipeline (máy chủ cũng chặn); askLead = khách đang mở; leads = khách được thấy; interactions = {id: lịch sử}. */
const PICK_MAX = 60

const MIN_W = 320
const MAX_W = 720
/* mặc định rộng bằng cột trái QS trên màn hình (CATALOG_DEFAULT 440 x zoom .75 = 330); khoá _v2 bỏ độ rộng 440 cũ đã nhớ */
const WIDTH_KEY = 'siteflow-ai-panel-width-v2'
const THINKING = 'Đang tra dữ liệu workspace…'

export function loadAiPanelWidth() {
  try {
    const saved = parseInt(localStorage.getItem(WIDTH_KEY), 10)
    if (saved) return saved
  } catch { /* localStorage không khả dụng */ }
  return 330
}

function matchTopic(text) {
  const t = text.toLowerCase()
  const has = s => t.indexOf(s) > -1
  if (has('mặt bằng') || has('mat bang')) return 'matbang'
  if (has('tiến độ') || has('tien do') || has('dự án')) return 'tiendo'
  if (has('chấm công') || has('nhân công') || has('nhân sự') || has('nghỉ phép')) return 'chamcong'
  if (has('dòng tiền') || has('hoá đơn') || has('hóa đơn') || has('thu') || has('chi')) return 'dongtien'
  if (has('khách hàng') || has('hợp đồng') || has('cơ hội') || has('pipeline')) return 'khachhang'
  if (has('tin nhắn') || has('chat')) return 'tinnhan'
  if (has('bóc tách') || has('mua hàng') || has('vật tư')) return 'boctach'
  if (has('quy trình')) return 'quytrinh'
  return 'default'
}

const iconProps = { width: 14, height: 14, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round' }
const toolIconProps = { ...iconProps, width: 13, height: 13 }

/* Các chủ đề ở màn hình chào (data-ai-topic trong bản HTML) */
const TOPICS = [
  { key: 'tiendo', label: 'Tiến độ', icon: <svg {...iconProps}><line x1="3" y1="6" x2="21" y2="6" /><line x1="3" y1="12" x2="15" y2="12" /><line x1="3" y1="18" x2="10" y2="18" /></svg> },
  { key: 'chamcong', label: 'Chấm công', icon: <svg {...iconProps}><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M23 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" /></svg> },
  { key: 'dongtien', label: 'Dòng tiền', icon: <svg {...iconProps}><rect x="2" y="6" width="20" height="13" rx="2" /><path d="M2 10h20" /></svg> },
  { key: 'khachhang', label: 'Khách hàng', icon: <svg {...iconProps}><path d="M20 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" /><path d="M2 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2" /><circle cx="8" cy="7" r="4" /></svg> },
  { key: 'tinnhan', label: 'Tin nhắn', icon: <svg {...iconProps}><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg> },
  /* Mặt bằng công trình (MarkUp 2026-11-25) */
  { key: 'matbang', label: 'Mặt bằng', icon: <svg {...iconProps}><rect x="3" y="3" width="18" height="18" rx="1.5" /><path d="M3 12h8V3" /><path d="M11 21v-5h10" /><path d="M15 3v5" /></svg> },
]

/* Chọn khách để hỏi AI (khi không ở trang khách nào) */
function LeadPicker({ leads, onPick }) {
  const [q, setQ] = useState('')
  const t = noDau(q), num = q.replace(/\D/g, '')
  const hit = l => !t || noDau([l.name, l.address].join(' ')).indexOf(t) >= 0 || (num.length >= 3 && String(l.phone || '').replace(/\D/g, '').indexOf(num) >= 0)
  const all = leads.filter(hit).sort((a, b) => String(b.createdAt || '').localeCompare(String(a.createdAt || '')))
  return (
    <>
      <input className="kd-ai-pickq" value={q} placeholder="Tìm khách theo tên, SĐT, địa chỉ…" aria-label="Tìm khách để hỏi AI" onChange={e => setQ(e.target.value)} />
      <div className="kd-ai-pick">
        {all.slice(0, PICK_MAX).map(l => (
          <button type="button" key={l.id} onClick={() => onPick(l.id)}><b>{l.name}</b><small>{[STAGE_LABEL[l.stage], l.address].filter(Boolean).join(' · ')}</small></button>
        ))}
        {!all.length && <p>{leads.length ? 'Không thấy khách phù hợp' : 'Chưa có khách hàng'}</p>}
        {all.length > PICK_MAX && <p>…và {all.length - PICK_MAX} khách khác, gõ để tìm</p>}
      </div>
    </>
  )
}

/* Hỏi AI về 1 khách: lịch sử chăm sóc lấy từ trang (đã tải khi mở khách), chưa có thì tải để gợi ý câu hỏi */
function AskAi({ lead, acts, onChange, active }) {
  const id = lead.id
  const [own, setOwn] = useState(null)
  useEffect(() => {
    if (acts) return undefined
    let stop = false
    listActivities(id).then(list => { if (!stop) setOwn(list) }, () => {})
    return () => { stop = true }
  }, [id, !acts]) // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <>
      <div className="kd-ai-who">
        <div><b>{lead.name}</b><small>{[STAGE_LABEL[lead.stage], lead.address].filter(Boolean).join(' · ')}</small></div>
        <button type="button" className="cd-link-btn" onClick={onChange}>Đổi khách</button>
      </div>
      <CdAiChat lead={lead} interactions={acts || own} active={active} />
    </>
  )
}

export default function Dezbot({ open, onToggle, onClose, onResize, onResizingChange, canAsk, askLead, leads, interactions }) {
  const [ask, setAsk] = useState(false)          // đang ở phần Hỏi AI
  const [pick, setPick] = useState(null)         // khách tự chọn; null = theo khách đang mở; 0 = đang chọn lại
  const curId = askLead ? askLead.id : null
  const [messages, setMessages] = useState([])
  const [input, setInput] = useState('')
  const [mbOpen, setMbOpen] = useState(false)   // module Mặt bằng (nút "Mặt bằng" ở màn hình chào)
  const [resizing, setResizing] = useState(false)
  const bodyRef = useRef(null)
  const panelRef = useRef(null)
  const inputRef = useRef(null)
  const timers = useRef([])
  const seq = useRef(0)

  useEffect(() => () => timers.current.forEach(clearTimeout), [])
  useEffect(() => { if (bodyRef.current) bodyRef.current.scrollTop = bodyRef.current.scrollHeight }, [messages])
  /* Bản HTML: mở panel thì focus ô nhập */
  useEffect(() => {
    if (!open) return
    if (canAsk && curId != null && !messages.length) { setAsk(true); setPick(null) }   // đang ở trang khách: mở thẳng Hỏi AI của khách đó
    else if (!ask && inputRef.current) inputRef.current.focus()
  }, [open]) // eslint-disable-line react-hooks/exhaustive-deps
  /* Mở khách khác / rời trang khách: Hỏi AI theo khách đang mở */
  useEffect(() => { setPick(null) }, [curId])
  const asking = ask && canAsk
  /* Đã vào Hỏi AI 1 lần thì giữ khối (ẩn) khi về Dezbot / đóng khung, để câu AI đang trả lời không mất */
  const asked = useRef(false)
  if (asking) asked.current = true
  const target = pick === 0 ? null : (pick != null && (leads || []).find(l => l.id === pick)) || askLead || null

  function sendMessage(raw) {
    const text = (raw || '').trim()
    if (!text) return
    const userId = ++seq.current
    const botId = ++seq.current
    setMessages(prev => [...prev, { id: userId, role: 'user', text }, { id: botId, role: 'bot', text: THINKING }])
    setInput('')
    timers.current.push(setTimeout(() => {
      const answer = AI_KB[matchTopic(text)] || AI_KB.default
      setMessages(prev => prev.map(m => (m.id === botId ? { ...m, text: answer } : m)))
    }, 550))
  }

  function startResize(e) {
    e.preventDefault()
    const startX = e.clientX
    const startW = panelRef.current.getBoundingClientRect().width
    let latest = startW
    setResizing(true)
    onResizingChange(true)
    function onMove(ev) {
      latest = Math.max(MIN_W, Math.min(MAX_W, startW + (startX - ev.clientX)))
      onResize(latest)
    }
    function onUp() {
      document.removeEventListener('mousemove', onMove)
      document.removeEventListener('mouseup', onUp)
      setResizing(false)
      onResizingChange(false)
      try { localStorage.setItem(WIDTH_KEY, String(parseInt(latest, 10))) } catch { /* bỏ qua */ }
    }
    document.addEventListener('mousemove', onMove)
    document.addEventListener('mouseup', onUp)
  }

  return (
    <>
      <MatBangOverlay open={mbOpen} onClose={() => setMbOpen(false)} />
      {/* Nút tròn bật/tắt panel */}
      <button className="kd-ai-fab" title="Trợ lý ảo Dezbot" onClick={onToggle}>
        <svg width="30" height="30" viewBox="0 0 24 24">
          <defs><linearGradient id="kdDezbotGrad" x1="0" y1="0" x2="0.3" y2="1"><stop offset="0" stopColor="#2FA3E6" /><stop offset="1" stopColor="#8B5CF6" /></linearGradient></defs>
          <path d="M4 12.5a8 8 0 0 1 16 0" fill="none" stroke="url(#kdDezbotGrad)" strokeWidth="1.8" strokeLinecap="round" />
          <rect x="2" y="11.3" width="3.1" height="6.2" rx="1.55" fill="url(#kdDezbotGrad)" />
          <rect x="18.9" y="11.3" width="3.1" height="6.2" rx="1.55" fill="url(#kdDezbotGrad)" />
          <line x1="12" y1="4.6" x2="12" y2="7.6" stroke="url(#kdDezbotGrad)" strokeWidth="1.5" strokeLinecap="round" />
          <circle cx="12" cy="3.3" r="1.5" fill="url(#kdDezbotGrad)" />
          <path d="M7.3 7.6h9.4a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-4.1l-2.6 2.4v-2.4H7.3a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2z" fill="url(#kdDezbotGrad)" />
          <rect x="8.9" y="10.1" width="6.2" height="4.6" rx="1.3" fill="#fff" />
          <circle cx="10.55" cy="12.4" r="0.58" fill="url(#kdDezbotGrad)" />
          <circle cx="13.45" cy="12.4" r="0.58" fill="url(#kdDezbotGrad)" />
          <path d="M10.5 17.1a2.1 2.1 0 0 0 3 0" stroke="#fff" strokeWidth="0.9" fill="none" strokeLinecap="round" />
        </svg>
      </button>

      <div ref={panelRef} className={`kd-ai-panel${open ? ' open' : ''}${resizing ? ' resizing' : ''}`}>
        <div className="kd-ai-resize-handle" title="Kéo để thu hẹp / mở rộng" onMouseDown={startResize} />
        <div className="kd-ai-panel-head">
          {asking && (
            <button type="button" className="kd-ai-close-btn" title="Về Dezbot" aria-label="Về Dezbot" onClick={() => setAsk(false)}>
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><polyline points="15 18 9 12 15 6" /></svg>
            </button>
          )}
          <h4>{asking ? 'Hỏi AI' : 'Dezbot'}</h4>
          <button className="kd-ai-newchat-btn" style={asking ? { visibility: 'hidden' } : undefined} onClick={() => setMessages([])}>Hội thoại mới</button>
          <button className="kd-ai-close-btn" onClick={onClose}>
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
          </button>
        </div>
        {canAsk && asked.current && (
          <div className="cd kd-ai-ask" style={asking ? undefined : { display: 'none' }}>
            {target ? <AskAi key={target.id} lead={target} acts={(interactions || {})[target.id]} onChange={() => setPick(0)} active={open && asking} />
              : <LeadPicker leads={leads || []} onPick={setPick} />}
          </div>
        )}
        {!asking && <>
        <div className="kd-ai-panel-body" ref={bodyRef}>
          {messages.length === 0 && (
            <div className="kd-ai-welcome">
              <h2>Tôi có thể giúp gì,<br /><span className="muted">hôm nay?</span></h2>
              <p>Hỏi về tiến độ, nhân công, dòng tiền, khách hàng, bóc tách hay quy trình — trợ lý đọc trực tiếp dữ liệu trong workspace.</p>
              <div className="kd-ai-topic-grid">
                {canAsk && (
                  <div className="kd-ai-topic-chip wide">
                    <button className="kd-ai-chip ask" onClick={() => setAsk(true)}>
                      <svg {...iconProps}><path d="M12 3l1.9 4.6L18.5 9.5l-4.6 1.9L12 16l-1.9-4.6L5.5 9.5l4.6-1.9z" /><path d="M19 15l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z" /></svg>Hỏi AI về khách hàng
                    </button>
                  </div>
                )}
                {TOPICS.map(t => (
                  <div key={t.key} className={`kd-ai-topic-chip${t.wide ? ' wide' : ''}`}>
                    <button className="kd-ai-chip" onClick={() => (t.key === 'matbang' ? setMbOpen(true) : sendMessage(AI_TOPIC_PROMPTS[t.key] || t.label))}>{t.icon}{t.label}</button>
                  </div>
                ))}
                <div className="kd-ai-topic-chip"><BugChip className="kd-ai-chip" onBefore={onClose} /></div>
                <CaptureChips className="kd-ai-chip" wrap="kd-ai-topic-chip" onBefore={onClose} />
              </div>
            </div>
          )}
          <div className={`kd-ai-log${messages.length ? ' open' : ''}`}>
            {messages.map(m => <div key={m.id} className={`kd-ai-msg ${m.role}`}>{m.text}</div>)}
          </div>
        </div>
        <div className="kd-ai-suggest-row">
          {AI_SUGGESTS.map(s => <button key={s} className="kd-ai-suggest-chip" onClick={() => sendMessage(s)}>{s}</button>)}
        </div>
        <div className="kd-ai-input-area">
          <textarea
            ref={inputRef}
            placeholder="Hỏi về tiến độ, chấm công, dòng tiền, khách hàng…"
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendMessage(input) } }}
          />
          <div className="kd-ai-input-row">
            <div className="kd-ai-tool-btn"><svg {...toolIconProps}><line x1="3" y1="6" x2="21" y2="6" /><line x1="3" y1="12" x2="15" y2="12" /><line x1="3" y1="18" x2="10" y2="18" /></svg></div>
            <div className="kd-ai-tool-btn"><svg {...toolIconProps}><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" /></svg></div>
            <div className="kd-ai-tool-btn"><svg {...toolIconProps}><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M23 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" /></svg></div>
            <button className="kd-ai-send-btn" onClick={() => sendMessage(input)}>Gửi</button>
          </div>
        </div>
        </>}
      </div>
    </>
  )
}
