import { useSyncExternalStore } from 'react'

/* Mức thu gọn thanh bên dùng chung cho mọi nơi gọi useSidebar (thanh bên, icon đầu trang): 1 kho trong bộ nhớ, lưu localStorage */
const KEY = 'siteflow-sidebar-level'
const LEVELS = ['full', 'icons', 'logo']

function docLevel() {
  try {
    const v = JSON.parse(localStorage.getItem(KEY))
    if (LEVELS.indexOf(v) >= 0) return v
  } catch { /* bỏ qua */ }
  // Chưa có level đã lưu → dùng cờ "Thu gọn menu mặc định" ở trang Cài đặt (giống getSidebarLevel của bản HTML)
  try { return localStorage.getItem('siteflow-sidebar-collapsed') === '1' ? 'icons' : 'full' } catch { return 'full' }
}

let level = docLevel()
let dir = level === 'logo' ? -1 : 1
const subs = new Set()

function setLevel(v, d) {
  if (d) dir = d
  if (v === level) return
  level = v
  try { localStorage.setItem(KEY, JSON.stringify(v)) } catch { /* bỏ qua */ }
  subs.forEach(f => f())
}
const subscribe = f => { subs.add(f); return () => subs.delete(f) }
const snap = () => level

function cycle() {
  const idx = Math.max(0, Math.min(LEVELS.length - 1, LEVELS.indexOf(level) + dir))
  if (idx >= LEVELS.length - 1) dir = -1
  if (idx <= 0) dir = 1
  setLevel(LEVELS[idx])
}
function collapse() { setLevel('logo', -1) }
function expand() { setLevel('full', 1) }
/* Icon đầu trang: đang mở đủ thì ẩn hẳn, đang thu gọn thì mở đủ */
function toggle() { if (level === 'full') collapse(); else expand() }

export function useSidebar() {
  const lv = useSyncExternalStore(subscribe, snap)
  return { level: lv, cycle, collapse, expand, toggle }
}
