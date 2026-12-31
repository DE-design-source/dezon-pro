import { useCallback, useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { NAV_BOTTOM, NAV_MAIN } from '../../data/navigation'
import { PRIO_COLOR, PRIO_LABEL, TICKET_CATEGORIES } from '../../data/itData'
import { addReport, loadReports, loadAssigned, loadStaff, subscribeReports, isLoggedIn, reportErrorText, dataUrlBytes, MAX_IMAGE_BYTES } from '../../services/itTicketService'
import { useWorkSession } from '../../services/workSession'
import { useAccess } from '../../services/accessService'
import { linkPath } from '../../services/companyPath'
import { viewAsPending_ } from '../../pages/QS/state/store'
import { mediaUrl } from '../../pages/QS/api/files'
import TicketComments from '../../pages/IT/components/TicketComments'
import { DescText, TicketGallery, TicketImageViewer, cleanDesc } from '../../pages/IT/components/TicketPane'
import { avColor, initials } from '../../pages/IT/components/ticketView'
import BugAssignee from './BugAssignee'
import { SplitHandle, useColumnSplit } from './ColumnSplitHandle'
import './BugReport.css'

/* Báo lỗi gửi phòng IT (mở từ Dezbot): chụp màn hình -> vẽ đánh dấu -> viết lỗi + mô tả -> gửi (POST /api/v1/it/tickets).
   Phiếu hiện ở Bảng điều khiển IT; người báo xem tiến độ ở tab "Đã gửi" (đọc từ máy chủ, hỏi lại 30 s khi hộp mở).
   Tab "Được giao cho tôi": phiếu có tên mình trong vai trò (người sửa lỗi), xem chi tiết ngay trong hộp - người không có quyền IT
   không vào được trang /it nên thông báo it_* của họ mở hộp này (BugReportHost). */
const MAX_W = 2880   // giữ gần độ phân giải gốc (màn 2K / Retina) để ảnh sắc nét khi phòng IT phóng to
const COLORS = ['#E5483B', '#F59E0B', '#16A34A', '#2E7DD6', '#111827']
const TOOLS = [['select', 'Chọn / di chuyển / sửa chữ (V) - Shift để chọn nhiều, bấm đúp chữ để sửa'],['rect', 'Khung (R)'], ['arrow', 'Mũi tên (A)'], ['curve', 'Mũi tên uốn A -> B, kéo 2 nút giữa để uốn (C)'], ['taper', 'Mũi tên to dần: đuôi nhỏ, đầu to để nhấn mạnh (B); chọn rồi kéo nút xanh ở đuôi / cánh đầu để chỉnh độ to'], ['pen', 'Bút (P)'], ['text', 'Chữ (T)']]
const PRIOS = ['low', 'medium', 'high', 'urgent']
const STEPS = ['Đã gửi', 'IT tiếp nhận', 'Đang xử lý', 'Hoàn thành']

/* Bước hiện tại của phiếu (0..3) theo trạng thái IT cập nhật */
export function reportStep(t) {
  if (t.status === 'hoanthanh') return 3
  if (t.status === 'dangxuly' || t.status === 'chodoi') return 2
  return t.received ? 1 : 0
}

function loadImage(src) {
  return new Promise((res, rej) => { const im = new Image(); im.onload = () => res(im); im.onerror = rej; im.src = src })
}
/* Ảnh làm việc: tối đa MAX_W px ngang, PNG (không mất nét khi vẽ đè); lúc gửi mới nén JPEG */
function shrink(source, w, h) {
  const k = Math.min(1, MAX_W / w)
  const c = document.createElement('canvas')
  c.width = Math.round(w * k); c.height = Math.round(h * k)
  const ctx = c.getContext('2d')
  ctx.imageSmoothingEnabled = true; ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(source, 0, 0, c.width, c.height)
  return c.toDataURL('image/png')
}
/* Chụp tab hiện tại bằng Screen Capture API của trình duyệt (trình duyệt hỏi quyền chọn tab).
   Xin khung hình theo độ phân giải thật của màn hình (x devicePixelRatio) để ảnh không bị mờ */
async function captureScreen() {
  const dpr = window.devicePixelRatio || 1
  const vc = { displaySurface: 'browser', width: { ideal: Math.round(window.screen.width * dpr) }, height: { ideal: Math.round(window.screen.height * dpr) }, frameRate: { ideal: 5 } }
  const stream = await navigator.mediaDevices.getDisplayMedia({ video: vc, audio: false, preferCurrentTab: true, selfBrowserSurface: 'include' })
  try {
    const video = document.createElement('video')
    video.srcObject = stream; video.muted = true
    await video.play()
    await new Promise(r => setTimeout(r, 350)) // chờ thanh "đang chia sẻ" của trình duyệt ẩn đi
    return shrink(video, video.videoWidth, video.videoHeight)
  } finally { stream.getTracks().forEach(t => t.stop()) }
}

/* s.w = độ dày nét (thanh kéo cỡ nét, px hiển thị); chữ to theo nét: cỡ chữ = 5 x nét */
const DEF_W = 4

/* Mũi tên uốn: đường cong bậc 3 từ A (x1,y1) tới B (x2,y2), đi qua 2 nút uốn c1 (t = 1/3) và c2 (t = 2/3) */
function curvePts(s, n = 72) {
  const r1x = 27 * s.c1x - 8 * s.x1 - s.x2, r1y = 27 * s.c1y - 8 * s.y1 - s.y2
  const r2x = 27 * s.c2x - s.x1 - 8 * s.x2, r2y = 27 * s.c2y - s.y1 - 8 * s.y2
  const ax = (2 * r1x - r2x) / 18, ay = (2 * r1y - r2y) / 18, bx = (2 * r2x - r1x) / 18, by = (2 * r2y - r1y) / 18
  const out = []
  for (let i = 0; i <= n; i++) {
    const t = i / n, u = 1 - t
    out.push([u * u * u * s.x1 + 3 * u * u * t * ax + 3 * u * t * t * bx + t * t * t * s.x2, u * u * u * s.y1 + 3 * u * u * t * ay + 3 * u * t * t * by + t * t * t * s.y2])
  }
  return out
}
/* Lúc vẽ: dáng chữ S mặc định (ngoằn ngoèo) theo hướng kéo A -> B */
function bendCurve(d) {
  const dx = d.x2 - d.x1, dy = d.y2 - d.y1, off = 0.14
  d.c1x = d.x1 + dx / 3 - dy * off; d.c1y = d.y1 + dy / 3 + dx * off
  d.c2x = d.x1 + dx * 2 / 3 + dy * off; d.c2y = d.y1 + dy * 2 / 3 - dx * off
  return d
}
function drawHead(ctx, tx, ty, a, h) {
  ctx.beginPath(); ctx.moveTo(tx, ty)
  ctx.lineTo(tx - h * Math.cos(a - 0.45), ty - h * Math.sin(a - 0.45))
  ctx.lineTo(tx - h * Math.cos(a + 0.45), ty - h * Math.sin(a + 0.45))
  ctx.closePath(); ctx.fill()
}

/* Mũi tên to dần (MarkUp 2026-11-16 18:59): đuôi rộng tw, thân loe dần tới cổ, đầu tam giác rộng hw (px của khung vẽ).
   Trả các điểm của đa giác + điểm cổ để vẽ / bắt chuột / đặt nút chỉnh */
function taperGeo(s) {
  const dx = s.x2 - s.x1, dy = s.y2 - s.y1, L = Math.hypot(dx, dy) || 1
  const ux = dx / L, uy = dy / L, px = -uy, py = ux
  const hw = s.hw || 30, tw = s.tw != null ? s.tw : 4
  const hl = Math.min(hw * 1.05, L * 0.6), bw = Math.max(tw, hw * 0.42)
  const nx = s.x2 - ux * hl, ny = s.y2 - uy * hl
  const P = (x, y, w) => [x + px * w / 2, y + py * w / 2]
  const M = (x, y, w) => [x - px * w / 2, y - py * w / 2]
  return { ux, uy, px, py, nx, ny, hw, tw, poly: [P(s.x1, s.y1, tw), P(nx, ny, bw), P(nx, ny, hw), [s.x2, s.y2], M(nx, ny, hw), M(nx, ny, bw), M(s.x1, s.y1, tw)] }
}
const textFs = (s, k) => Math.round(Math.max(14, (s.w || DEF_W) * 5) * k)
/* Hộp bao của chữ (gồm nền trắng đệm quanh chữ) - đo bằng canvas riêng theo đúng font lúc vẽ */
let measureCtx = null
function textBox(s, k) {
  if (!measureCtx) measureCtx = document.createElement('canvas').getContext('2d')
  const fs = textFs(s, k), p = fs * 0.25
  measureCtx.font = `600 ${fs}px system-ui, sans-serif`
  const tw = measureCtx.measureText(s.text || '').width
  return { x1: s.x1 - p, y1: s.y1 - p, x2: s.x1 + tw + p, y2: s.y1 + fs + p }
}
/* Hộp bao của mọi loại nét (vẽ khung chọn nét đứt) */
function shapeBox(s, k) {
  if (s.type === 'text') return textBox(s, k)
  const pts = s.type === 'pen' ? s.pts : s.type === 'curve' ? curvePts(s, 48) : s.type === 'taper' ? taperGeo(s).poly : [[s.x1, s.y1], [s.x2, s.y2]]
  const xs = pts.map(q => q[0]), ys = pts.map(q => q[1])
  return { x1: Math.min(...xs), y1: Math.min(...ys), x2: Math.max(...xs), y2: Math.max(...ys) }
}
function drawSelBox(ctx, s, k) {
  const b = shapeBox(s, k), pad = (s.type === 'text' ? 3 : 6 + (s.w || DEF_W) / 2) * k
  ctx.save()
  ctx.strokeStyle = COLORS[3]; ctx.lineWidth = 1.5 * k; ctx.setLineDash([6 * k, 4 * k])
  ctx.strokeRect(b.x1 - pad, b.y1 - pad, b.x2 - b.x1 + pad * 2, b.y2 - b.y1 + pad * 2)
  ctx.restore()
}
function drawShape(ctx, s, k) {
  const w = (s.w || DEF_W) * k
  ctx.strokeStyle = s.color; ctx.fillStyle = s.color
  ctx.lineWidth = w; ctx.lineCap = 'round'; ctx.lineJoin = 'round'
  if (s.type === 'curve') {
    const pts = curvePts(s), h = Math.max(12 * k, w * 4)
    // cắt thân ở gốc đầu mũi tên; hướng đầu mũi tên = hướng đoạn cuối đường cong
    let j = pts.length - 1
    while (j > 0 && Math.hypot(s.x2 - pts[j][0], s.y2 - pts[j][1]) < h * 0.8) j--
    ctx.beginPath(); ctx.moveTo(pts[0][0], pts[0][1])
    for (let i = 1; i <= j; i++) ctx.lineTo(pts[i][0], pts[i][1])
    ctx.stroke()
    drawHead(ctx, s.x2, s.y2, Math.atan2(s.y2 - pts[j][1], s.x2 - pts[j][0]), h)
  }
  if (s.type === 'taper') {
    const g = taperGeo(s)
    ctx.beginPath(); g.poly.forEach(([x, y], i) => (i ? ctx.lineTo(x, y) : ctx.moveTo(x, y))); ctx.closePath()
    ctx.lineWidth = 1.5 * k; ctx.fill(); ctx.stroke()
  }
  if (s.type === 'rect') ctx.strokeRect(Math.min(s.x1, s.x2), Math.min(s.y1, s.y2), Math.abs(s.x2 - s.x1), Math.abs(s.y2 - s.y1))
  if (s.type === 'pen' && s.pts.length) { ctx.beginPath(); ctx.moveTo(s.pts[0][0], s.pts[0][1]); s.pts.forEach(p => ctx.lineTo(p[0], p[1])); ctx.stroke() }
  if (s.type === 'arrow') {
    const a = Math.atan2(s.y2 - s.y1, s.x2 - s.x1), h = Math.max(12 * k, w * 4)
    // thân dừng ở gốc đầu mũi tên để đầu nhọn không bị nét tròn che
    const bx = s.x2 - h * 0.8 * Math.cos(a), by = s.y2 - h * 0.8 * Math.sin(a)
    ctx.beginPath(); ctx.moveTo(s.x1, s.y1); ctx.lineTo(bx, by); ctx.stroke()
    ctx.beginPath(); ctx.moveTo(s.x2, s.y2)
    ctx.lineTo(s.x2 - h * Math.cos(a - 0.45), s.y2 - h * Math.sin(a - 0.45))
    ctx.lineTo(s.x2 - h * Math.cos(a + 0.45), s.y2 - h * Math.sin(a + 0.45))
    ctx.closePath(); ctx.fill()
  }
  if (s.type === 'text') {
    const fs = textFs(s, k)
    ctx.font = `600 ${fs}px system-ui, sans-serif`; ctx.textBaseline = 'top'
    const tw = ctx.measureText(s.text).width, p = fs * 0.25
    ctx.fillStyle = 'rgba(255,255,255,.88)'; ctx.fillRect(s.x1 - p, s.y1 - p, tw + p * 2, fs + p * 2)
    ctx.fillStyle = s.color; ctx.fillText(s.text, s.x1, s.y1)
  }
}

/* Chỉnh lại nét đã vẽ (như MarkUp): Khung - 8 nút góc / cạnh đổi kích thước; Mũi tên - kéo 2 đầu;
   Mũi tên uốn - kéo 2 đầu + 2 nút uốn giữa; kéo thân để di chuyển */
const EDITABLE = { rect: 1, arrow: 1, curve: 1, taper: 1 }
const normRect = s => ({ ...s, x1: Math.min(s.x1, s.x2), y1: Math.min(s.y1, s.y2), x2: Math.max(s.x1, s.x2), y2: Math.max(s.y1, s.y2) })
const HANDLES = ['nw', 'n', 'ne', 'e', 'se', 's', 'sw', 'w']
const CURSOR = { nw: 'nwse-resize', se: 'nwse-resize', ne: 'nesw-resize', sw: 'nesw-resize', n: 'ns-resize', s: 'ns-resize', e: 'ew-resize', w: 'ew-resize', p1: 'crosshair', p2: 'crosshair', c1: 'grab', c2: 'grab', tw: 'grab', hw: 'grab', move: 'move' }
function handlePts(s) {
  if (s.type === 'arrow') return { p1: [s.x1, s.y1], p2: [s.x2, s.y2] }
  if (s.type === 'curve') return { p1: [s.x1, s.y1], c1: [s.c1x, s.c1y], c2: [s.c2x, s.c2y], p2: [s.x2, s.y2] }
  if (s.type === 'taper') {
    // nút độ to: tw ở mép đuôi, hw ở cánh đầu mũi tên (kéo ra / vào vuông góc với thân)
    const g = taperGeo(s)
    return { p1: [s.x1, s.y1], p2: [s.x2, s.y2], tw: [s.x1 + g.px * (g.tw / 2 + 8), s.y1 + g.py * (g.tw / 2 + 8)], hw: [g.nx + g.px * g.hw / 2, g.ny + g.py * g.hw / 2] }
  }
  const mx = (s.x1 + s.x2) / 2, my = (s.y1 + s.y2) / 2
  return { nw: [s.x1, s.y1], n: [mx, s.y1], ne: [s.x2, s.y1], e: [s.x2, my], se: [s.x2, s.y2], s: [mx, s.y2], sw: [s.x1, s.y2], w: [s.x1, my] }
}
function drawHandles(ctx, s, k) {
  const r = 5 * k
  ctx.save()
  ctx.strokeStyle = '#2E7DD6'
  if (s.type === 'rect') {
    ctx.setLineDash([6 * k, 4 * k]); ctx.lineWidth = 1.5 * k
    ctx.strokeRect(s.x1 - 4 * k, s.y1 - 4 * k, s.x2 - s.x1 + 8 * k, s.y2 - s.y1 + 8 * k)
    ctx.setLineDash([])
  }
  Object.entries(handlePts(s)).forEach(([h, [x, y]]) => {
    ctx.beginPath()
    if (s.type !== 'rect') ctx.arc(x, y, r * 1.2, 0, Math.PI * 2); else ctx.rect(x - r, y - r, r * 2, r * 2)
    // nút uốn của mũi tên uốn tô xanh để phân biệt với 2 đầu
    const blue = h === 'c1' || h === 'c2' || h === 'tw' || h === 'hw'
    ctx.fillStyle = blue ? '#2E7DD6' : '#fff'; ctx.fill(); ctx.lineWidth = 2 * k
    ctx.strokeStyle = blue ? '#fff' : '#2E7DD6'; ctx.stroke()
  })
  ctx.restore()
}
function segDist(p, s) {
  const dx = s.x2 - s.x1, dy = s.y2 - s.y1, L = dx * dx + dy * dy
  const t = L ? Math.max(0, Math.min(1, ((p.x - s.x1) * dx + (p.y - s.y1) * dy) / L)) : 0
  return Math.hypot(p.x - (s.x1 + t * dx), p.y - (s.y1 + t * dy))
}
/* Con trỏ so với 1 nét: tên nút kéo, 'move' (trúng thân) hoặc null */
function hitShape(s, p, k) {
  const tol = 9 * k
  if (s.type === 'text') { const b = textBox(s, k); return p.x >= b.x1 - 2 * k && p.x <= b.x2 + 2 * k && p.y >= b.y1 - 2 * k && p.y <= b.y2 + 2 * k ? 'move' : null }
  if (s.type === 'pen') {
    const w = tol + (s.w || DEF_W) * k
    if (s.pts.length === 1) return Math.hypot(p.x - s.pts[0][0], p.y - s.pts[0][1]) <= w ? 'move' : null
    for (let i = 1; i < s.pts.length; i++) {
      if (segDist(p, { x1: s.pts[i - 1][0], y1: s.pts[i - 1][1], x2: s.pts[i][0], y2: s.pts[i][1] }) <= w) return 'move'
    }
    return null
  }
  const hp = handlePts(s)
  for (const h of Object.keys(hp)) if (Math.abs(p.x - hp[h][0]) <= tol && Math.abs(p.y - hp[h][1]) <= tol) return h
  if (s.type === 'arrow') return segDist(p, s) <= tol + (s.w || DEF_W) * k ? 'move' : null
  if (s.type === 'taper') { const g = taperGeo(s); return segDist(p, s) <= tol + Math.max(g.tw, g.hw * 0.5) / 2 ? 'move' : null }
  if (s.type === 'curve') {
    const pts = curvePts(s, 48)
    for (let i = 1; i < pts.length; i++) {
      if (segDist(p, { x1: pts[i - 1][0], y1: pts[i - 1][1], x2: pts[i][0], y2: pts[i][1] }) <= tol + (s.w || DEF_W) * k) return 'move'
    }
    return null
  }
  if (p.x >= s.x1 - tol && p.x <= s.x2 + tol && p.y >= s.y1 - tol && p.y <= s.y2 + tol) return 'move'
  return null
}
function dragShape(o, mode, dx, dy) {
  const r = { ...o }
  const cv = o.type === 'curve'
  if (mode === 'move') {
    if (o.type === 'pen') return { ...o, pts: o.pts.map(q => [q[0] + dx, q[1] + dy]) }
    r.x1 += dx; r.y1 += dy
    if (o.type === 'text') return r
    r.x2 += dx; r.y2 += dy
    if (cv) { r.c1x += dx; r.c2x += dx; r.c1y += dy; r.c2y += dy }
    return r
  }
  /* độ to của mũi tên to dần: khoảng cách (vuông góc) từ con trỏ tới trục mũi tên x 2 */
  if (mode === 'tw' || mode === 'hw') {
    const hp = handlePts(o)[mode], x = hp[0] + dx, y = hp[1] + dy
    const L = Math.hypot(o.x2 - o.x1, o.y2 - o.y1) || 1
    const dist = Math.abs(((x - o.x1) * (o.y2 - o.y1) - (y - o.y1) * (o.x2 - o.x1)) / L)
    if (mode === 'tw') r.tw = Math.max(0, Math.min(2 * dist - 16, (o.hw || 30) * 0.9))
    else r.hw = Math.max(10, 2 * dist)
    return r
  }
  if (mode === 'c1') { r.c1x += dx; r.c1y += dy; return r }
  if (mode === 'c2') { r.c2x += dx; r.c2y += dy; return r }
  // kéo 1 đầu mũi tên uốn: 2 nút uốn đi theo (nút gần đầu đó đi nhiều hơn) để giữ dáng cong
  if (mode === 'p1') { r.x1 += dx; r.y1 += dy; if (cv) { r.c1x += dx * 2 / 3; r.c1y += dy * 2 / 3; r.c2x += dx / 3; r.c2y += dy / 3 } return r }
  if (mode === 'p2') { r.x2 += dx; r.y2 += dy; if (cv) { r.c1x += dx / 3; r.c1y += dy / 3; r.c2x += dx * 2 / 3; r.c2y += dy * 2 / 3 } return r }
  if (mode.indexOf('w') >= 0) r.x1 += dx
  if (mode.indexOf('e') >= 0) r.x2 += dx
  if (mode.indexOf('n') >= 0) r.y1 += dy
  if (mode.indexOf('s') >= 0) r.y2 += dy
  return r
}
const fixShape = s => (s.type === 'rect' ? normRect(s) : s)

/* Biểu tượng thanh công cụ theo bộ SF Symbols của iOS (Markup): nét mảnh 1.7, đầu / góc bo tròn, khung 24
   cursorarrow · square · arrow.up.right · pencil.tip · textformat (Aa) · arrow.uturn.backward / forward · trash */
const ico = d => <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{d}</svg>
const TOOL_ICON = {
  select: ico(<path d="M6.2 4.3 18.6 11a.6.6 0 0 1-.1 1.1l-5.4 1.6a1 1 0 0 0-.6.5l-2.4 5.1a.6.6 0 0 1-1.1-.1L5.4 5a.6.6 0 0 1 .8-.7z" />),
  rect: ico(<rect x="4.5" y="4.5" width="15" height="15" rx="3.2" />),
  arrow: ico(<><path d="M6 18 18 6" /><path d="M9 6h9v9" /></>),
  curve: ico(<><path d="M4.5 19c4.5 0 3.5-7 7.5-7s3-6 7-6" /><path d="M15.5 3 19 6l-3.5 3" /></>),
  taper: <svg width="19" height="19" viewBox="0 0 24 24" aria-hidden="true"><path d="M3.6 20.6 13 9.6l-1.8-1.8L20.5 3.5l-4.3 9.3-1.8-1.8L4.4 21.4z" fill="currentColor" stroke="currentColor" strokeWidth="1.2" strokeLinejoin="round" /></svg>,
  pen: ico(<><path d="M14.6 4.6a2 2 0 0 1 2.8 0l2 2a2 2 0 0 1 0 2.8L9.2 19.6 4 20l.4-5.2z" /><path d="m13 6.2 4.8 4.8" /></>),
  text: <svg width="21" height="19" viewBox="0 0 26 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M2.5 19 8 5l5.5 14" /><path d="M4.6 14h6.8" /><path d="M23 13.4V19" /><circle cx="19.6" cy="16" r="3.2" /></svg>,
}
const TOOL_KEY = { v: 'select', r: 'rect', a: 'arrow', c: 'curve', b: 'taper', p: 'pen', t: 'text' }
const IC_UNDO = ico(<><path d="M9 14 4.5 9.5 9 5" /><path d="M4.5 9.5H15a5 5 0 0 1 0 10h-3" /></>)
const IC_REDO = ico(<><path d="m15 14 4.5-4.5L15 5" /><path d="M19.5 9.5H9a5 5 0 0 0 0 10h3" /></>)
const IC_TRASH = ico(<><path d="M4.5 6.5h15" /><path d="M9.5 6.5V5a1.5 1.5 0 0 1 1.5-1.5h2A1.5 1.5 0 0 1 14.5 5v1.5" /><path d="M6.5 6.5l.8 12.1a2 2 0 0 0 2 1.9h5.4a2 2 0 0 0 2-1.9l.8-12.1" /><path d="M10.2 10.5v6M13.8 10.5v6" /></>)
const IC_CLEAR = ico(<><path d="m7 20.5-3.8-3.8a2.2 2.2 0 0 1 0-3.1l9.4-9.4a2.2 2.2 0 0 1 3.1 0l4.4 4.4a2.2 2.2 0 0 1 0 3.1L12.4 20.5" /><path d="M21 20.5H7" /><path d="m5.5 11 7.5 7.5" /></>)

/* initial: {ticket} = mở thẳng tab "Được giao cho tôi", không chụp màn hình, mở sẵn chi tiết phiếu đó (từ thông báo) */
export default function BugReport({ open, onClose, pageName = '', initial = null }) {
  const nav = useNavigate()
  const { me, canPage } = useWorkSession()
  const access = useAccess()
  const itPage = canPage('it') && access.can('it', 'main')   // vào được tab chính IT: mới hiện nút "Mở Bảng điều khiển IT"
  const acctName = (me && (me.hoTen || me.username)) || ''
  const initTicket = (initial && initial.ticket) || ''
  const [view, setView] = useState('new')       // new | done | mine | assigned | notif
  const [phase, setPhase] = useState('idle')     // idle | capturing | edit
  const [img, setImg] = useState('')
  const [shapes, setShapes] = useState([])
  const [tool, setTool] = useState('rect')
  const [color, setColor] = useState(COLORS[0])
  const [size, setSize] = useState(DEF_W)        // độ dày nét (thanh kéo)
  const [textAt, setTextAt] = useState(null)     // {x, y, cx, cy, edit?, init?} ô gõ chữ đang mở; edit = chỉ số chữ đang sửa
  const [form, setForm] = useState({ title: '', desc: '', priority: 'medium', category: 'software' })
  const [err, setErr] = useState('')
  const [warn, setWarn] = useState('')            // gửi được nhưng có lưu ý (vd bỏ ảnh quá lớn)
  const [sending, setSending] = useState(false)
  const [sent, setSent] = useState(null)
  const [mine, setMine] = useState({ list: [], loading: false, error: '', loaded: false })
  const mineSeq = useRef(0)
  const [asg, setAsg] = useState({ list: [], loading: false, error: '', loaded: false })   // phiếu được giao cho tôi
  const asgSeq = useRef(0)
  const [openId, setOpenId] = useState('')       // phiếu đang mở chi tiết trong tab "Được giao cho tôi"
  const [openMineId, setOpenMineId] = useState('') // phiếu đang bung chi tiết trong tab "Đã gửi"
  const [imgViewer, setImgViewer] = useState(null) // {images, index}
  const [initResolved, setInitResolved] = useState(true)   // đã đối chiếu mã phiếu mở từ link với danh sách đã tải
  const scrollTo = useCallback(el => { if (el) el.scrollIntoView({ block: 'nearest' }) }, [])
  const canvasRef = useRef(null)
  const imgEl = useRef(null)
  const draft = useRef(null)
  const textRef = useRef(null)                   // ô gõ chữ đang mở
  const textDone = useRef(false)                 // ô gõ chữ hiện tại đã ghi (Enter / rời ô)
  const [selSet, setSelSet] = useState([])       // các nét đang chọn (chỉ số trong shapes); Shift+bấm chọn nhiều
  const sel = selSet.length ? selSet[selSet.length - 1] : -1   // nét chọn sau cùng (thanh cỡ nét hiện cỡ của nét này)
  const setSel = i => setSelSet(i >= 0 ? [i] : [])
  const shapesRef = useRef(shapes)               // bản shapes mới nhất (kể cả vừa commit trong cùng lượt bấm)
  shapesRef.current = shapes
  const drag = useRef(null)                      // {ids, os, mode, x, y, before, moved}: đang kéo đổi kích thước / di chuyển
  /* Hoàn tác / làm lại: mỗi thay đổi (vẽ, sửa, xoá) lưu 1 bản shapes trước đó */
  const hist = useRef({ past: [], future: [] })
  const sizeBefore = useRef(null)
  const [, setHistVer] = useState(0)
  const commit = (next, before = shapes) => {
    hist.current.past.push(before); hist.current.future = []
    if (hist.current.past.length > 100) hist.current.past.shift()
    shapesRef.current = next
    setShapes(next); setHistVer(v => v + 1)
  }
  /* Xoá các nét đang chọn / xoá hết (mỗi lệnh 1 bước hoàn tác); hỏi lại trước khi xoá hết do nơi gọi lo */
  function deleteSelected() {
    if (!selSet.length) return
    commit(shapes.filter((_, i) => !selSet.includes(i))); setSelSet([])
  }
  function clearAll() {
    if (!shapes.length) return
    commit([]); setSelSet([])
  }
  const clearHist = () => { hist.current = { past: [], future: [] }; setHistVer(v => v + 1) }
  function undo() {
    const h = hist.current
    if (!h.past.length) return
    h.future.push(shapes); setShapes(h.past.pop()); setSel(-1); setHistVer(v => v + 1)
  }
  function redo() {
    const h = hist.current
    if (!h.future.length) return
    h.past.push(shapes); setShapes(h.future.pop()); setSel(-1); setHistVer(v => v + 1)
  }
  /* Công cụ Chọn chọn được mọi nét (cả chữ, bút); công cụ khung / mũi tên chỉ chọn nét cùng loại để chỉnh ngay */
  const canPick = s => !!s && (tool === 'select' || (!!EDITABLE[s.type] && tool === s.type))

  /* Danh sách "Đã gửi": tải khi hộp mở, sau khi gửi xong và mỗi 30 s trong lúc hộp mở */
  const refreshMine = useCallback(() => {
    if (!isLoggedIn()) { setMine({ list: [], loading: false, error: '', loaded: true }); return }
    const seq = ++mineSeq.current
    setMine(m => ({ ...m, loading: true }))
    loadReports().then(
      list => { if (seq === mineSeq.current) setMine({ list, loading: false, error: '', loaded: true }) },
      e => { if (seq === mineSeq.current) setMine(m => ({ ...m, loading: false, error: reportErrorText(e), loaded: true })) },
    )
  }, [])
  useEffect(() => {
    if (!open) return undefined
    refreshMine()
    return subscribeReports(refreshMine)
  }, [open, initTicket, refreshMine])
  /* "Được giao cho tôi": tải khi hộp mở và khi bấm sang tab (không hỏi lại định kỳ: người có quyền IT tải cả danh sách công ty) */
  const refreshAsg = useCallback(() => {
    if (!isLoggedIn()) { setAsg({ list: [], loading: false, error: '', loaded: true }); return }
    const seq = ++asgSeq.current
    setAsg(m => ({ ...m, loading: true }))
    loadAssigned().then(
      list => { if (seq === asgSeq.current) setAsg({ list, loading: false, error: '', loaded: true }) },
      e => { if (seq === asgSeq.current) setAsg(m => ({ ...m, loading: false, error: reportErrorText(e), loaded: true })) },
    )
  }, [])
  useEffect(() => {
    if (!open) { asgSeq.current++; return }
    refreshAsg()
  }, [open, initTicket, refreshAsg])
  /* Mở từ thông báo (initial.ticket): tải cả "Đã gửi" + "Được giao cho tôi" rồi mở đúng tab và bung sẵn yêu cầu
     (người tạo/người yêu cầu -> Đã gửi; người được giao -> Được giao cho tôi; cả hai đều thấy bình luận). Không bật chụp màn hình. */
  useEffect(() => {
    if (!open || !initTicket) return undefined
    let cancelled = false
    const id = String(initTicket)
    if (!isLoggedIn()) { setView('assigned'); setOpenId(id); setInitResolved(true); return undefined }
    Promise.all([loadReports(), loadAssigned()]).then(([mineList, asgList]) => {
      if (cancelled) return
      setMine({ list: mineList, loading: false, error: '', loaded: true })
      setAsg({ list: asgList, loading: false, error: '', loaded: true })
      if (mineList.some(t => String(t.id) === id)) { setView('mine'); setOpenMineId(id); setOpenId('') }
      else { setView('assigned'); setOpenId(id); setOpenMineId('') }
      setInitResolved(true)
    }).catch(e => {
      if (cancelled) return
      setAsg({ list: [], loading: false, error: reportErrorText(e), loaded: true })
      setView('assigned'); setOpenId(id)
      setInitResolved(true)
    })
    return () => { cancelled = true }
  }, [open, initTicket])
  const keepSel = ok => setSelSet(a => { const b = a.filter(ok); return b.length === a.length ? a : b })
  useEffect(() => { keepSel(i => canPick(shapes[i])); if (canvasRef.current) canvasRef.current.style.cursor = '' }, [tool]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { keepSel(i => i < shapes.length) }, [shapes])
  /* Hỏi "Xoá tất cả": hết nét (hoàn tác, xoá) thì đóng hẳn, không để nét vẽ sau làm hộp tự bật lại */
  const [askClear, setAskClear] = useState(false)
  useEffect(() => { if (!shapes.length) setAskClear(false) }, [shapes.length])
  /* Đổi màu / cỡ nét khi đang chọn nét thì áp cho các nét đang chọn */
  function pickColor(c) { setColor(c); if (selSet.some(i => shapes[i] && shapes[i].color !== c)) commit(shapes.map((x, i) => (selSet.includes(i) ? { ...x, color: c } : x))) }
  /* thanh kéo cỡ nét: với mũi tên to dần thì phóng to / thu nhỏ cả đuôi lẫn đầu theo tỉ lệ (MarkUp 2026-11-16 18:59) */
  const resizeTo = (x, v) => { if (x.type !== 'taper') return { ...x, w: v }; const r = v / (x.w || DEF_W); return { ...x, w: v, tw: (x.tw != null ? x.tw : 4) * r, hw: (x.hw || 30) * r } }
  function pickSize(v) { setSize(v); if (selSet.length) setShapes(s => s.map((x, i) => (selSet.includes(i) ? resizeTo(x, v) : x))) }
  /* Phím tắt: Delete / Backspace xoá các nét đang chọn, Enter sửa chữ đang chọn, Ctrl+Z hoàn tác, Ctrl+Shift+Z / Ctrl+Y làm lại (khi không gõ trong ô nhập) */
  useEffect(() => {
    if (!open || view !== 'new') return undefined
    const onKey = e => {
      if (/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return
      if (askClear || (e.target.closest && e.target.closest('.bgr-ask'))) return   // đang hỏi "Xoá tất cả": phím thuộc hộp hỏi
      const z = (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z', y = (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y'
      if (z && !e.shiftKey) { e.preventDefault(); undo(); return }
      if ((z && e.shiftKey) || y) { e.preventDefault(); redo(); return }
      if (/^(Delete|Backspace)$/.test(e.key) && selSet.length) { e.preventDefault(); deleteSelected(); return }
      if (e.key === 'Enter' && selSet.length === 1 && shapes[sel] && shapes[sel].type === 'text' && (e.target === document.body || e.target === canvasRef.current)) { e.preventDefault(); editText(sel); return }
      const tk = !e.ctrlKey && !e.metaKey && !e.altKey && img && TOOL_KEY[e.key.toLowerCase()]
      if (tk) { e.preventDefault(); setTool(tk); return }
      if (e.key === 'Escape' && sel >= 0) { e.preventDefault(); e.stopPropagation(); setSel(-1) }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  /* Xoá nội dung đang soạn (ảnh chụp + nét vẽ + form) nhưng giữ trạng thái hộp */
  const clearDraft = () => { setImg(''); setShapes([]); setSel(-1); clearHist(); setTextAt(null); setErr(''); setWarn(''); setForm(f => ({ ...f, title: '', desc: '', priority: 'medium' })) }
  const reset = () => { clearDraft(); setSent(null); setOpenMineId(''); setImgViewer(null) }
  const newImage = url => { setImg(url); setShapes([]); setSel(-1); clearHist() }

  const doCapture = useCallback(async () => {
    setPhase('capturing')
    try { newImage(await captureScreen()) } catch { /* huỷ / trình duyệt không hỗ trợ: vẫn gửi được không ảnh */ }
    setPhase('edit')
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  /* Mở hộp: tự chụp ngay (hộp ẩn trong lúc chụp để không lọt vào ảnh); mở từ thông báo (initial) thì vào thẳng phiếu được giao */
  useEffect(() => {
    if (!open) { setPhase('idle'); return }
    reset()
    if (initTicket) {
      setView('notif'); setOpenId(String(initTicket)); setOpenMineId(''); setPhase('edit')
      setInitResolved(false)
      return
    }
    setInitResolved(true)
    setView('new'); setOpenId(''); setOpenMineId('')
    if (navigator.mediaDevices?.getDisplayMedia) doCapture(); else setPhase('edit')
  }, [open, initTicket, doCapture]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Dán ảnh (Ctrl+V) khi hộp đang mở */
  useEffect(() => {
    if (!open) return undefined
    const onPaste = e => {
      const f = [...(e.clipboardData?.items || [])].find(x => x.type.startsWith('image/'))?.getAsFile()
      if (f) { e.preventDefault(); fileToImg(f) }
    }
    window.addEventListener('paste', onPaste)
    return () => window.removeEventListener('paste', onPaste)
  }, [open])

  async function fileToImg(file) {
    const url = URL.createObjectURL(file)
    try { const im = await loadImage(url); newImage(shrink(im, im.naturalWidth, im.naturalHeight)) } catch { setErr('Không đọc được ảnh') }
    URL.revokeObjectURL(url)
  }

  /* Vẽ lại ảnh + các nét đánh dấu; handles = vẽ cả khung chọn (không có trong ảnh gửi đi) */
  const redraw = useCallback((handles = true) => {
    const c = canvasRef.current, im = imgEl.current
    if (!c || !im) return
    const ctx = c.getContext('2d'), k = c.width / (c.getBoundingClientRect().width || c.width)
    ctx.clearRect(0, 0, c.width, c.height); ctx.drawImage(im, 0, 0)
    const editing = textAt && textAt.edit != null ? textAt.edit : -1   // chữ đang sửa: ẩn, ô nhập nằm đúng chỗ
    shapes.forEach((s, i) => { if (i !== editing) drawShape(ctx, s, k) })
    if (draft.current) drawShape(ctx, draft.current, k)
    if (!handles) return
    // 1 nét khung / mũi tên: nút kéo chỉnh; còn lại (chữ, bút, chọn nhiều): khung nét đứt quanh từng nét
    const one = selSet.length === 1 ? shapes[selSet[0]] : null
    if (one && EDITABLE[one.type]) drawHandles(ctx, one, k)
    else selSet.forEach(i => { if (shapes[i] && i !== editing) drawSelBox(ctx, shapes[i], k) })
  }, [shapes, selSet, textAt])

  useEffect(() => {
    if (!img) { imgEl.current = null; return }
    let alive = true
    loadImage(img).then(im => {
      if (!alive || !canvasRef.current) return
      imgEl.current = im
      canvasRef.current.width = im.naturalWidth; canvasRef.current.height = im.naturalHeight
      redraw()
    })
    return () => { alive = false }
  }, [img, phase, view]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { redraw() }, [redraw])

  /* x, y: px của ảnh; cx, cy: px CSS trong khung ảnh (đặt ô gõ chữ) - chia cho tỉ lệ zoom z khi app đang thu / phóng (Kích thước chuẩn) */
  const pt = e => {
    const c = canvasRef.current, r = c.getBoundingClientRect(), k = c.width / r.width
    const z = (c.offsetWidth && r.width / c.offsetWidth) || 1
    return { x: (e.clientX - r.left) * k, y: (e.clientY - r.top) * k, cx: (e.clientX - r.left) / z, cy: (e.clientY - r.top) / z, k }
  }
  /* Trúng nét đang chọn (nút kéo / thân) hoặc nét khác chọn được với công cụ hiện tại (trên cùng trước) -> {i, mode} */
  function shapeHit(p) {
    const cur = shapesRef.current
    if (selSet.length === 1 && canPick(cur[sel])) { const m = hitShape(cur[sel], p, p.k); if (m) return { i: sel, mode: m } }
    for (let i = cur.length - 1; i >= 0; i--) {
      if (!canPick(cur[i])) continue
      if (hitShape(cur[i], p, p.k)) return { i, mode: 'move' }
    }
    return null
  }
  function down(e) {
    if (!imgEl.current) return
    const p = pt(e)
    /* Đang có ô gõ dở (mọi công cụ) thì ghi chữ đó trước: kéo chính chữ đang sửa phải kéo nội dung mới, hoàn tác không bỏ lần sửa.
       Từ đây đọc shapesRef.current (đã có chữ vừa ghi), không đọc shapes của lượt vẽ cũ */
    if (textAt && textRef.current) commitText(textRef.current.value)
    const cur = shapesRef.current
    /* Chặn mặc định của lần bấm: không thì trình duyệt chuyển focus khỏi ô gõ chữ vừa mở -> ô đóng ngay (không gõ được) */
    if (tool === 'text') {
      e.preventDefault()
      const ti = textHit(p)
      if (ti >= 0) {
        // Chữ đã ghi: kéo để di chuyển vị trí; bấm không kéo mới mở lại ô sửa chữ
        e.currentTarget.setPointerCapture(e.pointerId)
        setSelSet([ti])
        drag.current = { ids: [ti], os: [cur[ti]], mode: 'move', x: p.x, y: p.y, before: cur, moved: false, only: null, editOnUp: ti }
        return
      }
      textDone.current = false
      setTextAt(p)
      return
    }
    e.currentTarget.setPointerCapture(e.pointerId)
    if (tool === 'select' || EDITABLE[tool]) {
      const h = shapeHit(p)
      if (h) {
        /* Shift+bấm: thêm / bỏ nét khỏi nhóm chọn. Bấm nét trong nhóm đang chọn: kéo cả nhóm (nhả chuột không kéo thì chỉ còn nét đó) */
        let ids, only = null
        if (e.shiftKey) {
          if (selSet.includes(h.i)) { setSelSet(selSet.filter(i => i !== h.i)); return }
          ids = [...selSet.filter(i => canPick(cur[i])), h.i]
        } else if (selSet.length > 1 && selSet.includes(h.i) && h.mode === 'move') { ids = selSet; only = h.i } else ids = [h.i]
        setSelSet(ids)
        const mv = h.mode === 'move' ? ids : [h.i]
        drag.current = { ids: mv, os: mv.map(i => cur[i]), mode: h.mode, x: p.x, y: p.y, before: cur, moved: false, only }
        return
      }
      if (!e.shiftKey) setSel(-1)
      if (tool === 'select') return
    }
    draft.current = tool === 'pen' ? { type: 'pen', color, w: size, pts: [[p.x, p.y]] } : { type: tool, color, w: size, x1: p.x, y1: p.y, x2: p.x, y2: p.y }
    if (tool === 'curve') bendCurve(draft.current)
    // mũi tên to dần: độ to mặc định theo cỡ nét đang chọn (px khung vẽ = px hiển thị x p.k)
    if (tool === 'taper') { draft.current.tw = Math.max(2 * p.k, size * p.k * 0.6); draft.current.hw = Math.max(26 * p.k, size * p.k * 7) }
  }
  function move(e) {
    const g = drag.current
    if (g) {
      const p = pt(e), dx = p.x - g.x, dy = p.y - g.y
      // Chữ: bấm hơi lệch vài px vẫn tính là bấm để sửa, phải kéo quá ngưỡng mới di chuyển
      if (g.editOnUp != null && !g.moved && Math.abs(dx) < 4 * p.k && Math.abs(dy) < 4 * p.k) return
      g.moved = true
      setShapes(s => s.map((x, i) => { const j = g.ids.indexOf(i); return j < 0 ? x : dragShape(g.os[j], g.mode, dx, dy) }))
      return
    }
    const d = draft.current
    if (!d) {
      // rê chuột: đổi con trỏ theo chỗ trúng nét (kéo cạnh / góc / đầu mũi tên / di chuyển)
      if (tool === 'text' && canvasRef.current) { canvasRef.current.style.cursor = textHit(pt(e)) >= 0 ? 'move' : ''; return }
      if ((tool === 'select' || EDITABLE[tool]) && canvasRef.current) { const h = shapeHit(pt(e)); canvasRef.current.style.cursor = h ? CURSOR[h.mode] : (tool === 'select' ? 'default' : '') }
      return
    }
    const p = pt(e)
    if (d.type === 'pen') d.pts.push([p.x, p.y]); else { d.x2 = p.x; d.y2 = p.y; if (d.type === 'curve') bendCurve(d) }
    redraw()
  }
  function up() {
    const g = drag.current
    if (g) {
      drag.current = null
      if (g.moved) commit(shapesRef.current.map((x, j) => (g.ids.includes(j) ? fixShape(x) : x)), g.before)
      else if (g.editOnUp != null) editText(g.editOnUp)
      else if (g.only != null) setSel(g.only)
      return
    }
    const d = draft.current
    draft.current = null
    if (!d) return
    const tiny = d.type !== 'pen' && Math.abs(d.x2 - d.x1) < 4 && Math.abs(d.y2 - d.y1) < 4
    if (tiny) { redraw(); return }
    // khung / mũi tên / mũi tên uốn mới vẽ xong: chọn luôn để chỉnh ngay
    const cur = shapesRef.current
    if (EDITABLE[d.type]) setSel(cur.length)
    commit([...cur, fixShape(d)], cur)
  }
  /* Enter và rời ô (blur) đều gọi; textDone chặn ghi 2 lần cùng 1 ô */
  /* Sửa chữ: thay nội dung nét cũ (không thêm nét mới); để trống hoặc Esc thì giữ chữ cũ */
  function commitText(v) {
    if (textDone.current) return
    textDone.current = true
    const t = String(v || '').trim(), cur = shapesRef.current, at = textAt
    if (at && at.edit != null) {
      const o = cur[at.edit]
      if (t && o && o.text !== t) commit(cur.map((x, i) => (i === at.edit ? { ...x, text: t } : x)), cur)
    } else if (t && at) commit([...cur, { type: 'text', color, w: size, text: t, x1: at.x, y1: at.y }], cur)
    setTextAt(null)
  }
  /* Chữ trên cùng trúng con trỏ (chỉ số) hoặc -1 */
  function textHit(p) {
    const cur = shapesRef.current
    for (let i = cur.length - 1; i >= 0; i--) if (cur[i].type === 'text' && hitShape(cur[i], p, p.k)) return i
    return -1
  }
  /* Mở lại ô gõ ở đúng chỗ chữ cũ, điền sẵn nội dung cũ */
  function editText(i) {
    const c = canvasRef.current, s = shapesRef.current[i]
    if (!c || !s || s.type !== 'text') return
    const f = c.offsetWidth / c.width
    textDone.current = false
    if (tool === 'select') setSelSet([i])
    setTextAt({ x: s.x1, y: s.y1, cx: s.x1 * f, cy: s.y1 * f, edit: i, init: s.text })
  }
  function dblClick(e) {
    if (tool !== 'select' || !imgEl.current) return
    const i = textHit(pt(e))
    if (i >= 0) editText(i)
  }

  /* Ảnh gửi đi (không có khung chọn), JPEG; quá 8 MB (giới hạn máy chủ) thì thu nhỏ dần, vẫn quá thì '' */
  function shotForSend() {
    const c = canvasRef.current
    if (!img || !c) return ''
    redraw(false)
    try {
      let shot = c.toDataURL('image/jpeg', 0.9)
      for (const [w, q] of [[1600, 0.85], [1280, 0.7]]) {
        if (dataUrlBytes(shot) <= MAX_IMAGE_BYTES) break
        const k = Math.min(1, w / c.width), sm = document.createElement('canvas')
        sm.width = Math.round(c.width * k); sm.height = Math.round(c.height * k)
        const sctx = sm.getContext('2d'); sctx.imageSmoothingQuality = 'high'; sctx.drawImage(c, 0, 0, sm.width, sm.height)
        shot = sm.toDataURL('image/jpeg', q)
      }
      return dataUrlBytes(shot) <= MAX_IMAGE_BYTES ? shot : ''
    } finally { redraw() }
  }

  /* Người sửa lỗi: danh sách tài khoản tải một lần mỗi lần mở hộp; chọn trống = phòng IT tự phân công */
  const [fixers, setFixers] = useState([])       // [{name, username}]
  const [staff, setStaff] = useState({ list: [], loading: false, error: '' })
  const staffSeq = useRef(0)
  const refreshStaff = useCallback(() => {
    if (!isLoggedIn()) return
    const seq = ++staffSeq.current
    setStaff(s => ({ ...s, loading: true, error: '' }))
    loadStaff().then(
      list => { if (seq === staffSeq.current) setStaff({ list, loading: false, error: '' }) },
      e => { if (seq === staffSeq.current) setStaff(s => ({ ...s, loading: false, error: 'Không tải được danh sách nhân sự. ' + reportErrorText(e) })) },
    )
  }, [])
  useEffect(() => {
    if (!open) { staffSeq.current++; return }
    setFixers([])
    refreshStaff()
  }, [open, refreshStaff])

  async function submit() {
    if (sending) return
    if (!form.title.trim()) { setErr('Nhập tên lỗi'); return }
    if (!isLoggedIn()) { setErr('Cần đăng nhập để gửi báo lỗi cho phòng IT.'); return }
    const shot = shotForSend()
    const where = (pageName ? pageName + ' · ' : '') + window.location.pathname
    const data = {
      title: form.title.trim(), priority: form.priority, category: form.category,
      desc: form.desc.trim(),   // trang gửi lưu riêng ở page (ô "Trang báo lỗi" của trang IT), không ghép vào mô tả
      page: where,
      images: shot ? [{ name: 'anh-chup-man-hinh.jpg', data: shot }] : [],
      fixers,
    }
    setSending(true); setErr(''); setWarn('')
    try {
      const t = await addReport(data)
      const tooBig = img && !shot
      clearDraft()
      if (tooBig) setWarn('Ảnh quá lớn (trên 8 MB), đã gửi phiếu không kèm ảnh.')
      setSent(t); setView('done'); setFixers([])
    } catch (e) {
      setErr(reportErrorText(e))   // giữ nguyên nội dung đã gõ + ảnh để gửi lại
    } finally { setSending(false) }
  }

  /* Thanh công cụ: ô màu / cỡ hiện giá trị của nét chọn sau cùng; hỏi lại trước khi "Xoá tất cả" (askClear) */
  const selList = selSet
  const selShape = sel >= 0 ? shapes[sel] : null
  const curColor = selShape && selShape.color ? selShape.color : color
  const curSize = selShape ? (selShape.w || DEF_W) : size
  if (!open || phase === 'capturing' || phase === 'idle') return null
  const set = k => e => setForm(f => ({ ...f, [k]: e.target.value }))
  const logged = isLoggedIn()
  const mineOpen = view === 'mine' && openMineId ? mine.list.find(t => String(t.id) === openMineId) : null
  const asgOpen = view === 'assigned' && openId ? asg.list.find(t => String(t.id) === openId) : null

  return createPortal(
    <div className="bgr-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
      <div className={'bgr' + (view === 'done' && sent ? ' bgr-success' : '')} role="dialog" aria-modal="true" aria-label="Báo lỗi">
        <div className="bgr-h">
          <span className="bgr-hic"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M8 2l1.9 1.9M16 2l-1.9 1.9M9 7.1V6a3 3 0 0 1 6 0v1.1" /><path d="M12 20c-3.3 0-6-2.7-6-6v-3a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v3c0 3.3-2.7 6-6 6z" /><path d="M12 20v-9M6.5 13H3M21 13h-3.5M6 9.5 3 8M18 9.5 21 8M6 17l-3 1.5M18 17l3 1.5" /></svg></span>
          <h3>Báo lỗi cho phòng IT</h3>
          {view !== 'done' && (
            <div className="bgr-tabs">
              <button className={view === 'new' ? 'on' : ''} onClick={() => { if (view !== 'new') { setView('new'); setOpenMineId(''); setOpenId(''); setSent(null); if (phase === 'idle') setPhase('edit') } }}>Báo lỗi mới</button>
              <button className={view === 'mine' ? 'on' : ''} onClick={() => { setView('mine'); setOpenMineId(''); refreshMine() }}>Đã gửi {mine.list.length > 0 && <small>{mine.list.length}</small>}</button>
              {(asg.list.length > 0 || view === 'assigned' || (view === 'notif' && !!openId)) && (
                <button className={view === 'assigned' ? 'on' : ''} onClick={() => { setView('assigned'); setOpenId(''); refreshAsg() }}>Được giao cho tôi {asg.list.length > 0 && <small>{asg.list.length}</small>}</button>
              )}
            </div>
          )}
          <button className="bgr-x" onClick={onClose} aria-label="Đóng">✕</button>
        </div>

        {view === 'new' && (
          <div className="bgr-body">
            <div className="bgr-shot">
              <div className="bgr-tools">
                {/* thanh công cụ kiểu MarkUp: công cụ (biểu tượng) | màu | thanh kéo cỡ nét | hoàn tác · làm lại · xoá nét đang chọn · xoá tất cả (hỏi lại) */}
                <div className="bgr-grp">
                  {TOOLS.map(([k, l]) => <button key={k} className={`bgr-ib${tool === k ? ' on' : ''}`} title={l} aria-label={l} onClick={() => setTool(k)} disabled={!img}>{TOOL_ICON[k]}</button>)}
                </div>
                <div className="bgr-grp">
                  {COLORS.map(c => <button key={c} className={`bgr-color${curColor === c ? ' on' : ''}`} style={{ '--c': c }} onClick={() => pickColor(c)} aria-label="Màu" title={selList.length ? 'Đổi màu nét đang chọn' : 'Màu nét'} disabled={!img} />)}
                </div>
                <div className="bgr-grp bgr-size" title={selList.length ? 'Cỡ nét đang chọn' : 'Cỡ nét'}>
                  <input type="range" min="2" max="14" step="1" value={curSize} disabled={!img} aria-label="Cỡ nét"
                    style={{ '--v': (((curSize - 2) / 12) * 100) + '%', '--c': curColor }}
                    onPointerDown={() => { sizeBefore.current = shapes }}
                    onPointerUp={() => { if (sizeBefore.current && sizeBefore.current !== shapes) commit(shapes, sizeBefore.current); sizeBefore.current = null }}
                    onChange={e => pickSize(Number(e.target.value))} />
                  <em>{curSize}px</em>
                </div>
                <div className="bgr-grp bgr-del">
                  <button className="bgr-ib" title="Hoàn tác (Ctrl+Z)" aria-label="Hoàn tác" onClick={undo} disabled={!hist.current.past.length}>{IC_UNDO}</button>
                  <button className="bgr-ib" title="Làm lại (Ctrl+Shift+Z)" aria-label="Làm lại" onClick={redo} disabled={!hist.current.future.length}>{IC_REDO}</button>
                  <button className="bgr-ib" title={selList.length ? `Xoá ${selList.length > 1 ? selList.length + ' nét' : 'nét'} đang chọn (Delete)` : 'Chọn nét cần xoá'}
                    aria-label={selList.length ? 'Xoá nét đang chọn' : 'Chọn nét cần xoá'} disabled={!selList.length} onClick={deleteSelected}>{IC_TRASH}</button>
                  <button className={`bgr-ib${askClear ? ' on' : ''}`} title="Xoá tất cả nét đã vẽ" aria-label="Xoá tất cả nét đã vẽ" aria-expanded={askClear}
                    disabled={!shapes.length} onClick={() => setAskClear(v => !v)}>{IC_CLEAR}</button>
                  {askClear && shapes.length > 0 && (
                    <div className="bgr-ask" role="alertdialog" aria-label="Xác nhận xoá tất cả"
                      onKeyDown={e => { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); setAskClear(false) } }}
                      onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setAskClear(false) }}>
                      <b>Xoá tất cả {shapes.length} nét đã vẽ?</b>
                      <span>Ảnh chụp giữ nguyên. Bấm Ctrl+Z để lấy lại.</span>
                      <div>
                        <button autoFocus onClick={() => setAskClear(false)}>Huỷ</button>
                        <button className="bgr-ask-ok" onClick={() => { clearAll(); setAskClear(false) }}>Xoá tất cả</button>
                      </div>
                    </div>
                  )}
                </div>
                <span style={{ flex: 1 }} />
                <button onClick={doCapture}>{img ? 'Chụp lại' : 'Chụp màn hình'}</button>
                <label className="bgr-up">Tải ảnh<input type="file" accept="image/*" onChange={e => { const f = e.target.files?.[0]; if (f) fileToImg(f); e.target.value = '' }} /></label>
              </div>
              <div className="bgr-stage">
                {img ? (
                  <div className="bgr-cv">
                    <canvas ref={canvasRef} className={'t-' + tool} onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} onDoubleClick={dblClick} />
                    {textAt && (
                      <input key={textAt.x + ',' + textAt.y + ',' + (textAt.edit != null ? textAt.edit : '')} ref={textRef} className="bgr-txt" autoFocus
                        defaultValue={textAt.init || ''} onFocus={e => e.target.select()}
                        style={{ left: textAt.cx, top: textAt.cy, color: textAt.edit != null && shapes[textAt.edit] ? shapes[textAt.edit].color : color }}
                        placeholder={textAt.edit != null ? 'Sửa chữ, Enter lưu, Esc huỷ' : 'Gõ chữ, Enter'}
                        onPointerDown={e => e.stopPropagation()}
                        onKeyDown={e => { e.stopPropagation(); if (e.key === 'Enter') commitText(e.target.value); if (e.key === 'Escape') { textDone.current = true; setTextAt(null) } }}
                        onBlur={e => commitText(e.target.value)} />
                    )}
                  </div>
                ) : (
                  <div className="bgr-empty">
                    <b>Chưa có ảnh chụp màn hình</b>
                    <span>Chụp ngay màn hình đang mở để phòng IT dễ thấy lỗi, hoặc tải ảnh lên / dán ảnh (Ctrl+V).</span>
                    <button type="button" className="bgr-empty-shot" onClick={doCapture}>
                      <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><rect x="2" y="4" width="20" height="14" rx="2" /><line x1="8" y1="21" x2="16" y2="21" /><line x1="12" y1="18" x2="12" y2="21" /><circle cx="12" cy="11" r="2.4" /></svg>
                      Chụp màn hình đang mở
                    </button>
                    <small>Có thể gửi báo lỗi không kèm ảnh.</small>
                  </div>
                )}
              </div>
            </div>

            <div className="bgr-form">
              <label><span>Lỗi gặp phải *</span><input value={form.title} onChange={set('title')} placeholder="VD: Bấm Lưu báo giá bị treo" autoFocus /></label>
              <label><span>Mô tả chi tiết</span><textarea rows={5} value={form.desc} onChange={set('desc')} placeholder="Đang làm gì, bấm vào đâu, mong muốn kết quả ra sao…" /></label>
              <div className="bgr-f"><span>Mức độ</span>
                <div className="bgr-chips">{PRIOS.map(p => <button key={p} className={`p-${p}${form.priority === p ? ' on' : ''}`} onClick={() => setForm(f => ({ ...f, priority: p }))}><i />{PRIO_LABEL[p]}</button>)}</div>
              </div>
              <label><span>Hạng mục</span>
                <select value={form.category} onChange={set('category')}>{TICKET_CATEGORIES.map(([k, l]) => <option key={k} value={k}>{l}</option>)}</select>
              </label>
              <div className="bgr-f"><span>Người sửa lỗi</span>
                <BugAssignee staff={staff} value={fixers} onChange={setFixers} onRetry={refreshStaff} disabled={sending || !logged} />
                <small className="bgr-hint">{fixers.length ? 'Người được chọn nhận thông báo khi gửi.' : 'Không bắt buộc. Để trống thì phòng IT tự phân công.'}</small>
              </div>
              <div className="bgr-f">
                <span>Người tạo yêu cầu / Người báo</span>
                <div className="bgr-me"><b>{acctName || '—'}</b>{me?.phongBan && <em>{me.phongBan}</em>}</div>
                <small className="bgr-hint">Chỉ chính chủ tài khoản được gửi báo lỗi (không báo hộ).</small>
              </div>
              <div className="bgr-meta">Trang: {(pageName ? pageName + ' · ' : '') + window.location.pathname}</div>
              {!logged && <div className="bgr-err">Cần đăng nhập để gửi báo lỗi cho phòng IT.</div>}
              {err && <div className="bgr-err" role="alert">{err}</div>}
              <div className="bgr-acts">
                <button className="ghost" onClick={onClose} disabled={sending}>Huỷ</button>
                <button className="primary" onClick={submit} disabled={sending || !logged}>{sending ? 'Đang gửi…' : err ? 'Gửi lại' : 'Gửi phòng IT'}</button>
              </div>
            </div>
          </div>
        )}

        {view === 'done' && sent && (
          <div className="bgr-done">
            <div className="bgr-ok">✓</div>
            <h4>Đã gửi yêu cầu #{sent.id} tới phòng IT</h4>
            <p>{sent.issue}</p>
            <p className="bgr-done-by">Người tạo / Người báo: {sent.createdByName || acctName || '—'}</p>
            {warn && <div className="bgr-err">{warn}</div>}
            <Steps t={sent} />
            <div className="bgr-acts c">
              <button className="ghost" onClick={() => setView('mine')}>Xem các lỗi đã gửi</button>
              {itPage && <button className="ghost" onClick={() => { onClose(); nav('/it') }}>Mở Bảng điều khiển IT</button>}
              <button className="primary" onClick={onClose}>Xong</button>
            </div>
          </div>
        )}

        {view === 'notif' && (
          <div className="bgr-mine"><div className="bgr-none">Đang tải yêu cầu…</div></div>
        )}

        {view === 'mine' && (mineOpen ? (
          <TicketDetail t={mineOpen} acctName={acctName} backLabel="Danh sách đã gửi" onBack={() => setOpenMineId('')}
            onViewImage={(images, i) => setImgViewer({ images, index: i })} />
        ) : (
          <div className="bgr-mine">
            {!logged && <div className="bgr-none">Cần đăng nhập để xem các lỗi đã gửi.</div>}
            {logged && mine.error && <div className="bgr-err">{mine.error} <button className="ghost" onClick={refreshMine}>Thử lại</button></div>}
            {logged && !mine.list.length && !mine.error && <div className="bgr-none">{mine.loading || !mine.loaded ? 'Đang tải…' : 'Bạn chưa gửi lỗi nào.'}</div>}
            {mine.list.map(t => {
              const creator = t.createdByName || acctName || ''
              const requesterDiff = t.requester && t.requester !== creator
              const upd = t.updatedAt ? new Date(t.updatedAt).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' }) : ''
              return (
                <div key={t.id} className="bgr-mi-wrap">
                  <div className="bgr-mi bgr-mi-head">
                    {t.images?.[0]
                      ? <button type="button" className="bgr-mi-img" title={`Xem ảnh yêu cầu #${t.id}`} aria-label={`Xem ảnh yêu cầu #${t.id}`} onClick={() => setImgViewer({ images: t.images, index: 0 })}><img src={mediaUrl(t.images[0].url)} alt="" /></button>
                      : <span className="bgr-noimg">#{t.id}</span>}
                    <button type="button" className="bgr-mi-tog" title={`Xem chi tiết yêu cầu #${t.id}`}
                      onClick={() => setOpenMineId(String(t.id))}>
                      <div className="bgr-mt">
                        <b>#{t.id} · {t.issue}</b>
                        <small>{t.date} · {PRIO_LABEL[t.priority]}{t.page ? ` · ${t.page}` : ''}</small>
                        <small>Người tạo / Người báo: {creator ? `${creator} (bạn)` : 'Bạn'}{requesterDiff ? ` · Yêu cầu cũ: ${t.requester}` : ''}</small>
                        <small>Người phụ trách: {t.assignee || 'Chưa giao'}{t.deadline ? ` · Hạn: ${t.deadline}` : ''}{upd ? ` · Cập nhật: ${upd}` : ''}</small>
                        <Steps t={t} small />
                      </div>
                      <span className="bgr-chev" aria-hidden="true"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="m9 6 6 6-6 6" /></svg></span>
                    </button>

                  </div>
                </div>
              )
            })}
            <div className="bgr-acts">
              <span className="bgr-meta">{mine.loading && mine.list.length ? 'Đang cập nhật…' : 'Phòng IT cập nhật trạng thái trên trang IT; danh sách tự làm mới mỗi 30 giây.'}</span>
              {itPage && <button className="ghost" onClick={() => { onClose(); nav('/it') }}>Mở Bảng điều khiển IT</button>}
            </div>
          </div>
        ))}

        {view === 'assigned' && (asgOpen ? (
          <TicketDetail t={asgOpen} acctName={acctName} backLabel="Danh sách được giao" onBack={() => setOpenId('')}
            onViewImage={(images, i) => setImgViewer({ images, index: i })} />
        ) : (
          <div className="bgr-mine">
            {!logged && <div className="bgr-none">Cần đăng nhập để xem yêu cầu được giao.</div>}
            {logged && asg.error && <div className="bgr-err" role="alert">Không tải được yêu cầu được giao. {asg.error} <button className="ghost" onClick={refreshAsg}>Thử lại</button></div>}
            {logged && !asg.list.length && !asg.error && <div className="bgr-none">{asg.loading || !asg.loaded ? 'Đang tải…' : 'Chưa có yêu cầu nào giao cho bạn.'}</div>}
            {logged && openId && asg.loaded && !asg.loading && !asg.error && (!initTicket || initResolved) && !asg.list.some(t => String(t.id) === openId) && (
              <div className="bgr-err" role="alert">Không tìm thấy yêu cầu #{openId}, hoặc bạn không còn được giao yêu cầu này.</div>
            )}
            {asg.list.map(t => {
              const creator = t.createdByName || 'không rõ'
              const oldRequester = t.requester && t.requester.trim().toLowerCase() !== creator.trim().toLowerCase() ? t.requester.trim() : ''
              return (
                <div key={t.id} className="bgr-mi-wrap">
                  <div className="bgr-mi bgr-mi-head">
                    {t.images?.[0]
                      ? <button type="button" className="bgr-mi-img" title={`Xem ảnh yêu cầu #${t.id}`} aria-label={`Xem ảnh yêu cầu #${t.id}`} onClick={() => setImgViewer({ images: t.images, index: 0 })}><img src={mediaUrl(t.images[0].url)} alt="" /></button>
                      : <span className="bgr-noimg">#{t.id}</span>}
                    <button type="button" className="bgr-mi-tog" title={`Xem chi tiết yêu cầu #${t.id}`}
                      onClick={() => setOpenId(String(t.id))}>
                      <div className="bgr-mt">
                        <b>#{t.id} · {t.issue}</b>
                        <small>{t.date} · {PRIO_LABEL[t.priority]} · Người tạo / Người báo: {creator}{oldRequester ? ` · Yêu cầu cũ: ${oldRequester}` : ''}</small>
                        <Steps t={t} small />
                      </div>
                      <span className="bgr-chev" aria-hidden="true"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="m9 6 6 6-6 6" /></svg></span>
                    </button>
                  </div>
                </div>
              )
            })}
            <div className="bgr-acts">
              <span className="bgr-meta">{asg.loading && asg.list.length ? 'Đang cập nhật…' : 'Yêu cầu có tên bạn là người yêu cầu / người sửa lỗi / người liên quan. Phòng IT cập nhật trạng thái trên trang IT.'}</span>
              {itPage && <button className="ghost" onClick={() => { onClose(); nav('/it') }}>Mở Bảng điều khiển IT</button>}
            </div>
          </div>
        ))}
      </div>
      {imgViewer && <TicketImageViewer images={imgViewer.images} index={imgViewer.index} onIndex={i => setImgViewer(v => (v ? { ...v, index: i } : v))} onClose={() => setImgViewer(null)} />}
    </div>,
    document.body,
  )
}

/* Báo lỗi dùng chung mọi trang: AppShell gắn 1 BugReportHost; Dezbot (hoặc nơi khác) gọi openBugReport() / đặt <BugChip> để mở.
   Tên trang lấy theo menu (navigation.js) nếu không truyền */
const BUG_EVT = 'siteflow:bug-report'
export function openBugReport(pageName = '') {
  window.dispatchEvent(new CustomEvent(BUG_EVT, { detail: { pageName } }))
}
function navLabel(pathname) {
  const all = [...NAV_MAIN, ...NAV_BOTTOM].filter(x => x && x.path)
  const hit = all.filter(x => (x.path === '/' ? pathname === '/' : pathname === x.path || pathname.startsWith(x.path + '/')))
    .sort((a, b) => b.path.length - a.path.length)[0]
  return hit ? hit.label : ''
}
export function BugReportHost() {
  const loc = useLocation()
  const s = useWorkSession()
  const access = useAccess()
  const [st, setSt] = useState(null)   // {pageName, initial} khi đang mở
  useEffect(() => {
    const on = e => setSt({ pageName: (e.detail && e.detail.pageName) || '', initial: null })
    window.addEventListener(BUG_EVT, on)
    return () => window.removeEventListener(BUG_EVT, on)
  }, [])
  /* Thông báo it_* (chuông chung + chuông QS) dẫn tới /it?ticket=<id>. Người không vào được trang IT (vd chỉ được chọn làm
     người sửa lỗi) bị PageGuard chuyển sang trang khác: nhớ mã phiếu, đợi quyền nạp xong (như PageGuard) rồi mở hộp này
     ở tab "Được giao cho tôi". Có quyền IT thì để trang IT tự mở phiếu. */
  const tq = loc.pathname === '/it' ? new URLSearchParams(loc.search).get('ticket') || '' : ''
  const [goTicket, setGoTicket] = useState('')
  useEffect(() => { if (tq) setGoTicket(tq) }, [tq])
  const permReady = !!s.me && (s.me.role === 'super' || access.ready || !!access.error) && !viewAsPending_(s.me)
  const itPage = permReady && s.canPage('it') && access.can('it', 'main')
  useEffect(() => {
    if (!goTicket || !permReady) return
    if (!itPage) setSt({ pageName: '', initial: { ticket: goTicket } })
    setGoTicket('')
  }, [goTicket, permReady, itPage])
  return <BugReport open={!!st} onClose={() => setSt(null)} pageName={(st && st.pageName) || navLabel(loc.pathname)} initial={st && st.initial} />
}
const IC_BUG = <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M8 2l1.9 1.9M16 2l-1.9 1.9M9 7.1V6a3 3 0 0 1 6 0v1.1" /><path d="M12 20c-3.3 0-6-2.7-6-6v-3a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v3c0 3.3-2.7 6-6 6z" /><path d="M12 20v-9M6.5 13H3M21 13h-3.5" /></svg>
/* Chip "Báo lỗi" trong Dezbot: className = lớp chip của Dezbot trang đó (giữ dáng chip), onBefore = đóng Dezbot trước khi chụp
   để khung trợ lý không che màn hình cần báo lỗi (chờ hiệu ứng đóng 280ms) */
export function BugChip({ className = '', onBefore, pageName = '' }) {
  return (
    <button type="button" className={(className + ' bgr-chip').trim()} title="Chụp màn hình, đánh dấu và gửi phòng IT"
      onClick={() => { if (onBefore) { onBefore(); setTimeout(() => openBugReport(pageName), 280) } else openBugReport(pageName) }}>
      {IC_BUG}Báo lỗi
    </button>
  )
}

/* "Tên trang · /duong-dan" (BugReport) -> { label, path } */
function parseReportPage(page) {
  const s = String(page || '').trim()
  const m = /(\/[^\s·]*)\s*$/.exec(s)
  const path = m ? m[1] : ''
  const label = (path ? s.slice(0, m.index) : s).replace(/[\s·]+$/, '').trim()
  return { label: label || path, path, to: linkPath(path) }
}

/* Chi tiết 1 phiếu (dùng chung tab "Đã gửi" + tab "Được giao cho tôi"): bố cục giống tab Yêu cầu trang IT —
   trái: ảnh báo lỗi, mô tả, người liên quan, thông tin (tự cuộn); phải: bình luận & trả lời (TicketComments, ô viết dưới cột). Ảnh bấm mở lightbox. */
function TicketDetail({ t, acctName = '', backLabel = 'Danh sách', onBack, onViewImage }) {
  const split = useColumnSplit()
  const cat = (TICKET_CATEGORIES.find(c => c[0] === t.category) || [])[1] || ''
  const roles = (t.roles || []).filter(r => r.people && r.people.length)
  const desc = cleanDesc(t).trim()
  const creator = t.createdByName || 'Không rõ'
  const creatorMeta = t.createdByDepartment || ''
  const isMe = t.mine || (!!acctName && creator === acctName)
  const oldRequester = t.requester && t.requester.trim().toLowerCase() !== creator.trim().toLowerCase() ? t.requester.trim() : ''
  const createdDate = t.date || (t.createdAt ? new Date(t.createdAt).toLocaleDateString('vi-VN') : '')
  const updDate = t.updatedAt ? new Date(t.updatedAt) : null
  const upd = updDate && !isNaN(updDate)
    ? `${updDate.toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' })}, ${updDate.toLocaleDateString('vi-VN')}`
    : ''
  const exec = roles.find(r => /thực thi/i.test(r.label))?.people || []
  const assignee = t.assignee || exec[0] || ''
  const roleRows = roles.length ? roles : [{ label: 'Người phụ trách', people: assignee ? [assignee] : [] }]
  const page = t.page ? parseReportPage(t.page) : null
  const images = t.images || []
  const closed = t.status === 'dong'
  const personRows = [{ key: 'creator', avatar: creator, label: 'Người tạo / Người báo', name: `${creator}${isMe ? ' (bạn)' : ''}`, meta: creatorMeta }]
  if (oldRequester) personRows.push({ key: 'old-requester', avatar: oldRequester, label: 'Người yêu cầu (cũ)', name: oldRequester })
  roleRows.forEach((r, i) => {
    if (r.people?.length) r.people.forEach((p, j) => personRows.push({ key: `role-${i}-${j}`, avatar: p, label: r.label, name: p }))
    else personRows.push({ key: `role-${i}`, label: r.label, name: 'Chưa giao', nil: true })
  })
  return (
    <div className="bgr-det">
      <div className="bgr-det-top">
        <div className="bgr-det-head">
          <div className="bgr-det-bar">
            <button type="button" className="bgr-det-back" onClick={onBack}>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="m15 18-6-6 6-6" /></svg>
              {backLabel}
            </button>
            <span className="bgr-det-kicker">#{t.id}{createdDate ? `, tạo ngày ${createdDate}` : ''}</span>
            {closed && <em className="bgr-det-closed">Đã đóng</em>}
          </div>
          <h1>{t.issue}</h1>
        </div>
        <ReportProgress t={t} />
      </div>

      <div className="bgr-det-mid" ref={split.ref} style={split.style}>
        <div className="bgr-det-left">
          <section className="bgr-dsec">
            <h4>Ảnh báo lỗi <small>({images.length})</small></h4>
            {images.length > 0
              ? <div className="bgr-det-shots"><TicketGallery images={images} onView={i => onViewImage && onViewImage(images, i)} /></div>
              : <div className="bgr-noimg">Không có ảnh chụp màn hình</div>}
          </section>
          <section className="bgr-dsec">
            <h4>Mô tả</h4>
            <div className="bgr-det-desc">{desc ? <DescText text={desc} /> : <em>Không có mô tả.</em>}</div>
          </section>
          <section className="bgr-dsec">
            <h4>Người liên quan</h4>
            <div className="bgr-people">
              {personRows.map(p => (
                <div key={p.key} className="bgr-person">
                  <i className={`bgr-pav${p.nil ? ' nil' : ''}`} style={p.nil ? undefined : { background: avColor(p.avatar) }}>
                    {p.nil ? '—' : initials(p.avatar)}
                  </i>
                  <div className="bgr-pbody">
                    <span>{p.label}</span>
                    <b>{p.name}</b>
                    {p.meta && <em>{p.meta}</em>}
                  </div>
                </div>
              ))}
            </div>
          </section>
          <section className="bgr-dsec">
            <h4>Thông tin</h4>
            <div className="bgr-tiles">
              <div className="bgr-tile">
                <span>Mức độ</span>
                <b><i className="bgr-tile-dot" style={{ '--c': PRIO_COLOR[t.priority] }} />{PRIO_LABEL[t.priority] || '—'}</b>
              </div>
              <div className="bgr-tile"><span>Hạng mục</span><b>{cat || 'Khác'}</b></div>
              {t.deadline && <div className="bgr-tile"><span>Hạn xử lý</span><b>{t.deadline}</b></div>}
              <div className="bgr-tile"><span>Ngày tạo</span><b>{createdDate || '—'}</b></div>
              {upd && <div className="bgr-tile"><span>Cập nhật</span><b>{upd}</b></div>}
              {page && (
                <div className="bgr-tile wide">
                  <span>Trang báo lỗi</span>
                  <b>{page.path
                    ? <Link className="bgr-tile-link" to={page.to} title={`Mở trang ${page.label}`}>{page.label}{page.path !== page.label && <small>{page.path}</small>}</Link>
                    : page.label}</b>
                </div>
              )}
            </div>
          </section>
        </div>
        <SplitHandle split={split} className="bgr-split" />

        <aside className="bgr-det-cm" aria-label={`Bình luận yêu cầu #${t.id}`}>
          <TicketComments ticketId={t.id} />
        </aside>
      </div>
    </div>
  )
}

/* Thanh tiến độ 4 bước dạng thanh ngang cho chi tiết trong hộp Báo lỗi (theo mẫu thiết kế):
   Đã gửi -> IT tiếp nhận -> Đang xử lý (x%) -> Hoàn thành; bước đang làm tô một phần theo progress */
function ReportProgress({ t }) {
  const cur = reportStep(t)
  const pct = Math.max(0, Math.min(100, Math.round(t.progress || 0)))
  const closed = t.status === 'dong'
  return (
    <div className={'bgr-prog' + (closed ? ' closed' : '')} role="list" aria-label="Tiến độ xử lý yêu cầu">
      {STEPS.map((s, i) => {
        const done = i < cur || (cur === 0 && i === 0) || (i === 3 && cur === 3)
        const now = !done && i === cur
        const fill = done ? 100 : now ? (i === 2 ? pct : 100) : 0
        const label = done
          ? `✓ ${s}`
          : i === 2 && now
            ? `Đang xử lý${t.progress ? ' ' + pct + '%' : ''}${t.status === 'chodoi' ? ' (chờ)' : ''}`
            : s
        return (
          <div key={s} role="listitem" className={`bgr-prog-step${done ? ' done' : ''}${now ? ' now' : ''}`}>
            <span className="bgr-prog-bar"><i style={{ width: fill + '%' }} /></span>
            <span className="bgr-prog-lbl">{label}</span>
          </div>
        )
      })}
    </div>
  )
}

/* Thanh tiến độ: Đã gửi -> IT tiếp nhận -> Đang xử lý (x%) -> Hoàn thành */
function Steps({ t, small }) {
  const cur = reportStep(t)
  const closed = t.status === 'dong'
  return (
    <ol className={`bgr-steps${small ? ' sm' : ''}${closed ? ' closed' : ''}`}>
      {STEPS.map((s, i) => (
        <li key={s} className={i < cur || (i === 3 && cur === 3) ? 'done' : i === cur ? 'cur' : ''}>
          <i>{i < cur || (i === 3 && cur === 3) ? '✓' : i + 1}</i>
          <span>{s}{i === 2 && cur === 2 && t.progress ? ' · ' + t.progress + '%' : ''}{i === 2 && t.status === 'chodoi' ? ' (chờ)' : ''}</span>
        </li>
      ))}
      {closed && <li className="x"><i>✕</i><span>Đã đóng</span></li>}
    </ol>
  )
}
