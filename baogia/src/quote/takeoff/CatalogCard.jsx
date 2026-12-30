import { memo } from 'react'
import ProductThumb from '../../ui/ProductThumb'
import { imgUrl } from '../../api/files'
import { money } from '../../lib/format'
import Icon from './CatalogIcon'
import { fullName, kidName, priceHidden, priceOf, productKey, specChips } from './CatalogModel'

function Price({ p, cls }) {
  if (priceHidden(p)) return null
  const v = priceOf(p)
  return <span className={cls + (v == null ? ' bgt-cat-noprice' : '')}>{v == null ? 'Chưa có giá' : money(v) + ' đ'}</span>
}
function Thumb({ p, name, size, onOpenImage }) {
  const src = p.hinhAnh ? imgUrl(String(p.hinhAnh).split('\n')[0].trim()) : ''
  return <ProductThumb product={{ ten: name }} size={size} src={src} onClick={onOpenImage && (() => onOpenImage(src))} />
}
function AddBtn({ cls, size, name, n, onClick }) {
  const tip = 'Thêm ' + name + ' vào bảng báo giá' + (n ? ' (đã có ' + n + ' dòng)' : '')
  return (
    <button type="button" className={cls + ' bgt-cat-add'} title={tip} aria-label={tip} onClick={onClick}>
      <Icon name="plus" size={size} stroke={2.8} />{n > 0 && <i>{n}</i>}
    </button>
  )
}

/* 1 thẻ sản phẩm + danh sách biến thể bung ngay dưới, như thẻ danh mục của Bóc tách.
   Props: g ({no, p, kids} của groupVariants), open, used (Map productKey -> số dòng), onAdd(p) (thiếu = chỉ xem), onFav(p) (thiếu = ẩn sao),
          onToggle(key), onOpenImage(src), drag ({start(e, p), end()}; thiếu = không kéo được) */
export default memo(function CatalogCard({ g, open, used, onAdd, onFav, onToggle, onOpenImage, drag }) {
  const { p, kids, no } = g
  const name = fullName(p), specs = specChips(p)
  const count = x => (used && used.get(productKey(x))) || 0
  const grab = x => (drag ? { draggable: true, onDragStart: e => drag.start(e, x), onDragEnd: drag.end } : null)
  const favTip = (p.yeuThich ? 'Bỏ ' + name + ' khỏi' : 'Thêm ' + name + ' vào') + ' sản phẩm yêu thích'
  return (
    <>
      <div className={'qs-bd-product bgt-cat-card' + (open ? ' qs-bdc-cbopen' : '')} {...grab(p)}>
        <span className="qs-bd-product-no">{no}</span>
        <div className="qs-bd-product-thumb"><Thumb p={p} name={name} size={76} onOpenImage={onOpenImage} /></div>
        <div className="qs-bd-product-main">
          <div className="qs-bd-product-name" title={p.ma ? 'Mã: ' + p.ma : undefined}>{name}</div>
          <Price p={p} cls="qs-bd-product-price" />
        </div>
        <div className="qs-bd-product-actions">
          {onFav && <button type="button" className={'qs-bd-heart' + (p.yeuThich ? ' on' : '')} aria-pressed={!!p.yeuThich} title={favTip} aria-label={favTip} onClick={() => onFav(p)}><Icon name="star" size={18} /></button>}
          {onAdd && <AddBtn cls="qs-bd-add" size={16} name={name} n={count(p)} onClick={() => onAdd(p)} />}
        </div>
        {(p.thuongHieu || kids.length > 0 || specs.length > 0) && (
          <div className="qs-bd-product-tags">
            {(p.thuongHieu || kids.length > 0) && (
              <div className="qs-bd-chips">
                {p.thuongHieu && <span className="qs-bd-chip brand">{p.thuongHieu}</span>}
                {kids.length > 0 && (
                  <button type="button" className={'qs-bd-chip variant qs-bdc-chipbtn' + (open ? ' on' : '')} aria-expanded={open}
                    title={(open ? 'Thu gọn ' : 'Xem ') + (kids.length + 1) + ' biến thể của ' + name} onClick={() => onToggle(g.key)}>
                    <Icon name="copy" size={11} />Biến thể {kids.length + 1}<span className={'qs-bd-caret' + (open ? ' up' : '')} />
                  </button>
                )}
              </div>
            )}
            {specs.length > 0 && <div className="qs-bdc-specs">{specs.map(s => <span key={s.t} className={s.k ? 'k' : ''} title={s.t}>{s.t}</span>)}</div>}
          </div>
        )}
      </div>
      {open && kids.length > 0 && (
        <div className="qs-bdc-cc bt">
          <div className="qs-bdc-cc-h">Biến thể của sản phẩm<i>{kids.length + 1}</i></div>
          {kids.map((x, i) => {
            const lb = kidName(x, p)
            return (
              <div key={x.recordId || i} className="qs-bdc-ccr bgt-cat-kid" {...grab(x)}>
                <span className="qs-bdc-ccr-no">{no}.{i + 2}</span>
                <span className="qs-bdc-ccr-th"><Thumb p={x} name={lb} size={56} onOpenImage={onOpenImage} /></span>
                <span className="qs-bdc-ccr-m"><b title={fullName(x)}>{lb}</b></span>
                <Price p={x} cls="qs-bdc-ccr-p" />
                {onAdd && <AddBtn cls="qs-bdc-ccr-add" size={13} name={fullName(x)} n={count(x)} onClick={() => onAdd(x)} />}
              </div>
            )
          })}
        </div>
      )}
    </>
  )
})
