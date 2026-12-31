import { useEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'

/* Dải ảnh của kiểu xem Danh sách ở trang Nhà cung cấp (SupplierRow.jsx), cùng cách chạy với SupplierRow của app baogia: đứng yên, lướt bằng ‹ › hoặc cuộn tay, hết ảnh cuối nối lại ảnh đầu.
   Vào: list = ảnh của hàng, cho = đang chờ dữ liệu, max = số ảnh tối đa.
   Ra: ref khung cuộn / dải ảnh / cả hàng, n = số ảnh đang vẽ, tr = số ô vừa 1 trang (0 = vừa khung), du = đã vẽ hết ảnh,
   taiNgay(j) = ô tải ảnh ngay, luot(±1) = lướt 1 trang, khung = sự kiện gắn vào khung cuộn */
export function useDaiAnh({ list, cho, max }) {
  const ref = useRef(null), day = useRef(null), hangRef = useRef(null)
  const [n, setN] = useState(12)
  const [tr, setTr] = useState(0)   // số ô vừa 1 trang khi ảnh dài hơn khung; 0 = vừa khung, không cần ‹ ›
  const [tai, setTai] = useState(0)     // hàng đang hiện thì tải sẵn chừng này ô để lướt tới là có ảnh ngay
  const [hien, setHien] = useState(false)
  const dich = useRef(null), hen = useRef(0), truoc = useRef(-1)   // dich = vị trí đang chạy tới (bấm nhanh thì cộng dồn từ đây)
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
    flushSync(() => setN(max))
    const el = ref.current, len = list.length, w = el ? vong() : 0
    if (!w) return
    const buoc = w / len, trang = Math.max(1, Math.floor((el.clientWidth + buoc - day.current.children[0].offsetWidth) / buoc))
    let i = Math.round((dich.current == null ? el.scrollLeft : dich.current) / buoc) + d * trang
    if (d < 0 && i < 0) { el.scrollLeft += w; i += len } else if (d > 0 && el.scrollLeft >= w) { el.scrollLeft -= w; i -= len }
    dich.current = Math.max(0, Math.min(i * buoc, el.scrollWidth - el.clientWidth))
    el.scrollTo({ left: dich.current, behavior: 'smooth' })
    henNghi()
  }
  const cham = () => { dich.current = null }   // tự cuộn / chạm giữa lúc đang lướt: thôi chạy tới đích
  return {
    ref, day, hangRef, n, tr, du, luot,
    taiNgay: j => hien && j < tai,
    khung: { onWheel: e => { if (e.shiftKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) cham() }, onPointerDown: cham, onScroll: () => { do_(); henNghi() } },
  }
}
