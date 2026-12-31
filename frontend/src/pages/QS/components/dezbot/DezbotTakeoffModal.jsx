import { useEffect, useMemo, useRef, useState } from 'react'
import { MrootPortal } from '../common/Mroot'
import { useQsStore } from '../../state/store'
import { giaDongTuSP_ } from '../../lib/calc.js'
import { cpTong_ } from '../../lib/totals.js'
import { colDenied, lineVisible, prodGiaHid } from '../../lib/itemCols.js'
import { cutRow, placeCfg } from '../../lib/dezonPlace.js'
import { nodeName } from '../../lib/tree.js'
import { money, ptQty } from '../../lib/format'
import { escOnTop_, projCtx_ } from '../project/projectShell'
import { resolveProjectFloor } from './exec_boc'
import './DezbotTakeoffModal.css'

const DEZBOT_PT_SEC = 'PHẦN THÔ — DỰ TOÁN DEZBOT'

const REFINE_PROMPTS = [
  'Giảm 10% khối lượng bản nháp vừa rồi',
  'Đổi đèn sang thương hiệu Panasonic',
  'Chuyển phương án về phân khúc tiết kiệm',
]

const FLAG_LABELS = {
  combo: 'Có combo đi kèm',
  lapNguonRoi: 'Lắp nguồn rời',
  son2: 'Sơn 2 thành phần',
}

function findLiveProduct(products, recordId, ma) {
  const id = recordId == null ? '' : String(recordId)
  if (id) {
    const byId = (products || []).find(p => p && String(p.recordId) === id)
    if (byId) return byId
  }
  if (ma) {
    return (products || []).find(p => p && p.ma === ma) || null
  }
  return null
}

function numFmt(v) {
  return money(Math.round(Number(v) || 0)) + ' đ'
}

export default function DezbotTakeoffModal({ p, st, onClose, onApply, onRefine }) {
  const cur = useQsStore(s => s.cur)
  const lines = useQsStore(s => s.lines)
  const products = useQsStore(s => s.products)
  const projData = useQsStore(s => s.projData)
  const dezonNoi = useQsStore(s => s.dezonNoi)
  const syncing = useQsStore(s => s.syncing)

  const ovRef = useRef(null)
  const closeRef = useRef(onClose)
  closeRef.current = onClose

  const t = (p && p.thucThi) || {}
  const meta = (t.meta && typeof t.meta === 'object') ? t.meta : {}
  const rawItems = useMemo(() => (Array.isArray(t.items) ? t.items : []), [t.items])
  const doneTids = useMemo(() => new Set(((st && st.xong) || []).map(x => String(x && x.tid))), [st])
  const errMap = useMemo(() => {
    const m = {}
    ;((st && st.loi) || []).forEach(x => { if (x && x.tid != null) m[String(x.tid)] = String(x.msg || '') })
    return m
  }, [st])

  /* Mặc định bỏ tick dòng riskLevel === 'high', dòng đã ghi và dòng Phần thô khi không xem được 3.1 */
  const ptHidden = !lineVisible('boc', '3.1')
  const [checked, setChecked] = useState(() => {
    const m = {}
    rawItems.forEach((it, idx) => {
      const tid = String(it && it.tid != null ? it.tid : idx + 1)
      const isPt = it && it.loai === 'phanTho'
      m[tid] = !doneTids.has(tid) && !(it && it.riskLevel === 'high') && !(isPt && ptHidden)
    })
    return m
  })
  const [qtyMap, setQtyMap] = useState(() => {
    const m = {}
    rawItems.forEach((it, idx) => {
      const tid = String(it && it.tid != null ? it.tid : idx + 1)
      m[tid] = Number(it && it.soLuong) > 0 ? Number(it.soLuong) : 1
    })
    return m
  })
  const [priceMap, setPriceMap] = useState(() => {
    const m = {}
    rawItems.forEach((it, idx) => {
      const tid = String(it && it.tid != null ? it.tid : idx + 1)
      if (it && (it.loai === 'phanTho' || it.loai === 'tuNhap')) {
        m[tid] = Math.max(0, Math.round(Number(it.donGia) || 0))
      }
    })
    return m
  })
  const [pickMap, setPickMap] = useState(() => {
    const m = {}
    rawItems.forEach((it, idx) => {
      const tid = String(it && it.tid != null ? it.tid : idx + 1)
      m[tid] = it && it.recordId != null ? String(it.recordId) : ''
    })
    return m
  })
  const [filterText, setFilterText] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const onKey = e => {
      if (e.key === 'Escape' && escOnTop_(ovRef.current) && !busy) closeRef.current()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [busy])

  const targetMa = String(t.maDA || '')
  const curMa = cur ? String(cur.maDA || '') : ''
  const wrongProj = !curMa || (targetMa && targetMa !== curMa)
  const expired = !!(p && p._exp && Date.now() > p._exp) || (st && st.st === 'het')

  /* Dựng từng dòng: SP lấy giá SỐNG từ S.products bằng giaDongTuSP_; Phần thô (3.1) / ngoài kho (tuNhap) lấy đơn giá chỉnh sửa được trước VAT */
  const enriched = useMemo(() => {
    const bocCfg = placeCfg(dezonNoi, 'boc')
    const priceBlocked = colDenied('boc', 'donGia')
    return rawItems.map((it, idx) => {
      const tid = String(it && it.tid != null ? it.tid : idx + 1)
      const loai = (it && (it.loai === 'phanTho' || it.loai === 'tuNhap')) ? it.loai : 'sp'
      const sl = Number(qtyMap[tid]) > 0 ? Number(qtyMap[tid]) : 1
      const nhom = String((it && it.nhom) || (loai === 'phanTho' ? '3.1' : ''))
      const flags = Array.isArray(it && it.flags) ? it.flags : []
      const done = doneTids.has(tid)
      const blocked = loai === 'phanTho' && ptHidden

      if (loai === 'phanTho' || loai === 'tuNhap') {
        const dg = priceBlocked ? 0 : Math.max(0, Math.round(Number(priceMap[tid] ?? it.donGia) || 0))
        const noPrice = priceBlocked || dg <= 0
        return {
          tid,
          loai,
          raw: it,
          cands: [],
          selId: '',
          prod: null,
          ma: '',
          ten: String((it && it.ten) || ''),
          thuongHieu: '',
          dvt: String((it && it.dvt) || 'Gói'),
          ghiChu: String((it && it.ghiChu) || ''),
          nhom,
          nhomTen: nodeName(nhom) || nhom || (loai === 'phanTho' ? 'Phần thô' : 'Ngoài kho'),
          tang: resolveProjectFloor(it && it.tang, cur, lines, true),
          sl,
          gia: null,
          dg,
          tt: noPrice ? 0 : Math.round(sl * dg),
          noPrice,
          blocked,
          riskLevel: String((it && it.riskLevel) || 'medium'),
          flags,
          done,
          err: errMap[tid] || (blocked ? 'Bạn không có quyền xem hạng mục 3.1 Phần thô' : ''),
        }
      }

      const cands = Array.isArray(it && it.ungVien) ? it.ungVien : []
      const selId = pickMap[tid] || String((it && it.recordId) || '')
      const selCand = cands.find(c => c && String(c.recordId) === selId) || null
      const prodRaw = findLiveProduct(products, selId, (selCand && selCand.ma) || (it && it.ma) || '')
      const prod = prodRaw ? cutRow(prodRaw, bocCfg) : null
      const hid = priceBlocked || !prod || prodGiaHid(prod)
      const gia = !hid ? giaDongTuSP_(prod, products) : null
      const dg = !hid && gia && Number(gia.donGiaBan) > 0 ? Number(gia.donGiaBan) : 0
      const noPrice = hid || dg <= 0
      return {
        tid,
        loai: 'sp',
        raw: it,
        cands,
        selId,
        prod,
        ma: (prod && prod.ma) || (prodRaw && prodRaw.ma) || (selCand && selCand.ma) || (it && it.ma) || '',
        ten: (prod && prod.ten) || (prodRaw && prodRaw.ten) || (selCand && selCand.ten) || (it && it.ten) || '',
        thuongHieu: (prod && prod.thuongHieu) || '',
        dvt: (prod && prod.dvt) || 'Cái',
        ghiChu: '',
        nhom,
        nhomTen: nodeName(nhom) || nhom || 'Chưa xếp hạng mục',
        tang: resolveProjectFloor(it && it.tang, cur, lines, true),
        sl,
        gia,
        dg,
        tt: noPrice ? 0 : Math.round(sl * dg),
        noPrice,
        blocked: false,
        riskLevel: String((it && it.riskLevel) || 'low'),
        flags,
        done,
        err: errMap[tid] || '',
      }
    })
  }, [rawItems, products, dezonNoi, pickMap, qtyMap, priceMap, ptHidden, doneTids, errMap])

  const filtered = useMemo(() => {
    const q = filterText.trim().toLowerCase()
    if (!q) return enriched
    return enriched.filter(row => {
      const hay = [row.nhom, row.nhomTen, row.tang, row.ma, row.ten, row.thuongHieu].join(' ').toLowerCase()
      return hay.includes(q)
    })
  }, [enriched, filterText])

  const selectedRows = useMemo(() => enriched.filter(r => !r.done && !r.blocked && checked[r.tid]), [enriched, checked])
  const hiddenPriceCount = useMemo(() => selectedRows.filter(r => r.noPrice).length, [selectedRows])
  const uncheckedHighCount = useMemo(() => enriched.filter(r => !r.done && !r.blocked && r.riskLevel === 'high' && !checked[r.tid]).length, [enriched, checked])
  const hasInlineExt = useMemo(() => rawItems.some(it => it && (it.loai === 'phanTho' || it.loai === 'tuNhap')), [rawItems])

  /* Tổng dự kiến tính bằng cpTong_ trên S.lines + Phần thô + các dòng nháp đang tick */
  const totals = useMemo(() => {
    const ctx = projCtx_(cur, projData)
    const curLines = Array.isArray(lines) ? lines : []
    const draftLines = selectedRows
      .filter(r => !r.noPrice && (r.loai === 'tuNhap' || (r.loai === 'sp' && r.gia)))
      .map(r => (r.loai === 'tuNhap'
        ? { soLuong: r.sl, donGiaVon: r.dg, chietKhau: 0, donGiaBan: r.dg, ckKhach: 0, nhom: r.nhom, tang: r.tang }
        : { soLuong: r.sl, donGiaVon: r.gia.donGiaVon, chietKhau: r.gia.chietKhau, donGiaBan: r.gia.donGiaBan, ckKhach: 0, nhom: r.nhom, tang: r.tang }
      ))
    const draftPtRows = selectedRows.filter(r => !r.noPrice && r.loai === 'phanTho')
    const draftPtSec = draftPtRows.length
      ? {
          t: DEZBOT_PT_SEC,
          mode: 'item',
          loai: 'kt_sobo',
          items: draftPtRows.map(r => ({ n: r.ten, dvt: r.dvt, kl: r.sl, dg: r.dg, dgnt: 0, ckKH: 0 })),
        }
      : null
    const draftPT = draftPtSec ? [draftPtSec] : []
    const base = cpTong_(curLines, '', ctx)
    const batchOnly = cpTong_(draftLines, '', { vat: ctx.vat, phanTho: draftPT, ptVat: ctx.ptVat })
    const projected = cpTong_(
      [...curLines, ...draftLines],
      '',
      draftPtSec ? { ...ctx, phanTho: [...(ctx.phanTho || []), draftPtSec] } : ctx,
    )
    return { base, batchOnly, projected, vatPct: Number(ctx.vat) || 0 }
  }, [cur, projData, lines, selectedRows])

  /* Tương thích ngược: chỉ hiện & cộng dự trù ngoài kho kiểu cũ nếu thẻ không có dòng phanTho/tuNhap trong bảng */
  const ngoaiKho = !hasInlineExt && Array.isArray(meta.duTruNgoaiKho) ? meta.duTruNgoaiKho : []
  const extSum = ngoaiKho.reduce((acc, x) => acc + (Number(x && x.soTien) || 0), 0)
  const giaDinh = Array.isArray(meta.giaDinh) ? meta.giaDinh : []
  const canhBao = Array.isArray(p && p.canhBao) ? p.canhBao : []
  const nganSach = Number(meta.nganSach) || 0
  const kieuNganSach = meta.kieuNganSach === 'toi_da' ? 'toi_da' : 'muc_tieu'
  const baoGomVAT = meta.baoGomVAT !== false
  const metricVal = (baoGomVAT ? totals.projected.total : totals.projected.net) + extSum
  const diff = nganSach > 0 ? metricVal - nganSach : 0
  const overBudget = kieuNganSach === 'toi_da' ? diff > 0 : diff > nganSach * 0.05

  const setAllChecked = mode => {
    const next = { ...checked }
    enriched.forEach(r => {
      if (r.done || r.blocked) { next[r.tid] = false; return }
      if (mode === 'all') next[r.tid] = true
      else if (mode === 'none') next[r.tid] = false
      else if (mode === 'safe') next[r.tid] = r.riskLevel !== 'high'
    })
    setChecked(next)
  }

  const canApply = !busy && !syncing && !wrongProj && !expired && selectedRows.length > 0

  async function handleApply() {
    if (!canApply || typeof onApply !== 'function') return
    setBusy(true)
    try {
      const payload = selectedRows.map(r => (r.loai === 'sp'
        ? { tid: r.tid, loai: 'sp', recordId: r.selId, ma: r.ma, ten: r.ten, soLuong: r.sl, tang: r.tang, nhom: r.nhom }
        : { tid: r.tid, loai: r.loai, ten: r.ten, dvt: r.dvt, soLuong: r.sl, donGia: r.dg, tang: r.tang, nhom: r.nhom, ghiChu: r.ghiChu }
      ))
      await onApply(payload)
    } finally {
      setBusy(false)
    }
  }

  return (
    <MrootPortal>
      <div ref={ovRef} className="qsc-ov qs-ai-bov" role="dialog" aria-modal="true" aria-label={'Duyệt bản nháp bóc tách: ' + p.tieuDe}>
        <div className="qsc-dlg qs-ai-bdlg">
          <div className="qs-ai-bhead">
            <div className="qs-ai-bhead-title">
              <h3>{p.tieuDe}</h3>
              <span className="qs-ai-btag">Bản nháp tham khảo — kỹ sư QS cần kiểm tra trước khi áp dụng</span>
            </div>
            <button type="button" className="qsc-x" disabled={busy} aria-label="Đóng bảng duyệt" onClick={onClose}>✕</button>
          </div>

          <div className="qs-ai-bbody">
            {/* Cột trái (~30%) */}
            <aside className="qs-ai-bside">
              <div className="qs-ai-bcard">
                <div className="qs-ai-bcard-lb">Dự án đích</div>
                <div className="qs-ai-bcard-val">{cur ? cur.maDA + ' — ' + (cur.ten || '') : 'Chưa mở dự án'}</div>
                {(wrongProj || syncing || expired) && (
                  <div className="qs-ai-bwarn-box">
                    {wrongProj && <div>Dự án đang mở không khớp dự án đề xuất ({targetMa}).</div>}
                    {syncing && <div>QS đang đồng bộ dữ liệu, tạm khoá áp dụng.</div>}
                    {expired && <div>Đề xuất đã hết hiệu lực, hãy hỏi lại Dezbot.</div>}
                  </div>
                )}
              </div>

              {st && st.msg && Object.keys(errMap).length > 0 && (
                <div className="qs-ai-berr-box" role="alert">
                  {st.msg}
                </div>
              )}

              <div className="qs-ai-bcard">
                <div className="qs-ai-bcard-lb">Tổng hợp dự kiến (tính sống từ danh mục)</div>
                <div className="qs-ai-bsum-row"><span>Hiện có trên dự án</span><b>{numFmt(totals.base.net)}</b></div>
                <div className="qs-ai-bsum-row"><span>Lô đang chọn ({selectedRows.length} dòng)</span><b>{numFmt(totals.batchOnly.net)}</b></div>
                {totals.batchOnly.ptBan > 0 && (
                  <div className="qs-ai-bsum-row"><span>Trong đó Phần thô (3.1)</span><b>{numFmt(totals.batchOnly.ptBan)}</b></div>
                )}
                <div className="qs-ai-bsum-row"><span>Dự kiến trước VAT</span><b>{numFmt(totals.projected.net)}</b></div>
                <div className="qs-ai-bsum-row"><span>VAT ({totals.vatPct}%)</span><b>{numFmt(totals.projected.vat)}</b></div>
                <div className="qs-ai-bsum-row strong"><span>Dự kiến sau VAT</span><b>{numFmt(totals.projected.total)}</b></div>
                {extSum > 0 && (
                  <div className="qs-ai-bsum-row"><span>Dự trù ngoài kho</span><b>{numFmt(extSum)}</b></div>
                )}
                {nganSach > 0 && (
                  <div className="qs-ai-btarget">
                    <div className="qs-ai-bsum-row">
                      <span>{kieuNganSach === 'toi_da' ? 'Trần tối đa' : 'Mục tiêu'} ({baoGomVAT ? 'sau VAT' : 'trước VAT'})</span>
                      <b>{numFmt(nganSach)}</b>
                    </div>
                    <div className="qs-ai-bsum-row">
                      <span>Chênh lệch</span>
                      <b className={overBudget ? 'qs-ai-bneg' : 'qs-ai-bpos'}>
                        {diff >= 0 ? '+' : ''}{numFmt(diff)}
                      </b>
                    </div>
                  </div>
                )}
                {hiddenPriceCount > 0 && (
                  <div className="qs-ai-bnote">Có {hiddenPriceCount} dòng đang ẩn giá hoặc chưa có giá (hiển thị &ldquo;—&rdquo;, không cộng vào tổng).</div>
                )}
                {uncheckedHighCount > 0 && (
                  <div className="qs-ai-bnote">Có {uncheckedHighCount} dòng cần rà soát đang bỏ chọn mặc định (bấm &ldquo;Chọn tất cả&rdquo; hoặc tick từng dòng để cộng vào tổng).</div>
                )}
              </div>

              {ngoaiKho.length > 0 && (
                <div className="qs-ai-bcard">
                  <div className="qs-ai-bcard-lb">Dự trù ngoài kho SP</div>
                  <ul className="qs-ai-blist">
                    {ngoaiKho.map((x, i) => (
                      <li key={i}>
                        <span>{x.nhom ? x.nhom + ' ' : ''}{x.ten}</span>
                        <b>{numFmt(x.soTien)}</b>
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {giaDinh.length > 0 && (
                <div className="qs-ai-bcard">
                  <div className="qs-ai-bcard-lb">Giả định tính toán</div>
                  <ul className="qs-ai-blist bullets">
                    {giaDinh.map((g, i) => <li key={i}>{g}</li>)}
                  </ul>
                </div>
              )}

              {canhBao.length > 0 && (
                <div className="qs-ai-bcard warn">
                  <div className="qs-ai-bcard-lb">Cảnh báo</div>
                  <ul className="qs-ai-blist bullets">
                    {canhBao.map((w, i) => <li key={i}>{w}</li>)}
                  </ul>
                </div>
              )}

              {typeof onRefine === 'function' && (
                <div className="qs-ai-bcard">
                  <div className="qs-ai-bcard-lb">Tinh chỉnh nhanh bằng chat</div>
                  <div className="qs-ai-bchips">
                    {REFINE_PROMPTS.map(q => (
                      <button key={q} type="button" className="qs-ai-bchip" disabled={busy} onClick={() => onRefine(q)}>{q}</button>
                    ))}
                  </div>
                </div>
              )}
            </aside>

            {/* Cột phải (~70%) */}
            <section className="qs-ai-bmain">
              <div className="qs-ai-btoolbar">
                <input
                  type="text"
                  className="qs-ai-bsearch"
                  placeholder="Lọc theo hạng mục, tầng, mã / tên SP, hãng..."
                  value={filterText}
                  onChange={e => setFilterText(e.target.value)}
                />
                <div className="qs-ai-bbtns">
                  <button type="button" className="qsc-btn" onClick={() => setAllChecked('all')}>Chọn tất cả</button>
                  <button type="button" className="qsc-btn" onClick={() => setAllChecked('safe')}>Chỉ dòng an toàn</button>
                  <button type="button" className="qsc-btn" onClick={() => setAllChecked('none')}>Bỏ chọn</button>
                </div>
              </div>

              <div className="qs-ai-btbl-wrap">
                <table className="qs-ai-btbl">
                  <thead>
                    <tr>
                      <th className="col-chk">Chọn</th>
                      <th>Hạng mục</th>
                      <th>Tầng</th>
                      <th>Sản phẩm &amp; đổi nhanh</th>
                      <th>Hãng</th>
                      <th>ĐVT</th>
                      <th className="col-num">SL</th>
                      <th className="col-num">Đơn giá</th>
                      <th className="col-num">Thành tiền</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filtered.map(row => (
                      <tr key={row.tid} className={`${row.done ? 'done' : ''}${row.riskLevel === 'high' ? ' risk-high' : ''}`}>
                        <td className="col-chk">
                          <input
                            type="checkbox"
                            checked={!row.done && !row.blocked && !!checked[row.tid]}
                            disabled={busy || row.done || row.blocked}
                            aria-label={'Chọn ' + row.ten}
                            onChange={e => setChecked(prev => ({ ...prev, [row.tid]: e.target.checked }))}
                          />
                        </td>
                        <td>
                          <div className="qs-ai-bhm">{row.nhomTen}</div>
                          <div className="qs-ai-bsub">{row.nhom}</div>
                        </td>
                        <td>{row.tang || 'Chưa phân tầng'}</td>
                        <td>
                          <div className="qs-ai-bprod">{row.ten}</div>
                          <div className="qs-ai-bsub">
                            {row.ma}
                            {row.loai === 'phanTho' && <span className="qs-ai-bbadge pt">Phần thô 3.1</span>}
                            {row.loai === 'tuNhap' && <span className="qs-ai-bbadge ext">Ngoài kho</span>}
                            {row.riskLevel === 'high' && <span className="qs-ai-bbadge high">Cần rà soát</span>}
                            {row.flags.map(fl => (
                              <span key={fl} className="qs-ai-bbadge mid">{FLAG_LABELS[fl] || fl}</span>
                            ))}
                            {row.done && <span className="qs-ai-bbadge ok">Đã ghi</span>}
                          </div>
                          {row.ghiChu && <div className="qs-ai-bsub">{row.ghiChu}</div>}
                          {row.cands.length > 1 && !row.done && (
                            <select
                              className="qs-ai-bsel"
                              value={row.selId}
                              disabled={busy}
                              aria-label={'Đổi sản phẩm cho ' + row.ten}
                              onChange={e => setPickMap(prev => ({ ...prev, [row.tid]: e.target.value }))}
                            >
                              {row.cands.map(c => (
                                <option key={String(c.recordId)} value={String(c.recordId)}>
                                  {(c.ma ? c.ma + ' — ' : '') + c.ten}
                                </option>
                              ))}
                            </select>
                          )}
                          {row.err && <div className="qs-ai-berr">{row.err}</div>}
                        </td>
                        <td>{row.thuongHieu || '—'}</td>
                        <td>{row.dvt}</td>
                        <td className="col-num">
                          <input
                            type="number"
                            min="0.01"
                            step="any"
                            className="qs-ai-bqty"
                            disabled={busy || row.done}
                            value={qtyMap[row.tid] ?? row.sl}
                            onChange={e => {
                              const v = Number(e.target.value)
                              setQtyMap(prev => ({ ...prev, [row.tid]: Number.isFinite(v) && v > 0 ? v : 1 }))
                            }}
                          />
                        </td>
                        <td className="col-num">
                          {(row.loai === 'phanTho' || row.loai === 'tuNhap') && !row.done && !row.blocked && !colDenied('boc', 'donGia') ? (
                            <input
                              type="number"
                              min="0"
                              step="1000"
                              className="qs-ai-bprice"
                              disabled={busy}
                              aria-label={'Đơn giá trước VAT cho ' + row.ten}
                              value={priceMap[row.tid] ?? row.dg}
                              onChange={e => {
                                const v = Number(e.target.value)
                                setPriceMap(prev => ({ ...prev, [row.tid]: Number.isFinite(v) && v >= 0 ? Math.round(v) : 0 }))
                              }}
                            />
                          ) : (row.noPrice ? '—' : ptQty(row.dg))}
                        </td>
                        <td className="col-num">{row.noPrice ? '—' : ptQty(row.tt)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          </div>

          <div className="qs-ai-bfoot">
            <span className="qs-ai-bfoot-info">
              Đang chọn <b>{selectedRows.length}</b>/{enriched.length} dòng
            </span>
            <button type="button" className="qsc-btn" disabled={busy} onClick={onClose}>Đóng</button>
            <button type="button" className="qsc-btn blue" disabled={!canApply} onClick={handleApply}>
              {busy
                ? 'Đang áp dụng...'
                : 'Áp dụng (' + selectedRows.length + ' dòng) vào ' + (cur ? cur.maDA + (cur.ten ? ' — ' + cur.ten : '') : 'dự án')}
            </button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
