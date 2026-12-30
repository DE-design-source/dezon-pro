import { useEffect, useId, useRef, useState } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import Icon from '../../../../components/ui/Icon'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { fmtDate, money } from '../../lib/format.js'
import { refreshNotifCount, useQsStore } from '../../state/store'
import { fmtDateTime_ } from '../admin/adminUtil'
import { MrootPortal } from '../common/Mroot'
import ProductThumb from '../common/ProductThumb'
import StatusView from '../common/StatusView'
import { qsConfirm, qsToast } from '../common/dialogs'
import RfqCompare from './RfqCompare'
import { addedLast, askedQty, diffText, isAdded, isExcluded, missingOf, priceOf, qty, qtyChanged } from './rfqAnswer'
import { MSG_MAX, SEND_COLS, SEND_COLS_DEF, bySupplier, canDelete as canDel_, colOf, errMsg, firstImg, movesOf, todayIso, vnd } from './rfqModel'
import { useDlgClose } from './useDlgClose'

/* Ảnh và Mã SP nằm trong ô Sản phẩm; cột chữ dài cắt 3 dòng, rê chuột đọc đủ */
const IN_SP = ['image', 'productCode']
const LONG = ['description', 'dimensions']
const NAMES_MAX = 6   // số tên cột bày ở khung trái, còn lại gộp thành "và n cột khác"

/* Hạn và lời nhắn đang sửa: base = giá trị lúc bắt đầu sửa, chỉ ô khác base mới là do người dùng đổi */
const infoOf = d => ({ deadline: d.deadline || '', message: d.message || '' })
const INFO = [['deadline', 'hạn trả lời'], ['message', 'lời nhắn']]
const changed = (ed, k) => !!ed && ed[k] !== ed.base[k]
/* Nạp bản mới r trong lúc đang sửa: ô chưa đụng tới theo bản mới, ô đã sửa giữ nguyên; clash = ô mà người khác cũng vừa sửa */
function rebase(ed, r) {
  if (!ed) return ed
  const base = infoOf(r), out = { ...ed, base, clash: ed.clash }
  INFO.forEach(([k, name]) => {
    if (!changed(ed, k)) out[k] = base[k]
    else if (base[k] !== ed.base[k] && base[k] !== ed[k] && out.clash.indexOf(name) < 0) out.clash = out.clash.concat(name)
  })
  return out
}

/* Các cột bên gửi đã chọn, đúng thứ tự gửi: cột thông số của danh mục (specColumns, nhãn máy chủ) đứng sau Thông số thiết kế.
   Yêu cầu cũ không có columns: theo các cột bật sẵn. more = cột cơ bản hiện thêm */
function sentCols(d, more = []) {
  const sent = (d.columns || SEND_COLS_DEF).concat(more)
  const at = SEND_COLS.findIndex(c => c[0] === 'dimensions') + 1
  const base = list => list.filter(c => sent.indexOf(c[0]) >= 0).map(c => ({ key: c[0], label: c[1], get: x => x[c[0]] }))
  const specs = (d.specColumns || []).map(c => ({ key: c.key, label: c.label, spec: true, get: x => (x.specs || {})[c.key] }))
  return [...base(SEND_COLS.slice(0, at)), ...specs, ...base(SEND_COLS.slice(at))]
}
/* Cột bên gửi không chọn nhưng dòng nhà cung cấp thêm có ghi: phải hiện, nếu không bên gửi không biết họ ghi gì */
const addedCols = items => SEND_COLS.map(c => c[0]).filter(k => items.some(x => isAdded(x) && x[k]))
/* Tên cột nhà cung cấp thấy: Sản phẩm (sau Mã SP) và Số lượng (cuối) luôn gửi */
function sentNames(all) {
  const names = inSp => all.filter(c => (IN_SP.indexOf(c.key) >= 0) === inSp).map(c => c.label)
  return [...names(true), 'Sản phẩm', ...names(false), 'Số lượng']
}

/* Chi tiết một yêu cầu báo giá: thông tin gửi / trả lời, bảng dòng kèm giá nhà cung cấp báo, so sánh các nhà cung cấp cùng lần gửi.
   Mỗi nhà cung cấp có thể nhận dòng khác nhau; có dòng chung để so hay không thì RfqCompare tự báo.
   Người có quyền sửa đổi được hạn và lời nhắn khi yêu cầu chưa đóng.
   Props: id, rows (mọi thẻ đang có), canPrice, canEdit, canDelete, onClose(), onOpen(id), onMove(card, trạng thái) -> Promise<card | null>,
          onDelete(card) -> Promise<bool>, onSaved(card), onStale() */
export default function RfqDetailDialog({ id, rows, canPrice, canEdit, canDelete, onClose, onOpen, onMove, onDelete, onSaved, onStale }) {
  const uid = useId()
  const [d, setD] = useState(null)
  const [err, setErr] = useState(null)
  const [again, setAgain] = useState(0)
  const [tab, setTab] = useState('items')
  const [ed, setEd] = useState(null)   // {deadline, message, base, clash} đang sửa
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const live = useRef(true)
  useEffect(() => { live.current = true; return () => { live.current = false } }, [])
  /* Thẻ trên bảng có bản mới hơn (vừa đổi trạng thái, vừa tải lại) thì đọc lại chi tiết */
  const row = rows.find(x => String(x.id) === String(id))
  const ver = row ? row.version : 0
  useEffect(() => {
    const ac = new AbortController()
    setErr(null)
    api.getQuoteRequest(id, ac.signal).then(r => { if (!ac.signal.aborted) { setD(r); setEd(x => rebase(x, r)) } }, e => { if (!isAbort(e) && !ac.signal.aborted) setErr(e) })
    return () => ac.abort()
  }, [id, ver, again])

  /* Báo giá mới đã hiện ra: đánh dấu đã xem, số trên tab và trên chuông giảm theo */
  const moi = useQsStore(s => s.rfqUnread.indexOf(String(id)) >= 0)
  const loaded = !!d && String(d.id) === String(id)
  useEffect(() => { if (moi && loaded) api.viewQuoteRequest(id).then(refreshNotifCount, () => {}) }, [id, moi, loaded])

  const dirty = () => INFO.some(([k]) => changed(ed, k))
  const drop = { title: 'Bỏ phần đang sửa?', note: 'Hạn trả lời và lời nhắn vừa sửa chưa được lưu.' }
  const close = useDlgClose({ busy, onClose, dirty, ...drop })
  /* Mở yêu cầu của nhà cung cấp khác từ bảng so sánh: hộp này bị thay, nên hỏi như lúc đóng */
  async function openOther(other) {
    if (busy || String(other) === String(id)) return
    if (dirty() && !(await qsConfirm({ ...drop, ok: 'Bỏ', huy: 'Tiếp tục nhập', nguyHiem: true }))) return
    if (live.current) onOpen(other)
  }

  async function save() {
    if (busy) return
    if (!dirty()) { setEd(null); return }
    if (ed.deadline && changed(ed, 'deadline') && ed.deadline < todayIso()) { setMsg('Hạn trả lời đã qua, chọn ngày khác.'); return }
    const body = { version: d.version }
    if (changed(ed, 'deadline')) body.deadline = ed.deadline || null
    if (changed(ed, 'message')) body.message = ed.message.trim()
    setBusy(true); setMsg('')
    try {
      const r = await api.patchQuoteRequest(d.id, body)
      onSaved(r)
      if (!live.current) return
      setD(x => ({ ...x, ...r })); setEd(null); setBusy(false)
      qsToast('Đã lưu')
    } catch (e) {
      if (!live.current || isAbort(e)) return
      setBusy(false)
      const mat = !!e && e.name === 'QsUnreachableError'   // mất mạng giữa chừng: máy chủ có thể đã ghi
      setMsg(mat ? 'Mất kết nối nên chưa rõ đã lưu hay chưa. Kiểm tra lại nội dung rồi lưu lại nếu cần.' : 'Không lưu được: ' + errMsg(e))
      if (mat || (e && e.status === 409)) { onStale(); setAgain(n => n + 1) }
    }
  }
  async function act(fn) {
    if (busy) return
    setBusy(true); setMsg('')
    const r = await fn()
    if (!live.current) return
    setBusy(false)
    if (r && r.id) setD(x => ({ ...x, ...r }))
  }

  const st = d && colOf(d.status)
  const batch = d ? rows.filter(x => x.batchId === d.batchId) : []
  const canCompare = canPrice && batch.length > 1
  const moves = d && canEdit ? movesOf(d) : []
  const items = addedLast((d && d.items) || [])
  const missing = missingOf(items)
  const diff = d && d.quotedAt ? diffText(items) : ''
  const all = d ? sentCols(d, addedCols(items)) : []
  const shown = key => all.some(c => c.key === key)
  const gia = !!(d && d.sentPriceLabel)   // đã gửi kèm giá và người xem được xem loại giá đó
  const cols = all.filter(c => IN_SP.indexOf(c.key) < 0)
  const names = d ? sentNames(sentCols(d)) : [], rest = names.length - NAMES_MAX
  const open = d && (d.status === 'sent' || d.status === 'quoted')
  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) close() }}>
        <div className="qsc-dlg qsrq-dlg" role="dialog" aria-modal="true" aria-labelledby={uid + 'h'}>
          <div className="qsrq-dh">
            <span className="ic"><Icon name="receipt" size={16} /></span>
            <div><h3 id={uid + 'h'}>{d ? d.supplierName : 'Yêu cầu báo giá'}</h3><small>{d ? d.projectName + ' · ' + d.projectCode : 'Đang tải…'}</small></div>
            {st && <span className="qsrq-st" style={{ '--lane': st.color }}>{st.label}</span>}
            {d && d.late && <span className="qsrq-tag late">Trễ hạn</span>}
            <button type="button" className="qsc-x" title="Đóng chi tiết yêu cầu" aria-label="Đóng chi tiết yêu cầu" disabled={busy} onClick={close}>✕</button>
          </div>
          {!d ? (
            <div className="qsrq-pane solo">
              {err ? <StatusView kind={err.status === 403 ? 'forbidden' : 'error'} title={err.status === 404 ? 'Không tìm thấy yêu cầu' : err.status === 403 ? 'Không có quyền xem yêu cầu này' : 'Không tải được yêu cầu'}
                message={err.status === 404 ? 'Yêu cầu đã bị xoá hoặc thuộc công ty khác.' : errMsg(err)} onRetry={err.status === 404 ? undefined : () => setAgain(n => n + 1)} />
                : <StatusView kind="loading" message="Đang tải yêu cầu…" />}
            </div>
          ) : (
            <div className="qsrq-db">
              <aside className="qsrq-info">
                <dl>
                  <Row k="Người gửi" v={d.createdByName} />
                  <Row k="Ngày gửi" v={fmtDateTime_(d.createdAt)} />
                  <Row k="Nhà cung cấp xem" v={d.viewedAt ? fmtDateTime_(d.viewedAt) : 'Chưa xem'} />
                  <Row k="Ngày báo giá" v={d.quotedAt ? fmtDateTime_(d.quotedAt) + (d.quotedByName ? ' · ' + d.quotedByName : '') : 'Chưa báo giá'} />
                  {!ed && <Row k="Hạn trả lời" v={d.deadline ? fmtDate(d.deadline) : 'Không đặt hạn'} />}
                  {!ed && <Row k="Lời nhắn" v={d.message} pre />}
                  <Row k="Cột nhà cung cấp thấy" title={names.join(', ')} v={rest > 1 ? names.slice(0, NAMES_MAX).join(', ') + ' và ' + rest + ' cột khác' : names.join(', ')} />
                  {gia && <Row k="Giá gửi kèm" v={d.sentPriceLabel} />}
                  {d.status === 'rejected' && <Row k={bySupplier(d) ? 'Nhà cung cấp từ chối' : 'Bên mình đóng'} v={d.closeReason || 'Không ghi lý do'} pre />}
                </dl>
                {ed ? (
                  <div className="qsrq-form">
                    <div className="f"><span>Hạn trả lời</span><DatePicker className="qsrq-dp" value={ed.deadline} min={todayIso()} clearable placeholder="Không đặt hạn" ariaLabel="Hạn trả lời" onChange={v => { if (!busy) setEd({ ...ed, deadline: v || '' }) }} /></div>
                    <div className="f"><label htmlFor={uid + 'm'}>Lời nhắn</label><textarea id={uid + 'm'} rows={5} maxLength={MSG_MAX} value={ed.message} disabled={busy} onChange={e => setEd({ ...ed, message: e.target.value })} /></div>
                    {ed.clash.length > 0 && <div className="qsc-note err" role="alert">Người khác cũng vừa sửa {ed.clash.join(', ')}. Lưu sẽ thay bằng nội dung của bạn.</div>}
                    <div className="qsrq-edb"><button type="button" className="qsc-btn" disabled={busy} onClick={() => { setEd(null); setMsg('') }}>Huỷ</button>
                      <button type="button" className="qsc-btn blue" disabled={busy} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu'}</button></div>
                  </div>
                ) : canEdit && open && <button type="button" className="qsc-btn" onClick={() => setEd({ ...infoOf(d), base: infoOf(d), clash: [] })}><Icon name="edit" size={13} />Sửa hạn, lời nhắn</button>}
                {d.quotedAt && canPrice && (
                  <dl className="ans">
                    <Row k="Thời gian giao hàng" v={d.deliveryNote} pre />
                    <Row k="Báo giá có hiệu lực đến" v={d.validUntil ? fmtDate(d.validUntil) : ''} />
                    <Row k="Ghi chú của nhà cung cấp" v={d.supplierNote} pre />
                  </dl>
                )}
              </aside>
              <div className="qsrq-pane">
                {err && <div className="qsc-note err" role="alert">Chưa tải được bản mới: {errMsg(err)}<button type="button" className="qsc-btn qsc-note-retry" onClick={() => setAgain(n => n + 1)}>Thử lại</button></div>}
                {canCompare && (
                  <div className="qsrq-seg" role="group" aria-label="Nội dung chi tiết">
                    <button type="button" className={tab === 'items' ? 'on' : ''} aria-pressed={tab === 'items'} onClick={() => setTab('items')}>Bảng báo giá</button>
                    <button type="button" className={tab === 'cmp' ? 'on' : ''} aria-pressed={tab === 'cmp'} onClick={() => setTab('cmp')}>So sánh cùng lần gửi</button>
                  </div>
                )}
                {diff && !(canCompare && tab === 'cmp') && <div className="qsrq-diff"><Icon name="edit" size={14} />Nhà cung cấp {diff}. Bóc tách không đổi theo.</div>}
                {canCompare && tab === 'cmp' ? <RfqCompare list={batch} current={d.id} onOpen={openOther} onStale={onStale} /> : (
                  <div className="qsrq-sc">
                    <table className="qsrq-tbl wide">
                      <thead><tr><th className="stt">STT</th><th className="sp">Sản phẩm</th>{cols.map(c => <th key={c.key} className={c.key === 'unit' ? 'c' : undefined}>{c.label}</th>)}<th className="r">Số lượng</th>{gia && <th className="r">Giá gửi kèm</th>}
                        {canPrice && <><th className="r">Đơn giá</th><th className="r">Thành tiền</th><th>Ghi chú</th></>}</tr></thead>
                      <tbody>
                        {items.map((x, i) => (
                          <tr key={x.id} className={isExcluded(x) ? 'off' : undefined}>
                            <td className="stt">{i + 1}</td>
                            <td className="sp"><div className="qsrq-sp">{shown('image') && <ProductThumb product={{ ten: x.productName }} src={firstImg(x.image)} size={40} />}<span><b>{x.productName || '(chưa có tên)'}</b>{shown('productCode') && x.productCode && <small>{x.productCode}</small>}
                              {(isAdded(x) || isExcluded(x)) && <span className="qsrq-tags">{isAdded(x) && <i className="qsrq-tag sent" title="Dòng nhà cung cấp thêm, không có trong yêu cầu đã gửi">Thêm</i>}{isExcluded(x) && <i className="qsrq-tag">Không báo giá</i>}</span>}</span></div></td>
                            {cols.map(c => c.spec || LONG.indexOf(c.key) >= 0
                              ? <td key={c.key} className={c.spec ? 'md' : 'lg'} title={c.get(x) || undefined}><span className="qsrq-kt">{c.get(x) || '—'}</span></td>
                              : <td key={c.key} className={c.key === 'unit' ? 'c dv' : undefined}>{c.get(x) || '—'}</td>)}
                            <td className="r sl">{qty(x.quantity)}{qtyChanged(x) && <small>Yêu cầu: {qty(askedQty(x))}</small>}</td>{gia && <td className="r">{x.sentPrice == null ? '—' : money(x.sentPrice)}</td>}
                            {canPrice && <><td className="r">{priceOf(x) == null ? '—' : money(x.unitPrice)}</td><td className="r nm">{isExcluded(x) || x.amount == null ? '—' : money(x.amount)}</td><td>{x.supplierNote || ''}</td></>}
                          </tr>
                        ))}
                      </tbody>
                      {canPrice && d.subtotal != null && (
                        <tfoot>
                          <tr><td colSpan={cols.length + (gia ? 5 : 4)}><span>Cộng chưa VAT{missing ? ' (thiếu giá ' + missing + ' dòng)' : ''}</span></td><td className="r">{money(d.subtotal)}</td><td /></tr>
                          <tr><td colSpan={cols.length + (gia ? 5 : 4)}><span>Tổng gồm VAT {Number(d.vatPct) ? Number(d.vatPct).toLocaleString('vi-VN') + '%' : '0%'}</span></td><td className="r">{vnd(d.total)}</td><td /></tr>
                        </tfoot>
                      )}
                    </table>
                    {!d.quotedAt && <div className="qsrq-none">Nhà cung cấp chưa gửi báo giá.</div>}
                    {d.quotedAt && canPrice && d.subtotal == null && <div className="qsrq-none">Một phần yêu cầu bị ẩn với tài khoản của bạn (theo hạng mục hoặc thương hiệu) nên không có tổng.</div>}
                    {d.quotedAt && !canPrice && <div className="qsrq-none">Bạn chưa được cấp quyền xem giá nhà cung cấp báo.</div>}
                  </div>
                )}
              </div>
            </div>
          )}
          <div className="qsrq-df">
            {d && canDelete && canDel_(d) && <button type="button" className="qsc-btn qsrq-del" disabled={busy} title={'Xoá yêu cầu gửi ' + d.supplierName} onClick={() => act(() => onDelete(d))}><Icon name="trash" size={13} />Xoá yêu cầu</button>}
            {msg && <span className="err" role="alert">{msg}</span>}
            <button type="button" className="qsc-btn" disabled={busy} onClick={close}>Đóng</button>
            {moves.slice().sort((a, b) => (a === 'chosen') - (b === 'chosen')).map(to => (
              <button type="button" key={to} className={'qsc-btn' + (to === 'chosen' ? ' blue' : '')} disabled={busy || !!ed} title={ed ? 'Lưu hoặc huỷ phần đang sửa trước' : undefined} onClick={() => act(() => onMove(d, to))}>
                {to === 'chosen' ? <><Icon name="check" size={14} />Chọn báo giá này</> : to === 'rejected' ? 'Từ chối' : d.status === 'chosen' ? 'Bỏ chọn' : 'Mở lại'}
              </button>
            ))}
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}

function Row({ k, v, pre, title }) {
  return <div><dt>{k}</dt><dd className={pre ? 'pre' : ''} title={title}>{v || '—'}</dd></div>
}
