import { useEffect, useRef, useState } from 'react'
import NewsIcon from './NewsIcon'
import NewsMedia from './NewsMedia'

export default function NewsCommentForm({ person, input: rootInput, label, replyTo, onSubmit, onCancel }) {
  const [text, setText] = useState('')
  const [attachment, setAttachment] = useState(null)
  const [fileError, setFileError] = useState('')
  const [emojiOpen, setEmojiOpen] = useState(false)
  const [pending, setPending] = useState(false)
  const saving = useRef(false)
  const mounted = useRef(true)
  const commentFile = useRef(null)
  const replyInput = useRef(null)
  const requestId = useRef(crypto.randomUUID())
  const input = rootInput || replyInput

  useEffect(() => {
    mounted.current = true
    return () => { mounted.current = false }
  }, [])

  useEffect(() => {
    if (replyTo) input.current?.focus({ preventScroll: true })
  }, [input, replyTo])

  async function addComment(event) {
    event.preventDefault()
    if (saving.current || (!text.trim() && !attachment)) return
    saving.current = true
    setPending(true)
    try {
      await onSubmit({ id: requestId.current, author: person.name, initials: person.initials, text: text.trim(), attachment })
      if (!mounted.current) return
      requestId.current = crypto.randomUUID()
      setText('')
      setAttachment(null)
      setEmojiOpen(false)
      setFileError('')
    } catch (error) {
      if (mounted.current) setFileError(error?.name === 'QuotaExceededError' ? 'Thiết bị đã hết chỗ lưu.' : 'Không gửi được. Hãy thử lại.')
    } finally {
      saving.current = false
      if (mounted.current) setPending(false)
    }
  }

  return (
    <form className={`db-ossn-comment-form${replyTo ? ' db-inline-reply' : ''}`} onSubmit={addComment}>
      {!replyTo && <div className="db-social-avatar" aria-hidden="true">{person.initials}</div>}
      <div className="db-comment-entry">
        <input ref={input} readOnly={pending} value={text} onChange={event => { requestId.current = crypto.randomUUID(); setText(event.target.value) }} aria-label={replyTo ? `Phản hồi ${replyTo}` : label} placeholder={replyTo ? `Trả lời ${replyTo}…` : 'Viết bình luận...'} maxLength={2000} />
        <button type="button" aria-label="Chọn ảnh GIF" title="Chọn ảnh GIF" onClick={() => { commentFile.current.accept = 'image/gif'; commentFile.current.click() }}><b>GIF</b></button>
        <button type="button" aria-label="Chèn biểu cảm" aria-expanded={emojiOpen} onClick={() => setEmojiOpen(!emojiOpen)}><NewsIcon name="smile" /></button>
        <button type="button" aria-label="Đính kèm ảnh" title="Đính kèm ảnh" onClick={() => { commentFile.current.accept = 'image/*'; commentFile.current.click() }}><NewsIcon name="camera" /></button>
        {(text.trim() || attachment) && <button type="submit" disabled={pending} aria-label={replyTo ? 'Gửi phản hồi' : 'Gửi bình luận'}><NewsIcon name="send" size={16} /></button>}
      </div>
      <input ref={commentFile} type="file" accept="image/*" hidden onChange={event => {
        const file = event.target.files?.[0]
        event.target.value = ''
        if (!file) return
        if (!file.type.startsWith('image/') || (event.target.accept === 'image/gif' && file.type !== 'image/gif')) {
          setFileError('Vui lòng chọn đúng định dạng ảnh.')
          return
        }
        requestId.current = crypto.randomUUID()
        setAttachment({ file, name: file.name })
        setFileError('')
        input.current.focus()
      }} />
      {emojiOpen && <div className="db-comment-extras" role="group" aria-label="Biểu cảm bình luận">
        {['🙂', '🥰', '👍', '👏', '🎉', '❤️'].map(emoji => <button type="button" key={emoji} onClick={() => {
          if (text.length + emoji.length <= 2000) { requestId.current = crypto.randomUUID(); setText(text + emoji) }
          setEmojiOpen(false); input.current.focus()
        }}>{emoji}</button>)}
      </div>}
      {attachment && <div className="db-comment-extras db-comment-photo"><NewsMedia media={attachment} /><button type="button" onClick={() => { requestId.current = crypto.randomUUID(); setAttachment(null) }} aria-label="Bỏ ảnh bình luận">×</button></div>}
      {onCancel && <button type="button" className="db-cancel-reply" disabled={pending} onClick={onCancel}>Hủy</button>}
      {fileError && <span className="db-comment-extras" role="alert">{fileError}</span>}
    </form>
  )
}
