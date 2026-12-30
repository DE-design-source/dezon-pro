import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../ui/Icon'
import StatusView from '../ui/StatusView'
import { qsAlert, qsConfirm, qsToast } from '../ui/dialogs'
import { isAbort } from '../api/http'
import { fmtDate, money } from '../lib/format'
import { getQuote, markViewed, saveQuote } from '../api/quotes'
import { isOpen } from './quoteModel'
import { bodyOf, formOf, groupsOf, isDirty, mergeForm, orderRows, rowOrder, savedKeys, totals } from './takeoff/quoteForm'
import { useQuoteForm } from './takeoff/useQuoteForm'
import { useGridView } from './takeoff/GridView'
import QuoteSheet from './QuoteSheet'

/* Câu nêu các ô còn sai; '' = gửi / lưu được */
const wrongOf = s => [[s.badPrice, 'đơn giá'], [s.badQty, 'số lượng'], [s.noName, 'tên sản phẩm']].filter(x => x[0]).map(x => x[0] + ' ' + x[1] + ' chưa đúng')
  .concat(s.tooLong ? s.tooLong + ' dòng có ô quá dài' : [], s.vatErr || []).join(', ')

/* 1 yêu cầu báo giá đang mở: nạp dữ liệu, giữ biểu mẫu đang nhập, lưu / gửi; QuoteSheet vẽ bảng.
   Props: id, canEdit (quyền Sửa), canExport (Tải Excel), track (ghi nhận đã xem), onDirty(bool), onBack(), onPick(id) */
export default function QuoteDetail({ id, canEdit, canExport, track, onDirty, onBack, onPick }) {
  const [d, setD] = useState(null)
  const [err, setErr] = useState(null)
  const [seq, setSeq] = useState(0)
  const [busy, setBusy] = useState('')
  const lock = useRef(false)   // chặn bấm hai lần và mọi sửa đổi từ lúc mở hộp hỏi tới khi máy chủ trả lời
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  const q = useQuoteForm(lock)
  const { form, sheet } = q
  const grid = useGridView(id), [view, setView] = grid
  const [moved, setMoved] = useState(null)   // dòng vừa lưu: {key tạm: key mới}

  /* Nhóm vừa thêm mà chưa có dòng nào thì giữ lại qua lần lưu */
  const apply = (r, order) => {
    const old = q.now(), f = formOf(r)
    const has = new Set(old ? groupsOf(f.rows, old.groups).filter(g => g.rows.length).map(g => g.name) : [])
    setD(r); q.load({ ...orderRows(f, order), groups: old ? old.groups.filter(n => !has.has(n)) : [] })
  }
  useEffect(() => {
    const ac = new AbortController()
    setErr(null)
    getQuote(id, ac.signal).then(r => {
      if (ac.signal.aborted) return
      apply(r, view.rows)
      // chưa ghi nhận được lần xem thì lần mở sau ghi lại, không chặn việc báo giá
      if (track && !r.viewedAt) markViewed(id).then(v => { if (!ac.signal.aborted && v) setD(x => ({ ...x, viewedAt: v.viewedAt })) }, () => {})
    }, e => { if (!isAbort(e)) setErr(e) })
    return () => ac.abort()
  }, [id, seq])   // eslint-disable-line react-hooks/exhaustive-deps

  const ready = !!d && !!form
  /* Nhớ thứ tự dòng người dùng kéo / chèn trên máy này: máy chủ không lưu thứ tự */
  const order = useMemo(() => (ready ? rowOrder(d, form) : view.rows), [ready, d, form])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { if (order.join() !== view.rows.join()) setView(v => ({ ...v, rows: order })) }, [order])   // eslint-disable-line react-hooks/exhaustive-deps
  const ro = !ready || !canEdit || !isOpen(d)
  const dirty = useMemo(() => !ro && isDirty(d, form), [ro, d, form])
  useEffect(() => { onDirty(dirty) }, [dirty])   // eslint-disable-line react-hooks/exhaustive-deps
  const sum = useMemo(() => (ready ? totals(sheet.rows, form.vat) : null), [ready, sheet, form])

  async function run(name, ask, submit, done) {
    if (lock.current) return
    lock.current = true
    try {
      if (!(await ask()) || !alive.current) return
      setBusy(name)
      const sent = q.now(), r = await saveQuote(id, bodyOf(d, sent, submit))
      if (!alive.current) return
      const to = savedKeys(d, sent, r)
      if (Object.keys(to).length) {
        setView(v => ({ ...v, fmt: Object.fromEntries(Object.entries(v.fmt).map(([k, x]) => [to[k] || k, x])) }))
        setMoved(to)
      }
      apply(r, rowOrder(d, sent).map(k => to[k] || k))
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
  /* Bản trên máy chủ đã đổi: nạp bản mới; còn báo giá được thì chỉ giữ phần người dùng vừa sửa để họ kiểm tra rồi gửi lại */
  async function conflict(e) {
    try {
      const r = await getQuote(id)
      if (!alive.current) return
      let more = ''
      if (isOpen(r)) {
        const { form: f, clash } = mergeForm(d, q.now(), r)
        setD(r); q.load(orderRows(f, view.rows))
        more = ' Phần bạn vừa sửa được giữ, phần còn lại theo bản mới. Kiểm tra lại rồi lưu hoặc gửi lại.'
        if (clash.length) {
          more += '\nNgười khác cũng vừa sửa: ' + clash.slice(0, 5).join(', ') + (clash.length > 5 ? ' và ' + (clash.length - 5) + ' ô khác' : '')
            + '. Đang giữ nội dung của bạn, lưu sẽ thay bản của họ.'
        }
      } else apply(r, view.rows)
      qsAlert({ title: 'Yêu cầu báo giá đã thay đổi', nguyHiem: false, note: e.message + '\nĐã tải bản mới nhất.' + more })
    } catch (e2) {
      if (!isAbort(e2) && alive.current) qsAlert({ title: 'Yêu cầu báo giá đã thay đổi', note: e.message + '\nChưa tải được bản mới: ' + e2.message })
    }
  }

  if (!ready) {
    return (
      <div className="qs-pd bgn-detail">
        <header className="qs-pd-band">
          <button type="button" className="qs-pd-back" onClick={onBack} title="Quay lại danh sách yêu cầu báo giá"><Icon name="arrowLeft" size={15} /><span className="lb">Quay lại</span></button>
          <div className="qs-pd-bt"><div className="nm"><h1>Báo giá</h1></div></div>
        </header>
        {!err ? <StatusView kind="loading" />
          : err.status === 404 ? <StatusView kind="empty" icon="search" title="Không tìm thấy yêu cầu báo giá" message="Yêu cầu có thể đã được bên gửi xoá." />
            : <StatusView kind="error" message={err.message} onRetry={() => setSeq(n => n + 1)} />}
      </div>
    )
  }

  const wrong = wrongOf(sum), missing = sum.itemCount - sum.priced
  const saveDraft = () => run('draft', () => true, false, 'Đã lưu nháp, bên gửi chưa thấy giá')
  const send = () => run('send', () => qsConfirm({
    title: d.status === 'quoted' ? 'Gửi lại báo giá?' : 'Gửi báo giá?', ok: 'Gửi báo giá',
    note: ['Gửi cho ' + (d.senderCompany || 'bên yêu cầu') + ', tổng ' + money(sum.total) + ' đ' + (sum.vatVnd ? ' (gồm VAT)' : '') + '.',
      sum.added && 'Bạn thêm ' + sum.added + ' dòng ngoài yêu cầu.',
      sum.changedQty && 'Bạn đổi số lượng ' + sum.changedQty + ' dòng.',
      sum.excluded && sum.excluded + ' dòng đánh dấu không báo giá.',
      missing > 0 && 'Còn ' + missing + ' dòng chưa có giá, bên gửi sẽ thấy các dòng này không được báo giá.'].filter(Boolean).join('\n'),
  }), true, 'Đã gửi báo giá')

  const prefilled = !ro && d.status === 'sent' ? d.items.filter(x => x.sentPrice != null).length : 0
  const notes = [
    d.status === 'chosen' && ['ok', 'check', 'Báo giá của bạn đã được chọn', 'Nội dung báo giá không sửa được nữa.'],
    d.status === 'rejected' && ['no', 'x', d.closedBy === 'supplier' ? 'Bạn đã từ chối yêu cầu này' : 'Bên gửi đã đóng yêu cầu này', d.closeReason ? 'Lý do: ' + d.closeReason : 'Không ghi lý do.'],
    d.message && ['', 'message', 'Lời nhắn' + (d.senderName ? ' từ ' + d.senderName : ''), d.message],
    prefilled > 0 && ['', 'edit', 'Giá điền sẵn', 'Bên gửi đã điền sẵn đơn giá cho ' + prefilled + ' dòng, bạn sửa theo giá của mình rồi gửi.'],
    d.late && d.status === 'sent' && ['wait', 'clock', 'Đã quá hạn báo giá ' + fmtDate(d.deadline), 'Bạn vẫn gửi được, bên gửi sẽ thấy báo giá trễ hạn.'],
  ].filter(Boolean)
  const lockNote = !isOpen(d) ? 'Yêu cầu đã đóng, không sửa được báo giá nữa' : !canEdit ? 'Tài khoản của bạn chỉ được xem. Nhờ quản trị công ty cấp quyền Sửa để báo giá.' : ''

  const acts = !ro && (
    <>
      {d.status === 'sent' && <button type="button" className="bgt-btn draft" title={wrong || 'Lưu lại để làm tiếp, bên gửi chưa thấy'} disabled={!!busy || !dirty || !!wrong} onClick={saveDraft}>{busy === 'draft' ? 'Đang lưu…' : 'Lưu nháp'}</button>}
      <button type="button" className="bgt-btn main" title={wrong || (sum.priced ? undefined : 'Nhập ít nhất 1 đơn giá để gửi')} disabled={!!busy || !!wrong || !sum.priced || (d.status === 'quoted' && !dirty)} onClick={send}><Icon name="send" size={14} />
        {busy === 'send' ? 'Đang gửi…' : d.status === 'quoted' ? 'Gửi lại báo giá' : 'Gửi báo giá'}</button>
    </>
  )
  return <QuoteSheet d={d} q={q} sum={sum} grid={grid} ro={ro} busy={!!busy} moved={moved} wrong={ro ? '' : wrong} lockNote={lockNote} notes={notes} acts={acts} canExport={canExport} onPick={onPick} onBack={onBack} />
}
