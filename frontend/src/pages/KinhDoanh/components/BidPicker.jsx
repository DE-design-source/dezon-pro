import { useEffect, useState } from 'react'
import { STAGE_LABEL } from '../../../data/kinhDoanhData'
import { noDau } from '../utils'

/* Hộp "Mời thầu" (nút + Mời thầu của tab Pipeline nhà thầu): chọn khách có sẵn CHƯA mời thầu để đưa vào bảng, như gạt công tắc Mời thầu
   ở trang khách. Chọn được nhiều khách liên tiếp; Esc / Xong / bấm nền để đóng. */
const MAX = 80

export default function BidPicker({ leads, onPick, onClose }) {
  const [q, setQ] = useState('')
  const [added, setAdded] = useState(0)
  useEffect(() => {
    const esc = e => { if (e.key === 'Escape') { e.preventDefault(); onClose() } }
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
  }, [onClose])
  const t = noDau(q), num = q.replace(/\D/g, '')
  const hit = l => !t || noDau([l.name, l.address].join(' ')).indexOf(t) >= 0 || (num.length >= 3 && String(l.phone || '').replace(/\D/g, '').indexOf(num) >= 0)
  const all = leads.filter(hit).sort((a, b) => String(b.createdAt || '').localeCompare(String(a.createdAt || '')) || Number(b.id) - Number(a.id))
  return (
    <div className="kd-bidp-bg" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
      <div className="kd-bidp" role="dialog" aria-modal="true" aria-label="Chọn khách để mời thầu">
        <div className="kd-bidp-h"><b>Chọn khách để mời thầu</b><button type="button" className="x" title="Đóng" aria-label="Đóng" onClick={onClose}>×</button></div>
        <input autoFocus value={q} placeholder="Tìm khách theo tên, SĐT, địa chỉ…" aria-label="Tìm khách" onChange={e => setQ(e.target.value)} />
        <div className="kd-bidp-l">
          {all.slice(0, MAX).map(l => (
            <div key={l.id} className="kd-bidp-r">
              <span><b>{l.name}</b><small>{[STAGE_LABEL[l.stage], l.address].filter(Boolean).join(' · ')}</small></span>
              <button type="button" onClick={() => { onPick(l.id); setAdded(n => n + 1) }}>Mời thầu</button>
            </div>
          ))}
          {!all.length && <p>{q.trim() ? 'Không thấy khách phù hợp' : 'Mọi khách đã được mời thầu'}</p>}
          {all.length > MAX && <p>…và {all.length - MAX} khách khác, gõ để tìm</p>}
        </div>
        <div className="kd-bidp-f"><span>{added ? 'Đã thêm ' + added + ' khách' : ''}</span><button type="button" className="pri" onClick={onClose}>Xong</button></div>
      </div>
    </div>
  )
}
