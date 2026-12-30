import { useEffect, useLayoutEffect, useRef } from 'react'
import { MrootPortal } from '../../ui/Mroot'

/* Khung popup neo dưới một nút (chép cách đo của Pop.jsx bên tab Bóc tách): vẽ trong .qs-mroot, thiếu chỗ thì lật lên trên.
   Vùng này bị thu phóng nên đo tỉ lệ px style -> px màn hình bằng hai lần đặt thử. onClose khi bấm ra ngoài / Esc */
export default function ToolPop({ anchor, width, className = '', label, onClose, children }) {
  const ref = useRef(null)
  const close = useRef(onClose)
  close.current = onClose

  useLayoutEffect(() => {
    const pop = ref.current
    if (!pop || !anchor) return
    const r = anchor.getBoundingClientRect()
    pop.style.left = '0px'; pop.style.top = '0px'
    const a = pop.getBoundingClientRect()
    pop.style.left = '100px'; pop.style.top = '100px'
    const b = pop.getBoundingClientRect()
    const z = (b.left - a.left) / 100 || 1
    let top = r.bottom + 6 * z
    if (top + a.height > window.innerHeight - 10 * z) top = r.top - a.height - 6 * z
    const left = Math.max(8 * z, Math.min(r.left, window.innerWidth - a.width - 10 * z))
    pop.style.left = (left - a.left) / z + 'px'
    pop.style.top = (Math.max(8 * z, top) - a.top) / z + 'px'
  })

  useEffect(() => {
    const out = e => {
      if ((ref.current && ref.current.contains(e.target)) || (anchor && anchor.contains(e.target))) return
      close.current()
    }
    const key = e => { if (e.key === 'Escape') { e.stopPropagation(); close.current() } }
    document.addEventListener('mousedown', out)
    document.addEventListener('keydown', key, true)
    return () => { document.removeEventListener('mousedown', out); document.removeEventListener('keydown', key, true) }
  }, [anchor])

  return (
    <MrootPortal>
      <div className={'qsc-pop bgt-pop' + (className ? ' ' + className : '')} ref={ref} style={width ? { width } : undefined} role="dialog" aria-label={label}>{children}</div>
    </MrootPortal>
  )
}
