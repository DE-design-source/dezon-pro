/* Adapted from OSSN fbui home wall composer; see ../ossn-license/NOTICE.txt. */
import { useId, useRef, useState } from 'react'
import { audiences } from '../newsfeedModel'
import { backgroundLimit, backgroundStyle, newsBackgrounds } from '../newsBackgrounds'
import NewsIcon from './NewsIcon'
import NewsDialog from './NewsDialog'
import NewsMedia from './NewsMedia'
import './NewsComposer.css'

const kinds = [
  { key: 'post', label: 'Bài viết' },
  { key: 'question', label: 'Hỏi đáp' },
  { key: 'comparison', label: 'Ảnh trước–sau' },
]
const feelings = ['Vui vẻ', 'Hào hứng', 'Biết ơn', 'Tự hào']
const audienceIcon = key => key === 'company' ? 'company' : key === 'private' ? 'lock' : 'groups'

export function NewsPostEditor({ person, post, draft, defaultScope, initialPanel, preview, audienceOptions = audiences, onSave, onClose, onKeepDraft }) {
  const [text, setText] = useState(post?.text || draft?.text || '')
  const [kind, setKind] = useState(post?.kind || draft?.kind || 'post')
  const [afterMedia, setAfterMedia] = useState(post?.afterMedia || draft?.afterMedia || null)
  const [busy, setBusy] = useState(false)
  const saving = useRef(false)
  const [scope, setScope] = useState(post?.scope || draft?.scope || defaultScope || 'company')
  const [location, setLocation] = useState(post?.location || draft?.location || '')
  const [feeling, setFeeling] = useState(post?.feeling || draft?.feeling || '')
  const [media, setMedia] = useState(post?.media || draft?.media || null)
  const [background, setBackground] = useState(post?.background || draft?.background || '')
  const [panel, setPanel] = useState(initialPanel || '')
  const [error, setError] = useState('')
  const panelId = useId()
  const imageInput = useRef(null)
  const videoInput = useRef(null)
  const afterInput = useRef(null)
  const audienceTrigger = useRef(null)

  function chooseFile(event, kind, after = false) {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    if (!file.type.startsWith(kind + '/')) {
      setError(kind === 'image' ? 'Hãy chọn một tệp ảnh.' : 'Hãy chọn một tệp video.')
      return
    }
    setBackground('')
    const attachment = { file, name: file.name, video: kind === 'video' }
    if (after) setAfterMedia(attachment)
    else setMedia(attachment)
    setError('')
    setPanel('')
  }

  const comparison = kind === 'comparison'
  const valid = comparison ? Boolean(media && !media.video && afterMedia) : Boolean(text.trim() || media)
  function snapshot() {
    return { id: draft?.id, version: draft?.version, text, scope, feeling, location: location.trim(), media, background, kind, afterMedia: comparison ? afterMedia : null }
  }

  async function finish(action) {
    if (saving.current) return
    saving.current = true
    setBusy(true)
    setError('')
    try {
      await action()
      onClose()
    } catch (error) {
      setError(error?.name === 'QuotaExceededError' ? 'Thiết bị đã hết chỗ lưu. Hãy chọn tệp nhỏ hơn.' : 'Không lưu được. Hãy thử lại.')
      setBusy(false)
    } finally {
      saving.current = false
    }
  }

  function submit(event) {
    event.preventDefault()
    if (valid) finish(() => onSave({ ...snapshot(), text: text.trim() }))
  }

  function closeEditor() {
    if (!onKeepDraft) {
      if (!saving.current) onClose()
    } else finish(() => onKeepDraft(snapshot()))
  }

  function togglePanel(next) {
    setPanel(panel === next ? '' : next)
  }

  function chooseKind(next) {
    setKind(next)
    setPanel('')
    if (next === 'comparison') {
      setBackground('')
      if (media?.video) setMedia(null)
    }
  }

  return (
    <NewsDialog className="db-wall-editor" title={post ? 'Sửa bài viết' : 'Tạo bài viết'} onClose={closeEditor}>
      <form className="db-compose-body" onSubmit={submit}>
        <fieldset className="db-news-fields" disabled={busy}>
          <div className="db-compose-person">
            <div className="db-social-avatar" aria-hidden="true">{person.initials}</div>
            <div className="db-audience-anchor" onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setPanel(current => current === 'audience' ? '' : current) }} onKeyDown={event => { if (panel === 'audience' && event.key === 'Escape') { event.stopPropagation(); event.preventDefault(); setPanel(''); audienceTrigger.current?.focus() } }}>
              <strong>{person.name}{feeling && <span className="db-feeling-text"> · đang cảm thấy {feeling.toLowerCase()}</span>}</strong>
              <button ref={audienceTrigger} className="db-wall-audience" type="button" aria-label={`Người xem: ${(audienceOptions.find(item => item.key === scope) || audienceOptions[0])?.label || 'Toàn công ty'}`} aria-expanded={panel === 'audience'}
                aria-controls={panel === 'audience' ? panelId : undefined} onClick={() => togglePanel('audience')}>
                <NewsIcon name={audienceIcon(scope)} size={16} /> {(audienceOptions.find(item => item.key === scope) || audienceOptions[0])?.label || 'Toàn công ty'}
                <NewsIcon name="down" size={14} />
              </button>
              {panel === 'audience' && (
            <div className="db-audience-picker" id={panelId}>
              <div role="group" aria-label="Phạm vi người xem" className="db-audience-list">
                {audienceOptions.map(item => <button type="button" className="db-audience-option" key={item.key} aria-pressed={scope === item.key} onClick={() => {
                  setScope(item.key); setPanel(''); audienceTrigger.current?.focus()
                }}>
                  <span className="db-audience-icon"><NewsIcon name={audienceIcon(item.key)} size={16} /></span>
                  <span className="db-audience-copy"><strong>{item.label}</strong></span>
                  <span className="db-audience-indicator" aria-hidden="true">{scope === item.key ? '✓' : ''}</span>
                </button>)}
              </div>
            </div>
          )}
            </div>
          </div>
          {panel === 'kind' && (
            <div className="db-wall-options" id={panelId} role="group" aria-label="Loại bài viết">
              {kinds.map(item => <button type="button" key={item.key} aria-pressed={kind === item.key} onClick={() => chooseKind(item.key)}>{item.label}</button>)}
            </div>
          )}
          {kind !== 'post' && <div className="db-wall-selected-kind">
            <span>{kinds.find(item => item.key === kind)?.label}</span>
            {!post && <button type="button" onClick={() => chooseKind('post')} aria-label="Bỏ loại bài">×</button>}
          </div>}
          <textarea className={`db-compose-text${background ? ' db-colored-editor' : ''}`} style={backgroundStyle(background)} aria-label="Nội dung bài viết" placeholder="Bạn có điều gì muốn chia sẻ?" value={text} onChange={event => {
            setText(event.target.value)
            if (event.target.value.trim().length > backgroundLimit) setBackground('')
          }} maxLength={5000} />
          {(panel === 'location' || location) && (
            <label className="db-wall-location"><NewsIcon name="pin" /><input aria-label="Địa điểm" placeholder="Nhập địa điểm…" maxLength={120}
              value={location} onChange={event => setLocation(event.target.value)} />
              {location && <button type="button" aria-label="Bỏ địa điểm" onClick={() => { setLocation(''); setPanel('') }}>×</button>}
            </label>
          )}
          {panel === 'background' && (
            <div className="db-background-picker" role="group" aria-label="Nền bài viết">
              <button type="button" title="Bỏ nền" aria-label="Bỏ nền" aria-pressed={!background} onClick={() => setBackground('')}>∅</button>
              {Object.entries(newsBackgrounds).map(([key, item]) => (
                <button type="button" key={key} title={item.label} aria-label={item.label} aria-pressed={background === key}
                  style={backgroundStyle(key)} onClick={() => setBackground(key)} disabled={comparison || !!media || text.trim().length > backgroundLimit} />
              ))}
              <small>Nền màu dùng cho bài chữ tối đa {backgroundLimit} ký tự.</small>
            </div>
          )}
          {media && (
            <div className="db-upload-preview">
              <NewsMedia media={media} controls />
              <button type="button" onClick={() => setMedia(null)} aria-label="Bỏ tệp đính kèm">×</button>
              <span>{media.name}</span>
            </div>
          )}
          {comparison && (
            <div className="db-dialog-content">
              <button type="button" onClick={() => imageInput.current.click()}>{media ? 'Đổi ảnh trước' : 'Chọn ảnh trước'}</button>
              <button type="button" onClick={() => afterInput.current.click()}>{afterMedia ? 'Đổi ảnh sau' : 'Chọn ảnh sau'}</button>
              {afterMedia && <div className="db-upload-preview"><NewsMedia media={afterMedia} /><button type="button" onClick={() => setAfterMedia(null)} aria-label="Bỏ ảnh sau">×</button></div>}
            </div>
          )}
          {error && <p className="db-compose-error" role="alert">{error}</p>}
          {panel === 'feeling' && (
            <div className="db-feeling-picker" aria-label="Chọn cảm xúc">
              {feelings.map(item => (
                <button type="button" key={item} aria-pressed={feeling === item} onClick={() => { setFeeling(item === feeling ? '' : item); setPanel('') }}>{item}</button>
              ))}
            </div>
          )}
          {!comparison && ['media', 'image', 'video'].includes(panel) && (
            <div className="db-wall-options" aria-label="Thêm ảnh hoặc video">
              {panel !== 'video' && <button type="button" onClick={() => imageInput.current.click()}><NewsIcon name="image" /> Chọn ảnh từ thiết bị</button>}
              {panel !== 'image' && <button type="button" onClick={() => videoInput.current.click()}><NewsIcon name="video" /> Chọn video từ thiết bị</button>}
            </div>
          )}
          <div className="db-compose-add">
            <strong>Thêm vào bài viết</strong>
            <div>
              {!post && <button type="button" className="db-compose-type" aria-label="Loại bài viết" title="Loại bài viết"
                aria-expanded={panel === 'kind'} onClick={() => togglePanel('kind')}><NewsIcon name="groups" size={22} /></button>}
              <button type="button" className="db-compose-video" aria-label="Thêm địa điểm" title="Thêm địa điểm"
                aria-expanded={panel === 'location'} onClick={() => togglePanel('location')}><NewsIcon name="pin" size={22} /></button>
              <button type="button" className="db-compose-image" aria-label="Thêm ảnh hoặc video" title="Thêm ảnh hoặc video"
                aria-expanded={panel === 'media'} onClick={() => comparison ? imageInput.current.click() : togglePanel('media')}><NewsIcon name="image" size={22} /></button>
              <button type="button" className="db-compose-smile" title="Thêm cảm xúc" aria-label="Thêm cảm xúc"
                aria-expanded={panel === 'feeling'} onClick={() => togglePanel('feeling')}><NewsIcon name="smile" size={22} /></button>
              <button type="button" className="db-background-toggle" disabled={comparison} aria-label="Chọn nền bài viết" title="Chọn nền bài viết"
                aria-expanded={panel === 'background'} onClick={() => togglePanel('background')}><NewsIcon name="brush" size={22} /></button>
            </div>
          </div>
          <input ref={imageInput} type="file" accept="image/*" onChange={event => chooseFile(event, 'image')} hidden />
          <input ref={afterInput} type="file" accept="image/*" onChange={event => chooseFile(event, 'image', true)} hidden />
          <input ref={videoInput} type="file" accept="video/*" onChange={event => chooseFile(event, 'video')} hidden />
          <button type="submit" className="db-compose-submit" disabled={!valid}>{busy ? 'Đang lưu…' : post ? 'Lưu thay đổi' : kind === 'story' ? 'Đăng tin' : 'Đăng bài'}</button>
        </fieldset>
      </form>
    </NewsDialog>
  )
}

export default function NewsComposer({ person, onPublish, draft, onKeepDraft, preview, defaultScope, onCreateEvent, audienceOptions }) {
  const [panel, setPanel] = useState(null)
  return (
    <>
      <section className="db-social-compose" aria-label="Tạo bài viết">
        <div className="db-social-compose-row">
          <div className="db-social-avatar" aria-hidden="true">{person.initials}</div>
          <button type="button" className="db-social-prompt" onClick={() => setPanel('')}>Bạn có điều gì muốn chia sẻ?</button>
          <div className="db-compose-actions">
            {onCreateEvent && <button type="button" className="db-compose-icon db-compose-event" aria-label="Tạo sự kiện" title="Tạo sự kiện" onClick={onCreateEvent}><NewsIcon name="calendar" /><span>Sự kiện</span></button>}
            <button type="button" className="db-compose-icon db-compose-video" aria-label="Thêm video" onClick={() => setPanel('video')}><NewsIcon name="video" /></button>
            <button type="button" className="db-compose-icon db-compose-image" aria-label="Thêm ảnh" onClick={() => setPanel('image')}><NewsIcon name="image" /></button>
            <button type="button" className="db-compose-icon db-compose-smile" aria-label="Thêm cảm xúc" onClick={() => setPanel('feeling')}><NewsIcon name="smile" /></button>
          </div>
        </div>
      </section>
      {panel !== null && (
        <NewsPostEditor person={person} draft={draft} defaultScope={defaultScope} audienceOptions={audienceOptions} initialPanel={panel} onKeepDraft={onKeepDraft} preview={preview}
          onSave={onPublish} onClose={() => setPanel(null)} />
      )}
    </>
  )
}
