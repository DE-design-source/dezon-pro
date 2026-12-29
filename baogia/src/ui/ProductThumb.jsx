import { useState } from 'react'
import Icon from './Icon'

/* Ảnh sản phẩm thu nhỏ. Không có ảnh hoặc ảnh lỗi -> ô xám có icon ảnh.
   Props: product (alt = product.ten), size (px, ô vuông), src (URL tuyệt đối), onClick (có thì con trỏ là kính lúp) */
export default function ProductThumb({ product, size = 34, src, onClick }) {
  const [bad, setBad] = useState('')
  const broken = !!src && bad === src
  const ok = !!src && !broken
  return (
    <span className={'qsc-thumb' + (ok ? '' : ' none') + (onClick && ok ? ' click' : '')} style={{ width: size, height: size }}
      title={broken ? 'Không tải được ảnh' : undefined} onClick={ok ? onClick : undefined}>
      {ok
        ? <img src={src} alt={(product && product.ten) || ''} loading="lazy" draggable="false" onError={() => setBad(src)} />
        : <Icon name="image" size={Math.max(12, Math.round(size * 0.5))} className="qsc-ico" />}
    </span>
  )
}
