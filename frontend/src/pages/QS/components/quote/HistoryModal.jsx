import { useEffect, useLayoutEffect, useMemo, useRef, useSyncExternalStore } from 'react'
import Icon from '../../../../components/ui/Icon'
import QsIcon from '../common/QsIcon'
import { MrootPortal } from '../common/Mroot'
import { getDialogs } from '../common/dialogs'
import { money } from '../../lib/format.js'
import { bgHist_, bgHistAnTong_, bgMa_, bgTong_, bgVatParts_, computeQuoteLocal, BG_LYDO } from '../../lib/quote.js'
import { useQsStore } from '../../state/store'
import { fmtDateTime_, cpSigned_, freshModel } from './quoteModel'
import { balanceCols_, bgChu_, bgDocCss_, docScreenCss, fitA4_ } from './docCss'
import { hDoGhi_, hDoSub_, hDoVer_ } from './docModel'
import { bgHistDiff, printDoc } from './quoteActions'
import { useBgFontLink } from './QuotePreview'

/* Esc chỉ đóng khi không có hộp thoại nào đè lên (vd "So sánh"): nghe ở pha capture để đọc trạng thái TRƯỚC khi
   ConfirmDialog tự đóng vì cùng phím Esc */
function useEsc(onClose) {
  useEffect(() => {
    const k = e => {
      if (e.key !== 'Escape') return
      const d = getDialogs()
      if (d.confirm || (d.asks && d.asks.length)) return
      onClose()
    }
    document.addEventListener('keydown', k, true)
    return () => document.removeEventListener('keydown', k, true)
  }, [onClose])
}

const AN_TONG = 'Có dòng bạn chưa được cấp quyền xem giá nên không hiện tổng của phiên bản này'

/* Lịch sử báo giá (bgHistOpen_ PUB/baogia.js:1218-1236): mới nhất trước; 10 bản mới nhất còn bản chụp -> Xem / So sánh */
export function HistoryModal({ onClose, onView }) {
  const projData = useQsStore(s => s.projData)
  const cur = useQsStore(s => s.cur)
  useEsc(onClose)
  const h = bgHist_(projData).slice().reverse()
  const tongNay = useMemo(() => {
    const m = freshModel()
    // so với tổng các phiên bản (tính trên đủ dữ liệu) -> dùng bản đủ dữ liệu m.full
    return bgTong_(computeQuoteLocal(false, m.full).subtotal, m.full.bgCfg, m.full.cur && m.full.cur.vat, bgVatParts_(m.full)).total
  }, [projData, cur])
  return (
    <MrootPortal>
      <div className="qsc-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qsq-hist" role="dialog">
          <div className="qsq-dh"><h3><QsIcon name="doc" size={16} /> Lịch sử báo giá — {bgMa_(cur)}</h3>
            <button type="button" className="qsc-x" onClick={onClose}>✕</button></div>
          <div className="qsq-hist-b">
            {h.length ? (
              <table className="qsq-ht">
                <thead><tr><th>Phiên bản</th><th>Thời điểm</th><th>Người lập</th><th>Lý do</th><th className="num">Số dòng</th><th className="num">Tổng</th><th className="num">So với hiện tại</th><th /></tr></thead>
                <tbody>
                  {h.map((v0, i) => {
                    const an = bgHistAnTong_(v0)   // tổng bị ẩn theo người tạo: để trống tổng và chênh lệch
                    const d = cpSigned_(tongNay - v0.tong)
                    const v = { ...v0, ver: Number(v0.ver) || 0, n: Number(v0.n) || 0 }     // dữ liệu lưu: ép số trước khi hiện
                    return (
                      <tr key={v.ver + '-' + i}>
                        <td><b>v{v.ver}</b></td><td>{fmtDateTime_(v.at)}</td><td>{v.by || ''}</td><td>{BG_LYDO[v.lyDo] || v.lyDo || ''}</td>
                        <td className="num">{v.n || 0}</td><td className="num" title={an ? AN_TONG : undefined}>{an ? '' : <b>{money(v.tong)}</b>}</td>
                        <td className="num" title={an ? AN_TONG : undefined}>{an ? '' : d.v ? <span className={d.cls}>{money(d.v)}</span> : <span className="muted">bằng nhau</span>}</td>
                        <td>{v.snap
                          ? <span className="qsq-acts"><button type="button" className="qs-qt-btn" onClick={() => onView(v0)}>Xem</button>
                            <button type="button" className="qs-qt-btn" onClick={() => bgHistDiff(v0.ver)}>So sánh</button></span>
                          : <span className="muted" title="Chỉ 10 phiên bản gần nhất giữ nội dung đầy đủ">chỉ còn tóm tắt</span>}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            ) : <div className="qsq-empty">Chưa có phiên bản nào. Bấm <b>Chốt phiên bản</b>, hoặc xuất PDF / Excel — mỗi lần xuất nội dung mới được lưu tự động.</div>}
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}

/* Xem lại 1 phiên bản đã chốt (bgHistView_ 1250-1264): trang + màu + cột của chính bản chụp; in lại đúng bản đó */
export function VersionView({ v, onClose }) {
  useEsc(onClose)
  const hv = useSyncExternalStore(hDoSub_, hDoVer_)   // số đo chiều cao dòng đổi -> chia trang lại (như QuoteTab)
  const kq = useMemo(() => {
    const m = freshModel({ v })
    return { pages: m.ptErr ? [] : m.pages(), mau: m.mau, chu: bgChu_(m.ctx.bgCfg), err: m.ptErr }
  }, [v, hv])   // eslint-disable-line react-hooks/exhaustive-deps
  useBgFontLink(kq.chu.font, 'qs-bg-font-ver')
  const boxRef = useRef(null)
  const docRef = useRef(null)
  const doRef = useRef(null)
  const kho = kq.chu.kho || { w: 1123, h: 794 }
  /* Đo chiều cao thật từng dòng của bản chụp ở khung ẩn (như QuotePreview) -> docModel chia trang theo số đo thay vì dồn cả tờ bìa vào
     trang 1. Chỉ ghi chiều cao dòng (hDoGhi_, chỉ tăng; khoá gồm font / cỡ / đệm của bản chụp nên không đè số đo của Xuất báo giá);
     chỗ trống mỗi trang (hChoGhi_) để bản xem trước chính đo, tránh hai nơi ghi đè nhau */
  useLayoutEffect(() => {
    const an = doRef.current
    if (!an || kq.err) return undefined
    const run = () => {
      an.innerHTML = kq.pages.map(x => x.html).join('')
      ;[].slice.call(an.querySelectorAll('table.qsd-qx-tbl:not(.qsd-qx-cover)')).forEach(tb => { try { balanceCols_(tb, window) } catch (e) { /* bỏ qua */ } })
      const ds = [].slice.call(an.querySelectorAll('[data-hk]')).map(x => {
        let hh = x.getBoundingClientRect().height
        if (x.tagName !== 'TR') { const cs = getComputedStyle(x); hh += (parseFloat(cs.marginTop) || 0) + (parseFloat(cs.marginBottom) || 0) }
        return [x.getAttribute('data-hk'), hh]
      })
      an.innerHTML = ''
      hDoGhi_(ds)
    }
    run()
    let alive = true
    try { document.fonts.ready.then(() => { if (alive) run() }) } catch (e) { /* trình duyệt cũ: bỏ qua */ }
    return () => { alive = false }
  }, [kq])
  /* như trang Xuất báo giá: trang rộng vừa khung xem, mỗi trang giữ đúng khổ in (fitA4_), chạy lại khi font tải xong */
  useLayoutEffect(() => {
    const box = boxRef.current; const doc = docRef.current
    if (!box || !doc) return undefined
    const apply = () => {
      const cs = getComputedStyle(box)
      const rong = box.clientWidth - (parseFloat(cs.paddingLeft) || 0) - (parseFloat(cs.paddingRight) || 0) - 18
      doc.style.zoom = rong > 0 ? rong / kho.w : 1
    }
    apply()
    fitA4_(doc, kho.h)
    let alive = true
    try { document.fonts.ready.then(() => { if (alive) fitA4_(doc, kho.h) }) } catch (e) { /* trình duyệt cũ: bỏ qua */ }
    if (typeof ResizeObserver === 'undefined') return () => { alive = false }
    const ro = new ResizeObserver(apply)
    ro.observe(box)
    return () => { alive = false; ro.disconnect() }
  }, [kq, kho.w, kho.h])
  return (
    <MrootPortal>
      <div className="qsc-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qsq-ver" role="dialog">
          <div className="qsq-dh"><h3><Icon name="eye" size={16} /> {v.ma} · v{v.ver} — {fmtDateTime_(v.at)}</h3>
            {!kq.err && <button type="button" className="qs-qt-btn red" onClick={() => printDoc(kq.pages, bgDocCss_(kq.mau, kq.chu))}><Icon name="download" size={14} />In / PDF bản này</button>}
            <button type="button" className="qsc-x" onClick={onClose}>✕</button></div>
          <div className="qsq-ver-b qsq-vv" ref={boxRef}>
            <style>{docScreenCss(kq.mau, '.qsq-vv', kq.chu)}</style>
            {kq.err
              ? <div className="qsq-empty" role="alert">Bảng Phần thô trong bản đã chốt bị hỏng: {kq.err}</div>
              : <div className="qsd-doc" ref={docRef} dangerouslySetInnerHTML={{ __html: kq.pages.map(p => p.html).join('') }} />}
            {/* khung ẩn đo chiều cao dòng (cao 0, không chiếm chỗ cuộn); display:block như khung đo của QuotePreview */}
            <div aria-hidden="true" style={{ height: 0, overflow: 'hidden', visibility: 'hidden' }}><div className="qsd-doc" ref={doRef} style={{ display: 'block' }} /></div>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
