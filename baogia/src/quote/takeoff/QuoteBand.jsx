import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../ui/Icon'
import SearchSelect from '../../ui/SearchSelect'
import { useFitLevel } from '../../ui/useFitLevel'
import { isAbort } from '../../api/http'
import { listQuotes } from '../../api/quotes'
import { fmtDate, money } from '../../lib/format'
import { statusOf } from '../quoteModel'
import { markNotesRead, notesRead } from '../useSheetPrefs'
import ToolIcon from './ToolIcon'
import NodePop from './NodePop'
import { nodeList, titleOf } from './nodeModel'
import { ColsPop, NotesPop } from './BandPops'
import QuoteTerms from './QuoteTerms'

const pad2 = n => String(n).padStart(2, '0')

/* Ô chuyển nhanh sang yêu cầu khác. Danh sách lỗi thì vẫn hiện yêu cầu đang mở, kèm nút tải lại */
function QuotePicker({ d, small, onPick }) {
  const [rows, setRows] = useState([])
  const [err, setErr] = useState('')
  const [seq, setSeq] = useState(0)
  useEffect(() => {
    const ac = new AbortController()
    setErr('')
    listQuotes(ac.signal).then(
      r => { if (!ac.signal.aborted) setRows((r && r.requests) || []) },
      e => { if (!isAbort(e)) setErr(e.message) })
    return () => ac.abort()
  }, [d.id, d.status, seq])
  const cur = String(d.id)
  const all = rows.some(r => String(r.id) === cur) ? rows : [d, ...rows]
  const note = {}   // ngày gửi + số dòng: phân biệt nhiều yêu cầu của cùng dự án
  all.forEach(r => { note[r.id] = [fmtDate(r.createdAt), (r.itemCount || (r.items || []).length) + ' dòng', statusOf(r)[0]].filter(Boolean).join(' · ') })
  const nameOf = r => [r.projectName, r.senderCompany].filter(Boolean).join(' · ') || 'Yêu cầu báo giá'
  return (
    <>
      <span className="bgt-pick" role="group" aria-label="Chọn yêu cầu báo giá" title={nameOf(d) + '\nĐổi yêu cầu báo giá - gõ tên để tìm'} style={{ '--pc-ss-ch': nameOf(d).length }}>
        <SearchSelect className={'qs-pc-ss' + (small ? ' f' : '')} value={cur} noteOf={v => note[v]} options={all.map(r => [String(r.id), nameOf(r)])} onChange={v => { if (v && v !== cur) onPick(v) }} />
      </span>
      {err && <button type="button" className="bgt-ib warn" title={'Chưa tải được danh sách yêu cầu: ' + err + ' Bấm để tải lại.'} aria-label="Tải lại danh sách yêu cầu" onClick={() => setSeq(n => n + 1)}><Icon name="refresh" size={13} /></button>}
    </>
  )
}

/* Băng navy một hàng của Bảng báo giá, cùng khung và lớp với băng dự án của tab Bóc tách (.qs-pc, project.css); thiếu chỗ thì gọn dần theo data-fit.
   Props: d, form, sum (totals), rows, node + onNode(node) (hạng mục đang xem, '' = tất cả), kinds (nodeModel), onAddNode (thiếu = không thêm được), ro, lockNote (lý do chỉ xem), notes (xem NotesPop), pref + setPref, cols (allCols), isOn(col),
   onToggleCol(col), onResetCols, dense + setDense (kiểu Bảng tính), set(khoá, giá trị), acts (nút Lưu / Gửi), onPick, onBack */
export default function QuoteBand({ d, form, sum, rows, node, kinds, onNode, onAddNode, ro, lockNote, notes, pref, setPref, dense, setDense, cols, isOn, onToggleCol, onResetCols, set, acts, onPick, onBack }) {
  const [pop, setPop] = useState(null)   // {kind, at}
  const band = useRef(null)
  const bell = useRef(null)
  useFitLevel(band, 6, '.qs-pc-mod, .qs-pc-main, .qs-pc-node, .qs-bd-node-lbl, .qs-bd-category b, .qs-bd-seg button, .qs-bd-cols-label', [pref.fold, node])
  const open = kind => e => { const at = e.currentTarget; setPop(p => (p && p.kind === kind ? null : { kind, at })) }
  const close = () => setPop(null)
  const on = kind => !!pop && pop.kind === kind

  /* Lời nhắn chưa đọc: tự mở một lần; mở ra là đã đọc. Dấu chấm giữ tới khi đóng */
  const text = notes.map(n => n[3]).join('\n')
  const [unread, setUnread] = useState(() => !!text && !notesRead(d.id, text))
  useEffect(() => {
    const fresh = !!text && !notesRead(d.id, text)
    setUnread(fresh)
    if (fresh && bell.current) setPop({ kind: 'notes', at: bell.current })
  }, [d.id, text])
  const read = on('notes') && unread
  useEffect(() => { if (read) markNotesRead(d.id, text) }, [read, d.id, text])
  const closeNotes = () => { setUnread(false); close() }

  const [label, tone] = statusOf(d)
  const nodes = useMemo(() => nodeList(rows, node, kinds), [rows, node, kinds])
  const count = rows.length, name = node ? titleOf(node) : 'Tất cả hạng mục', inName = node ? (nodes.find(n => n.code === node) || { count: 0 }).count : count
  const shown = cols.filter(isOn).length
  const late = d.deadline && d.late
  const terms = !!(form.deliveryNote.trim() || form.validUntil || form.note.trim())

  const back = <button type="button" className="bgt-ib" title="Quay lại danh sách yêu cầu báo giá" aria-label="Quay lại" onClick={onBack}><Icon name="arrowLeft" size={15} /></button>
  const status = <span className={'qs-pc-status bgt-st ' + tone}>{label}</span>
  const lock = lockNote && <span className="qs-pc-ro" title={lockNote}><Icon name="lock" size={11} /><span className="t">Chỉ xem</span></span>
  const bellBtn = !!notes.length && (
    <button type="button" ref={bell} className={'bgt-ib' + (on('notes') ? ' on' : '')} title="Lời nhắn và ghi chú" aria-label={'Lời nhắn và ghi chú' + (unread ? ', chưa đọc' : '')} aria-expanded={on('notes')} onClick={open('notes')}>
      <Icon name="message" size={14} />{unread && <i className="dot" />}</button>
  )
  const right = (
    <div className="bgt-acts">
      <button type="button" className={'bgt-btn' + (on('terms') ? ' on' : '') + (sum.vatErr ? ' bad' : '')} title="Điều khoản: VAT, thời gian giao hàng, hiệu lực, ghi chú chung" aria-expanded={on('terms')} onClick={open('terms')}>
        <Icon name="fileText" size={14} /><span className="t">Điều khoản</span>{terms && <i className="dot" />}</button>
      {acts}
    </div>
  )
  const fold = (
    <button type="button" className={pref.fold ? 'qs-bd-bar-toggle' : 'qs-pc-fold'} title={pref.fold ? 'Mở băng thông tin' : 'Thu gọn băng thông tin'} aria-label={pref.fold ? 'Mở băng thông tin' : 'Thu gọn băng thông tin'}
      onClick={() => { close(); setPref({ fold: !pref.fold }) }}><Icon name={pref.fold ? 'chevronDown' : 'chevronUp'} size={14} /></button>
  )
  const pops = (
    <>
      {on('notes') && <NotesPop anchor={pop.at} notes={notes} onClose={closeNotes} />}
      {on('terms') && <QuoteTerms anchor={pop.at} form={form} vatErr={sum.vatErr} ro={ro} set={set} onClose={close} />}
      {on('nodes') && <NodePop anchor={pop.at} nodes={nodes} node={node} total={count} onPick={onNode} onAdd={onAddNode} onClose={close} />}
      {on('cols') && <ColsPop anchor={pop.at} cols={cols} isOn={isOn} onToggle={onToggleCol} onReset={onResetCols} onClose={close} />}
    </>
  )

  if (pref.fold) {
    return (
      <header className="qs-bd-bar qs-pc-folded bgt-band">
        {back}<QuotePicker d={d} small onPick={onPick} />{status}{lock}{bellBtn}
        <span className="sp" />
        <span className="bgt-ft">Tổng (VAT) <b>{money(sum.total)} đ</b></span>
        {right}{fold}{pops}
      </header>
    )
  }
  return (
    <header className="qs-pc bgt-band" ref={band}>
      <div className="qs-pc-main has-node" style={pref.cat ? { '--pc-align': '415px' } : undefined}>
        <div className="qs-pc-top">{back}<QuotePicker d={d} onPick={onPick} />{status}{lock}{bellBtn}</div>
      </div>
      <div className="qs-pc-node">
        <span className="qs-bd-node">
          <span className="qs-pc-mod m-node">
            <span className="qs-bd-node-lbl">
              <button type="button" className="qs-bd-icon-btn" title={pref.cat ? 'Ẩn cột danh mục' : 'Hiện cột danh mục'} aria-label={pref.cat ? 'Ẩn cột danh mục' : 'Hiện cột danh mục'} aria-pressed={pref.cat} onClick={() => setPref({ cat: !pref.cat })}><Icon name="panelLeft" size={17} /></button>
              <span className="qs-bd-h">Hạng mục đã có</span><span className="qs-bd-count">[{pad2(count)}]</span>
            </span>
            <button type="button" className={'qs-bd-category' + (on('nodes') ? ' on' : '')} title={'Chọn hạng mục - đang xem ' + name} aria-expanded={on('nodes')} onClick={open('nodes')}>
              <b>{name}</b><span className="qs-bd-count">[{pad2(inName)}]</span><span className="qs-bd-acc-plus"><Icon name="chevronDown" size={10} stroke={3} /></span>
            </button>
          </span>
          <span className="qs-pc-mod m-view">
            <span className="qs-bd-seg" role="group" aria-label="Kiểu bảng">
              <button type="button" className={dense ? 'on' : ''} aria-pressed={dense} title="Bảng tính: hàng dày, xem được nhiều dòng" onClick={() => setDense(true)}><ToolIcon name="table" size={15} /><span className="qs-bd-seg-t">Bảng tính</span></button>
              <button type="button" className={!dense ? 'on' : ''} aria-pressed={!dense} title="Bảng thường: hàng thoáng, đọc đủ thông tin" onClick={() => setDense(false)}><Icon name="listLines" size={15} /><span className="qs-bd-seg-t">Bảng thường</span></button>
            </span>
            <span className="qs-bd-head-cols"><span className="qs-colmod">
              <button type="button" className={'qs-bd-cols-label' + (on('cols') ? ' on' : '')} title="Ẩn / hiện cột" aria-expanded={on('cols')} onClick={open('cols')}><span className="qs-bd-cols-t">Cột hiển thị</span><span>{shown}/{cols.length}</span><Icon name="chevronDown" size={16} /></button>
            </span></span>
          </span>
        </span>
      </div>
      <div className="qs-pc-mod qs-pc-money">
        <div className="qs-pc-totals"><div className="qs-bd-totals">
          <span className="qs-bd-tg"><span className="qs-bd-tl"><span className="qs-bd-muted">Chưa VAT</span></span><b>{money(sum.subtotal)} đ</b></span>
          <span className={'qs-bd-tg qs-bd-vathm' + (sum.vatErr ? ' bad' : '')} title={sum.vatErr || 'VAT ' + money(sum.vatVnd) + ' đ'}>
            <span className="qs-bd-tl"><span className="qs-bd-muted">VAT</span></span>
            <b>{ro ? form.vat || '0' : <input className="qs-bd-vatin" inputMode="decimal" value={form.vat} placeholder="0" aria-label="VAT (%)" aria-invalid={!!sum.vatErr} onChange={e => set('vat', e.target.value)} onKeyDown={e => { if (e.key === 'Enter') e.currentTarget.blur() }} />}%</b>
          </span>
          <span className="qs-bd-tg"><span className="qs-bd-tl"><span className="qs-bd-total-label">Tổng (VAT)</span></span><b className="qs-bd-total">{money(sum.total)} đ</b></span>
        </div></div>
        <div className="qs-pc-kpi">
          <div className="qs-pc-k" title={sum.excluded ? 'Không tính ' + sum.excluded + ' dòng không báo giá' : undefined}><span className="kv">{sum.priced}/{sum.itemCount}</span><span className="kl">Dòng có giá</span></div>
          <div className={'qs-pc-k' + (late ? ' qs-pc-err' : '')} title={late ? 'Đã quá hạn báo giá, vẫn gửi được' : 'Hạn báo giá'}><span className="kv">{d.deadline ? fmtDate(d.deadline) : '—'}</span><span className="kl">Hạn</span></div>
        </div>
      </div>
      {right}{fold}{pops}
    </header>
  )
}
