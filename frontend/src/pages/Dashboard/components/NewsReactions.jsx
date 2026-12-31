import { useRef, useState } from 'react'
import NewsIcon from './NewsIcon'
import '../NewsReactions.css'

export const reactions = {
  like: 'Thích', dislike: 'Không thích', love: 'Yêu thích', haha: 'Ha ha',
  yay: 'Vui vẻ', wow: 'Ngạc nhiên', sad: 'Buồn', angry: 'Phẫn nộ',
}

// Hình và chuyển động lấy từ fbui. Mỗi bộ phận khuôn mặt do CSS vẽ.
export function ReactionFace({ kind }) {
  const hand = kind === 'like' || kind === 'dislike'
  return (
    <span className="db-face-frame" aria-hidden="true">
      <span className={`db-emoji db-emoji--${kind}`}>
        {hand ? <span className="db-emoji__hand"><span className="db-emoji__thumb" /></span>
          : kind === 'love' ? <span className="db-emoji__heart" />
          : <span className="db-emoji__face">
              {kind !== 'haha' && <span className="db-emoji__eyebrows" />}
              {kind !== 'yay' && <span className="db-emoji__eyes" />}
              <span className="db-emoji__mouth">{kind === 'haha' && <span className="db-emoji__tongue" />}</span>
            </span>}
      </span>
    </span>
  )
}

export default function NewsReactions({ value, onChange, compact = false }) {
  const [open, setOpen] = useState(false)
  const trigger = useRef(null)
  const touch = useRef(false)
  function choose(kind) {
    onChange(value === kind ? '' : kind)
    setOpen(false)
    trigger.current.focus()
  }

  return (
    <div className={`db-reaction-wrap${compact ? ' db-reaction-compact' : ''}`}
      onPointerEnter={event => { if (event.pointerType === 'mouse') setOpen(true) }}
      onPointerLeave={event => { if (event.pointerType === 'mouse' && !event.currentTarget.querySelector('.db-reaction-list :focus')) setOpen(false) }}
      onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false) }}
      onKeyDown={event => { if (event.key === 'Escape') { setOpen(false); trigger.current.focus() } }}>
      <button type="button" ref={trigger} className={`${compact ? 'db-comment-reaction-trigger' : 'db-fb-action'}${value ? ' liked' : ''}`}
        aria-expanded={open} onPointerDown={event => { touch.current = event.pointerType !== 'mouse' }}
        onClick={event => {
          if (touch.current || event.detail === 0) setOpen(!open)
          else choose(value || 'like')
          touch.current = false
        }} onKeyDown={event => { if (event.key === 'ArrowDown') { event.preventDefault(); setOpen(true) } }}>
        {value ? <ReactionFace kind={value} /> : <NewsIcon name="like" size={18} />}
        {reactions[value] || 'Thích'}
        {compact && value && <span>1</span>}
      </button>
      {open && <div className="db-reaction-list" role="group" aria-label="Chọn cảm xúc">
        {Object.entries(reactions).map(([kind, label]) => (
          <button type="button" key={kind} aria-label={label} title={label} aria-pressed={value === kind} onClick={() => choose(kind)}>
            <ReactionFace kind={kind} />
          </button>
        ))}
      </div>}
    </div>
  )
}
