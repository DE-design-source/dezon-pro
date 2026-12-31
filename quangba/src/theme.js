import { useSyncExternalStore } from 'react'

/* Sáng / tối, cùng khoá localStorage với Dezon Pro (frontend/src/context/ThemeContext.jsx).
   Thứ tự: người dùng tự chọn > mặc định hệ thống đã đệm > theo hệ điều hành. index.html lặp lại phần đọc này trước khi vẽ trang. */
const mq = window.matchMedia('(prefers-color-scheme: dark)')

function readMode() {
  try {
    const own = localStorage.getItem('siteflow-theme-mode')
    if (own && (localStorage.getItem('siteflow-theme-own') === '1' || own !== 'system')) return own
    const sys = JSON.parse(localStorage.getItem('siteflow-sys-defaults') || '{}')
    return (sys && sys.appearance && sys.appearance.themeMode) || 'system'
  } catch (e) { return 'system' }
}
const resolve = mode => (mode === 'light' || mode === 'dark' ? mode : mq.matches ? 'dark' : 'light')

let theme = resolve(readMode())
const subs = new Set()
function apply(t) {
  theme = t
  document.documentElement.setAttribute('data-theme', t)
  subs.forEach(f => f())
}
const refresh = () => apply(resolve(readMode()))
mq.addEventListener('change', refresh)
window.addEventListener('storage', e => { if (e.key === null || /^siteflow-(theme|sys-defaults)/.test(e.key)) refresh() })

function toggleTheme() {
  const t = theme === 'dark' ? 'light' : 'dark'
  try { localStorage.setItem('siteflow-theme-mode', t); localStorage.setItem('siteflow-theme-own', '1') } catch (e) { /* bỏ qua */ }
  apply(t)
}

const subscribe = f => { subs.add(f); return () => subs.delete(f) }
export function useTheme() {
  return { theme: useSyncExternalStore(subscribe, () => theme), toggleTheme }
}
