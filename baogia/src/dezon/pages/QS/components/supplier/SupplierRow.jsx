import { memo, useCallback, useEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import Icon from '../../../../components/ui/Icon'
import { useMoreOnScroll } from '../common/useMoreOnScroll'
import './supplierRow.css'

/* Chế độ xem "Hồ sơ" và "Danh sách" của trang Nhà cung cấp: mỗi nhà cung cấp 1 hàng = logo tròn + tên + địa chỉ, dải ảnh cuộn ngang ‹ › quay vòng (hết ảnh cuối nối lại ảnh đầu).
   Ảnh: ảnh sản phẩm của hãng; hãng chưa có ảnh sản phẩm thì ảnh bìa các dự án đang dùng hãng. */
const BUOC = 30        // số hàng vẽ thêm mỗi lần kéo gần cuối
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

export function SupplierRow({ ten, ini, logo, logoBtn, dropProps, tag, diaChi, meta, imgs, cho, onOpen }) {
  const ref = useRef(null), day = useRef(null), hangRef = useRef(null)   // khung cuộn · dải ảnh bên trong · cả hàng
  const [bad, setBad] = useState([])
  const [logoOk, setLogoOk] = useState(false)   // logo chưa tải xong / lỗi: hiện chữ viết tắt, không để ô trống
  const [n, setN] = useState(12)
  const [tr, setTr] = useState(0)   // số ô vừa 1 trang khi ảnh dài hơn khung; 0 = vừa khung, không cần ‹ ›
  const [tai, setTai] = useState(0)     // hàng đang hiện thì tải sẵn chừng này ô để lướt tới là có ảnh ngay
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
    const can = Math.ceil((el.scrollLeft + 2 * el.clientWidth) / buoc) + 1; setN(x => Math.max(x, can)); setTai(x => Math.max(x, can))
    setTr((list.length - 1) * buoc + o1.offsetWidth > el.clientWidth + 2 ? Math.ceil(el.clientWidth / buoc) : 0)
  }
  /* Cuộn dừng ở phần ảnh nối thêm: lùi đúng 1 vòng, hình không đổi */
  const nghi = () => {
    const el = ref.current; if (!el) return
    const x = el.scrollLeft
    if (dich.current != null && Math.abs(x - dich.current) > 2 && x !== truoc.current) { truoc.current = x; henNghi(); return }   // còn đang chạy tới đích
    const w = vong()
    dich.current = null; truoc.current = -1
    if (w && el.scrollLeft >= w - 1) el.scrollLeft -= w
  }
  const henNghi = () => { clearTimeout(hen.current); hen.current = setTimeout(() => nghiRef.current(), 140) }
  const doRef = useRef(do_), nghiRef = useRef(nghi)
  doRef.current = do_; nghiRef.current = nghi
  useEffect(() => {
    const el = ref.current
    if (!el || typeof ResizeObserver === 'undefined') return undefined
    const ro = new ResizeObserver(() => doRef.current()); ro.observe(el)
    return () => { ro.disconnect(); clearTimeout(hen.current) }
  }, [])
  useEffect(do_, [list.length, cho, n])
  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined') return undefined
    const io = new IntersectionObserver(es => setHien(es[es.length - 1].isIntersecting))
    io.observe(hangRef.current)
    return () => io.disconnect()
  }, [])
  /* ‹ ›: lướt 1 trang ảnh, dừng đúng mép ô */
  const luot = d => {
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
  const cham = () => { dich.current = null }   // tự cuộn / chạm giữa lúc đang lướt: thôi chạy tới đích
  return (
    <div className="qs-sup-r" ref={hangRef} onClick={onOpen}>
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
            : list.length ? list.slice(0, n).map((a, j) => <Anh key={a.src} a={a} onBad={bad_} tai={hien && j < tai} />)
              : <span className="qs-sup-r-none">Chưa có hình ảnh sản phẩm</span>}
          {!cho && du && tr > 0 && Array.from({ length: 3 * tr + 1 }, (_, j) => <Anh key={'v' + j} a={list[j % list.length]} onBad={bad_} lap />)}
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
