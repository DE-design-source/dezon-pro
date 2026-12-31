import test from 'node:test'
import assert from 'node:assert/strict'
import { filterPosts, isPostVisibleToMember, threadComments } from '../src/pages/Dashboard/newsfeedModel.js'

test('Bài nhóm chỉ xuất hiện với thành viên hoặc người tạo trong bản mock', () => {
  const groups = [{ key: 'team' }]
  const post = { scope: 'team' }
  for (const status of ['', 'pending', undefined]) assert.equal(isPostVisibleToMember(post, groups, { team: status }), false)
  for (const status of ['member', 'owner']) assert.equal(isPostVisibleToMember(post, groups, { team: status }), true)
  assert.equal(isPostVisibleToMember({ scope: 'company' }, groups, {}), true)
})

test('Lọc bài theo phạm vi, tìm không dấu, bài lưu và theo dõi', () => {
  const posts = [
    { id: 'a', scope: 'company', author: 'Lan', title: 'Công trình' },
    { id: 'b', scope: 'team', author: 'Minh', saved: true },
    { id: 'c', scope: 'team', author: 'Lan', hidden: true },
  ]
  const base = { mode: 'latest', scope: 'all', followed: new Set(['Lan']), query: '', savedOnly: false }
  const ids = options => filterPosts(posts, { ...base, ...options }).map(post => post.id)
  assert.deepEqual(ids({ scope: 'team' }), ['b'])
  assert.deepEqual(ids({ query: 'cong trinh' }), ['a'])
  assert.deepEqual(ids({ savedOnly: true }), ['b'])
  assert.deepEqual(ids({ mode: 'following' }), ['a'])
})

test('Phản hồi nhiều cấp giữ đúng nhánh khi có nhiều bình luận gốc', () => {
  const comments = [
    { id: 'root', author: 'Lan' }, { id: 'other', author: 'Minh' },
    { id: 'r1', author: 'An', parentId: 'root' }, { id: 'r2', author: 'Minh', parentId: 'r1' },
  ]
  assert.deepEqual(threadComments(comments).map(({ comment, depth }) => [comment.id, depth]), [
    ['root', 0], ['r1', 1], ['r2', 2], ['other', 0],
  ])
})
