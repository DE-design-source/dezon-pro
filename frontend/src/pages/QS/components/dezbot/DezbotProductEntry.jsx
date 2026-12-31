import { useEffect, useMemo, useRef, useState } from 'react'
import { loadSpecs, specsNow } from '../../api/specs'
import { mediaUrl } from '../../api/files'
import { useQsStore } from '../../state/store'
import { money, tkNum_ } from '../../lib/format'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { MrootPortal } from '../common/Mroot'
import { qsConfirm, qsToast } from '../common/dialogs'
import { escOnTop_ } from '../project/projectShell'
import { impUploadFiles_, pickFiles_ } from '../importer/imgUpload'
import { applyNganh, cellOf, checkRow, CK, colsOf, fieldsOf, GIA, HM, MAX_ROWS, NGANH, newRow, rowEmpty, rowName, TEN } from './productEntry'
import './DezbotTakeoffModal.css'
import './DezbotProductEntry.css'

const TRANG = 50
const GOI_Y = { 'THƯƠNG HIỆU': 'thuongHieu', 'NHÀ CUNG CẤP': 'ncc' }
const RONG = { [TEN]: 'w3', [HM]: 'w2', 'DÒNG SẢN PHẨM': 'w2' }
const rongCot = f => RONG[f[0]] || (f[2] === 'num' ? 'w0' : f[2] === 'area' ? 'w2' : '')
/* biểu mẫu 1 sản phẩm: thứ tự trường của hai nhóm đầu, còn lại vào nhóm Thông số */
const NHOM_CHUNG = [HM, 'DÒNG SẢN PHẨM', TEN, 'MÃ SẢN PHẨM', 'THƯƠNG HIỆU', 'NHÀ CUNG CẤP']
const NHOM_GIA = [GIA, CK, 'ĐƠN VỊ TÍNH']

/* Một ô nhập theo kiểu trường; giá bán lẻ hiện có dấu chấm khi không gõ */
function Cell({ f, row, info, bad, dis, form, dl, onChange }) {
  const [focus, setFocus] = useState(false)
  const lb = f[0], v = row.raw[lb] == null ? '' : String(row.raw[lb])
  const p = { disabled: dis, 'aria-label': f[1], 'aria-invalid': bad || undefined, title: form ? undefined : v }
  const chon = f[2] === 'hm' || (lb === HM && info.opts.length > 0)
  if (chon) return (
    <select {...p} value={v} onChange={e => onChange(e.target.value)}>
      <option value="">Chọn hạng mục</option>
      {v && info.opts.indexOf(v) < 0 && <option value={v}>{v} (không thuộc ngành)</option>}
      {info.opts.map(o => <option key={o} value={o}>{o}</option>)}
    </select>
  )
  if (form && f[2] === 'area') return <textarea {...p} rows={2} placeholder={f[5] || ''} value={v} onChange={e => onChange(e.target.value)} />
  const so = lb === GIA && !focus && v.trim() && tkNum_(v) > 0
  return (
    <input {...p} type="text" inputMode={f[2] === 'num' ? 'decimal' : undefined} className={f[2] === 'num' ? 'num' + (lb === GIA || lb === CK ? ' von' : '') : undefined} list={dl}
      placeholder={form ? f[5] || '' : info.req ? 'Cần điền' : ''} value={so ? money(tkNum_(v)) : v} onFocus={() => setFocus(true)} onBlur={() => setFocus(false)} onChange={e => onChange(e.target.value)} />
  )
}

function Anh({ row, dis, busy, to, onPick, onDel }) {
  const ten = rowName(row) || 'sản phẩm', cls = to ? ' to' : ''
  if (busy) return <span className={'qs-ai-pf-up' + cls}>Đang tải…</span>
  if (!row.anh) return (
    <button type="button" className={'qs-ai-pf-add' + cls} disabled={dis} title="Tải ảnh chính" aria-label={'Tải ảnh chính cho ' + ten} onClick={onPick}>
      <QsIcon name={to ? 'image' : 'camera'} size={to ? 18 : 14} />{to && <><b>Tải ảnh chính</b><span>Bấm để chọn ảnh</span></>}
    </button>
  )
  return (
    <span className={'qs-ai-pf-img' + cls}>
      <img src={mediaUrl(row.anh)} alt="" />
      <button type="button" disabled={dis} title="Bỏ ảnh" aria-label={'Bỏ ảnh của ' + ten} onClick={onDel}><QsIcon name="x" size={10} stroke={2.6} /></button>
    </span>
  )
}

/* Điền nhanh một cột cho mọi dòng (file nhà cung cấp hay thiếu thương hiệu, nhà cung cấp, hạng mục) */
function DienNhanh({ cols, hm, goiY, dis, onFill }) {
  const [lb, setLb] = useState('NHÀ CUNG CẤP')
  const [v, setV] = useState('')
  const f = cols.find(x => x[0] === lb) || cols[0]
  if (!f) return null
  const chon = f[0] === HM && hm.length > 0
  const dien = () => { if (v.trim()) { onFill(f, v.trim()); setV('') } }
  return (
    <div className="qs-ai-pf-fill" role="group" aria-label="Điền ô trống cho mọi dòng">
      <label>Điền ô trống
        <select title="Cột cần điền" value={f[0]} disabled={dis} onChange={e => { setLb(e.target.value); setV('') }}>{cols.filter(x => x[0] !== TEN && x[0] !== 'MÃ SẢN PHẨM').map(x => <option key={x[0]} value={x[0]}>{x[1]}</option>)}</select>
      </label>
      {chon ? <select aria-label="Giá trị điền" value={v} disabled={dis} onChange={e => setV(e.target.value)}><option value="">Chọn hạng mục</option>{hm.map(h => <option key={h} value={h}>{h}</option>)}</select>
        : <input aria-label="Giá trị điền" placeholder="Giá trị" list="qs-ai-pf-dl-fill" value={v} disabled={dis} onChange={e => setV(e.target.value)} onKeyDown={e => { if (e.key === 'Enter') dien() }} />}
      <datalist id="qs-ai-pf-dl-fill">{(goiY[f[0]] || []).map(x => <option key={x} value={x} />)}</datalist>
      <button type="button" className="qsc-btn" disabled={dis || !v.trim()} onClick={dien}>Điền</button>
    </div>
  )
}

/* Hộp bảng nhập sản phẩm mới: 1 sản phẩm = biểu mẫu, nhiều sản phẩm = bảng. Ghi qua onSave (dezbot/useProductEntry.js) */
export default function DezbotProductEntry({ form, onPatch, onSave, onClose }) {
  const products = useQsStore(s => s.products)
  const [specs, setSpecs] = useState(specsNow)
  const [specErr, setSpecErr] = useState('')
  const [lan, setLan] = useState(0)
  const [all, setAll] = useState(false)
  const [page, setPage] = useState(0)
  const [chiLoi, setChiLoi] = useState(null)   // Set id dòng cần sửa lúc bấm lọc (dòng sửa xong không biến mất khi đang gõ)
  const [up, setUp] = useState({})
  const [soat, setSoat] = useState(false)   // đã bấm Thêm mà còn ô sai: từ lúc này mới tô đỏ ô còn trống
  const ovRef = useRef(null)
  const { rows, loai } = form
  const busy = form.st === 'dang'
  const closeRef = useRef(onClose)
  closeRef.current = onClose

  useEffect(() => {
    if (specs) return undefined
    let bo = false
    loadSpecs().then(s => { if (!bo) setSpecs(s) }, e => { if (!bo) setSpecErr(String((e && e.message) || 'Không tải được thông số ngành')) })
    return () => { bo = true }
  }, [specs, lan])
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape' && !busy && escOnTop_(ovRef.current)) closeRef.current() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [busy])

  const fields = useMemo(() => (specs ? fieldsOf(loai, specs) : []), [loai, specs])
  const cols = useMemo(() => (specs ? colsOf(fields, rows, loai, specs, all) : []), [fields, rows, loai, specs, all])
  const goiY = useMemo(() => {
    const out = {}
    Object.entries(GOI_Y).forEach(([lb, k]) => { out[lb] = [...new Set((products || []).map(p => String(p[k] || '').trim()).filter(Boolean))].sort((a, b) => a.localeCompare(b, 'vi')) })
    return out
  }, [products])

  const coDl = rows.filter(r => !rowEmpty(r))
  const loiRows = specs && loai ? coDl.filter(r => checkRow(r, loai, specs).loi.length) : []
  const dangTai = Object.values(up).some(Boolean)
  const hien = chiLoi ? rows.filter(r => chiLoi.has(r.id)) : rows
  const nTrang = Math.max(1, Math.ceil(hien.length / TRANG)), tr = Math.min(page, nTrang - 1)
  const trang = hien.slice(tr * TRANG, tr * TRANG + TRANG)
  const mot = rows.length === 1
  const hmChung = specs && loai ? cellOf([HM, '', 'hm', 1], rows[0] || newRow(), loai, specs).opts : []

  const setRow = (id, fn) => onPatch(f => ({ rows: f.rows.map(r => (r.id === id ? { ...fn(r), loi: '' } : r)) }))
  const setVal = (id, lb, v) => setRow(id, r => ({ ...r, raw: { ...r.raw, [lb]: v } }))
  const themDong = mau => {
    if (rows.length >= MAX_ROWS) { qsToast('Tối đa ' + MAX_ROWS + ' sản phẩm mỗi lần'); return }
    onPatch(f => ({ rows: f.rows.concat({ ...newRow(mau ? { ...mau.raw } : (f.rows[0] && f.rows[0].raw[HM] ? { [HM]: f.rows[0].raw[HM] } : {})), anh: mau ? mau.anh : '' }) }))
    setChiLoi(null)
    setPage(Math.floor(rows.length / TRANG))
  }
  const xoaDong = async r => {
    if (!rowEmpty(r) && !await qsConfirm({ title: 'Bỏ "' + (rowName(r) || 'dòng này') + '" khỏi bảng?', note: 'Sản phẩm này chưa được lưu nên thông tin đã nhập sẽ mất.', ok: 'Bỏ', nguyHiem: true })) return
    onPatch(f => { const con = f.rows.filter(x => x.id !== r.id); return { rows: con.length ? con : [newRow()] } })
  }
  /* điền 1 giá trị vào các ô còn trống của cột (hạng mục: cả ô không thuộc ngành) */
  const dienNhanh = (f, v) => onPatch(x => ({ rows: x.rows.map(r => {
    const info = cellOf(f, r, loai, specs), cu = String(r.raw[f[0]] == null ? '' : r.raw[f[0]]).trim()
    return info.na || (cu && !(f[0] === HM && info.opts.length && info.opts.indexOf(cu) < 0)) ? r : { ...r, raw: { ...r.raw, [f[0]]: v }, loi: '' }
  }) }))
  const taiAnh = r => pickFiles_(false, 'image/*', async fs => {
    if (!fs.length) return
    setUp(u => ({ ...u, [r.id]: true }))
    try { const t = await impUploadFiles_(fs.slice(0, 1)); if (t[0]) setRow(r.id, x => ({ ...x, anh: t[0] })) } finally { setUp(u => ({ ...u, [r.id]: false })) }
  })
  /* danh sách gợi ý dùng chung cho các ô cùng cột + cùng hạng mục */
  const dls = {}
  const dlOf = (f, i, info) => {
    const ds = goiY[f[0]] || (f[2] === 'sel' && f[0] !== HM ? info.opts : [])
    if (!ds.length) return undefined
    const k = i + '|' + ds.join('|')
    if (!dls[k]) dls[k] = { id: 'qs-ai-pf-dl-' + Object.keys(dls).length, ds }
    return dls[k].id
  }
  const o = (f, i, r, bieuMau) => {
    const info = cellOf(f, r, loai, specs), coChu = !!String(r.raw[f[0]] == null ? '' : r.raw[f[0]]).trim()
    const bad = !!checkRow(r, loai, specs).do[f[0]] && !rowEmpty(r) && (soat || coChu)
    return { info, bad, el: info.na ? null : <Cell f={f} row={r} info={info} bad={bad} dis={busy} form={bieuMau} dl={dlOf(f, i, info)} onChange={v => setVal(r.id, f[0], v)} /> }
  }
  const loiCua = r => [r.loi].concat(rowEmpty(r) ? [] : checkRow(r, loai, specs).loi.filter(x => soat || !/^(thiếu|chưa)/.test(x))).filter(Boolean).join(', ')
  /* còn ô sai: đưa con trỏ tới ô đầu tiên thay vì khoá nút mà không nói vì sao */
  const them = () => {
    if (loai && !loiRows.length) { onSave(); return }
    setSoat(true)
    if (loiRows.length) { setChiLoi(null); setPage(Math.floor(rows.indexOf(loiRows[0]) / TRANG)) }
    setTimeout(() => { const e = ovRef.current && ovRef.current.querySelector('[aria-invalid="true"]'); if (e) { e.focus(); e.scrollIntoView({ block: 'nearest', inline: 'center' }) } }, 60)
  }
  const chonNganh = (
    <select aria-label="Ngành hàng" aria-invalid={(soat && !loai) || undefined} value={loai} disabled={busy || !specs} onChange={e => { const v = e.target.value; onPatch(f => ({ loai: v, rows: applyNganh(f.rows, v, specs) })); setChiLoi(null) }}>
      <option value="">Chọn ngành hàng</option>
      {NGANH.map(x => <option key={x[0]} value={x[0]}>{x[1]}</option>)}
    </select>
  )
  const nutThongSo = loai && <button type="button" className="qsc-btn" aria-pressed={all} disabled={!specs} onClick={() => setAll(v => !v)}><QsIcon name="sliders" size={13} />{all ? 'Bớt thông số' : 'Thêm thông số'}</button>

  let than
  if (!specs) than = specErr
    ? <StatusView kind="error" message={specErr} onRetry={() => { setSpecErr(''); setLan(n => n + 1) }} />
    : <StatusView kind="loading" />
  else if (mot) {
    const r = rows[0], loi = loiCua(r)
    const o1 = f => {
      const x = o(f, cols.indexOf(f), r, true)
      return x.info.na ? null : (
        <label key={f[0]} className={'qs-ai-pf-fld' + (f[2] === 'area' || f[0] === TEN ? ' wide' : '')}>
          <span>{f[1]}{x.info.req && <b className="qs-ai-pf-star"> *</b>}</span>
          {x.el}
        </label>
      )
    }
    const lay = ds => ds.map(lb => cols.find(f => f[0] === lb)).filter(Boolean)
    const can = cols.filter(f => { const i = cellOf(f, r, loai, specs); return !i.na && i.req })
    const daDien = can.filter(f => String(r.raw[f[0]] == null ? '' : r.raw[f[0]]).trim()).length
    const ts = cols.filter(f => NHOM_CHUNG.indexOf(f[0]) < 0 && NHOM_GIA.indexOf(f[0]) < 0)
    than = (
      <div className="qs-ai-pf-one">
        <aside className="qs-ai-pf-side">
          <Anh row={r} to dis={busy} busy={up[r.id]} onPick={() => taiAnh(r)} onDel={() => setRow(r.id, x => ({ ...x, anh: '' }))} />
          {loai && can.length > 0 && (
            <div className="qs-ai-pf-prog">
              <span>Ô bắt buộc <b>{daDien}/{can.length}</b></span>
              <i><em className={daDien === can.length ? 'du' : undefined} style={{ width: daDien / can.length * 100 + '%' }} /></i>
            </div>
          )}
        </aside>
        <div className="qs-ai-pf-scroll">
          {loi && !rowEmpty(r) && <div className="qs-ai-pf-err" role="alert">Cần sửa: {loi}</div>}
          <section className="qs-ai-pf-grp">
            <h4>Thông tin chung</h4>
            <div className="qs-ai-pf-form">
              <label className="qs-ai-pf-fld"><span>Ngành hàng<b className="qs-ai-pf-star"> *</b></span>{chonNganh}</label>
              {lay(NHOM_CHUNG).map(o1)}
            </div>
          </section>
          <section className="qs-ai-pf-grp">
            <h4>Giá bán</h4>
            <div className="qs-ai-pf-form">{lay(NHOM_GIA).map(o1)}</div>
          </section>
          {loai && (
            <section className="qs-ai-pf-grp">
              <h4>Thông số {nutThongSo}</h4>
              {ts.length ? <div className="qs-ai-pf-form">{ts.map(o1)}</div> : <p>Chưa có thông số bắt buộc. Bấm Thêm thông số nếu muốn nhập chi tiết.</p>}
            </section>
          )}
        </div>
      </div>
    )
  } else than = (<>
    <div className="qs-ai-btbl-wrap qs-ai-pf-wrap">
      <table className="qs-ai-btbl qs-ai-pf-tbl">
        <thead><tr><th className="c1">STT</th><th className="c2">Ảnh</th>
          {cols.map(f => <th key={f[0]} className={rongCot(f) + (f[0] === TEN ? ' c3' : '')}>{f[1]}{(f[3] || trang.some(r => cellOf(f, r, loai, specs).req)) && <b className="qs-ai-pf-star"> *</b>}</th>)}
          <th className="c9" aria-label="Thao tác" /></tr></thead>
        <tbody>{trang.map((r, k) => {
          const loi = loiCua(r)
          return (
            <tr key={r.id}>
              <td className="qs-ai-pf-stt c1" title={r.nguon || undefined}>{(chiLoi ? rows.indexOf(r) : tr * TRANG + k) + 1}{loi && <span className="qs-ai-pf-warn" title={loi} aria-label={loi}>!</span>}</td>
              <td className="c2"><Anh row={r} dis={busy} busy={up[r.id]} onPick={() => taiAnh(r)} onDel={() => setRow(r.id, x => ({ ...x, anh: '' }))} /></td>
              {cols.map((f, i) => {
                const x = o(f, i, r, false)
                return x.info.na ? <td key={f[0]} className="na" title={'Không áp dụng cho ' + (r.raw[HM] || 'hạng mục này')}>-</td> : <td key={f[0]} className={'o' + (x.bad ? ' bad' : '') + (f[0] === TEN ? ' c3' : '')}>{x.el}{f[0] === TEN && r.loi && <div className="qs-ai-berr">{r.loi}</div>}</td>
              })}
              <td className="qs-ai-pf-act c9">
                <button type="button" disabled={busy} title="Nhân bản dòng" aria-label={'Nhân bản ' + (rowName(r) || 'dòng ' + (k + 1))} onClick={() => themDong(r)}><QsIcon name="copy" size={13} /></button>
                <button type="button" className="del" disabled={busy} title="Bỏ dòng" aria-label={'Bỏ ' + (rowName(r) || 'dòng ' + (k + 1))} onClick={() => xoaDong(r)}><QsIcon name="trash" size={13} /></button>
              </td>
            </tr>
          )
        })}</tbody>
      </table>
    </div>
    <button type="button" className="qs-ai-pf-more" disabled={busy} onClick={() => themDong(null)}><QsIcon name="plus" size={13} />Thêm dòng</button>
  </>)

  const nhac = !coDl.length ? 'Chưa nhập sản phẩm nào' : !loai ? 'Chọn ngành hàng trước khi thêm' : loiRows.length ? (mot ? 'Còn ô bắt buộc chưa điền đúng' : loiRows.length + '/' + coDl.length + ' sản phẩm cần bổ sung') : dangTai ? 'Đang tải ảnh lên' : ''
  const conThieu = !nhac && coDl.some(r => checkRow(r, loai, specs).thieu.length)
  return (
    <MrootPortal>
      <div className="qsc-ov qs-ai-bov" ref={ovRef}>
        <div className={'qsc-dlg qs-ai-bdlg qs-ai-pf-dlg' + (mot ? ' one' : '')} role="dialog" aria-modal="true" aria-label="Nhập sản phẩm mới">
          <div className="qs-ai-bhead">
            <div className="qs-ai-pf-ttl">
              <span className="qs-ai-pf-ic"><QsIcon name="layers" size={18} /></span>
              <div><h3>Nhập sản phẩm mới</h3><span className="qs-ai-pf-file">{form.fileName ? form.fileName + ' · ' : ''}{mot ? 'Điền thông tin rồi bấm Thêm sản phẩm' : rows.length + ' sản phẩm'}</span></div>
            </div>
            <button type="button" className="qs-ai-pf-x" disabled={busy} title="Đóng, thông tin đã nhập được giữ trong hội thoại" aria-label="Đóng bảng nhập sản phẩm" onClick={onClose}><QsIcon name="x" size={16} /></button>
          </div>
          {!mot && (
            <div className="qs-ai-btoolbar qs-ai-pf-bar">
              <div className="qs-ai-pf-sel">
                <label>Ngành hàng {chonNganh}</label>
                {specs && <DienNhanh cols={cols} hm={hmChung} goiY={goiY} dis={busy} onFill={dienNhanh} />}
              </div>
              <div className="qs-ai-bbtns">
                {(loiRows.length > 0 || chiLoi) && <button type="button" className="qsc-btn qs-ai-pf-loc" aria-pressed={!!chiLoi} onClick={() => { setChiLoi(chiLoi ? null : new Set(loiRows.map(r => r.id))); setPage(0) }}>{chiLoi ? 'Hiện mọi dòng' : 'Cần bổ sung (' + loiRows.length + ')'}</button>}
                {nutThongSo}
              </div>
            </div>
          )}
          {form.canhBao.length > 0 && <ul className="qs-ai-prop-warn">{form.canhBao.map(w => <li key={w}>{w}</li>)}</ul>}
          {than}
          {Object.values(dls).map(d => <datalist key={d.id} id={d.id}>{d.ds.map(x => <option key={x} value={x} />)}</datalist>)}
          <div className="qs-ai-bfoot">
            <span className="qs-ai-bfoot-info" role="status">{busy ? form.msg : nhac || form.msg || (conThieu ? 'Còn thiếu ô có dấu *, bổ sung sau vẫn được' : 'Đã đủ thông tin, có thể thêm')}</span>
            {nTrang > 1 && !mot && (
              <span className="qs-ai-pf-pg">
                <button type="button" className="qsc-btn" disabled={!tr} onClick={() => setPage(tr - 1)}>Trước</button>
                Trang {tr + 1}/{nTrang}
                <button type="button" className="qsc-btn" disabled={tr >= nTrang - 1} onClick={() => setPage(tr + 1)}>Sau</button>
              </span>
            )}
            {mot && <button type="button" className="qsc-btn" disabled={busy || !specs} onClick={() => themDong(null)}><QsIcon name="plus" size={13} />Nhập nhiều sản phẩm</button>}
            <button type="button" className="qsc-btn blue" disabled={busy || !specs || !coDl.length || dangTai} onClick={them}>{busy ? 'Đang lưu…' : 'Thêm ' + (coDl.length > 1 ? coDl.length + ' ' : '') + 'sản phẩm'}</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
