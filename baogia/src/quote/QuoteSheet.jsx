import { memo, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../ui/Icon'
import ProductThumb from '../ui/ProductThumb'
import ImgViewer from '../ui/ImgViewer'
import SearchSelect from '../ui/SearchSelect'
import { qsAlert, qsToast } from '../ui/dialogs'
import { downloadPost, imgUrl } from '../api/files'
import { isAbort } from '../api/http'
import { fmtDate, money, ptQty } from '../lib/format'
import { listQuotes } from '../api/quotes'
import { priceText, readPrice, statusOf } from './quoteModel'
import { ROW_FILTERS, cellOf, exportBody, exportName, fillDown, findCols, pasteLines, sheetCols, visibleIds } from './sheetModel'

/* Lớp vị trí (dùng cho cả đầu bảng, ô, dòng tổng): pin dính trái, pinr dính phải khi bảng rộng hơn khung */
const POS = { stt: 'pin c-stt', productName: 'pin c-name', unitPrice: 'pinr c-price', amount: 'pinr c-amount' }
const CENTER = { stt: ' ct', image: ' ct' }
const TD = { stt: ' mut', unit: ' unit', quantity: ' qty', amount: ' b' }
const clsOf = c => (POS[c.key] || '') + (CENTER[c.key] || (c.num ? ' num' : ''))
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')

/* Khung bảng có scroll-padding nên ô được chọn không nằm dưới đầu bảng, dòng tổng, cột dính */
function focusPrice(n) {
  n.focus({ preventScroll: true })
  n.select()
  n.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}

/* Enter ở ô đơn giá: xuống ô đơn giá của dòng dưới */
function nextPrice(e) {
  if (e.key !== 'Enter') return
  e.preventDefault()
  const all = [...e.currentTarget.closest('table').querySelectorAll('input.price')]
  const n = all[all.indexOf(e.currentTarget) + 1]
  if (!n) { e.currentTarget.blur(); return }
  focusPrice(n)
}

/* Ô đơn giá trống đầu tiên đang hiện; đã đủ giá thì ô đầu tiên */
function firstPrice(card) {
  const all = [...card.querySelectorAll('input.price')]
  const n = all.find(x => !x.value.trim()) || all[0]
  if (n) focusPrice(n)
}

/* 1 dòng của bảng. memo: bảng nhiều cột, gõ 1 ô chỉ vẽ lại dòng đó. acts: ref tới các hàm mới nhất của QuoteSheet.
   Props: x (dòng hàng), stt, cols, raw (đơn giá đang nhập), itemNote, amount, ro, acts */
const Row = memo(function Row({ x, stt, cols, raw, itemNote, amount, ro, acts }) {
  const src = img1(x.image), p = readPrice(raw), name = x.productName || 'dòng ' + stt
  const text = v => (v ? <span className="clip" title={v}>{v}</span> : '—')
  const own = {
    stt,
    image: <ProductThumb product={{ ten: x.productName }} size={44} src={src} onClick={src ? () => acts.current.setView(src) : undefined} />,
    quantity: ptQty(x.quantity),
    unitPrice: ro ? (p.v == null ? '—' : money(p.v)) : (
      <>
        <input className={'bgn-in price' + (p.err ? ' bad' : '')} inputMode="decimal" value={raw} placeholder="Nhập giá" aria-label={'Đơn giá ' + name}
          aria-invalid={!!p.err} onChange={e => acts.current.setPrice(x.id, e.target.value)} onKeyDown={nextPrice} onPaste={e => acts.current.paste(e, x.id)}
          onBlur={() => { if (!p.err && priceText(p.v) !== raw) acts.current.setPrice(x.id, priceText(p.v)) }} />
        {p.err && <small className="err">{p.err}</small>}
      </>
    ),
    amount: amount == null ? '—' : money(amount),
    note: ro ? text(itemNote) : (
      <input className="bgn-in" value={itemNote} maxLength={500} placeholder="Ghi chú" aria-label={'Ghi chú ' + name} onChange={e => acts.current.setNote(x.id, e.target.value)} />
    ),
  }
  return <tr>{cols.map(c => <td key={c.key} className={clsOf(c) + (TD[c.key] || '')}>{c.key in own ? own[c.key] : text(cellOf(x, c))}</td>)}</tr>
})

/* Ô chuyển nhanh sang yêu cầu khác. Danh sách lỗi thì vẫn hiện yêu cầu đang mở, kèm nút tải lại */
function QuotePicker({ d, onPick }) {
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
  return (
    <div className="bgn-sh-pickbox" role="group" aria-label="Chọn yêu cầu báo giá" title={d.projectName}>
      <SearchSelect className="qs-pc-ss bgn-sh-pick" value={cur} noteOf={v => note[v]}
        options={all.map(r => [String(r.id), [r.projectName, r.senderCompany].filter(Boolean).join(' · ') || 'Yêu cầu báo giá'])}
        onChange={v => { if (v && v !== cur) onPick(v) }} />
      {err && (
        <button type="button" className="bgn-sh-retry" title={'Chưa tải được danh sách yêu cầu: ' + err + ' Bấm để tải lại.'} onClick={() => setSeq(n => n + 1)}>Tải lại danh sách</button>
      )}
    </div>
  )
}

/* Tab "Bảng báo giá": bảng nhập giá cao hết màn hình cho 1 yêu cầu. Dữ liệu và biểu mẫu do QuoteDetail giữ.
   Props: d, form, sum (totals), ro (chỉ xem), busy, dirty, label + tone (statusOf), missing (số dòng chưa có giá), canExport,
   setPrice(id, v), setNote(id, v), setPrices({id: v}), onPick(id), back / terms / note (JSX từ QuoteDetail) */
export default function QuoteSheet({ d, form, sum, ro, busy, dirty, label, tone, missing, canExport, setPrice, setNote, setPrices, onPick, back, terms, note }) {
  const [filter, setFilter] = useState('')
  const [q, setQ] = useState('')
  const [again, setAgain] = useState(0)   // tăng = lọc lại theo giá đang nhập
  const [view, setView] = useState('')
  const [saving, setSaving] = useState(false)
  const dl = useRef(null)
  const card = useRef(null)
  useEffect(() => () => { if (dl.current) dl.current.abort() }, [])

  const cols = useMemo(() => sheetCols(d), [d])
  const finds = useMemo(() => findCols(cols, d.items), [cols, d.items])
  const hint = 'Tìm ' + [...new Set(finds.map(c => c.find))].join(', ')
  const flex = cols.filter(c => !c.px && c.key !== 'productName').length
  const size = { '--sh-fix': cols.reduce((n, c) => n + (c.px || 0), 0), '--sh-flex': flex }

  /* Cố ý không tính lại khi form đổi: đang lọc "Chưa có giá" mà gõ giá thì dòng đó vẫn phải ở yên */
  const ids = useMemo(() => visibleIds(d.items, form, filter, q, finds), [d.items, finds, filter, q, again])   // eslint-disable-line react-hooks/exhaustive-deps
  const byId = useMemo(() => new Map(d.items.map((x, i) => [x.id, [x, i + 1]])), [d.items])
  const counts = { '': d.items.length, missing, priced: sum.priced }
  const pickFilter = k => { setFilter(k); setAgain(n => n + 1) }

  function paste(e, id) {
    const lines = pasteLines(e.clipboardData.getData('text'))
    if (!lines) return
    e.preventDefault()
    const r = fillDown(ids, id, lines)
    if (r.filled) setPrices(r.prices)
    qsToast((r.filled ? 'Đã điền ' + r.filled + ' đơn giá' : 'Không có đơn giá nào để điền')
      + (r.bad ? ', ' + r.bad + ' ô chưa đúng số tiền' : '') + (r.extra ? ', ' + r.extra + ' dòng dư không có chỗ' : ''))
  }

  async function exportXlsx() {
    if (dl.current) return
    const ac = new AbortController()
    dl.current = ac
    setSaving(true)
    try {
      await downloadPost('/export/bang', exportBody(d, form, sum), exportName(d), ac.signal)
    } catch (e) {
      if (!isAbort(e)) qsAlert({ title: 'Chưa tải được Excel', note: e.message })
    } finally {
      dl.current = null
      if (!ac.signal.aborted) setSaving(false)
    }
  }

  const acts = useRef(null)
  acts.current = { setPrice, setNote, paste, setView }

  const none = !d.items.length ? 'Yêu cầu này không có dòng sản phẩm nào.'
    : q.trim() ? 'Không tìm thấy dòng phù hợp.'
      : filter === 'missing' ? 'Mọi dòng đã có giá.' : 'Chưa có dòng nào có giá.'

  return (
    <div className="qs-pd bgn-detail bgn-sheet">
      <header className="qs-pd-band">
        {back}
        <QuotePicker d={d} onPick={onPick} />
        <div className="qs-pd-bt"><div className="nm"><span className={'st' + (tone === 'ok' ? ' ok' : tone === 'wait' ? ' run' : '')}>{label}</span></div></div>
        <div className="qs-pd-kpi">
          <div><span>Dòng đã có giá</span><b>{sum.priced}/{d.items.length}</b></div>
          <div><span>Hạn báo giá</span><b>{d.deadline ? fmtDate(d.deadline) : '—'}</b></div>
          <div><span>Tổng báo giá</span><b>{sum.priced ? money(sum.total) + ' đ' : '—'}</b></div>
        </div>
      </header>

      {note}

      <section className="bgn-sh-card" style={size} ref={card} aria-label="Bảng báo giá">
        <div className="bgn-sh-bar">
          <div className="qs-bd-seg bgn-sh-seg" role="group" aria-label="Lọc dòng theo đơn giá">
            {ROW_FILTERS.map(([k, t]) => (
              <button type="button" key={k} className={filter === k ? 'on' : ''} aria-pressed={filter === k}
                title={k && filter === k ? 'Bấm lại để lọc lại theo giá vừa nhập' : undefined} onClick={() => pickFilter(k)}>{t}<b>{counts[k]}</b></button>
            ))}
          </div>
          <label className="bgn-sh-find">
            <Icon name="search" size={14} />
            <input value={q} size={hint.length} placeholder={hint} title={hint} aria-label="Tìm dòng trong bảng báo giá" onChange={e => setQ(e.target.value)} />
            {q && <button type="button" title="Xoá từ khoá tìm" aria-label="Xoá từ khoá tìm" onClick={() => setQ('')}><Icon name="x" size={12} /></button>}
          </label>
          <div className="bgn-sh-end">
            {!ro && <button type="button" className="qsc-btn bgn-sh-go" disabled={!!busy || !ids.length} onClick={() => firstPrice(card.current)}>Tới ô đơn giá</button>}
            {dirty && <span className="bgn-tag wait">Chưa lưu</span>}
            {canExport && <button type="button" className="qsc-btn" disabled={saving || !d.items.length} onClick={exportXlsx}><Icon name="download" size={14} />{saving ? 'Đang tải…' : 'Tải Excel'}</button>}
          </div>
        </div>

        <fieldset className="bgn-sh-fs" disabled={!!busy}>
          <div className="bgn-frame bgn-sh-frame">
            <table className="bgn-tbl items bgn-sh-tbl">
              <colgroup>
                {cols.map(c => <col key={c.key} className={POS[c.key]} style={c.px ? { width: 'calc(' + c.px + 'px * var(--fs, 1))' } : undefined} />)}
              </colgroup>
              <thead>
                <tr>{cols.map(c => <th key={c.key} className={clsOf(c)}>{c.spec ? <span className="clip" title={c.label}>{c.label}</span> : c.label}</th>)}</tr>
              </thead>
              <tbody>
                {ids.filter(id => byId.has(id)).map(id => (
                  <Row key={id} x={byId.get(id)[0]} stt={byId.get(id)[1]} cols={cols} raw={form.prices[id]} itemNote={form.notes[id]} amount={sum.amount[id]} ro={ro} acts={acts} />
                ))}
                {!ids.length && (
                  <tr className="none"><td colSpan={cols.length}><div>{none}
                    {(filter || q) && <button type="button" className="bgn-link" onClick={() => { setQ(''); pickFilter('') }}>Xem tất cả các dòng</button>}</div></td></tr>
                )}
              </tbody>
              <tfoot>
                <tr>
                  {cols.map(c => (
                    <td key={c.key} className={clsOf(c)}>
                      {c.key === 'productName' && <>Cộng tiền hàng{ids.length < d.items.length && <small>Tính cả các dòng đang ẩn</small>}</>}
                      {c.key === 'amount' && (sum.priced ? money(sum.subtotal) : '—')}
                    </td>
                  ))}
                </tr>
              </tfoot>
            </table>
          </div>
          <div className="bgn-sh-terms">{terms}</div>
        </fieldset>
      </section>
      {view && <ImgViewer src={view} onClose={() => setView('')} />}
    </div>
  )
}
