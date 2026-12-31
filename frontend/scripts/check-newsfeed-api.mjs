import assert from 'node:assert/strict'
import { createServer } from 'vite'
process.env.VITE_API_URL = 'http://127.0.0.1:1'
globalThis.localStorage = { getItem: k => k === 'qs_token' ? 'tok' : '', setItem() {}, removeItem() {} }
const calls = []
const name = 'Nguyễn Văn Trùng'
const responses = {
  '/newsfeed/directory': { people: [{ id: 'id-1', name, username: 'a1' }, { id: 'id-2', name, username: 'a2' }] },
  '/newsfeed/friends': { friends: [{ id: 'id-2', name }] },
  '/newsfeed/friend-requests': { incoming: [{ id: 'id-1', name }], outgoing: [] },
  '/newsfeed/blocks': { blocks: [] },
  '/newsfeed/groups': { groups: [{ id: '1', name: 'Nhóm', membership: 'active' }] },
  '/newsfeed/posts': { posts: [{ id: 'p1', author: { id: 'id-2', name }, audience: { type: 'group', id: '1' }, commentCount: 250 }], nextCursor: 'next-feed' },
  '/newsfeed/highlights': { posts: [] }, '/newsfeed/drafts': { posts: [] }, '/newsfeed/following': { userIds: ['id-2'] },
  '/newsfeed/posts/p1/comments': { comments: [{ id: 'c1', author: { id: 'id-1', name }, body: 'A' }], total: 250, nextCursor: 'next-comments' },
}
globalThis.fetch = async url => { const u = new URL(url); const path = u.pathname.replace('/api/v1', ''); calls.push([path, u.search]); return { ok: true, status: 200, headers: { get: () => '' }, json: async () => ({ result: responses[path] || {} }) } }
const vite = await createServer({ root: process.cwd(), server: { middlewareMode: true }, appType: 'custom', logLevel: 'silent' })
try {
  const api = await vite.ssrLoadModule('/src/pages/Dashboard/newsfeedApi.js')
  const feed = await api.loadFeed()
  assert.equal(feed.friends['id-1'], 'incoming'); assert.equal(feed.friends['id-2'], 'friends')
  assert.equal(feed.posts.length, 1); assert.equal(feed.posts[0].commentCount, 250); assert.equal(feed.nextCursor, 'next-feed')
  assert.equal(calls.filter(([p]) => p.includes('/comments')).length, 0)
  assert.equal(calls.filter(([p]) => p.includes('/groups/1/posts')).length, 0)
  assert.deepEqual(feed.followed, ['id-2'])
  const comments = await api.loadCommentsPage('p1')
  assert.equal(comments.total, 250); assert.equal(comments.nextCursor, 'next-comments'); assert.equal(comments.comments[0].id, 'c1')
  console.log('PASS: phân biệt trùng tên theo ID; feed không tải trùng nhóm hoặc tải sẵn comment; giữ tổng số và cursor')
} finally { await vite.close() }
