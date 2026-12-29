import QsIcon from '../../common/QsIcon'
import ProductThumb from '../../common/ProductThumb'
import { mediaUrl } from '../../../api/files'
import { money } from '../../../lib/format.js'
import { ctOf_ } from '../../../lib/phantho.js'
import { ptInfo_, ptLoaiNgan_ } from './ptCore'
import { ptSelKey_, ptAnh1Raw_, ptGia_, ptColHide_ } from './ptModel'

/* Lưới / Danh sách của bảng công tác: CÙNG khung thẻ qspl-pc của list/SpCards (ảnh, chọn, ★, trạng thái, tên, mã · dòng SP, giá, nút).
   Danh sách thêm vài dòng "nhãn: giá trị" (NCC, ĐVT, loại báo giá, mô tả ngắn).
   Props: layout ('grid' | 'list'), rows (dòng của trang), sel, ovr, projData, canDuyet, on (cùng bộ hàm với PtTable: open, fav, add, duyet, editCt, selToggle, img) */
export default function PtCards({ layout, rows, sel, ovr, projData, canDuyet, on }) {
  if (!rows.length) return <div className={`qspl-cards qsppt-cards ${layout}`} data-sp-wrap="1"><div className="qspl-empty">Không có công tác nào khớp bộ lọc.</div></div>
  const hDg = ptColHide_('dg'), hCk = ptColHide_('dgCK')
  return (
    <div className={`qspl-cards qsppt-cards ${layout}`} data-sp-wrap="1">
      {rows.map(r => {
        const c = ctOf_(r.a), key = ptSelKey_(r), isSel = !!sel[key]
        const im = ptAnh1Raw_(r, c ? null : ptInfo_(r.ten, projData))
        const g = ptGia_(r, ovr)
        const gia = !hCk && g.dgCK ? g.dgCK : (!hDg ? (Number(r.dg) || 0) : 0)
        const specs = layout === 'list' ? [['Nhà cung cấp', r.ncc], ['Đơn vị tính', r.dvt], ['Loại báo giá', ptLoaiNgan_(r.loai)], ['Ghi chú', r.gc]]
          .filter(x => x[1] != null && x[1] !== '') : []
        return (
          <div key={(c && c.id) || key} className={`qspl-pc${isSel ? ' sel' : ''}`} onClick={on.open ? () => on.open(r) : undefined}>
            <div className="qspl-pc-img">
              <ProductThumb product={{ ten: r.ten }} size={layout === 'grid' ? 160 : 96} src={im ? mediaUrl(im) : ''} title={im ? 'Bấm để xem ảnh lớn' : undefined}
                onClick={im ? e => { e.stopPropagation(); on.img(mediaUrl(im)) } : undefined} />
              <input type="checkbox" className="qspl-ck qspl-pc-ck" checked={isSel} title="Chọn"
                onClick={e => e.stopPropagation()} onChange={e => on.selToggle(key, e.target.checked)} />
              {c && <button type="button" className={`qspl-pc-fav${c.yeuThich ? ' on' : ''}`} title={c.yeuThich ? 'Bỏ khỏi công tác yêu thích' : 'Thêm vào công tác yêu thích'}
                onClick={e => { e.stopPropagation(); on.fav(r) }}><QsIcon name="star" size={15} /></button>}
            </div>
            <div className="qspl-pc-body">
              <div className="qspl-pc-top">
                {c ? <span className={`qspl-duyet${c.daDuyet ? ' on' : ''}`}>{c.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}</span>
                  : <span className="qspl-duyet qsppt-mau">Thư viện mẫu</span>}
              </div>
              <b className="qspl-pc-name" title={r.ten}>{r.ten}</b>
              <span className="qspl-code">{[r.maSP, r.nhom].filter(Boolean).join(' · ')}</span>
              {specs.length > 0 && (
                <dl className="qspl-pc-specs">
                  {specs.map(s => <div key={s[0]}><dt>{s[0]}</dt><dd title={String(s[1])}>{s[1]}</dd></div>)}
                </dl>
              )}
            </div>
            <div className="qspl-pc-foot">
              <div className="qspl-pc-price">
                {gia ? <b>{money(gia)}<span className="unit">đ{r.dvt ? ' / ' + r.dvt : ''}</span></b> : null}
              </div>
              <div className="qspl-pc-acts" onClick={e => e.stopPropagation()}>
                {c && canDuyet && <button type="button" className={`qspl-act ${c.daDuyet ? 'undo' : 'ok'}`} title={c.daDuyet ? 'Bỏ duyệt' : 'Duyệt công tác này'} onClick={() => on.duyet(r)}><QsIcon name="check" size={15} /></button>}
                {c && <button type="button" className="qspl-act edit" title="Cập nhật công tác" onClick={() => on.editCt(r)}><QsIcon name="edit" size={15} /></button>}
                <button type="button" className="qspl-pc-add" title="Thêm vào bảng khái toán của dự án đang chọn" onClick={() => on.add(r)}><QsIcon name="plus" size={14} />Thêm</button>
              </div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
