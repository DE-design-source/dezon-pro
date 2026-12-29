import QsIcon from '../../common/QsIcon'
import { money, ptN, ptR0, ptQty, ptMoneyN_ } from '../../../lib/format.js'
import { PT_LOAI, ptNccList_, ptDgCK_ } from '../../../lib/phantho.js'
import { nodeName } from '../../../lib/tree.js'
import { CT_DEMUC_CHON, ctDeMucNhan_ } from '../../products/pt/ptCore'
import { ctGiaSync_ } from './ctImpStore'
import { impDeny } from '../../products/list/spItems'

/* Form nhập công tác Phần thô của trang Nhập dữ liệu, cùng cột và thứ tự với bảng Phần thô ở Bóc tách (PT_COLS, phantho/ptModel.js);
   chỉ các trường của thư viện: Mã số bản vẽ, L / B / H, Trạng thái là của từng dự án nên không có ở đây.
   Bố cục: Thông tin sản phẩm → Mô tả · việc con → Hình ảnh (slot img) → Giá → Phân loại → Ghi chú · tài liệu.
   Giá: Giá cost × (1 − CK nhà thầu) = Giá đại lý; Giá đại lý × (1 + LN mục tiêu) = Đơn giá; Đơn giá × (1 − CK khách) = Đơn giá sau CK (ctGiaSync_).
   Props: form {d, grps}, set(fn(form) -> patch), hmList (gợi ý dòng sản phẩm, ctHangMucList_), congTac (gợi ý nhà thầu, ptNccList_ - M5.2),
   img (khối Hình ảnh). Ô "Thứ tự" (M5.3): thư viện sắp công tác theo số này trong cùng loại báo giá; để trống = 0. */
const MODES = [['item', 'Khối lượng × đơn giá'], ['area', 'Diện tích × hệ số'], ['area0', 'Chỉ tính khối lượng'], ['none', 'Chỉ liệt kê']]
const DVT_LIST = ['m', 'm2', 'm3', 'md', 'tim', 'cái', 'bộ', 'gói', 'tấn', 'ngày', 'tháng', 'tầng', 'hệ', 'điểm', 'công', 'ca']
const PLUS = <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M12 6v12M6 12h12" /></svg>
const DL = { hm: 'qsip-dl-hm', ncc: 'qsip-dl-ncc', dvt: 'qsip-dl-dvt' }
const empRow = () => ({ k: '', v: '' })
const pctTx = x => (Math.round(x * 10) / 10).toLocaleString('vi-VN') + '%'

/* nút ＋ trong ô có danh sách gợi ý: mở danh sách chọn */
function listOpen(e) {
  const inp = e.currentTarget.parentNode.querySelector('input'); if (!inp) return
  inp.focus(); try { if (inp.showPicker) inp.showPicker() } catch (x) { /* trình duyệt không hỗ trợ */ }
}
const Lbl = ({ t, req, von }) => <label className={von ? 'qsip-von' : undefined}>{t}{req ? <> <span className="qsip-req">*</span></> : null}</label>
const Note = ({ children }) => <p className="qsi-dbnote qsip-note">{children}</p>
const Head = ({ ic, t }) => <h3 className="qsip-h"><span className="qsip-hic"><QsIcon name={ic} size={18} /></span>{t}</h3>

/* Dòng xem trước (chỉ đọc): Đơn giá sau CK, Thành tiền, Markup, Margin, Lợi nhuận trên 1 đơn vị, như cột cùng tên của bảng Phần thô */
function Prev({ d, noNT }) {
  const m = d.mode || 'item', dvt = String(d.dvt || '').trim() || '—'
  if (m === 'none') return <div className="qsip-pv"><div className="qsip-pv-i qsip-pv-w"><span>Dòng trong bảng</span><b>Chỉ liệt kê, không tính tiền</b></div></div>
  const hs = String(d.hs == null ? '' : d.hs).trim()
  const kl = m === 'item' ? (ptN(String(d.kl).trim()) || 0) : ptN(String(d.dt).trim()) * (hs === '' ? 1 : ptN(hs))
  const dg = ptMoneyN_(d.dg), nt = ptMoneyN_(d.dgnt)
  const dgCK = m === 'item' ? ptDgCK_({ dg, ckKH: d.ckKH }) : dg
  const ln = dgCK - nt, coLn = !noNT && m === 'item'
  return (
    <div className="qsip-pv">
      <div className="qsip-pv-i"><span>Đơn giá (sau chiết khấu)</span><b>{money(dgCK)}</b></div>
      <div className="qsip-pv-i qsip-pv-w"><span>Thành tiền (sau chiết khấu)</span><b>{ptQty(kl || 0)} {dvt} × {money(dgCK)} = {money(ptR0(kl * dgCK))}</b></div>
      {coLn && (nt ? <>
        <div className="qsip-pv-i"><span>Markup</span><b className={ln < 0 ? 'qsip-am' : ''}>{pctTx(ln / nt * 100)}</b></div>
        <div className="qsip-pv-i"><span>Margin</span><b className={ln < 0 ? 'qsip-am' : ''}>{dgCK ? pctTx(ln / dgCK * 100) : '—'}</b></div>
        <div className="qsip-pv-i"><span>Lợi nhuận / {dvt}</span><b className={ln < 0 ? 'qsip-am' : 'qsip-lai'}>{money(ln)}</b></div>
      </> : <div className="qsip-pv-i qsip-pv-w"><span>Lợi nhuận</span><b className="qsip-pv-mu">Chưa có giá đại lý</b></div>)}
    </div>
  )
}

export default function CtForm({ form, set, hmList, congTac, img }) {
  const d = form.d, grps = form.grps
  const noNT = impDeny('ptGia')   // mục nhỏ của quyền: giá cost, CK nhà thầu, giá đại lý, LN mục tiêu, lợi nhuận
  const m = d.mode || 'item'
  const upd = patch => set(F => ({ d: { ...F.d, ...patch } }))
  const gia = (k, v) => set(F => ({ d: ctGiaSync_(F.d, k, v) }))
  const setG = fn => set(F => ({ grps: fn(F.grps.map(g => ({ ...g, rows: g.rows.map(r => ({ ...r })) }))) }))
  const inp = (k, t, ph, req, list) => (
    <div className="qsip-f">
      <Lbl t={t} req={req} />
      <div className="qsip-i">
        <input value={d[k]} placeholder={ph || ''} list={list || undefined} onChange={e => upd({ [k]: e.target.value })} />
        {list ? <button type="button" className="qsip-ib" tabIndex={-1} title="Chọn từ danh sách" aria-label={'Chọn ' + t.toLowerCase() + ' từ danh sách'} onClick={listOpen}>{PLUS}</button> : null}
      </div>
    </div>
  )
  const num = (k, t, ph) => (
    <div className="qsip-f"><Lbl t={t} /><div className="qsip-i"><input type="number" step="any" value={d[k]} placeholder={ph} onChange={e => upd({ [k]: e.target.value })} /></div></div>
  )
  const tien = (k, t, ph, o) => (
    <div className="qsip-f"><Lbl t={t} req={o && o.req} von={o && o.von} />
      <div className="qsip-i"><input className="qsip-money" inputMode="numeric" value={d[k]} placeholder={ph} onChange={e => gia(k, e.target.value)} /><span className="qsip-u">VND</span></div></div>
  )
  const pct = (k, t, ph, von) => (
    <div className="qsip-f"><Lbl t={t} von={von} />
      <div className="qsip-i"><input className="qsip-money" inputMode="decimal" value={d[k]} placeholder={ph} onChange={e => gia(k, e.target.value)} /><span className="qsip-u">%</span></div></div>
  )
  const show = { kl: m === 'item', dt: m === 'area' || m === 'area0', von: m === 'item' && !noNT, dg: m === 'item' || m === 'area', ckKH: m === 'item' }
  const tu = ctDeMucNhan_(d.hangMuc)
  let soDong = 0   // đánh số việc con liền mạch qua các đề mục lớn, như cột Mô tả của bảng Phần thô

  return (
    <div className="qsip-form">
      <section className="qsip-s">
        <Head ic="tag" t="Thông tin sản phẩm" />
        <div className="qsip-g">
          {inp('hangMuc', 'Dòng sản phẩm', 'VD: Công tác ép cọc', 1, DL.hm)}
          {inp('maSP', 'Mã sản phẩm', 'VD: KSHT')}
          {inp('ten', 'Tên sản phẩm', 'VD: Giàn tải, máy ép cọc Pmax 90T', 1)}
          {inp('ncc', 'Nhà cung cấp / nhà thầu', 'VD: H77', 0, DL.ncc)}
          {inp('dvt', 'Đơn vị tính', 'VD: gói · m · m2 · tim', 1, DL.dvt)}
          {show.kl && num('kl', 'Khối lượng', '1')}
          {show.dt && num('dt', 'Diện tích (m²)', '0')}
          {show.dt && num('hs', 'Hệ số', '1')}
        </div>
      </section>

      <section className="qsip-s">
        <Head ic="list" t="Mô tả · việc con" />
        <Note>Mỗi dòng 1 việc con, hiện ở cột Mô tả của bảng Phần thô. Bấm + để thêm 1 dòng. Đề mục lớn không bắt buộc, dùng để chia nhóm.</Note>
        <div className="qsip-mt">
          {grps.map((g, gi) => (
            <div className="qsip-grp" key={gi}>
              <div className="qsip-gh">
                <input className="qsip-gt" value={g.t || ''} placeholder="Đề mục lớn (không bắt buộc) - VD: Thông số kỹ thuật" aria-label={'Đề mục lớn ' + (gi + 1)}
                  onChange={e => { const v = e.target.value; setG(G => { G[gi].t = v; return G }) }} />
                <button type="button" className="qsip-lk" onClick={() => setG(G => { G.splice(gi + 1, 0, { t: '', rows: [empRow()] }); return G })}>{PLUS} Đề mục lớn</button>
                {grps.length > 1 && <button type="button" className="qsip-lk qsip-lk-del" title={'Xoá đề mục lớn ' + (gi + 1) + ' cùng các dòng trong đó'}
                  onClick={() => setG(G => { G.splice(gi, 1); return G })}>Xoá</button>}
              </div>
              {g.rows.map((r, ri) => {
                const no = ++soDong
                return (
                  <div className="qsip-row" key={ri}>
                    <span className="qsip-no">{no}.</span>
                    <input value={r.v || ''} placeholder="VD: Lực ép tối đa 90 tấn" aria-label={'Việc con ' + no}
                      onChange={e => { const v = e.target.value; setG(G => { G[gi].rows[ri] = { k: '', v }; return G }) }} />
                    <button type="button" className="qsip-rb" title={'Thêm 1 dòng sau dòng ' + no} aria-label={'Thêm 1 dòng sau dòng ' + no}
                      onClick={() => setG(G => { G[gi].rows.splice(ri + 1, 0, empRow()); return G })}>{PLUS}</button>
                    <button type="button" className="qsip-rb qsip-rb-del" title={'Xoá dòng ' + no} aria-label={'Xoá dòng ' + no}
                      onClick={() => setG(G => { G[gi].rows.splice(ri, 1); if (!G[gi].rows.length) G[gi].rows.push(empRow()); return G })}><QsIcon name="x" size={12} /></button>
                  </div>
                )
              })}
            </div>
          ))}
        </div>
      </section>

      {img}

      <section className="qsip-s">
        <Head ic="money" t="Giá" />
        {m === 'none' || m === 'area0'
          ? <Note>Cách tính "{(MODES.filter(x => x[0] === m)[0] || [])[1]}" không tính tiền nên không cần nhập giá.</Note>
          : <Note>{noNT ? 'Đơn giá sau chiết khấu = Đơn giá × (1 − CK khách hàng).'
            : 'Giá đại lý = Giá cost × (1 − CK nhà thầu). Đơn giá = Giá đại lý × (1 + LN mục tiêu), làm tròn 1.000. Gõ Giá đại lý thì CK nhà thầu tự tính lại; gõ Đơn giá thì LN mục tiêu tự tính lại.'}</Note>}
        {m !== 'none' && m !== 'area0' && <div className="qsip-g">
          {show.von && tien('giaNCC', 'Giá cost nhà thầu', 'VD: 500.000', { von: 1 })}
          {show.von && pct('ckNT', 'CK nhà thầu (%)', 'VD: 10', 1)}
          {show.von && tien('dgnt', 'Giá đại lý', 'Tự tính', { von: 1 })}
          {show.von && pct('mkPct', 'LN / giá vốn mục tiêu (%)', 'VD: 25')}
          {show.dg && tien('dg', 'Đơn giá (Dezon)', show.von ? 'Tự tính' : 'VD: 450.000', { req: 1 })}
          {show.ckKH && pct('ckKH', 'CK khách hàng (%)', 'VD: 5')}
          <div className="qsip-f qsip-full"><Prev d={d} noNT={noNT} /></div>
        </div>}
      </section>

      <section className="qsip-s">
        <Head ic="sliders" t="Phân loại" />
        <div className="qsip-g">
          <div className="qsip-f"><Lbl t="Loại báo giá" req /><div className="qsip-i">
            <select value={d.loai} onChange={e => upd({ loai: e.target.value })}>
              {d.loai === '' ? <option value="" disabled>Chọn loại báo giá</option> : null}
              {PT_LOAI.map(x => <option key={x[0]} value={x[0]}>{x[1]}</option>)}
            </select></div></div>
          <div className="qsip-f"><Lbl t="Cách tính" req={d.mode === ''} /><div className="qsip-i">
            <select value={d.mode === '' ? '' : m} onChange={e => upd({ mode: e.target.value })}>
              {d.mode === '' ? <option value="" disabled>Chọn cách tính</option> : null}
              {MODES.map(x => <option key={x[0]} value={x[0]}>{x[1]}</option>)}
            </select></div></div>
          {inp('maNhom', 'Số hạng mục', 'VD: II')}
          <div className="qsip-f"><Lbl t="Thứ tự" /><div className="qsip-i"><input type="number" min="0" step="1" value={d.thuTu == null ? '' : d.thuTu} placeholder="VD: 1 - nhỏ đứng trước trong thư viện" onChange={e => upd({ thuTu: e.target.value })} /></div></div>
          <div className="qsip-f qsip-full">
            <Lbl t="Phân loại (đề mục bóc tách)" />
            <div className="qsip-i">
              <select value={d.deMuc} onChange={e => upd({ deMuc: e.target.value })}>
                <option value="">{'Tự nhận theo dòng sản phẩm' + (tu ? (': ' + tu) : ': chưa nhận ra')}</option>
                <option value="0">Chỉ nằm ở 3.1 Phần thô</option>
                {CT_DEMUC_CHON.map(cd => <option key={cd} value={cd}>{cd + ' · ' + nodeName(cd)}</option>)}
              </select>
            </div>
            <p className="qsi-dbnote qsip-fnote">Công tác luôn có ở <b>3.1 Phần thô</b>. Chọn thêm đề mục (VD 3.2.2 Sơn nước) để khi bóc tách đề mục đó cũng chọn được công tác này.</p>
          </div>
        </div>
      </section>

      <section className="qsip-s">
        <Head ic="doc" t="Ghi chú · tài liệu" />
        <div className="qsip-g">
          <div className="qsip-f"><Lbl t="Ghi chú · điều kiện áp dụng" /><div className="qsip-i"><textarea rows={2} value={d.gc} placeholder="VD: Đơn giá cho trên 20m/tim cọc" onChange={e => upd({ gc: e.target.value })} /></div></div>
          <div className="qsip-f"><Lbl t="Phạm vi ứng dụng" /><div className="qsip-i"><textarea rows={2} value={d.phamVi} placeholder="Mỗi dòng 1 ý" onChange={e => upd({ phamVi: e.target.value })} /></div></div>
          {inp('linkTaiLieu', 'Link tài liệu kỹ thuật', 'https://…')}
        </div>
      </section>
      <datalist id={DL.hm}>{(hmList || []).map(v => <option key={v} value={v} />)}</datalist>
      <datalist id={DL.ncc}>{ptNccList_(congTac).map(v => <option key={v.ten} value={v.ten} />)}</datalist>
      <datalist id={DL.dvt}>{DVT_LIST.map(v => <option key={v} value={v} />)}</datalist>
    </div>
  )
}
