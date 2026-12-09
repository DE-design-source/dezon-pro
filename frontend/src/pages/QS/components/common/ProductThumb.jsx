import { useState } from 'react'
import QsIcon from './QsIcon'
import './common.css'

/* Ảnh sản phẩm thu nhỏ (thay breakdown/PaintThumb). Ảnh thật lấy qua mediaUrl, caller truyền vào src
   (component dùng chung không tự gọi API). Không có ảnh -> ô xám có icon ảnh (bản gốc: .noimg, PUB/boc.js:691).
   Ảnh lỗi -> ô xám có icon ảnh như khi không có ảnh (bản gốc chỉ ẩn ảnh, PUB/muahang.js:40).
   Props: product (để lấy alt = product.ten), size = 34 (px, ô vuông), src (URL ảnh đầu tiên, đã tuyệt đối),
          onClick (tuỳ chọn, vd. mở ImgViewer; có thì con trỏ là kính lúp), className, title,
          fill (không đặt rộng / cao: khung do CSS của nơi dùng quyết định, size chỉ còn là cỡ icon). */
export default function ProductThumb({ product, size = 34, src, onClick, className = '', title, fill }) {
  const [bad, setBad] = useState('')
  const broken = !!src && bad === src
  const ok = !!src && !broken
  const box = fill ? undefined : { width: size, height: size }
  const cls = `qsc-thumb${ok ? '' : ' none'}${onClick && ok ? ' click' : ''}${className ? ' ' + className : ''}`

  // ảnh lỗi (file không còn trên máy chủ...) -> hiện icon ảnh như ô không ảnh, không để ô trắng (phiếu IT #2 / #55)
  return (
    <span className={cls} style={box} title={broken ? 'Không tải được ảnh' : title} onClick={ok && onClick ? onClick : undefined}>
      {ok
        ? <img src={src} alt={(product && product.ten) || ''} loading="lazy" draggable="false" onError={() => setBad(src)} />
        : <QsIcon name="image" size={Math.max(12, Math.round(size * 0.5))} />}
    </span>
  )
}
