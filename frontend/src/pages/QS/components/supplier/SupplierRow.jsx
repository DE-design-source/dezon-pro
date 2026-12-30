import { memo, useCallback, useEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import Icon from '../../../../components/ui/Icon'
import { useMoreOnScroll } from '../common/useMoreOnScroll'
import './supplierRow.css'

/* Chế độ xem "Hồ sơ" và "Danh sách" của trang Nhà cung cấp: mỗi nhà cung cấp 1 hàng = logo tròn + tên + địa chỉ, dải ảnh cuộn ngang ‹ › quay vòng (hết ảnh cuối nối lại ảnh đầu).
   Ảnh: ảnh sản phẩm của hãng; hãng chưa có ảnh sản phẩm thì ảnh bìa các dự án đang dùng hãng. */
const BUOC = 30        // số hàng vẽ thêm mỗi lần kéo gần cuối
const NHIP = 1500       // dải ảnh tự trôi: thời gian đi hết 1 ô ảnh (ms)
const NGHI_TAY = 4000   // vừa tự cuộn / chạm vào dải ảnh: chờ chừng này rồi mới trôi tiếp
export const ANH_MAX = 60   // số ảnh tối đa của 1 hãng; mỗi hàng chỉ vẽ đủ 2 trang ảnh, cuộn tới đâu vẽ thêm tới đó

/* Ô ảnh: sản phẩm khung vuông, dự án khung 3:2. Ảnh gần đúng tỉ lệ khung (lệch <= 15%) thì phủ kín; lệch nhiều thì hiện trọn ảnh,
   phần thừa lấp bằng chính ảnh đó làm mờ nên khung luôn đầy */
const Anh = memo(function Anh({ a, onBad, lap, tai }) {
  const [lech, setLech] = useState(false)
  const khung = a.kind === 'pj' ? 1.5 : 1
  return (
    <span className={'qs-sup-r-im ' + a.kind + (lech ? ' lech' : '')} title={a.ten} aria-hidden={lap || undefined}>
      {lech && <img className="nen" src={a.src} alt="" aria-hidden="true" />}
      <img className="anh" src={a.src} alt={a.ten} loading={tai ? 'eager' : 'lazy'} onError={() => onBad(a.src)}
        onLoad={e => { const im = e.currentTarget; if (im.naturalHeight) setLech(Math.abs(im.naturalWidth / im.naturalHeight / khung - 1) > 0.15) }} />
    </span>
  )
})

export function SupplierRow({ ten, ini, logo, logoBtn, dropProps, tag, diaChi, meta, imgs, cho, nguoc, onOpen }) {
  const ref = useRef(null), day = useRef(null), hangRef = useRef(null)   // khung cuộn · dải ảnh bên trong · cả hàng
  const [bad, setBad] = useState([])
  const [logoOk, setLogoOk] = useState(false)   // logo chưa tải xong / lỗi: hiện chữ viết tắt, không để ô trống
  const [n, setN] = useState(12)
  const [tr, setTr] = useState(0)   // số ô vừa 1 trang khi ảnh dài hơn khung; 0 = vừa khung, không cần ‹ ›
  const [tai, setTai] = useState(0)     // tải sẵn chừng này ô theo chiều trôi để ảnh trôi vào khung là có ngay
  const [hien, setHien] = useState(false)
  const dich = useRef(null), hen = useRef(0), truoc = useRef(-1)   // dich = vị trí đang chạy tới (bấm nhanh thì cộng dồn từ đây)
  const list = imgs.filter(a => bad.indexOf(a.src) < 0)
  const bad_ = useCallback(s => setBad(o => (o.indexOf(s) < 0 ? [...o, s] : o)), [])
  const du = n >= list.length
  const vong = () => { const c = day.current ? day.current.children : [], x = c[list.length]; return x ? x.offsetLeft - c[0].offsetLeft : 0 }   // bề ngang 1 vòng ảnh
  const do_ = () => {
    const el = ref.current; if (!el) return
    const o1 = day.current.firstElementChild, o2 = o1 && o1.nextElementSibling
    const buoc = o2 ? o2.offsetLeft - o1.offsetLeft : 0
    if (!(buoc > 0) || cho) { setTr(0); return }
    const can = Math.ceil((el.scrollLeft + 2 * el.clientWidth) / buoc) + 1; setN(x => Math.max(x, can))
    setTr((list.length - 1) * buoc + o1.offsetWidth > el.clientWidth + 2 ? Math.ceil(el.clientWidth / buoc) : 0)
  }
  /* Cuộn dừng ở phần ảnh nối thêm: lùi đúng 1 vòng, hình không đổi */
  const nghi = () => {
    const el = ref.current; if (!el) return
    const x = el.scrollLeft
    if (dich.current != null && Math.abs(x - dich.current) > 2 && x !== truoc.current) { truoc.current = x; henNghi(); return }   // còn đang chạy tới đích
    const w = vong()
    dich.current = null; truoc.current = -1
    if (w && !troi.current && el.scrollLeft >= w - 1) el.scrollLeft -= w
    capNhat()
  }
  const henNghi = () => { clearTimeout(hen.current); hen.current = setTimeout(() => nghiRef.current(), 140) }
  /* Tự trôi: dải ảnh chạy đều bằng hoạt ảnh transform (trình duyệt tự vẽ nên mượt), hết 1 vòng thì về đầu, hình không đổi.
     nguoc = ảnh trôi sang phải (các hàng xen kẽ trái / phải). Đứng lại từ từ khi rê chuột / đang chọn bằng bàn phím; bấm ‹ ›, tự cuộn, chạm thì chốt vị trí đang trôi vào khung cuộn rồi mới lướt */
  const troi = useRef(null), tay = useRef(0), henTay = useRef(0), nhip = useRef(0)
  const lech = () => { const t = troi.current; return t ? t.huong * t.dai * Math.min(1, (t.a.currentTime || 0) / t.tg) : 0 }
  const chot = () => {
    const t = troi.current, el = ref.current; if (!t) return
    const x = lech()
    troi.current = null; cancelAnimationFrame(nhip.current); t.a.cancel()
    if (el) el.scrollLeft += x
  }
  const doiToc = dich_ => {
    const t = troi.current; if (!t || t.toi === dich_) return
    t.toi = dich_
    const tu = t.a.playbackRate, luc = performance.now()
    const buoc_ = () => {
      if (troi.current !== t) return
      const k = Math.min(1, Math.max(0, (performance.now() - luc) / 400))
      t.a.playbackRate = tu + (dich_ - tu) * k
      if (k < 1) nhip.current = requestAnimationFrame(buoc_)
    }
    cancelAnimationFrame(nhip.current); buoc_()
  }
  const bat = () => {
    const el = ref.current, w = vong(); if (!el || !w || !day.current.animate) return
    if (el.scrollLeft >= w - 1) el.scrollLeft -= w
    if (nguoc && el.scrollLeft < 1) el.scrollLeft = w
    const huong = nguoc ? -1 : 1, dai = nguoc ? el.scrollLeft : w - el.scrollLeft, tg = dai / (w / list.length) * NHIP
    const a = day.current.animate([{ transform: 'translateX(0)' }, { transform: `translateX(${-huong * dai}px)` }], { duration: tg, fill: 'forwards' })
    const t = { a, dai, tg, huong, toi: 0 }
    a.playbackRate = 0
    a.onfinish = () => { if (troi.current !== t) return; const v = a.playbackRate; troi.current = null; a.cancel(); el.scrollLeft = nguoc ? w : 0; batRef.current(); if (troi.current) { troi.current.a.playbackRate = v; doiToc(1) } }
    troi.current = t
  }
  const capNhat = () => {
    const h = hangRef.current; if (!h) return
    const re = window.matchMedia('(hover: hover)').matches && h.matches(':hover')
    const chay = hien && tr > 0 && du && !cho && dich.current == null && !re && !h.querySelector(':focus-visible')
      && Date.now() - tay.current >= NGHI_TAY && !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (chay && !troi.current) bat()
    doiToc(chay ? 1 : 0)
  }
  const capNhatSau = () => requestAnimationFrame(() => cnRef.current())
  const doRef = useRef(do_), nghiRef = useRef(nghi), cnRef = useRef(capNhat), batRef = useRef(bat)
  doRef.current = do_; nghiRef.current = nghi; cnRef.current = capNhat; batRef.current = bat
  useEffect(() => {
    const el = ref.current
    if (!el || typeof ResizeObserver === 'undefined') return undefined
    const ro = new ResizeObserver(() => { chot(); doRef.current(); cnRef.current() }); ro.observe(el)
    return () => { ro.disconnect(); clearTimeout(hen.current); clearTimeout(henTay.current) }
  }, [])
  useEffect(do_, [list.length, cho, n])
  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined') return undefined
    const io = new IntersectionObserver(es => setHien(es[es.length - 1].isIntersecting))
    io.observe(hangRef.current)
    return () => io.disconnect()
  }, [])
  useEffect(() => {
    if (!hien || !tr || cho) return undefined
    if (!du) { setN(ANH_MAX); return undefined }
    const taiSan = () => {
      const el = ref.current, w = vong(); if (!el || !w) return
      const x = (el.scrollLeft + lech()) % w
      const o = Math.ceil(((nguoc ? (w - x) % w : x) + 2 * el.clientWidth) / (w / list.length) / 5) * 5
      setTai(x => Math.max(x, o))
    }
    taiSan()
    const cn = () => cnRef.current(), it = window.matchMedia('(prefers-reduced-motion: reduce)')
    const dau = setTimeout(cn, 500), t = setInterval(taiSan, 1500)   // chờ ảnh đầu kịp hiện rồi mới trôi
    it.addEventListener('change', cn)
    return () => { clearTimeout(dau); clearInterval(t); it.removeEventListener('change', cn); chot() }
  }, [hien, tr, du, cho, nguoc, list.length])
  /* ‹ ›: lướt 1 trang ảnh, dừng đúng mép ô */
  const luot = d => {
    chot()
    flushSync(() => setN(ANH_MAX))
    const el = ref.current, len = list.length, w = el ? vong() : 0
    if (!w) return
    const buoc = w / len, trang = Math.max(1, Math.floor((el.clientWidth + buoc - day.current.children[0].offsetWidth) / buoc))
    let i = Math.round((dich.current == null ? el.scrollLeft : dich.current) / buoc) + d * trang
    if (d < 0 && i < 0) { el.scrollLeft += w; i += len } else if (d > 0 && el.scrollLeft >= w) { el.scrollLeft -= w; i -= len }
    dich.current = Math.max(0, Math.min(i * buoc, el.scrollWidth - el.clientWidth))
    el.scrollTo({ left: dich.current, behavior: 'smooth' })
    henNghi()
  }
  const lat = (e, d) => { e.stopPropagation(); luot(d) }
  const cham = () => {
    chot(); dich.current = null; tay.current = Date.now()
    clearTimeout(henTay.current); henTay.current = setTimeout(() => cnRef.current(), NGHI_TAY + 50)
  }
  return (
    <div className="qs-sup-r" ref={hangRef} onClick={onOpen} onPointerEnter={capNhatSau} onPointerLeave={capNhatSau} onFocus={capNhatSau} onBlur={capNhatSau}>
      <div className="qs-sup-r-hd">
        <div className="qs-sup-r-lg" {...dropProps}>
          <span className={'qs-sup-r-av' + (logo && logoOk ? '' : ' chu')} onLoadCapture={() => setLogoOk(true)} onErrorCapture={() => setLogoOk(false)}>{!(logo && logoOk) && ini}{logo}</span>
          {logoBtn}
        </div>
        <div className="qs-sup-r-tt">
          <div className="l1"><button type="button" className="ten" title={'Xem nhà cung cấp ' + ten} onClick={e => { e.stopPropagation(); onOpen() }}>{ten}</button>{tag}</div>
          <div className="l2">{diaChi && <span className="dc" title={diaChi}><Icon name="mapPin" size={13} />{diaChi}</span>}{meta}</div>
        </div>
        {!cho && tr > 0 && (
          <div className="qs-sup-r-nav">
            <button type="button" title={'Ảnh trước của ' + ten} aria-label={'Ảnh trước của ' + ten} onClick={e => lat(e, -1)}><Icon name="chevronRight" size={16} className="lat" /></button>
            <button type="button" title={'Ảnh sau của ' + ten} aria-label={'Ảnh sau của ' + ten} onClick={e => lat(e, 1)}><Icon name="chevronRight" size={16} /></button>
          </div>
        )}
      </div>
      <div className="qs-sup-r-imgs" ref={ref} onWheel={e => { if (e.shiftKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) cham() }} onPointerDown={cham} onScroll={() => { do_(); henNghi() }}>
        <div className="qs-sup-r-day" ref={day}>
          {cho ? Array.from({ length: 24 }, (_, j) => <span key={j} className="qs-sup-r-im cho" />)
            : list.length ? list.slice(0, n).map((a, j) => <Anh key={a.src} a={a} onBad={bad_} tai={tai > 0 && (nguoc ? j <= 2 * tr || j >= list.length - tai : j < tai)} />)
              : <span className="qs-sup-r-none">Chưa có hình ảnh sản phẩm</span>}
          {!cho && du && tr > 0 && Array.from({ length: 3 * tr + 1 }, (_, j) => <Anh key={'v' + j} a={list[j % list.length]} onBad={bad_} lap tai={tai > 0 && (nguoc || tai >= list.length)} />)}
        </div>
      </div>
    </div>
  )
}

/* gon = chế độ Danh sách (logo, tên, dải ảnh cùng 1 hàng). hang = số nhà cung cấp vừa 1 trang (cỡ ảnh tính theo chiều cao màn hình trong supplierRow.css). Danh sách dài: vẽ dần khi kéo gần tới cuối */
export function SupplierRows({ items, hang, gon, vis, render }) {
  const [n, setN] = useState(BUOC)
  const moc = useRef(null)
  useMoreOnScroll(moc, () => setN(x => x + BUOC), [n, items.length, vis])
  return (
    <div className={'qs-sup-rows' + (gon ? ' gon' : '')} style={{ '--hang': hang }}>
      {items.slice(0, n).map(render)}
      {n < items.length && <div ref={moc} className="qs-sup-r-moc" />}
    </div>
  )
}
