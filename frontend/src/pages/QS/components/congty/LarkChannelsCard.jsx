import { useEffect, useRef, useState } from 'react'
import { isAbort } from '../../api/http'
import {
  listLarkChannels, createLarkChannel, updateLarkChannel, deleteLarkChannel, previewLarkChannel, sendLarkChannel,
} from '../../api/larkApi'
import { useQsSession } from '../../session/QsSession'
import { qsToast, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import DatePicker from '../../../../components/ui/DatePicker'
import './lark.css'

/* Thẻ "Thông báo Lark theo lịch" (N26) - chỉ super. Mỗi công ty có nhiều kênh: Webhook bot Lark + nội dung + lịch tuần (giờ VN);
   máy chủ gửi thẻ tổng hợp vào nhóm Lark ở mỗi buổi. REST /api/v1/lark-channels (api/larkApi.js).
   Danh sách công ty lấy từ CongTyTab (prop companies), không tải lại riêng.
   channel = {id, companyId, name, webhookMasked, contents, schedule:[{dow,time}], active, lastSentAt, lastStatus, lastError, nextRunAt} */

const LARK_CONTENTS = [
  ['du_an_moi', 'Dự án mới'],
  ['du_an_cap_nhat', 'Cập nhật dữ liệu dự án'],
  ['sp_moi', 'Sản phẩm mới'],
  ['sp_cap_nhat', 'Cập nhật dữ liệu sản phẩm'],
  ['ncc_moi', 'Nhà cung ứng mới'],
  ['bao_gia_tuan', 'Báo giá khởi tạo trong tuần'],
  ['sp_ghi_danh', 'Sản phẩm được ghi danh vào dự án'],
]
const CONTENT_LABEL = Object.fromEntries(LARK_CONTENTS)
const CONTENT_ORDER = LARK_CONTENTS.map(x => x[0])
const DOWS = [1, 2, 3, 4, 5, 6, 7]
const MAX_SLOTS = 14
const RE_TIME = /^([01]\d|2[0-3]):[0-5]\d$/
const HOOK_PREFIXES = ['https://open.larksuite.com/open-apis/bot/v2/hook/', 'https://open.feishu.cn/open-apis/bot/v2/hook/']
const PRESETS = [
  ['T2 9:00 + T5 14:00', [[1, '09:00'], [4, '14:00']]],
  ['Mỗi sáng T2–T6 8:30', [[1, '08:30'], [2, '08:30'], [3, '08:30'], [4, '08:30'], [5, '08:30']]],
  ['Sáng T2 8:00', [[1, '08:00']]],
]

const dowShort = d => (Number(d) === 7 ? 'CN' : 'T' + (Number(d) + 1))
const dowLong = d => (Number(d) === 7 ? 'Chủ nhật' : 'Thứ ' + (Number(d) + 1))
const p2 = n => String(n).padStart(2, '0')
const sortSlots = a => a.slice().sort((x, y) => (x.dow - y.dow) || String(x.time).localeCompare(String(y.time)))

// Việt Nam không đổi giờ mùa hè: giờ VN = UTC+7, đọc bằng getUTC* để không phụ thuộc múi giờ của máy người dùng
function vn(iso) {
  if (!iso) return null
  const d = new Date(iso)
  if (isNaN(d.getTime())) return null
  const v = new Date(d.getTime() + 7 * 3600e3)
  const wd = v.getUTCDay()
  return {
    dow: wd === 0 ? 7 : wd, dd: p2(v.getUTCDate()), mm: p2(v.getUTCMonth() + 1), yyyy: v.getUTCFullYear(),
    hm: p2(v.getUTCHours()) + ':' + p2(v.getUTCMinutes()),
  }
}
function fmtWhen(iso) { const t = vn(iso); return t ? t.dd + '/' + t.mm + ' ' + t.hm : String(iso || '') }
function fmtNext(iso) { const t = vn(iso); return t ? dowShort(t.dow) + ' ' + t.hm + ' ' + t.dd + '/' + t.mm : String(iso || '') }
function fmtFull(iso) { const t = vn(iso); return t ? t.hm + ' ' + t.dd + '/' + t.mm + '/' + t.yyyy : String(iso || '') }

// Khoảng dữ liệu tự chọn cho Chạy thử / Gửi ngay: {fd, ft, td, tt} = ngày (YYYY-MM-DD) + giờ (HH:MM) theo giờ VN.
// Kiểm như máy chủ: bắt đầu < kết thúc, kết thúc không sau hiện tại (chừa 1 phút), dài tối đa 31 ngày.
// live = kết thúc là "bây giờ" (mẫu Hôm nay / 7 / 30 ngày, nút Bây giờ): không gửi "to", máy chủ lấy giờ lúc nhận. Gửi HH:MM:00
// của phút hiện tại sẽ bỏ sót bản ghi trong phút đó (khoảng [from, to)), và Hôm nay lúc 00:00 sẽ thành from = to.
const DAY_MS = 864e5
const MAX_RANGE_DAYS = 31
const RANGE_PRESETS = [['today', 'Hôm nay'], [7, '7 ngày'], [30, '30 ngày']]
function vnPick(ms) { const t = vn(ms); return t ? { d: t.yyyy + '-' + t.mm + '-' + t.dd, t: t.hm } : { d: '', t: '' } }
const vnIso = (d, t) => d + 'T' + t + ':00+07:00'
function presetRange(k) {
  const now = Date.now()
  const to = vnPick(now)
  const from = k === 'today' ? { d: to.d, t: '00:00' } : vnPick(now - k * DAY_MS)
  return { fd: from.d, ft: from.t, td: to.d, tt: to.t, live: true }
}
function rangeErr(g) {
  if (!g.fd || !RE_TIME.test(g.ft)) return 'Chọn ngày và giờ bắt đầu'
  if (!g.live && (!g.td || !RE_TIME.test(g.tt))) return 'Chọn ngày và giờ kết thúc'
  const a = Date.parse(vnIso(g.fd, g.ft))
  const b = g.live ? Date.now() : Date.parse(vnIso(g.td, g.tt))
  if (isNaN(a) || isNaN(b)) return 'Ngày giờ không hợp lệ'
  if (a >= b) return g.live ? 'Thời điểm bắt đầu phải trước hiện tại' : 'Thời điểm bắt đầu phải trước thời điểm kết thúc'
  if (b > Date.now() + 60e3) return 'Thời điểm kết thúc không được sau hiện tại'
  if (b - a > MAX_RANGE_DAYS * DAY_MS) return 'Khoảng dữ liệu dài tối đa ' + MAX_RANGE_DAYS + ' ngày'
  return ''
}
const rangeText = range => 'từ ' + fmtFull(range.from) + ' đến ' + (range.to ? fmtFull(range.to) : 'lúc bấm') + ' (giờ VN)'

function sortContents(a) {
  const known = CONTENT_ORDER.filter(k => a.indexOf(k) >= 0)
  return known.concat(a.filter(k => CONTENT_ORDER.indexOf(k) < 0))
}

function slotSummary(slots) {
  const s = sortSlots(slots)
  if (!s.length) return 'Chưa có buổi gửi nào'
  return s.length + ' buổi / tuần: ' + s.map(x => dowLong(x.dow) + ' ' + x.time).join(', ')
}

const isErrStatus = ch => !!ch.lastError || /^(err|error|fail|failed|loi)$/i.test(String(ch.lastStatus || ''))

export default function LarkChannelsCard({ companies, listPhase }) {
  const { viewAs } = useQsSession()
  const list = Array.isArray(companies) ? companies : []
  const [ctId, setCtId] = useState('')
  const [st, setSt] = useState({ phase: 'idle', items: [], err: '', ctId: '' })
  const [reloadN, setReloadN] = useState(0)
  const [form, setForm] = useState(null)      // null | {ch: channel | null}
  const [busy, setBusy] = useState({})        // {id: 'toggle'|'preview'|'send'|'del'}
  const [res, setRes] = useState({})          // {id: {mode:'preview'|'send'|'error', r?, msg?}}
  const mountedRef = useRef(true)
  const previewAcs = useRef({})

  useEffect(() => {
    mountedRef.current = true
    const acs = previewAcs.current
    return () => { mountedRef.current = false; Object.keys(acs).forEach(k => acs[k].abort()) }
  }, [])

  // chọn công ty mặc định: công ty đang "xem dữ liệu", không thì công ty đầu danh sách; giữ lựa chọn nếu vẫn còn
  useEffect(() => {
    if (!list.length) return
    if (ctId && list.some(c => String(c.id) === ctId)) return
    const v = viewAs ? list.find(c => String(c.id) === String(viewAs)) : null
    setCtId(String((v || list[0]).id))
  }, [companies, viewAs])   // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!ctId) return undefined
    const ac = new AbortController()
    setSt(s => ({ phase: 'loading', items: s.ctId === ctId ? s.items : [], err: '', ctId }))
    listLarkChannels(ctId, ac.signal).then(
      r => setSt({ phase: 'ready', items: (r && Array.isArray(r.channels)) ? r.channels : [], err: '', ctId }),
      e => { if (!isAbort(e)) setSt({ phase: 'error', items: [], err: e.message, ctId }) })
    return () => ac.abort()
  }, [ctId, reloadN])

  const reload = () => setReloadN(n => n + 1)
  const setBusyOf = (id, v) => { if (mountedRef.current) setBusy(b => ({ ...b, [id]: v })) }
  const setResOf = (id, v) => { if (mountedRef.current) setRes(m => ({ ...m, [id]: v })) }
  const replace = ch => setSt(s => ({ ...s, items: s.items.map(x => (String(x.id) === String(ch.id) ? ch : x)) }))

  function pickCompany(id) {
    setCtId(id)
    setForm(null)
    setRes({})
  }

  async function toggle(ch) {
    if (busy[ch.id]) return
    setBusyOf(ch.id, 'toggle')
    try {
      const r = await updateLarkChannel(ch.id, { active: !ch.active })
      const n = r && r.id ? r : { ...ch, active: !ch.active }
      if (mountedRef.current) replace(n)
      qsToast(n.active ? 'Đã bật kênh "' + ch.name + '"' : 'Đã tắt kênh "' + ch.name + '"')
    } catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setBusyOf(ch.id, '') }
  }

  // range = {from, to} khi chọn "Tự chọn", null = từ lần gửi trước tới bây giờ
  async function preview(ch, range) {
    if (busy[ch.id]) return
    const ac = new AbortController()
    previewAcs.current[ch.id] = ac
    setBusyOf(ch.id, 'preview')
    try {
      const r = await previewLarkChannel(ch.id, ac.signal, range)
      setResOf(ch.id, { mode: 'preview', r: r || {}, custom: !!range })
    } catch (e) {
      if (!isAbort(e)) { qsToast('Lỗi: ' + e.message); setResOf(ch.id, { mode: 'error', msg: 'Chạy thử lỗi: ' + e.message }) }
    } finally {
      if (previewAcs.current[ch.id] === ac) delete previewAcs.current[ch.id]
      setBusyOf(ch.id, '')
    }
  }

  async function send(ch, range) {
    if (busy[ch.id]) return
    const ok = await qsConfirm({
      title: 'Gửi thông báo lên Lark ngay?',
      note: 'Kênh "' + ch.name + '" sẽ gửi ngay một thẻ tổng hợp dữ liệu '
        + (range ? rangeText(range) : 'từ lần gửi trước tới bây giờ')
        + ' vào nhóm Lark (nội dung như khi Chạy thử).'
        + (range ? ' Gửi theo khoảng tự chọn không đổi mốc của lịch gửi: lần gửi tự động sau vẫn tính từ lần gửi trước.' : '')
        + ' Việc gửi không hoàn tác được.',
      ok: 'Gửi ngay',
    })
    if (!ok || !mountedRef.current) return
    setBusyOf(ch.id, 'send')
    try {
      const r = (await sendLarkChannel(ch.id, range)) || {}
      qsToast(r.ok ? 'Đã gửi thông báo lên Lark' : 'Gửi Lark thất bại' + (r.error ? ': ' + r.error : ''))
      setResOf(ch.id, { mode: 'send', r, range: range || null })
      if (mountedRef.current) reload()
    } catch (e) {
      qsToast('Lỗi: ' + e.message)
      setResOf(ch.id, { mode: 'error', msg: 'Gửi ngay lỗi: ' + e.message })
    } finally { setBusyOf(ch.id, '') }
  }

  async function remove(ch) {
    if (busy[ch.id]) return
    const ok = await qsConfirm({
      title: 'Xoá kênh Lark',
      note: 'Xoá kênh "' + ch.name + '"? Nhóm Lark sẽ không còn nhận thông báo theo lịch của kênh này. Không thể hoàn tác.',
      ok: 'Xoá kênh', nguyHiem: true,
    })
    if (!ok || !mountedRef.current) return
    setBusyOf(ch.id, 'del')
    try {
      await deleteLarkChannel(ch.id)
      qsToast('Đã xoá kênh "' + ch.name + '"')
      if (mountedRef.current) {
        setSt(s => ({ ...s, items: s.items.filter(x => String(x.id) !== String(ch.id)) }))
        if (form && form.ch && String(form.ch.id) === String(ch.id)) setForm(null)
      }
    } catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setBusyOf(ch.id, '') }
  }

  function onSaved(ch, isNew) {
    setForm(null)
    if (!ch || !ch.id) { reload(); return }
    if (isNew) setSt(s => ({ ...s, items: s.items.concat([ch]) }))
    else replace(ch)
  }

  const ct = list.find(c => String(c.id) === ctId)
  return (
    <div className="qsa-card qslk-card">
      <div className="qsa-card-h">
        <span className="qsa-card-ic"><QsIcon name="bell" size={16} /></span>
        <h3>Thông báo Lark theo lịch</h3>
        <span className="qslk-tag">Quản trị hệ thống</span>
      </div>
      <div className="qsa-card-b">
        <div className="qslk-hint">
          Mỗi kênh là một bot tuỳ chỉnh (Custom Bot) trong nhóm Lark của công ty. Đến mỗi buổi trong lịch (giờ Việt Nam),
          máy chủ gom các nội dung đã chọn và gửi một thẻ tổng hợp vào nhóm.
        </div>
        <div className="qslk-warn"><QsIcon name="lock" size={13} /> Webhook URL là khoá bí mật: ai có link đều gửi được tin vào nhóm. Lưu ở máy chủ, chỉ hiện dạng che.</div>

        {!list.length ? (
          <div className="qslk-msg">{listPhase === 'error' ? 'Không tải được danh sách công ty.' : (listPhase === 'ready' ? 'Chưa có công ty nào.' : 'Đang tải danh sách công ty…')}</div>
        ) : (
          <>
            <div className="qslk-bar">
              <label className="qslk-f qslk-ct">
                <span>Công ty</span>
                <select value={ctId} onChange={e => pickCompany(e.target.value)}>
                  {list.map(c => <option key={c.id} value={String(c.id)}>{c.ten}{c.ma ? ' (' + c.ma + ')' : ''}</option>)}
                </select>
              </label>
              <span className="qsa-sp" />
              <button type="button" className="qsa-btn ghost sm" disabled={st.phase === 'loading'} onClick={reload} title="Tải lại danh sách kênh">
                {st.phase === 'loading' ? 'Đang tải…' : 'Tải lại'}
              </button>
              <button type="button" className="qsa-btn blue sm" disabled={!ctId || !!(form && !form.ch)} onClick={() => setForm({ ch: null })}>
                <QsIcon name="plus" size={14} /> Thêm kênh
              </button>
            </div>

            {form ? (
              <ChannelForm key={form.ch ? form.ch.id : '_new'} ch={form.ch} ctId={ctId} ctName={ct ? ct.ten : ''}
                onClose={() => setForm(null)} onSaved={onSaved} />
            ) : null}

            {st.phase === 'error' ? <div className="qslk-err" role="alert">Không tải được danh sách kênh: {st.err}</div> : null}
            {st.phase === 'loading' && !st.items.length ? <div className="qslk-msg">Đang tải kênh…</div> : null}
            {st.phase === 'ready' && !st.items.length ? (
              <div className="qslk-msg">Công ty này chưa có kênh Lark nào. Bấm <b>Thêm kênh</b> để tạo.</div>
            ) : null}
            <div className="qslk-list">
              {st.items.map(ch => (
                <ChannelRow key={ch.id} ch={ch} busy={busy[ch.id] || ''} res={res[ch.id]}
                  editing={!!(form && form.ch && String(form.ch.id) === String(ch.id))}
                  onToggle={() => toggle(ch)} onPreview={range => preview(ch, range)} onSend={range => send(ch, range)}
                  onEdit={() => setForm({ ch })} onDelete={() => remove(ch)} onCloseRes={() => setResOf(ch.id, null)} />
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  )
}

function ChannelRow({ ch, busy, res, editing, onToggle, onPreview, onSend, onEdit, onDelete, onCloseRes }) {
  const contents = Array.isArray(ch.contents) ? sortContents(ch.contents) : []
  const slots = Array.isArray(ch.schedule) ? sortSlots(ch.schedule) : []
  const err = isErrStatus(ch)
  const [custom, setCustom] = useState(false)
  const [rg, setRg] = useState(null)
  const rgErr = custom && rg ? rangeErr(rg) : ''
  const range = custom && rg && !rgErr ? { from: vnIso(rg.fd, rg.ft), to: rg.live ? undefined : vnIso(rg.td, rg.tt) } : null
  const blocked = !!busy || (custom && !range)
  const setR = patch => setRg(g => ({ ...g, ...patch }))
  function pickCustom() { setCustom(true); if (!rg) setRg(presetRange(7)) }
  function applyPreset(k) { setCustom(true); setRg(presetRange(k)) }
  function toNow() { const n = vnPick(Date.now()); setR({ td: n.d, tt: n.t, live: true }) }
  const maxDay = vnPick(Date.now()).d
  return (
    <div className={`qslk-row${ch.active ? '' : ' off'}${editing ? ' editing' : ''}`}>
      <div className="qslk-row-h">
        <div className="qslk-row-t">
          <div className="qslk-nm">{ch.name || '(Chưa đặt tên)'}</div>
          <div className="qslk-hook" title="Webhook (đã che)">{ch.webhookMasked || '—'}</div>
        </div>
        <Switch on={!!ch.active} disabled={!!busy} onChange={onToggle} label={ch.active ? 'Đang bật' : 'Đang tắt'} />
      </div>
      <div className="qslk-chips">
        {contents.map(k => <span key={k} className="qslk-chip">{CONTENT_LABEL[k] || k}</span>)}
      </div>
      <div className="qslk-chips">
        {slots.map((s, i) => <span key={i} className="qslk-chip slot"><QsIcon name="clock" size={11} /> {dowShort(s.dow)} {s.time}</span>)}
      </div>
      <div className="qslk-meta">
        {err ? (
          <span className="qslk-st err" title={ch.lastError || ''}>Lỗi gửi: {ch.lastError || ch.lastStatus}</span>
        ) : (ch.lastSentAt ? <span className="qslk-st ok">Đã gửi {fmtWhen(ch.lastSentAt)}</span> : <span className="qslk-st">Chưa gửi lần nào</span>)}
        {err && ch.lastSentAt ? <span className="qslk-dim">Lần gửi gần nhất: {fmtWhen(ch.lastSentAt)}</span> : null}
        <span className="qslk-next">
          {ch.active
            ? (ch.nextRunAt ? <>Lần gửi tới: <b>{fmtNext(ch.nextRunAt)}</b></> : 'Lần gửi tới: —')
            : 'Đang tắt: không gửi tự động'}
        </span>
      </div>
      <div className="qslk-rg">
        <div className="qslk-rg-h">
          <span className="qslk-rg-l">Khoảng dữ liệu</span>
          <div className="qs-bd-seg qslk-seg" role="group" aria-label="Khoảng dữ liệu">
            <button type="button" className={custom ? '' : 'on'} aria-pressed={!custom} disabled={!!busy} onClick={() => setCustom(false)}>Từ lần gửi trước</button>
            <button type="button" className={custom ? 'on' : ''} aria-pressed={custom} disabled={!!busy} onClick={pickCustom}>Tự chọn</button>
          </div>
          {RANGE_PRESETS.map(([k, l]) => (
            <button key={k} type="button" className="qsa-btn ghost xs" disabled={!!busy}
              title={k === 'today' ? 'Từ 00:00 hôm nay tới bây giờ' : l + ' gần nhất tới bây giờ'} onClick={() => applyPreset(k)}>{l}</button>
          ))}
        </div>
        {custom && rg ? (
          // fieldset disabled khoá cả nút mở lịch của DatePicker (DatePicker không có prop disabled) khi đang chạy / gửi
          <fieldset className="qslk-rg-f" disabled={!!busy}>
            <span className="qslk-rg-k">Từ</span>
            <DatePicker value={rg.fd} max={maxDay} onChange={v => setR({ fd: v || '' })} ariaLabel="Ngày bắt đầu" className="qslk-rg-d" />
            <input type="time" className="qslk-rg-t" value={rg.ft} aria-label="Giờ bắt đầu" onChange={e => setR({ ft: e.target.value })} />
            <span className="qslk-rg-k">đến</span>
            <DatePicker value={rg.td} max={maxDay} onChange={v => setR({ td: v || '', live: false })} ariaLabel="Ngày kết thúc" className="qslk-rg-d" />
            <input type="time" className="qslk-rg-t" value={rg.tt} aria-label="Giờ kết thúc" onChange={e => setR({ tt: e.target.value, live: false })} />
            <button type="button" className="qsa-btn ghost xs" aria-pressed={!!rg.live} title="Kết thúc lúc bấm Chạy thử / Gửi ngay" onClick={toNow}>Bây giờ</button>
            <span className="qslk-dim">giờ VN, tối đa {MAX_RANGE_DAYS} ngày{rg.live ? ', kết thúc lúc bấm' : ''}</span>
          </fieldset>
        ) : null}
        {custom && rgErr ? <div className="qslk-err-t qslk-rg-n" role="alert">{rgErr}</div> : null}
        <div className="qslk-dim qslk-rg-n">
          {custom
            ? 'Gửi theo khoảng tự chọn không đổi mốc của lịch gửi: lần gửi tự động sau vẫn tính từ lần gửi trước.'
            : 'Lấy dữ liệu từ lần gửi thành công gần nhất (tối đa 7 ngày trước) tới lúc bấm.'}
        </div>
      </div>
      <div className="qslk-acts">
        <button type="button" className="qsa-btn xs" disabled={blocked} onClick={() => onPreview(range)}>
          <QsIcon name="eye" size={12} /> {busy === 'preview' ? 'Đang chạy…' : 'Chạy thử (không gửi)'}
        </button>
        <button type="button" className="qsa-btn blue xs" disabled={blocked} onClick={() => onSend(range)}>
          <QsIcon name="bell" size={12} /> {busy === 'send' ? 'Đang gửi…' : 'Gửi ngay'}
        </button>
        <span className="qsa-sp" />
        <button type="button" className="qsa-btn ghost xs" disabled={!!busy} onClick={onEdit}><QsIcon name="edit" size={12} /> Sửa</button>
        <button type="button" className="qsa-btn ghost xs danger" disabled={!!busy} onClick={onDelete}>
          <QsIcon name="trash" size={12} /> {busy === 'del' ? 'Đang xoá…' : 'Xoá'}
        </button>
      </div>
      {res ? <KetQua res={res} onClose={onCloseRes} /> : null}
    </div>
  )
}

function KetQua({ res, onClose }) {
  const closeBtn = <button type="button" className="qslk-x" title="Đóng" aria-label="Đóng" onClick={onClose}><QsIcon name="x" size={13} /></button>
  if (res.mode === 'error') {
    return <div className="qslk-res"><div className="qslk-res-h"><span className="qslk-err-t">{res.msg}</span>{closeBtn}</div></div>
  }
  const r = res.r || {}
  if (res.mode === 'send') {
    return (
      <div className="qslk-res">
        <div className="qslk-res-h">
          <b>Gửi ngay</b>
          <span className={`qslk-st ${r.ok ? 'ok' : 'err'}`}>{r.ok ? 'Đã gửi' + (r.sentAt ? ' ' + fmtWhen(r.sentAt) : '') : 'Gửi thất bại'}</span>
          {res.range
            ? <span>dữ liệu từ <b>{fmtFull(res.range.from)}</b> đến <b>{res.range.to ? fmtFull(res.range.to) : 'lúc gửi'}</b> (giờ VN, khoảng tự chọn)</span>
            : <span className="qslk-dim">dữ liệu từ lần gửi trước</span>}
          {closeBtn}
        </div>
        {!r.ok && r.error ? <div className="qslk-err">{String(r.error)}</div> : null}
      </div>
    )
  }
  const counts = r.counts && typeof r.counts === 'object' ? r.counts : {}
  const keys = sortContents(Object.keys(counts))
  return (
    <div className="qslk-res">
      <div className="qslk-res-h">
        <b>Chạy thử</b>
        <span>{r.from || r.to ? <>từ <b>{fmtFull(r.from)}</b> đến <b>{fmtFull(r.to)}</b> (giờ VN)</> : null}</span>
        {res.custom ? <span className="qslk-st">Khoảng tự chọn</span> : null}
        <span className="qslk-st">Không gửi Lark</span>
        {closeBtn}
      </div>
      {keys.length ? (
        <div className="qslk-sum">
          {keys.map(k => <div key={k} className="qslk-sumi"><b>{counts[k] == null ? 0 : counts[k]}</b><i>{CONTENT_LABEL[k] || k}</i></div>)}
        </div>
      ) : null}
      {r.text ? <pre className="qslk-text">{String(r.text)}</pre> : <div className="qslk-msg">Không có nội dung.</div>}
      {r.card ? (
        <details className="qslk-card-json">
          <summary>Thẻ Lark (JSON)</summary>
          <pre>{JSON.stringify(r.card, null, 2)}</pre>
        </details>
      ) : null}
    </div>
  )
}

function Switch({ on, disabled, onChange, label }) {
  return (
    <button type="button" role="switch" aria-checked={on} className={`qslk-sw${on ? ' on' : ''}`} disabled={disabled} onClick={onChange}
      title={on ? 'Bấm để tắt kênh' : 'Bấm để bật kênh'}>
      <span className="qslk-sw-b" /><span className="qslk-sw-l">{label}</span>
    </button>
  )
}

let slotSeq = 0
const mkSlot = (dow, time) => ({ dow: Number(dow) || 1, time: String(time || '09:00').slice(0, 5), k: ++slotSeq })

function ChannelForm({ ch, ctId, ctName, onClose, onSaved }) {
  const [name, setName] = useState(ch ? ch.name || '' : '')
  const [url, setUrl] = useState('')
  const [contents, setContents] = useState(ch && Array.isArray(ch.contents) ? ch.contents.slice() : [])
  const [slots, setSlots] = useState(() => (ch && Array.isArray(ch.schedule) && ch.schedule.length
    ? sortSlots(ch.schedule).map(s => mkSlot(s.dow, s.time))
    : [mkSlot(1, '09:00')]))
  const [active, setActive] = useState(ch ? !!ch.active : true)
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')
  const mountedRef = useRef(true)
  useEffect(() => { mountedRef.current = true; return () => { mountedRef.current = false } }, [])

  const toggleContent = k => setContents(a => (a.indexOf(k) >= 0 ? a.filter(x => x !== k) : a.concat([k])))
  const setSlot = (k, patch) => setSlots(a => a.map(s => (s.k === k ? { ...s, ...patch } : s)))
  const removeSlot = k => setSlots(a => a.filter(s => s.k !== k))
  function addSlot() {
    setSlots(a => {
      if (a.length >= MAX_SLOTS) return a
      const last = a[a.length - 1]
      return a.concat([last ? mkSlot(last.dow % 7 + 1, last.time) : mkSlot(1, '09:00')])
    })
  }
  const applyPreset = p => setSlots(p.map(x => mkSlot(x[0], x[1])))

  function validate() {
    if (!name.trim()) return 'Nhập tên kênh'
    const u = url.trim()
    if (!u) return 'Bắt buộc nhập Webhook URL của bot Lark'   // cả khi sửa kênh: máy chủ không trả lại link đầy đủ
    if (u && !HOOK_PREFIXES.some(p => u.indexOf(p) === 0 && u.length > p.length)) {
      return 'Webhook URL phải bắt đầu bằng ' + HOOK_PREFIXES[0] + ' hoặc ' + HOOK_PREFIXES[1]
    }
    if (!contents.length) return 'Chọn ít nhất 1 nội dung gửi'
    if (!slots.length) return 'Thêm ít nhất 1 buổi gửi'
    if (slots.length > MAX_SLOTS) return 'Tối đa ' + MAX_SLOTS + ' buổi / tuần'
    const seen = {}
    for (const s of slots) {
      if (!RE_TIME.test(s.time)) return 'Giờ gửi không hợp lệ (' + dowLong(s.dow) + '): nhập dạng HH:MM'
      const key = s.dow + ' ' + s.time
      if (seen[key]) return 'Buổi gửi bị trùng: ' + dowLong(s.dow) + ' ' + s.time
      seen[key] = 1
    }
    return ''
  }

  async function save(e) {
    if (e) e.preventDefault()
    if (saving) return
    const v = validate()
    if (v) { setErr(v); qsToast(v); return }
    setErr('')
    const body = {
      name: name.trim(),
      contents: sortContents(contents),
      schedule: sortSlots(slots).map(s => ({ dow: s.dow, time: s.time })),
      active,
    }
    body.webhookUrl = url.trim()
    setSaving(true)
    try {
      const r = ch ? await updateLarkChannel(ch.id, body) : await createLarkChannel({ companyId: ctId, ...body })
      qsToast(ch ? 'Đã lưu kênh "' + body.name + '"' : 'Đã thêm kênh "' + body.name + '"')
      if (mountedRef.current) onSaved(r, !ch)
    } catch (ex) {
      qsToast('Lỗi: ' + ex.message)
      if (mountedRef.current) setErr(ex.message)
    } finally {
      if (mountedRef.current) setSaving(false)
    }
  }

  return (
    <form className="qslk-form" onSubmit={save} noValidate>
      <div className="qslk-form-h">
        <b>{ch ? 'Sửa kênh' : 'Thêm kênh'}</b>{ctName ? <span className="qslk-dim"> · {ctName}</span> : null}
        <span className="qsa-sp" />
        <button type="button" className="qslk-x" title="Đóng" aria-label="Đóng" onClick={onClose}><QsIcon name="x" size={14} /></button>
      </div>

      <div className="qslk-grid">
        <label className="qslk-f">
          <span>Tên kênh</span>
          <input type="text" value={name} maxLength={120} placeholder="Vd: Nhóm Kinh doanh" onChange={e => setName(e.target.value)} />
        </label>
        <label className="qslk-f">
          <span>Webhook URL <b className="qslk-req" title="Bắt buộc">*</b></span>
          <input type="url" value={url} required autoComplete="off" spellCheck={false}
            placeholder="https://open.larksuite.com/open-apis/bot/v2/hook/…" onChange={e => setUrl(e.target.value)} />
        </label>
      </div>

      <div className="qslk-sec">
        <div className="qslk-sec-t">Nội dung gửi</div>
        <div className="qslk-checks">
          {LARK_CONTENTS.map(([k, l]) => (
            <label key={k} className={`qslk-ck${contents.indexOf(k) >= 0 ? ' on' : ''}`}>
              <input type="checkbox" checked={contents.indexOf(k) >= 0} onChange={() => toggleContent(k)} /> {l}
            </label>
          ))}
        </div>
      </div>

      <div className="qslk-sec">
        <div className="qslk-sec-t">Lịch gửi (giờ Việt Nam)</div>
        <div className="qslk-presets">
          <span className="qslk-dim">Mẫu nhanh:</span>
          {PRESETS.map(([l, p]) => <button key={l} type="button" className="qsa-btn ghost xs" onClick={() => applyPreset(p)}>{l}</button>)}
        </div>
        <div className="qslk-slots">
          {slots.map(s => (
            <div key={s.k} className="qslk-slot">
              <select value={s.dow} aria-label="Thứ" onChange={e => setSlot(s.k, { dow: Number(e.target.value) })}>
                {DOWS.map(d => <option key={d} value={d}>{dowLong(d)}</option>)}
              </select>
              <input type="time" value={s.time} aria-label="Giờ" onChange={e => setSlot(s.k, { time: e.target.value })} />
              <button type="button" className="qslk-x" title="Bỏ buổi này" aria-label="Bỏ buổi này" onClick={() => removeSlot(s.k)}>
                <QsIcon name="trash" size={13} />
              </button>
            </div>
          ))}
        </div>
        <div className="qslk-slot-f">
          <button type="button" className="qsa-btn ghost xs" disabled={slots.length >= MAX_SLOTS} onClick={addSlot}>
            <QsIcon name="plus" size={12} /> Thêm buổi
          </button>
          <span className="qslk-dim">{slots.length}/{MAX_SLOTS}</span>
        </div>
        <div className="qslk-summary">{slotSummary(slots.filter(s => RE_TIME.test(s.time)))}</div>
      </div>

      <div className="qslk-form-f">
        <Switch on={active} disabled={saving} onChange={() => setActive(v => !v)} label={active ? 'Bật (gửi theo lịch)' : 'Tắt (không gửi tự động)'} />
        <span className="qsa-sp" />
        {err ? <span className="qslk-err-t" role="alert">{err}</span> : null}
        <button type="button" className="qsa-btn sm" disabled={saving} onClick={onClose}>Huỷ</button>
        <button type="submit" className="qsa-btn blue sm" disabled={saving}><QsIcon name="check" size={14} /> {saving ? 'Đang lưu…' : 'Lưu kênh'}</button>
      </div>
    </form>
  )
}
