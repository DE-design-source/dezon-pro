export const audiences = [
  { key: 'company', label: 'Toàn công ty' },
  { key: 'qs', label: 'Phòng QS' },
  { key: 'anphu', label: 'Nhóm An Phú' },
  { key: 'thaodien', label: 'Nhóm Thảo Điền' },
]

export function newsfeedPerson(me) {
  const name = me?.hoTen || me?.username || 'Bạn'
  const initials = name.trim().split(/\s+/).slice(-2).map(part => part[0]).join('').toUpperCase()
  return { id: me?.id || null, name, initials, role: me?.chucDanh || me?.chucVu || '', department: me?.phongBan || '' }
}

export function isPostVisibleToMember(post, groups, memberships) {
  return !groups.some(group => group.key === post.scope) || ['member', 'owner'].includes(memberships[post.scope])
}

export function filterPosts(posts, { mode, scope, followed, query, savedOnly }) {
  const normalize = value => value.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().replace(/đ/g, 'd')
  const keyword = normalize(query.trim())
  const result = posts.filter(post =>
    !post.hidden &&
    (!savedOnly || post.saved) &&
    (mode !== 'following' || followed.has(post.authorId || post.author)) &&
    (scope === 'all' || post.scope === scope) &&
    (!keyword || normalize([post.title, post.text, post.author].filter(Boolean).join(' ')).includes(keyword))
  )
  if (mode === 'foryou') result.sort((a, b) => Number(!!b.pinned) - Number(!!a.pinned))
  return result
}

export function threadComments(comments) {
  const branches = new Map()
  const uniqueAuthors = new Map()
  const roots = []
  for (const comment of comments) {
    const node = { comment, children: [] }
    // Các phản hồi cũ chỉ lưu tên người được trả lời. Chỉ ghép nếu xác định được một cha duy nhất.
    const parent = comment.parentId ? branches.get(comment.parentId) : uniqueAuthors.get(comment.replyTo)
    if (parent) parent.children.push(node)
    else roots.push(node)
    branches.set(comment.id, node)
    uniqueAuthors.set(comment.author, uniqueAuthors.has(comment.author) ? null : node)
  }
  const result = []
  const pending = roots.map(node => ({ node, depth: 0 })).reverse()
  while (pending.length) {
    const { node, depth } = pending.pop()
    result.push({ comment: node.comment, depth })
    for (let i = node.children.length - 1; i >= 0; i--) pending.push({ node: node.children[i], depth: depth + 1 })
  }
  return result
}
