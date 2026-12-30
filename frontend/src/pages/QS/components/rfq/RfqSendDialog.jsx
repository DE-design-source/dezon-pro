import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import Icon from '../../../../components/ui/Icon'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { fmtDate } from '../../lib/format.js'
import { useQsStore } from '../../state/store'
import { MrootPortal } from '../common/Mroot'
import StatusView from '../common/StatusView'
import RfqPickStep, { noQty } from './RfqPickStep'
import RfqSupplierCol from './RfqSupplierCol'
import { COLS_MAX, baseByRight, catalogOf, fullCols, headsOf, isSpec, priceOf, valuesOf } from './rfqCols'
import { LINES_MAX, MSG_MAX, SUPS_MAX, errMsg, groupByCode, todayIso } from './rfqModel'
import { namesByLine, setSplit, splitGroups } from './rfqSplit'
import { useDlgClose } from './useDlgClose'

/* Hộp gửi yêu cầu báo giá cho cả dự án: 2 bước (chia dòng cho từng nhà cung cấp -> lời nhắn và hạn). Chỉ tạo yêu cầu khi bấm Gửi;
   mỗi nhà cung cấp nhận một yêu cầu riêng với các dòng của mình, không thấy nhau; một dòng gửi được cho nhiều nhà cung cấp. Máy chủ đọc lại dòng và chỉ trả cho nhà cung cấp các cột đã chọn.
   Props: project, rows (yêu cầu đã có, để nhắc nhà cung cấp đã gửi), onClose(), onSent(list), onUnsure() (mất kết nối giữa chừng: tải lại bảng) */
const STEPS = ['Chia dòng cho nhà cung cấp', 'Lời nhắn và hạn']
const canSend = l => !noQty(l)

export default function RfqSendDialog({ project, rows, onClose, onSent, onUnsure }) {
  const uid = useId()
  const [step, setStep] = useState(0)
  const [lines, setLines] = useState(null)
  const [linesErr, setLinesErr] = useState('')
  const [sups, setSups] = useState(null)
  const [supsErr, setSupsErr] = useState('')
  const [tryL, setTryL] = useState(0)
  const [tryS, setTryS] = useState(0)
  const [split, setSplitAll] = useState({})   // dòng của từng nhà cung cấp (rfqSplit.js)
  const [active, setActive] = useState(null)   // nhà cung cấp đang chia dòng
  const [view, setView] = useState({ q: '', cat: null, sub: '', free: false })   // bước 1 đang xem: từ khoá, hạng mục (mã, '' = chưa có hạng mục, null = hạng mục đầu), sub (trống = mọi sub), free = chỉ dòng chưa chia cho ai
  const [catalog, setCatalog] = useState(null)   // null = chưa có danh mục cột; tải lỗi thì tạm dùng cột cơ bản theo quyền ở client
  const [colsErr, setColsErr] = useState('')
  const [tryC, setTryC] = useState(0)
  const [chon, setChon] = useState(null)   // {keys, du} người gửi tự đổi cột; null = bật sẵn đủ cột. du = đã có danh mục cột lúc đổi
  const [prices, setPrices] = useState([])   // loại giá được gửi kèm (máy chủ trả theo quyền)
  const [price, setPrice] = useState('')   // '' = không gửi giá
  const products = useQsStore(s => s.products)
  const [colsOpen, setColsOpen] = useState(false)
  const [sq, setSq] = useState('')
  const [message, setMessage] = useState('')
  const [msgs, setMsgs] = useState({})   // lời nhắn riêng {mã nhà cung cấp: chữ}, trống = dùng lời nhắn chung
  const [deadline, setDeadline] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const sending = useRef(false)
  const recent = useRef([])
  const live = useRef(true)
  const ten = project.ten || project.maDA
  useEffect(() => { live.current = true; return () => { live.current = false } }, [])

  useEffect(() => {
    const ac = new AbortController()
    setLinesErr('')
    api.getLines(project.maDA, ac.signal).then(r => { if (!ac.signal.aborted) setLines((r || []).filter(l => l && l.lineId)) },
      e => { if (!isAbort(e) && !ac.signal.aborted) setLinesErr(errMsg(e)) })
    return () => ac.abort()
  }, [project.maDA, tryL])
  useEffect(() => {
    const ac = new AbortController()
    setSupsErr('')
    api.listQuoteSuppliers(ac.signal).then(r => { if (!ac.signal.aborted) setSups((r && r.suppliers) || []) },
      e => { if (!isAbort(e) && !ac.signal.aborted) setSupsErr(errMsg(e)) })
    return () => ac.abort()
  }, [tryS])
  useEffect(() => {
    const ac = new AbortController()
    setColsErr('')
    api.listQuoteColumns(ac.signal).then(r => { if (!ac.signal.aborted) { setCatalog(catalogOf(r && r.columns)); setPrices((r && r.prices) || []) } },
      e => { if (!isAbort(e) && !ac.signal.aborted) setColsErr(errMsg(e)) })
    return () => ac.abort()
  }, [tryC])
  const avail = useMemo(() => catalog || baseByRight(), [catalog])
  const colsWait = !catalog && !colsErr
  const values = useMemo(() => valuesOf(lines || [], avail, products), [lines, avail, products])
  /* Đổi cột lúc chưa tải được danh mục: tải được rồi thì thêm các cột thông số bật sẵn */
  const keys = useMemo(() => {
    const full = fullCols(lines || [], avail, values)
    return !chon ? full : chon.du ? chon.keys : chon.keys.concat(full.filter(isSpec))
  }, [chon, lines, avail, values])
  /* Cột thật sự gửi, theo thứ tự danh mục */
  const cols = useMemo(() => avail.filter(c => keys.indexOf(c.key) >= 0).slice(0, COLS_MAX), [avail, keys])
  const putKeys = ks => setChon({ keys: ks, du: !!catalog })

  const target = (sups || []).find(s => s.id === active) || null
  const tid = target ? target.id : null
  const isOn = l => tid != null && !!split[tid] && !!split[tid][l.lineId] && canSend(l)
  const groups = useMemo(() => splitGroups(split, sups, lines, canSend), [split, sups, lines])
  const who = useMemo(() => namesByLine(groups), [groups])
  const counts = useMemo(() => Object.fromEntries(groups.map(g => [g.sup.id, g.lines.length])), [groups])
  const nLines = Object.keys(who).length
  const nFree = (lines || []).filter(l => canSend(l) && !who[l.lineId]).length
  const nNoQty = (lines || []).filter(noQty).length
  const daGui = useMemo(() => {
    const m = {}
    rows.forEach(r => { if (r.projectCode === project.maDA) m[r.supplierId] = (m[r.supplierId] || 0) + 1 })
    return m
  }, [rows, project.maDA])
  const setOn = useCallback((list, on) => {
    if (tid == null) return
    setErr('')
    setSplitAll(o => setSplit(o, tid, (on ? list.filter(canSend) : list).map(l => l.lineId), on))
  }, [tid])
  const clearSup = id => { setErr(''); setSplitAll(o => setSplit(o, id, Object.keys(o[id] || {}), false)) }
  const copyFrom = id => { const g = groups.find(x => x.sup.id === id); if (g) setOn(g.lines, true) }

  const giaTen = (prices.find(p => p.key === price) || {}).label || ''
  const nNoGia = price ? (lines || []).filter(l => who[l.lineId] && priceOf(l, price) == null).length : 0

  const close = useDlgClose({
    busy, onClose, dirty: () => !!Object.keys(split).length || !!chon || !!price || !!message.trim() || Object.values(msgs).some(t => t.trim()) || !!deadline,
    title: 'Bỏ yêu cầu đang soạn?', note: 'Chưa gửi cho nhà cung cấp nào. Phần vừa chọn sẽ mất.',
  })

  const need = i => {
    if (i > 0) return deadline && deadline < todayIso() ? 'Hạn trả lời đã qua' : ''
    if (linesErr) return 'Chưa tải được dòng bóc tách, bấm Thử lại'
    if (supsErr) return 'Chưa tải được nhà cung cấp, bấm Thử lại'
    if (!lines) return 'Đang tải dòng bóc tách'
    if (!sups) return 'Đang tải nhà cung cấp'
    if (!groups.length) return 'Chọn nhà cung cấp rồi chọn ít nhất 1 dòng cho họ'
    if (groups.length > SUPS_MAX) return 'Mỗi lần gửi tối đa ' + SUPS_MAX + ' nhà cung cấp'
    if (nLines > LINES_MAX) return 'Mỗi lần gửi tối đa ' + LINES_MAX + ' dòng, bỏ bớt rồi gửi thành nhiều lần'
    return colsWait ? 'Đang tải danh sách cột' : ''
  }
  const go = i => {
    setColsOpen(false)
    for (let k = 0; k < i; k++) if (need(k)) { setErr(need(k)); setStep(k); return }
    setErr(''); setStep(i)
  }
  async function send() {
    if (sending.current) return
    for (let k = 0; k < STEPS.length; k++) if (need(k)) { setErr(need(k)); setStep(k); return }
    sending.current = true
    setBusy(true); setErr('')
    try {
      const r = await api.sendQuoteRequests({ projectCode: project.maDA, groups: groups.map(g => {
        const own = (msgs[g.sup.id] || '').trim()
        return { supplierId: g.sup.id, lineIds: g.lines.map(l => l.lineId), ...(own ? { message: own } : {}) }
      }), message: message.trim(), deadline: deadline || null, columns: cols.map(c => c.key), ...(price ? { priceKind: price } : {}) })
      onSent((r && r.requests) || [])
    } catch (e) {
      sending.current = false
      if (!live.current || isAbort(e)) return
      setBusy(false)
      if (e && e.name === 'QsUnreachableError') {
        setErr('Mất kết nối khi đang gửi nên chưa rõ yêu cầu đã tới máy chủ chưa. Kiểm tra cột Đã gửi trước khi gửi lại.')
        onUnsure()
      } else if (e && e.status === 400) {   // dòng vừa bị xoá, nhà cung cấp vừa ngừng: tải lại, phần chia và lời nhắn giữ nguyên
        setTryL(n => n + 1); setTryS(n => n + 1)
        setErr('Chưa gửi được: ' + errMsg(e) + '. Đang tải lại danh sách, xem lại phần chia dòng rồi gửi lại.')
      } else setErr('Chưa gửi được: ' + errMsg(e))
    }
  }

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target !== e.currentTarget) return; if (colsOpen) setColsOpen(false); else close() }}>
        <div className="qsc-dlg qsrq-dlg send" role="dialog" aria-modal="true" aria-labelledby={uid + 'h'}>
          <div className="qsrq-dh">
            <span className="ic"><Icon name="send" size={16} /></span>
            <div><h3 id={uid + 'h'}>Gửi yêu cầu báo giá</h3><small>{ten} · {project.maDA}</small></div>
            <button type="button" className="qsc-x" title="Đóng hộp gửi yêu cầu" aria-label="Đóng hộp gửi yêu cầu" disabled={busy} onClick={close}>✕</button>
          </div>
          <div className="qsrq-db">
            <nav className="qsrq-steps" aria-label="Các bước gửi">
              {STEPS.map((s, i) => (
                <button type="button" key={s} className={step === i ? 'on' : ''} aria-current={step === i ? 'step' : undefined} disabled={busy} onClick={() => go(i)}>
                  <i>{i < step && !need(i) ? <Icon name="check" size={14} /> : i + 1}</i>
                  <span><b>{s}</b><small>{i === 0 ? (lines ? groups.length + ' nhà cung cấp · ' + nLines + ' / ' + lines.length + ' dòng' : linesErr ? 'Chưa tải được dòng' : 'Đang tải…') : deadline ? 'Hạn ' + fmtDate(deadline) : 'Không đặt hạn'}</small></span>
                </button>
              ))}
            </nav>
            <div className="qsrq-pane">
              {step === 0 && (
                <div className="qsrq-split">
                  {supsErr || !sups || !sups.length ? (
                    <div className="qsrq-scol st">
                      {supsErr ? <StatusView kind="error" title="Không tải được danh sách nhà cung cấp" message={supsErr} onRetry={() => setTryS(n => n + 1)} />
                        : !sups ? <StatusView kind="loading" message="Đang tải nhà cung cấp…" />
                          : <StatusView kind="empty" icon="building" title="Chưa có nhà cung cấp nào nhận được yêu cầu" message="Nhà cung cấp cần có tài khoản đang hoạt động trên hệ thống. Liên hệ quản trị Dezon Pro để tạo tài khoản nhà cung cấp." />}
                    </div>
                  ) : <RfqSupplierCol sups={sups} split={split} counts={counts} active={tid} onActive={id => { setErr(''); setActive(id) }} onClear={clearSup}
                    daGui={daGui} q={sq} setQ={setSq} onCopy={copyFrom} recent={recent} busy={busy} />}
                  <div className="qsrq-sright">
                    {linesErr ? <StatusView kind="error" title="Không tải được dòng bóc tách" message={linesErr} onRetry={() => setTryL(n => n + 1)} />
                      : !lines ? <StatusView kind="loading" message="Đang tải dòng bóc tách…" />
                        : !lines.length ? <StatusView kind="empty" title="Dự án chưa có dòng bóc tách bạn được xem" message="Thêm sản phẩm ở tab Bóc tách rồi gửi yêu cầu." />
                          : colsWait && !tryC ? <StatusView kind="loading" message="Đang tải danh sách cột…" />
                            : <RfqPickStep lines={lines} isOn={isOn} setOn={setOn} view={view} setView={p => setView(v => ({ ...v, ...p }))} target={target} who={who}
                              catalog={avail} values={values} cols={cols} setKeys={putKeys} colsState={colsErr || (colsWait ? 'loading' : '')} onRetryCols={() => setTryC(n => n + 1)}
                              colsOpen={colsOpen} setColsOpen={setColsOpen} prices={prices} price={price} setPrice={v => { setErr(''); setPrice(v) }} />}
                  </div>
                </div>
              )}
              {step === 1 && (
                <div className="qsrq-form">
                  <div className="f"><span>Hạn trả lời</span><DatePicker className="qsrq-dp" value={deadline} min={todayIso()} clearable placeholder="Không đặt hạn" ariaLabel="Hạn trả lời" onChange={v => { setErr(''); setDeadline(v || '') }} />
                    <small>Quá hạn nhà cung cấp vẫn gửi được báo giá, thẻ hiện nhãn Trễ hạn.</small></div>
                  <div className="f"><label htmlFor={uid + 'm'}>Lời nhắn chung</label>
                    <textarea id={uid + 'm'} rows={2} maxLength={MSG_MAX} value={message} disabled={busy} placeholder="VD: Báo giá giao tại công trình, ghi rõ thời gian đặt hàng." onChange={e => setMessage(e.target.value)} />
                    <small>Gửi cho mọi nhà cung cấp không có lời nhắn riêng ở dưới.</small></div>
                  <div className="qsrq-sum">
                    <b>Sẽ gửi {nLines} dòng cho {groups.length} nhà cung cấp</b>
                    <small>Lời nhắn riêng thay cho lời nhắn chung. Mỗi nhà cung cấp chỉ thấy lời nhắn gửi cho mình.</small>
                    <ul className="qsrq-sg">
                      {groups.map(g => (
                        <li key={g.sup.id}>
                          <div className="who"><b>{g.sup.name}</b><span className="n">{g.lines.length} dòng</span>
                            <small>{groupByCode(g.lines, 'nhom').map(x => x.name + ' (' + x.list.length + ')').join(', ')}</small></div>
                          <textarea rows={2} maxLength={MSG_MAX} value={msgs[g.sup.id] || ''} disabled={busy} aria-label={'Lời nhắn riêng cho ' + g.sup.name}
                            placeholder={message.trim() ? 'Dùng lời nhắn chung' : 'Lời nhắn riêng, không bắt buộc'} onChange={e => { const t = e.target.value; setMsgs(o => ({ ...o, [g.sup.id]: t })) }} />
                        </li>
                      ))}
                    </ul>
                    {nFree > 0 && <p className="qsrq-left">Còn {nFree} dòng chưa gửi cho ai</p>}
                    {nNoQty > 0 && <small>{nNoQty} dòng chưa có số lượng nên không gửi được</small>}
                    <small>Mỗi nhà cung cấp chỉ thấy các dòng của mình, gồm {cols.length + (price ? 4 : 2)} cột: {headsOf(cols).map(c => c.label).concat(price ? ['Đơn giá', 'Thành tiền'] : []).join(', ')}</small>
                    {price && <p className="qsrq-left">Gửi kèm {giaTen}: nhà cung cấp thấy đơn giá điền sẵn và sửa được{nNoGia > 0 ? '. ' + nNoGia + ' dòng chưa có giá sẽ để trống' : ''}</p>}
                  </div>
                </div>
              )}
            </div>
          </div>
          <div className="qsrq-df">
            {err ? <span className="err" role="alert">{err}</span>
              : <span className="nt">Nhà cung cấp chỉ thấy tên dự án, lời nhắn và các cột đã chọn của những dòng được gửi. {price ? 'Đơn giá gửi kèm là ' + giaTen + ', không ghi tên loại giá. Chiết khấu, khách hàng' : 'Giá, chiết khấu, khách hàng'} và nhà cung cấp khác không được gửi đi.</span>}
            <button type="button" className="qsc-btn" disabled={busy} onClick={step ? () => go(step - 1) : close}>{step ? 'Quay lại' : 'Huỷ'}</button>
            {step < STEPS.length - 1
              ? <button type="button" className="qsc-btn blue" onClick={() => go(step + 1)}>Tiếp tục<Icon name="arrowRight" size={14} /></button>
              : <button type="button" className="qsc-btn blue" disabled={busy} onClick={send}><Icon name="send" size={14} />{busy ? 'Đang gửi…' : 'Gửi cho ' + groups.length + ' nhà cung cấp'}</button>}
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
