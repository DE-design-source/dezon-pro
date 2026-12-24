import { useMemo, useState } from 'react'
import ProductThumb from './common/ProductThumb'
import QsIcon from './common/QsIcon'
import { imgUrl } from '../api/files'
import { money } from '../lib/format.js'
import { cutRow, placeCfg, viewRow } from '../lib/dezonPlace.js'
import { isSharedProj, useQsStore } from '../state/store'
import { lineTab, qsCan } from '../state/qsAccess'
import { lineVisible } from '../lib/itemCols.js'
import './dezbot/DezbotReplace.css'

/* Thẻ sản phẩm 3 cột (Ảnh | Thông tin | Nút) dưới câu trả lời Dezbot (khoá "products" của /assistant/qs/chat).
   Bấm ảnh / thông tin để tới đúng sản phẩm trên tab đang mở (locateProduct); nút "+" thêm thẳng vào dự án đang mở. */
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')

export default function DezbotProducts({ products, activeKey = '', onSelect, onAddProduct }) {
  const dzNoi = useQsStore(s => s.dezonNoi)
  const tab = useQsStore(s => s.tab)
  const cur = useQsStore(s => s.cur)
  const syncing = useQsStore(s => s.syncing)
  const dzSp = useMemo(() => placeCfg(dzNoi, 'sanpham'), [dzNoi])
  const dzBoc = useMemo(() => placeCfg(dzNoi, 'boc'), [dzNoi])
  const [addingKey, setAddingKey] = useState('')
  const [addedMap, setAddedMap] = useState({})
  if (!Array.isArray(products) || !products.length) return null

  const canQuickAdd = typeof onAddProduct === 'function' && !!(cur && cur.maDA && !isSharedProj(cur)) && qsCan(lineTab('create'), 'create')

  async function handleAdd(raw, key) {
    if (!canQuickAdd || addingKey === key || syncing) return
    setAddingKey(key)
    try {
      const ok = await onAddProduct(raw)
      if (ok) setAddedMap(prev => ({ ...prev, [key]: (prev[key] || 0) + 1 }))
    } finally {
      setAddingKey(prev => (prev === key ? '' : prev))
    }
  }

  /* Đồng bộ chia sẻ Dezon tại client: dòng spChung bị ẩn giá ở cả nơi hiện tại (khi ở boc) và sanpham thì bỏ giá */
  const showCard = raw => {
    if (!raw || !raw.spChung) return raw
    const vSp = viewRow(raw, dzSp)
    const vCur = tab === 'boc' ? viewRow(raw, dzBoc) : vSp
    if (vCur !== raw && vSp !== raw) {
      const copy = { ...raw }
      delete copy.giaBanLe
      delete copy.ckDaiLy
      delete copy.giaDaiLy
      return copy
    }
    return raw
  }

  const hasCompare = products.some(x => x && (x.vaiTro === 'hienTai' || x.vaiTro === 'thayThe'))
  if (hasCompare) {
    return <CompareProductsView products={products.map(showCard).filter(Boolean)} rawProducts={products} activeKey={activeKey} onSelect={onSelect} />
  }

  const single = products.length === 1
  return (
    <div className="qs-ai-sp-list" role="group" aria-label={single ? 'Thông tin sản phẩm' : 'Danh sách sản phẩm'}>
      {products.map(raw => {
        const p = showCard(raw)
        if (!p || !p.key) return null
        const active = !!activeKey && activeKey === String(p.key)
        const hasImg = !!p.hinhAnh
        const featured = single || !!p.detail
        const sub = [p.ma, p.thuongHieu].filter(Boolean).join(' · ')
        const specs = Array.isArray(p.thongSo) ? p.thongSo.filter(Boolean) : []
        const rows = []
        if (p.deMuc || p.hangMuc) rows.push(['Đề mục', p.deMuc || p.hangMuc])
        if (featured && p.ncc) rows.push(['Nhà cung cấp', p.ncc])
        if (featured && p.dvt) rows.push(['Đơn vị', p.dvt])
        if (p.comboN > 0 || p.bienTheN > 0) {
          rows.push(['Liên kết', [p.comboN > 0 ? 'Combo ' + p.comboN : '', p.bienTheN > 0 ? p.bienTheN + ' biến thể' : ''].filter(Boolean).join(' · ')])
        }
        const giaDL = typeof p.giaDaiLy === 'number' && p.giaDaiLy > 0 ? p.giaDaiLy : 0
        const giaBL = typeof p.giaBanLe === 'number' && p.giaBanLe > 0 ? p.giaBanLe : 0
        const ck = typeof p.ckDaiLy === 'number' && p.ckDaiLy > 0 ? p.ckDaiLy : 0
        const hasPrice = giaDL > 0 || giaBL > 0
        const kStr = String(p.key)
        const isCt = p.loai === 'congTac' || !!p.ctId
        const isPtNode = isCt && (String(p.maHangMuc || '') === '3.1' || String(p.maHangMuc || '').startsWith('3.1.'))
        const hasBadges = typeof p.daDuyet === 'boolean' || !!p.spChung || isCt
        const cardCanAdd = isPtNode
          ? (typeof onAddProduct === 'function' && !!(cur && cur.maDA && !isSharedProj(cur)) && qsCan(lineTab('edit'), 'edit') && lineVisible('boc', '3.1') && p.daDuyet !== false)
          : (canQuickAdd && p.daDuyet !== false && (isCt || !raw.spChung || cutRow(raw, dzBoc) !== null))
        const isAdding = addingKey === kStr
        const addedN = addedMap[kStr] || 0

        return (
          <div
            key={p.key}
            className={`qs-ai-sp-card${featured ? ' featured' : ''}${hasImg ? '' : ' no-img'}${active ? ' active' : ''}`}
          >
            <button
              type="button"
              className="qs-ai-sp-main"
              title={'Bấm để tới vị trí ' + (p.ten || p.ma || 'sản phẩm')}
              onClick={() => onSelect && onSelect(raw)}
            >
              <span className="qs-ai-sp-media">
                <ProductThumb
                  product={p}
                  fill
                  size={hasImg ? 48 : 40}
                  src={hasImg ? img1(p.hinhAnh) : ''}
                  className="qs-ai-sp-thumb"
                />
              </span>

              <span className="qs-ai-sp-body">
                <b className="qs-ai-sp-name">{p.ten || p.ma || 'Sản phẩm'}</b>
                {sub && <span className="qs-ai-sp-sub">{sub}</span>}
                {hasBadges && (
                  <span className="qs-ai-sp-badges">
                    {typeof p.daDuyet === 'boolean' && (
                      <span className={`qs-ai-sp-badge${p.daDuyet ? ' ok' : ' wait'}`}>
                        {p.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}
                      </span>
                    )}
                    {isCt && <span className="qs-ai-sp-badge shared">Công tác</span>}
                    {p.spChung && <span className="qs-ai-sp-badge shared">Kho Dezon</span>}
                  </span>
                )}
                {rows.length > 0 && (
                  <span className="qs-ai-sp-rows">
                    {rows.map(([lb, val]) => (
                      <span key={lb} className="qs-ai-sp-row">
                        <span>{lb}</span>
                        <b>{val}</b>
                      </span>
                    ))}
                  </span>
                )}
                {specs.length > 0 && (
                  <span className="qs-ai-sp-specs">
                    {specs.map((s, i) => <i key={i}>{s}</i>)}
                  </span>
                )}
                {p.detail && p.moTa && <span className="qs-ai-sp-desc">{p.moTa}</span>}
                {hasPrice && (
                  <span className="qs-ai-sp-price">
                    {giaDL > 0 ? (
                      <>
                        <b>{money(giaDL)} đ</b>
                        {giaBL > giaDL && <s>{money(giaBL)} đ</s>}
                        {ck > 0 && <em>-{Math.round(ck * 10) / 10}%</em>}
                      </>
                    ) : (
                      <b>{money(giaBL)} đ</b>
                    )}
                  </span>
                )}
              </span>
            </button>

            <span className="qs-ai-sp-acts">
              <button
                type="button"
                className="qs-ai-sp-go"
                aria-label={'Mở vị trí ' + (p.ten || p.ma || 'sản phẩm')}
                title={'Bấm để tới vị trí ' + (p.ten || p.ma || 'sản phẩm')}
                onClick={() => onSelect && onSelect(raw)}
              >
                <QsIcon name="left" size={14} stroke={2.2} className="qs-ai-sp-arr" />
              </button>
              {cardCanAdd && (
                <button
                  type="button"
                  className={`qs-ai-sp-add${addedN > 0 ? ' added' : ''}`}
                  disabled={isAdding || syncing}
                  aria-busy={isAdding}
                  aria-label={(addedN > 0 ? 'Đã thêm ' + addedN + ' lần. Thêm tiếp ' : 'Thêm ') + (p.ten || p.ma || 'sản phẩm')}
                  title={(addedN > 0 ? 'Đã thêm ' + addedN + ' lần. Bấm để thêm tiếp ' : 'Thêm ') + (p.ten || p.ma || 'sản phẩm') + ' vào bóc tách dự án ' + cur.maDA}
                  onClick={() => handleAdd(raw, kStr)}
                >
                  <QsIcon name={addedN > 0 ? 'check' : 'plus'} size={14} stroke={2.4} />
                  {addedN > 1 && <span>{addedN}</span>}
                </button>
              )}
            </span>
          </div>
        )
      })}
    </div>
  )
}

function pricePairOf(p) {
  const giaDL = typeof p.giaDaiLy === 'number' && p.giaDaiLy > 0 ? p.giaDaiLy : 0
  const giaBL = typeof p.giaBanLe === 'number' && p.giaBanLe > 0 ? p.giaBanLe : 0
  const ck = typeof p.ckDaiLy === 'number' && p.ckDaiLy > 0 ? p.ckDaiLy : 0
  return { giaDL, giaBL, ck, main: giaDL > 0 ? giaDL : giaBL }
}

function priceDiffOf(oldP, newP) {
  if (!oldP || !newP) return null
  const o = pricePairOf(oldP)
  const n = pricePairOf(newP)
  if (o.giaDL > 0 && n.giaDL > 0) return n.giaDL - o.giaDL
  if (o.giaBL > 0 && n.giaBL > 0) return n.giaBL - o.giaBL
  return null
}

function CompareItem({ p, raw, role, badge, active, delta, onSelect }) {
  const hasImg = !!p.hinhAnh
  const sub = [p.ma, p.thuongHieu, p.deMuc || p.hangMuc].filter(Boolean).join(' · ')
  const specs = Array.isArray(p.thongSo) ? p.thongSo.filter(Boolean) : []
  const pr = pricePairOf(p)
  const diffCls = delta == null ? '' : delta > 0 ? 'up' : delta < 0 ? 'down' : 'same'
  const diffTxt = delta == null ? '' : delta === 0 ? 'Giá tương đương' : (delta > 0 ? '+' : '') + money(delta) + ' đ'
  return (
    <button
      type="button"
      className={`qs-ai-rep-box ${role}${active ? ' active' : ''}`}
      title={'Bấm để tới vị trí ' + (p.ten || p.ma || 'sản phẩm')}
      onClick={() => onSelect && onSelect(raw)}
    >
      <span className="qs-ai-rep-top">
        <span className={`qs-ai-rep-role ${role}`}>{badge}</span>
        {diffTxt && <span className={`qs-ai-rep-delta ${diffCls}`}>{diffTxt}</span>}
      </span>
      <span className="qs-ai-rep-row">
        <ProductThumb
          product={p}
          size={52}
          src={hasImg ? img1(p.hinhAnh) : ''}
          className="qs-ai-rep-thumb"
        />
        <span className="qs-ai-rep-info">
          <b className="qs-ai-rep-name">{p.ten || p.ma || 'Sản phẩm'}</b>
          {sub && <span className="qs-ai-rep-sub">{sub}</span>}
          {specs.length > 0 && (
            <span className="qs-ai-rep-specs">
              {specs.map((s, i) => <i key={i}>{s}</i>)}
            </span>
          )}
          {pr.main > 0 && (
            <span className="qs-ai-rep-price">
              <b>{money(pr.main)} đ</b>
              {pr.giaDL > 0 && pr.giaBL > pr.giaDL && <s>{money(pr.giaBL)} đ</s>}
              {pr.giaDL > 0 && pr.ck > 0 && <em>-{Math.round(pr.ck * 10) / 10}%</em>}
            </span>
          )}
        </span>
        <QsIcon name="left" size={12} stroke={2.4} className="qs-ai-rep-arr-go" />
      </span>
      {p.lyDo && (
        <span className="qs-ai-rep-why"><b>Ưu điểm:</b> {p.lyDo}</span>
      )}
    </button>
  )
}

function CompareProductsView({ products, rawProducts, activeKey, onSelect }) {
  const rawByKey = new Map()
  ;(rawProducts || []).forEach(r => { if (r && r.key != null) rawByKey.set(String(r.key), r) })
  const curCard = products.find(p => p.vaiTro === 'hienTai') || null
  const altCards = products.filter(p => p.vaiTro === 'thayThe')
  const multiAlt = altCards.length > 1
  return (
    <div className="qs-ai-rep-wrap compare" role="group" aria-label="So sánh sản phẩm bị thay thế và sản phẩm thay thế">
      {curCard && (
        <CompareItem
          p={curCard}
          raw={rawByKey.get(String(curCard.key)) || curCard}
          role="old"
          badge="Hiện tại · Bị thay thế"
          active={!!activeKey && activeKey === String(curCard.key)}
          delta={null}
          onSelect={onSelect}
        />
      )}
      {curCard && altCards.length > 0 && (
        <div className="qs-ai-rep-mid">
          <span className="qs-ai-rep-line" />
          <span className="qs-ai-rep-pill">↓ Đề xuất thay thế tốt hơn</span>
          <span className="qs-ai-rep-line" />
        </div>
      )}
      {altCards.length > 0 && (
        <div className="qs-ai-rep-alts">
          {altCards.map((alt, i) => (
            <CompareItem
              key={alt.key}
              p={alt}
              raw={rawByKey.get(String(alt.key)) || alt}
              role="new"
              badge={multiAlt ? 'Thay thế đề xuất #' + (i + 1) : 'Thay thế đề xuất'}
              active={!!activeKey && activeKey === String(alt.key)}
              delta={priceDiffOf(curCard, alt)}
              onSelect={onSelect}
            />
          ))}
        </div>
      )}
    </div>
  )
}
