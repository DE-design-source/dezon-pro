import { useEffect, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { MrootPortal } from '../common/Mroot'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money, fmtDate } from '../../lib/format'
import { DX_TEN_, dxStatusCls_, anVon_, anTong_, anDong_ } from '../../lib/purchase'
import { fmtDateTime_ } from './purchaseUi'

/* Chi tiết phiếu đề xuất #dxOv (port dxDetail / dxDetailHtml_, PUB/muahang.js:392-450).
   Lấy phiếu từ danh sách của dự án (đã có items) [F7]; không có thì Admin gọi getDeXuat, người khác gọi getMyDeXuat
   (route chỉ bản Go GET /my-proposals/:code - chỉ phiếu của chính mình, M13.1: mở từ thông báo de_xuat*).
   Nút Duyệt / Từ chối chỉ hiện cho Admin (máy chủ chỉ cho Admin duyệt).
   noGia = không hiện số tiền, noPct = không hiện % đề xuất giảm (mục nhỏ của quyền; máy chủ che số thì phiếu có an = ['von']).
   Phiếu có an 'chu' (dòng hàng bị ẩn giá theo người tạo): bỏ khối tổng, ô tiền của dòng có _an để trống.
   Props: ma, list (phiếu của dự án đang mở), isAdmin, onClose(), onResolve(ma, approve) (đã đóng hộp trước, như bản gốc). */
export default function ProposalDetail({ ma, list, isAdmin, onClose, onResolve, noGia, noPct }) {
  const [st, setSt] = useState(() => {
    const o = (list || []).filter(r => r.ma === ma)[0]
    return o ? { o } : { loading: true }
  })

  useEffect(() => {
    if (!st.loading) return undefined
    const ctl = new AbortController()
    const load = isAdmin ? api.getDeXuat : api.getMyDeXuat
    load(ma, ctl.signal)
      .then(o => setSt({ o }))
      .catch(e => { if (!isAbort(e)) setSt({ err: e.message }) })
    return () => ctl.abort()
    // chỉ tải 1 lần khi mở (st.loading chặn tải lại)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ma, isAdmin])

  useEffect(() => {
    const k = e => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', k)
    return () => document.removeEventListener('keydown', k)
  }, [onClose])

  let body
  if (st.loading) body = <div className="qs-po-dx-empty">Đang tải…</div>
  else if (st.err != null) body = <div className="qs-po-dx-empty">Lỗi tải phiếu: {st.err}</div>
  else body = <DetailBody o={st.o || {}} noGia={noGia || anVon_(st.o)} noPct={noPct || anVon_(st.o)} anTong={anTong_(st.o)} canResolve={!!isAdmin} onResolve={(approve) => { onClose(); onResolve(st.o.ma, approve) }} />

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qs-po-dx" role="dialog" aria-modal="true">
          <div className="qs-po-dlg-h">
            <h3><Icon name="gauge" size={16} /> Chi tiết đề xuất</h3>
            <button type="button" className="qsc-x" onClick={onClose}>✕</button>
          </div>
          <div className="qs-po-dx-body">{body}</div>
        </div>
      </div>
    </MrootPortal>
  )
}

function DetailBody({ o, noGia, noPct, anTong, canResolve, onResolve }) {
  const scls = dxStatusCls_(o.status)
  const isCK = o.loai !== 'tt'
  const info = (k, v) => (v ? <div className="qs-po-dx-i" key={k}><span>{k}</span><b>{v}</b></div> : null)
  const items = o.items || []
  let head, rows, tot
  if (isCK) {
    head = <tr><th className="c">STT</th><th>Sản phẩm</th><th className="c">ĐVT</th><th className="n">SL</th>{!noGia && <th className="n">Đơn giá hiện tại</th>}{!noPct && <th className="c">Đề xuất giảm</th>}{!noGia && <th className="n">Đơn giá đề xuất</th>}{!noGia && <th className="n">Thành tiền</th>}</tr>
    rows = items.length ? items.map((it, i) => (
      <tr key={i}>
        <td className="c">{i + 1}</td>
        <td><b>{it.ten || ''}</b>{it.ma ? <span className="qs-po-dx-code">{it.ma}</span> : null}</td>
        <td className="c">{it.dvt || ''}</td><td className="n">{it.sl || 0}</td>
        {!noGia && <td className="n">{anDong_(it, 'donGiaGoc') ? '' : money(it.donGiaGoc)}</td>}
        {!noPct && <td className="c">{anDong_(it, 'pct') ? '' : <b className="qs-po-dx-pct">{(it.pct || 0) + '%'}</b>}</td>}
        {!noGia && <td className="n">{anDong_(it, 'donGia') ? '' : money(it.donGia)}</td>}
        {!noGia && <td className="n b">{anDong_(it, 'thanhTien') ? '' : money(it.thanhTien)}</td>}
      </tr>
    )) : <tr><td colSpan={8} className="qs-po-dx-none">Phiếu không có dòng nào.</td></tr>
    tot = (
      <>
        <div><span>Giá hiện tại</span><b>{money(o.tongGoc)} đ</b></div>
        <div><span>Sau đề xuất</span><b>{money(o.tongDeXuat)} đ</b></div>
        <div className="grand"><span>TIẾT KIỆM</span><b>{money(o.tienGiam)} đ</b></div>
      </>
    )
  } else {
    head = <tr><th className="c">Đợt</th><th className="c">Tỷ lệ</th>{!noGia && <th className="n">Số tiền</th>}<th className="c">Ngày dự kiến</th><th>Ghi chú</th></tr>
    rows = items.length ? items.map((it, i) => (
      <tr key={i}>
        <td className="c b">{it.ten || ('Đợt ' + (i + 1))}</td>
        <td className="c">{anDong_(it, 'pct') ? '' : <b className="qs-po-dx-pct">{anVon_(o) ? '—' : (it.pct || 0) + '%'}</b>}</td>
        {!noGia && <td className="n b">{anTong || anDong_(it, 'thanhTien') ? '' : money(it.thanhTien)}</td>}
        <td className="c">{it.ngay ? fmtDate(it.ngay) : '—'}</td>
        <td>{it.ghiChu || ''}</td>
      </tr>
    )) : <tr><td colSpan={5} className="qs-po-dx-none">Phiếu không có đợt nào.</td></tr>
    tot = (
      <>
        <div><span>Giá trị đơn hàng</span><b>{money(o.tongGoc)} đ</b></div>
        <div className="grand"><span>TỔNG ĐỀ XUẤT</span><b>{money(o.tongDeXuat)} đ</b></div>
      </>
    )
  }
  return (
    <>
      <div className="qs-po-dx-head">
        <div className="qs-po-dx-ma">{o.ma}<span className={`qs-po-badge ${scls}`}>{o.status || ''}</span>
          <span className="qs-po-dx-kind">{DX_TEN_[o.loai] || 'Đề xuất'}</span></div>
        <div className="qs-po-dx-grid">
          {info('Nhà cung cấp', o.supplier)}{info('Dự án', o.project)}
          {info('Người gửi', o.requester)}{info('Phòng ban', o.phongBan)}
          {info('Hạng mục', o.hangMuc)}{info('Ngày gửi', fmtDateTime_(o.at))}
          {o.nguoiDuyet ? info('Người duyệt', o.nguoiDuyet) : null}
          {o.ngayDuyet ? info('Ngày duyệt', fmtDateTime_(o.ngayDuyet)) : null}
        </div>
        {o.ghiChu ? <div className="qs-po-dx-note"><Icon name="fileText" size={12} /> {o.ghiChu}</div> : null}
      </div>
      <div className="qs-po-dx-tblwrap"><table className="qs-po-dx-tbl"><thead>{head}</thead><tbody>{rows}</tbody></table></div>
      {!noGia && !anTong && <div className="qs-po-dx-tot">{tot}</div>}
      {canResolve && o.status === 'Chờ duyệt' && (
        <div className="qs-po-dx-act">
          <button type="button" className="qsc-btn qs-po-danger" onClick={() => onResolve(false)}>Từ chối</button>
          <button type="button" className="qsc-btn blue" onClick={() => onResolve(true)}><Icon name="check" size={15} /> Duyệt phiếu</button>
        </div>
      )}
    </>
  )
}
