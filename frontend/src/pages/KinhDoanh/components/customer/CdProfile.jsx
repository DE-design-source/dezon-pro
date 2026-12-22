import { useEffect, useState } from 'react'
import { useKdMap, saveKdOptions, useTenNguon } from '../ShortlistSelect'
import { fmtTy, sourceColor, boqOf } from '../../utils'
import { mediaUrl } from '../../../QS/api/files'
import { AttThumb } from '../AttachBox'
import { safeUrl_ } from '../../../QS/lib/format'
import { fmtM } from '../LandCertFields'
import DatePicker from '../../../../components/ui/DatePicker'
import { HANDOFF_CONFIG } from '../../../../data/kinhDoanhData'
import './profile2.css'
import RichNote from '../RichNote'
import ScopeBlock from './ScopeBlock'

/* Khối "Hồ sơ khách hàng" dạng 2 trang (lưới tự xuống dòng):
   Trang 1 = ô số liệu dự án, hạng mục, liên hệ (SĐT / email che bớt, bấm Hiện / Ẩn), các trường của khách Phòng KD Dự Án,
   Ngày tạo sửa tại chỗ, link Google Maps (geo.map); Trang 2 (luôn hiện) = "Tài liệu & ghi chú"
   (BOQ, Concept, Ghi chú nội bộ, hình / tệp đính kèm, mã dự án QS, báo giá, ngày chốt, đối tác, bàn giao). */
const fmtD = iso => { const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(iso || '')); return m ? m[3] + '/' + m[2] + '/' + m[1] : '' }
const todayIso = () => { const d = new Date(); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0') }
const fmtVnd = n => Math.round(Number(n) || 0).toLocaleString('vi-VN') + ' đ'
const fmtAt = v => { const d = new Date(v); return isNaN(d) ? String(v || '') : d.toLocaleString('vi-VN') }
const parts = s => String(s || '').split(/(\s*[,;]\s*)/)
/* 098 *** ** 45: giữ 3 số đầu + 2 số cuối của từng số */
function maskPhone(s) {
  return parts(s).map((p, k) => {
    if (k % 2) return p
    const n = (p.match(/\d/g) || []).length
    let i = 0
    return p.replace(/\d/g, d => { const j = i++; return j < 3 || j >= n - 2 ? d : '*' })
  }).join('')
}
function maskEmail(s) {
  return parts(s).map((p, k) => {
    if (k % 2) return p
    const m = /^([^@\s]{0,2})[^@\s]*(@\S+)$/.exec(p.trim())
    return m ? m[1] + '•••••' + m[2] : p
  }).join('')
}
/* Nguồn "Facebook - KienPhong" -> nhãn Facebook + chi tiết KienPhong; không có dấu tách -> chỉ chi tiết */
function splitSource(s) {
  const m = /^(.+?)\s*(?:-|–|:|\/)\s*(.+)$/.exec(String(s || '').trim())
  return m ? { tag: m[1], detail: m[2] } : { tag: '', detail: String(s || '').trim() }
}
/* Mã trạng thái bàn giao (HANDOFF_CONFIG: pendingStatus / selfStatus) -> chữ; mã lạ thì ẩn dòng Bàn giao */
function handoffText(h) {
  if (!h || !h.status) return ''
  const cfg = HANDOFF_CONFIG[h.stage || h.stageKey]
  if (h.status === 'pending-qs' || h.status === 'pending-handoff') {
    return 'Đang chờ Phòng ' + (h.dept || (cfg && cfg.dept) || '') + ' xác nhận' + (h.requestedAt ? ' - hẹn ' + fmtAt(h.requestedAt) : '') + (h.assignee ? ' - ' + h.assignee : '')
  }
  if (h.status === 'self-quoted') return (cfg && cfg.selfLabel) || 'Phòng KD tự đề xuất báo giá'
  return ''
}
/* Link Google Maps / Facebook: chỉ nhận http(s), còn lại (javascript: ...) bỏ */
const mapHref = u => { const s = String(u || '').trim(); return /^https?:\/\/\S+$/i.test(s) && safeUrl_(s) !== '#' ? s : '' }
const Ic = ({ d, size = 14 }) => <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d={d} /></svg>
const FILE_IC = 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6'
const PEN = 'M4 20h4L19 9l-4-4L4 16v4M13.5 6.5l4 4'
const PIN = 'M12 22s7-6.2 7-12a7 7 0 0 0-14 0c0 5.8 7 12 7 12zM12 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z'
const COPY = 'M9 9h11v11H9zM5 15H4V4h11v1'
const CHECK = 'M20 6 9 17l-5-5'
const FB = 'M18 2h-3a5 5 0 0 0-5 5v3H7v4h3v8h4v-8h3l1-4h-4V7a1 1 0 0 1 1-1h3z'
/* link hiện gọn: bỏ http(s):// và www., giải mã %XX cho dễ đọc (href vẫn giữ link gốc) */
const shortUrl = u => {
  let t = String(u).replace(/^https?:\/\//i, '').replace(/^www\./i, '').replace(/\/$/, '')
  try { t = decodeURIComponent(t.replace(/\+/g, ' ')) } catch { /* link lỗi mã %: giữ nguyên */ }
  return t
}
/* chép chữ vào bộ nhớ tạm (trình duyệt cũ / không có quyền: dùng ô ẩn) */
function copyText(t) {
  if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(t)
  return new Promise((ok, fail) => {
    const ta = document.createElement('textarea')
    ta.value = t; ta.setAttribute('readonly', ''); ta.style.position = 'fixed'; ta.style.opacity = '0'
    document.body.appendChild(ta); ta.select()
    try { document.execCommand('copy') ? ok() : fail(new Error('copy')) } catch (e) { fail(e) } finally { document.body.removeChild(ta) }
  })
}
/* Link mở tab mới: mặc định 1 dòng "..." (rê chuột xem đủ), bấm Hiện để xem đủ link (xuống dòng), Ẩn để thu lại; + nút chép link */
function LinkRow({ url, icon, label, copy }) {
  const [done, setDone] = useState(0)    // 1 = đã chép, -1 = chép lỗi
  const [full, setFull] = useState(false)
  useEffect(() => { if (!done) return undefined; const t = setTimeout(() => setDone(0), 1800); return () => clearTimeout(t) }, [done])
  return (
    <span className={'pf2-link' + (full ? ' full' : '')}>
      <a className="pf2-map" href={url} target="_blank" rel="noopener noreferrer" title={url}><Ic d={icon} size={13} /><span>{shortUrl(url)}</span></a>
      {copy && (
        <button type="button" className={'pf2-copy' + (done > 0 ? ' ok' : '')} aria-label={'Chép ' + label}
          title={done > 0 ? 'Đã chép' : done < 0 ? 'Không chép được, bấm giữ link để chép' : 'Chép ' + label}
          onClick={() => copyText(url).then(() => setDone(1), () => setDone(-1))}>
          <Ic d={done > 0 ? CHECK : COPY} size={13} />
        </button>
      )}
      <button type="button" className="cd-reveal" aria-expanded={full} onClick={() => setFull(v => !v)}>{full ? 'Ẩn' : 'Hiện'}</button>
    </span>
  )
}

function Row({ k, children }) {
  return <div className="cd-row"><span>{k}</span><span className="cd-row-v">{children}</span></div>
}

/* readOnly (N21: không có quyền Sửa ở Kinh doanh > Pipeline): ẩn nút Sửa, công tắc Xác nhận Lead chỉ xem */
export default function CdProfile({ lead: l, me, onEdit, onSetCreated, onPatch, readOnly }) {
  const [reveal, setReveal] = useState({})
  const [suaNgay, setSuaNgay] = useState(false)
  const geoMap = useKdMap('geo')
  const investorMap = useKdMap('investor')
  const cdtMap = useKdMap('cdtContact')
  const attachMap = useKdMap('attach')
  const timelineMap = useKdMap('timeline')
  const landMap = useKdMap('land')   // thông số đất đọc từ sổ đỏ / gõ tay {area, dai, rong, plotNo, mapSheet, purpose, shapeNote, src}
  const tenNguon = useTenNguon()
  const verifiedMap = useKdMap('verified')   // xác nhận Lead có nhu cầu, liên hệ được: { mã khách: { by, at } } (kdOptions, lưu database)
  if (!l) return null
  const id = String(l.id)
  const geo = geoMap[id] || {}
  const tl = timelineMap[id] || {}
  const land = landMap[id] || {}
  const att = attachMap[id] || {}
  const imgs = att.img || [], files = att.file || [], soImgs = att.so || []
  const src = splitSource(tenNguon(l.source))
  const sc = src.tag ? sourceColor(src.tag) : null
  const region = geo.tinh || geo.kv || ''
  const mapUrl = mapHref(geo.map)
  const fbUrl = mapHref(geo.fb)
  const tiles = [
    { k: 'Loại hình dự án', v: l.projectType || l.type || '—' },
    { k: 'Doanh số dự kiến', v: l.value > 0 ? fmtTy(l.value) : '—', acc: true },
    { k: 'Khởi công dự kiến', v: tl.start ? fmtD(tl.start) : '—' },
    { k: 'Diện tích / Quy mô', v: l.scale || '—' },
    { k: 'Khu vực', v: region || '—', sub: geo.tinh && geo.kv ? geo.kv : '', sm: true },
    { k: 'Nguồn', tag: src.tag, v: src.detail || '—', sm: true },
  ]
  const secret = (key, label, full, masked) => {
    if (!full) return <Row k={label}>—</Row>
    const shown = !!reveal[key]
    return (
      <Row k={label}>
        <b>{shown ? full : masked}</b>
        <button type="button" className="cd-reveal" onClick={() => setReveal(r => ({ ...r, [key]: !shown }))}>{shown ? 'Ẩn' : 'Hiện'}</button>
      </Row>
    )
  }
  const cdt = cdtMap[id] || {}
  const q = l.quote
  const hText = handoffText(l.handoff)
  const docCount = (l.boqFile ? 1 : 0) + (l.concept ? 1 : 0) + (l.notes ? 1 : 0) + imgs.length + files.length + soImgs.length
  return (
    <section className="cd-card cd-profile">
      <div className="cd-card-h">
        <span className="cd-card-t">Hồ sơ khách hàng</span>
        {(() => {
          const v = verifiedMap[String(l.id)]
          const on = !!v
          const flip = () => {
            if (readOnly) return
            if (on && !window.confirm('Bỏ xác nhận "Lead có nhu cầu, liên hệ được"' + (v.by ? ' (do ' + v.by + ' xác nhận)' : '') + '?')) return
            const m = { ...verifiedMap }
            if (on) delete m[String(l.id)]
            else m[String(l.id)] = { by: String(me || '').trim() || 'Không rõ', at: new Date().toISOString() }
            saveKdOptions('verified', m)
          }
          const when = on && v.at ? new Date(v.at).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit', year: 'numeric' }) : ''
          return (
            <span className={'pf2-vf' + (on ? ' on' : '')}>
              <button type="button" role="switch" aria-checked={on} className="pf2-sw" onClick={flip} disabled={readOnly}
                title={on ? 'Bỏ xác nhận Lead có nhu cầu, liên hệ được' : 'Gạt để xác nhận Lead có nhu cầu, liên hệ được'}><i /></button>
              {on
                ? <span className="pf2-vf-t" title={'Đã xác nhận Lead có nhu cầu, liên hệ được - bởi ' + (v.by || '') + (when ? ' lúc ' + when : '')}><b>✓</b> Đã xác nhận</span>
                : null}
              {on && v.by ? <em className="pf2-vf-by" title={'Người xác nhận: ' + v.by}>· {v.by}</em> : null}
              {on ? null
                : <span className="pf2-vf-t off" title="Gạt để xác nhận Lead có nhu cầu, liên hệ được">Xác nhận Lead</span>}
            </span>
          )
        })()}
        <span className="cd-fold-sp" />
        {onEdit && <button type="button" className="cd-btn sm pf2-edit" onClick={onEdit} title="Sửa thông tin khách hàng"><Ic d={PEN} size={12} /><span>Sửa</span></button>}
      </div>
      <div className="pf2-body">
      <div className="pf2-page">
      <div className="cd-tiles">
        {tiles.map(t => (
          <div key={t.k} className="cd-tile">
            <span className="cd-tile-k">{t.k}{t.tag && <span className="cd-src-tag" style={sc ? { color: sc.color, borderColor: sc.color } : null}>{t.tag}</span>}</span>
            <span className={'cd-tile-v' + (t.acc ? ' acc' : '') + (t.sm || String(t.v).length > 16 ? ' long' : '')}>{t.v}</span>
            {t.sub && <span className="cd-tile-sub">{t.sub}</span>}
          </div>
        ))}
      </div>
      {l.categories?.length > 0 && <div className="cd-chips">{l.categories.map(c => <span key={c}>{c}</span>)}</div>}
      <ScopeBlock lead={l} readOnly={readOnly} onPatch={onPatch} />
      <div className="cd-rows">
        {/* khách Phòng KD Dự Án: Chủ đầu tư -> Người phụ trách (= tên khách) -> Chức vụ -> Phòng ban phụ trách, đều bên CĐT */}
        {l.dept === 'du-an' ? (
          <>
            <Row k="Chủ đầu tư">{investorMap[id] || '—'}</Row>
            <Row k="Người phụ trách">{l.name || '—'}</Row>
            <Row k="Chức vụ">{cdt.role || '—'}</Row>
            <Row k="Phòng ban">{cdt.dept || '—'}</Row>
          </>
        ) : <Row k="Tên KH">{l.name || '—'}</Row>}
        {secret('phone', 'Điện thoại', l.phone, maskPhone(l.phone))}
        {secret('email', 'Email', l.email, maskEmail(l.email))}
        <Row k="Địa chỉ">{l.address || '—'}</Row>
        <Row k="Google Maps">{mapUrl ? <LinkRow url={mapUrl} icon={PIN} label="link Google Maps" copy /> : '—'}</Row>
        <Row k="Facebook">{fbUrl ? <LinkRow url={fbUrl} icon={FB} label="link Facebook" copy /> : '—'}</Row>
        <Row k="Diện tích đất">{land.area ? fmtM(land.area) + ' m²' : '—'}{land.area && land.src === 'ai' ? <em className="pf2-ai" title="AI đọc từ ảnh sổ đỏ / ghi chú">AI</em> : null}</Row>
        <Row k="Dài × rộng">{land.dai || land.rong ? [land.dai ? fmtM(land.dai) : '?', land.rong ? fmtM(land.rong) : '?'].join(' × ') + ' m' : '—'}{(land.dai || land.rong) && land.src === 'ai' ? <em className="pf2-ai" title="AI đọc từ ảnh sổ đỏ / ghi chú">AI</em> : null}</Row>
        <Row k="Tỉnh thành">{[geo.kv, geo.tinh].filter(Boolean).join(' · ') || '—'}</Row>
        <Row k="Hoàn công">{tl.end ? fmtD(tl.end) : '—'}</Row>
        <Row k="Ngày tạo">
          {suaNgay && onSetCreated ? (
            <span className="cd-ngay">
              <DatePicker value={l.createdAt || ''} max={todayIso()} ariaLabel="Ngày tạo" onChange={d => { if (d) onSetCreated(d); setSuaNgay(false) }} />
              <button type="button" className="cd-icon-btn" title="Huỷ" aria-label="Huỷ sửa ngày tạo" onClick={() => setSuaNgay(false)}>×</button>
            </span>
          ) : (
            <>
              {fmtD(l.createdAt) || '—'}
              {onSetCreated && <button type="button" className="cd-btn sm pf2-edit" title="Sửa ngày tạo" aria-label="Sửa ngày tạo" onClick={() => setSuaNgay(true)}><Ic d={PEN} size={12} /><span>Sửa</span></button>}
            </>
          )}
        </Row>
      </div>
      </div>
      <aside className="cd-docs-side pf2-page" aria-label="Tài liệu & ghi chú">
          <div className="cd-docs-h">
            <span>Tài liệu & ghi chú{docCount ? ' (' + docCount + ')' : ''}</span>
          </div>
          <div className="cd-fold-b">
            {l.maDA && <Row k="Mã dự án QS"><b className="cd-mono" title="Dự án QS gắn với khách hàng">{l.maDA}</b></Row>}
            {q && (
              <Row k="Báo giá">
                {/* an + ban 0: báo giá có dòng bị ẩn giá theo người tạo, không hiện "Bán 0" */}
                <span className="cd-quote">Bán <b title={q.an && !Number(q.ban) ? 'Có dòng bị ẩn giá, không tính được tổng' : undefined}>{q.an && !Number(q.ban) ? '-' : fmtVnd(q.ban)}</b>{!q.an && <> · Vốn <b>{fmtVnd(q.von)}</b></>} · {Number(q.soDong) || 0} dòng</span>
              </Row>
            )}
            {l.wonAt && <Row k="Ngày chốt">{fmtD(l.wonAt)}</Row>}
            {l.partner && <Row k="Đối tác"><span className="cd-pri">Có chuyển giao đối tác ngoài</span></Row>}
            {hText && <Row k="Bàn giao"><span className="cd-gold">{hText}</span></Row>}
            {l.boqFile && (() => { const b = boqOf(l.boqFile); return b.url
              ? <a className="cd-file" href={mediaUrl(b.url)} target="_blank" rel="noopener noreferrer" title="Mở file BOQ"><Ic d={FILE_IC} /><span>{b.name}</span></a>
              : <div className="cd-file" title="Bản cũ chỉ lưu tên file (mô phỏng), chưa có file thật - Sửa > Nâng cao > BOQ để tải file lên"><Ic d={FILE_IC} /><span>{b.name} <em style={{ fontStyle: 'normal', fontWeight: 500, color: 'var(--cd-danger, #D92D20)' }}>· chưa tải file</em></span></div> })()}
            {l.concept && <p className="cd-note"><b>Concept:</b> {l.concept}</p>}
            <div className="cd-note-block">
              <div className="cd-note-h">Ghi chú nội bộ: chỉ giữ ý không có ô riêng</div>
              {l.notes ? <div className="cd-note"><RichNote text={l.notes} /></div> : <em className="cd-none">Chưa có ghi chú</em>}
              <div className="cd-note-foot">Không chép lại ngân sách, diện tích, ngày khởi công (đã có ô)</div>
            </div>
            {!l.boqFile && !l.concept && !l.notes && <em className="cd-none">Chưa có BOQ, concept hay ghi chú</em>}
            <div className="pf2-grp">
              <div className="cd-sub-t">Ảnh sổ đỏ{soImgs.length ? ' (' + soImgs.length + ')' : ''}</div>
              {soImgs.length ? (
                <div className="cd-imgs pf2-so">{soImgs.map((it, i) => <a key={i} href={mediaUrl(it.url)} target="_blank" rel="noopener noreferrer" title={it.name}><img src={mediaUrl(it.url)} alt={it.name} /></a>)}</div>
              ) : <em className="cd-none">Chưa có ảnh sổ đỏ</em>}
              {(land.plotNo || land.mapSheet || land.purpose || land.shapeNote) && (
                <div className="pf2-land">{[land.plotNo ? 'Thửa ' + land.plotNo : '', land.mapSheet ? 'tờ bản đồ ' + land.mapSheet : '', land.purpose || '', land.shapeNote || ''].filter(Boolean).join(' · ')}</div>
              )}
            </div>
            <div className="pf2-grp">
              <div className="cd-sub-t">Hình đính kèm{imgs.length ? ' (' + imgs.length + ')' : ''}</div>
              {imgs.length ? (
                <div className="cd-imgs">{imgs.map((it, i) => <a key={i} href={mediaUrl(it.url)} target="_blank" rel="noopener noreferrer" title={it.name}><AttThumb it={it}/></a>)}</div>
              ) : <em className="cd-none">Chưa có hình</em>}
            </div>
            <div className="pf2-grp">
              <div className="cd-sub-t">Tệp đính kèm{files.length ? ' (' + files.length + ')' : ''}</div>
              {files.length ? files.map((it, i) => (
                <a key={i} className="cd-file" href={mediaUrl(it.url)} target="_blank" rel="noopener noreferrer" title={it.name}><Ic d={FILE_IC} /><span>{it.name}</span></a>
              )) : <em className="cd-none">Chưa có tệp</em>}
            </div>
            {onEdit && <button type="button" className="cd-btn sm cd-fold-edit" onClick={onEdit}><Ic d={PEN} size={12} />Sửa / thêm tài liệu</button>}
          </div>
      </aside>
      </div>
    </section>
  )
}
