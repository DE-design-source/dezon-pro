import { useMemo, useRef, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import { qsToast, qsConfirm, qsAlert } from '../../common/dialogs'
import ImgUpBlock from '../ImgUpBlock'
import { waitUploads_, useImp } from '../importStore'
import { ptLibrary_, ctHangMucList_ } from '../NganhSel'
import CtEditModal from '../../phantho/CtEditModal'
import { useQs } from '../../../state/QsData'
import { useQsStore } from '../../../state/store'
import { denyQs } from '../../../state/qsAccess'
import { congTacActions } from '../../../state/useCongTac'
import * as api from '../../../api/qsApi'
import { mediaUrl } from '../../../api/files'
import { money, pad2, ptN, ptQty, ptMoneyN_ } from '../../../lib/format.js'
import { ctOf_, ptLoaiGop_, ptSecLoai_, ctThuTuIn_, ptDgCK_, ptMkPct_, ptMoTaTu_ } from '../../../lib/phantho.js'
import { ptTpl_, ptAddFromLib_ } from '../../products/pt/ptCore'
import { ptKeyLabel_ } from '../../phantho/ptModel'
import { setU } from '../../products/list/spStore'
import { SP_FLT_EMPTY } from '../../products/list/spModel'
import CtForm from './CtForm'
import PtFileImport from './PtFileImport'
import { useCtImp, ctGet, ctSet, ctForm, newForm_, ctPendUid_, moTaText_ } from './ctImpStore'
import './ptImport.css'
import { useSpItems, impDeny } from '../../products/list/spItems'

/* Nhập dữ liệu · ngành "Xây dựng · công tác phần thô" (renderImportPT_ phần form + danh sách, ctRecentList_, ctImpSave, ctPendEdit_,
   ctPendDel_, ctPendCommit_ / ctPendCommitRun_, ctFormRead_ - PUB/nhap.js:872-1025, phantho.js:1068-1083).
   Form chỉ đưa công tác vào DANH SÁCH CHỜ (bảng bên phải, cùng cột với bảng Phần thô ở Bóc tách, dòng có Sửa / Xoá); bấm "Thêm công tác" mới ghi Database (POST /work-items
   từng công tác, lỗi thì ở lại kèm lý do), rồi tuỳ chọn thêm luôn vào bảng khái toán của dự án đang mở.
   Thanh số liệu + ô chọn Ngành hàng do ImportTab vẽ. Props: {} (cố định từ Batch 0). */
const img1 = v => mediaUrl(String(v || '').split('\n')[0].trim())
const hideImg = e => { e.currentTarget.style.visibility = 'hidden' }
const isAuth = e => !!(e && e.name === 'QsAuthError')
const pctTx = x => (Math.round(x * 10) / 10).toLocaleString('vi-VN') + '%'
const tienO = n => (ptMoneyN_(n) ? money(ptMoneyN_(n)) : '')
const pctO = v => (v == null || String(v).trim() === '' ? '' : pctTx(ptN(v)))
/* Cột danh sách chờ / vừa nhập, cùng thứ tự với bảng Phần thô ở Bóc tách: [khoá, nhãn, lớp, cột giá vốn (ẩn khi bỏ quyền ptGia), khoá PT_COLS] */
const LIST_COLS = [
  ['stt', 'STT', 'qsi-c qsip-mu'], ['anh', 'Ảnh', 'qsi-c', 0, 'hinhAnh'], ['maSP', 'Mã SP', '', 0, 'maSP'], ['dong', 'Dòng SP', '', 0, 'dongSP'],
  ['ten', 'Tên SP', 'qsip-ten', 0, 'noidung'], ['moTa', 'Mô tả', 'qsip-mota', 0, 'moTa'], ['ncc', 'NCC', '', 0, 'ncc'], ['dvt', 'ĐVT', 'qsi-c', 0, 'dvt'],
  ['kl', 'KL', 'qsip-n qsip-kl', 0, 'khoiluong'], ['giaNCC', 'Giá cost', 'qsip-n qsip-von', 1, 'giaNCC'], ['ckNT', 'CK NT', 'qsip-n qsip-von', 1, 'ckNT'],
  ['dgnt', 'Giá đại lý', 'qsip-n qsip-von', 1, 'dgnt'], ['mkPct', 'LN mục tiêu', 'qsip-n', 1, 'mkPct'], ['dg', 'Đơn giá', 'qsip-n', 0, 'dg'],
  ['ckKH', 'CK KH', 'qsip-n', 0, 'ckKH'], ['dgCK', 'ĐG sau CK', 'qsip-n qsip-b', 0, 'dgCK'], ['act', '', 'qsi-c qsip-act'],
]
/* giá trị 1 ô (không gồm STT / thao tác) của công tác c */
function cellOf(c, k) {
  const m = c.mode || 'item'
  switch (k) {
    case 'maSP': return c.maSP || ''
    case 'dong': return c.hangMuc || ''
    case 'ncc': return c.ncc || ''
    case 'dvt': return c.dvt || ''
    case 'kl': {
      const hs = String(c.hs == null ? '' : c.hs).trim()
      const v = (m === 'area' || m === 'area0') ? ptN(c.dt) * (hs === '' ? 1 : ptN(hs)) : ptN(c.kl)
      return v ? ptQty(v) : ''
    }
    case 'giaNCC': case 'dgnt': case 'dg': return tienO(c[k])
    case 'ckNT': case 'ckKH': return pctO(c[k])
    case 'mkPct': return (String(c.mkPct == null ? '' : c.mkPct).trim() !== '' || (ptMoneyN_(c.dgnt) && ptMoneyN_(c.dg))) ? pctTx(ptMkPct_(c)) : ''
    case 'dgCK': return ptMoneyN_(c.dg) ? money(ptDgCK_({ dg: ptMoneyN_(c.dg), ckKH: c.ckKH })) : ''
    default: return ''
  }
}
/* Mô tả: 2 dòng việc con đầu + "+N" */
function MoTa({ ts }) {
  const ds = ptMoTaTu_(ts).split('\n').filter(Boolean)
  if (!ds.length) return null
  return (
    <div className="qsip-mt-c" title={ds.map((l, i) => (i + 1) + '. ' + l).join('\n')}>
      {ds.slice(0, 2).map((l, i) => <div key={i}>{(i + 1) + '. ' + l}</div>)}
      {ds.length > 2 ? <span className="qsip-more">+{ds.length - 2}</span> : null}
    </div>
  )
}

/* Đọc form thành bản ghi công tác (ctFormRead_ 'imp'): ảnh lấy từ khối Ảnh, bỏ ảnh xem trước chưa tải xong */
function ctFormRead_(form) {
  const d = form.d
  const v = k => String(d[k] == null ? '' : d[k]).trim()
  const num = k => { const t = v(k); return t === '' ? '' : ptN(t) }
  const anh = [form.main].concat(form.list || []).filter(x => x && String(x).indexOf('data:') !== 0).join('\n')
  let loai = v('loai'); const goc = v('loaiGoc')
  if (goc && ptLoaiGop_(goc) === loai) loai = goc       // vẫn là loại cũ -> giữ giá trị gốc
  return { loai, mode: v('mode'), maNhom: v('maNhom'), hangMuc: v('hangMuc'), deMuc: v('deMuc'), ten: v('ten'),
    ncc: v('ncc'), dvt: v('dvt'), kl: num('kl'), dt: num('dt'), hs: num('hs'),
    dgnt: ptMoneyN_(v('dgnt')), dg: ptMoneyN_(v('dg')),
    giaNCC: v('giaNCC') === '' ? '' : ptMoneyN_(v('giaNCC')), ckNT: num('ckNT'), mkPct: num('mkPct'), ckKH: num('ckKH'),
    gc: v('gc'), thongSo: moTaText_(form.grps), phamVi: v('phamVi'), linkTaiLieu: v('linkTaiLieu'), hinhAnh: anh,
    thuTu: ctThuTuIn_(d.thuTu), maSP: v('maSP') }
}

/* Giá nhà thầu bị bỏ quyền (mục nhỏ ptGia): không gửi giá cost, CK nhà thầu, giá đại lý, LN mục tiêu */
function boGiaNT_(d) { const o = { ...d }; delete o.dgnt; delete o.giaNCC; delete o.ckNT; delete o.mkPct; return o }

export default function ImportPt() {
  const { cur, congTac, navigate, setHmNode } = useQs()
  useSpItems()
  // mục nhỏ của quyền: nhập từ file, ghi danh, công tác vừa nhập (bị bỏ thì chỉ còn danh sách chờ lưu)
  const noRecent = impDeny('recent'), noGhi = impDeny('ghi'), noNT = impDeny('ptGia')
  const onTab = useQsStore(s => s.tab) === 'import'
  const form = useCtImp(s => s.form)
  const pd = useCtImp(s => s.pending)
  const ps0 = useCtImp(s => s.sessionAdded)
  const ps = noRecent ? [] : ps0
  const pendEdit = useCtImp(s => s.pendEdit)
  const committing = useCtImp(s => s.committing)
  const commitText = useCtImp(s => s.commitText)
  const uploading = useImp(s => s.imgUploading) || 0
  const [waitTxt, setWaitTxt] = useState('')
  const [editId, setEditId] = useState(null)
  const formRef = useRef(null)
  const hmList = useMemo(() => ctHangMucList_(ptLibrary_(congTac), congTac), [congTac])
  const sua = pendEdit ? pd.filter(x => x.uid === pendEdit)[0] : null

  const acc = {
    main: form.main, list: form.list,
    put: fn => ctForm(F => { const r = fn({ main: F.main, list: F.list }); return { main: r.main, list: r.list } }),
  }
  const setForm = fn => ctForm(F => fn(F))
  const resetForm = () => ctSet(s => ({ form: newForm_(null, s.ghiAll) }))

  // Bấm nút dưới form: đưa vào danh sách chờ (hoặc cập nhật đúng dòng đang sửa): CHƯA ghi Database
  async function impSave() {
    if (uploading > 0) { setWaitTxt('⏳ Đợi tải ảnh…'); await waitUploads_(15000); setWaitTxt('') }
    const F = ctGet().form
    const d = ctFormRead_(F)
    if (!d.ten) { qsToast('Nhập tên sản phẩm'); return }
    if (!d.hangMuc) { qsToast('Nhập dòng sản phẩm'); return }
    if (!d.loai) { qsToast('Chọn Loại báo giá'); return }
    if (!d.mode) { qsToast('Chọn Cách tính'); return }
    if (d.thuTu === null) { qsToast('Thứ tự phải là số nguyên không âm (hoặc để trống)'); return }
    const ghi = !!F.ghi && !impDeny('ghi')
    const st = ctGet(), x = st.pendEdit ? st.pending.filter(p => p.uid === st.pendEdit)[0] : null
    if (x) {
      ctSet(s => ({ pending: s.pending.map(p => (p.uid === x.uid ? { uid: p.uid, d, ghi } : p)) }))
      qsToast('Đã cập nhật "' + d.ten + '" trong danh sách chờ')
    } else {
      ctSet(s => ({ pending: [{ uid: ctPendUid_(), d, ghi }].concat(s.pending) }))
      qsToast('Đã đưa "' + d.ten + '" vào danh sách chờ — bấm "Thêm công tác" để lưu vào Database')
    }
    ctSet(s => ({ pendEdit: null, form: newForm_(null, s.ghiAll) }))
  }
  async function pendEditOpen(x) {
    const st = ctGet()
    if (st.committing) { qsToast('Đang lưu vào Database — đợi xong rồi sửa'); return }
    if (st.pendEdit && st.pendEdit !== x.uid && !await qsConfirm('Đang sửa một công tác khác — bỏ các thay đổi chưa cập nhật?')) return
    ctSet({ pendEdit: x.uid, form: newForm_(x.d, x.ghi, !!x.chan) })
    const f = formRef.current; if (f && f.scrollIntoView) f.scrollIntoView({ behavior: 'smooth', block: 'start' })
    qsToast('Đã mở "' + x.d.ten + '" trong form — sửa xong bấm "Cập nhật vào danh sách chờ"')
  }
  async function pendDel(x) {
    if (!await qsConfirm('Xoá "' + x.d.ten + '" khỏi danh sách chờ?\n(Công tác chưa được lưu vào Database nên sẽ mất hẳn.)')) return
    const st = ctGet()
    if (!st.pending.some(p => p.uid === x.uid)) return
    ctSet(s => (s.pendEdit === x.uid
      ? { pending: s.pending.filter(p => p.uid !== x.uid), pendEdit: null, form: newForm_(null, s.ghiAll) }
      : { pending: s.pending.filter(p => p.uid !== x.uid) }))
  }
  async function commit() {
    const st = ctGet()
    if (st.committing || denyQs('import', 'create')) return   // N21: QS > Nhập dữ liệu > Thêm
    // dòng nhập từ file còn lỗi (chan) ở lại danh sách chờ cho tới khi mở trong form và bấm Cập nhật
    const ds = st.pending.filter(x => !x.chan)
    if (!ds.length) { qsToast(st.pending.length ? 'Các công tác chờ đều còn lỗi — mở từng thẻ, sửa rồi bấm Cập nhật' : 'Chưa có công tác nào chờ lưu'); return }
    if (st.pendEdit && !await qsConfirm('Bạn đang sửa 1 công tác trong form nhưng chưa bấm "Cập nhật".\nLưu luôn bản CŨ của công tác đó?')) return
    ctSet({ committing: true, commitText: '' })
    try { await commitRun(ds) } finally { ctSet({ committing: false, commitText: '' }) }
  }
  async function commitRun(ds) {
    ctSet({ commitText: '⏳ Đang lưu 0/' + ds.length + '…' })
    let ok = 0, het = false
    const conLai = [], daLuu = [], loi = {}
    for (let k = 0; k < ds.length; k++) {
      const x = ds[k]
      try {
        const kq = await api.ctSave(impDeny('ptGia') ? boGiaNT_(x.d) : x.d)
        ok++; daLuu.push(x)
        const row = (kq && kq.rows && kq.rows[0]) || x.d
        ctSet(s => ({ sessionAdded: [row].concat(s.sessionAdded) }))
      } catch (e) {
        loi[x.uid] = String((e && e.message) || e).slice(0, 160); conLai.push(x)
        if (isAuth(e)) { het = true; ds.slice(k + 1).forEach(y => conLai.push(y)); break }   // hết phiên: dừng, màn đăng nhập hiện ra
      }
      ctSet({ commitText: '⏳ Đang lưu ' + (k + 1) + '/' + ds.length + '…' })
    }
    const xong = {}; daLuu.forEach(x => { xong[x.uid] = 1 })
    // giữ dòng thêm trong lúc lưu; dòng lỗi mang nhãn "Lỗi" + lý do
    ctSet(s => {
      const pending = s.pending.filter(x => !xong[x.uid]).map(x => (loi[x.uid] ? { ...x, loi: loi[x.uid] } : x))
      return s.pendEdit && xong[s.pendEdit] ? { pending, pendEdit: null } : { pending }
    })
    let list = congTac
    try { list = await congTacActions.ctReload() } catch (e) { /* ctLoad tự ghi lỗi vào store */ }
    // Thêm vào bảng khái toán của dự án đang mở (những công tác đã tick)
    let them = 0
    if (cur) {
      const tpl = ptTpl_(cur.maDA, list), refs = []
      daLuu.filter(x => x.ghi && !impDeny('ghi')).forEach(x => {
        const d = x.d
        const si = tpl.findIndex(t => t.db && t.t === d.hangMuc && ptLoaiGop_(ptSecLoai_(t)) === ptLoaiGop_(d.loai))
        const ii = si >= 0 ? tpl[si].items.findIndex(a => { const c = ctOf_(a); return c && c.ten === d.ten }) : -1
        if (si >= 0 && ii >= 0) refs.push([si, ii])
      })
      if (refs.length) them = Math.max(0, ptAddFromLib_(tpl, refs))
    }
    if (!ctGet().pendEdit) ctSet(s => ({ form: newForm_(null, s.ghiAll) }))
    if (het) return
    const msg = 'Đã lưu ' + ok + ' công tác vào Database' + (them ? (' · thêm ' + them + ' vào bảng khái toán') : '')
    if (conLai.length) {
      await qsAlert({ title: conLai.length + ' công tác chưa lưu được', ok: 'Đã hiểu',
        note: msg + '.\nCác dòng dưới đây vẫn nằm trong danh sách chờ (nhãn "Lỗi") — sửa rồi bấm Thêm công tác lại.',
        dong: conLai.map(x => (x.d.ten || '(không tên)') + ' — ' + loi[x.uid]) })
    } else qsToast(msg)
  }
  function xemDanhSach() {
    navigate('sanpham')
    setTimeout(() => { setU({ node: '3.1', f: SP_FLT_EMPTY(), page: 1, sel: {} }); setHmNode('3.1', 'sp') }, 300)
  }

  const live = id => (congTac || []).filter(c => c.id === id)[0]
  const cols = LIST_COLS.filter(k => !(k[3] && noNT))
  /* 1 dòng của bảng: x = bản chờ {uid, d, ghi, loi} hoặc null (đã lưu, c0 = bản ghi máy chủ) */
  const row = (c, stt, x, c0) => {
    const dangSua = !!x && pendEdit === x.uid
    const ten = (
      <>
        <div className="qsip-tn" title={c.ten || ''}>{c.ten || ''}</div>
        {x ? <div className="qsip-tags">
          <span className={'qsip-tag ' + (dangSua ? 'sua' : (x.loi ? 'loi' : 'cho'))}>{dangSua ? 'Đang sửa' : (x.loi ? 'Lỗi - sửa lại' : 'Chờ lưu')}</span>
          {x.ghi ? <span className="qsip-tag kt">+ khái toán</span> : null}
        </div> : null}
        {x && x.loi ? <div className="qsip-loi">{x.loi}</div> : null}
      </>
    )
    const act = x ? (
      <>
        <button className="qsi-redit" title={'Sửa "' + (c.ten || '') + '" - mở lại trong form'} aria-label={'Sửa ' + (c.ten || 'công tác')} onClick={() => pendEditOpen(x)}><QsIcon name="edit" size={13} /></button>
        <button className="qsi-redit qsip-xoa" title={'Xoá "' + (c.ten || '') + '" khỏi danh sách chờ'} aria-label={'Xoá ' + (c.ten || 'công tác')} onClick={() => pendDel(x)}><QsIcon name="trash" size={13} /></button>
      </>
    ) : (c0.id
      ? <button className="qsi-redit" title={'Sửa lại "' + (c.ten || '') + '"'} aria-label={'Sửa ' + (c.ten || 'công tác')} onClick={() => setEditId(c0.id)}><QsIcon name="edit" size={13} /></button>
      : <span className="qsi-redit qsi-dis" title="Không rõ bản ghi - mở Danh sách sản phẩm để sửa"><QsIcon name="edit" size={13} /></span>)
    return (
      <tr key={x ? x.uid : ((c0.id || '') + '|' + stt)} className={(dangSua ? 'qsip-on' : '') + (x && x.loi ? ' qsip-err' : '')}>
        {cols.map(k => {
          const el = k[0] === 'stt' ? stt
            : k[0] === 'anh' ? (String(c.hinhAnh || '').split('\n')[0] ? <img className="qsi-rth" src={img1(c.hinhAnh)} alt="" onError={hideImg} /> : <span className="qsi-rth" />)
              : k[0] === 'ten' ? ten : k[0] === 'moTa' ? <MoTa ts={c.thongSo} /> : k[0] === 'act' ? act : cellOf(c, k[0])
          return <td key={k[0]} className={k[2] || undefined}>{el}</td>
        })}
      </tr>
    )
  }

  return (
    <div className="qsi-layout qsip-layout">
      <div className="qsi-dbwrap qsip-wrap" ref={formRef}>
        {!impDeny('bulk') && <PtFileImport />}
        <CtForm form={form} set={setForm} hmList={hmList} congTac={congTac}
          img={<ImgUpBlock key={form.seq} acc={acc} title="Hình ảnh" moreLabel="Hình chi tiết" mainOptional active={onTab} />} />
        <div className="qsi-savebar">
          {sua ? <div className="qsi-pe-note"><QsIcon name="edit" size={14} /> Đang sửa 1 công tác trong danh sách chờ — chỉnh xong bấm <b>Cập nhật</b></div> : null}
          {!noGhi && <label className="qsi-ghck qsip-ghck"><input type="checkbox" checked={!!form.ghi}
            onChange={e => { const on = e.target.checked; ctSet(s => ({ ghiAll: on, form: { ...s.form, ghi: on } })) }} />
            {' '}Thêm luôn vào bảng khái toán của dự án đang chọn{cur ? (' — ' + cur.ten) : ' (chưa chọn dự án)'}</label>}
          {sua ? (
            <>
              <button className="qsi-btn qsi-blue qsi-block" disabled={!!waitTxt} onClick={impSave}>{waitTxt || <><QsIcon name="check" size={15} /> Cập nhật vào danh sách chờ</>}</button>
              <button className="qsi-btn qsi-sm" onClick={() => ctSet(s => ({ pendEdit: null, form: newForm_(null, s.ghiAll) }))}>Huỷ sửa</button>
            </>
          ) : (
            <>
              <button className="qsi-btn qsi-blue qsi-block" disabled={!!waitTxt} onClick={impSave}>{waitTxt || 'Đưa vào danh sách chờ'}</button>
              <button className="qsi-btn qsi-sm" onClick={resetForm}>Xoá form</button>
            </>
          )}
        </div>
      </div>

      <div className="qsi-recent">
        <div className="qsi-recent-h">{noRecent ? 'Chờ lưu' : 'Công tác vừa nhập (phiên này)'} <span className="qsi-rcount">{pad2(pd.length + ps.length)}</span></div>
        {!noRecent && <div className="qsi-recent-note">Danh sách này chỉ ghi lại thao tác của <b>phiên đang mở</b> — tải lại trang sẽ trống. Công tác đã lưu <b>vẫn nằm trong Database</b>: <a onClick={xemDanhSach}>xem Danh sách sản phẩm →</a></div>}
        <div className="qsi-recent-b qsip-lb">
          <table className="qsip-tbl">
            <thead><tr>{cols.map(k => <th key={k[0]} className={k[2] || undefined} title={k[4] ? ptKeyLabel_(k[4]) : (k[0] === 'act' ? 'Sửa / Xoá' : undefined)}>{k[1]}</th>)}</tr></thead>
            <tbody>
              {pd.length ? <tr className="qsip-grp"><td colSpan={cols.length}>Chờ lưu <span>{pd.length}</span> <i>Chưa vào Database</i></td></tr> : null}
              {pd.map((x, i) => row(x.d, i + 1, x, null))}
              {ps.length ? <tr className="qsip-grp"><td colSpan={cols.length}>Đã lưu vào Database <span>{ps.length}</span></td></tr> : null}
              {/* sửa bằng hộp Cập nhật công tác xong thì hiện bản mới */}
              {ps.map((c0, i) => row((c0.id && live(c0.id)) || c0, i + 1, null, c0))}
              {!pd.length && !ps.length ? (
                <tr><td colSpan={cols.length} className="qsip-empty">Chưa nhập công tác nào trong phiên này.<br />Điền form bên trái rồi bấm <b>Đưa vào danh sách chờ</b>, hoặc nhập từ file; sau đó bấm <b>Thêm công tác</b> để lưu vào Database.</td></tr>
              ) : null}
            </tbody>
          </table>
        </div>
        <div className="qsi-rfoot">
          {pd.length ? <div className="qsi-rfoot-note"><b>{pd.length}</b> công tác đang chờ — <b>chưa</b> lưu vào Database</div> : null}
          <button className="qsi-btn qsi-blue qsi-block" disabled={!pd.length || committing} onClick={commit}>
            {committing ? (commitText || '⏳ Đang lưu vào Database…') : <><QsIcon name="plus" size={15} /> Thêm công tác{pd.length ? ' (' + pd.length + ')' : ''}</>}</button>
        </div>
      </div>
      {editId && <CtEditModal ctId={editId} onClose={() => setEditId(null)} onSaved={() => setEditId(null)} />}
    </div>
  )
}
