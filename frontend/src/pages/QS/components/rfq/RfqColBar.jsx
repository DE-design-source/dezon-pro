import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { qbNorm_ } from '../../lib/format.js'
import { SEND_COLS_DEF, has } from './rfqModel'
import { COLS_MAX } from './rfqCols'

/* Dải chọn cột gửi cho nhà cung cấp, nằm ngang ngay trên bảng (dáng dải "Cột hiển thị" của Danh sách sản phẩm).
   Bày sẵn mọi cột của các ngành trong dự án, cột có dữ liệu đứng trước; cột của ngành khác nằm sau nút Thêm; ô tìm thì tìm mọi cột.
   Props: catalog, keys (khoá đang bật), setKeys, count {khoá: số dòng đang chọn có dữ liệu}, total (số dòng đang chọn),
   groups (Set ngành có trong dự án), loading (đang tải cột thông số), onClose */
export default function RfqColBar({ catalog, keys, setKeys, count, total, groups, loading, onClose }) {
  const [q, setQ] = useState('')
  const [more, setMore] = useState(false)
  const [note, setNote] = useState('')
  const [keys0] = useState(keys)   // cột bật lúc mở dải: bỏ tick vẫn còn chip để bật lại
  const find = useRef(null)
  useEffect(() => { find.current.focus({ preventScroll: true }) }, [])
  /* Esc: xoá chữ đang tìm, rồi đóng dải; không đóng hộp gửi (bắt trước useDlgClose) */
  useEffect(() => {
    const esc = e => { if (e.key !== 'Escape') return; e.stopPropagation(); if (q) setQ(''); else onClose() }
    document.addEventListener('keydown', esc, true)
    return () => document.removeEventListener('keydown', esc, true)
  }, [q, onClose])

  const nq = qbNorm_(q.trim())
  const on = useMemo(() => new Set(keys), [keys])
  const own = c => !c.group || groups.has(c.group) || !!count[c.key] || on.has(c.key) || keys0.indexOf(c.key) >= 0
  const other = catalog.filter(c => !own(c)).length
  const shown = catalog.filter(c => (nq ? has(c.label + ' ' + c.group, nq) : more || own(c)))
  const sets = [...new Set(shown.map(c => c.group))].map(g => ({ g, list: shown.filter(c => c.group === g).sort((a, b) => (g ? !!count[b.key] - !!count[a.key] : 0)) }))
  const filled = catalog.filter(c => count[c.key])

  const toggle = c => {
    if (!on.has(c.key) && keys.length >= COLS_MAX) { setNote('Mỗi yêu cầu gửi tối đa ' + COLS_MAX + ' cột. Tắt bớt cột khác rồi bật "' + c.label + '".'); return }
    setNote('')
    setKeys(on.has(c.key) ? keys.filter(k => k !== c.key) : keys.concat(c.key))
  }
  const pickFilled = () => {
    const best = [...filled].sort((a, b) => !!a.group - !!b.group || count[b.key] - count[a.key]).slice(0, COLS_MAX)
    setKeys(best.map(c => c.key))
    setNote(filled.length > COLS_MAX ? filled.length + ' cột có dữ liệu, mỗi yêu cầu gửi tối đa ' + COLS_MAX + ' cột nên chỉ bật các cột có ở nhiều dòng nhất.' : '')
  }

  return (
    <section className="qsrq-cbar" aria-label="Chọn cột gửi cho nhà cung cấp">
      <div className="hd">
        <label className="qsrq-find"><Icon name="search" size={14} /><input ref={find} value={q} placeholder="Tìm trường dữ liệu…" aria-label="Tìm trường dữ liệu" onChange={e => setQ(e.target.value)} />
          {q && <button type="button" title="Xoá tìm" aria-label="Xoá tìm" onClick={() => { setQ(''); find.current.focus() }}>✕</button>}</label>
        <button type="button" className="qs-bd-strip-btn qs-colchip-act" disabled={!filled.length} title="Chỉ bật các cột có dữ liệu ở những dòng đang chọn" onClick={pickFilled}>Cột có dữ liệu</button>
        <button type="button" className="qs-bd-strip-btn qs-colchip-act" title="Về các cột bật sẵn" onClick={() => { setNote(''); setKeys(SEND_COLS_DEF.filter(k => catalog.some(c => c.key === k))) }}>Cột cơ bản</button>
        {!nq && other > 0 && <button type="button" className="mr" aria-expanded={more} onClick={() => setMore(!more)}>{more ? 'Ẩn cột của ngành khác' : 'Thêm ' + other + ' cột của ngành khác'}</button>}
        <span className={'n' + (keys.length >= COLS_MAX ? ' max' : '')} title="Chưa tính Sản phẩm và Số lượng, hai cột này luôn gửi">Đã bật {keys.length} / {COLS_MAX} cột{nq ? ' · thấy ' + shown.length + ' trường' : ''}</span>
        <button type="button" className="qs-bd-strip-close" title="Đóng dải chọn cột" aria-label="Đóng dải chọn cột" onClick={onClose}><Icon name="x" size={15} /></button>
      </div>
      {note && <div className="wn" role="alert">{note}</div>}
      <div className="bd">
        {sets.map(({ g, list }) => (
          <div key={g} className="gr" role="group" aria-label={g || 'Cơ bản'}>
            <b>{g || 'Cơ bản'}</b>
            {!g && !nq && ['Sản phẩm', 'Số lượng'].map(t => <span key={t} className="qs-bd-strip-chip qs-colchip on lock" title="Luôn gửi cho nhà cung cấp"><Icon name="lock" size={11} />{t}</span>)}
            {list.map(c => {
              const o = on.has(c.key), n = count[c.key] || 0
              return (
                <button type="button" key={c.key} className={'qs-bd-strip-chip qs-colchip' + (o ? ' on' : '') + (n ? '' : ' nil')} aria-pressed={o}
                  title={(o ? 'Đang gửi, bấm để bỏ' : 'Không gửi, bấm để gửi') + ' · ' + (n ? 'có dữ liệu ở ' + n + ' / ' + total + ' dòng đang chọn' : 'chưa có dữ liệu ở các dòng đang chọn')}
                  onClick={() => toggle(c)}>{o && <Icon name="check" size={12} />}{c.label}<small>{n}</small></button>
              )
            })}
          </div>
        ))}
        {loading && <span className="em">Đang tải các cột thông số…</span>}
        {nq && !shown.length && <span className="em">Không có trường nào khớp &quot;{q.trim()}&quot;</span>}
      </div>
    </section>
  )
}
