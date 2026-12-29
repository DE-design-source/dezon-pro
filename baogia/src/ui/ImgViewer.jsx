import { useEffect, useRef, useState } from 'react'
import { MrootPortal } from './Mroot'

/* Xem 1 ảnh cỡ lớn, Esc hoặc bấm ra ngoài để đóng. Phóng to / thu nhỏ: lăn chuột, nút − / + / Vừa khung, phím + / − / 0,
   bấm đúp ảnh = 2.5x hoặc vừa khung; đang phóng to thì kéo ảnh để xem phần khác. Props: src, onClose() */
export default function ImgViewer({ src, onClose }) {
  const [z, setZ] = useState({ k: 1, x: 0, y: 0 })   // tỉ lệ + độ dời khi kéo
  const drag = useRef(null)
  const ZMIN = 0.5, ZMAX = 8
  const zoom = f => setZ(o => { const k = Math.min(ZMAX, Math.max(ZMIN, Math.round(o.k * f * 100) / 100)); return k <= 1 ? { k, x: 0, y: 0 } : { ...o, k } })
  const fit = () => setZ({ k: 1, x: 0, y: 0 })

  useEffect(() => {
    const key = e => {
      if (e.key === 'Escape') onClose()
      else if (e.key === '+' || e.key === '=') { e.preventDefault(); zoom(1.25) }
      else if (e.key === '-' || e.key === '_') { e.preventDefault(); zoom(0.8) }
      else if (e.key === '0') { e.preventDefault(); fit() }
    }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  })

  return (
    <MrootPortal>
      <div className="qsc-iv" onWheel={e => zoom(e.deltaY < 0 ? 1.15 : 1 / 1.15)}
        onMouseMove={e => { const d = drag.current; if (!d) return; d.moved = true; setZ(o => ({ ...o, x: d.x + e.clientX - d.sx, y: d.y + e.clientY - d.sy })) }}
        onMouseUp={() => { setTimeout(() => { drag.current = null }, 0) }}
        onClick={e => { if (drag.current && drag.current.moved) return; if (e.target.tagName !== 'IMG') onClose() }}>
        <img src={src} alt="" draggable={false} className={z.k > 1 ? 'zoomed' : ''}
          style={{ transform: 'translate(' + z.x + 'px,' + z.y + 'px) scale(' + z.k + ')', transition: drag.current ? 'none' : undefined }}
          onDoubleClick={e => { e.stopPropagation(); setZ(o => (o.k > 1 ? { k: 1, x: 0, y: 0 } : { k: 2.5, x: 0, y: 0 })) }}
          onMouseDown={e => { if (z.k <= 1) return; e.preventDefault(); drag.current = { sx: e.clientX, sy: e.clientY, x: z.x, y: z.y, moved: false } }} />
        <div className="qsc-iv-zoom" onClick={e => e.stopPropagation()}>
          <button type="button" title="Thu nhỏ (−)" onClick={() => zoom(0.8)} disabled={z.k <= ZMIN}>−</button>
          <button type="button" className="pct" title="Vừa khung (0)" onClick={fit}>{Math.round(z.k * 100)}%</button>
          <button type="button" title="Phóng to (+)" onClick={() => zoom(1.25)} disabled={z.k >= ZMAX}>+</button>
        </div>
        <button type="button" className="qsc-iv-x" title="Đóng (Esc)" onClick={e => { e.stopPropagation(); onClose() }}>✕</button>
      </div>
    </MrootPortal>
  )
}
