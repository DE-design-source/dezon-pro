import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import Icon from '../../../../components/ui/Icon'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { fmtDate, qbNorm_ } from '../../lib/format.js'
import { MrootPortal } from '../common/Mroot'
import StatusView from '../common/StatusView'
import RfqPickStep, { Tick, noQty } from './RfqPickStep'
import { COLS_MAX, baseByRight, catalogOf, headsOf, isSpec, saveCols, savedCols } from './rfqCols'
import { LINES_MAX, MSG_MAX, SUPS_MAX, errMsg, groupByCode, has, todayIso } from './rfqModel'
import { useDlgClose } from './useDlgClose'

/* Hộp gửi yêu cầu báo giá cho cả dự án: 3 bước (dòng cần báo giá -> nhà cung cấp -> lời nhắn và hạn). Chỉ tạo yêu cầu khi bấm Gửi;
   mỗi nhà cung cấp nhận một yêu cầu riêng, không thấy nhau. Máy chủ đọc lại dòng và chỉ trả cho nhà cung cấp các cột đã chọn.
   Props: project, rows (yêu cầu đã có, để nhắc nhà cung cấp đã gửi), onClose(), onSent(list), onUnsure() (mất kết nối giữa chừng: tải lại bảng) */
const STEPS = ['Dòng cần báo giá', 'Nhà cung cấp', 'Lời nhắn và hạn']
const sameSet = (a, b) => a.length === b.length && a.every(k => b.indexOf(k) >= 0)

export default function RfqSendDialog({ project, rows, onClose, onSent, onUnsure }) {
  const uid = useId()
  const [step, setStep] = useState(0)
  const [lines, setLines] = useState(null)
  const [linesErr, setLinesErr] = useState('')
  const [sups, setSups] = useState(null)
  const [supsErr, setSupsErr] = useState('')
  const [tryL, setTryL] = useState(0)
  const [tryS, setTryS] = useState(0)
  const [offs, setOffs] = useState({})   // dòng bị bỏ tick (mặc định gửi mọi dòng)
  const [view, setView] = useState({ q: '', cat: null, sub: '' })   // bước 1 đang xem: từ khoá, hạng mục (mã, '' = chưa có hạng mục, null = hạng mục đầu), sub (trống = mọi sub)
  const [catalog, setCatalog] = useState(null)   // null = chưa có danh mục cột; tải lỗi thì tạm dùng cột cơ bản theo quyền ở client
  const [colsErr, setColsErr] = useState('')
  const [tryC, setTryC] = useState(0)
  const [keys0] = useState(savedCols)
  const [keys, setKeys] = useState(keys0)
  const [colsOpen, setColsOpen] = useState(false)
  const [picked, setPicked] = useState({})
  const [sq, setSq] = useState('')
  const [message, setMessage] = useState('')
  const [deadline, setDeadline] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const sending = useRef(false)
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
    api.listQuoteColumns(ac.signal).then(r => { if (!ac.signal.aborted) setCatalog(catalogOf(r && r.columns)) },
      e => { if (!isAbort(e) && !ac.signal.aborted) setColsErr(errMsg(e)) })
    return () => ac.abort()
  }, [tryC])
  const avail = useMemo(() => catalog || baseByRight(), [catalog])
  const colsWait = !catalog && !colsErr
  /* Cột thật sự gửi, theo thứ tự danh mục. Khoá thông số đã nhớ mà danh mục chưa tải được thì giữ trong keys nhưng không gửi */
  const cols = useMemo(() => avail.filter(c => keys.indexOf(c.key) >= 0).slice(0, COLS_MAX), [avail, keys])
  const putKeys = ks => setKeys(old => (catalog ? ks : ks.concat(old.filter(isSpec))))

  const nsq = qbNorm_(sq.trim())
  const isOn = l => !offs[l.lineId] && !noQty(l)
  const ids = (lines || []).filter(isOn).map(l => l.lineId)
  const supList = (sups || []).filter(s => !nsq || has(s.name, nsq))
  const chosen = (sups || []).filter(s => picked[s.id])
  const daGui = useMemo(() => {
    const m = {}
    rows.forEach(r => { if (r.projectCode === project.maDA) m[r.supplierId] = (m[r.supplierId] || 0) + 1 })
    return m
  }, [rows, project.maDA])
  const setOn = useCallback((list, on) => {
    setErr('')
    setOffs(o => { const x = { ...o }; list.forEach(l => { if (on) delete x[l.lineId]; else x[l.lineId] = 1 }); return x })
  }, [])

  const close = useDlgClose({
    busy, onClose, dirty: () => !!Object.keys(offs).length || !sameSet(keys, keys0) || chosen.length > 0 || !!message.trim() || !!deadline,
    title: 'Bỏ yêu cầu đang soạn?', note: 'Chưa gửi cho nhà cung cấp nào. Phần vừa chọn sẽ mất.',
  })

  const need = i => (i === 0 ? (!lines ? 'Đang tải dòng bóc tách' : !ids.length ? 'Chọn ít nhất 1 dòng cần báo giá' : ids.length > LINES_MAX ? 'Mỗi lần gửi tối đa ' + LINES_MAX + ' dòng, bỏ bớt rồi gửi thành nhiều lần' : colsWait ? 'Đang tải danh sách cột' : '')
    : i === 1 ? (!chosen.length ? 'Chọn ít nhất 1 nhà cung cấp' : chosen.length > SUPS_MAX ? 'Mỗi lần gửi tối đa ' + SUPS_MAX + ' nhà cung cấp' : '') : (deadline && deadline < todayIso() ? 'Hạn trả lời đã qua' : ''))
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
      const r = await api.sendQuoteRequests({ projectCode: project.maDA, lineIds: ids, supplierIds: chosen.map(s => s.id), message: message.trim(), deadline: deadline || null, columns: cols.map(c => c.key) })
      saveCols(catalog ? cols.map(c => c.key) : keys)
      onSent((r && r.requests) || [])
    } catch (e) {
      sending.current = false
      if (!live.current || isAbort(e)) return
      setBusy(false)
      if (e && e.name === 'QsUnreachableError') {
        setErr('Mất kết nối khi đang gửi nên chưa rõ yêu cầu đã tới máy chủ chưa. Kiểm tra cột Đã gửi trước khi gửi lại.')
        onUnsure()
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
                  <span><b>{s}</b><small>{i === 0 ? (lines ? ids.length + ' / ' + lines.length + ' dòng' : 'Đang tải…') : i === 1 ? chosen.length + ' đã chọn' : deadline ? 'Hạn ' + fmtDate(deadline) : 'Không đặt hạn'}</small></span>
                </button>
              ))}
            </nav>
            <div className="qsrq-pane">
              {step === 0 && (linesErr ? <StatusView kind="error" title="Không tải được dòng bóc tách" message={linesErr} onRetry={() => setTryL(n => n + 1)} />
                : !lines ? <StatusView kind="loading" message="Đang tải dòng bóc tách…" />
                  : !lines.length ? <StatusView kind="empty" title="Dự án chưa có dòng bóc tách bạn được xem" message="Thêm sản phẩm ở tab Bóc tách rồi gửi yêu cầu." />
                    : colsWait && !tryC ? <StatusView kind="loading" message="Đang tải danh sách cột…" />
                    : <RfqPickStep lines={lines} isOn={isOn} setOn={setOn} view={view} setView={p => setView(v => ({ ...v, ...p }))}
                      catalog={avail} cols={cols} setKeys={putKeys} colsState={colsErr || (colsWait ? 'loading' : '')} onRetryCols={() => setTryC(n => n + 1)}
                      colsOpen={colsOpen} setColsOpen={setColsOpen} />)}
              {step === 1 && (supsErr ? <StatusView kind="error" title="Không tải được danh sách nhà cung cấp" message={supsErr} onRetry={() => setTryS(n => n + 1)} />
                : !sups ? <StatusView kind="loading" message="Đang tải nhà cung cấp…" />
                  : !sups.length ? <StatusView kind="empty" icon="building" title="Chưa có nhà cung cấp nào nhận được yêu cầu" message="Nhà cung cấp cần có tài khoản đang hoạt động trên hệ thống. Liên hệ quản trị Dezon Pro để tạo tài khoản nhà cung cấp." />
                    : (
                      <>
                        <div className="qsrq-tools">
                          <label className="qsrq-find"><Icon name="search" size={15} /><input autoFocus value={sq} placeholder="Tìm nhà cung cấp…" aria-label="Tìm nhà cung cấp" onChange={e => setSq(e.target.value)} /></label>
                          <button type="button" className="qsc-btn" disabled={!chosen.length} onClick={() => setPicked({})}>Bỏ chọn hết</button>
                        </div>
                        <div className="qsrq-sc qsrq-sups">
                          {supList.map(s => (
                            <label key={s.id} className={picked[s.id] ? 'on' : ''}>
                              <Tick on={!!picked[s.id]} label={'Chọn ' + s.name} onChange={v => { setErr(''); setPicked(o => { const x = { ...o }; if (v) x[s.id] = 1; else delete x[s.id]; return x }) }} />
                              <span className="nm"><b>{s.name}</b>
                                <small>{s.accounts} tài khoản đang dùng</small></span>
                              {daGui[s.id] ? <span className="qsrq-tag sent">Đã gửi {daGui[s.id]} lần cho dự án này</span> : null}
                            </label>
                          ))}
                          {!supList.length && <div className="qsrq-none">Không có nhà cung cấp khớp &quot;{sq.trim()}&quot;</div>}
                        </div>
                      </>
                    ))}
              {step === 2 && (
                <div className="qsrq-form">
                  <div className="f"><span>Hạn trả lời</span><DatePicker className="qsrq-dp" value={deadline} min={todayIso()} clearable placeholder="Không đặt hạn" ariaLabel="Hạn trả lời" onChange={v => { setErr(''); setDeadline(v || '') }} />
                    <small>Quá hạn nhà cung cấp vẫn gửi được báo giá, thẻ hiện nhãn Trễ hạn.</small></div>
                  <div className="f"><label htmlFor={uid + 'm'}>Lời nhắn cho nhà cung cấp</label>
                    <textarea id={uid + 'm'} rows={6} maxLength={MSG_MAX} value={message} disabled={busy} placeholder="VD: Báo giá giao tại công trình, ghi rõ thời gian đặt hàng." onChange={e => setMessage(e.target.value)} /></div>
                  <div className="qsrq-sum">
                    <b>Sẽ gửi {ids.length} dòng cho {chosen.length} nhà cung cấp</b>
                    <div>{chosen.map(s => <span key={s.id} className="qsrq-tag sent">{s.name}</span>)}</div>
                    <small>{groupByCode((lines || []).filter(isOn), 'nhom').map(g => g.name + ' (' + g.list.length + ')').join(', ')}</small>
                    <small>Nhà cung cấp thấy {cols.length + 2} cột: {headsOf(cols).map(c => c.label).join(', ')}</small>
                  </div>
                </div>
              )}
            </div>
          </div>
          <div className="qsrq-df">
            {err ? <span className="err" role="alert">{err}</span>
              : <span className="nt">Nhà cung cấp chỉ thấy tên dự án, lời nhắn và các cột đã chọn của những dòng được gửi. Giá, chiết khấu, khách hàng và nhà cung cấp khác không được gửi đi.</span>}
            <button type="button" className="qsc-btn" disabled={busy} onClick={step ? () => go(step - 1) : close}>{step ? 'Quay lại' : 'Huỷ'}</button>
            {step < 2
              ? <button type="button" className="qsc-btn blue" onClick={() => go(step + 1)}>Tiếp tục<Icon name="arrowRight" size={14} /></button>
              : <button type="button" className="qsc-btn blue" disabled={busy} onClick={send}><Icon name="send" size={14} />{busy ? 'Đang gửi…' : 'Gửi'}</button>}
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
