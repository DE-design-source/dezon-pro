import { memo, useCallback, useEffect, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { useMoreOnScroll } from '../common/useMoreOnScroll'
import { useDaiAnh } from './useDaiAnh'

/* Bốn kiểu xem của trang Nhà cung cấp (CSS: styles/web/supplier.css): Danh sách (SupplierRow), Lưới (SupplierTile), Bảng (SupplierTable), Thẻ (SupplierCard).
   Cùng nhận 1 bản ghi x do SupplierPage dựng: { ten, logo, logoBtn, dropProps, tag, kv, nSp, nDa, imgs, cho, nganh, gia, onOpen }
   kv / gia = null: tài khoản không được xem, bỏ hẳn; nDa = chữ ('…' đang đếm, '?' lỗi).
   Ảnh: ảnh sản phẩm của hãng; hãng chưa có ảnh sản phẩm thì ảnh bìa các dự án đang dùng hãng. */
const BUOC = 30             // số nhà cung cấp vẽ thêm mỗi lần kéo gần cuối
export const ANH_MAX = 60   // số ảnh tối đa của 1 hãng

/* Ô ảnh vuông: ảnh gần vuông (lệch <= 15%) thì phủ kín; lệch nhiều thì hiện trọn ảnh, phần thừa lấp bằng chính ảnh đó làm mờ */
const Anh = memo(function Anh({ a, onBad, lap, tai }) {
  const [lech, setLech] = useState(false)
  return (
    <span className={'wb-ph wb-ncc-im' + (lech ? ' lech' : '')} title={a.ten} aria-hidden={lap || undefined}>
      {lech && <img className="nen" src={a.src} alt="" aria-hidden="true" />}
      <img className="anh" src={a.src} alt={lap ? '' : a.ten} loading={tai ? 'eager' : 'lazy'} onError={() => onBad(a.src)}
        onLoad={e => { const im = e.currentTarget; if (im.naturalHeight) setLech(a.kind === 'sp' && Math.abs(im.naturalWidth / im.naturalHeight - 1) > 0.15) }} />
    </span>
  )
})
function useAnh(imgs) {
  const [bad, setBad] = useState([])
  const onBad = useCallback(s => setBad(o => (o.indexOf(s) < 0 ? [...o, s] : o)), [])
  return [bad.length ? imgs.filter(a => bad.indexOf(a.src) < 0) : imgs, onBad]
}

const Logo = ({ x }) => <div className="wb-ncc-lg" {...x.dropProps}><span className="wb-ph wb-ncc-av">{x.logo}</span>{x.logoBtn}</div>
const Ten = ({ x }) => <div className="wb-ncc-ten"><b title={x.ten}>{x.ten}</b>{x.tag}</div>
const KhuVuc = ({ x }) => (x.kv == null ? null : <div className="wb-ncc-kv" title={x.kv || undefined}>{x.kv || 'Chưa có khu vực'}</div>)
const So = ({ x }) => <div className="wb-ncc-so">{x.nSp ? <><b>{x.nSp.toLocaleString('vi-VN')}</b> sản phẩm</> : 'Chưa có sản phẩm'} · <b>{x.nDa}</b> dự án</div>
const Nganh = ({ x, n }) => (x.nganh.length ? (
  <div className="wb-ncc-tags">
    {x.nganh.slice(0, n).map(t => <span key={t} title={t}>{t}</span>)}
    {x.nganh.length > n && <span className="them" title={x.nganh.slice(n).join('\n')}>+{x.nganh.length - n}</span>}
  </div>
) : <div className="wb-ncc-kv">Chưa rõ ngành hàng</div>)
const Xem = ({ x }) => <button type="button" className="wb-btn" aria-label={'Xem nhà cung cấp ' + x.ten} onClick={e => { e.stopPropagation(); x.onOpen() }}>Xem <Icon name="arrowRight" size={14} stroke={2.4} /></button>

/* Danh sách: 1 hàng = logo, tên, số liệu, dải ảnh (7 ô vừa khung), ‹ › lướt từng trang */
export function SupplierRow({ x }) {
  const [list, onBad] = useAnh(x.imgs)
  const { ref, day, hangRef, n, tr, du, luot, taiNgay, khung } = useDaiAnh({ list, cho: x.cho, max: ANH_MAX })
  const lat = (e, d) => { e.stopPropagation(); luot(d) }
  return (
    <article className="wb-ncc-r" ref={hangRef} onClick={x.onOpen}>
      <div className="wb-ncc-hd"><Logo x={x} /><div className="wb-ncc-tt"><Ten x={x} /><KhuVuc x={x} /><So x={x} /></div></div>
      <div className="wb-ncc-dai">
        <div className="wb-ncc-imgs" ref={ref} {...khung}>
          <div className="wb-ncc-day" ref={day}>
            {x.cho ? Array.from({ length: 7 }, (_, j) => <span key={j} className="wb-ph wb-ncc-im cho" />)
              : list.length ? list.slice(0, n).map((a, j) => <Anh key={a.src} a={a} onBad={onBad} tai={taiNgay(j)} />)
                : <span className="wb-ncc-none">Chưa có hình ảnh sản phẩm</span>}
            {!x.cho && du && tr > 0 && Array.from({ length: 3 * tr + 1 }, (_, j) => <Anh key={'v' + j} a={list[j % list.length]} onBad={onBad} lap />)}
          </div>
        </div>
        {!x.cho && tr > 0 && (
          <>
            <button type="button" className="wb-ncc-nav truoc" title={'Ảnh trước của ' + x.ten} aria-label={'Ảnh trước của ' + x.ten} onClick={e => lat(e, -1)}><Icon name="chevronRight" size={16} /></button>
            <button type="button" className="wb-ncc-nav" title={'Ảnh sau của ' + x.ten} aria-label={'Ảnh sau của ' + x.ten} onClick={e => lat(e, 1)}><Icon name="chevronRight" size={16} /></button>
          </>
        )}
      </div>
      <Xem x={x} />
    </article>
  )
}

/* Lưới: logo lớn, tên, số liệu */
export function SupplierTile({ x }) {
  return <article className="wb-ncc-o" onClick={x.onOpen}><Logo x={x} /><Ten x={x} /><KhuVuc x={x} /><So x={x} /><Xem x={x} /></article>
}

/* Thẻ: 3 ảnh, logo + tên, ngành hàng, số liệu */
export function SupplierCard({ x }) {
  const [list, onBad] = useAnh(x.imgs)
  return (
    <article className="wb-ncc-t" onClick={x.onOpen}>
      <div className="wb-ncc-3">
        {[0, 1, 2].map(j => (list[j] ? <Anh key={list[j].src} a={list[j]} onBad={onBad} />
          : <span key={j} className={'wb-ph wb-ncc-im' + (x.cho ? ' cho' : '')}>{!x.cho && !list.length && j === 1 ? 'Chưa có ảnh' : ''}</span>))}
      </div>
      <div className="wb-ncc-hd"><Logo x={x} /><div className="wb-ncc-tt"><Ten x={x} /><KhuVuc x={x} /></div></div>
      <Nganh x={x} n={2} />
      <div className="wb-ncc-ft"><div className="wb-ncc-tt"><So x={x} /></div><Xem x={x} /></div>
    </article>
  )
}

/* Bảng: mỗi nhà cung cấp 1 dòng số liệu. kv / gia = có cột đó không (theo quyền) */
export function SupplierTable({ items, kv, gia }) {
  return (
    <div className="wb-ncc-tb">
      <table>
        <thead><tr><th>Nhà cung cấp</th>{kv && <th className="phu">Khu vực</th>}<th className="phu">Ngành hàng</th><th className="r">Sản phẩm</th><th className="r">Dự án</th>{gia && <th className="r phu">Khoảng giá</th>}<th aria-label="Xem" /></tr></thead>
        <tbody>
          {items.map(x => (
            <tr key={x.ten} onClick={x.onOpen}>
              <td><div className="wb-ncc-hd"><Logo x={x} /><Ten x={x} /></div></td>
              {kv && <td className="phu"><KhuVuc x={x} /></td>}
              <td className="phu"><Nganh x={x} n={1} /></td>
              <td className="r">{x.nSp.toLocaleString('vi-VN')}</td>
              <td className="r">{x.nDa}</td>
              {gia && <td className="r phu">{x.gia}</td>}
              <td className="r"><Xem x={x} /></td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

/* Danh sách dài: vẽ dần khi kéo gần tới cuối. children(phần đang vẽ) */
/* nho: ref {khoa, n} của trang, mở chi tiết rồi quay lại thì vẽ đủ số thẻ cũ để về đúng chỗ đang xem */
export function SupplierMore({ items, vis, nho, khoa, children }) {
  const [n, setN] = useState(() => (nho.current.khoa === khoa ? nho.current.n : BUOC))
  useEffect(() => { nho.current = { khoa, n } }, [nho, khoa, n])
  const moc = useRef(null)
  useMoreOnScroll(moc, () => setN(x => x + BUOC), [n, items.length, vis])
  return <>{children(items.slice(0, n))}{n < items.length && <div ref={moc} className="wb-ncc-moc" />}</>
}
