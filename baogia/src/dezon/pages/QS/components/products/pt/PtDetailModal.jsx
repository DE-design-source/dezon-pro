import { useEffect, useRef, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import ImgViewer from '../../common/ImgViewer'
import { MrootPortal } from '../../common/Mroot'
import { mediaUrl } from '../../../api/files'
import { money, safeUrl_, ptN, ptQty } from '../../../lib/format.js'
import { ctOf_, ptVal_, ptLoaiGop_, PT_LOAI } from '../../../lib/phantho.js'
import { projDataSet_ } from '../../../state/projData'
import { qsToast } from '../../common/dialogs'
import { ptInfo_, ptInfoKey_, ptInfoUser_ } from './ptCore'
import { usePtUi } from '../../phantho/ptState'
import { useSpItems } from '../list/spItems'
import { ptGia_, ptPctVn_, ptMoTa_, ptColHide_, ptRowHid_ } from './ptModel'

/* Popup "Thông tin công tác" của Danh sách SP (ptModal_ + ptDetailParts_ + ptInfoEditModal_ / ptInfoSaveModal_ / ptInfoForm_,
   PUB/sanpham.js:1427-1471, phantho.js:1756-1898): 2 cột giống popup Thông tin sản phẩm - ảnh, khối giá, rồi các nhóm theo cột
   bảng Phần thô của Bóc tách: Thông tin, Mô tả (việc con), Giá; sau đó ghi chú, phạm vi, tài liệu. Giá ẩn theo cùng quyền với cột bảng. Công tác CSDL: nút "Sửa công tác" (CtEditModal); bản dựng sẵn: "Sửa thông tin" (qs_ptinfo / projData.ptInfo).
   Props: r (dòng của bảng: {si, ii, sec, a}), ovr, projData, onClose(), onEditCt(ct), onAdd(r) */
const lines_ = t => String(t || '').split(/\r?\n/).map(x => x.trim()).filter(Boolean)

function KV({ k, v, cls, row }) {
  if (v == null || v === '') return null
  const dai = !row && (String(v).length > 20 || String(k).length > 14)
  return <div className={'qsppt-spec' + (dai ? ' stack' : '')}><span className="k">{k}</span><span className={'v' + (cls ? ' ' + cls : '')}>{v}</span></div>
}
function Notes({ text }) {
  const ls = lines_(text); if (!ls.length) return null
  return <div className="qsppt-notes">{ls.map((l, i) => <div key={i} className="qsppt-note">{l}</div>)}</div>
}
function Bullets({ text }) {
  const ls = lines_(text); if (!ls.length) return null
  return <ul className="qsppt-uls">{ls.map((l, i) => <li key={i}>{l}</li>)}</ul>
}
export default function PtDetailModal({ r, ovr, projData, onClose, onEditCt, onAdd }) {
  const [sua, setSua] = useState(false)
  useSpItems()
  // mục nhỏ của quyền + ẩn theo người tạo: đơn giá / giá đại lý (lợi nhuận cần cả hai)
  const hDg = ptColHide_('dg') || ptRowHid_(r, 'dg'), hNt = ptColHide_('dgnt') || ptRowHid_(r, 'dgnt'), hLn = ptColHide_('lnvnd') || ptRowHid_(r, 'lnvnd')
  // S._ptContractor của bản gốc: nhà thầu chọn ở Bóc tách 3.1 trong phiên (phantho/ptState, chỉ đọc)
  const contractor = usePtUi(s => s.contractor)
  const [idx, setIdx] = useState(0)
  const [view, setView] = useState('')
  const sec = r.sec, a = r.a, ii = r.ii
  const ctr = ctOf_(a)
  const ten = String(a[0]), dvt = ptVal_(sec, a, 'dvt', ovr)
  let gc = ptVal_(sec, a, 'gc', ovr)
  const dgBan = (sec.mode === 'area') ? (Number(sec.up) || 0) : ptVal_(sec, a, 'dg', ovr), dgNT = ptVal_(sec, a, 'dgnt', ovr)
  const inf = ctr ? { anh: ctr.hinhAnh || '', model: '', ts: ctr.thongSo || '', gc: '', pv: ctr.phamVi || '', tl: ctr.linkTaiLieu || '' } : ptInfo_(ten, projData)
  const imgs = String(inf.anh || '').split(/[\n,]/).map(s => s.trim()).filter(Boolean).map(mediaUrl)
  const gcGoc = gc; if (inf.gc) gc = inf.gc
  const loai = PT_LOAI.filter(x => x[0] === ptLoaiGop_(sec.loai))[0] || PT_LOAI[0]
  const gia = ptGia_(r, ovr)
  const n = imgs.length, at = n ? (((idx % n) + n) % n) : 0
  const go = d => { if (n > 1) setIdx(i => (((i + d) % n) + n) % n) }
  const goRef = useRef(go); goRef.current = go
  const viewRef = useRef(view); viewRef.current = view
  const closeRef = useRef(onClose); closeRef.current = onClose

  useEffect(() => {
    const key = e => {
      if (viewRef.current) return
      if (e.key === 'Escape') { closeRef.current(); return }
      const t = document.activeElement ? document.activeElement.tagName : ''
      if (t === 'INPUT' || t === 'TEXTAREA' || t === 'SELECT') return
      if (e.key === 'ArrowLeft') { e.preventDefault(); goRef.current(-1) }
      else if (e.key === 'ArrowRight') { e.preventDefault(); goRef.current(1) }
    }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  }, [])

  const thieu = []
  const moTa = ptMoTa_(inf.ts)
  if (!imgs.length) thieu.push('ảnh'); if (!moTa) thieu.push('mô tả')
  if (!gc) thieu.push('ghi chú'); if (!inf.pv) thieu.push('phạm vi ứng dụng')
  const kl = sec.mode === 'item' ? ptN(ptVal_(sec, a, 'kl', ovr)) : 0
  // Tên, dòng sản phẩm (nhóm) đã ở cột trái, loại báo giá ở đầu hộp: nhóm Thông tin không lặp lại
  const chinh = [['Mã sản phẩm', (ctr && ctr.maSP) || ''],
    ['Nhà cung cấp / nhà thầu', (ctr && ctr.ncc) || ''], ['Đơn vị tính', dvt], ['Khối lượng', kl ? ptQty(kl) : ''],
    ['Tên / model', inf.model || ''], ['Nhà thầu đang chọn', contractor || '']].filter(x => x[1] != null && x[1] !== '')
  const nhom = String(sec.t).split('\n')[0]
  // Nhóm Giá: [khoá cột (quyền), nhãn, giá trị, lớp màu]; chỉ dòng kiểu 'item' có giá vốn / chiết khấu
  const tien = v => money(v) + ' đ', laiLo = v => (v < 0 ? 'neg' : 'ok')
  const it = gia.item
  const giaRows = [
    ['giaNCC', 'Giá cost nhà thầu', it && ptN(gia.giaNCC) ? tien(gia.giaNCC) : '', 'von'],
    ['ckNT', 'Chiết khấu của nhà thầu', it && ptN(gia.ckNT) ? ptPctVn_(gia.ckNT) : '', 'von'],
    ['dgnt', 'Giá đại lý (giá Dezon)', it && dgNT ? tien(dgNT) : '', 'von'],
    ['mkPct', 'Lợi nhuận/giá vốn mục tiêu', gia.mk != null ? ptPctVn_(gia.mk) : '', ''],
    ['dg', 'Đơn giá (Dezon)', dgBan ? tien(dgBan) : '', ''],
    ['ckKH', 'Chiết khấu cho khách hàng', it && ptN(gia.ckKH) ? ptPctVn_(gia.ckKH) : '', ''],
    ['dgCK', 'Đơn giá (sau chiết khấu)', gia.dgCK ? tien(gia.dgCK) : '', ''],
    ['markup', 'LN sau CK/giá vốn - Markup', gia.markup != null ? ptPctVn_(gia.markup) : '', gia.markup != null ? laiLo(gia.markup) : ''],
    ['margin', 'LN sau CK/giá bán - Margin', gia.margin != null ? ptPctVn_(gia.margin) : '', gia.margin != null ? laiLo(gia.margin) : ''],
    ['lnvnd', 'Lợi nhuận (1 đơn vị)', gia.ln != null ? tien(gia.ln) : '', gia.ln != null ? laiLo(gia.ln) : ''],
  ].filter(x => x[2] !== '' && !ptColHide_(x[0]) && !ptRowHid_(r, x[0]))

  const duyet = ctr ? <span className={`qspl-duyet${ctr.daDuyet ? ' on' : ''}`}>{ctr.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}</span>
    : <span className="qspl-duyet qsppt-mau">Thư viện mẫu</span>

  return (
    <MrootPortal>
      <div className="qsc-ov qspl-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qspl-pd qsppt-detail" role="dialog" aria-label="Thông tin công tác">
          {sua ? (
            <InfoForm ten={ten} gcGoc={(sec.mode === 'none') ? (a[2] || '') : (a[4] || '')} projData={projData}
              onClose={onClose} onBack={() => setSua(false)} />
          ) : (
            <>
              <div className="qspl-pd-head">
                <h3>Thông tin công tác</h3>
                {duyet}
                <span className="qsppt-pd-loai">{loai[1]}</span>
                <button type="button" className="qspl-pd-x" title="Đóng" onClick={onClose}>✕</button>
              </div>
              <div className="qspl-pdm-grid qsppt-pdm-grid">
                <div className="qspl-pdm-left">
                  {n > 0 && (
                    <div className="qspl-pd-gal">
                      <div className="qspl-pd-imgbox">
                        <img src={imgs[at]} alt="" title="Bấm để xem ảnh lớn" onClick={() => setView(imgs[at])} onError={e => { e.currentTarget.style.visibility = 'hidden' }} />
                        {n > 1 && <button type="button" className="qspl-pd-nav prev" title="Ảnh trước (←)" onClick={() => go(-1)}>‹</button>}
                        {n > 1 && <button type="button" className="qspl-pd-nav next" title="Ảnh sau (→)" onClick={() => go(1)}>›</button>}
                        {n > 1 && <span className="qspl-pd-count">{at + 1}/{n}</span>}
                        <a className="qspl-pd-dl" href={safeUrl_(imgs[0])} target="_blank" rel="noopener noreferrer" title="Mở ảnh gốc"><QsIcon name="download" size={14} /></a>
                      </div>
                      {n > 1 && (
                        <div className="qspl-pd-thumbs">
                          {imgs.map((v, i) => (
                            <button type="button" key={i} className={`qspl-pd-thumb${i === at ? ' on' : ''}`} title={'Ảnh ' + (i + 1)} onClick={() => setIdx(i)}>
                              <img src={v} alt="" onError={e => { e.currentTarget.style.visibility = 'hidden' }} />
                            </button>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                  <div className="qsppt-pcode"><b>{sec.r}.{ii + 1}</b><span>{nhom}</span></div>
                  <div className="qspl-pd-name qsppt-pname">{ten}</div>
                  {!(hDg && hNt) && <div className="qsppt-hero">
                    {!hDg && <div className="qsppt-hero-t">Đơn giá bán</div>}
                    {!hDg && <div className="qsppt-hero-v">{money(dgBan)}<i>đ{dvt ? (' / ' + dvt) : ''}</i></div>}
                    {!hNt && dgNT ? (
                      <div className="qsppt-hero-r">
                        <span><em>Giá đại lý</em><b>{money(dgNT)} đ</b></span>
                        {(gia.ln != null && !hLn) ? <span><em>Lợi nhuận sau chiết khấu</em><b className={gia.ln < 0 ? 'neg' : 'ok'}>{money(gia.ln)} đ · {ptPctVn_(gia.margin)}</b></span> : null}
                      </div>
                    ) : null}
                  </div>}
                  {inf.tl ? (
                    <div className="qsppt-foot2">
                      <a className="qsppt-fbtn" href={safeUrl_(inf.tl)} target="_blank" rel="noopener noreferrer"><QsIcon name="doc" size={14} /> Tài liệu kỹ thuật</a>
                      <a className="qsppt-fbtn" href={safeUrl_(inf.tl)} download target="_blank" rel="noopener noreferrer"><QsIcon name="download" size={14} /> Tải về</a>
                    </div>
                  ) : null}
                  {thieu.length >= 2 ? <div className="qsppt-thieu"><QsIcon name="image" size={14} /><span>Chưa có {thieu.join(', ')}</span></div> : null}
                </div>
                {/* Cột phải 2 cột cố định: Thông tin + Mô tả + Ghi chú + Phạm vi | Giá; đầu mục hai cột luôn thẳng hàng, cột trống thì bỏ */}
                <div className="qspl-pdm-right qsppt-pdm-right">
                  {(chinh.length > 0 || moTa || gc || inf.pv) ? (
                    <div className="qsppt-col">
                      {chinh.length > 0 && <div className="qspl-pd-block"><div className="qspl-pd-sec qsppt-sec">Thông tin</div>{chinh.map(x => <KV key={x[0]} k={x[0]} v={x[1]} />)}</div>}
                      {moTa ? <div className="qspl-pd-block"><div className="qspl-pd-sec qsppt-sec">Mô tả</div><div className="qsppt-mota-l">{moTa}</div></div> : null}
                      {gc ? (
                        <div className="qspl-pd-block"><div className="qspl-pd-sec qsppt-sec">Ghi chú · điều kiện áp dụng</div><Notes text={gc} />
                          {inf.gc && gcGoc && inf.gc !== gcGoc ? <div className="qsppt-goc">Ghi chú gốc trong bảng giá: {gcGoc}</div> : null}
                        </div>
                      ) : null}
                      {inf.pv ? <div className="qspl-pd-block"><div className="qspl-pd-sec qsppt-sec">Phạm vi ứng dụng</div><Bullets text={inf.pv} /></div> : null}
                    </div>
                  ) : null}
                  {giaRows.length > 0 && <div className="qsppt-col"><div className="qspl-pd-block"><div className="qspl-pd-sec qsppt-sec">Giá</div>{giaRows.map(x => <KV key={x[0]} k={x[1]} v={x[2]} cls={x[3]} row />)}</div></div>}
                </div>
              </div>
              <div className="qspl-pd-actions">
                <button type="button" className="qsc-btn" onClick={onClose}>Đóng</button>
                {ctr
                  ? <button type="button" className="qsc-btn" onClick={() => onEditCt(ctr)}><QsIcon name="edit" size={14} /> Sửa công tác</button>
                  : <button type="button" className="qsc-btn" onClick={() => setSua(true)}><QsIcon name="edit" size={14} /> Sửa thông tin</button>}
                <button type="button" className="qsc-btn blue" onClick={() => { onAdd(r); onClose() }}><QsIcon name="plus" size={15} /> Thêm vào bảng khái toán</button>
              </div>
            </>
          )}
        </div>
      </div>
      {view && <ImgViewer src={view} gallery={imgs} onClose={() => setView('')} onIndexChange={setIdx} />}
    </MrootPortal>
  )
}

/* Sửa thông tin công tác dựng sẵn (ptInfoForm_ / ptInfoSaveModal_): lưu theo công ty ở projData.ptInfo, dự phòng qs_ptinfo */
function InfoForm({ ten, gcGoc, projData, onClose, onBack }) {
  const inf0 = ptInfo_(ten, projData)
  const [o, setO] = useState({ model: inf0.model, anh: inf0.anh, ts: inf0.ts, gc: inf0.gc, pv: inf0.pv, tl: inf0.tl })
  const fld = (k, lbl, hint, rows, note) => (
    <div className="qsppt-inf-f"><label>{lbl}</label>
      <textarea rows={rows || 2} placeholder={hint} value={o[k] || ''} onChange={e => setO({ ...o, [k]: e.target.value })} />
      {note ? <i className="qsppt-inf-h">{note}</i> : null}
    </div>
  )
  function save() {
    const v = {}; Object.keys(o).forEach(k => { v[k] = String(o[k] || '').replace(/\s+$/, '') })
    const k = ptInfoKey_(ten)
    const U = { ...ptInfoUser_(projData) }
    if (!v.model && !v.anh && !v.ts && !v.gc && !v.pv && !v.tl) delete U[k]; else U[k] = v
    try { localStorage.setItem('qs_ptinfo', JSON.stringify(U)) } catch (e) { /* bỏ qua */ }
    projDataSet_('ptInfo', U)
    qsToast('Đã lưu thông tin công tác'); onBack()
  }
  return (
    <>
      <div className="qspl-pd-head"><h3>Sửa thông tin công tác</h3><button type="button" className="qspl-pd-x" title="Đóng" onClick={onClose}>✕</button></div>
      <div className="qsppt-inf-form">
        <div className="qspl-pd-sec qsppt-sec">Sửa thông tin công tác</div>
        {fld('model', 'Tên / model', 'VD: Giàn tải, máy ép cọc Pmax 90T', 1)}
        {fld('anh', 'Ảnh (mỗi dòng 1 link)', 'https://… (dán link ảnh, mỗi dòng một ảnh)', 2)}
        {fld('ts', 'Thông số kỹ thuật (mỗi dòng "Tên: giá trị")', 'Lực ép tối đa (Pmax): 90 tấn\nLoại cọc phù hợp: vuông 250×250, tròn ly tâm D300', 5)}
        {fld('gc', 'Ghi chú · điều kiện áp dụng', gcGoc || 'VD: Đơn giá cho trên 20m/tim cọc (tùy địa chất khu vực)', 3,
          gcGoc ? 'Để trống = dùng ghi chú gốc trong bảng giá thư viện.' : 'Công tác này chưa có ghi chú gốc — nhập ở đây để hiện trên panel.')}
        {fld('pv', 'Phạm vi ứng dụng (mỗi dòng 1 ý)', 'Nhà phố, biệt thự, công trình tải trung bình\nYêu cầu mặt bằng thi công', 3)}
        {fld('tl', 'Link tài liệu kỹ thuật', 'https://…', 1)}
        <div className="qsppt-inf-act">
          <button type="button" className="qsc-btn" onClick={onBack}>Huỷ</button>
          <button type="button" className="qsc-btn blue" onClick={save}><QsIcon name="check" size={14} /> Lưu thông tin</button>
        </div>
      </div>
    </>
  )
}
