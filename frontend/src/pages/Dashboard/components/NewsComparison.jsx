import { useState } from 'react'
import NewsMedia from './NewsMedia'

export default function NewsComparison({ before, after }) {
  const [position, setPosition] = useState(50)
  return (
    <div>
      <div className="db-comparison">
        <div><NewsMedia media={before} /></div>
        <div style={{ clipPath: `inset(0 ${100 - position}% 0 0)` }}><NewsMedia media={after} /></div>
      </div>
      <label className="db-comparison-range">
        <span>Trước</span>
        <input type="range" min="0" max="100" value={position} aria-label="Vị trí so sánh ảnh trước và sau"
          onChange={event => setPosition(Number(event.target.value))} />
        <span>Sau</span>
      </label>
    </div>
  )
}
