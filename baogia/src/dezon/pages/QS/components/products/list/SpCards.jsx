import QsIcon from '../../common/QsIcon'
import ProductThumb from '../../common/ProductThumb'
import { imgUrl } from '../../../api/files'
import { money } from '../../../lib/format.js'
import { spColVal_, spKey_ } from './spModel'
import { useSpItems, spDeny, spHideCol, spCardDl, spCardLe, spGiaHid } from './spItems'

/* Chế độ xem Lưới (thẻ như trang thương mại điện tử) và Danh sách (mỗi SP 1 hàng ngang, ảnh lớn + thông số chính) của tab Danh sách SP.
   Cùng dữ liệu / phân trang / chọn nhiều với bảng (SpTable); bỏ các dòng phụ của combo (dòng SP đi kèm, ghi chú, tổng combo).
   Props: layout ('grid' | 'list'), cols (cột đang hiện: Danh sách lấy các cột thông số làm dòng "nhãn: giá trị"), rows, sel,
          skuCount(p), canDuyet, on (cùng bộ hàm với SpTable: open, fav, add, duyet, editP, selToggle, btToggle) */
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')
const SPEC_MAX = 6
const DA_CO = ['ten_sp', 'ma_sp', 'thuong_hieu', 'link_datasheet']   // đã hiện ở tên / dòng mã, không lặp trong thông số

export default function SpCards({ layout, cols, rows, sel, hitKey = '', skuCount, canDuyet, on }) {
  useSpItems()
  const items = rows.filter(r => !r.m.k)
  const hAnh = spHideCol('thumb'), hMa = spHideCol('ma_sp'), hTH = spHideCol('thuong_hieu'), hSku = spHideCol('sku'), hCb = spDeny('combo')
  const dl = spCardDl(), le = spCardLe()   // giá đại lý, giá bán lẻ trên thẻ
  if (!items.length) return <div className={`qspl-cards ${layout}`} data-sp-wrap="1"><div className="qspl-empty">Không có sản phẩm khớp bộ lọc.</div></div>
  const specCols = cols.filter(c => c.e && !c.e.money && DA_CO.indexOf(c.e.col) < 0).slice(0, SPEC_MAX)
  return (
    <div className={`qspl-cards ${layout}`} data-sp-wrap="1">
      {items.map(r => {
        const p = r.p, key = spKey_(p), isSel = !!sel[key], isHit = !!hitKey && key === hitKey, n = skuCount(p), an = spGiaHid(p)   // an: giá bị ẩn theo người tạo
        const specs = layout === 'list' ? specCols.map(c => [c.label, spColVal_(p, c.e.col)]).filter(x => x[1] !== '' && x[1] != null) : []
        return (
          <div key={key} data-sp-key={key} className={`qspl-pc${isSel ? ' sel' : ''}${isHit ? ' qspl-hit' : ''}${r.kid ? ' kid' : ''}`} onClick={on.open ? () => on.open(p) : undefined}>
            <div className="qspl-pc-img">
              <ProductThumb product={p} size={layout === 'grid' ? 160 : 96} fill src={hAnh ? '' : img1(p.hinhAnh)} title={hAnh ? undefined : 'Bấm để xem ảnh lớn'}
                onClick={p.hinhAnh && on.img ? e => { e.stopPropagation(); on.img(p) } : undefined} />
              <input type="checkbox" className="qspl-ck qspl-pc-ck" checked={isSel} title="Chọn"
                onClick={e => e.stopPropagation()} onChange={e => on.selToggle(key, e.target.checked)} />
              <div className="qspl-pc-imgacts">
                {canDuyet && !p.spChung && <button type="button" className={`qspl-pc-fav ${p.daDuyet ? 'undo' : 'ok'}`} title={p.daDuyet ? 'Bỏ duyệt' : 'Duyệt sản phẩm này'} onClick={e => { e.stopPropagation(); on.duyet(p) }}><QsIcon name="check" size={15} /></button>}
                <button type="button" className={`qspl-pc-fav${p.yeuThich ? ' on' : ''}`} title={p.yeuThich ? 'Bỏ khỏi sản phẩm yêu thích' : 'Thêm vào sản phẩm yêu thích'}
                  onClick={e => { e.stopPropagation(); on.fav(p) }}><QsIcon name="star" size={15} /></button>
              </div>
            </div>
            <div className="qspl-pc-body">
              <div className="qspl-pc-top">
                {n > 1 && !hSku && !r.bt && <span className="qspl-sku multi" title={n + ' biến thể cùng mã ' + (p.ma || '')}>{n} SKU</span>}
              </div>
              <b className="qspl-pc-name" title={p.ten || ''}>{p.ten || ''}</b>
              <span className="qspl-code">{[hMa ? '' : p.ma, hTH ? '' : p.thuongHieu].filter(Boolean).join(' · ')}</span>
              {((p.comboN && !hCb) || r.bt) ? (
                <span className="qspl-tags">
                  {p.comboN && !hCb ? <span className="qspl-cbn" title={'Combo ' + p.comboN + ' sản phẩm đi kèm — bấm thẻ để xem chi tiết'}><QsIcon name="layers" size={11} />Combo <b>{p.comboN}</b></span> : null}
                  {r.bt ? <button type="button" className="qspl-cbn bt" title="Xem các biến thể" onClick={e => { e.stopPropagation(); on.btToggle(r.bt.key) }}><QsIcon name="copy" size={11} />Biến thể <b>{r.bt.n}</b></button> : null}
                </span>
              ) : null}
              {specs.length > 0 && (
                <dl className="qspl-pc-specs">
                  {specs.map(s => <div key={s[0]}><dt>{s[0]}</dt><dd title={String(s[1])}>{s[1]}</dd></div>)}
                </dl>
              )}
              <div className="qspl-pc-price">
                {dl && !an && <b>{money(p.donGiaBan)}<span className="unit">đ</span></b>}
                {dl && le && !an && Number(p.giaBanLe) > Number(p.donGiaBan) && <s>{money(p.giaBanLe)}đ</s>}
                {!dl && le && !an && <b>{money(p.giaBanLe)}<span className="unit">đ</span></b>}
              </div>
            </div>
            <div className="qspl-pc-foot">
              <div className="qspl-pc-acts" onClick={e => e.stopPropagation()}>
                {on.open && <button type="button" className="qspl-pc-view" onClick={() => on.open(p)}><QsIcon name="eye" size={14} />Xem sản phẩm</button>}
                {!p.spChung && <button type="button" className="qspl-pc-cfg" title="Cập nhật sản phẩm" onClick={() => on.editP(p)}><QsIcon name="sliders" size={14} />Định cấu hình</button>}
              </div>
              <div className="qspl-pc-links" onClick={e => e.stopPropagation()}>
                <button type="button" className={p.daDuyet ? '' : 'off'} aria-disabled={!p.daDuyet} title={p.daDuyet ? 'Ghi danh vào dự án' : 'Sản phẩm chưa duyệt'} onClick={() => on.add(p)}>Thêm vào dự án</button>
                <span>|</span>
                <button type="button" onClick={() => on.fav(p)}>{p.yeuThich ? 'Bỏ yêu thích' : 'Yêu thích'}</button>
              </div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
