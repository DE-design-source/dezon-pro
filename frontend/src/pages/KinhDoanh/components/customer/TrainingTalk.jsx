import { memo, useLayoutEffect, useRef } from 'react'
import Icon from '../../../../components/ui/Icon'
import { TrainingLines, mmss } from './TrainingReview'

/* Các phần của hộp "Huấn luyện tư vấn" (TrainingDialog): màn đang nói chuyện (quả cầu, phụ đề) và danh sách "Đổi tình huống". */

export const DEF_SEL = { scenario: 'tu-nhien', voice: '' }   // voice '': máy chủ tự chọn theo danh xưng khách
export const DEF_LABEL = 'Theo hồ sơ khách'
export const nvSpoke = lines => lines.some(l => l.who === 'nv' && String(l.t || '').trim())

/* Icon micro / tai nghe: bộ components/ui/Icon chưa có, cùng nét 2 */
const Svg = ({ size = 14, children }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{children}</svg>
)
export const IcHeadset = ({ size }) => <Svg size={size}><path d="M3 14h3a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-7a9 9 0 0 1 18 0v7a2 2 0 0 1-2 2h-1a2 2 0 0 1-2-2v-3a2 2 0 0 1 2-2h3" /></Svg>
const IcMic = () => <Svg><rect x="9" y="2" width="6" height="13" rx="3" /><path d="M19 10v2a7 7 0 0 1-14 0v-2" /><path d="M12 19v3" /></Svg>
const IcMicOff = () => <Svg><path d="M2 2l20 20" /><path d="M9 9v3a3 3 0 0 0 5.1 2.1" /><path d="M15 9.3V5a3 3 0 0 0-5.9-.7" /><path d="M5 10v2a7 7 0 0 0 12 5" /><path d="M19 10v2a7 7 0 0 1-.1 1.2" /><path d="M12 19v3" /></Svg>

const ST_LABEL = { err: 'Chưa kết nối được', wait: 'Khách đang nghe máy...', kh: 'Khách đang nói', off: 'Đã tắt micro', nv: 'Đang nghe bạn', end: 'Đang kết thúc...' }

export function TrainingTalk({ voice, opening, closing, err, maxSec, customer, onFinish, onRetry }) {
  const { status, speaking, muted, lines, seconds } = voice
  const spoke = nvSpoke(lines)
  const bad = !opening && !closing && (!!err || status === 'error')
  const on = !opening && !closing && !bad && status === 'live'
  const st = closing ? 'end' : bad ? 'err' : !on ? 'wait' : speaking === 'kh' ? 'kh' : muted ? 'off' : 'nv'
  const lv = st === 'kh' || st === 'nv' ? Math.max(0, Math.min(1, Number(voice.level) || 0)) : 0
  const cut = bad && lines.length > 0   // đứt giữa chừng / chưa nói câu nào, còn hội thoại
  const why = err || voice.error || 'Kết nối tới AI bị gián đoạn.'
  return (
    <>
      <div className="cd-tr-body talk">
        <div className="cd-tr-stage">
          <div className={'cd-tr-orb ' + st} style={{ '--lv': lv.toFixed(3) }} aria-hidden="true"><i /><i /><b /></div>
          <span className={'cd-tr-st ' + st} role="status">{bad && status === 'ended' ? 'Đã kết thúc' : cut ? 'Mất kết nối' : ST_LABEL[st]}</span>
          <span className={'cd-tr-clock' + (maxSec - seconds <= 60 ? ' near' : '')} title="Đã luyện / tối đa">{mmss(seconds)} <i>/ {mmss(maxSec)}</i></span>
        </div>
        {bad && !cut ? (
          <div className="cd-tr-state" role="alert">
            <Icon name="alert" size={18} />
            <b>{why}</b>
            <button type="button" className="cd-tr-b pri" onClick={onRetry}><Icon name="rotate" size={14} />Thử lại</button>
          </div>
        ) : (
          <Captions lines={lines} customer={customer} empty={closing ? 'Đang chốt hội thoại...' : on ? 'Khách nói trước, bạn trả lời như gọi điện thật. Nên đeo tai nghe để AI không nghe lẫn tiếng loa.' : 'Đang nối máy tới khách. Trình duyệt hỏi quyền micro thì bấm Cho phép.'} />
        )}
      </div>
      {cut && <p className="cd-tr-note bad in" role="alert">{why}{spoke ? ' Phần đã nói vẫn còn, có thể chấm điểm ngay.' : ''}</p>}
      <div className="cd-tr-foot">
        {cut ? <button type="button" className="cd-tr-b" onClick={onRetry}><Icon name="rotate" size={14} />Thử lại từ đầu</button> : (
          <button type="button" className={'cd-tr-b mic' + (muted ? ' on' : '')} aria-pressed={!!muted} disabled={!on} onClick={() => voice.toggleMute()}>
            {muted ? <IcMicOff /> : <IcMic />}{muted ? 'Bật micro' : 'Tắt micro'}
          </button>
        )}
        <button type="button" className="cd-tr-b pri" disabled={closing || (bad ? !spoke : opening || (!on && !lines.length))} onClick={onFinish}>{closing ? 'Đang kết thúc...' : 'Kết thúc & chấm điểm'}</button>
      </div>
    </>
  )
}

/* Phụ đề tự xuống cuối, trừ khi người dùng đang cuộn lên đọc lại. memo: mức âm đổi liên tục không vẽ lại danh sách */
const Captions = memo(function Captions({ lines, customer, empty }) {
  const ref = useRef(null)
  const stick = useRef(true)
  useLayoutEffect(() => {
    const el = ref.current
    if (stick.current) el.scrollTop = el.scrollHeight
  }, [lines])
  return (
    <div className="cd-tr-caps" ref={ref} tabIndex={0} role="log" aria-label="Phụ đề hội thoại"
      onScroll={e => { const el = e.currentTarget; stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40 }}>
      {lines.length ? <TrainingLines lines={lines} customer={customer} /> : <span className="cd-tr-mut">{empty}</span>}
    </div>
  )
})

/* ---- Đổi tình huống + giọng ---- */
export function TrainingPicker({ draft, opts, onChange, onRetry, onCancel, onApply }) {
  const o = opts.data
  const off = !!o && o.aiEnabled === false
  const scs = (o && o.scenarios) || []
  const scenarios = scs.some(x => x.id === DEF_SEL.scenario) ? scs : [{ id: DEF_SEL.scenario, label: DEF_LABEL, desc: 'AI tự chọn cách nói theo dữ liệu đã lưu của khách.' }, ...scs]
  const vcs = (o && o.voices) || []
  const voices = vcs.some(x => x.id === '') ? vcs : [{ id: '', label: 'Theo khách' }, ...vcs]
  return (
    <div className="cd-tr-askov">
      <div className="cd-tr-pick" role="group" aria-label="Đổi tình huống luyện">
        <div className="cd-tr-pick-h">
          <b>Đổi tình huống</b>
          <button type="button" className="cd-tr-x" title="Đóng danh sách tình huống" aria-label="Đóng danh sách tình huống" onClick={onCancel}><Icon name="x" size={12} /></button>
        </div>
        <div className="cd-tr-body">
          {opts.err ? (
            <div className="cd-tr-state" role="alert">
              <Icon name="alert" size={18} /><b>{opts.err}</b>
              <button type="button" className="cd-tr-b" onClick={onRetry}>Thử lại</button>
            </div>
          ) : !o ? (
            <div className="cd-tr-state" role="status"><span className="cd-tr-spin" aria-hidden="true" /><span>Đang tải tình huống...</span></div>
          ) : (
            <>
              {off && <p className="cd-tr-note" role="alert">Máy chủ chưa cấu hình AI nên chưa luyện được. Nhờ quản trị viên đặt khoá Gemini.</p>}
              <fieldset className="cd-tr-fs">
                <legend>Tình huống</legend>
                <div className="cd-tr-scs">
                  {scenarios.map(s => (
                    <label key={s.id} className={'cd-tr-sc' + (draft.scenario === s.id ? ' on' : '')}>
                      <input type="radio" name="cd-tr-scenario" checked={draft.scenario === s.id} onChange={() => onChange({ ...draft, scenario: s.id })} />
                      <b>{s.label}</b>
                      {s.desc && <span>{s.desc}</span>}
                    </label>
                  ))}
                </div>
              </fieldset>
              <fieldset className="cd-tr-fs">
                <legend>Giọng của khách</legend>
                <div className="cd-tr-seg">
                  {voices.map(v => (
                    <label key={v.id} className={draft.voice === v.id ? 'on' : ''}>
                      <input type="radio" name="cd-tr-voice" checked={draft.voice === v.id} onChange={() => onChange({ ...draft, voice: v.id })} />{v.label}
                    </label>
                  ))}
                </div>
              </fieldset>
            </>
          )}
        </div>
        <div className="cd-tr-foot">
          <button type="button" className="cd-tr-b" onClick={onCancel}>Huỷ</button>
          <button type="button" className="cd-tr-b pri" disabled={!o || off} onClick={onApply}>Bắt đầu lại</button>
        </div>
      </div>
    </div>
  )
}
