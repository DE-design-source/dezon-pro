import { useEffect, useRef, useState } from 'react'
import Icon from '../ui/Icon'
import DatePicker from '../ui/DatePicker'
import StatusView from '../ui/StatusView'
import { qsAlert, qsConfirm, qsToast } from '../ui/dialogs'
import { isAbort } from '../api/http'
import { fmtDate, money } from '../lib/format'
import { getQuote, markViewed, saveQuote } from '../api/quotes'
import { bodyOf, formOf, isDirty, isOpen, mergeForm, statusOf, totals } from './quoteModel'
import QuoteSheet from './QuoteSheet'

const Field = ({ label, wide, err, children }) => (
  <label className={'qs-field' + (wide ? ' qs-pi-wide' : '')}><span>{label}</span>{children}{err && <small className="bgn-err">{err}</small>}</label>
)

/* 1 yêu cầu báo giá đang mở: nạp dữ liệu, giữ biểu mẫu đang nhập, lưu / gửi; QuoteSheet vẽ bảng.
   Props: id, canEdit (quyền Sửa), canExport (Tải Excel), track (ghi nhận đã xem), onDirty(bool), onBack(), onPick(id) */
export default function QuoteDetail({ id, canEdit, canExport, track, onDirty, onBack, onPick }) {
  const [d, setD] = useState(null)
  const [form, setForm] = useState(null)
  const [err, setErr] = useState(null)
  const [seq, setSeq] = useState(0)
  const [busy, setBusy] = useState('')
  const lock = useRef(false)   // chặn bấm hai lần từ lúc mở hộp hỏi tới khi máy chủ trả lời
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])

  const apply = r => { setD(r); setForm(formOf(r)) }
  useEffect(() => {
    const ac = new AbortController()
    setErr(null)
    getQuote(id, ac.signal).then(r => {
      if (ac.signal.aborted) return
      apply(r)
      // chưa ghi nhận được lần xem thì lần mở sau ghi lại, không chặn việc báo giá
      if (track && !r.viewedAt) markViewed(id).then(v => { if (!ac.signal.aborted && v) setD(x => ({ ...x, viewedAt: v.viewedAt })) }, () => {})
    }, e => { if (!isAbort(e)) setErr(e) })
    return () => ac.abort()
  }, [id, seq])   // eslint-disable-line react-hooks/exhaustive-deps

  const ready = !!d && !!form
  const ro = !ready || !canEdit || !isOpen(d)
  const dirty = !ro && isDirty(d, form)
  useEffect(() => { onDirty(dirty) }, [dirty])   // eslint-disable-line react-hooks/exhaustive-deps

  async function run(name, ask, send, done) {
    if (lock.current) return
    lock.current = true
    try {
      const v = await ask()
      if (!v || !alive.current) return
      setBusy(name)
      const r = await send(v)
      if (!alive.current) return
      apply(r)
      qsToast(done)
    } catch (e) {
      if (isAbort(e) || !alive.current) return
      if (e.status === 409) await conflict(e)
      else qsAlert({ title: 'Chưa thực hiện được', note: e.message })
    } finally {
      lock.current = false
      if (alive.current) setBusy('')
    }
  }
  /* Bản trên máy chủ đã đổi: nạp bản mới; còn báo giá được thì chỉ giữ các ô người dùng vừa sửa để họ kiểm tra rồi gửi lại */
  async function conflict(e) {
    try {
      const r = await getQuote(id)
      if (!alive.current) return
      let more = ''
      if (isOpen(r)) {
        const { form: f, clash } = mergeForm(d, form, r)
        setD(r); setForm(f)
        more = ' Các ô bạn vừa sửa được giữ, ô còn lại theo bản mới. Kiểm tra lại rồi lưu hoặc gửi lại.'
        if (clash.length) {
          more += '\nNgười khác cũng vừa sửa: ' + clash.slice(0, 5).join(', ') + (clash.length > 5 ? ' và ' + (clash.length - 5) + ' ô khác' : '')
            + '. Đang giữ nội dung của bạn, lưu sẽ thay bản của họ.'
        }
      } else apply(r)
      qsAlert({ title: 'Yêu cầu báo giá đã thay đổi', nguyHiem: false, note: e.message + '\nĐã tải bản mới nhất.' + more })
    } catch (e2) {
      if (!isAbort(e2) && alive.current) qsAlert({ title: 'Yêu cầu báo giá đã thay đổi', note: e.message + '\nChưa tải được bản mới: ' + e2.message })
    }
  }

  const back = (
    <button type="button" className="qs-pd-back" onClick={onBack} title="Quay lại danh sách yêu cầu báo giá"><Icon name="arrowLeft" size={15} /><span className="lb">Quay lại</span></button>
  )
  if (!ready) {
    return (
      <div className="qs-pd bgn-detail">
        <header className="qs-pd-band">{back}<div className="qs-pd-bt"><div className="nm"><h1>Báo giá</h1></div></div></header>
        {!err ? <StatusView kind="loading" />
          : err.status === 404 ? <StatusView kind="empty" icon="search" title="Không tìm thấy yêu cầu báo giá" message="Yêu cầu có thể đã được bên gửi xoá." />
            : <StatusView kind="error" message={err.message} onRetry={() => setSeq(n => n + 1)} />}
      </div>
    )
  }

  const sum = totals(d, form)
  const [label, tone] = statusOf(d)
  const invalid = sum.bad ? sum.bad + ' đơn giá chưa đúng' : sum.vatErr
  const missing = d.items.length - sum.priced
  const set = (k, v) => setForm(f => ({ ...f, [k]: v }))
  const setIn = k => (itemId, v) => setForm(f => ({ ...f, [k]: { ...f[k], [itemId]: v } }))

  const saveDraft = () => run('draft', () => true, () => saveQuote(id, bodyOf(d, form, false)), 'Đã lưu nháp, bên gửi chưa thấy giá')
  const send = () => run('send', () => qsConfirm({
    title: d.status === 'quoted' ? 'Gửi lại báo giá?' : 'Gửi báo giá?', ok: 'Gửi báo giá',
    note: 'Gửi cho ' + (d.senderCompany || 'bên yêu cầu') + ', tổng ' + money(sum.total) + ' đ' + (sum.vatVnd ? ' (gồm VAT)' : '') + '.'
      + (missing ? '\nCòn ' + missing + ' dòng chưa có giá, bên gửi sẽ thấy các dòng này không được báo giá.' : ''),
  }), () => saveQuote(id, bodyOf(d, form, true)), 'Đã gửi báo giá')

  const note = d.status === 'chosen' ? ['ok', 'check', 'Báo giá của bạn đã được chọn. Nội dung báo giá không sửa được nữa.']
    : d.status === 'rejected' ? ['no', 'x', (d.closedBy === 'supplier' ? 'Bạn đã từ chối yêu cầu này.' : 'Bên gửi đã đóng yêu cầu này.') + (d.closeReason ? ' Lý do: ' + d.closeReason : '')]
      : !canEdit ? ['', 'lock', 'Tài khoản của bạn chỉ được xem. Nhờ quản trị công ty cấp quyền Sửa để báo giá.']
        : d.late && d.status === 'sent' ? ['wait', 'clock', 'Đã quá hạn báo giá ' + fmtDate(d.deadline) + '. Bạn vẫn gửi được, bên gửi sẽ thấy báo giá trễ hạn.'] : null

  const setPrices = map => setForm(f => ({ ...f, prices: { ...f.prices, ...map } }))
  const noteEl = (
    <>
      {note && <div className={'bgn-note ' + note[0]} role="status"><Icon name={note[1]} size={15} /><span>{note[2]}</span></div>}
      {d.message && <div className="bgn-note bgn-msg"><Icon name="fileText" size={15} /><span><b>Lời nhắn{d.senderName ? ' từ ' + d.senderName : ''}:</b> {d.message}</span></div>}
    </>
  )
  const acts = !ro && (
    <div className="bgn-acts">
      {d.status === 'sent' && <button type="button" className="qsc-btn" disabled={!!busy || !dirty || !!invalid} onClick={saveDraft}>{busy === 'draft' ? 'Đang lưu…' : 'Lưu nháp'}</button>}
      <button type="button" className="qsc-btn blue" title={invalid || (sum.priced ? undefined : 'Nhập ít nhất 1 đơn giá để gửi')} disabled={!!busy || !!invalid || !sum.priced || (d.status === 'quoted' && !dirty)} onClick={send}><Icon name="send" size={14} />
        {busy === 'send' ? 'Đang gửi…' : d.status === 'quoted' ? 'Gửi lại báo giá' : 'Gửi báo giá'}</button>
    </div>
  )
  const terms = (
    <div className="bgn-foot">
      <div className="qs-pi-grid bgn-terms">
        <Field label="VAT (%)" err={sum.vatErr}><input value={form.vat} readOnly={ro} inputMode="decimal" placeholder={ro ? '' : 'VD: 8'} aria-invalid={!!sum.vatErr} onChange={e => set('vat', e.target.value)} /></Field>
        <Field label="Thời gian giao hàng"><input value={form.deliveryNote} readOnly={ro} maxLength={500} placeholder={ro ? '' : 'VD: 15 ngày từ khi đặt cọc'} onChange={e => set('deliveryNote', e.target.value)} /></Field>
        {ro ? <Field label="Báo giá có hiệu lực đến"><input value={form.validUntil ? fmtDate(form.validUntil) : ''} readOnly /></Field>
          : <div className="qs-field"><span>Báo giá có hiệu lực đến</span><DatePicker value={form.validUntil} onChange={v => set('validUntil', v || '')} clearable ariaLabel="Báo giá có hiệu lực đến" /></div>}
        <Field label="Ghi chú chung" wide><textarea value={form.note} readOnly={ro} maxLength={2000} placeholder={ro ? '' : 'Điều kiện thanh toán, bảo hành, sản phẩm thay thế'} onChange={e => set('note', e.target.value)} /></Field>
      </div>
      <div className="bgn-side">
        <dl className="bgn-sum">
          <div><dt>Cộng tiền hàng</dt><dd>{money(sum.subtotal)} đ</dd></div>
          <div><dt>VAT</dt><dd>{money(sum.vatVnd)} đ</dd></div>
          <div className="all"><dt>Tổng cộng</dt><dd>{money(sum.total)} đ</dd></div>
        </dl>
        {acts}
      </div>
    </div>
  )
  return (
    <QuoteSheet d={d} form={form} sum={sum} ro={ro} busy={busy} dirty={dirty} label={label} tone={tone} missing={missing} canExport={canExport}
      setPrice={setIn('prices')} setNote={setIn('notes')} setPrices={setPrices} onPick={onPick} back={back} terms={terms} note={noteEl} />
  )
}
