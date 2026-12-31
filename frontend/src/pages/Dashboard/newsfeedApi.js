import { API_BASE, readToken, readViewAs, request, requestForm } from '../QS/api/http'

const accessCache = new Map()
let accessContext = ''

function absoluteUrl(path) {
  if (!path) return ''
  if (/^https?:\/\//i.test(path)) return path
  return `${API_BASE}${path}`
}

function initials(name) {
  return String(name || '').trim().split(/\s+/).slice(-2).map(part => part[0] || '').join('').toUpperCase()
}

export async function mediaAccess(id, force = false) {
  const context = `${readToken()}\n${readViewAs()}`
  if (context !== accessContext) { accessCache.clear(); accessContext = context }
  const now = Date.now()
  const hit = accessCache.get(String(id))
  if (!force && hit && hit.expiresAt - now > 30_000) return hit.url
  const res = await request('POST', `/newsfeed/media/${id}/access`)
  const url = absoluteUrl(res?.url || '')
  const expiresAt = res?.expiresAt ? Date.parse(res.expiresAt) : now + 5 * 60_000
  if (url) accessCache.set(String(id), { url, expiresAt })
  return url
}

async function mapMedia(media) {
  if (!media) return null
  let src = ''
  try { src = await mediaAccess(media.id) } catch { src = '' }
  return {
    id: media.id,
    name: media.fileName || media.name || 'media',
    video: media.kind === 'video' || media.mime?.startsWith('video/'),
    mime: media.mime || '',
    width: media.width || null,
    height: media.height || null,
    role: media.role || '',
    position: media.position ?? 0,
    src,
  }
}

async function mapComment(comment) {
  const name = comment.author?.name || ''
  let attachment = null
  if (comment.media?.length) attachment = await mapMedia(comment.media[0])
  const mine = comment.reaction ?? comment.reactions?.mine ?? null
  const total = comment.reactions?.total ?? comment.likes ?? 0
  return {
    id: comment.id,
    parentId: comment.parentId || null,
    author: name,
    authorId: comment.author?.id || null,
    initials: initials(name),
    text: comment.deleted ? '' : (comment.body || ''),
    deleted: !!comment.deleted,
    edited: !!comment.edited,
    createdAt: comment.createdAt ? Date.parse(comment.createdAt) : Date.now(),
    version: comment.version || 1,
    reaction: mine,
    likes: total,
    reactions: comment.reactions || null,
    canEdit: comment.canEdit,
    canDelete: comment.canDelete,
    own: !!(comment.canEdit || comment.canDelete),
    attachment,
  }
}

async function mapPost(post, comments = []) {
  const author = post.author?.name || ''
  const mediaList = await Promise.all((post.media || []).map(mapMedia))
  let media = null
  let afterMedia = null
  if (post.kind === 'comparison') {
    media = mediaList.find(item => item?.role === 'before') || mediaList[0] || null
    afterMedia = mediaList.find(item => item?.role === 'after') || mediaList[1] || null
  } else {
    media = mediaList[0] || null
  }
  const mine = post.reaction ?? post.reactions?.mine ?? null
  const total = post.reactions?.total ?? post.likes ?? 0
  return {
    id: post.id,
    author,
    authorId: post.author?.id || null,
    initials: initials(author),
    own: !!(post.canEdit || post.canDelete),
    scope: post.audience?.type === 'group' ? String(post.audience.id || 'company') : 'company',
    title: post.title || '',
    text: post.body || '',
    kind: post.kind || 'post',
    background: post.background || '',
    location: post.location || '',
    feeling: post.feeling || '',
    media,
    afterMedia,
    likes: Math.max(0, Number(total) - (mine ? 1 : 0)),
    reaction: mine,
    reactions: post.reactions || null,
    saved: !!post.saved,
    pinned: !!post.pinned,
    featured: !!post.featured,
    edited: !!post.edited,
    createdAt: post.createdAt ? Date.parse(post.createdAt) : Date.now(),
    comments: 0,
    commentCount: Number(post.commentCount || 0),
    commentsLoaded: comments.length > 0,
    commentCursor: null,
    replies: comments,
    answerId: post.answerId || null,
    version: post.version || 1,
    status: post.status || 'published',
  }
}

function mapGroup(group) {
  return {
    key: String(group.id),
    label: group.name || '',
    description: group.description || '',
    privacy: group.joinPolicy === 'approval' ? 'approval' : 'open',
    role: group.role || null,
    membership: group.membership || 'none',
    requestStatus: group.requestStatus || null,
    canManage: !!group.canManage,
    canCreatePost: !!group.canCreatePost,
    version: group.version || 1,
  }
}

function mapFriendStatus(status) {
  switch (status) {
    case 'friends': return 'friends'
    case 'incoming': return 'incoming'
    case 'outgoing': return 'pending'
    case 'blocked-by-self':
    case 'blocked-by-other': return 'blocked'
    case 'unavailable': return 'unavailable'
    case 'self': return 'self'
    default: return ''
  }
}

function mapPerson(person) {
  const name = person.name || person.username || ''
  return {
    id: person.id || null,
    name,
    username: person.username || '',
    initials: initials(name),
    role: person.jobTitle || '',
    department: person.orgUnit || person.department || '',
  }
}

async function fetchFriendsData(signal) {
  const [dirRes, friendsRes, reqRes, blocksRes] = await Promise.all([
    request('GET', '/newsfeed/directory', { signal }).catch(() => ({ people: [] })),
    request('GET', '/newsfeed/friends', { signal }).catch(() => ({ friends: [] })),
    request('GET', '/newsfeed/friend-requests', { signal }).catch(() => ({ incoming: [], outgoing: [] })),
    request('GET', '/newsfeed/blocks', { signal }).catch(() => ({ blocks: [] })),
  ])
  const directory = (dirRes?.people || []).map(person => ({
    id: person.id,
    name: person.name || person.username || '',
    username: person.username || '',
    initials: initials(person.name || person.username || ''),
    role: '',
    department: person.department || '',
  }))
  const friends = {}
  for (const item of friendsRes?.friends || []) if (item.id) friends[item.id] = 'friends'
  for (const item of reqRes?.incoming || []) if (item.id) friends[item.id] = 'incoming'
  for (const item of reqRes?.outgoing || []) if (item.id) friends[item.id] = 'pending'
  for (const item of blocksRes?.blocks || []) if (item.id) friends[item.id] = 'blocked'
  return { directory, friends }
}

export async function loadFriends() {
  return fetchFriendsData()
}

export async function searchPosts(q, { cursor, signal } = {}) {
  const res = await request('GET', '/newsfeed/search', { query: { q, limit: 50, ...(cursor ? { cursor } : {}) }, signal })
  return { posts: await Promise.all((res?.posts || []).map(post => mapPost(post))), nextCursor: res?.nextCursor || null }
}

export async function loadHighlights({ signal } = {}) {
  const res = await request('GET', '/newsfeed/highlights', { signal })
  return Promise.all((res?.posts || []).map(post => mapPost(post)))
}

export async function setPostFlag(postId, field, value, existing) {
  const path = field === 'pinned' ? `/newsfeed/posts/${postId}/pin` : `/newsfeed/posts/${postId}/feature`
  const res = value
    ? await request('PUT', path, { body: field === 'pinned' ? { pinned: true } : { featured: true } })
    : await request('DELETE', path)
  return { ...await mapPost(res.post, existing?.replies || []), commentsLoaded: !!existing?.commentsLoaded, commentCursor: existing?.commentCursor || null }
}

export async function hidePost(postId, hidden) {
  return hidden
    ? request('PUT', `/newsfeed/posts/${postId}/hide`)
    : request('DELETE', `/newsfeed/posts/${postId}/hide`)
}

export async function reportPost(postId, reason) {
  return request('POST', `/newsfeed/posts/${postId}/reports`, { body: { reason } })
}

export async function reportComment(commentId, reason) {
  return request('POST', `/newsfeed/comments/${commentId}/reports`, { body: { reason } })
}

export async function loadProfile(userId) {
  const res = await request('GET', `/newsfeed/users/${userId}/profile`)
  const p = res?.profile
  if (!p) throw new Error('Không tìm thấy hồ sơ')
  return {
    ...mapPerson(p),
    rawFriendStatus: p.friendStatus || 'none',
    friendStatus: mapFriendStatus(p.friendStatus),
    isSelf: !!p.isSelf,
  }
}

async function friendAction(method, path, body) {
  return request(method, path, body ? { body } : undefined)
}

export async function sendFriendRequest(userId) { return friendAction('POST', '/newsfeed/friend-requests', { userId }) }
export async function acceptFriendRequest(userId) { return friendAction('POST', `/newsfeed/friend-requests/${userId}/accept`) }
export async function rejectFriendRequest(userId) { return friendAction('POST', `/newsfeed/friend-requests/${userId}/reject`) }
export async function cancelFriendRequest(userId) { return friendAction('DELETE', `/newsfeed/friend-requests/${userId}`) }
export async function unfriend(userId) { return friendAction('DELETE', `/newsfeed/friends/${userId}`) }
export async function blockUser(userId) { return friendAction('POST', '/newsfeed/blocks', { userId }) }
export async function unblockUser(userId) { return friendAction('DELETE', `/newsfeed/blocks/${userId}`) }

export async function loadFeedPage({ cursor, groupId, scope = 'company', signal } = {}) {
  const query = { limit: 50, ...(cursor ? { cursor } : {}), ...(!groupId ? { scope } : {}) }
  const path = groupId ? `/newsfeed/groups/${groupId}/posts` : '/newsfeed/posts'
  const res = await request('GET', path, { query, signal })
  return { posts: await Promise.all((res?.posts || []).map(post => mapPost(post))), nextCursor: res?.nextCursor || null }
}

export async function loadCommentsPage(postId, { cursor, signal } = {}) {
  const query = { limit: 30, ...(cursor ? { cursor } : {}) }
  const res = await request('GET', `/newsfeed/posts/${postId}/comments`, { query, signal })
  return { comments: await Promise.all((res?.comments || []).map(mapComment)), nextCursor: res?.nextCursor || null, total: Number(res?.total || 0) }
}

export async function loadFeed({ signal } = {}) {
  const groupsRes = await request('GET', '/newsfeed/groups', { signal }).catch(() => ({ groups: [] }))
  const rawGroups = groupsRes?.groups || []
  const groups = rawGroups.map(mapGroup)
  const memberships = {}
  for (const group of rawGroups) {
    if (group.membership === 'active') memberships[String(group.id)] = group.role === 'owner' ? 'owner' : 'member'
    else if (group.membership === 'pending') memberships[String(group.id)] = 'pending'
  }
  const [page, friendData, highlights, drafts, followingResult] = await Promise.all([
    loadFeedPage({ signal }),
    fetchFriendsData(signal),
    loadHighlights({ signal }).catch(() => []),
    request('GET', '/newsfeed/drafts', { query: { limit: 1 }, signal }),
    request('GET', '/newsfeed/following', { signal }).catch(() => ({ userIds: [] })),
  ])
  const { posts, nextCursor } = page
  const followed = followingResult?.userIds || []
  const draft = drafts?.posts?.[0] ? await mapPost(drafts.posts[0]) : null
  return { posts, nextCursor, followed, groups, memberships, friends: friendData.friends, directory: friendData.directory, highlights, draft }
}

export async function createGroup(group) {
  const res = await request('POST', '/newsfeed/groups', {
    body: {
      name: group.label,
      description: group.description || '',
      joinPolicy: group.privacy === 'approval' ? 'approval' : 'open',
      clientRequestId: group.key || crypto.randomUUID(),
    },
  })
  return mapGroup(res.group)
}

export async function joinGroup(groupId) {
  const res = await request('POST', `/newsfeed/groups/${groupId}/membership`)
  return mapGroup(res.group)
}

export async function leaveGroup(groupId) {
  const res = await request('DELETE', `/newsfeed/groups/${groupId}/membership`)
  return mapGroup(res.group)
}

export async function listGroupRequests(groupId, status = 'pending') {
  const res = await request('GET', `/newsfeed/groups/${groupId}/requests`, { query: { status } })
  return res?.requests || []
}

export async function resolveGroupRequest(groupId, requestId, action) {
  const res = await request('POST', `/newsfeed/groups/${groupId}/requests/${requestId}/resolve`, { body: { action } })
  return res?.request || null
}

export async function listGroupMembers(groupId) {
  const res = await request('GET', `/newsfeed/groups/${groupId}/members`)
  return res?.members || []
}

export async function listGroupChatOptions(groupId) {
  return request('GET', `/newsfeed/groups/${groupId}/chat-options`)
}

export async function setGroupChatLink(groupId, conversationId) {
  return request('PUT', `/newsfeed/groups/${groupId}/chat-link`, { body: { conversationId } })
}

export async function clearGroupChatLink(groupId) {
  return request('DELETE', `/newsfeed/groups/${groupId}/chat-link`)
}

export async function updateGroupMemberRole(groupId, userId, role) {
  const res = await request('PATCH', `/newsfeed/groups/${groupId}/members/${userId}`, { body: { role } })
  return res?.member || null
}

export async function removeGroupMember(groupId, userId) {
  return request('DELETE', `/newsfeed/groups/${groupId}/members/${userId}`)
}

export async function reloadComments(postId, { signal } = {}) {
  const cr = await request('GET', `/newsfeed/posts/${postId}/comments`, { query: { limit: 200 }, signal })
  return Promise.all((cr?.comments || []).map(mapComment))
}

async function uploadAttachment(media, kind) {
  if (!media?.file) return null
  const form = new FormData()
  form.append('file', media.file, media.name || media.file.name || 'media')
  form.append('kind', kind || (media.video ? 'video' : 'image'))
  const res = await requestForm('/newsfeed/media/uploads', form)
  return res?.media || null
}

async function resolveMediaId(media, kind) {
  if (!media) return null
  if (media.file) {
    const uploaded = await uploadAttachment(media, kind)
    return uploaded?.id || null
  }
  return media.id || null
}

async function draftPayload(draft) {
  let mediaIds = []
  let afterMediaId = null
  if (draft.kind === 'comparison') {
    const beforeId = await resolveMediaId(draft.media, 'image')
    const afterId = await resolveMediaId(draft.afterMedia, 'image')
    if (!beforeId || !afterId) throw new Error('Thiếu ảnh trước hoặc sau')
    mediaIds = [beforeId]
    afterMediaId = afterId
  } else {
    const id = await resolveMediaId(draft.media, draft.media?.video ? 'video' : 'image')
    if (id) mediaIds = [id]
  }
  const audience = !draft.scope || draft.scope === 'company'
    ? { type: 'company' }
    : { type: 'group', id: draft.scope }
  return {
    kind: draft.kind || 'post',
    title: draft.title || '',
    body: draft.text || '',
    background: draft.background || '',
    location: draft.location || '',
    feeling: draft.feeling || '',
    audience,
    mediaIds,
    afterMediaId: afterMediaId || null,
  }
}

export async function saveDraft(draft) {
  const body = { ...await draftPayload(draft), status: 'draft' }
  const res = draft.id
    ? await request('PATCH', `/newsfeed/posts/${draft.id}`, { body: { ...body, version: draft.version } })
    : await request('POST', '/newsfeed/posts', { body: { ...body, clientRequestId: crypto.randomUUID() } })
  return mapPost(res.post)
}

export async function createPost(draft, person) {
  const body = { ...await draftPayload(draft), status: 'published' }
  const res = draft.id
    ? await request('PATCH', `/newsfeed/posts/${draft.id}`, { body: { ...body, version: draft.version } })
    : await request('POST', '/newsfeed/posts', { body: { ...body, clientRequestId: crypto.randomUUID() } })
  const mapped = await mapPost(res.post, [])
  if (person?.name && !mapped.author) mapped.author = person.name
  return mapped
}

export async function updatePost(post, patch) {
  let mediaIds = []
  let afterMediaId = null
  if ((patch.kind || post.kind) === 'comparison') {
    const beforeId = await resolveMediaId(patch.media, 'image')
    const afterId = await resolveMediaId(patch.afterMedia, 'image')
    if (!beforeId || !afterId) throw new Error('Thiếu ảnh trước hoặc sau')
    mediaIds = [beforeId]
    afterMediaId = afterId
  } else if (patch.media) {
    const id = await resolveMediaId(patch.media, patch.media.video ? 'video' : 'image')
    if (id) mediaIds = [id]
  }
  const body = {
    version: post.version || 1,
    kind: patch.kind || post.kind,
    title: patch.title ?? post.title ?? '',
    body: patch.text ?? post.text ?? '',
    background: patch.background ?? post.background ?? '',
    location: patch.location ?? post.location ?? '',
    feeling: patch.feeling ?? post.feeling ?? '',
    mediaIds,
  }
  if (afterMediaId) body.afterMediaId = afterMediaId
  const res = await request('PATCH', `/newsfeed/posts/${post.id}`, { body })
  return { ...await mapPost(res.post, post.replies || []), commentsLoaded: !!post.commentsLoaded, commentCursor: post.commentCursor || null }
}

export async function deletePost(id) {
  return request('DELETE', `/newsfeed/posts/${id}`)
}

export async function createComment(postId, comment, parentId) {
  let mediaIds = []
  if (comment.attachment?.file) {
    const uploaded = await uploadAttachment(comment.attachment, 'image')
    if (uploaded?.id) mediaIds = [uploaded.id]
  }
  const body = {
    parentId: parentId || null,
    body: comment.text || '',
    mediaIds,
    clientRequestId: comment.id || crypto.randomUUID(),
  }
  const res = await request('POST', `/newsfeed/posts/${postId}/comments`, { body })
  return mapComment(res.comment)
}

export async function updateComment(commentId, patch, current) {
  if (patch.deleted) {
    await request('DELETE', `/newsfeed/comments/${commentId}`)
    return null
  }
  if (patch.text !== undefined) {
    const res = await request('PATCH', `/newsfeed/comments/${commentId}`, { body: { version: current?.version || 1, body: patch.text } })
    return mapComment(res.comment)
  }
  return current
}

export async function setCommentReaction(commentId, kind) {
  const res = kind
    ? await request('PUT', `/newsfeed/comments/${commentId}/reaction`, { body: { kind } })
    : await request('DELETE', `/newsfeed/comments/${commentId}/reaction`)
  return res.reactions
}

export async function setPostReaction(postId, kind) {
  const res = kind
    ? await request('PUT', `/newsfeed/posts/${postId}/reaction`, { body: { kind } })
    : await request('DELETE', `/newsfeed/posts/${postId}/reaction`)
  return res.reactions
}

export async function setPostAnswer(postId, commentId) {
  const res = commentId
    ? await request('PUT', `/newsfeed/posts/${postId}/answer`, { body: { commentId } })
    : await request('DELETE', `/newsfeed/posts/${postId}/answer`)
  return res.post
}

export async function savePost(postId, saved) {
  return saved
    ? request('PUT', `/newsfeed/posts/${postId}/save`)
    : request('DELETE', `/newsfeed/posts/${postId}/save`)
}

export async function followUser(userId, follow) {
  return follow
    ? request('PUT', `/newsfeed/users/${userId}/follow`)
    : request('DELETE', `/newsfeed/users/${userId}/follow`)
}
