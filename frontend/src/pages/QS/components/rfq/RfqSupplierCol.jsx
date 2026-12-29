import { useEffect } from 'react'
import Icon from '../../../../components/ui/Icon'
import { qbNorm_ } from '../../lib/format.js'
import { has } from './rfqModel'
import './rfqSplit.css'

/* Cột trái bước 1 của hộp gửi: bấm một nhà cung cấp = đang chia dòng cho họ (tick ở bảng bên phải là của họ).
   Props: sups, split (rfqSplit.js), counts {mã: số dòng gửi được}, active (mã | null), onActive(mã), onClear(mã) bỏ hết dòng,
   daGui {mã: số lần đã gửi cho dự án}, q + setQ (từ khoá, hộp gửi giữ), onCopy(mã) chép dòng của nhà cung cấp đó cho active,
   recent (ref mã nhà cung cấp vừa chia dòng, mới nhất đứng đầu; hộp gửi giữ để qua lại hai bước vẫn còn), busy */
export default function RfqSupplierCol({ sups, split, counts, active, onActive, onClear, daGui, q, setQ, onCopy, recent, busy }) {
  useEffect(() => { if (active != null && counts[active]) recent.current = [active].concat(recent.current.filter(id => id !== active)) }, [active, counts, recent])
  const nq = qbNorm_(q.trim())
  const list = sups.filter(s => !nq || has(s.name, nq))
  const co = sups.filter(s => split[s.id] && counts[s.id] && s.id !== active)
  const near = recent.current.find(id => co.some(s => s.id === id))
  const from = active != null && !counts[active] ? co.find(s => s.id === near) || co[co.length - 1] : null

  return (
    <section className="qsrq-scol" aria-label="Nhà cung cấp">
      <label className="qsrq-find"><Icon name="search" size={15} /><input value={q} placeholder="Tìm nhà cung cấp…" aria-label="Tìm nhà cung cấp" onChange={e => setQ(e.target.value)} /></label>
      <div className="qsrq-slist">
        {list.map(s => {
          const n = counts[s.id] || 0, on = s.id === active
          return (
            <div key={s.id} className={'it' + (on ? ' on' : '')}>
              <div className="rw">
                <button type="button" className="mn" aria-pressed={on} disabled={busy} title={'Chia dòng cho ' + s.name} onClick={() => onActive(s.id)}>
                  <span className="nm"><b>{s.name}</b><small>{s.accounts} tài khoản đang dùng</small>
                    {daGui[s.id] ? <span className="qsrq-tag">Đã gửi {daGui[s.id]} lần</span> : null}</span>
                  <span className={'n' + (n ? ' has' : '')}>{n ? n + ' dòng' : 'chưa có dòng'}</span>
                </button>
                {n > 0 && <button type="button" className="cl" disabled={busy} title={'Bỏ hết dòng của ' + s.name} aria-label={'Bỏ hết dòng của ' + s.name} onClick={() => onClear(s.id)}><Icon name="x" size={14} /></button>}
              </div>
              {on && from && <button type="button" className="cp" disabled={busy} title={'Chọn giống ' + from.name} onClick={() => onCopy(from.id)}><Icon name="copy" size={14} /><span>Chọn giống {from.name}</span></button>}
            </div>
          )
        })}
        {!list.length && <div className="qsrq-none">Không có nhà cung cấp khớp &quot;{q.trim()}&quot;</div>}
      </div>
    </section>
  )
}
