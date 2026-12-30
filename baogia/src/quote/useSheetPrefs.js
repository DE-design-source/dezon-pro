import { useState } from 'react'

/* Cách xem bảng báo giá, nhớ trên máy này: cat (hiện cột danh mục), fold (thu gọn băng). Cách xem riêng từng yêu cầu ở takeoff/GridView.js */
const KEY = 'bgn_sheet_view'
const READ = 'bgt_read_notes'

function load(key, none) {
  try { return JSON.parse(localStorage.getItem(key) || 'null') || none } catch (e) { return none }   // dữ liệu hỏng: dùng mặc định
}
function save(key, v) {
  try { localStorage.setItem(key, JSON.stringify(v)) } catch (e) { /* trình duyệt chặn lưu: chỉ dùng cho lần này */ }
}
const list = v => (Array.isArray(v) ? v : [])

function read() {
  const v = load(KEY, {})
  return { cat: typeof v.cat === 'boolean' ? v.cat : window.innerWidth > 1100, fold: v.fold === true }
}

export function useSheetPrefs() {
  const [pref, set] = useState(read)
  const put = patch => {
    const next = { ...pref, ...patch }
    set(next)
    save(KEY, next)
  }
  return [pref, put]
}

/* Lời nhắn / ghi chú của yêu cầu id đã đọc chưa; text đổi (bên gửi sửa lời nhắn) thì tính là chưa đọc */
export const notesRead = (id, text) => list(load(READ, [])).some(x => x[0] === String(id) && x[1] === text)
export const markNotesRead = (id, text) => save(READ, [[String(id), text], ...list(load(READ, [])).filter(x => x[0] !== String(id))].slice(0, 100))
