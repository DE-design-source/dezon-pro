import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { useLocalStorage } from '../../../../hooks/useLocalStorage'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { qbNorm_ } from '../../lib/format.js'
import { useQs } from '../../state/QsData'
import { denyQs, useQsCan, useQsItem } from '../../state/qsAccess'
import { isSharedProj, useQsStore } from '../../state/store'
import { qsAlert, qsAsk, qsConfirm, qsToast } from '../common/dialogs'
import StatusView from '../common/StatusView'
import StatFail from '../project/StatFail'
import { loadStats_, onStatsReset, statCache, statErr_ } from '../project/projectStats'
import RfqBoard from './RfqBoard'
import RfqDetailDialog from './RfqDetailDialog'
import RfqList from './RfqList'
import RfqSendDialog from './RfqSendDialog'
import RfqSource from './RfqSource'
import { COLS, REASON_MAX, TAB, canMove, errMsg, has } from './rfqModel'
import '../common/common.css'
import '../project/gallery.css'
import './rfq.css'

/* Tab "Gửi yêu cầu báo giá" (N73, bên gửi): cột trái = dự án đã bóc tách, bên phải = các yêu cầu đã gửi theo trạng thái (Kanban | Danh sách).
   Mỗi yêu cầu = 1 dự án gửi cho 1 nhà cung cấp; nhà cung cấp trả lời ở trang Báo giá (/bao-gia) bằng tài khoản của họ.
   Kéo dự án sang phải -> hộp gửi (RfqSendDialog); kéo thẻ yêu cầu -> đổi trạng thái sau khi xác nhận.
   Quyền: guibaogia view / create (gửi) / edit (đổi trạng thái) / delete; mục giaNcc = được xem giá nhà cung cấp báo.
   Mở từ thông báo: ý định {rfqId}. */
const VIEWS = [['kanban', 'Kanban', 'grid'], ['list', 'Danh sách', 'listLines']]

export default function QuoteRequestTab() {
  const { projects, panelVisible, visibleSeq, consumeIntent } = useQs()
  const vis = panelVisible(TAB), seq = visibleSeq(TAB)
  const ses = useQsStore(s => s.key)
  const can = useQsCan()
  const item = useQsItem()
  const canSend = can(TAB, 'create'), canEdit = can(TAB, 'edit'), canDel = can(TAB, 'delete'), canPrice = item(TAB, 'giaNcc')

  const [rows, setRows] = useState(null)   // null = chưa tải được lần nào (khác với không có yêu cầu nào)
  const [err, setErr] = useState(null)
  const [loading, setLoading] = useState(false)
  const [again, setAgain] = useState(0)
  const [statVer, setStatVer] = useState(0)
  const [statDone, setStatDone] = useState(false)
  const [statSeq, setStatSeq] = useState(0)
  const [view, setView] = useLocalStorage('qs_rfqView', 'kanban')
  const [q, setQ] = useState('')
  const [statusF, setStatusF] = useState('')
  const [projF, setProjF] = useState({})
  const [drag, setDrag] = useState(null)
  const [dropOn, setDropOn] = useState(false)
  const [sendP, setSendP] = useState(null)
  const [openId, setOpenId] = useState(null)
  const moving = useRef(false)
  const reload = useCallback(() => setAgain(n => n + 1), [])
  /* Vừa ghi xong: danh sách đang tải dở có thể được đọc trước lần ghi, bỏ nó và tải lại để không đè bản mới */
  const listAc = useRef(null)
  const wrote = () => { if (listAc.current) { listAc.current.abort(); listAc.current = null; reload() } }

  const sesOld = useRef(ses)
  useEffect(() => {   // đổi tài khoản / công ty đang xem: bỏ dữ liệu cũ (không chạy lúc mới mount, kẻo mất yêu cầu mở từ thông báo)
    if (sesOld.current === ses) return
    sesOld.current = ses
    setRows(null); setErr(null); setOpenId(null); setSendP(null)
  }, [ses])
  useEffect(() => {
    if (!vis) return undefined
    const ac = new AbortController()
    const done = () => { if (listAc.current === ac) listAc.current = null }
    listAc.current = ac
    setLoading(true)
    api.listQuoteRequests(ac.signal).then(r => {
      if (ac.signal.aborted) return
      done()
      setRows((r && r.requests) || []); setErr(null); setLoading(false)
    }, e => { if (!isAbort(e) && !ac.signal.aborted) { done(); setErr(e); setLoading(false) } })
    return () => { done(); ac.abort() }
  }, [vis, seq, again, ses])

  /* Nhà cung cấp vừa gửi báo giá trong lúc đang xem: tải lại để thẻ sang đúng cột */
  const unread = useQsStore(s => s.rfqUnread)
  const unreadOld = useRef(unread)
  useEffect(() => {
    const old = unreadOld.current
    unreadOld.current = unread
    if (unread.some(x => old.indexOf(x) < 0)) reload()
  }, [unread, reload])

  /* Số dòng bóc tách của từng dự án: bản đếm dùng chung với Danh sách dự án */
  useEffect(() => onStatsReset(() => { setStatVer(v => v + 1); setStatSeq(v => v + 1) }), [])
  const own = useMemo(() => (projects || []).filter(p => !isSharedProj(p)), [projects])
  useEffect(() => {
    if (!vis) return undefined
    const ac = new AbortController()
    setStatVer(v => v + 1)
    loadStats_(own, () => { if (!ac.signal.aborted) setStatVer(v => v + 1) }, { signal: ac.signal })
      .then(() => { if (!ac.signal.aborted) setStatDone(true) })
    return () => ac.abort()
  }, [own, vis, statSeq])

  useEffect(() => {
    if (!vis) return
    const it = consumeIntent(TAB)
    if (it && it.rfqId) setOpenId(String(it.rfqId))
  }, [vis, seq])   // eslint-disable-line react-hooks/exhaustive-deps

  /* ---------- Lọc ---------- */
  const nq = qbNorm_(q.trim())
  const nProjF = Object.keys(projF)
  const inProj = ma => !nProjF.length || !!projF[ma]
  const srcAll = useMemo(() => own.map(p => ({ p, n: (statCache[p.maDA] && statCache[p.maDA].n) || 0 })).filter(x => x.n > 0), [own, statVer])   // eslint-disable-line react-hooks/exhaustive-deps
  const src = srcAll.filter(x => inProj(x.p.maDA) && (!nq || has((x.p.ten || '') + ' ' + x.p.maDA, nq)))
  const inQ = (rows || []).filter(c => inProj(c.projectCode) && (!nq || has([c.supplierName, c.projectName, c.projectCode, c.createdByName].join(' '), nq)))
  const cards = statusF ? inQ.filter(c => c.status === statusF) : inQ
  const cnt = {}
  inQ.forEach(c => { cnt[c.status] = (cnt[c.status] || 0) + 1 })
  const sentOf = useMemo(() => {
    if (!rows) return null
    const m = {}
    rows.forEach(c => { m[c.projectCode] = (m[c.projectCode] || 0) + 1 })
    return m
  }, [rows])
  const projOpts = useMemo(() => {
    const m = {}
    srcAll.forEach(x => { m[x.p.maDA] = x.p.ten || x.p.maDA })
    ;(rows || []).forEach(c => { if (!m[c.projectCode]) m[c.projectCode] = c.projectName || c.projectCode })
    return Object.keys(m).map(k => [k, m[k]]).sort((a, b) => a[1].localeCompare(b[1], 'vi'))
  }, [srcAll, rows])

  /* ---------- Thao tác ---------- */
  const putCard = c => { wrote(); setRows(l => (l ? l.map(x => (x.id === c.id ? { ...x, ...c } : x)) : l)) }
  /* Lỗi khi ghi: 409 = người khác vừa đổi hoặc nhà cung cấp vừa trả lời -> tải lại rồi báo */
  function failed(e, what) {
    if (isAbort(e)) return
    const mat = !!e && e.name === 'QsUnreachableError'   // mất mạng giữa chừng: máy chủ có thể đã ghi
    if (mat || (e && (e.status === 409 || e.status === 404))) reload()
    if (mat) { qsAlert({ title: 'Chưa rõ kết quả', note: 'Mất kết nối giữa chừng, thao tác có thể đã được ghi. Tải lại danh sách và xem lại trước khi thử tiếp.' }); return }
    qsAlert({ title: what, note: errMsg(e) + (e && e.status === 409 ? '\nDanh sách đã được tải lại, xem lại rồi thử tiếp.' : '') })
  }
  function openSend(p) {
    if (denyQs(TAB, 'create')) return
    setSendP(p)
  }
  /* Đổi trạng thái sau khi hỏi lại -> yêu cầu mới | null (huỷ, lỗi) */
  async function move(c, to) {
    if (!c || c.status === to || moving.current || denyQs(TAB, 'edit')) return null
    if (!canMove(c, to)) {
      qsToast(c.closedBy === 'supplier' ? 'Nhà cung cấp đã từ chối nên không mở lại được. Gửi yêu cầu mới nếu cần.'
        : to === 'quoted' || to === 'chosen' ? 'Nhà cung cấp chưa gửi báo giá' : 'Không chuyển được sang "' + COLS.find(x => x.key === to).label + '"')
      return null
    }
    moving.current = true
    try {
      const body = { version: c.version, status: to }
      if (to === 'rejected') {
        const why = await qsAsk({ title: 'Từ chối ' + c.supplierName + '?', note: 'Yêu cầu của dự án ' + c.projectName + ' sẽ đóng và nhà cung cấp nhận được thông báo. Mở lại được sau này.\nNhà cung cấp đọc được lý do: đừng ghi tên hay giá của nhà cung cấp khác.',
          label: 'Lý do (nhà cung cấp sẽ thấy, không bắt buộc)', placeholder: 'VD: Dự án đổi sang mẫu khác', required: false, confirmText: 'Từ chối',
          check: v => (v.length > REASON_MAX ? 'Lý do tối đa ' + REASON_MAX + ' ký tự' : '') })
        if (why === null) return null
        if (why) body.reason = why
      } else {
        const khac = to === 'chosen' ? (rows || []).filter(x => x.batchId === c.batchId && x.id !== c.id && x.status === 'chosen').map(x => x.supplierName) : []
        const ok = await qsConfirm(to === 'chosen'
          ? { title: 'Chọn báo giá của ' + c.supplierName + '?', note: 'Dự án ' + c.projectName + '. Nhà cung cấp nhận được thông báo.' + (khac.length ? '\nCùng lần gửi này đã chọn: ' + khac.join(', ') + '.' : ''), ok: 'Chọn' }
          : c.status === 'chosen'
            ? { title: 'Bỏ chọn ' + c.supplierName + '?', note: 'Yêu cầu quay về cột Đã báo giá.', ok: 'Bỏ chọn' }
            : { title: 'Mở lại yêu cầu gửi ' + c.supplierName + '?', note: 'Yêu cầu quay về cột ' + COLS.find(x => x.key === to).label + '.', ok: 'Mở lại' })
        if (!ok) return null
      }
      const r = await api.patchQuoteRequest(c.id, body)
      putCard(r)
      qsToast(to === 'chosen' ? 'Đã chọn ' + c.supplierName : to === 'rejected' ? 'Đã từ chối ' + c.supplierName : 'Đã chuyển về ' + COLS.find(x => x.key === to).label)
      return r
    } catch (e) {
      failed(e, 'Không đổi được trạng thái')
      return null
    } finally { moving.current = false }
  }
  async function remove(c) {
    if (moving.current || denyQs(TAB, 'delete')) return false
    moving.current = true
    try {
      const ok = await qsConfirm({ title: 'Xoá yêu cầu gửi ' + c.supplierName + '?', note: 'Dự án ' + c.projectName + ', ' + c.itemCount + ' dòng. Nhà cung cấp không còn thấy yêu cầu này, không khôi phục được.', ok: 'Xoá', nguyHiem: true })
      if (!ok) return false
      await api.deleteQuoteRequest(c.id, c.version)
      wrote()
      setRows(l => (l ? l.filter(x => x.id !== c.id) : l))
      setOpenId(null)
      qsToast('Đã xoá yêu cầu gửi ' + c.supplierName)
      return true
    } catch (e) {
      failed(e, 'Không xoá được yêu cầu')
      return false
    } finally { moving.current = false }
  }
  function sent(list) {
    setSendP(null)
    wrote()
    setRows(l => (list || []).concat((l || []).filter(x => !(list || []).some(y => y.id === x.id))))
    setStatusF('')
    qsToast('Đã gửi yêu cầu báo giá cho ' + (list || []).length + ' nhà cung cấp')
    reload()
  }

  /* ---------- Vẽ ---------- */
  if (err && err.status === 403 && !rows) return <StatusView kind="forbidden" title="Không có quyền xem yêu cầu báo giá" message={errMsg(err)} />
  const filtered = !!nq || !!nProjF.length || !!statusF
  const dragProj = !!drag && drag.kind === 'proj'
  return (
    <div className="qsrq-wrap">
      <div className="qs-pg-head">
        <span className="qs-pg-total" title={cards.length + ' yêu cầu đang hiện'}>{rows ? cards.length : '…'}</span>
        <div className="qs-pg-mod qs-pg-flt" role="group" aria-label="Lọc theo trạng thái">
          {COLS.map(c => (
            <button type="button" key={c.key} className={'qs-pg-chip' + (statusF === c.key ? ' on' : '')} aria-pressed={statusF === c.key} disabled={!rows}
              title={statusF === c.key ? 'Bấm để hiện mọi trạng thái' : 'Chỉ xem ' + c.label} onClick={() => setStatusF(s => (s === c.key ? '' : c.key))}>
              {c.label}<small>{rows ? cnt[c.key] || 0 : '…'}</small>
            </button>
          ))}
        </div>
        <div className="qs-pg-mod qs-pg-flt"><ProjFilter opts={projOpts} value={projF} onChange={setProjF} /></div>
        <div className="qs-pg-mod qs-pg-views" role="group" aria-label="Chế độ xem">
          {VIEWS.map(v => (
            <button type="button" key={v[0]} className={view === v[0] ? 'on' : ''} title={v[1]} aria-label={v[1]} aria-pressed={view === v[0]} onClick={() => setView(v[0])}>
              <Icon name={v[2]} size={15} /><span>{v[1]}</span>
            </button>
          ))}
        </div>
        <button type="button" className="qsrq-ref" title="Tải lại danh sách yêu cầu" aria-label="Tải lại danh sách yêu cầu" disabled={loading} onClick={reload}><Icon name="refresh" size={16} /></button>
        <div className="qs-pg-mod qs-pg-search">
          <Icon name="search" size={16} />
          <input value={q} placeholder="Tìm dự án, nhà cung cấp…" aria-label="Tìm dự án, nhà cung cấp" onChange={e => setQ(e.target.value)} />
          {q && <button type="button" className="qsrq-clr" title="Xoá chữ tìm" aria-label="Xoá chữ tìm" onClick={() => setQ('')}><Icon name="x" size={13} /></button>}
        </div>
      </div>
      <StatFail n={statErr_(own)} />
      {err && rows && (
        <div className="qsc-note err" role="alert">Chưa tải được danh sách mới: {errMsg(err)}
          <button type="button" className="qsc-btn qsc-note-retry" onClick={reload}>Thử lại</button>
        </div>
      )}
      <div className="qsrq-main">
        <RfqSource list={src} sentOf={sentOf} ready={statDone} q={q.trim()} vis={vis} canSend={canSend} dragId={dragProj ? drag.id : ''}
          onDragStart={id => setDrag({ kind: 'proj', id })} onDragEnd={() => { setDrag(null); setDropOn(false) }} onSend={openSend} />
        <div className={'qsrq-right' + (dragProj ? ' can' : '') + (dropOn && dragProj ? ' over' : '')}
          onDragOver={e => { if (!dragProj) return; e.preventDefault(); e.dataTransfer.dropEffect = 'move'; if (!dropOn) setDropOn(true) }}
          onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setDropOn(false) }}
          onDrop={e => {
            if (!dragProj) return
            e.preventDefault()
            const x = srcAll.find(o => o.p.maDA === drag.id)
            setDrag(null); setDropOn(false)
            if (x) openSend(x.p)
          }}>
          {!rows
            ? (err ? <StatusView kind="error" title="Không tải được yêu cầu báo giá" message={errMsg(err)} onRetry={reload} /> : <StatusView kind="loading" message="Đang tải yêu cầu báo giá…" />)
            : view === 'list'
              ? <RfqList cards={cards} canPrice={canPrice} onOpen={c => setOpenId(String(c.id))}
                  empty={filtered ? 'Không có yêu cầu nào khớp bộ lọc.' : 'Chưa gửi yêu cầu nào. Kéo dự án ở cột trái sang đây hoặc bấm Gửi yêu cầu.'} />
              : <RfqBoard cards={cards} statusF={statusF} canPrice={canPrice} canEdit={canEdit} drag={drag} onDrag={setDrag} onMove={move} onOpen={c => setOpenId(String(c.id))} />}
        </div>
      </div>
      {sendP && <RfqSendDialog key={sendP.maDA} project={sendP} rows={rows || []} onClose={() => setSendP(null)} onSent={sent} onUnsure={reload} />}
      {openId && <RfqDetailDialog key={openId} id={openId} rows={rows || []} canPrice={canPrice} canEdit={canEdit} canDelete={canDel}
        onClose={() => setOpenId(null)} onOpen={id => setOpenId(String(id))} onMove={move} onDelete={remove} onSaved={putCard} onStale={reload} />}
    </div>
  )
}

/* Lọc theo dự án (chọn nhiều) trên băng navy */
function ProjFilter({ opts, value, onChange }) {
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState('')
  const box = useRef(null)
  useEffect(() => {
    if (!open) return undefined
    const down = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    const esc = e => { if (e.key === 'Escape') setOpen(false) }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', esc) }
  }, [open])
  const sel = Object.keys(value), nq = qbNorm_(q.trim())
  const hits = opts.filter(o => !nq || has(o[1] + ' ' + o[0], nq))
  const one = sel.length === 1 && (opts.find(o => o[0] === sel[0]) || [sel[0], sel[0]])[1]
  return (
    <div className="qs-pg-dd" ref={box}>
      <button type="button" className={'qs-pg-ddb qsrq-pf' + (sel.length ? ' on' : '')} aria-expanded={open} title={one || 'Lọc theo dự án'} onClick={() => setOpen(v => !v)}>
        {sel.length ? <><span className="lb">Dự án:</span><span className="tx">{one || sel.length + ' đã chọn'}</span></> : 'Dự án'}
        <Icon name="chevronDown" size={14} />
      </button>
      {open && (
        <div className="qs-pg-ddm multi">
          <div className="qs-pg-ddq"><Icon name="search" size={14} /><input autoFocus placeholder="Tìm dự án…" value={q} onChange={e => setQ(e.target.value)} /></div>
          <div className="qs-pg-ddl">
            {hits.slice(0, 200).map(([k, lb]) => (
              <label key={k} className={'qs-pg-ddi' + (value[k] ? ' on' : '')}>
                <input type="checkbox" checked={!!value[k]} onChange={() => { const x = { ...value }; if (x[k]) delete x[k]; else x[k] = 1; onChange(x) }} />
                <span title={lb + ' (' + k + ')'}>{lb}</span>
              </label>
            ))}
            {!hits.length && <div className="qs-pg-ddnone">Không có dự án khớp</div>}
            {hits.length > 200 && <div className="qs-pg-ddnone">Còn {hits.length - 200} dự án, gõ để tìm</div>}
          </div>
          <div className="qs-pg-ddf">
            <button type="button" disabled={!sel.length} onClick={() => onChange({})}>Bỏ chọn</button>
            <button type="button" className="ok" onClick={() => setOpen(false)}>Xong</button>
          </div>
        </div>
      )}
    </div>
  )
}
