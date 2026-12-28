/* Sửa việc ngay trong ngăn chi tiết: chọn thì lưu luôn, gõ chữ thì lưu khi rời ô.
   saved = việc đang lưu ở máy chủ; onEdit(patch) -> Promise; onDirty(bool): còn chữ chưa lưu được, để hỏi lại khi đóng.
   Lưu lỗi: chữ đang gõ giữ lại, lựa chọn trở về giá trị đang lưu. */
import { useRef, useState } from 'react'

const TEXT = ['title', 'description', 'publishTime', 'shootTime', 'shootPlace']
const same = (a, b) => (Array.isArray(a) ? a.join() === b.join() : a === b)

export function useTaskEdit(saved, onEdit, onDirty) {
  const [draft, setDraft] = useState({})   // khoá -> {v: giá trị đang hiện, was: giá trị đã lưu lúc bắt đầu sửa}
  const [err, setErr] = useState('')
  const unsaved = useRef(new Set())
  const base = {
    title: saved.title, page: saved.page, type: saved.type, deadline: saved.deadline, publishDate: saved.publishDate || '', publishTime: saved.publishTime || '',
    description: saved.description || '', shootTime: (saved.shoot && saved.shoot.time) || '', shootPlace: (saved.shoot && saved.shoot.place) || '', assignees: saved.assignees.filter(p => p.id).map(p => p.id), contentBy: (saved.contentBy && saved.contentBy.id) || '',
  }
  const mark = (k, on) => {
    if (on) unsaved.current.add(k)
    else unsaved.current.delete(k)
    onDirty(unsaved.current.size > 0)
  }
  const drop = (patch, keepText) => {
    const keys = Object.keys(patch).filter(k => !(keepText && unsaved.current.has(k)))
    // đang sửa tiếp trong lúc lưu thì giữ giá trị mới hơn
    setDraft(d => Object.fromEntries(Object.entries(d).filter(([k, x]) => !(keys.includes(k) && same(x.v, patch[k])))))
  }

  const val = k => (k in draft ? draft[k].v : base[k])
  const save = patch => {
    setErr('')
    setDraft(d => ({ ...d, ...Object.fromEntries(Object.entries(patch).map(([k, v]) => [k, { v, was: base[k] }])) }))
    onEdit(patch).then(() => {
      Object.keys(patch).forEach(k => mark(k, false))
      drop(patch)
    }, e => {
      setErr(e.message || 'Không lưu được')
      drop(patch, true)
    })
  }
  const type = (k, v) => {
    setErr('')
    mark(k, true)
    setDraft(d => ({ ...d, [k]: { v, was: k in d ? d[k].was : base[k] } }))
  }
  const commit = k => {
    const x = draft[k]
    if (!x) return
    const v = x.v.trim()
    if (v === base[k] || (k === 'title' && !v)) {
      if (k === 'title' && !v) setErr('Tên task không được để trống')
      mark(k, false)
      drop({ [k]: x.v })
      return
    }
    if (x.was !== base[k]) {
      setErr('Người khác vừa sửa ô này. Chữ bạn gõ vẫn còn, bấm Lưu lại để ghi đè')
      setDraft(d => ({ ...d, [k]: { v: x.v, was: base[k] } }))
      return
    }
    save({ [k]: v })
  }
  const pending = TEXT.filter(k => k in draft && draft[k].v.trim() !== base[k])
    // ô người khác vừa sửa xét sau cùng, để câu báo của nó không bị lần lưu ô khác xoá mất
    .sort((x, y) => (draft[x].was !== base[x]) - (draft[y].was !== base[y]))
  return { val, save, type, commit, err, setErr, retry: err && pending.length ? () => pending.forEach(commit) : null }
}
