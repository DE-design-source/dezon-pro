import { useEffect, useRef, useState } from 'react'
import { reviewTraining } from '../../customerApi'
import Icon from '../../../../components/ui/Icon'

/* Bước 3 của hộp "Huấn luyện tư vấn" (TrainingDialog): gửi hội thoại cho AI chấm (không lưu), hiện điểm và góp ý.
   Lỗi chấm: giữ nguyên hội thoại, bấm Thử lại. onPending(true): đang chấm / chấm lỗi, đóng hộp sẽ mất kết quả nên phải hỏi lại. */

const num = (v, max) => Math.max(0, Math.min(max, Number(v) || 0))
const vn = n => String(Math.round(n * 10) / 10).replace('.', ',')
const tone = pct => (pct >= 80 ? 'good' : pct >= 60 ? 'fair' : pct >= 40 ? 'mid' : 'low')
const TONE_LABEL = { good: 'Tốt', fair: 'Khá', mid: 'Cần luyện thêm', low: 'Chưa đạt' }
const pad = n => String(n).padStart(2, '0')
export const mmss = s => { const n = Math.max(0, Math.floor(Number(s) || 0)); return pad(Math.floor(n / 60)) + ':' + pad(n % 60) }

/* Bong bóng hội thoại: khách bên trái, nhân viên bên phải */
export function TrainingLines({ lines, customer }) {
  return lines.map((l, i) => (
    <div key={l.k == null ? i : l.k} className={'cd-tr-ln ' + (l.who === 'nv' ? 'nv' : 'kh')}>
      <span className="cd-tr-ln-w">{l.who === 'nv' ? 'Bạn' : customer} · {mmss(l.at)}</span>
      <p>{l.t}</p>
    </div>
  ))
}

export default function TrainingReview({ leadId, customer, scenario, label, lines, seconds, onPending, onAgain, onClose }) {
  const [res, setRes] = useState(null)
  const [err, setErr] = useState('')
  const [turn, setTurn] = useState(0)
  const pendRef = useRef(onPending)
  pendRef.current = onPending
  const talk = lines.filter(l => String(l.t || '').trim())

  useEffect(() => {
    const ac = new AbortController()
    setRes(null); setErr(''); pendRef.current(true)
    // đợi 1 nhịp: StrictMode dựng effect 2 lần, lần đầu bị huỷ trước khi gửi
    const timer = setTimeout(() => {
      const body = {
        scenario,
        durationSec: Math.round(Number(seconds) || 0),
        lines: talk.map(l => ({ who: l.who, t: String(l.t).trim(), at: Math.max(0, Math.round(Number(l.at) || 0)) })),
      }
      reviewTraining(leadId, body, ac.signal).then(
        r => {
          if (ac.signal.aborted) return
          if (!r) { setErr('Chưa nhận được kết quả chấm'); return }
          setRes(r); pendRef.current(false)
        },
        e => { if (!ac.signal.aborted) setErr((e && e.message) || 'Không chấm được buổi luyện') },
      )
    }, 0)
    return () => { clearTimeout(timer); ac.abort() }
  }, [turn]) // eslint-disable-line react-hooks/exhaustive-deps

  const score = res ? Math.round(num(res.score, 100)) : 0
  const t = tone(score)
  const criteria = (res && res.criteria) || []
  const good = (res && res.strengths) || []
  const fix = (res && res.improvements) || []
  return (
    <>
      <div className="cd-tr-body">
        {!res && !err && (
          <div className="cd-tr-state" role="status">
            <span className="cd-tr-spin" aria-hidden="true" />
            <b>Đang chấm điểm buổi luyện...</b>
            <span>AI đọc lại toàn bộ hội thoại, có thể mất vài chục giây.</span>
          </div>
        )}
        {err && (
          <div className="cd-tr-state" role="alert">
            <Icon name="alert" size={18} />
            <b>{err}</b>
            <span>Hội thoại vẫn còn ở bên dưới, bấm Thử lại để chấm lại.</span>
            <button type="button" className="cd-tr-b pri" onClick={() => setTurn(n => n + 1)}>Thử lại</button>
          </div>
        )}
        {res && (
          <>
            <div className={'cd-tr-sum ' + t}>
              <div className="cd-tr-score" style={{ '--pc': score + '%' }} role="img" aria-label={'Điểm ' + score + ' trên 100'}>
                <span><b>{score}</b><i>/100</i></span>
              </div>
              <div className="cd-tr-sum-t">
                <span className="cd-tr-tag">{TONE_LABEL[t]}</span>
                <p>{res.summary || 'Chưa có nhận xét.'}</p>
                <span className="cd-tr-mut">{label ? label + ' · ' : ''}{mmss(seconds)} · {talk.length} lượt nói</span>
              </div>
            </div>
            {criteria.length > 0 && (
              <section className="cd-tr-card">
                <h4>Điểm từng tiêu chí</h4>
                {criteria.map((c, i) => {
                  const v = num(c.score, 10)
                  return (
                    <div key={i} className={'cd-tr-cr ' + tone(v * 10)}>
                      <div className="cd-tr-cr-h"><span>{c.label}</span><b>{vn(v)}/10</b></div>
                      <div className="cd-tr-track"><i style={{ width: v * 10 + '%' }} /></div>
                      {c.note && <p>{c.note}</p>}
                    </div>
                  )
                })}
              </section>
            )}
            <div className="cd-tr-two">
              <section className="cd-tr-card">
                <h4 className="good"><Icon name="check" size={14} />Điểm tốt</h4>
                {good.length ? <ul className="cd-tr-ul">{good.map((x, i) => <li key={i}>{x}</li>)}</ul> : <span className="cd-tr-mut">Chưa ghi nhận điểm tốt nào.</span>}
              </section>
              <section className="cd-tr-card">
                <h4 className="fix"><Icon name="target" size={14} />Cần cải thiện</h4>
                {fix.length ? fix.map((x, i) => (
                  <div key={i} className="cd-tr-fix">
                    <span>{x.issue}</span>
                    {x.suggestion && <p><b>Nên nói:</b> {x.suggestion}</p>}
                  </div>
                )) : <span className="cd-tr-mut">Không có góp ý.</span>}
              </section>
            </div>
          </>
        )}
        <details className="cd-tr-log">
          <summary><Icon name="chevronRight" size={14} />Xem lại hội thoại ({talk.length})</summary>
          <TrainingLines lines={talk} customer={customer} />
        </details>
      </div>
      <div className="cd-tr-foot">
        <span className="cd-tr-mut">Kết quả không được lưu lại.</span>
        <button type="button" className="cd-tr-b" onClick={onClose}>Đóng</button>
        <button type="button" className="cd-tr-b pri" disabled={!res && !err} onClick={onAgain}><Icon name="rotate" size={14} />Luyện lại</button>
      </div>
    </>
  )
}
