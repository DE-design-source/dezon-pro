import { useMemo, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import ProductThumb from '../../common/ProductThumb'
import { imgUrl } from '../../../api/files'
import { money } from '../../../lib/format.js'
import { inNode_, nodeName } from '../../../lib/tree.js'
import { dezonUrl_, dezonLinkIn_ } from '../../../lib/dashModel.js'
import { projOptsCached } from '../../common/projOptsCache'
import SearchSelect from '../../common/SearchSelect'
import { spRemoveFromProject } from './spActions'
import { askCreateProject } from '../../project/projectActions'
import ProductModal from '../../purchase/ProductModal'
import { lsJson, lsSet } from './spModel'
import { useSpItems, spDeny, spHideCol } from './spItems'
import { rowHid } from '../../../lib/itemCols'

/* Panel trái "Sản phẩm trong dự án" (renderSpProjPanel_, spSwitchProject, dezonChip_/dezonSet_ - PUB/sanpham.js:46-79, dash.js:11-38).
   Props: qs (useQs()), dragOn (đang kéo SP từ bảng), onDropList() -> thả vào panel, onHide() thu gọn panel,
          part ('head' = chỉ hàng tiêu đề, đặt trên băng xanh · 'body' = phần còn lại · không có = cả hai). */
const img1 = v => imgUrl(String(v || '').split('\n')[0].trim())
/* Chế độ xem danh sách trong panel (chỉ biểu tượng, nhớ trong máy qs_pplayout): Thẻ (như cột Hạng mục Bóc tách) · Danh sách gọn · Lưới ảnh */
const PP_LAYOUTS = [
  ['card', 'Thẻ', <svg key="c" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="4" width="18" height="7" rx="1.5" /><rect x="3" y="13" width="18" height="7" rx="1.5" /></svg>],
  ['list', 'Danh sách gọn', <QsIcon key="l" name="list" size={15} />],
  ['grid', 'Lưới ảnh', <svg key="g" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></svg>],
]

/* onOpen(line) (tuỳ chọn): bấm 1 sản phẩm trong danh sách -> mở cột Thông tin sản phẩm (như Bóc tách); activeId = lineId đang mở */
export default function ProjPanel({ qs, dragOn, onDrop, onHide, part, node, onOpen, activeId }) {
  const { cur, projects, lines, products, selectProject, mutate, toast, ask, confirm, navigate } = qs
  const [xem, setXem] = useState(null)   // xem nhanh SP của dòng (khi không có cột Thông tin sản phẩm - onOpen)
  const [over, setOver] = useState(false)
  useSpItems()
  const gia = !spDeny('cardsPrice'), anh = !spHideCol('thumb'), th = !spHideCol('thuong_hieu')   // mục nhỏ của quyền
  const [lay, setLaySt] = useState(() => { const v = lsJson('qs_pplayout', 'card'); return PP_LAYOUTS.some(x => x[0] === v) ? v : 'card' })
  const setLay = v => { setLaySt(v); lsSet('qs_pplayout', JSON.stringify(v)) }
  /* Chỉ hiện sản phẩm thuộc hạng mục đang chọn ở đầu băng (node, vd. 3.2.6.1 Thiết bị đèn -> chỉ dòng thiết bị đèn); chưa chọn = tất cả */
  const allN = cur ? (lines || []).length : 0
  const shown = cur ? (lines || []).filter(l => inNode_(l, node)) : []
  const n = shown.length
  // xếp tên 1000+ dự án tốn: dùng bản đã xếp chung theo mảng projects (projOptsCache), ghép mục Tạo mới khi mảng đổi
  const opts = useMemo(() => projOptsCached(projects).concat([['__new__', '＋ Tạo dự án mới…']]), [projects])

  async function switchProject(v) {
    if (v === '__new__') { await askCreateProject(); return }
    if (!v) return
    await selectProject(v)
  }
  async function setLink() {
    const p = cur
    const v0 = await ask({ title: 'Link bài dự án trên dezon.vn', label: 'Dán link (để trống = bỏ link)', required: false,
      value: p.linkDezon || 'https://dezon.vn/', placeholder: 'https://dezon.vn/du-an/…', ok: 'Lưu link' })
    if (v0 == null) return
    const L = dezonLinkIn_(v0 && v0.v != null ? v0.v : v0)
    if (L.la && !await confirm('Link này không thuộc dezon.vn:\n' + L.v + '\n\nVẫn lưu?')) return
    try {
      await mutate.updateProject(p.maDA, { linkDezon: L.v })
      toast(L.v ? 'Đã gắn link Dezon cho dự án' : 'Đã bỏ link Dezon')
    } catch (e) { toast('Lỗi lưu link: ' + ((e && e.message) || e)) }
  }

  const link = cur ? String(cur.linkDezon || '').trim() : ''
  const chip = !cur ? null : link
    ? <a className="qspl-dz on" href={dezonUrl_(link)} target="_blank" rel="noopener" title={'Mở bài dự án trên dezon.vn — ' + dezonUrl_(link)}><QsIcon name="link" size={12} /><span>Dezon</span></a>
    : <button type="button" className="qspl-dz" title="Chưa gắn link bài dự án trên dezon.vn — bấm để dán link" onClick={setLink}><QsIcon name="link" size={12} /><span>Gắn link</span></button>

  const head = (
    <div className="qspl-pp-head">
      <span className="qspl-pp-ic"><QsIcon name="layers" size={16} /></span>
      <h3>Sản phẩm trong dự án</h3>
      <span className="qspl-pp-count" title={node ? (n + ' / ' + allN + ' sản phẩm của dự án thuộc ' + node + '.' + (nodeName(node) || '')) : (allN + ' sản phẩm trong dự án')}>{n}</span>
      {chip}
      <button type="button" className="qspl-pp-hide" title="Thu gọn panel (mở rộng bảng)" onClick={onHide}><QsIcon name="left" size={14} /></button>
    </div>
  )
  if (part === 'head') return head
  return (
    <div
      className={`qspl-pp${part === 'body' ? ' body' : ''}${dragOn ? ' drop-ready' : ''}${over ? ' drop-over' : ''}`}
      onDragOver={e => { if (!dragOn) return; e.preventDefault(); try { e.dataTransfer.dropEffect = 'copy' } catch (x) { /* bỏ qua */ } setOver(true) }}
      onDragLeave={e => { if (!e.relatedTarget || !e.currentTarget.contains(e.relatedTarget)) setOver(false) }}
      onDrop={e => { e.preventDefault(); setOver(false); onDrop() }}
    >
      {part !== 'body' && head}
      <SearchSelect className="sm qspl-pp-ss" allLabel={null} value={cur ? cur.maDA : ''} placeholder="Chọn hoặc tạo dự án - gõ để tìm"
        options={opts} onChange={switchProject} />
      {!cur
        ? <div className="qspl-pp-empty">Chưa chọn dự án.<br />Chọn dự án ở trên để bắt đầu ghi danh sản phẩm.</div>
        : (
          <>
            <div className="qspl-pp-sub2">
              <span>Danh sách sản phẩm tham gia</span>
              <span className="qspl-pp-lay" role="group" aria-label="Chế độ xem danh sách">
                {PP_LAYOUTS.map(x => (
                  <button type="button" key={x[0]} className={lay === x[0] ? 'on' : ''} title={'Xem dạng ' + x[1]} aria-label={'Xem dạng ' + x[1]} onClick={() => setLay(x[0])}>{x[2]}</button>
                ))}
              </span>
            </div>
            <div className={`qspl-pp-list ${lay}`}>
              {shown.length ? shown.map((l, i) => {
                // mỗi dòng cùng giao diện thẻ sản phẩm của cột Hạng mục bên Bóc tách (.qs-bd-product, QS.css): số thứ tự · ảnh · tên + giá ·
                // số lượng + bỏ khỏi dự án, hàng chip thương hiệu bên dưới; kích thước / tầng ở chú thích
                const sub = [l.kichThuoc, l.tang].map(x => String(x || '').trim()).filter(Boolean).join(' · ')
                const tip = sub ? (l.ten || '') + '\n' + sub : (l.ten || '')
                const qty = Number(l.soLuong) || 0
                const mo = onOpen || setXem
                const op = { onClick: () => mo(l), role: 'button', tabIndex: 0, onKeyDown: e => { if (e.key === 'Enter') mo(l) } }
                const on = activeId && String(activeId) === String(l.lineId) ? ' active' : ''
                const del = <button type="button" className="qspl-pp-del" title="Bỏ khỏi dự án" onClick={e => { e.stopPropagation(); spRemoveFromProject(l) }}><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12" /></svg></button>
                if (lay === 'list') return (
                  <div className={'qspl-pp-row' + on} key={l.lineId} title={tip} {...op}>
                    <ProductThumb product={l} size={32} src={anh ? img1(l.hinhAnh) : ''} className="qspl-pp-img" />
                    <span className="qspl-pp-rn">{l.ten || ''}</span>
                    {gia && !rowHid(l, 'donGiaBan') && <b className="qspl-pp-rp">{money(l.donGiaBan)} đ</b>}
                    <span className="qspl-pp-qty">×{qty}</span>
                    {del}
                  </div>
                )
                if (lay === 'grid') return (
                  <div className={'qspl-pp-tile' + on} key={l.lineId} title={tip} {...op}>
                    <div className="qspl-pp-timg"><ProductThumb product={l} size={88} src={anh ? img1(l.hinhAnh) : ''} /><span className="qspl-pp-tq">×{qty}</span>{del}</div>
                    <div className="qspl-pp-tn">{l.ten || ''}</div>
                    {gia && !rowHid(l, 'donGiaBan') && <b className="qspl-pp-tp">{money(l.donGiaBan)} đ</b>}
                  </div>
                )
                return (
                  <div className={'qs-bd-product qspl-pp-prod' + on} key={l.lineId} title={tip} {...op}>
                    <span className="qs-bd-product-no">{i + 1}</span>
                    <div className="qs-bd-product-thumb"><ProductThumb product={l} size={76} src={anh ? img1(l.hinhAnh) : ''} /></div>
                    <div className="qs-bd-product-main">
                      <div className="qs-bd-product-name">{l.ten || ''}</div>
                      {gia && !rowHid(l, 'donGiaBan') && <div className="qs-bd-product-price">{money(l.donGiaBan)} đ</div>}
                    </div>
                    <div className="qs-bd-product-actions">
                      <span className="qspl-pp-qty" title="Số lượng trong dự án">×{qty}</span>
                      {del}
                    </div>
                    {l.thuongHieu && th ? <div className="qs-bd-product-tags"><div className="qs-bd-chips"><span className="qs-bd-chip brand">{l.thuongHieu}</span></div></div> : null}
                  </div>
                )
              }) : (
                <div className="qspl-pp-empty">{node && allN ? <>Dự án chưa có sản phẩm thuộc <b>{node + '.' + (nodeName(node) || '')}</b>.<br /></> : <>Chưa có sản phẩm.<br /></>}<b>Kéo sản phẩm</b> từ bảng bên phải thả vào đây,<br />hoặc bấm ＋ trên từng dòng.</div>
              )}
            </div>
          </>
        )}
      {xem && <ProductModal ctx="du-an" line={(lines || []).find(x => x.lineId === xem.lineId) || xem} products={products} onClose={() => setXem(null)}
        onOpenBoc={() => { setXem(null); navigate && navigate('boc') }} />}
    </div>
  )
}
