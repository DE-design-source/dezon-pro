import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import DatePicker from '../../../../components/ui/DatePicker'
import StatusView from '../common/StatusView'
import { qsConfirm, qsToast } from '../common/dialogs'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money, fmtDate, tkNum_, qbNorm_ } from '../../lib/format'
import { useQsStore } from '../../state/store'
import './orders.css'

/* Quản lý đơn hàng (phiếu IT #116, #117): đơn mua hàng gửi tới nhà cung cấp, trạng thái xử lý đơn, thanh toán, công nợ.
   Tài khoản nhà cung cấp: chỉ đơn của nhà cung cấp mình (máy chủ lọc); admin công ty: mọi đơn. */
const TAB = 'dsdon'
const ST_CLS = { 'Mới': 'moi', 'Đã xác nhận': 'xn', 'Đang giao': 'giao', 'Đã giao': 'ok', 'Huỷ': 'huy' }
const PAY_CLS = { 'Đã thanh toán': 'ok', 'Trả một phần': 'mot', 'Còn nợ': 'no', 'Đã huỷ': 'huy' }
const today_ = () => { const d = new Date(), p = n => String(n).padStart(2, '0'); return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) }

export default function SupplierOrdersPage() {
  const tab = useQsStore(s => s.tab)
  const on = tab === TAB
  const [data, setData] = useState(null)
  const [err, setErr] = useState('')
  const [errCode, setErrCode] = useState(0)
  const [loading, setLoading] = useState(false)
  const [fSt, setFSt] = useState('')
  const [fPay, setFPay] = useState('')
  const [fNcc, setFNcc] = useState('')
  const [q, setQ] = useState('')
  const [sel, setSel] = useState('')
  const ctl = useRef(null)

  const load = useCallback(() => {
    if (ctl.current) ctl.current.abort()
    const c = new AbortController()
    ctl.current = c
    setLoading(true); setErr(''); setErrCode(0)
    api.listSupplierOrders(c.signal)
      .then(r => { if (!c.signal.aborted) setData(r || {}) })
      .catch(e => { if (!isAbort(e) && !c.signal.aborted) { setErr((e && e.message) || 'Không tải được danh sách đơn'); setErrCode((e && e.status) || 0) } })
      .finally(() => { if (!c.signal.aborted) setLoading(false) })
  }, [])
  useEffect(() => { if (on) load() }, [on, load])
  useEffect(() => () => { if (ctl.current) ctl.current.abort() }, [])

  const orders = useMemo(() => (data && data.orders) || [], [data])
  const shown = useMemo(() => {
    const k = qbNorm_(q.trim())
    return orders.filter(o => (!fSt || o.trangThai === fSt) && (!fPay || o.thanhToan === fPay) && (!fNcc || o.ncc === fNcc)
      && (!k || qbNorm_([o.maDon, o.duAn, o.maDA, o.ncc, o.hangMuc, o.nguoiGui].join(' ')).indexOf(k) >= 0))
  }, [orders, fSt, fPay, fNcc, q])
  const sm = (data && data.summary) || {}
  const statuses = (data && data.statuses) || Object.keys(ST_CLS)
  const suppliers = (data && data.suppliers) || []

  /* cập nhật 1 dòng danh sách từ chi tiết vừa trả về (đổi trạng thái / thanh toán) rồi tính lại tổng hợp */
  const patchRow = d => setData(cur => {
    if (!cur) return cur
    const list = cur.orders.map(o => (o.maDon === d.maDon ? { ...o, ...pick_(d) } : o))
    const live = list.filter(o => o.trangThai !== 'Huỷ')
    const sum = k => live.reduce((s, o) => s + (Number(o[k]) || 0), 0)
    return { ...cur, orders: list, summary: { tongDon: list.length, doanhThu: sum('tongCong'), daThu: sum('daTra'), congNo: sum('conNo') } }
  })

  if (!on && !data) return null
  if (errCode === 403) return <div className="qs-so"><StatusView kind="forbidden" title="Không có quyền xem Quản lý đơn hàng" message={err} /></div>
  if (err && !data) return <div className="qs-so"><StatusView kind="error" message={err} onRetry={load} /></div>
  if (!data) return <div className="qs-so"><StatusView kind="loading" message="Đang tải đơn hàng…" /></div>

  const filtered = fSt || fPay || fNcc || q.trim()
  return (
    <div className="qs-so">
      <div className="qs-so-band">
        <div className="qs-so-band-t"><Icon name="cart" size={16} /><b>Quản lý đơn hàng</b>{data.seller && <span className="qs-so-band-sub">Nhà cung cấp: {suppliers.join(', ') || '—'}</span>}</div>
        <div className="qs-so-stats">
          <span><i>Tổng đơn</i><b>{sm.tongDon || 0}</b></span>
          <span><i>Doanh thu</i><b>{money(sm.doanhThu)} đ</b></span>
          <span><i>Đã thu</i><b className="ok">{money(sm.daThu)} đ</b></span>
          <span><i>Công nợ</i><b className={sm.congNo > 0 ? 'no' : ''}>{money(sm.congNo)} đ</b></span>
        </div>
        <button type="button" className="qs-so-band-btn" title="Tải lại danh sách đơn" disabled={loading} onClick={load}><Icon name="refresh" size={14} /><span>{loading ? 'Đang tải…' : 'Tải lại'}</span></button>
      </div>

      <div className="qs-so-tools">
        <div className="qs-bd-seg qs-so-seg" role="tablist" aria-label="Lọc theo trạng thái đơn">
          <button type="button" className={fSt ? '' : 'on'} onClick={() => setFSt('')}>Tất cả <small>{orders.length}</small></button>
          {statuses.map(s => (
            <button type="button" key={s} className={fSt === s ? 'on' : ''} onClick={() => setFSt(fSt === s ? '' : s)}>
              {s} <small>{orders.filter(o => o.trangThai === s).length}</small>
            </button>
          ))}
        </div>
        <span className="qs-so-sep" />
        <select className="qs-so-sel" value={fPay} onChange={e => setFPay(e.target.value)} aria-label="Lọc theo thanh toán">
          <option value="">Mọi thanh toán</option>
          {Object.keys(PAY_CLS).map(k => <option key={k} value={k}>{k}</option>)}
        </select>
        {!data.seller && suppliers.length > 1 && (
          <select className="qs-so-sel" value={fNcc} onChange={e => setFNcc(e.target.value)} aria-label="Lọc theo nhà cung cấp">
            <option value="">Mọi nhà cung cấp</option>
            {suppliers.map(n => <option key={n} value={n}>{n || 'Chưa ghi NCC'}</option>)}
          </select>
        )}
        <div className="qs-so-search">
          <Icon name="search" size={14} />
          <input value={q} placeholder="Tìm mã đơn, dự án, nhà cung cấp…" onChange={e => setQ(e.target.value)} />
          {q && <button type="button" title="Xoá ô tìm" aria-label="Xoá ô tìm" onClick={() => setQ('')}><Icon name="x" size={13} /></button>}
        </div>
      </div>

      <div className="qs-so-main">
        <div className="qs-so-card qs-so-listcard">
          {!orders.length ? (
            <StatusView kind="empty" icon="cart" title="Chưa có đơn hàng"
              message={data.seller ? 'Đơn mua hàng gửi tới nhà cung cấp của bạn (QS > Mua hàng > Gửi mua hàng NCC này) sẽ hiện ở đây.' : 'Gửi đơn ở QS > Mua hàng > Gửi mua hàng NCC này, đơn sẽ hiện ở đây.'} />
          ) : !shown.length ? (
            <StatusView kind="empty" icon="search" title="Không tìm thấy đơn phù hợp" message={filtered ? 'Thử bỏ bớt bộ lọc hoặc đổi từ khoá.' : ''} />
          ) : (
            <div className="qs-so-scroll">
              <table className="qs-so-tbl">
                <thead>
                  <tr>
                    <th>Mã đơn</th><th>Dự án</th>{!data.seller && <th>Nhà cung cấp</th>}<th>Ngày gửi</th><th className="r">Số SP</th>
                    <th className="r">Tổng tiền</th><th>Trạng thái</th><th>Thanh toán</th><th className="r">Còn nợ</th>
                  </tr>
                </thead>
                <tbody>
                  {shown.map(o => (
                    <tr key={o.maDon} className={sel === o.maDon ? 'on' : ''} onClick={() => setSel(o.maDon)}>
                      <td className="ma">{o.maDon}</td>
                      <td><div className="da">{o.duAn || o.maDA || '—'}</div>{o.hangMuc && <div className="sub">{o.hangMuc}</div>}</td>
                      {!data.seller && <td>{o.ncc || '—'}</td>}
                      <td>{fmtDate(o.ngayGui)}</td>
                      <td className="r qty">{o.soSp}</td>
                      <td className="r b">{money(o.tongCong)}</td>
                      <td><span className={'qs-so-tag ' + (ST_CLS[o.trangThai] || 'moi')}>{o.trangThai}</span></td>
                      <td><span className={'qs-so-tag ' + (PAY_CLS[o.thanhToan] || 'no')}>{o.thanhToan}</span></td>
                      <td className={'r' + (o.conNo > 0 ? ' no' : '')}>{o.conNo > 0 ? money(o.conNo) : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
        <OrderDetail code={sel} statuses={statuses} seller={!!data.seller} onChanged={patchRow} onClose={() => setSel('')} />
      </div>
    </div>
  )
}

const pick_ = d => ({ trangThai: d.trangThai, daTra: d.daTra, conNo: d.conNo, thanhToan: d.thanhToan, ngayCapNhat: d.ngayCapNhat, nguoiCapNhat: d.nguoiCapNhat })

function OrderDetail({ code, statuses, seller, onChanged, onClose }) {
  const [d, setD] = useState(null)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [pay, setPay] = useState({ amount: '', date: today_(), note: '' })
  const [payErr, setPayErr] = useState('')
  const [seq, setSeq] = useState(0)

  useEffect(() => {
    setD(null); setErr(''); setPayErr(''); setPay({ amount: '', date: today_(), note: '' })
    if (!code) return undefined
    const c = new AbortController()
    api.getSupplierOrder(code, c.signal)
      .then(r => { if (!c.signal.aborted) setD(r) })
      .catch(e => { if (!isAbort(e) && !c.signal.aborted) setErr((e && e.message) || 'Không tải được đơn') })
    return () => c.abort()
  }, [code, seq])

  if (!code) {
    return (
      <div className="qs-so-card qs-so-detail">
        <StatusView kind="empty" icon="doc" title="Chọn một đơn" message="Bấm vào một dòng bên trái để xem sản phẩm, cập nhật trạng thái và ghi nhận thanh toán." />
      </div>
    )
  }
  if (err) return <div className="qs-so-card qs-so-detail"><StatusView kind="error" message={err} onRetry={() => setSeq(n => n + 1)} /></div>
  if (!d) return <div className="qs-so-card qs-so-detail"><StatusView kind="loading" message="Đang tải đơn…" /></div>

  const apply = r => { setD(r); onChanged(r) }
  const setStatus = async st => {
    if (busy || st === d.trangThai) return
    if (st === 'Huỷ' && !await qsConfirm({ title: 'Huỷ đơn ' + d.maDon + '?', note: 'Đơn huỷ không tính vào doanh thu, công nợ và không ghi nhận thanh toán được nữa. Có thể đổi lại trạng thái sau.', ok: 'Huỷ đơn', nguyHiem: true })) return
    setBusy(true)
    try { apply(await api.setSupplierOrderStatus(d.maDon, st)); qsToast('Đã chuyển đơn sang ' + st) } catch (e) { qsToast((e && e.message) || 'Không đổi được trạng thái') } finally { setBusy(false) }
  }
  const addPay = async e => {
    e.preventDefault()
    if (busy) return
    const amt = tkNum_(pay.amount)
    if (!(amt > 0)) { setPayErr('Nhập số tiền lớn hơn 0'); return }
    if (amt > d.conNo + 0.5) { setPayErr('Số tiền vượt công nợ còn lại (' + money(d.conNo) + ')'); return }
    setBusy(true); setPayErr('')
    try {
      apply(await api.addSupplierPayment(d.maDon, { amount: amt, date: pay.date, note: pay.note }))
      setPay({ amount: '', date: today_(), note: '' })
      qsToast('Đã ghi nhận thanh toán ' + money(amt) + ' đ')
    } catch (er) { setPayErr((er && er.message) || 'Không ghi nhận được thanh toán') } finally { setBusy(false) }
  }
  const delPay = async p => {
    if (busy) return
    if (!await qsConfirm({ title: 'Xoá lần thanh toán ' + money(p.soTien) + ' đ ngày ' + fmtDate(p.ngay) + '?', note: 'Công nợ của đơn ' + d.maDon + ' sẽ tăng lại đúng số tiền này.', ok: 'Xoá', nguyHiem: true })) return
    setBusy(true)
    try { apply(await api.deleteSupplierPayment(d.maDon, p.id)); qsToast('Đã xoá lần thanh toán') } catch (e) { qsToast((e && e.message) || 'Không xoá được') } finally { setBusy(false) }
  }
  const huy = d.trangThai === 'Huỷ'

  return (
    <div className="qs-so-card qs-so-detail">
      <div className="qs-so-dh">
        <div>
          <b>{d.maDon}</b>
          <div className="sub">{[d.duAn || d.maDA, !seller ? d.ncc : '', fmtDate(d.ngayGui)].filter(Boolean).join(' · ')}</div>
        </div>
        <button type="button" className="qs-so-x" title="Đóng chi tiết đơn" aria-label="Đóng chi tiết đơn" onClick={onClose}><Icon name="x" size={14} /></button>
      </div>

      <div className="qs-so-sec">
        <div className="qs-so-sec-t">Trạng thái đơn</div>
        <div className="qs-so-steps" role="radiogroup" aria-label="Trạng thái đơn">
          {statuses.map(s => (
            <button type="button" key={s} role="radio" aria-checked={d.trangThai === s} disabled={busy}
              className={(d.trangThai === s ? 'on ' : '') + (ST_CLS[s] || '')} onClick={() => setStatus(s)}>{s}</button>
          ))}
        </div>
        {d.nguoiCapNhat && <div className="qs-so-note">Cập nhật bởi {d.nguoiCapNhat}{d.ngayCapNhat ? ' lúc ' + fmtDate(d.ngayCapNhat) : ''}</div>}
      </div>

      <div className="qs-so-sec">
        <div className="qs-so-sec-t">Sản phẩm <span className="qs-bd-badge">{d.items.length}</span></div>
        <table className="qs-so-tbl sm">
          <thead><tr><th>#</th><th>Sản phẩm</th><th>ĐVT</th><th className="r">SL</th><th className="r">Đơn giá</th><th className="r">Thành tiền</th></tr></thead>
          <tbody>
            {d.items.map((it, i) => (
              <tr key={i}>
                <td className="stt">{i + 1}</td>
                <td><div className="da">{it.ten || it.ma || '—'}</div>{(it.thuongHieu || it.phong) && <div className="sub">{[it.thuongHieu, it.phong].filter(Boolean).join(' · ')}</div>}</td>
                <td className="dvt">{it.dvt}</td>
                <td className="r qty">{it.sl}</td>
                <td className="r">{money(it.donGia)}</td>
                <td className="r">{money(it.thanhTien)}</td>
              </tr>
            ))}
            <tr className="tot"><td colSpan={5}>Tổng trước VAT</td><td className="r">{money(d.tongTruocVat)}</td></tr>
            <tr className="tot"><td colSpan={5}>VAT {d.vatPct ? '(' + d.vatPct + '%)' : ''}</td><td className="r">{money(d.vat)}</td></tr>
            <tr className="tot grand"><td colSpan={5}>Tổng cộng</td><td className="r">{money(d.tongCong)}</td></tr>
          </tbody>
        </table>
      </div>

      <div className="qs-so-sec">
        <div className="qs-so-sec-t">Thanh toán <span className={'qs-so-tag ' + (PAY_CLS[d.thanhToan] || 'no')}>{d.thanhToan}</span></div>
        <div className="qs-so-paysum">
          <span><i>Tổng đơn</i><b>{money(d.tongCong)}</b></span>
          <span><i>Đã trả</i><b className="ok">{money(d.daTra)}</b></span>
          <span><i>Công nợ</i><b className={d.conNo > 0 ? 'no' : ''}>{money(d.conNo)}</b></span>
        </div>
        {d.payments.length > 0 && (
          <table className="qs-so-tbl sm">
            <thead><tr><th>Ngày</th><th className="r">Số tiền</th><th>Ghi chú</th><th>Người ghi</th><th /></tr></thead>
            <tbody>
              {d.payments.map(p => (
                <tr key={p.id}>
                  <td>{fmtDate(p.ngay)}</td>
                  <td className="r b">{money(p.soTien)}</td>
                  <td>{p.ghiChu || '—'}</td>
                  <td className="sub">{p.nguoiTao}</td>
                  <td className="r"><button type="button" className="qs-so-del" disabled={busy} title={'Xoá lần thanh toán ' + money(p.soTien) + ' đ'} aria-label={'Xoá lần thanh toán ' + money(p.soTien) + ' đ'} onClick={() => delPay(p)}><Icon name="trash" size={13} /></button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {huy ? <div className="qs-so-note">Đơn đã huỷ, không ghi nhận thanh toán.</div> : d.conNo > 0 ? (
          <form className="qs-so-payf" onSubmit={addPay}>
            <label><span>Số tiền</span>
              <input className={payErr ? 'bad' : ''} inputMode="decimal" value={pay.amount} placeholder={money(d.conNo)}
                onChange={e => { setPay({ ...pay, amount: e.target.value }); setPayErr('') }} />
            </label>
            <label><span>Ngày</span><DatePicker value={pay.date} onChange={v => setPay({ ...pay, date: v || today_() })} ariaLabel="Ngày thanh toán" /></label>
            <label className="wide"><span>Ghi chú</span>
              <input value={pay.note} maxLength={500} placeholder="Chuyển khoản, tiền mặt, số chứng từ…" onChange={e => setPay({ ...pay, note: e.target.value })} />
            </label>
            <div className="qs-so-payact">
              <button type="button" className="qsc-btn" disabled={busy} onClick={() => { setPay({ ...pay, amount: String(d.conNo) }); setPayErr('') }}>Trả hết</button>
              <button type="submit" className="qsc-btn blue" disabled={busy}>{busy ? 'Đang lưu…' : 'Ghi nhận thanh toán'}</button>
            </div>
            {payErr && <div className="qs-so-err">{payErr}</div>}
          </form>
        ) : <div className="qs-so-note ok">Đơn đã thanh toán đủ.</div>}
      </div>
    </div>
  )
}
