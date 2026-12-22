import { useMemo } from 'react'
import ProductThumb from './common/ProductThumb'
import QsIcon from './common/QsIcon'
import { imgUrl } from '../api/files'
import { money } from '../lib/format.js'
import { placeCfg, viewRow } from '../lib/dezonPlace.js'
import { useQsStore } from '../state/store'

/* Thẻ sản phẩm dạng dọc cỡ lớn dưới câu trả lời Dezbot (khoá "products" của /assistant/qs/chat).
   Bấm trực tiếp vào thẻ để chuyển tới đúng sản phẩm trên giao diện, cuộn vào giữa và highlight. */
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')

export default function DezbotProducts({ products, activeKey = '', onSelect }) {
  const dzNoi = useQsStore(s => s.dezonNoi)
  const tab = useQsStore(s => s.tab)
  const dzSp = useMemo(() => placeCfg(dzNoi, 'sanpham'), [dzNoi])
  const dzBoc = useMemo(() => placeCfg(dzNoi, 'boc'), [dzNoi])
  if (!Array.isArray(products) || !products.length) return null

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
        const hasBadges = typeof p.daDuyet === 'boolean' || !!p.spChung

        return (
          <button
            key={p.key}
            type="button"
            className={`qs-ai-sp-card${featured ? ' featured' : ''}${hasImg ? '' : ' no-img'}${active ? ' active' : ''}`}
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
              {hasBadges && (
                <span className="qs-ai-sp-badges">
                  {typeof p.daDuyet === 'boolean' && (
                    <span className={`qs-ai-sp-badge${p.daDuyet ? ' ok' : ' wait'}`}>
                      {p.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}
                    </span>
                  )}
                  {p.spChung && <span className="qs-ai-sp-badge shared">Kho Dezon</span>}
                </span>
              )}
            </span>

            <span className="qs-ai-sp-body">
              <b className="qs-ai-sp-name">{p.ten || p.ma || 'Sản phẩm'}</b>
              {sub && <span className="qs-ai-sp-sub">{sub}</span>}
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
            </span>

            <span className="qs-ai-sp-foot">
              <span className="qs-ai-sp-price">
                {hasPrice ? (
                  giaDL > 0 ? (
                    <>
                      <b>{money(giaDL)} đ</b>
                      {giaBL > giaDL && <s>{money(giaBL)} đ</s>}
                      {ck > 0 && <em>-{Math.round(ck * 10) / 10}%</em>}
                    </>
                  ) : (
                    <b>{money(giaBL)} đ</b>
                  )
                ) : null}
              </span>
              <span className="qs-ai-sp-go" aria-hidden="true">
                <QsIcon name="left" size={14} stroke={2.2} className="qs-ai-sp-arr" />
              </span>
            </span>
          </button>
        )
      })}
    </div>
  )
}
