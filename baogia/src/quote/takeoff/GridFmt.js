import { useRef, useState } from 'react'

const MAX = 100
/* Mọi thứ có thể hoàn tác của biểu mẫu, gộp thành 1 chuỗi để biết định dạng được đổi trước hay sau lần sửa dữ liệu */
const sigs = new WeakMap()
function sigOf(rows) {
  if (!sigs.has(rows)) sigs.set(rows, JSON.stringify(rows.map(({ stt, specs, ...r }) => r)))
  return sigs.get(rows)
}

/* Định dạng ô nằm ở cách xem (không thuộc biểu mẫu) nhưng Ctrl+Z phải lùi đúng thứ tự người dùng làm: mỗi bước định dạng nhớ dữ liệu lúc đó,
   dữ liệu đang đúng như lúc đó thì lùi bước định dạng, không thì lùi bước sửa dữ liệu (onUndo).
   -> {canUndo, canRedo, undo, redo, push(before, after, tag)}; tag giống bước trước (đang kéo trong bảng màu) thì gộp một bước */
export function useFmtHistory({ rows, setFmt, canUndo, canRedo, onUndo, onRedo }) {
  const past = useRef([]), next = useRef([])
  const [, tick] = useState(0)
  const top = s => s.current[s.current.length - 1]
  const mine = (s, other) => !!top(s) && (!other || top(s).sig === sigOf(rows))
  const step = (from, to, field) => {
    const e = from.current.pop()
    to.current.push(e)
    setFmt(e[field])
    tick(n => n + 1)
  }
  const redoFmt = !!top(next) && top(next).sig === sigOf(rows)
  return {
    canUndo: canUndo || past.current.length > 0,
    canRedo: canRedo || redoFmt,
    undo: () => { if (mine(past, canUndo)) step(past, next, 'before'); else if (canUndo) onUndo() },
    redo: () => { if (redoFmt) step(next, past, 'after'); else if (canRedo) onRedo() },
    push: (before, after, tag) => {
      const sig = sigOf(rows), t = top(past)
      if (tag && t && t.tag === tag && t.sig === sig) t.after = after
      else past.current = [...past.current.slice(1 - MAX), { before, after, tag, sig }]
      next.current = []
      setFmt(after)
      tick(n => n + 1)
    },
  }
}
