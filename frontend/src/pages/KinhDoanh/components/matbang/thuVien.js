/* Bộ đọc thư viện nội thất của module Mặt bằng: CSV / TSV (dán từ Excel), JSON, SVG, DXF (ASCII), ảnh -> danh sách món
   {id, name, group, kind, L, D, H, sym, guess}; L = dài dọc tường, D = sâu, H = cao (m), sym = data URI của hình mặt bằng.
   Chạy trong iframe Mặt bằng (MatBang.jsx nhúng trước mã chính của DecoxMatBang.html), không dùng import / export.
   Hình SVG / DXF chỉ hiển thị qua <image href="data:...">: mã trong file của người dùng không chạy và không tải gì từ ngoài. */
const ThuVien = (() => {
  const UNIT = { mm: 0.001, cm: 0.01, m: 1, in: 0.0254, inch: 0.0254, '"': 0.0254, ft: 0.3048 }
  const MAX_FILE = 5 * 1024 * 1024, MAX_IMG = 1.5 * 1024 * 1024, MAX_ITEMS = 2000, MIN_DIM = 0.03, MAX_DIM = 15
  const bare = s => String(s == null ? '' : s).toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd').replace(/[^a-z0-9"]+/g, ' ').trim()
  const r3 = n => Math.round(n * 1000) / 1000
  const uid = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 8)

  /* ---------- đoán loại đồ theo tên: loại quyết định vùng thông thủy và hình vẽ mặc định ---------- */
  const KIND_RULES = [
    ['night', /tab dau giuong|tu dau giuong|nightstand|bedside/], ['ward', /tu (quan )?ao|wardrobe|closet|armoire/], ['bed', /giuong|\bbed\b/],
    ['tv', /\btv\b|tivi|ti vi|television/], ['altar', /ban tho|tu tho|altar/], ['desk', /ban (lam viec|hoc|may tinh)|\bdesk\b/],
    ['table', /ban (tra|nuoc|cafe|ca phe|sofa)|tea table|coffee|side table/], ['dset', /ban an|dining/], ['sofa', /sofa|ghe bang|couch|loveseat/],
    ['wc', /bon cau|toilet|\bwc\b/], ['lav', /lavabo|chau rua mat|washbasin|bathroom sink/], ['shower', /vach tam|sen tam|shower/],
    ['fridge', /tu lanh|fridge|refrigerator/], ['washer', /may giat|may say|washer|dryer/], ['counter', /tu bep|quay bep|\bbep\b|kitchen|counter/],
    ['moto', /xe may|motor|scooter/], ['car', /\bo ?to\b|xe hoi|\bcar\b|sedan|\bsuv\b/], ['plant', /\bcay\b|chau hoa|plant/],
    ['shelf', /ke sach|ke hang|\bke\b|shelf|bookcase|display/], ['chair', /\bghe\b|chair|stool/], ['table', /\bban\b|table/],
  ]
  const KINDS = { box: 'Khác', bed: 'Giường', night: 'Tab đầu giường', ward: 'Tủ áo', desk: 'Bàn làm việc', sofa: 'Sofa', table: 'Bàn', tv: 'Kệ tivi', shelf: 'Kệ', altar: 'Bàn thờ',
    plant: 'Cây', counter: 'Tủ bếp', fridge: 'Tủ lạnh', dset: 'Bàn ăn kèm ghế', chair: 'Ghế', wc: 'Bồn cầu', lav: 'Lavabo', shower: 'Vách tắm', washer: 'Máy giặt', car: 'Ô tô', moto: 'Xe máy' }
  const GROUP = { bed: 'Phòng ngủ', night: 'Phòng ngủ', ward: 'Phòng ngủ', desk: 'Phòng ngủ', sofa: 'Khách & sinh hoạt', table: 'Khách & sinh hoạt', tv: 'Khách & sinh hoạt', shelf: 'Khách & sinh hoạt',
    altar: 'Khách & sinh hoạt', plant: 'Khách & sinh hoạt', counter: 'Bếp & ăn', fridge: 'Bếp & ăn', dset: 'Bếp & ăn', chair: 'Bếp & ăn', wc: 'Vệ sinh & giặt', lav: 'Vệ sinh & giặt',
    shower: 'Vệ sinh & giặt', washer: 'Vệ sinh & giặt', car: 'Xe & kinh doanh', moto: 'Xe & kinh doanh' }
  function guessKind(name) { const b = bare(name), r = KIND_RULES.find(x => x[1].test(b)); return r ? r[0] : 'box' }
  function kindOf(v, name) {
    const b = bare(v); if (!b) return guessKind(name)
    if (KINDS[b]) return b
    return Object.keys(KINDS).find(k => bare(KINDS[k]) === b) || guessKind(v + ' ' + name)
  }

  /* ---------- số đo ---------- */
  // "1.6", "1,6", "1.600" (phân cách nghìn, trừ khi ghi rõ đơn vị m), "160cm" -> {n, u}
  function readNum(v) {
    if (typeof v === 'number') return isFinite(v) ? { n: v, u: '' } : null
    const m = /^\s*(-?[\d.,\s]*\d)\s*(mm|cm|m|inch|in|ft|")?\s*$/i.exec(String(v == null ? '' : v)); if (!m) return null
    let s = m[1].replace(/\s/g, '')
    if (s.includes('.') && s.includes(',')) s = s.lastIndexOf(',') > s.lastIndexOf('.') ? s.replace(/\./g, '').replace(',', '.') : s.replace(/,/g, '')
    else if (/^[1-9]\d{0,2}([.,]\d{3})+$/.test(s) && (m[2] || '').toLowerCase() !== 'm') s = s.replace(/[.,]/g, '')
    else s = s.replace(',', '.')
    const n = Number(s); return isFinite(n) ? { n, u: (m[2] || '').toLowerCase() } : null
  }
  // không ghi đơn vị: suy theo số lớn nhất trong file (>= 600 mm, >= 12 cm, còn lại m)
  const inferUnit = max => (max >= 600 ? 'mm' : max >= 12 ? 'cm' : 'm')
  const toM = (x, unit) => (x ? r3(x.n * (UNIT[x.u || unit] || 1)) : 0)
  // "Sofa 2200x850.svg", "ban_an_180 x 90 cm": lấy kích thước trong tên
  function dimsInName(name) {
    const m = /(\d+(?:[.,]\d+)?)\s*[x×*]\s*(\d+(?:[.,]\d+)?)(?:\s*[x×*]\s*(\d+(?:[.,]\d+)?))?\s*(mm|cm|m)?(?![a-z])/i.exec(name); if (!m) return null
    const n = [m[1], m[2], m[3]].filter(Boolean).map(s => Number(s.replace(',', '.'))), u = (m[4] || inferUnit(Math.max(...n))).toLowerCase()
    const label = name.replace(m[0], ' ').replace(/[_\s]+/g, ' ').replace(/[\s\-–([]+$/, '').trim()
    return { L: r3(n[0] * UNIT[u]), D: r3(n[1] * UNIT[u]), H: n[2] ? r3(n[2] * UNIT[u]) : 0, label, guess: !m[4] }
  }
  const okDim = v => v >= MIN_DIM && v <= MAX_DIM
  const valid = it => !!it.name && okDim(it.L) && okDim(it.D)
  function item(o) {
    const name = String(o.name || '').trim().slice(0, 80), kind = kindOf(o.kind, name)
    return { id: uid(), name, kind, group: String(o.group || '').trim().slice(0, 40) || GROUP[kind] || 'Khác', L: o.L || 0, D: o.D || 0, H: o.H || 0, sym: o.sym || '', pic: o.pic || '', guess: !!o.guess }
  }

  /* ---------- CSV / TSV ---------- */
  const HEAD = {
    name: ['ten', 'ten do', 'ten mon', 'ten san pham', 'san pham', 'mon', 'name', 'item', 'title', 'product'],
    L: ['dai', 'chieu dai', 'ngang', 'length', 'l', 'width', 'w'], D: ['sau', 'chieu sau', 'rong', 'chieu rong', 'depth', 'd'],
    H: ['cao', 'chieu cao', 'height', 'h'], unit: ['don vi', 'dvt', 'unit', 'units'], kind: ['loai', 'kind', 'type'],
    group: ['nhom', 'phong', 'group', 'category', 'room'], pic: ['hinh', 'anh', 'file', 'image', 'svg', 'symbol'], size: ['kich thuoc', 'size', 'dimensions'],
  }
  function headKey(cell) {
    const c = String(cell).trim(), u = /\(?\b(mm|cm|m|inch|in|ft)\b\)?\s*$/i.exec(c), has = !!u && u.index > 0, b = bare(has ? c.slice(0, u.index) : c)
    for (const k in HEAD) if (HEAD[k].includes(b)) return { k, u: has ? u[1].toLowerCase() : '' }
    return null
  }
  function splitCsv(text) {
    const first = text.split(/\r?\n/).find(l => l.trim()) || '', sep = ['\t', ';', ','].sort((a, b) => first.split(b).length - first.split(a).length)[0]
    const rows = []; let row = [], cur = '', q = false
    for (let i = 0; i < text.length; i++) {
      const c = text[i]
      if (q) { if (c === '"') { if (text[i + 1] === '"') { cur += '"'; i++ } else q = false } else cur += c }
      else if (c === '"' && !cur.trim()) { q = true; cur = '' }
      else if (c === sep) { row.push(cur); cur = '' }
      else if (c === '\n' || c === '\r') { if (c === '\r' && text[i + 1] === '\n') i++; row.push(cur); rows.push(row); row = []; cur = '' }
      else cur += c
    }
    row.push(cur); rows.push(row)
    return rows.map(r => r.map(x => x.trim())).filter(r => r.some(Boolean))
  }
  // recs: [{name, L, D, H, unit, kind, group, pic, size, sym, heads:{L:'mm'}}] giá trị thô
  function rowsToItems(recs, unit) {
    const raw = recs.map(o => {
      const L = readNum(o.L), D = readNum(o.D), H = readNum(o.H), size = (!L || !D) && o.size ? dimsInName(String(o.size)) : null, u = bare(o.unit)
      ;[[L, 'L'], [D, 'D'], [H, 'H']].forEach(([x, k]) => { if (x && !x.u) x.u = UNIT[u] ? u : (o.heads && o.heads[k]) || '' })
      return { o, L, D, H, size }
    })
    const max = Math.max(0, ...raw.flatMap(x => [x.L, x.D].filter(v => v && !v.u).map(v => v.n))), un = unit !== 'auto' ? unit : inferUnit(max)
    return raw.map(({ o, L, D, H, size }) => {
      if (L && D) return item({ ...o, L: toM(L, un), D: toM(D, un), H: toM(H, un), guess: unit === 'auto' && (!L.u || !D.u) })
      const nm = size || dimsInName(String(o.name || ''))
      return item(nm ? { ...o, L: nm.L, D: nm.D, H: nm.H, guess: nm.guess } : { ...o, L: toM(L, un), D: toM(D, un), H: toM(H, un) })
    })
  }
  function parseCsv(text, unit) {
    const rows = splitCsv(text.replace(/^﻿/, '')); if (!rows.length) throw new Error('File không có dòng nào')
    const heads = rows[0].map(headKey), has = k => heads.some(h => h && h.k === k)
    if (!has('name') || !((has('L') && has('D')) || has('size'))) throw new Error('Dòng đầu cần có cột Tên, Dài và Sâu (hoặc Kích thước)')
    return rowsToItems(rows.slice(1).map(r => {
      const o = { heads: {} }
      heads.forEach((h, i) => { if (h && o[h.k] === undefined) { o[h.k] = r[i]; if (h.u) o.heads[h.k] = h.u } })
      return o
    }).filter(o => o.name || o.L), unit)
  }

  /* ---------- JSON ---------- */
  function picToSym(p) {
    if (/^\s*<(\?xml|svg)/i.test(p)) return parseSvg(p).sym
    if (p.startsWith('data:image/svg')) {
      const c = p.indexOf(','), body = p.slice(c + 1)
      return parseSvg(/;base64/i.test(p.slice(0, c)) ? new TextDecoder().decode(Uint8Array.from(atob(body), x => x.charCodeAt(0))) : decodeURIComponent(body)).sym
    }
    return /^data:image\/(png|jpe?g|webp);base64,[a-z0-9+/=]+$/i.test(p) ? p : null
  }
  function parseJson(text, unit) {
    const d = JSON.parse(text.replace(/^﻿/, '')), list = Array.isArray(d) ? d : d && (d.items || d.library || d.products || d.data)
    if (!Array.isArray(list)) throw new Error('JSON cần là một mảng hoặc có khoá "items"')
    const recs = list.filter(x => x && typeof x === 'object').map(x => {
      const o = {}
      Object.keys(x).forEach(k => { const h = headKey(k); if (h && o[h.k] === undefined && typeof x[k] !== 'object') o[h.k] = x[k] })
      const dim = x.dimensions || x.size
      if (dim && typeof dim === 'object') { o.L = dim.length ?? dim.width; o.D = dim.depth ?? (dim.length !== undefined ? dim.width : undefined); o.H = dim.height; o.unit = dim.unit }
      // có cả length và width, không có depth: width là chiều sâu
      if (x.length !== undefined && x.width !== undefined && x.depth === undefined) { o.L = x.length; o.D = x.width }
      o.unit = o.unit || d.unit || d.units
      if (typeof o.pic === 'string') { try { const s = picToSym(o.pic); if (s) { o.sym = s; o.pic = '' } } catch (e) { o.pic = '' } }
      return o
    })
    return { items: rowsToItems(recs, unit), name: typeof d.name === 'string' ? d.name : '', source: typeof d.source === 'string' ? d.source : '' }
  }

  /* ---------- SVG ---------- */
  function parseSvg(text) {
    if (!/<svg[^>]*\sxmlns\s*=/i.test(text)) text = text.replace(/<svg/i, '<svg xmlns="http://www.w3.org/2000/svg"')
    const doc = new DOMParser().parseFromString(text, 'image/svg+xml'), el = doc.documentElement
    if (!el || el.nodeName.toLowerCase() !== 'svg' || doc.querySelector('parsererror')) throw new Error('SVG không hợp lệ')
    el.querySelectorAll('script,foreignObject,iframe').forEach(x => x.remove())
    ;[el, ...el.querySelectorAll('*')].forEach(x => [...x.attributes].forEach(a => { if (/^on/i.test(a.name) || (/href$/i.test(a.name) && !/^(#|data:image\/)/i.test(a.value))) x.removeAttribute(a.name) }))
    const len = s => { const m = /^\s*([\d.]+)\s*(mm|cm|in|px|m)?\s*$/.exec(s || ''); return m ? { n: Number(m[1]), u: m[2] && m[2] !== 'px' ? m[2] : '' } : null }
    const w = len(el.getAttribute('width')), h = len(el.getAttribute('height'))
    let vb = (el.getAttribute('viewBox') || '').trim().split(/[\s,]+/).map(Number)
    if (vb.length !== 4 || !vb.every(isFinite) || !(vb[2] > 0 && vb[3] > 0)) {
      if (!w || !h) throw new Error('SVG thiếu viewBox và width / height')
      vb = [0, 0, w.n, h.n]; el.setAttribute('viewBox', vb.join(' '))
    }
    const real = w && h && w.u && h.u && w.n > 0 && h.n > 0
    el.setAttribute('width', vb[2]); el.setAttribute('height', vb[3]); el.setAttribute('preserveAspectRatio', 'none')
    return { sym: 'data:image/svg+xml,' + encodeURIComponent(new XMLSerializer().serializeToString(el)), w: real ? w : { n: vb[2], u: '' }, h: real ? h : { n: vb[3], u: '' } }
  }

  /* ---------- DXF (ASCII): mỗi BLOCK là 1 món; không có block thì cả bản vẽ là 1 món ---------- */
  const INSUNITS = { 1: 'in', 2: 'ft', 4: 'mm', 5: 'cm', 6: 'm' }
  function dxfPairs(text) {
    const l = text.split(/\r\n|\r|\n/), out = []
    for (let i = 0; i + 1 < l.length; i += 2) out.push([Number(l[i].trim()), l[i + 1].trim()])
    return out
  }
  // gom cặp mã thành thực thể {t, g:[[mã, giá trị]]}; POLYLINE nhận các VERTEX đi sau
  function dxfEntities(pairs) {
    const ents = []; let cur = null, poly = null
    pairs.forEach(([c, v]) => {
      if (c !== 0) { if (cur) cur.g.push([c, v]); return }
      cur = { t: v, g: [], v: [] }
      if (v === 'VERTEX' && poly) poly.v.push(cur)
      else if (v === 'SEQEND') poly = null
      else { ents.push(cur); poly = v === 'POLYLINE' ? cur : null }
    })
    return ents
  }
  const gv = (e, c, def = 0) => { const x = e.g.find(p => p[0] === c); return x ? Number(x[1]) : def }
  const gs = (e, c) => { const x = e.g.find(p => p[0] === c); return x ? x[1] : '' }
  function arcPts(cx, cy, rx, ry, a0, a1, rot = 0) {
    const n = Math.max(6, Math.ceil(Math.abs(a1 - a0) / (Math.PI / 24))), out = []
    for (let i = 0; i <= n; i++) {
      const a = a0 + (a1 - a0) * i / n, x = rx * Math.cos(a), y = ry * Math.sin(a)
      out.push([cx + x * Math.cos(rot) - y * Math.sin(rot), cy + x * Math.sin(rot) + y * Math.cos(rot)])
    }
    return out
  }
  function bulged(pts, closed) {
    const out = [], n = pts.length
    pts.forEach(([x, y, b], i) => {
      out.push([x, y]); if (!b || (i === n - 1 && !closed)) return
      const [x2, y2] = pts[(i + 1) % n], d = Math.hypot(x2 - x, y2 - y); if (!d) return
      const th = 4 * Math.atan(b), R = d / (2 * Math.sin(th / 2)), k = R * Math.cos(th / 2)
      const cx = (x + x2) / 2 - (y2 - y) / d * k, cy = (y + y2) / 2 + (x2 - x) / d * k, a0 = Math.atan2(y - cy, x - cx)
      arcPts(cx, cy, Math.abs(R), Math.abs(R), a0, a0 + th).slice(1, -1).forEach(p => out.push(p))
    })
    if (closed && n) out.push([pts[0][0], pts[0][1]])
    return out
  }
  // các điểm ghi thành chuỗi mã cx, cx+10 (và 42 = bulge)
  function ptList(e, cx, bulge) {
    const p = []
    e.g.forEach(([c, v]) => { const n = Number(v); if (c === cx) p.push([n, 0, 0]); else if (p.length && c === cx + 10) p[p.length - 1][1] = n; else if (bulge && p.length && c === 42) p[p.length - 1][2] = n })
    return p
  }
  function dxfLines(ents, blocks, depth = 0) {
    const out = [], rad = Math.PI / 180, span = (a, b) => (b <= a ? b + 2 * Math.PI : b)
    ents.forEach(e => {
      if (e.t === 'LINE') out.push([[gv(e, 10), gv(e, 20)], [gv(e, 11), gv(e, 21)]])
      else if (e.t === 'CIRCLE') out.push(arcPts(gv(e, 10), gv(e, 20), gv(e, 40), gv(e, 40), 0, 2 * Math.PI))
      else if (e.t === 'ARC') { const a = gv(e, 50) * rad; out.push(arcPts(gv(e, 10), gv(e, 20), gv(e, 40), gv(e, 40), a, span(a, gv(e, 51) * rad))) }
      else if (e.t === 'ELLIPSE') { const mx = gv(e, 11), my = gv(e, 21), R = Math.hypot(mx, my), a = gv(e, 41); out.push(arcPts(gv(e, 10), gv(e, 20), R, R * gv(e, 40, 1), a, span(a, gv(e, 42, 2 * Math.PI)), Math.atan2(my, mx))) }
      else if (e.t === 'LWPOLYLINE') out.push(bulged(ptList(e, 10, true), (gv(e, 70) & 1) === 1))
      else if (e.t === 'POLYLINE') out.push(bulged(e.v.map(v => [gv(v, 10), gv(v, 20), gv(v, 42)]), (gv(e, 70) & 1) === 1))
      else if (e.t === 'SPLINE') { const f = ptList(e, 11); out.push(f.length > 1 ? f : ptList(e, 10)) }
      else if (e.t === 'INSERT' && depth < 6 && blocks[gs(e, 2)]) {
        const b = blocks[gs(e, 2)], sx = gv(e, 41, 1), sy = gv(e, 42, 1), a = gv(e, 50) * rad, x0 = gv(e, 10), y0 = gv(e, 20)
        dxfLines(b.ents, blocks, depth + 1).forEach(l => out.push(l.map(([x, y]) => {
          const X = (x - b.x) * sx, Y = (y - b.y) * sy
          return [x0 + X * Math.cos(a) - Y * Math.sin(a), y0 + X * Math.sin(a) + Y * Math.cos(a)]
        })))
      }
    })
    return out.filter(l => l.length > 1 && l.every(p => isFinite(p[0]) && isFinite(p[1])))
  }
  function linesToSym(lines) {
    let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity
    lines.forEach(l => l.forEach(([x, y]) => { x0 = Math.min(x0, x); x1 = Math.max(x1, x); y0 = Math.min(y0, y); y1 = Math.max(y1, y) }))
    const w = x1 - x0, h = y1 - y0; if (!(w > 0 && h > 0)) return null
    const k = 1000 / Math.max(w, h), W = w * k, H = h * k, f = n => Math.round(n * 10) / 10
    const d = lines.map(l => 'M' + l.map(([x, y]) => f((x - x0) * k) + ' ' + f((y1 - y) * k)).join('L')).join('')
    return { w, h, sym: 'data:image/svg+xml,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="${f(W + 8)}" height="${f(H + 8)}" viewBox="-4 -4 ${f(W + 8)} ${f(H + 8)}" preserveAspectRatio="none"><path d="${d}" fill="none" stroke="#161A22" stroke-width="8" stroke-linejoin="round"/></svg>`) }
  }
  function parseDxf(text, unit, fileName) {
    if (text.startsWith('AutoCAD Binary DXF')) throw new Error('DXF nhị phân: lưu lại dạng ASCII DXF')
    const ps = dxfPairs(text), sec = {}; let cur = null
    for (let i = 0; i < ps.length; i++) {
      const [c, v] = ps[i]
      if (c === 0 && v === 'SECTION' && ps[i + 1] && ps[i + 1][0] === 2) { cur = ps[i + 1][1]; sec[cur] = []; i++ }
      else if (c === 0 && v === 'ENDSEC') cur = null
      else if (cur) sec[cur].push([c, v])
    }
    if (!Object.keys(sec).length) throw new Error('Không đọc được DXF')
    const hd = sec.HEADER || [], iu = hd.findIndex(p => p[0] === 9 && p[1] === '$INSUNITS'), head = iu >= 0 && hd[iu + 1] ? INSUNITS[Number(hd[iu + 1][1])] : ''
    const blocks = {}; let b = null
    dxfEntities(sec.BLOCKS || []).forEach(e => {
      if (e.t === 'BLOCK') { b = { name: gs(e, 2), x: gv(e, 10), y: gv(e, 20), ents: [] }; blocks[b.name] = b }
      else if (e.t === 'ENDBLK') b = null
      else if (b) b.ents.push(e)
    })
    const named = Object.values(blocks).filter(x => x.name && !x.name.startsWith('*') && x.ents.length)
    let shapes = named.map(x => ({ name: x.name, s: linesToSym(dxfLines(x.ents, blocks)) })).filter(x => x.s)
    if (!shapes.length) { const s = linesToSym(dxfLines(dxfEntities(sec.ENTITIES || []), blocks)); if (s) shapes = [{ name: fileName, s }] }
    if (!shapes.length) throw new Error('DXF không có nét vẽ nào đọc được')
    const un = unit !== 'auto' ? unit : head || inferUnit(Math.max(...shapes.map(x => Math.max(x.s.w, x.s.h))))
    return shapes.map(x => item({ name: x.name.replace(/_+/g, ' '), L: r3(x.s.w * UNIT[un]), D: r3(x.s.h * UNIT[un]), sym: x.s.sym, guess: unit === 'auto' && !head }))
  }

  /* ---------- file ---------- */
  const read = (f, how) => new Promise((ok, no) => { const r = new FileReader(); r.onload = () => ok(r.result); r.onerror = () => no(new Error('Không đọc được file')); r[how](f) })
  const ext = n => (/\.([a-z0-9]+)$/i.exec(n) || ['', ''])[1].toLowerCase()
  const stem = n => n.replace(/^.*[\\/]/, '').replace(/\.[^.]+$/, '')
  function fromText(text, unit) {
    const t = text.trim(); if (!t) throw new Error('Chưa có nội dung')
    if (/^[[{]/.test(t)) return parseJson(t, unit)
    return { items: parseCsv(t, unit), name: '', source: '' }
  }
  async function fromFiles(files, unit) {
    const items = [], errors = [], syms = {}, used = new Set(); let name = '', source = ''
    for (const f of files) {
      const e = ext(f.name), k = f.name.toLowerCase()
      try {
        if (f.size > MAX_FILE) throw new Error('lớn hơn 5 MB')
        if (e === 'csv' || e === 'tsv' || e === 'txt') items.push(...parseCsv(await read(f, 'readAsText'), unit))
        else if (e === 'json') { const r = parseJson(await read(f, 'readAsText'), unit); items.push(...r.items); name = name || r.name; source = source || r.source }
        else if (e === 'dxf') items.push(...parseDxf(await read(f, 'readAsText'), unit, stem(f.name)))
        else if (e === 'svg') syms[k] = { f, ...parseSvg(await read(f, 'readAsText')) }
        else if (['png', 'jpg', 'jpeg', 'webp'].includes(e)) { if (f.size > MAX_IMG) throw new Error('ảnh lớn hơn 1,5 MB'); syms[k] = { f, sym: await read(f, 'readAsDataURL'), w: null, h: null } }
        else if (['dwg', 'skp', '3dm'].includes(e)) throw new Error('chưa đọc được .' + e + ', hãy xuất sang DXF hoặc SVG')
        else if (e === 'xlsx' || e === 'xls') throw new Error('lưu thành CSV, hoặc chép các ô rồi dán vào ô bên dưới')
        else throw new Error('định dạng không hỗ trợ')
      } catch (er) { errors.push(f.name + ': ' + er.message) }
    }
    // cột Hình của CSV / JSON trỏ tới file hình chọn cùng lúc
    items.forEach(it => {
      if (!it.pic) return
      const k = it.pic.replace(/^.*[\\/]/, '').toLowerCase()
      if (syms[k]) { it.sym = syms[k].sym; used.add(k) } else errors.push(`${it.name}: không thấy hình "${it.pic.slice(0, 60)}", dùng hình vẽ mặc định`)
    })
    const free = Object.keys(syms).filter(k => !used.has(k)).map(k => syms[k])
    const un = unit !== 'auto' ? unit : inferUnit(Math.max(0, ...free.flatMap(s => [s.w, s.h].filter(x => x && !x.u).map(x => x.n))))
    free.forEach(s => {
      const base = stem(s.f.name), nm = dimsInName(base)
      items.push(item(nm ? { name: nm.label || base, L: nm.L, D: nm.D, H: nm.H, sym: s.sym, guess: nm.guess }
        : { name: base.replace(/[_-]+/g, ' '), L: toM(s.w, un), D: toM(s.h, un), sym: s.sym, guess: !!s.w && unit === 'auto' && !s.w.u }))
    })
    return { items, errors, name, source }
  }
  // Mặt bằng mẫu: "NP-5x20-4T-3PN-Dong Nam" -> {w, d, f, b, dir}
  function planTags(name) {
    const m = /(\d+(?:[.,]\d+)?)\s*[x×]\s*(\d+(?:[.,]\d+)?)/i.exec(name), b = ' ' + bare(name) + ' ', o = {}
    if (m) { o.w = Number(m[1].replace(',', '.')); o.d = Number(m[2].replace(',', '.')) }
    const f = / (\d+) ?(?:t|tang|lau) /.exec(b), p = / (\d+) ?(?:pn|phong ngu|ngu) /.exec(b)
    if (f) o.f = Number(f[1])
    if (p) o.b = Number(p[1])
    const dir = ['Đông Bắc', 'Đông Nam', 'Tây Bắc', 'Tây Nam', 'Bắc', 'Nam', 'Đông', 'Tây'].find(d => b.includes(' ' + bare(d) + ' ')); if (dir) o.dir = dir
    return o
  }

  /* ---------- kho cũ trong trình duyệt (IndexedDB): chỉ đọc lên để đưa sang máy chủ rồi xoá ---------- */
  let dbp = null
  function db() {
    return dbp || (dbp = new Promise((ok, no) => {
      const r = indexedDB.open('decox_matbang', 1)
      r.onupgradeneeded = () => ['libs', 'plans'].forEach(s => r.result.objectStoreNames.contains(s) || r.result.createObjectStore(s, { keyPath: 'id' }))
      r.onsuccess = () => ok(r.result)
      r.onerror = () => { dbp = null; no(r.error) }
    }))
  }
  async function tx(name, mode, fn) {
    const d = await db()
    return new Promise((ok, no) => {
      const t = d.transaction(name, mode), q = fn(t.objectStore(name))
      t.oncomplete = () => ok(q && q.result)
      t.onerror = t.onabort = () => no(t.error || new Error('Không lưu được'))
    })
  }
  const store = { all: s => tx(s, 'readonly', o => o.getAll()), del: (s, id) => tx(s, 'readwrite', o => o.delete(id)) }

  return { UNIT, KINDS, GROUP, MAX_ITEMS, MAX_IMG, MAX_FILE, uid, bare, guessKind, readNum, dimsInName, valid, okDim, item, parseCsv, parseJson, parseSvg, parseDxf, fromText, fromFiles, planTags, read, store }
})()
