import { useLayoutEffect, useRef, useState } from 'react'
import { kvHang_ } from './khuVuc.js'

/* Chip lọc khu vực ở đầu danh sách Đơn vị thiết kế: thu gọn đúng một hàng (vừa bao nhiêu chip thì hiện bấy nhiêu, còn lại sau nút "+N khu vực").
   Bề rộng từng chip đo ở hàng ẩn .do, nên đúng với mọi màn hình, cỡ chữ và tên khu vực.
   chips: kvChips_(), sel: khoá đang lọc ('' = tất cả), mo: đang hiện hết */
export default function KhuVucChips({ chips, sel, onSel, mo, setMo }) {
  const hop = useRef(null), thuoc = useRef(null)
  const [do_, setDo] = useState(null)   // {rong, gap, dau, them, o: {khoá: bề rộng}}
  useLayoutEffect(() => {
    const el = hop.current, t = thuoc.current
    const dem = () => {
      const rong = el.getBoundingClientRect().width; if (!rong) return   // trang đang ẩn
      const r = [...t.children].map(x => x.getBoundingClientRect()), o = {}
      chips.forEach((c, i) => { o[c.k] = r[i + 2].width })
      const moi = { rong, gap: r[1].left - r[0].right, dau: r[0].width, them: r[1].width, o }
      setDo(cu => (JSON.stringify(cu) === JSON.stringify(moi) ? cu : moi))
    }
    dem()
    const ro = new ResizeObserver(dem)
    ro.observe(el); ro.observe(t)
    return () => ro.disconnect()
  }, [chips])
  /* hai nút mở rộng / thu gọn thay nhau: chuyển tiêu điểm sang nút vừa hiện, bàn phím không bị rơi ra ngoài */
  const doi = useRef(false)
  const bat = v => { doi.current = true; setMo(v) }
  useLayoutEffect(() => {
    if (!doi.current) return
    doi.current = false
    const nut = hop.current.querySelector(mo ? '.qs-ntk-kvan' : '.gon > .qs-ntk-kvmore')
    if (nut) nut.focus({ preventScroll: true })
    if (!mo) hop.current.scrollIntoView({ block: 'nearest' })   // thu gọn từ cuối danh sách dài: đưa hàng chip về vùng đang nhìn
  }, [mo])
  const gon = kvHang_(chips, sel, do_)
  const { vis, more } = mo ? { vis: chips, more: 0 } : gon
  return (
    <div ref={hop} className="qs-ntk-kvbox" role="group" aria-label="Lọc theo khu vực">
      <div className={'qs-ntk-seg qs-ntk-kv' + (mo ? '' : gon.hep ? ' gon hep' : ' gon')}>
        <button type="button" aria-pressed={!sel} className={sel ? '' : 'on'} onClick={() => onSel('')}>Tất cả khu vực</button>
        {vis.map(c => <button type="button" key={c.k} aria-pressed={sel === c.k} className={sel === c.k ? 'on' : ''} onClick={() => onSel(sel === c.k ? '' : c.k)}>{c.ten}<small>{c.n}</small></button>)}
        {more > 0 && <button type="button" className="qs-ntk-kvmore" aria-expanded={false} title={'Hiện thêm ' + more + ' khu vực'} onClick={() => bat(true)}>+{more} khu vực</button>}
      </div>
      {mo && gon.more > 0 && <button type="button" className="qs-ntk-kvan" aria-expanded onClick={() => bat(false)}>Thu gọn</button>}
      <div className="do" aria-hidden="true">
        <div ref={thuoc} className="qs-ntk-seg qs-ntk-kv gon">
          <button type="button" tabIndex={-1}>Tất cả khu vực</button>
          <button type="button" tabIndex={-1}>+{chips.length} khu vực</button>
          {chips.map(c => <button type="button" tabIndex={-1} key={c.k}>{c.ten}<small>{c.n}</small></button>)}
        </div>
      </div>
    </div>
  )
}
