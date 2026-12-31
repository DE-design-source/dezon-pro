/* Adapted from OSSN wall item, reactions and comments; see ../ossn-license/NOTICE.txt. */
import { useRef, useState } from 'react'
import { audiences, threadComments } from '../newsfeedModel'
import { NewsPostEditor } from './NewsComposer'
import NewsDialog from './NewsDialog'
import NewsIcon from './NewsIcon'
import NewsCommentForm from './NewsCommentForm'
import NewsComparison from './NewsComparison'
import NewsMedia from './NewsMedia'

import { backgroundStyle } from '../newsBackgrounds'
import NewsReactions, { ReactionFace } from './NewsReactions'

export default function PostCard({ post, person, canEdit, canDelete, preview, following, onFollow, onChange, onDelete, inDialog, onOpenGroup, onOpenPerson, onLoadComments, groupOptions = [] }) {
  const [picker, setPicker] = useState('')
  const [dialog, setDialog] = useState('')
  const [reply, setReply] = useState(null)
  const [shareStatus, setShareStatus] = useState('')
  const [editComment, setEditComment] = useState(null)
  const [editText, setEditText] = useState('')
  const [deleteComment, setDeleteComment] = useState(null)
  const [reason, setReason] = useState('')
  const [reportComment, setReportComment] = useState(null)
  const [commentReason, setCommentReason] = useState('')
  const [operationError, setOperationError] = useState('')
  const [pending, setPending] = useState(false)
  const inFlight = useRef(false)
  const replyTrigger = useRef(null)
  const input = useRef(null)
  const shareInput = useRef(null)
  const likes = (post.likes || 0) + Number(!!post.reaction) - Number(!!post.liked)
  const comments = threadComments(post.comment ? [{ ...post.comment, id: 'original' }, ...post.replies] : post.replies)
  const commentCount = post.commentCount ?? ((post.comments || 0) + post.replies.length)
  const group = groupOptions.find(item => item.key === post.scope)
  const audience = [...audiences, ...groupOptions].find(item => item.key === post.scope)?.label || 'Trên thiết bị này'
  const date = post.createdAt ? new Date(post.createdAt) : null
  const postLabel = post.title || `Bài viết của ${post.author}`
  const close = () => setDialog('')
  const open = name => { setPicker(''); setDialog(name) }

  async function run(action) {
    if (inFlight.current) return false
    inFlight.current = true
    setPending(true)
    setOperationError('')
    try {
      await action()
      return true
    } catch (error) {
      setOperationError(error?.name === 'QuotaExceededError' ? 'Thiết bị đã hết chỗ lưu.' : 'Không lưu được thay đổi. Hãy thử lại.')
      return false
    } finally {
      inFlight.current = false
      setPending(false)
    }
  }

  function closeReply() {
    replyTrigger.current?.focus({ preventScroll: true })
    setReply(null)
  }

  async function addComment(comment, parent) {
    await onChange({ newComment: parent ? { ...comment, parentId: parent.id, replyTo: parent.author } : comment })
    if (parent) closeReply()
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(shareInput.current.value)
      setShareStatus('Đã sao chép liên kết.')
    } catch {
      shareInput.current?.select()
      setShareStatus('Hãy sao chép liên kết đã chọn.')
    }
  }

  return (
    <article className="db-post-card" id={inDialog ? undefined : `news-${post.id}`} aria-label={postLabel}>
      {post.pinned && <div className="db-ossn-pin">Bài viết đã ghim</div>}
      <div className="db-post-head">
        <button type="button" className="db-social-avatar db-person-avatar" aria-label={`Xem hồ sơ ${post.author}`} onClick={() => onOpenPerson?.({ id: post.authorId, name: post.author, initials: post.initials })}>{post.initials}</button>
        <div className="db-post-head-text">
          <div className="db-post-author"><button type="button" className="db-person-name" onClick={() => onOpenPerson?.({ id: post.authorId, name: post.author, initials: post.initials })}>{post.author}</button>{post.department && <span className="db-post-department">{post.department}</span>}{group && <><NewsIcon name="chevron" size={16} />{onOpenGroup ? <button type="button" className="db-post-group" onClick={() => onOpenGroup(post.scope)}>{group.label}</button> : <span>{group.label}</span>}</>}{post.feeling && <span className="db-feeling-text"> · đang cảm thấy {post.feeling.toLowerCase()}</span>}</div>
          <div className="db-post-meta">{post.role && <><span>{post.role}</span><span>·</span></>}<span>{date ? date.toLocaleString('vi-VN', { dateStyle: 'short', timeStyle: 'short' }) : post.time}</span><span>·</span><span className="db-post-audience" role="img" aria-label={`Phạm vi: ${audience}`} title={`Phạm vi: ${audience}`}><NewsIcon name={post.scope === 'company' ? 'company' : post.scope === 'private' ? 'lock' : 'groups'} size={14} /></span>{post.location && <><span>·</span><span>{post.location}</span></>}{post.edited && <span>· Đã sửa</span>}</div>
        </div>
        <div className="db-options-wrap" onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setPicker(current => current === 'options' ? '' : current) }}>
          <button type="button" className="db-post-menu-btn" aria-label="Tùy chọn bài viết" aria-expanded={picker === 'options'} onClick={() => setPicker(picker === 'options' ? '' : 'options')}><NewsIcon name="more" /></button>
          {picker === 'options' && (
            <div className="db-post-options">
              <button type="button" onClick={() => { run(() => onChange({ saved: !post.saved })); setPicker('') }}>{post.saved ? 'Bỏ lưu bài viết' : 'Lưu bài viết'}</button>
              <button type="button" onClick={() => { setShareStatus(''); open('share') }}>Chia sẻ bài viết</button>
              {post.own ? (
                <>
                  {canEdit && <button type="button" onClick={() => open('edit')}>Sửa bài viết</button>}
                  {canEdit && <button type="button" onClick={() => { run(() => onChange({ pinned: !post.pinned })); setPicker('') }}>{post.pinned ? 'Bỏ ghim bài viết' : 'Ghim bài viết'}</button>}
                  {canEdit && <button type="button" onClick={() => { run(() => onChange({ featured: !post.featured })); setPicker('') }}>{post.featured ? 'Bỏ tiêu điểm' : 'Chọn tiêu điểm'}</button>}
                  {canDelete && <button type="button" onClick={() => open('delete')}>Xóa bài viết</button>}
                </>
              ) : (
                <>
                  <button type="button" onClick={() => { run(onFollow); setPicker('') }}>{following ? 'Bỏ theo dõi tác giả' : 'Theo dõi tác giả'}</button>
                  <button type="button" onClick={() => { run(() => onChange({ hidden: true })); setPicker('') }}>Ẩn bài viết</button>
                  <button type="button" onClick={() => { setReason(post.reported || ''); open('report') }}>{post.reported ? 'Xem báo cáo' : 'Báo cáo bài viết'}</button>
                </>
              )}
            </div>
          )}
        </div>
      </div>

      {(post.title || post.text) && (
        <div className="db-post-body">
          {post.title && <h3 className="db-post-title">{post.title}</h3>}
          {post.text && <div className={post.background ? 'db-post-background' : 'db-post-text'} style={backgroundStyle(post.background)}>{post.text}</div>}
        </div>
      )}
      {post.kind === 'question' && <div className="db-ossn-pin">Hỏi đáp</div>}
      {post.media && (
        <button type="button" className="db-post-media" onClick={() => open('media')} aria-label={`Xem tệp bài viết ${postLabel}`}>
          <NewsMedia media={post.media} />
          {post.media.video && <span className="db-video-play"><NewsIcon name="video" /> Xem video</span>}
        </button>
      )}
      {(likes > 0 || commentCount > 0 || post.saved) && <div className="db-post-stats">
        <span className="db-post-count">{likes > 0 && <><ReactionFace kind={post.reaction || 'like'} /> {likes}</>}</span>
        <span>{commentCount || ''}{commentCount > 0 && ' bình luận'}{post.saved && ' · Đã lưu'}</span>
      </div>}
      <div className="db-post-actions">
        <NewsReactions value={post.reaction} onChange={reaction => run(() => onChange({ reaction }))} />
        <button type="button" className="db-fb-action" onClick={() => { if (!preview && !post.commentsLoaded) run(() => onLoadComments?.(false)); input.current?.focus() }}><NewsIcon name="comment" size={18} />Bình luận</button>
      </div>
      {!preview && commentCount > 0 && !post.commentsLoaded && <button type="button" className="db-post-comments-link" disabled={pending} onClick={() => run(() => onLoadComments?.(false))}>Xem bình luận</button>}
      {comments.length > 0 && (
        <div className="db-ossn-comments">
          {comments.map(({ comment, depth }) => (
            <div className="db-post-comment" data-depth={Math.min(2, depth)} key={comment.id}>
              <button type="button" className="db-social-avatar db-person-avatar" aria-label={`Xem hồ sơ ${comment.author}`} onClick={() => onOpenPerson?.({ id: comment.authorId, name: comment.author, initials: comment.initials })}>{comment.initials}</button>
              <div className="db-comment-content">
                <div className="db-post-comment-bubble">
                  <div className="db-post-comment-author"><button type="button" className="db-person-name" onClick={() => onOpenPerson?.({ id: comment.authorId, name: comment.author, initials: comment.initials })}>{comment.author}</button></div>
                  <div className="db-post-comment-text">{comment.replyTo && <strong>{comment.replyTo} </strong>}{comment.deleted ? 'Bình luận đã được xóa' : comment.text}{comment.edited && !comment.deleted && ' · Đã sửa'}</div>
                  {post.answerId === comment.id && <strong>Người hỏi đã chọn</strong>}
                  {!comment.deleted && comment.attachment && <div className="db-comment-photo"><NewsMedia media={comment.attachment} /></div>}
                </div>
                <div className="db-comment-actions">
                {!comment.deleted && <NewsReactions compact value={comment.reaction ?? (comment.liked ? 'like' : '')}
                  onChange={reaction => run(() => onChange({ updateComment: { id: comment.id, patch: { reaction, liked: false } } }))} />}
                {!comment.deleted && (comment.canEdit !== undefined ? comment.canEdit : comment.author === person.name && canEdit) && <button type="button" className="db-reply-button"
                  onClick={() => { setEditText(comment.text); setEditComment(comment) }}>Sửa</button>}
                {!comment.deleted && (comment.canDelete !== undefined ? comment.canDelete : comment.author === person.name && canDelete) && <button type="button" className="db-reply-button"
                  onClick={() => setDeleteComment(comment)}>Xóa</button>}
                {!comment.deleted && post.kind === 'question' && post.own && canEdit && <button type="button" className="db-reply-button"
                  onClick={() => run(() => onChange({ answerId: post.answerId === comment.id ? null : comment.id }))}>
                  {post.answerId === comment.id ? 'Bỏ chọn câu trả lời' : 'Chọn câu trả lời'}
                </button>}
                <button type="button" className="db-reply-button" aria-expanded={reply?.id === comment.id} onClick={event => {
                  replyTrigger.current = event.currentTarget
                  setReply(reply?.id === comment.id ? null : comment)
                }}>Phản hồi</button>
                {(comment.authorId ? comment.authorId !== person.id : comment.author !== person.name) && <button type="button" className="db-reply-button"
                  onClick={() => { setCommentReason(''); setReportComment(comment) }}>Báo cáo</button>}
                </div>
                {reply?.id === comment.id && <NewsCommentForm person={person} replyTo={comment.author}
                  onSubmit={draft => addComment(draft, comment)} onCancel={closeReply} />}
              </div>
            </div>
          ))}
        </div>
      )}
      {!preview && post.commentsLoaded && post.commentCursor && <button type="button" className="db-post-comments-link" disabled={pending} onClick={() => run(() => onLoadComments?.(true))}>Xem thêm bình luận</button>}
      <NewsCommentForm input={input} person={person} label={`Bình luận bài viết của ${post.author}`} onSubmit={addComment} />

      {editComment && <NewsDialog title="Sửa bình luận" onClose={() => setEditComment(null)}>
        <form className="db-dialog-content" onSubmit={async event => {
          event.preventDefault()
          const updated = await run(() => onChange({ updateComment: { id: editComment.id, patch: { text: editText.trim(), edited: true } } }))
          if (updated) setEditComment(null)
        }}>
          <label htmlFor={`edit-comment-${post.id}`}>Nội dung bình luận</label>
          <textarea id={`edit-comment-${post.id}`} value={editText} onChange={event => setEditText(event.target.value)} maxLength={2000} required />
          {operationError && <p role="alert">{operationError}</p>}
          <button type="submit" disabled={pending || !editText.trim()}>Lưu thay đổi</button>
        </form>
      </NewsDialog>}
      {deleteComment && <NewsDialog title="Xóa bình luận" onClose={() => setDeleteComment(null)}>
        <div className="db-dialog-content">
          <p>Bình luận được xóa, các phản hồi vẫn được giữ trong cuộc trao đổi.</p>
          {operationError && <p role="alert">{operationError}</p>}
          <div className="db-dialog-buttons"><button type="button" onClick={() => setDeleteComment(null)}>Hủy</button>
            <button type="button" disabled={pending} onClick={async () => {
              const removed = await run(() => onChange({ updateComment: { id: deleteComment.id, patch: { text: '', attachment: null, deleted: true } } }))
              if (removed) setDeleteComment(null)
            }}>Xóa bình luận</button></div>
        </div>
      </NewsDialog>}
      {operationError && <div className="db-feed-notice" role="alert">{operationError}</div>}
      {dialog === 'edit' && <NewsPostEditor person={person} post={post} preview={preview} audienceOptions={[...audiences.filter(item => !groupOptions.some(group => group.key === item.key)), ...groupOptions]} onSave={draft => onChange({ ...draft, edited: true })} onClose={close} />}
      {dialog === 'delete' && (
        <NewsDialog title="Xóa bài viết" onClose={close}>
          <div className="db-dialog-content"><p>Bài viết sẽ bị xóa khỏi bảng tin; bình luận được giữ theo chính sách.</p>{operationError && <p role="alert">{operationError}</p>}
            <div className="db-dialog-buttons"><button type="button" onClick={close}>Hủy</button><button type="button" className="db-danger-action" disabled={pending} onClick={async () => { if (await run(onDelete)) close() }}>Xóa bài viết</button></div>
          </div>
        </NewsDialog>
      )}
      {dialog === 'media' && (
        <NewsDialog title={post.afterMedia ? 'So sánh trước–sau' : post.media.name} onClose={close} wide>
          <div className="db-preview-media">{post.afterMedia ? <NewsComparison before={post.media} after={post.afterMedia} /> : <NewsMedia media={post.media} controls />}</div>
        </NewsDialog>
      )}
      {dialog === 'share' && (
        <NewsDialog title="Chia sẻ bài viết" onClose={close}>
          <div className="db-dialog-content">
            <strong>{postLabel}</strong>
            {(preview && post.own) ? <p>Bài viết mới chỉ tồn tại trong phiên minh họa, chưa thể chia sẻ bằng liên kết.</p> : (
              <>
                {!preview && <p>Người có quyền xem bài viết mới mở được liên kết này.</p>}
                <input ref={shareInput} aria-label="Liên kết bài viết" readOnly value={new URL(`#news-${post.id}`, window.location.href).href} />
                <button type="button" onClick={copyLink}>Sao chép liên kết</button>
                {shareStatus && <p role="status">{shareStatus}</p>}
              </>
            )}
          </div>
        </NewsDialog>
      )}
      {dialog === 'report' && (
        <NewsDialog title="Báo cáo bài viết" onClose={close}>
          <div className="db-dialog-content">
            <label htmlFor={`report-${post.id}`}>Lý do báo cáo</label>
            <select id={`report-${post.id}`} value={reason} onChange={event => setReason(event.target.value)}>
              <option value="" disabled>Chọn lý do</option>
              <option>Nội dung không phù hợp</option><option>Thông tin nhạy cảm</option><option>Nội dung không chính xác</option><option>Khác</option>
            </select>
            <p>{preview ? 'Báo cáo được ghi nhận trong bản xem trước.' : 'Báo cáo sẽ được gửi để xem xét.'}</p>{operationError && <p role="alert">{operationError}</p>}
            <button type="button" disabled={!reason} onClick={async () => { if (await run(() => onChange({ reported: reason }))) close() }}>{preview ? 'Ghi nhận báo cáo' : 'Gửi báo cáo'}</button>
          </div>
        </NewsDialog>
      )}
      {reportComment && <NewsDialog title="Báo cáo bình luận" onClose={() => setReportComment(null)}>
        <div className="db-dialog-content">
          <label htmlFor={`report-comment-${reportComment.id}`}>Lý do báo cáo</label>
          <select id={`report-comment-${reportComment.id}`} value={commentReason} onChange={event => setCommentReason(event.target.value)}>
            <option value="" disabled>Chọn lý do</option>
            <option>Nội dung không phù hợp</option><option>Thông tin nhạy cảm</option><option>Nội dung không chính xác</option><option>Khác</option>
          </select>
          <p>{preview ? 'Báo cáo được ghi nhận trong bản xem trước.' : 'Báo cáo sẽ được gửi để xem xét.'}</p>
          {operationError && <p role="alert">{operationError}</p>}
          <button type="button" disabled={!commentReason || pending} onClick={async () => {
            const ok = await run(() => onChange({ reportComment: { id: reportComment.id, reason: commentReason } }))
            if (ok) setReportComment(null)
          }}>{preview ? 'Ghi nhận báo cáo' : 'Gửi báo cáo'}</button>
        </div>
      </NewsDialog>}
    </article>
  )
}
