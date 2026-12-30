import { useLayoutEffect, useRef, useState } from 'react'
import { logoBg_, logoTron_ } from './logoBg'

/* Ảnh logo phủ kín khung (contain); tải xong thì nền khung lấy màu nền của logo để phần dư liền màu.
   tron = khung tròn: đặt ảnh sao cho phần nét của logo nằm trọn trong vòng tròn (logoTron_); tron="anh": ảnh chụp chữ nhật cũng phủ kín vòng tròn.
   Ảnh lỗi -> hiện ini (chữ viết tắt), khung thêm lớp 'none' (nền màu như chưa có logo) */
export default function LogoImg({ src, alt, ini, lazy, tron }) {
  const [bad, setBad] = useState('')
  const ref = useRef(null)
  const noneRef = useRef(false)
  // useLayoutEffect: dọn trước khi React ghi className mới của khung (ảnh lỗi rồi đổi / gỡ logo không giữ lớp 'none' thừa)
  useLayoutEffect(() => {
    const p = ref.current && ref.current.parentElement
    return () => {
      if (!p) return
      p.style.background = ''
      if (ref.current) ref.current.style.cssText = ''
      if (noneRef.current) { p.classList.remove('none'); noneRef.current = false }
    }
  }, [src])
  if (bad === src) return ini
  return (
    // ?cors: tách khỏi bản <img> thường của cùng file trong bộ nhớ đệm trình duyệt (bản đó không có header CORS, dùng lại sẽ báo lỗi ảnh)
    <img ref={ref} src={/\/files\/[^?]*$/.test(src) ? src + '?cors=1' : src} alt={alt} loading={lazy ? 'lazy' : undefined} crossOrigin={/\/files\//.test(src) ? 'anonymous' : undefined}
      onLoad={e => { const im = e.currentTarget, p = im.parentElement; if (!p) return; p.style.background = logoBg_(im); if (tron) Object.assign(im.style, logoTron_(im, tron === 'anh')); else im.style.objectFit = fitCover_(im, p) ? 'cover' : '' }}
      onError={e => {
        const p = e.currentTarget.parentElement
        if (p) { p.style.background = ''; if (!p.classList.contains('none')) { p.classList.add('none'); noneRef.current = true } }
        setBad(src)
      }} />
  )
}
/* Ảnh gần đúng tỉ lệ khung (lệch <= 30%, vd logo tự tải lên như Lyk) thì phủ kín khung (cover, xén rất ít); lệch nhiều thì hiện đủ (contain) trên nền cùng màu logo */
function fitCover_(im, p) {
  const r = p.clientWidth / Math.max(p.clientHeight, 1), ri = im.naturalWidth / Math.max(im.naturalHeight, 1)
  return ri > 0 && r > 0 && Math.abs(ri / r - 1) <= 0.3
}
