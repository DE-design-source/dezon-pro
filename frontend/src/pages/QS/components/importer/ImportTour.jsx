import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { MrootPortal } from '../common/Mroot'
import QsIcon from '../common/QsIcon'
import { useQsStore } from '../../state/store'
import { coSpec_, CB_NG } from '../../lib/productFields'
import { impDeny, impHideLabel } from '../products/list/spItems'
import { useImp } from './importStore'
import { impGroups_, vsApply_, ngSp_ } from './importLogic'
import { tourSteps_ } from './tourSteps'
import './importTour.css'

/* Hướng dẫn nhập từng bước ở tab Nhập dữ liệu (phiếu IT #126): làm tối phần còn lại, viền sáng ô cần nhập, người dùng nhập thẳng vào ô thật.
   Lớp phủ không chặn chuột. Props: specs, onClose(). */
const tim_ = at => {
  if (/^[fg]:/.test(at)) return [...document.querySelectorAll('.qsi-root [data-tour]')].find(x => x.getAttribute('data-tour') === at) || null
  return document.querySelector('.qsi-root ' + at)
}

export default function ImportTour({ specs, onClose }) {
  const loai = useImp(s => s.loai), form = useImp(s => s.form)
  const hien = useQsStore(s => s.tab) === 'import'
  const vs = coSpec_(ngSp_(loai)) && specs ? vsApply_(form.vals['HẠNG MỤC'] || '', loai, specs) : { SPEC: null, hm: '', cho: [] }
  const steps = tourSteps_({ groups: impGroups_(loai, specs), vs, form, an: impHideLabel,
    co: { combo: !impDeny('combo'), bienThe: !impDeny('variants'), ghi: !impDeny('ghi'), bulk: !impDeny('bulk'), cb: loai === CB_NG } })
  const [cur, setCur] = useState({ key: 'nganh', i: 0 })
  // bước theo khoá: đổi hạng mục thêm / bớt bước ở giữa vẫn đứng đúng ô; bước biến mất (đổi ngành) thì giữ vị trí gần nhất
  const co = steps.findIndex(s => s.key === cur.key)
  const i = co >= 0 ? co : Math.min(cur.i, steps.length - 1), st = steps[i]
  const di = n => { const k = Math.max(0, Math.min(steps.length - 1, n)); setCur({ key: steps[k].key, i: k }) }
  const thieu = steps.filter(s => s.req && !s.ok)

  // vừa đưa vào danh sách chờ (form mới) -> sang bước Lưu
  const seq = useRef(form.seq)
  useEffect(() => { if (seq.current !== form.seq) { seq.current = form.seq; if (cur.key === 'dua') setCur({ key: 'luu', i: 0 }) } }, [form.seq, cur.key])

  const box = useRef(null), pop = useRef(null), probe = useRef(null)
  useEffect(() => {
    if (!hien) return
    const el = tim_(st.at); if (!el) return
    el.scrollIntoView({ block: el.getBoundingClientRect().height > window.innerHeight * 0.6 ? 'start' : 'center' })
    if (/^f:/.test(st.at)) { const o = el.querySelector('input, select, textarea'); if (o) o.focus({ preventScroll: true }) }
  }, [st.at, hien])

  // bám theo ô khi cuộn / form đổi chiều cao; toạ độ màn hình chia tỉ lệ zoom của vùng QS
  useLayoutEffect(() => {
    if (!hien) return undefined
    let id = 0
    const ve = () => {
      id = requestAnimationFrame(ve)
      const b = box.current, p = pop.current, o = probe.current; if (!b || !p || !o) return
      const pr = o.getBoundingClientRect(), z = pr.width / 100 || 1
      const x = v => (v - pr.left) / z + 'px', y = v => (v - pr.top) / z + 'px'
      const el = tim_(st.at), r = el && el.getBoundingClientRect(), W = window.innerWidth, H = window.innerHeight
      const w = p.offsetWidth * z, h = p.offsetHeight * z
      if (!r || !r.width) {
        b.style.display = 'none'
        p.style.left = x((W - w) / 2); p.style.top = y((H - h) / 2); return
      }
      b.style.display = ''
      b.style.left = x(r.left - 5); b.style.top = y(r.top - 5); b.style.width = (r.width + 10) / z + 'px'; b.style.height = (r.height + 10) / z + 'px'
      let t = r.bottom + 14
      if (t + h > H - 8) t = r.top - h - 14
      const vua = t >= 8   // khối quá cao: đặt ở góc dưới phải màn hình
      p.style.left = x(vua ? Math.max(8, Math.min(r.left, W - w - 8)) : W - w - 16)
      p.style.top = y(vua ? t : H - h - 16)
    }
    ve()
    return () => cancelAnimationFrame(id)
  }, [st.at, hien])

  const dong = useRef(onClose); dong.current = onClose
  useEffect(() => {
    const k = e => { if (e.key === 'Escape' && !e.defaultPrevented && !document.querySelector('.qsc-ov')) dong.current() }
    document.addEventListener('keydown', k)
    return () => document.removeEventListener('keydown', k)
  }, [])

  if (!hien) return null
  const cuoi = i === steps.length - 1
  return (
    <MrootPortal>
      <div className="qsi-tour-probe" ref={probe} />
      <div className="qsi-tour-box" ref={box} />
      <div className="qsi-tour-pop" ref={pop} role="dialog" aria-label="Hướng dẫn nhập">
        <div className="qsi-tour-h"><span>Bước {i + 1}/{steps.length}</span>
          <span className={thieu.length ? 'thieu' : 'du'}>{thieu.length ? 'Còn ' + thieu.length + ' ô bắt buộc' : 'Đủ ô bắt buộc'}</span>
          <button type="button" aria-label="Đóng hướng dẫn" title="Đóng hướng dẫn (Esc)" onClick={onClose}><QsIcon name="x" size={14} /></button></div>
        <div className="qsi-tour-bar"><i style={{ width: ((i + 1) / steps.length) * 100 + '%' }} /></div>
        <b className="qsi-tour-t">{st.t}{st.ok && <em><QsIcon name="check" size={13} stroke={3} /> Đã nhập</em>}</b>
        {st.d && <p>{st.d}</p>}
        {st.vd && <p className="vd">Ví dụ: <b>{st.vd}</b></p>}
        {st.ds && <p className="ds">{st.ds.join(' · ')}</p>}
        {st.key === 'dua' && thieu.length > 0 && <p className="ds">Còn thiếu: {thieu.map(s => (
          <button type="button" key={s.key} onClick={() => setCur({ key: s.key, i: 0 })}>{s.t.replace(/^Nhập /, '')}</button>))}</p>}
        <div className="qsi-tour-f">
          <button type="button" className="qsi-btn qsi-sm" disabled={!i} onClick={() => di(i - 1)}>Quay lại</button>
          {cuoi ? <button type="button" className="qsi-btn qsi-sm qsi-blue" onClick={onClose}>Xong</button>
            : <button type="button" className="qsi-btn qsi-sm qsi-blue" onClick={() => di(i + 1)}>{st.req && !st.ok ? 'Để sau' : 'Tiếp'}</button>}
        </div>
      </div>
    </MrootPortal>
  )
}
