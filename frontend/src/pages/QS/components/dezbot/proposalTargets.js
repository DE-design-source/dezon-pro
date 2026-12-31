/* Trích xuất đích điều hướng từ thẻ đề xuất Dezbot sau khi ghi thành công.
   Thuần JS (không import React hay store) để kiểm thử trực tiếp bằng Node. */

const str = v => (v == null ? '' : String(v).trim())
const joinNonEmpty = arr => arr.map(str).filter(Boolean).join(' · ')

function fmtChangeVal(v) {
  if (v == null || v === '') return '(trống)'
  if (typeof v === 'boolean') return v ? 'Có' : 'Không'
  if (typeof v === 'number' && Number.isFinite(v)) {
    const abs = Math.abs(v)
    if (Number.isInteger(abs) && abs >= 1000) return v.toLocaleString('vi-VN')
    return String(v)
  }
  return String(v).trim()
}

function keepByTid(arr, tids) {
  const list = Array.isArray(arr) ? arr.filter(Boolean) : []
  if (!Array.isArray(tids)) return list
  const keep = new Set(tids.map(String))
  return list.filter(x => keep.has(String(x.tid == null ? '' : x.tid)))
}

function findDt(p, tid, ma, ten) {
  const dts = (p && Array.isArray(p.doiTuong)) ? p.doiTuong : []
  const t = str(tid)
  if (t) {
    const byId = dts.find(d => d && str(d.id) === t)
    if (byId) return byId
  }
  const m = str(ma)
  if (m) {
    const byMa = dts.find(d => d && str(d.ma) === m)
    if (byMa) return byMa
  }
  const nm = str(ten)
  if (nm) {
    const byTen = dts.find(d => d && str(d.ten) === nm)
    if (byTen) return byTen
  }
  return null
}

function changeSummary(p, tid, ma) {
  const changes = (p && Array.isArray(p.thayDoi)) ? p.thayDoi : []
  if (!changes.length) return ''
  const t = str(tid)
  const m = str(ma)
  let list = []
  if (t) list = changes.filter(c => c && str(c.tid) === t)
  if (!list.length && m) list = changes.filter(c => c && !str(c.tid) && str(c.ma) === m)
  if (!list.length && !t && !m) list = changes
  if (!list.length) return ''
  return list.slice(0, 2).map(c => {
    const lb = str(c.nhan || c.truong)
    const val = fmtChangeVal(c.truoc) + ' → ' + fmtChangeVal(c.sau)
    return lb ? (lb + ': ' + val) : val
  }).join(' · ')
}

export function extractProposalTargets(p, tids, runRes, snap = {}) {
  if (!p || !p.nhom || !p.thaoTac) return []
  const t = p.thucThi || {}
  const op = p.nhom + '.' + p.thaoTac
  const lines = Array.isArray(snap.lines) ? snap.lines : []
  const projects = Array.isArray(snap.projects) ? snap.projects : []
  const dt0 = Array.isArray(p.doiTuong) && p.doiTuong.length ? p.doiTuong[0] : null
  const out = []

  if (op === 'sp.sua') {
    for (const e of keepByTid(t.edits, tids)) {
      if (!e.key) continue
      const dt = findDt(p, e.tid, '', e.ten) || {}
      const ten = str(e.ten || dt.ten)
      const ma = str(dt.ma)
      out.push({
        navKey: 'sp:' + String(e.key),
        tid: str(e.tid),
        ma,
        kind: 'sp',
        key: String(e.key),
        recordId: '',
        ten,
        label: ten || ma || String(e.key),
        sub: joinNonEmpty([ma && ma !== ten ? ma : '', dt.chiTiet, changeSummary(p, e.tid, ma)]),
        tabLabel: 'Sản phẩm',
      })
    }
  } else if (op === 'sp.duyet') {
    for (const it of keepByTid(t.items, tids)) {
      if (!it.key) continue
      const dt = findDt(p, it.tid, '', it.ten) || {}
      const ten = str(it.ten || dt.ten)
      const ma = str(dt.ma)
      out.push({
        navKey: 'sp:' + String(it.key),
        tid: str(it.tid),
        ma,
        kind: 'sp',
        key: String(it.key),
        recordId: '',
        ten,
        label: ten || ma || String(it.key),
        sub: joinNonEmpty([t.approve === false ? 'Bỏ duyệt' : 'Đã duyệt', ma && ma !== ten ? ma : '', dt.chiTiet]),
        tabLabel: 'Sản phẩm',
      })
    }
  } else if (op === 'sp.xoa') {
    if (t.mode !== 'yeuCau') return []
    for (const it of keepByTid(t.items, tids)) {
      if (!it.key) continue
      const dt = findDt(p, it.tid, it.ma, it.ten) || {}
      const ten = str(it.ten || dt.ten)
      const ma = str(it.ma || dt.ma)
      out.push({
        navKey: 'sp:' + String(it.key),
        tid: str(it.tid),
        ma,
        kind: 'sp',
        key: String(it.key),
        recordId: '',
        ten,
        label: ten || ma || String(it.key),
        sub: joinNonEmpty(['Yêu cầu xoá', ma && ma !== ten ? ma : '', dt.chiTiet]),
        tabLabel: 'Sản phẩm',
      })
    }
  } else if (op === 'boc.sua') {
    const maDA = str(t.maDA)
    for (const e of keepByTid(t.edits, tids)) {
      if (!e.lineId) continue
      const live = lines.find(l => l && l.lineId === e.lineId) || null
      const dt = findDt(p, e.tid, live && live.maSP, live && live.ten) || {}
      const ma = str(dt.ma || (live && live.maSP))
      const ten = str(dt.ten || (live && live.ten))
      out.push({
        navKey: 'boc:' + maDA + ':' + String(e.lineId),
        tid: str(e.tid),
        ma,
        kind: 'boc',
        maDA,
        lineId: String(e.lineId),
        nhom: str(live && live.nhom),
        tang: str(live && live.tang),
        label: ten || String(e.lineId),
        sub: joinNonEmpty([live && live.tang, dt.chiTiet, changeSummary(p, e.tid, ma)]),
        tabLabel: 'Bóc tách',
      })
    }
  } else if (op === 'boc.them') {
    const maDA = str(t.maDA)
    const meta = (runRes && runRes.meta) || {}
    if (meta.kind === 'phanTho' || meta.ptId) {
      out.push({
        navKey: 'pt:' + maDA + ':' + String(meta.ptId || t.ctId || '1'),
        tid: '',
        kind: 'pt',
        maDA,
        nhom: '3.1',
        label: str(meta.ten || t.ten || (dt0 && dt0.ten) || 'Phần thô'),
        sub: joinNonEmpty(['Phần thô 3.1', t.soLuong ? 'SL ' + t.soLuong : '']),
        tabLabel: 'Phần thô',
      })
    } else if (meta.lineId) {
      const tang = str(meta.tang != null ? meta.tang : t.tang)
      out.push({
        navKey: 'boc:' + maDA + ':' + String(meta.lineId),
        tid: '',
        ma: str(t.ma),
        kind: 'boc',
        maDA,
        lineId: String(meta.lineId),
        nhom: str(meta.nhom || t.nhom),
        tang,
        label: str(t.ten || (dt0 && dt0.ten) || t.ma || 'Sản phẩm'),
        sub: joinNonEmpty([tang, t.soLuong ? 'SL ' + t.soLuong : '', meta.merged ? 'Đã gộp dòng' : '']),
        tabLabel: 'Bóc tách',
      })
    } else if (t.recordId || t.ma) {
      const key = String(t.recordId || t.ma)
      out.push({
        navKey: 'sp:' + key,
        tid: '',
        ma: str(t.ma),
        kind: 'sp',
        key,
        recordId: str(t.recordId),
        ten: str(t.ten),
        label: str(t.ten || t.ma || key),
        sub: str(t.ma),
        tabLabel: 'Sản phẩm',
      })
    }
  } else if (op === 'boc.themLo') {
    const maDA = str(t.maDA)
    const done = Array.isArray(runRes && runRes.meta && runRes.meta.xong) ? runRes.meta.xong : []
    for (const x of done) {
      if (!x) continue
      if (x.kind === 'phanTho' || x.ptId) {
        out.push({
          navKey: 'pt:' + maDA + ':' + String(x.ptId || x.tid),
          tid: str(x.tid),
          kind: 'pt',
          maDA,
          nhom: '3.1',
          label: str(x.ten || 'Phần thô'),
          sub: joinNonEmpty(['Phần thô 3.1', x.soLuong ? 'SL ' + x.soLuong : '']),
          tabLabel: 'Phần thô',
        })
        continue
      }
      if (!x.lineId) continue
      const dt = findDt(p, x.tid, x.ma, x.ten) || {}
      const tang = str(x.tang)
      out.push({
        navKey: 'boc:' + maDA + ':' + String(x.lineId),
        tid: str(x.tid),
        ma: str(x.ma || dt.ma),
        kind: 'boc',
        maDA,
        lineId: String(x.lineId),
        nhom: str(x.nhom),
        tang,
        label: str(x.ten || dt.ten || x.ma || 'Sản phẩm'),
        sub: joinNonEmpty([tang, x.soLuong ? 'SL ' + x.soLuong : '']),
        tabLabel: 'Bóc tách',
      })
    }
  } else if (op === 'boc.thayThe') {
    const maDA = str(t.maDA)
    const done = Array.isArray(runRes && runRes.meta && runRes.meta.xong) ? runRes.meta.xong : []
    for (const x of done) {
      if (!x || !x.lineId) continue
      const dt = findDt(p, x.tid, x.ma, x.ten) || {}
      const tang = str(x.tang)
      out.push({
        navKey: 'boc:' + maDA + ':' + String(x.lineId),
        tid: str(x.tid),
        ma: str(x.ma || dt.ma),
        kind: 'boc',
        maDA,
        lineId: String(x.lineId),
        nhom: str(x.nhom),
        tang,
        label: str(x.ten || (t.moi && t.moi.ten) || 'Sản phẩm mới'),
        sub: joinNonEmpty(['Đã thay thế', tang, x.soLuong ? 'SL ' + x.soLuong : '']),
        tabLabel: 'Bóc tách',
      })
    }
  } else if (op === 'boc.xoa') {
    return []
  } else if (op === 'da.sua') {
    const maDA = str(t.maDA)
    if (!maDA) return []
    const fields = Object.keys(t.fields || {})
    const proj = projects.find(x => x && x.maDA === maDA) || null
    const pending = !!(runRes && runRes.meta && runRes.meta.pending)
    out.push({
      navKey: 'da:' + maDA,
      tid: '',
      ma: maDA,
      kind: 'da',
      maDA,
      fields,
      pending,
      label: str((dt0 && dt0.ten) || (proj && proj.ten) || maDA),
      sub: joinNonEmpty([maDA, pending ? 'Chờ duyệt' : changeSummary(p, '', '')]),
      tabLabel: 'Dự án',
    })
  } else if (op === 'mh.sua') {
    const maDA = str(t.maDA)
    for (const e of keepByTid(t.edits, tids)) {
      if (!e.lineId) continue
      const live = lines.find(l => l && l.lineId === e.lineId) || null
      const dt = findDt(p, e.tid, live && live.maSP, live && live.ten) || {}
      const ma = str(dt.ma || (live && live.maSP))
      const ten = str(dt.ten || (live && live.ten))
      out.push({
        navKey: 'mh-line:' + maDA + ':' + String(e.lineId),
        tid: str(e.tid),
        ma,
        kind: 'mh-line',
        maDA,
        lineId: String(e.lineId),
        nhom: str(live && live.nhom),
        label: ten || String(e.lineId),
        sub: joinNonEmpty([dt.chiTiet, changeSummary(p, e.tid, ma)]),
        tabLabel: 'Mua hàng',
      })
    }
  } else if (op === 'mh.doiTrangThai') {
    const maDA = str(t.maDA)
    for (const o of keepByTid(t.orders, tids)) {
      if (!o.maDon) continue
      const dt = findDt(p, o.tid, o.maDon, '') || {}
      const maDon = str(o.maDon)
      out.push({
        navKey: 'mh-order:' + maDA + ':' + maDon,
        tid: str(o.tid),
        ma: maDon,
        kind: 'mh-order',
        maDA,
        maDon,
        label: maDon,
        sub: o.truoc && o.sau ? (str(o.truoc) + ' → ' + str(o.sau)) : str(dt.chiTiet),
        tabLabel: 'Mua hàng',
      })
    }
  }

  const seen = new Set()
  return out.filter(item => {
    if (!item.navKey || seen.has(item.navKey)) return false
    seen.add(item.navKey)
    return true
  })
}

export function previewProposalTargets(p) {
  if (!p) return []
  if (p.nhom === 'boc' && p.thaoTac === 'them') {
    const t = p.thucThi || {}
    const k = str(t.recordId || t.ma)
    if (!k) return []
    return [{ navKey: 'sp:' + k, tid: '', ma: str(t.ma), kind: 'sp', key: k, recordId: str(t.recordId), ten: str(t.ten), label: str(t.ten || t.ma || k), sub: str(t.ma), tabLabel: 'Sản phẩm' }]
  }
  if (p.nhom === 'boc' && p.thaoTac === 'thayThe') {
    const t = p.thucThi || {}
    const out = []
    const seen = new Set()
    const pushSp = (key, ma, ten) => {
      const k = str(key)
      if (!k) return
      const navKey = 'sp:' + k
      if (seen.has(navKey)) return
      seen.add(navKey)
      out.push({ navKey, tid: '', ma: str(ma), kind: 'sp', key: k, recordId: '', ten: str(ten), label: str(ten || ma || k), sub: str(ma), tabLabel: 'Sản phẩm' })
    }
    if (t.moi && typeof t.moi === 'object') pushSp(t.moi.key, t.moi.ma, t.moi.ten)
    ;(Array.isArray(t.items) ? t.items : []).forEach(it => { if (it && it.spKeyCu) pushSp(it.spKeyCu, it.maCu, it.tenCu) })
    return out
  }
  if (p.nhom !== 'sp') return []
  if (p.thaoTac === 'sua' || p.thaoTac === 'duyet') {
    return extractProposalTargets(p, null, null, {})
  }
  if (p.thaoTac === 'xoa') {
    const items = (p.thucThi && Array.isArray(p.thucThi.items)) ? p.thucThi.items : []
    const out = []
    const seen = new Set()
    for (const it of items) {
      if (!it || !it.key) continue
      const dt = findDt(p, it.tid, it.ma, it.ten) || {}
      const ten = str(it.ten || dt.ten)
      const ma = str(it.ma || dt.ma)
      const navKey = 'sp:' + String(it.key)
      if (seen.has(navKey)) continue
      seen.add(navKey)
      out.push({
        navKey,
        tid: str(it.tid),
        ma,
        kind: 'sp',
        key: String(it.key),
        recordId: '',
        ten,
        label: ten || ma || String(it.key),
        sub: joinNonEmpty([ma && ma !== ten ? ma : '', dt.chiTiet]),
        tabLabel: 'Sản phẩm',
      })
    }
    return out
  }
  return []
}

export function targetForRow(targets, tid, ma) {
  const list = Array.isArray(targets) ? targets : []
  if (!list.length) return null
  const t = str(tid)
  if (t) {
    const hit = list.find(x => x && x.tid && x.tid === t)
    if (hit) return hit
  }
  const m = str(ma)
  if (m) {
    const hit = list.find(x => x && x.ma && x.ma === m)
    if (hit) return hit
  }
  if (list.length === 1) return list[0]
  return null
}
