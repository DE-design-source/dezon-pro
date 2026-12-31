import { useEffect, useState } from 'react'
import { audiences, filterPosts, isPostVisibleToMember } from '../newsfeedModel'
import useNewsfeed from '../useNewsfeed'
import * as newsfeedApi from '../newsfeedApi'
import NewsDialog from './NewsDialog'
import NewsMedia from './NewsMedia'
import PostCard from './PostCard'
import NewsComposer from './NewsComposer'
import NewsProfile from './NewsProfile'
import NewsFriends from './NewsFriends'
import NewsGroups from './NewsGroups'
import NewsIcon from './NewsIcon'
import interior from '../assets/interior-after.svg'
import blueprint from '../assets/blueprint-detail.svg'
import wood from '../assets/wood-veneer.svg'

const highlights = [
  { id: 'an-phu-before-after', category: 'Dự án', title: 'Những dấu mốc mới từ công trình', image: interior },
  { id: 'lich-nghi', category: 'Nhân sự', title: 'Cập nhật lịch nghỉ và hoạt động nội bộ' },
  { id: 'hoi-dap-chong-tham', category: 'Kỹ thuật', title: 'Chia sẻ kiến thức cùng đồng nghiệp', image: blueprint },
  { id: 'mau-son-thao-dien', category: 'Thiết kế', title: 'Cảm hứng từ những không gian mới', image: wood },
]
const modes = [{ key: 'foryou', label: 'Dành cho bạn' }, { key: 'following', label: 'Đang theo dõi' }, { key: 'latest', label: 'Mới nhất' }]
const scopes = [{ key: 'all', label: 'Tất cả' }, ...audiences]

const day = 24 * 60 * 60 * 1000

export default function NewsTab({ active, canCreate, canEdit = true, canDelete = true, person, query, onClearQuery, storageKey, preview = false, section = 'home', profile = {}, ownProfileRequest = 0, onSectionChange, onCreateEvent }) {
  const [mode, setMode] = useState('foryou')
  const [selectedPerson, setSelectedPerson] = useState(null)
  const [scope, setScope] = useState('all')
  const [savedOnly, setSavedOnly] = useState(false)
  const [openedPostId, setOpenedPostId] = useState(null)
  const [profileView, setProfileView] = useState('timeline')
  const [groupScope, setGroupScope] = useState('all')
  const [groupTab, setGroupTab] = useState('groups')
  const [notice, setNotice] = useState(null)
  const [now, setNow] = useState(Date.now)
  const [profileInfo, setProfileInfo] = useState(null)
  const [searchState, setSearchState] = useState({ loading: false, error: false, posts: [] })
  const [searchAttempt, setSearchAttempt] = useState(0)
  const [pageLoading, setPageLoading] = useState(false)
  const [groupPageData, setGroupPageData] = useState({ key: '', posts: [], nextCursor: null, loading: false, error: false })
  const { feed, save, loadError, retry } = useNewsfeed(storageKey, preview, person)
  const loaded = !!feed
  const posts = feed?.posts || []
  const followed = new Set(feed?.followed)
  const groups = feed?.groups || []
  const memberships = feed?.memberships || {}
  const groupAudiences = groups.filter(group => ['member', 'owner'].includes(memberships[group.key]))
  const availableAudiences = [audiences[0], ...(preview ? audiences.filter(item => item.key === 'qs') : []), ...groupAudiences]
  const searchActive = !preview && !!query.trim()
  const selectedFeedKey = !preview && section === 'groups' && groupTab === 'posts' && groupScope !== 'all' ? groupScope : !preview && section === 'home' && savedOnly ? 'saved' : ''
  const sourcePosts = selectedFeedKey && groupPageData.key === selectedFeedKey ? groupPageData.posts.map(post => posts.find(item => item.id === post.id) || post) : selectedFeedKey ? [] : posts
  const accessiblePosts = (searchActive ? searchState.posts.map(post => posts.find(item => item.id === post.id) || post) : sourcePosts).filter(post => isPostVisibleToMember(post, groups, memberships))
  const activeGroup = groups.find(group => group.key === groupScope)
  const canViewGroup = groupScope === 'all' || ['member', 'owner'].includes(memberships[groupScope])
  const openedPost = [...accessiblePosts, ...(feed?.highlights || [])].find(post => post.id === openedPostId && !post.hidden)
  const home = section === 'home'
  const profilePage = section === 'profile'
  const profilePerson = selectedPerson || person
  const viewingOwn = !selectedPerson
  const groupPage = section === 'groups'
  const profilePhotos = profilePage && profileView === 'photos'
  const visiblePosts = filterPosts(accessiblePosts.filter(post => {
    if (post.expiresAt) return false
    if (section === 'videos') return !!post.media?.video
    if (groupPage) return canViewGroup && groups.some(group => group.key === post.scope && ['member', 'owner'].includes(memberships[group.key]))
    if (profilePage) return (viewingOwn ? post.own : (preview ? post.author === profilePerson.name : !!profilePerson.id && post.authorId === profilePerson.id)) && (!profilePhotos || (post.media && !post.media.video))
    return true
  }), { mode: home ? mode : 'latest', scope: home ? scope : groupPage ? groupScope : 'all', followed, query, savedOnly: home && savedOnly })
  const featured = !preview && Array.isArray(feed?.highlights) ? feed.highlights : accessiblePosts.filter(post => !post.hidden && !post.expiresAt && now - post.createdAt < 7 * day).slice(0, 4)

  useEffect(() => {
    if (!selectedFeedKey || (selectedFeedKey !== 'saved' && !canViewGroup)) return
    const controller = new AbortController()
    const key = selectedFeedKey
    setGroupPageData({ key, posts: [], nextCursor: null, loading: true, error: false })
    newsfeedApi.loadFeedPage({ ...(key === 'saved' ? { scope: 'saved' } : { groupId: key }), signal: controller.signal }).then(async page => {
      if (controller.signal.aborted) return
      await save(current => current ? { ...current, posts: [...new Map([...page.posts, ...current.posts].map(post => [post.id, post])).values()].sort((a, b) => b.createdAt - a.createdAt) } : current)
      if (!controller.signal.aborted) setGroupPageData({ key, ...page, loading: false, error: false })
    }, error => {
      if (!controller.signal.aborted && error?.name !== 'AbortError' && error?.name !== 'QsAbortError') setGroupPageData({ key, posts: [], nextCursor: null, loading: false, error: true })
    })
    return () => controller.abort()
  }, [selectedFeedKey, canViewGroup])

  async function loadMorePosts() {
    if (pageLoading) return
    const key = selectedFeedKey
    const cursor = searchActive ? searchState.nextCursor : key ? groupPageData.nextCursor : feed.nextCursor
    if (!cursor) return
    setPageLoading(true)
    try {
      const page = searchActive ? await newsfeedApi.searchPosts(query.trim(), { cursor }) : await newsfeedApi.loadFeedPage({ cursor, ...(key === 'saved' ? { scope: 'saved' } : key ? { groupId: key } : {}) })
      if (searchActive) setSearchState(current => ({ ...current, posts: [...new Map([...current.posts, ...page.posts].map(post => [post.id, post])).values()], nextCursor: page.nextCursor }))
      else if (key) {
        await save(current => ({ ...current, posts: [...new Map([...page.posts, ...current.posts].map(post => [post.id, post])).values()].sort((a, b) => b.createdAt - a.createdAt) }))
        setGroupPageData(current => current.key === key ? { ...current, posts: [...new Map([...current.posts, ...page.posts].map(post => [post.id, post])).values()], nextCursor: page.nextCursor } : current)
      }
      else await save(current => ({ ...current, posts: [...new Map([...current.posts, ...page.posts].map(post => [post.id, post])).values()], nextCursor: page.nextCursor }))
    } catch { setNotice({ text: 'Không tải được bài viết tiếp theo. Hãy thử lại.' }) }
    finally { setPageLoading(false) }
  }

  async function loadComments(post, more = false) {
    const result = await newsfeedApi.loadCommentsPage(post.id, { cursor: more ? post.commentCursor : null })
    const update = item => item.id === post.id ? { ...item,
      replies: more ? [...new Map([...(item.replies || []), ...result.comments].map(comment => [comment.id, comment])).values()] : result.comments,
      commentCount: result.total, commentsLoaded: true, commentCursor: result.nextCursor,
    } : item
    await save(current => ({ ...current, posts: (current.posts.some(item => item.id === post.id) ? current.posts : [post, ...current.posts]).map(update) }))
    setGroupPageData(current => ({ ...current, posts: current.posts.map(update) }))
  }

  useEffect(() => { if (section !== 'profile') setSelectedPerson(null) }, [section])
  useEffect(() => { setSelectedPerson(null); setProfileView('timeline') }, [ownProfileRequest])

  useEffect(() => {
    if (preview || !profilePage || !profilePerson?.id) { setProfileInfo(null); return }
    let active = true
    newsfeedApi.loadProfile(profilePerson.id).then(info => { if (active) setProfileInfo(info) }, () => { if (active) setProfileInfo(null) })
    return () => { active = false }
  }, [preview, profilePage, profilePerson?.id, ownProfileRequest, feed?.friends]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (preview || !query.trim()) { setSearchState({ loading: false, error: false, posts: [] }); return }
    const controller = new AbortController()
    let alive = true
    setSearchState(state => ({ ...state, loading: true, error: false }))
    newsfeedApi.searchPosts(query.trim(), { signal: controller.signal }).then(found => {
      if (alive) setSearchState({ loading: false, error: false, posts: found.posts, nextCursor: found.nextCursor })
    }, error => {
      if (!alive || error?.name === 'QsAbortError' || error?.name === 'AbortError') return
      setSearchState({ loading: false, error: true, posts: [] })
    })
    return () => { alive = false; controller.abort() }
  }, [preview, query, searchAttempt])

  useEffect(() => {
    if (!active) return
    const timer = window.setInterval(() => setNow(Date.now()), 30_000)
    return () => window.clearInterval(timer)
  }, [active])

  useEffect(() => {
    if (!active || !loaded) return
    function openLinkedPost() {
      const target = window.location.hash.slice(1)
      if (target.startsWith('news-group-')) {
        const gid = decodeURIComponent(target.slice('news-group-'.length))
        if (groups.some(group => group.key === gid)) showGroup(gid)
        return
      }
      if (target.startsWith('news-')) document.getElementById(target)?.scrollIntoView({ block: 'start' })
    }
    openLinkedPost()
    window.addEventListener('hashchange', openLinkedPost)
    return () => window.removeEventListener('hashchange', openLinkedPost)
  }, [active, loaded, groups]) // eslint-disable-line react-hooks/exhaustive-deps

  function resetFilters(nextMode = 'latest') {
    setMode(nextMode)
    setScope('all')
    setSavedOnly(false)
    onClearQuery()
  }

  function showGroup(group) {
    onClearQuery()
    setGroupScope(group)
    setGroupTab('posts')
    onSectionChange?.('groups')
  }


  async function publish(draft) {
    if (!preview) {
      const post = await newsfeedApi.createPost(draft, person)
      await save(current => ({ ...current, posts: [post, ...current.posts], draft: null }))
      if (post.scope !== 'company') setGroupPageData(current => current.key === post.scope ? { ...current, posts: [post, ...current.posts.filter(item => item.id !== post.id)] } : current)
      resetFilters()
      setNow(Date.now())
      setNotice({ text: 'Đã đăng bài viết.' })
      return
    }
    const createdAt = Date.now()
    const post = {
      ...draft,
      id: crypto.randomUUID(),
      own: true,
      author: person.name,
      role: person.role, department: person.department,
      initials: person.initials,
      createdAt,
      expiresAt: draft.kind === 'story' ? createdAt + day : null,
      replies: [],
    }
    await save(current => ({ ...current, posts: [post, ...current.posts], draft: current.draft?.scope && current.draft.scope !== draft.scope ? current.draft : null }))
    resetFilters()
    setNow(createdAt)
    setNotice({ text: post.expiresAt ? 'Đã lưu tin 24 giờ.' : 'Đã lưu bài vào bảng tin.' })
  }

  async function keepDraft(draft) {
    if (preview) return save(current => ({ ...current, draft }))
    if (!draft.id && !draft.text.trim() && !draft.media && !draft.location && !draft.feeling && !draft.background) return
    const stored = await newsfeedApi.saveDraft(draft)
    return save(current => ({ ...current, draft: stored }))
  }

  async function changePost(post, { newComment, updateComment, ...patch }) {
    if (!preview) {
      if (!feed.posts.some(item => item.id === post.id)) await save(current => ({ ...current, posts: [post, ...current.posts].sort((a, b) => b.createdAt - a.createdAt) }))
      if (newComment) {
        const created = await newsfeedApi.createComment(post.id, newComment, newComment.parentId || null)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, replies: [...(item.replies || []), created], commentCount: (item.commentCount || 0) + 1 } : item) }))
        return
      }
      if (updateComment) {
        const target = (post.replies || []).find(comment => comment.id === updateComment.id) || null
        const p = updateComment.patch || {}
        if ('reaction' in p) {
          const summary = await newsfeedApi.setCommentReaction(updateComment.id, p.reaction)
          await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? {
            ...item, replies: (item.replies || []).map(comment => comment.id === updateComment.id ? { ...comment, reaction: summary.mine, likes: summary.total, reactions: summary } : comment),
          } : item) }))
          return
        }
        if (p.deleted) {
          await newsfeedApi.updateComment(updateComment.id, p, target)
          await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, commentCount: Math.max(0, (item.commentCount || 0) - 1), replies: item.replies.map(comment => comment.id === updateComment.id ? { ...comment, deleted: true, text: '', attachment: null } : comment) } : item) }))
          return
        }
        if (p.text !== undefined) {
          const updated = await newsfeedApi.updateComment(updateComment.id, p, target)
          await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? {
            ...item, replies: (item.replies || []).map(comment => comment.id === updateComment.id ? updated : comment),
          } : item) }))
          return
        }
        throw new Error('Thao tác bình luận chưa hỗ trợ.')
      }
      if ('reaction' in patch) {
        const summary = await newsfeedApi.setPostReaction(post.id, patch.reaction)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? {
          ...item, reaction: summary.mine, likes: Math.max(0, Number(summary.total) - (summary.mine ? 1 : 0)), reactions: summary,
        } : item) }))
        return
      }
      if ('answerId' in patch) {
        const updated = await newsfeedApi.setPostAnswer(post.id, patch.answerId)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, answerId: updated.answerId || null, version: updated.version || item.version } : item) }))
        return
      }
      if ('saved' in patch) {
        const res = await newsfeedApi.savePost(post.id, patch.saved)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, saved: !!res.saved } : item) }))
        return
      }
      if ('hidden' in patch) {
        await newsfeedApi.hidePost(post.id, !!patch.hidden)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, hidden: !!patch.hidden } : item) }))
        if (patch.hidden) setNotice({ text: 'Đã ẩn bài viết.', undo: () => changePost(post, { hidden: false }) })
        return
      }
      if (patch.reported) {
        await newsfeedApi.reportPost(post.id, patch.reported)
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? { ...item, reported: patch.reported } : item) }))
        setNotice({ text: 'Đã gửi báo cáo bài viết.' })
        return
      }
      if (patch.reportComment) {
        await newsfeedApi.reportComment(patch.reportComment.id, patch.reportComment.reason)
        setNotice({ text: 'Đã gửi báo cáo bình luận.' })
        return
      }
      if ('pinned' in patch || 'featured' in patch) {
        const field = 'pinned' in patch ? 'pinned' : 'featured'
        const updated = await newsfeedApi.setPostFlag(post.id, field, !!patch[field], post)
        const highlights = await newsfeedApi.loadHighlights().catch(() => feed?.highlights || [])
        await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? updated : item), highlights }))
        return
      }
      const updated = await newsfeedApi.updatePost(post, patch)
      await save(current => ({ ...current, posts: current.posts.map(item => item.id === post.id ? updated : item) }))
      return
    }
    await save(current => {
      if (!current.posts.some(item => item.id === post.id)) throw new Error('Bài viết đã bị xóa.')
      return { ...current, posts: current.posts.map(item => item.id === post.id ? {
        ...item, ...patch,
        ...(newComment ? { replies: [...item.replies, newComment] } : {}),
        ...(updateComment && updateComment.id !== 'original' ? { replies: item.replies.map(comment => comment.id === updateComment.id ? { ...comment, ...updateComment.patch } : comment) } : {}),
        ...(updateComment && updateComment.id === 'original' && item.comment ? { comment: { ...item.comment, ...updateComment.patch } } : {}),
      } : item) }
    })
    if (patch.hidden) setNotice({ text: 'Đã ẩn bài viết.', undo: () => changePost(post, { hidden: false }) })
    if (patch.reported) setNotice({ text: 'Đã ghi nhận báo cáo trong bản xem trước.' })
    if (patch.reportComment) setNotice({ text: 'Đã ghi nhận báo cáo bình luận trong bản xem trước.' })
  }

  async function toggleFollow(post) {
    const key = preview ? post.author : post.authorId
    if (!key) throw new Error('Không tìm thấy tài khoản để theo dõi.')
    const follow = !followed.has(key)
    if (!preview) await newsfeedApi.followUser(key, follow)
    await save(current => ({ ...current, followed: follow ? [...current.followed, key] : current.followed.filter(id => id !== key) }))
    setNotice({ text: follow ? `Đang theo dõi ${post.author}.` : `Đã bỏ theo dõi ${post.author}.` })
  }

  async function deletePost(post) {
    if (!preview) await newsfeedApi.deletePost(post.id)
    await save(current => ({ ...current, posts: current.posts.filter(item => item.id !== post.id) }))
    setGroupPageData(current => ({ ...current, posts: current.posts.filter(item => item.id !== post.id) }))
    setSearchState(current => ({ ...current, posts: current.posts.filter(item => item.id !== post.id) }))
    setNotice({ text: 'Đã xóa bài khỏi bảng tin.' })
  }

  if (!active) return null
  if (!storageKey && !preview) return <div className="db-social-empty">Chọn một công ty để mở bảng tin.</div>
  if (!feed || loadError) return (
    <div className="db-social-empty" role="status">
      {loadError ? <><span>Không đọc được bảng tin.</span><button type="button" onClick={retry}>Thử lại</button></> : 'Đang tải bảng tin…'}
    </div>
  )

  const people = new Map()
  for (const item of feed.directory || []) {
    const key = preview ? item.name : item.id
    if (key && (preview ? item.name !== person.name : item.id !== person.id)) people.set(key, { ...item })
  }
  for (const post of posts) {
    const key = preview ? post.author : post.authorId
    if (!post.own && key) {
      const existing = people.get(key)
      people.set(key, { ...existing, name: post.author, id: post.authorId || existing?.id, initials: post.initials || existing?.initials, role: existing?.role || post.role, department: existing?.department || post.department })
    }
    for (const comment of post.replies || []) {
      const commentKey = preview ? comment.author : comment.authorId
      if (commentKey && commentKey !== (preview ? person.name : person.id) && !people.has(commentKey)) people.set(commentKey, { name: comment.author, id: comment.authorId || null, initials: comment.initials, role: comment.role, department: comment.department })
    }
  }
  const friends = feed.friends || {}
  function openPerson(target) {
    const key = preview ? target.name : target.id
    if (!key) { setNotice({ text: 'Không tìm thấy tài khoản.' }); return }
    if (key === (preview ? person.name : person.id)) setSelectedPerson(null)
    else setSelectedPerson(people.get(key) || target)
    setProfileView('timeline')
    onClearQuery()
    setOpenedPostId(null)
    onSectionChange?.('profile')
  }
  async function changeFriend(key, status) {
    if (!preview) {
      if (!key) throw new Error('Không tìm thấy tài khoản.')
      const current = friends[key] || ''
      if (status === 'pending') await newsfeedApi.sendFriendRequest(key)
      else if (status === 'friends') await newsfeedApi.acceptFriendRequest(key)
      else if (status === '') {
        if (current === 'friends') await newsfeedApi.unfriend(key)
        else if (current === 'incoming') await newsfeedApi.rejectFriendRequest(key)
        else if (current === 'pending') await newsfeedApi.cancelFriendRequest(key)
        else if (current === 'blocked') await newsfeedApi.unblockUser(key)
        else return
      }
      const next = await newsfeedApi.loadFeed()
      await save(() => next)
      return
    }
    await save(current => ({ ...current, friends: { ...(current.friends || {}), [key]: status } }))
  }
  async function toggleFriend(key) {
    try { await changeFriend(key, friends[key] === 'pending' ? '' : 'pending') }
    catch { setNotice({ text: 'Không lưu được lời mời. Hãy thử lại.' }) }
  }

  function renderPost(post, inDialog = false) {
    return <PostCard key={post.id} post={post} person={person} preview={preview} canEdit={canEdit} canDelete={canDelete}
      groupOptions={groups} inDialog={inDialog} onLoadComments={preview ? undefined : more => loadComments(post, more)} onOpenPerson={openPerson} onOpenGroup={onSectionChange ? showGroup : undefined} following={followed.has(preview ? post.author : post.authorId)} onFollow={() => toggleFollow(post)}
      onChange={async patch => {
        await changePost(post, patch)
        if (inDialog && patch.hidden) setOpenedPostId(null)
      }} onDelete={async () => {
        await deletePost(post)
        if (inDialog) setOpenedPostId(null)
      }} />
  }

  const shownProfile = viewingOwn ? profile : (profileInfo ? {
    ...profile,
    username: profileInfo.username,
    role: [profileInfo.jobTitle, profileInfo.orgUnit, profileInfo.department].filter(Boolean).join(' · '),
  } : { role: [profilePerson.role, profilePerson.department].filter(Boolean).join(' · ') })
  const shownFriendStatus = friends[preview ? profilePerson.name : profilePerson.id] || (profileInfo && !viewingOwn ? profileInfo.friendStatus : undefined)
  const introRole = viewingOwn ? profilePerson.role : (profileInfo?.jobTitle || profilePerson.role)
  const introDept = viewingOwn ? profilePerson.department : (profileInfo?.orgUnit || profileInfo?.department || profilePerson.department)

  return (
    <div className="db-view db-social">
      {profilePage && <NewsProfile person={profilePerson} profile={shownProfile} own={viewingOwn} friendStatus={shownFriendStatus} onFriend={() => toggleFriend(preview ? profilePerson.name : profilePerson.id)} onFriendChange={status => changeFriend(preview ? profilePerson.name : profilePerson.id, status)} view={profileView} onView={setProfileView} />}
      {groupPage && <nav className="db-group-main-tabs" aria-label="Điều hướng nhóm">
        <button type="button" aria-pressed={groupTab === 'groups'} onClick={() => setGroupTab('groups')}>Nhóm</button>
        <button type="button" aria-pressed={groupTab === 'posts'} onClick={() => { setGroupScope('all'); setGroupTab('posts') }}>Bài đăng của nhóm</button>
      </nav>}
      {groupPage && groupTab === 'groups' && <NewsGroups groups={groups} memberships={memberships} selected={groupScope} onSelect={showGroup} onCompany={() => { resetFilters(); setScope('company'); onSectionChange?.('home') }}
        preview={preview}
        onRefresh={async () => {
          if (preview) return
          const next = await newsfeedApi.loadFeed()
          await save(() => next)
        }}
        onChange={async (key, status) => {
          if (!preview) {
            if (!status) await newsfeedApi.leaveGroup(key)
            else await newsfeedApi.joinGroup(key)
            const next = await newsfeedApi.loadFeed()
            await save(() => next)
            if (!status && groupScope === key) setGroupScope('all')
            return
          }
          await save(current => ({ ...current, memberships: { ...(current.memberships || {}), [key]: status } }))
          if (!status && groupScope === key) setGroupScope('all')
        }}
        onCreate={async group => {
          if (!preview) {
            const created = await newsfeedApi.createGroup(group)
            const next = await newsfeedApi.loadFeed()
            await save(() => next)
            setGroupScope(created.key)
            setGroupTab('posts')
            return
          }
          await save(current => ({ ...current, groups: [...(current.groups || []), group], memberships: { ...(current.memberships || {}), [group.key]: 'owner' } }))
          setGroupScope(group.key)
          setGroupTab('posts')
        }} />}
      {section === 'videos' && <section className="db-highlights"><div className="db-social-heading"><h2>Video</h2></div></section>}
      {groupPage && groupTab === 'posts' && activeGroup && <div className="db-group-current">
        <strong>{activeGroup.label}</strong><span>{canViewGroup ? 'Bài viết trong nhóm' : 'Tham gia nhóm để xem bài viết.'}</span>
        <button type="button" onClick={() => setGroupScope('all')}>Xem tất cả</button>
      </div>}
      {groupPage && groupTab === 'posts' && activeGroup && canViewGroup && canCreate && <NewsComposer person={person} onPublish={publish} preview={preview} defaultScope={groupScope} audienceOptions={availableAudiences} draft={feed.draft?.scope === groupScope ? feed.draft : null} onCreateEvent={onCreateEvent}
        onKeepDraft={keepDraft} />}
      {home && <>
      <section className="db-highlights" aria-labelledby="db-highlights-title">
        <div className="db-social-heading"><h2 id="db-highlights-title"><NewsIcon name="sparkle" size={16} /> Tiêu điểm tuần này</h2></div>
        {preview ? <div className="db-highlights-list">{highlights.filter(item => accessiblePosts.some(post => post.id === item.id && !post.hidden)).map(item => (
          <button type="button" key={item.id} onClick={() => setOpenedPostId(item.id)} className={`db-highlight${item.image ? ' has-image' : ''}`} style={item.image ? { backgroundImage: `linear-gradient(0deg, rgba(11,37,69,.9), rgba(11,37,69,.05)), url(${item.image})` } : undefined}>
            {!item.image && <NewsIcon name="calendar" size={20} />}<div><span>{item.category}</span><strong>{item.title}</strong></div>
          </button>
        ))}</div> : featured.length ? <div className="db-highlights-list">{featured.map(post => {
          const cover = post.media && !post.media.video ? (post.afterMedia?.src || post.media.src) : ''
          return (
            <button type="button" className={`db-highlight${cover ? ' has-image' : ''}`} key={post.id} onClick={() => setOpenedPostId(post.id)}
              style={cover ? { backgroundImage: `linear-gradient(0deg, rgba(11,37,69,.9), rgba(11,37,69,.05)), url("${cover}")` } : undefined}>
              <span>{post.author}</span><strong>{post.text || post.media?.name || 'Bài viết có ảnh'}</strong>
            </button>
          )
        })}</div> : <p className="db-events-note">Chưa có bài trong tuần này.</p>}
      </section>

      {canCreate && <NewsComposer person={person} onPublish={publish} preview={preview} audienceOptions={availableAudiences} draft={feed.draft} onCreateEvent={onCreateEvent}
        onKeepDraft={keepDraft} />}

      <section className="db-feed-filters" aria-label="Bộ lọc bảng tin">
        <div className="db-scope-list" aria-label="Phạm vi xem">
          {(preview ? [scopes[0], ...availableAudiences] : scopes.slice(0, 1)).map(item => <button type="button" key={item.key} className={scope === item.key ? 'active' : ''} aria-pressed={scope === item.key} onClick={() => setScope(item.key)}>{item.label}</button>)}
          <button type="button" className={savedOnly ? 'active' : ''} aria-pressed={savedOnly} onClick={() => { setSavedOnly(!savedOnly); setMode('foryou'); setScope('all'); onClearQuery() }}>Đã lưu</button>
        </div>
      </section>

      </>}
      {openedPost && <NewsDialog title="Bài viết" onClose={() => setOpenedPostId(null)} wide>
        <div className="db-social db-social-posts db-opened-post">{renderPost(openedPost, true)}</div>
      </NewsDialog>}

      {notice && (
        <div className="db-feed-notice">
          <span role="status">{notice.text}</span>
          {notice.undo && <button type="button" onClick={async () => { try { await notice.undo(); setNotice(null) } catch { setNotice({ text: 'Không hoàn tác được. Hãy thử lại.', undo: notice.undo }) } }}>Hoàn tác</button>}
          <button type="button" aria-label="Đóng thông báo" onClick={() => setNotice(null)}>×</button>
        </div>
      )}
      <div className={profilePage ? 'db-profile-layout' : undefined}>
      {profilePage && profileView === 'timeline' && <aside className="db-profile-side">
        {viewingOwn ? <section className="db-profile-module">
          <div className="db-profile-module-title"><strong>Đang theo dõi</strong><button type="button" onClick={() => setProfileView('following')}>Xem tất cả</button></div>
          {followed.size ? <div className="db-profile-people">{Array.from(followed, id => { const target = people.get(id); return target ? <button type="button" key={id} onClick={() => openPerson(target)}><span className="db-social-avatar">{target.initials}</span><small>{target.name}</small></button> : null })}</div> : <p>Chưa theo dõi đồng nghiệp nào.</p>}
        </section> : <section className="db-profile-module db-profile-intro">
          <div className="db-profile-module-title"><strong>Giới thiệu</strong></div>
          {introRole && <p><NewsIcon name="user" size={16} />{introRole}</p>}
          {introDept && <p><NewsIcon name="groups" size={16} />{introDept}</p>}
          {!introRole && !introDept && <p>Chưa có thông tin giới thiệu.</p>}
        </section>}
        <section className="db-profile-module">
          <div className="db-profile-module-title"><strong>Ảnh</strong><button type="button" onClick={() => setProfileView('photos')}>Xem tất cả</button></div>
          <div className="db-profile-album">{accessiblePosts.filter(post => (viewingOwn ? post.own : (preview ? post.author === profilePerson.name : !!profilePerson.id && post.authorId === profilePerson.id)) && !post.hidden && !post.expiresAt && post.media && !post.media.video).slice(0, 6).map(post => (
            <button type="button" key={post.id} aria-label={`Mở ảnh ${post.media.name}`} onClick={() => setOpenedPostId(post.id)}><NewsMedia media={post.afterMedia || post.media} /></button>
          ))}</div>
        </section>
      </aside>}
      <div className="db-profile-wall">
      {profilePage && viewingOwn && profileView === 'timeline' && canCreate && <NewsComposer person={person} onPublish={publish} preview={preview} audienceOptions={availableAudiences} draft={feed.draft} onCreateEvent={onCreateEvent}
        onKeepDraft={keepDraft} />}
      {groupPage && groupTab === 'groups' ? null : section === 'friends' ? (
        <NewsFriends people={Array.from(people.values())} friends={friends} onOpenPerson={openPerson} onChange={changeFriend} />
      ) : profilePage && viewingOwn && profileView === 'following' ? (
        <div className="db-highlights db-profile-followed">
          {followed.size ? Array.from(followed, id => <div key={id}><NewsIcon name="user" />{people.get(id)?.name || 'Đồng nghiệp'}</div>) : <p>Chưa theo dõi đồng nghiệp nào.</p>}
        </div>
      ) : profilePhotos && visiblePosts.length ? (
        <div className="db-profile-photos">
          {visiblePosts.map(post => <button type="button" key={post.id} aria-label={`Mở ảnh ${post.media.name}`} onClick={() => setOpenedPostId(post.id)}>
            <NewsMedia media={post.afterMedia || post.media} />
          </button>)}
        </div>
      ) : (
        <div className="db-social-posts">
          {searchActive && searchState.loading && <div className="db-social-empty" role="status">Đang tìm bài viết…</div>}
          {searchActive && searchState.error && <div className="db-social-empty" role="alert">
            <strong>Không tìm được bài viết.</strong>
            <button type="button" onClick={() => setSearchAttempt(value => value + 1)}>Thử lại</button>
          </div>}
          {!searchState.loading && !searchState.error && visiblePosts.map(post => renderPost(post))}
          {!preview && (searchActive ? searchState.nextCursor : selectedFeedKey ? groupPageData.nextCursor : feed.nextCursor) && <button type="button" className="db-calendar-link" disabled={pageLoading} onClick={loadMorePosts}>{pageLoading ? 'Đang tải…' : 'Xem thêm bài viết'}</button>}
          {selectedFeedKey && groupPageData.error && <div role="alert">Không tải được bài viết. Hãy thử mở lại mục này.</div>}
          {!searchState.loading && !searchState.error && !(selectedFeedKey && groupPageData.loading) && visiblePosts.length === 0 && (
            <div className="db-social-empty">
              <strong>{home && savedOnly ? 'Chưa có bài viết đã lưu' : groupPage ? 'Chưa có bài trong nhóm'
                : section === 'videos' ? 'Chưa có video' : profilePhotos ? 'Chưa có ảnh' : 'Chưa có bài viết phù hợp'}</strong>
              {home && <><span>{mode === 'following' ? 'Theo dõi tác giả từ menu trên bài viết để xem bài của họ tại đây.' : 'Thử bỏ bộ lọc để xem các bài viết khác.'}</span>
                <button type="button" onClick={() => resetFilters()}>Xem bài mới nhất</button></>}
            </div>
          )}
        </div>
      )}
      </div>
      </div>
    </div>
  )
}
