import { memo, useCallback, useDeferredValue, useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { imgUrl } from '../../api/files'
import { money } from '../../lib/format'
import { useSession } from '../../session'
import StatusView from '../../ui/StatusView'
import Icon from './CatalogIcon'
import CatalogCard from './CatalogCard'
import CatalogFilter from './CatalogFilter'
import { FILTER_NONE, brandOptions, filterProducts, fullName, groupVariants, nodeOptions, priceOf, typeOptions } from './CatalogModel'
import { toggleFavorite } from './useSupplierProducts'

/* Hình đi theo con trỏ khi kéo sản phẩm, như Bóc tách (.qs-bdc-ghost) */
function ghostOf(p) {
  const add = (tag, cls, text, to) => { const n = document.createElement(tag); n.className = cls; n.textContent = text; to.appendChild(n); return n }
  const g = document.createElement('div'), src = p.hinhAnh ? imgUrl(String(p.hinhAnh).split('\n')[0].trim()) : '', price = priceOf(p)
  g.className = 'qs-bdc-ghost'
  const pic = add(src ? 'img' : 'span', 'qs-bdc-ghost-img', '', g)
  if (src) { pic.onerror = () => { pic.style.visibility = 'hidden' }; pic.src = src }
  const b = add('span', 'qs-bdc-ghost-b', '', g)
  add('span', 'qs-bdc-ghost-nm', fullName(p), b)
  if (price != null) add('span', 'qs-bdc-ghost-pr', money(price) + ' đ', b)
  add('span', 'qs-bdc-ghost-add', '+ Thả vào bảng', g)
  return g
}

const STEP = 40   // số thẻ vẽ thêm mỗi lần cuộn gần tới cuối

/* Cột trái của Bảng báo giá: danh mục sản phẩm (useSupplierProducts), dựng như cột danh mục của Bóc tách (dùng chung class qs-bd- / qs-bdc- trong QS.css).
   Props: products, loading, error, onRetry (từ useSupplierProducts), used (Map productKey -> số dòng đang có), ro (chỉ xem), busy (đang gửi),
          onAdd(product, qty), onDrag(product | null) (bắt đầu / thôi kéo), onAddManual(), node (tên hạng mục đang xem, products đã lọc sẵn) + onAllNodes(), collapsed, setCollapsed(bool), onOpenImage(src) */
export default memo(function QuoteCatalogPane({ products, loading, error, onRetry, used, ro, busy, onAdd, onDrag, onAddManual, node, onAllNodes, collapsed, setCollapsed, onOpenImage }) {
  const { can } = useSession()
  const [q, setQ] = useState('')
  const [flt, setFlt] = useState(FILTER_NONE)
  const [pop, setPop] = useState(false)
  const [open, setOpen] = useState({})
  const [limit, setLimit] = useState(STEP)
  const fltBtn = useRef(null), findRef = useRef(null), listRef = useRef(null), endRef = useRef(null)

  const query = useDeferredValue(q)
  const list = useMemo(() => filterProducts(products, query, flt), [products, query, flt])
  const groups = useMemo(() => groupVariants(list), [list])
  /* Thương hiệu, loại chỉ kể trong hạng mục đang lọc */
  const inNode = useMemo(() => filterProducts(products, '', { ...FILTER_NONE, nodes: flt.nodes }), [products, flt.nodes])
  const nodes = useMemo(() => nodeOptions(products), [products])
  const brands = useMemo(() => brandOptions(inNode), [inNode])
  const types = useMemo(() => typeOptions(inNode), [inNode])
  const nFlt = flt.nodes.length + flt.brands.length + flt.types.length
  const nFav = useMemo(() => products.filter(p => p.yeuThich).length, [products])

  /* đổi ô tìm / bộ lọc: về đầu danh sách. Tải lại hoặc bật sao thì giữ chỗ đang xem */
  useEffect(() => { setLimit(STEP); if (listRef.current) listRef.current.scrollTop = 0 }, [query, flt])
  useEffect(() => { setFlt(f => (f.nodes.length || f.brands.length || f.types.length ? { ...FILTER_NONE, fav: f.fav } : f)); setLimit(STEP); if (listRef.current) listRef.current.scrollTop = 0 }, [node])
  const more = groups.length > limit
  useEffect(() => {
    if (!more || !endRef.current) return undefined
    const io = new IntersectionObserver(es => { if (es.some(e => e.isIntersecting)) setLimit(n => n + STEP) }, { root: listRef.current, rootMargin: '800px 0px' })
    io.observe(endRef.current)
    return () => io.disconnect()
  }, [more, limit, collapsed])

  /* nơi gọi có thể truyền hàm mới mỗi lần vẽ: giữ bản mới nhất để thẻ không phải vẽ lại */
  const cb = useRef({})
  cb.current = { onAdd, onOpenImage, onDrag }
  const add = useCallback(p => cb.current.onAdd(p, 1), [])
  const image = useCallback(src => cb.current.onOpenImage(src), [])
  const ghost = useRef(null)
  const drag = useMemo(() => {
    const end = () => { if (ghost.current) { ghost.current.remove(); ghost.current = null } cb.current.onDrag(null) }
    const start = (e, p) => {
      if (ghost.current) ghost.current.remove()
      e.dataTransfer.effectAllowed = 'copy'
      e.dataTransfer.clearData()
      e.dataTransfer.setData('application/x-bao-gia', '1')   // Firefox chỉ cho kéo khi có dữ liệu; không phải chữ để thả vào ô tìm không bị chèn
      ghost.current = ghostOf(p)
      e.currentTarget.closest('.qs-bd-catalog').appendChild(ghost.current)
      e.dataTransfer.setDragImage(ghost.current, 24, 28)
      cb.current.onDrag(p)
    }
    return { start, end }
  }, [])
  const toggle = useCallback(k => setOpen(m => ({ ...m, [k]: !m[k] })), [])

  const badge = products.length || !(loading || error) ? list.length + ' SKU' : loading ? 'Đang tải…' : 'Danh mục'
  if (collapsed) {
    return (
      <aside className="qs-card qs-bd-catalog bgt-cat gon" aria-label="Danh mục sản phẩm đang thu gọn">
        <button type="button" className="bgt-cat-rail" title="Mở danh mục sản phẩm" aria-label="Mở danh mục sản phẩm" aria-expanded={false} onClick={() => setCollapsed(false)}>
          <Icon name="panelLeft" size={18} /><span>Danh mục</span>
        </button>
      </aside>
    )
  }

  const manual = !ro && <button type="button" className="qsc-btn" onClick={onAddManual}><Icon name="plus" size={14} />Thêm dòng tự nhập</button>
  let body
  if (!products.length && error) {
    body = error.forbidden
      ? <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message={error.message + (ro ? '' : ' Nhờ quản trị công ty cấp quyền, hoặc tự nhập từng dòng.')}>{manual && <div className="bgt-cat-acts">{manual}</div>}</StatusView>
      : <StatusView kind="error" title="Không tải được danh mục" message={error.message || String(error)} onRetry={onRetry}>{manual && <div className="bgt-cat-acts">{manual}</div>}</StatusView>
  } else if (!products.length && loading) body = <StatusView kind="loading" message="Đang tải danh mục…" />
  else if (!products.length && node) {
    body = (
      <StatusView kind="empty" title={'Danh mục chưa có sản phẩm ' + node} message={ro ? '' : 'Tự nhập từng dòng, hoặc xem các hạng mục khác.'}>
        <div className="bgt-cat-acts">{manual}<button type="button" className="qsc-btn" onClick={onAllNodes}>Tất cả hạng mục</button></div>
      </StatusView>
    )
  } else if (!products.length) {
    body = (
      <StatusView kind="empty" title="Danh mục chưa có sản phẩm" message="Nhập sản phẩm của công ty bạn ở trang Nhập dữ liệu, lần sau báo giá chỉ cần bấm dấu cộng.">
        <div className="bgt-cat-acts">
          {can('import') && <Link className="qsc-btn blue" to="/?tab=import"><Icon name="upload" size={14} />Nhập dữ liệu</Link>}
          {manual}
        </div>
      </StatusView>
    )
  } else if (!list.length) {
    body = flt.fav && !nFav
      ? <div className="qs-bdc-empty fav"><Icon name="star" size={22} /><b>Chưa có sản phẩm yêu thích</b><span>Bấm ngôi sao trên một sản phẩm để lưu lại, lần sau lấy ra dùng ngay.</span><button type="button" className="qsc-btn" onClick={() => setFlt({ ...flt, fav: false })}>Hiện tất cả</button></div>
      : (
        <div className="qs-bdc-empty">Không có sản phẩm khớp {q.trim() ? 'ô tìm' : 'bộ lọc'}.
          <div className="bgt-cat-acts"><button type="button" className="qsc-btn" onClick={() => { setQ(''); setFlt(FILTER_NONE) }}>Xoá tìm và lọc</button>{manual}</div>
        </div>
      )
  } else {
    body = (
      <>
        {groups.slice(0, limit).map(g => (
          <CatalogCard key={g.key} g={g} open={!!open[g.key]} used={used} onAdd={ro ? undefined : add} onFav={can('*', 'edit') ? toggleFavorite : undefined}
            onToggle={toggle} onOpenImage={onOpenImage ? image : undefined} drag={ro || busy ? undefined : drag} />
        ))}
        {more && <div ref={endRef} className="bgt-cat-end">Đang hiện {limit} / {groups.length}</div>}
      </>
    )
  }

  const fltTip = 'Lọc theo hạng mục, thương hiệu, loại sản phẩm' + (nFlt ? ' (đang lọc ' + nFlt + ')' : '')
  const favTip = flt.fav ? 'Hiện tất cả sản phẩm' : 'Chỉ hiện sản phẩm yêu thích (' + nFav + ')'
  return (
    <aside className={'qs-card qs-bd-catalog bgt-cat' + (pop ? ' pop-open' : '')} aria-label="Danh mục sản phẩm">
      <div className="qs-bd-catalog-head">
        <span className="qs-bd-badge qs-bd-badge-pill" role="status">{badge}</span>
        <span className="qs-bd-headsep" />
        <span className="qs-bd-headtools">
          <span className="qs-bd-hchip">
            <button type="button" className={'qs-bd-tb-btn' + (loading ? ' bgt-cat-spin' : '')} disabled={loading || !!(error && error.forbidden)} title="Tải lại danh mục (sản phẩm và giá mới nhất)" aria-label="Tải lại danh mục" onClick={onRetry}><Icon name="refresh" size={18} /></button>
          </span>
          <span className="qs-bd-headsep" />
          <span className="qs-bd-hchip">
            <button type="button" className="qs-bd-tb-btn" title="Thu gọn danh mục" aria-label="Thu gọn danh mục" aria-expanded onClick={() => { setPop(false); setCollapsed(true) }}><Icon name="panelLeft" size={18} /></button>
          </span>
        </span>
        <span className="qs-bd-headsep" />
        <button type="button" ref={fltBtn} className={'qs-bd-pill-btn' + (pop ? ' on' : '')} disabled={!products.length} title={fltTip} aria-label={fltTip} aria-expanded={pop} onClick={() => setPop(!pop)}>
          <Icon name="filter" size={15} />{nFlt > 0 && <span className="qs-bdc-badge">{nFlt}</span>}
        </button>
        <span className="qs-bd-headsep" />
        <button type="button" className={'qs-bd-fav-count qs-bdc-favgo' + (flt.fav ? ' on' : '') + (nFav ? '' : ' empty')} title={favTip} aria-label={favTip} aria-pressed={flt.fav} onClick={() => setFlt({ ...flt, fav: !flt.fav })}>
          <Icon name="star" size={15} />
        </button>
      </div>
      {pop && <CatalogFilter nodes={node && nodes.length < 2 ? [] : nodes} brands={brands} types={types} value={flt} onChange={setFlt} anchorRef={fltBtn} onClose={() => setPop(false)} />}
      <div className="qs-bd-catbody">
        <div className="qs-bd-search">
          <Icon name="search" size={14} />
          <input ref={findRef} value={q} onChange={e => setQ(e.target.value)} placeholder="Gõ tên, mã hoặc thương hiệu…" aria-label="Tìm sản phẩm trong danh mục" autoComplete="off" spellCheck="false" />
          {q && <button type="button" className="qs-bdc-qx bgt-cat-qx" title="Xoá tìm" aria-label="Xoá tìm" onClick={() => { setQ(''); findRef.current.focus() }}><Icon name="x" size={12} /></button>}
        </div>
        <div className="qs-bd-products" ref={listRef}>{body}</div>
      </div>
    </aside>
  )
})
