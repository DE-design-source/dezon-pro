import { useEffect, useRef } from 'react'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { usePtLoai } from '../breakdown/sheet/ptLoai'
import { money } from '../../lib/format.js'
import { ptLibDg_, ptDaCo_, ptVal_, ctOf_, ctAn_, ptOvrKey_ } from '../../lib/phantho.js'
import { usePtUi, setPtUi, ptOvrAll_ } from './ptState'
import { usePtTemplate, usePhanTho } from './ptHooks'
import { ptColOk } from './ptPerm'
import { useQsItem } from '../../state/qsAccess'
import { ptAddToSec, ptAddPicked } from './ptActions'
import { ptSecItemsLoc_, ptSecKey_ } from './PtLibrary'
import './phantho.css'

const NONE = {}
// Số của ô type=number (luôn dấu chấm thập phân): không đọc bằng tkNum_ vì "0.125" sẽ thành 125
const soO = v => { const n = Number(v); return v !== '' && v != null && n > 0 ? n : null }

/* Khung "Chọn công tác" mở khi bấm nút + ở tên nhóm của thư viện Phần thô: nằm cạnh cột thư viện như khung Thông tin sản phẩm
   (cùng chỗ với "Thông tin công tác", mở khung này thì đóng khung kia). Tick từng công tác + khối lượng rồi "Thêm N đã chọn",
   hoặc "Thêm cả nhóm" (bỏ qua công tác đã có trong bảng). Nhóm đang mở: ptState.secPick {si, loai, k} (k = ptSecKey_) */
export default function PtSecPanel({ width, coInfo }) {
  const pick = usePtUi(s => s.secPick)
  const loai = usePtLoai()
  if (!pick || pick.loai !== loai) return null
  return <SecBody pick={pick} width={width} coInfo={coInfo} />
}

function SecBody({ pick, width, coInfo }) {
  useQsItem()
  const tpl = usePtTemplate()
  const loai = pick.loai
  const ncc0 = usePtUi(s => s.contractor)
  const vtCat = usePtUi(s => s.vtCat)
  const favOnly = usePtUi(s => s.favOnly)
  const { phanTho, maDA } = usePhanTho()
  let sec0 = tpl[pick.si]
  if (!sec0 || sec0.an || ptSecKey_(sec0) !== pick.k) sec0 = tpl.find(s => !s.an && ptSecKey_(s) === pick.k) || null
  const si = sec0 ? tpl.indexOf(sec0) : -1
  /* Ô đã tick + khối lượng đang gõ: giữ trong ptState theo dự án + nhóm, khoá công tác = ptOvrKey_ (tên + đơn vị), nên đóng khung,
     xem thông tin công tác, đổi bộ lọc hay danh mục nạp lại vẫn đúng công tác; đổi dự án thì không mang sang */
  const selKey = maDA + '|' + pick.k
  const sel = usePtUi(s => (s.secSel && s.secSel[selKey]) || NONE)
  const setSel = fn => setPtUi(s => { const all = s.secSel || {}; return { secSel: { ...all, [selKey]: fn(all[selKey] || NONE) } } })
  const bodyRef = useRef(null)
  useEffect(() => { if (bodyRef.current) bodyRef.current.scrollTop = 0 }, [selKey])
  // Nhóm không còn (bị ẩn khi danh mục CSDL nạp xong, bị xoá): đóng khung
  const mat = !sec0 && tpl.length > 0
  useEffect(() => { if (mat) setPtUi({ secPick: null }) }, [mat])
  if (!sec0) return null

  const ncc = loai === 'dt_vattu' ? '' : ncc0
  const dem = {}
  const keyOf = (sec0.items || []).map(a => { const k = ptOvrKey_(sec0, a); dem[k] = (dem[k] || 0) + 1; return dem[k] > 1 ? k + '#' + dem[k] : k })
  const shown = ptSecItemsLoc_(sec0, loai, ncc, vtCat, favOnly).map(x => ({ ...x, k: keyOf[x.ii] }))   // ii = chỉ số gốc trong nhóm
  const sec = shown.length === (sec0.items || []).length ? sec0 : { ...sec0, items: shown.map(x => x.a) }
  const close = () => setPtUi({ secPick: null })
  const ovr = ptOvrAll_()
  const coDg = ptColOk('dg'), coTt = coDg && ptColOk('tt')
  const qtyMode = sec.mode === 'item' ? 'Khối lượng' : ((sec.mode === 'area' || sec.mode === 'area0') ? 'Diện tích' : '')
  const goc = a => (sec.mode === 'item' ? ptVal_(sec, a, 'kl', ovr) : (qtyMode ? ptVal_(sec, a, 'dt', ovr) : ''))
  const slDau = a => String(goc(a) || (sec.mode === 'item' ? 1 : ''))
  const ks = shown.filter(x => x.k in sel)
  const tick = x => setSel(o => { const n = { ...o }; if (x.k in n) delete n[x.k]; else n[x.k] = slDau(x.a); return n })
  const allOn = shown.length > 0 && ks.length === shown.length
  const tickAll = () => setSel(o => { const n = { ...o }; shown.forEach(x => { if (allOn) delete n[x.k]; else if (!(x.k in n)) n[x.k] = slDau(x.a) }); return n })
  const nDaCo = sec.items.filter(a => ptDaCo_(sec, a, phanTho)).length
  /* Tạm tính chỉ cho nhóm tính theo khối lượng (TT = KL × ĐG); ô trống / 0 thì thêm vào bảng giữ khối lượng mẫu như ptAddPicked */
  // giá ẩn theo người tạo ("_an" của công tác CSDL): bỏ hẳn, không cộng vào tạm tính
  const dgOf = a => (ctAn_(ctOf_(a), 'dg') ? 0 : Number(ptLibDg_(sec, a, ovr)) || 0)
  const tong = coTt && sec.mode === 'item'
    ? ks.reduce((t, x) => t + dgOf(x.a) * (soO(sel[x.k]) ?? (Number(goc(x.a)) || 0)), 0) : 0
  // Chỉ bỏ tick khi đã thêm thật (chưa chọn dự án / không có quyền sửa thì giữ nguyên số đang gõ)
  const them = () => { if (ptAddPicked(sec, ks.map(x => ({ a: x.a, sl: soO(sel[x.k]) ?? '' })))) setSel(() => NONE) }
  const ten = String(sec.t).split('\n')[0]

  return (
    <div className="qs-card qs-bd-info qspt-detail qspt-scp" style={width ? { width } : undefined}>
      <div className="qs-bd-info-head qspt-dhead">
        <span>Chọn công tác</span>
        <button className="qs-bd-info-close" title="Đóng khung chọn công tác" aria-label="Đóng khung chọn công tác" onClick={close}><QsIcon name="x" size={15} /></button>
      </div>
      <div className="qs-bd-info-body" ref={bodyRef}>
        {sec.r ? <div className="qspt-pcode">Nhóm {sec.r}</div> : null}
        <div className="qspt-pname">{ten}</div>
        <div className="qspt-scp-sum">
          <span><b>{sec.items.length}</b> công tác</span>
          {nDaCo > 0 && <span className="da"><b>{nDaCo}</b> đã có trong bảng</span>}
          {ncc && <span>Nhà thầu <b>{ncc}</b></span>}
        </div>
        {!sec.items.length ? (
          <StatusView kind="empty" icon="search" title="Không có công tác khớp bộ lọc"
            message="Bỏ chọn nhà thầu, nhóm vật tư hoặc tắt Chỉ yêu thích ở thư viện để xem lại." />
        ) : (
          <div className="qspt-pblock">
            <div className="qspt-scp-h">
              <label><input type="checkbox" checked={allOn} onChange={tickAll} /> Chọn tất cả ({sec.items.length})</label>
              {qtyMode && <span>{qtyMode}</span>}
            </div>
            {shown.map(x => {
              const a = x.a, on = x.k in sel, da = ptDaCo_(sec, a, phanTho)
              const ctr = ctOf_(a), dg = dgOf(a)
              const nm = String(a[0]).split('\n')[0]
              return (
                <div key={x.k} className={'qspt-scp-it' + (on ? ' on' : '')}>
                  <input type="checkbox" checked={on} onChange={() => tick(x)} aria-label={'Chọn ' + nm} />
                  <div className="qspt-scp-m" onClick={() => tick(x)}>
                    <span className="nm">{ctr && ctr.maSP ? <i>{ctr.maSP}</i> : null}{nm}</span>
                    <span className="mt">
                      <em>{a[1] || ''}</em>
                      {coDg && !ctAn_(ctr, 'dg') && <b>{dg ? money(dg) + ' đ' : '—'}</b>}
                      {da && <span className="da" title="Đã có trong bảng - thêm nữa sẽ thành dòng mới">đã thêm</span>}
                    </span>
                  </div>
                  {coInfo && (
                    <button type="button" className="qspt-scp-info" title={'Xem thông tin công tác ' + nm}
                      onClick={() => setPtUi({ secPick: null, detail: { si, ii: x.ii }, infoEdit: false })}><QsIcon name="doc" size={13} /></button>
                  )}
                  {qtyMode && (
                    <span className="qspt-scp-sl">
                      <input type="number" min="0" step="any" disabled={!on} value={on ? sel[x.k] : ''} placeholder={String(goc(a) || '')}
                        aria-label={qtyMode + ' ' + nm} onChange={e => { const v = e.target.value; setSel(o => ({ ...o, [x.k]: v })) }} />
                    </span>
                  )}
                </div>
              )
            })}
            {coTt && sec.mode === 'item' && ks.length > 0 && !ks.some(x => ctAn_(ctOf_(x.a), 'dg')) && (
              <div className="qspt-scp-tot"><span>Tạm tính {ks.length} công tác đã chọn</span><b>{money(tong)} đ</b></div>
            )}
          </div>
        )}
      </div>
      <div className="qspt-dact">
        <button className="qspt-btn ghost sm" disabled={!sec.items.length} onClick={() => ptAddToSec(sec)} title="Thêm mọi công tác của nhóm (bỏ qua công tác đã có trong bảng)">
          <QsIcon name="layers" size={14} /> Thêm cả nhóm
        </button>
        <button className="qspt-btn blue sm" disabled={!ks.length} onClick={them}><QsIcon name="plus" size={14} /> Thêm {ks.length || ''} đã chọn</button>
      </div>
    </div>
  )
}
