import QsIcon from '../../common/QsIcon'
import ProductThumb from '../../common/ProductThumb'
import { imgUrl } from '../../../api/files'
import { money } from '../../../lib/format.js'
import { spColVal_, spKey_ } from './spModel'
import { useSpItems, spDeny, spHideCol, spCardDl, spCardLe, spGiaHid } from './spItems'

/* Kiểu xem Lưới (thẻ) và Danh sách (mỗi sản phẩm 1 hàng ngang, thêm thông số chính) của trang Sản phẩm, theo bản thiết kế.
   Cùng dữ liệu / phân trang / chọn nhiều với bảng (SpTable); bỏ các dòng phụ của combo (dòng SP đi kèm, ghi chú, tổng combo).
   Props: layout ('grid' | 'list'), cols (cột đang hiện: Danh sách lấy các cột thông số làm dòng "nhãn: giá trị"), rows, sel,
          skuCount(p), canDuyet, on (cùng bộ hàm với SpTable: open, fav, add, duyet, editP, selToggle, btToggle),
          onClear (có tìm / lọc đang bật: nút bỏ hết ở trạng thái rỗng) */
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')
const SPEC_MAX = 6
const DA_CO = ['ten_sp', 'ma_sp', 'thuong_hieu', 'link_datasheet']   // đã hiện ở tên / dòng mã, không lặp trong thông số

export default function SpCards({ layout, cols, rows, sel, hitKey = '', skuCount, canDuyet, on, onClear }) {
  useSpItems()
  const items = rows.filter(r => !r.m.k)
  const hAnh = spHideCol('thumb'), hMa = spHideCol('ma_sp'), hTH = spHideCol('thuong_hieu'), hSku = spHideCol('sku'), hCb = spDeny('combo'), hDuyet = spHideCol('duyet')
  const dl = spCardDl(), le = spCardLe()   // giá đại lý, giá bán lẻ trên thẻ
  if (!items.length) return (
    <div className="wb-empty" data-sp-wrap="1">
      {onClear ? 'Không có sản phẩm khớp bộ lọc.' : 'Chưa có sản phẩm.'}
      {onClear && <p><button type="button" className="wb-btn" onClick={onClear}>Bỏ tìm và lọc</button></p>}
    </div>
  )
  const specCols = cols.filter(c => c.e && !c.e.money && DA_CO.indexOf(c.e.col) < 0).slice(0, SPEC_MAX)
  return (
    <div className={`wb-sp-cards ${layout}`} data-sp-wrap="1">
      {items.map(r => {
        const p = r.p, key = spKey_(p), isSel = !!sel[key], isHit = !!hitKey && key === hitKey, n = skuCount(p), an = spGiaHid(p)   // an: giá bị ẩn theo người tạo
        const specs = layout === 'list' ? specCols.map(c => [c.label, spColVal_(p, c.e.col)]).filter(x => x[1] !== '' && x[1] != null) : []
        const src = hAnh ? '' : img1(p.hinhAnh)
        const ban = Number(dl ? p.donGiaBan : p.giaBanLe) || 0, goc = dl && le ? Number(p.giaBanLe) || 0 : 0
        return (
          <article key={key} data-sp-key={key} className={`wb-sp-card${isSel ? ' sel' : ''}${isHit ? ' qspl-hit' : ''}${r.kid ? ' kid' : ''}${on.open ? ' go' : ''}`} onClick={on.open ? () => on.open(p) : undefined}>
            <div className="wb-ph contain wb-sp-img">
              {src ? <ProductThumb product={p} size={96} fill src={src} title="Bấm để xem ảnh lớn"
                onClick={on.img ? e => { e.stopPropagation(); on.img(p) } : undefined} /> : 'Ảnh sản phẩm'}
              <input type="checkbox" className="wb-sp-ck" checked={isSel} title="Chọn" aria-label={'Chọn ' + (p.ten || p.ma || 'sản phẩm')}
                onClick={e => e.stopPropagation()} onChange={e => on.selToggle(key, e.target.checked)} />
              {canDuyet && !p.spChung && <button type="button" className={`wb-sp-ok${p.daDuyet ? ' on' : ''}`} title={p.daDuyet ? 'Bỏ duyệt' : 'Duyệt sản phẩm này'} aria-label={p.daDuyet ? 'Bỏ duyệt' : 'Duyệt sản phẩm này'}
                onClick={e => { e.stopPropagation(); on.duyet(p) }}><QsIcon name="check" size={16} /></button>}
            </div>
            <div className="wb-sp-body">
              <div className="wb-sp-top">
                {hDuyet ? <span /> : <span className={`wb-sp-st${p.daDuyet ? ' ok' : ''}`}>{p.daDuyet ? '✓ Đã duyệt' : '● Chưa duyệt'}</span>}
                <span className="wb-sp-bt">
                  {p.comboN && !hCb ? <span title={'Combo ' + p.comboN + ' sản phẩm đi kèm'}>Combo {p.comboN}</span> : null}
                  {r.bt ? <button type="button" title={r.bt.mo ? 'Thu gọn các biến thể' : 'Xem các biến thể'} aria-expanded={!!r.bt.mo} onClick={e => { e.stopPropagation(); on.btToggle(r.bt.key) }}>{r.bt.n} biến thể</button>
                    : n > 1 && !hSku ? <span title={n + ' biến thể cùng mã ' + (hMa ? '' : p.ma || '')}>{n} biến thể</span> : null}
                </span>
              </div>
              <div className="wb-sp-name" title={p.ten || ''}>{p.ten || ''}</div>
              <div className="wb-sp-code">{[hMa ? '' : p.ma, hTH ? '' : p.thuongHieu].filter(Boolean).join(' · ')}</div>
              {specs.length > 0 && (
                <dl className="wb-sp-specs">
                  {specs.map(s => <div key={s[0]}><dt>{s[0]}:</dt><dd title={String(s[1])}>{s[1]}</dd></div>)}
                </dl>
              )}
            </div>
            <div className="wb-sp-foot" onClick={e => e.stopPropagation()}>
              {(dl || le) && !an && (
                <div className="wb-sp-price">{ban > 0 ? <b>{money(ban)} đ</b> : <span>Chưa có giá</span>}{ban > 0 && goc > ban && <> <s>{money(goc)} đ</s></>}</div>
              )}
              <div className="wb-sp-acts">
                {on.open && <button type="button" className="wb-btn ink" onClick={() => on.open(p)}>Xem sản phẩm</button>}
                {!p.spChung && <button type="button" className="wb-btn cfg" title="Cập nhật sản phẩm" onClick={() => on.editP(p)}>Cấu hình</button>}
              </div>
              <div className="wb-sp-acts">
                <button type="button" className={`wb-btn${p.daDuyet ? '' : ' off'}`} aria-disabled={!p.daDuyet} title={p.daDuyet ? 'Ghi danh vào dự án' : 'Sản phẩm chưa duyệt'} onClick={() => on.add(p)}>+ Dự án</button>
                <button type="button" className="wb-btn" aria-pressed={!!p.yeuThich} title={p.yeuThich ? 'Bỏ khỏi sản phẩm yêu thích' : 'Thêm vào sản phẩm yêu thích'} onClick={() => on.fav(p)}>{p.yeuThich ? '♥' : '♡'} Yêu thích</button>
              </div>
            </div>
          </article>
        )
      })}
    </div>
  )
}
