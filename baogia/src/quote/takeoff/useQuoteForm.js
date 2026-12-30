import { useCallback, useMemo, useRef, useState } from 'react'
import { addGroup, addLine, copyRows, editRows, moveGroup, moveRow, removeRows, restoreRows, sheetOf } from './quoteForm'

const MAX_UNDO = 100
const TYPING_MS = 1200   // gõ liền trong một ô là một lần hoàn tác
const EMPTY = { form: null, past: [], next: [] }

/* Biểu mẫu Bảng báo giá có hoàn tác / làm lại. load(form) = nạp bản mới và xoá lịch sử (dòng vừa lưu đã có mã, lùi về bản cũ sẽ thêm trùng).
   Các hàm sửa đọc bản mới nhất qua ref nên gọi liền nhau trong một lượt vẫn đúng; lock.current = true (đang gửi) thì bỏ qua mọi sửa đổi */
export function useQuoteForm(lock) {
  const [st, setSt] = useState(EMPTY)
  const ref = useRef(EMPTY)
  const last = useRef({ tag: '', at: 0 })
  const put = s => { ref.current = s; setSt(s) }

  const change = useCallback((fn, tag = '') => {
    const s = ref.current
    if (!s.form || lock.current) return
    const form = fn(s.form)
    if (form === s.form) return
    const now = Date.now(), join = tag && tag === last.current.tag && now - last.current.at < TYPING_MS && s.past.length
    last.current = { tag, at: now }
    put({ form, past: join ? s.past : [...s.past.slice(1 - MAX_UNDO), s.form], next: [] })
  }, [lock])

  const acts = useMemo(() => {
    const step = (from, to) => () => {
      const s = ref.current
      if (!s[from].length || lock.current) return
      last.current = { tag: '', at: 0 }
      put({ form: s[from][s[from].length - 1], [from]: s[from].slice(0, -1), [to]: [...s[to], s.form] })
    }
    return {
      load: form => { last.current = { tag: '', at: 0 }; put({ ...EMPTY, form }) },
      now: () => ref.current.form,
      setField: (k, v) => change(f => (f[k] === v ? f : { ...f, [k]: v }), 'f:' + k),
      edit: (key, field, value) => change(f => editRows(f, [{ key, field, value }]), key + ':' + field),
      editMany: list => change(f => editRows(f, list)),
      remove: keys => change(f => removeRows(f, keys)),
      restore: keys => change(f => restoreRows(f, keys)),
      add: (line, group, join, after) => { let r = { key: '', merged: false }; change(f => { r = addLine(f, line, group, join, after); return r.form }); return r },
      copy: keys => { let n = 0; change(f => { const r = copyRows(f, keys); n = r.n; return r.form }); return n },
      move: (key, to) => { let err = ''; change(f => { const r = moveRow(f, key, to); err = r.err; return r.form }); return err },
      moveGroup: (key, to) => { let err = ''; change(f => { const r = moveGroup(f, key, to); err = r.err; return r.form }); return err },
      addGroup: name => { let key = ''; change(f => { const r = addGroup(f, name); key = r.key; return r.form }); return key },
      undo: step('past', 'next'), redo: step('next', 'past'),
    }
  }, [change, lock])

  const sheet = useMemo(() => (st.form ? sheetOf(st.form) : null), [st.form])
  return { form: st.form, sheet, canUndo: st.past.length > 0, canRedo: st.next.length > 0, ...acts }
}
