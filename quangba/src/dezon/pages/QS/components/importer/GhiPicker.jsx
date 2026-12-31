import { useMemo } from 'react'
import { useQs } from '../../state/QsData'
import { isSharedProj } from '../../state/store'
import { askCreateProject } from '../project/projectActions'
import { ghiDs_ } from './importLogic'
import { projOptsCached } from '../common/projOptsCache'
import { nccSession_, ghiProjs_, ENROLL_TAG } from '../products/list/spActions'
import SearchSelect from '../common/SearchSelect'

/* Chọn NHIỀU dự án để ghi danh SP sau khi lưu (dùng cho form 1 SP và cho cả lô nhập file).
   g = {on, ds (null = dự án đang mở), qty}; put(fn) nhận fn(g) -> g mới. Mỗi lần chọn ở ô dưới thêm 1 dự án (bật luôn ghi danh);
   "Tạo dự án mới" (tên, khách hàng, link Dezon…) tạo xong cũng thêm vào. Tài khoản nhà cung cấp chọn được cả dự án chung
   (nhãn "Cần duyệt": lưu xong gửi phiếu chờ Super Admin duyệt, N67); công ty khác chỉ thấy dự án của mình. */
export default function GhiPicker({ g, put, projSelRef, qtyLabel = 'Số lượng (mỗi dự án)', checkLabel }) {
  const { projects: tatCa, cur } = useQs()
  const ncc = nccSession_()
  const projects = useMemo(() => ghiProjs_(tatCa, ncc), [tatCa, ncc])   // dự án chỉ xem không ghi được
  const chung = useMemo(() => new Set(ncc ? projects.filter(isSharedProj).map(p => p.maDA) : []), [projects, ncc])
  const duyet = m => chung.has(m)
  const ds = ghiDs_(g, cur)
  const tenDA = m => ((projects || []).filter(p => p.maDA === m)[0] || {}).ten || m
  const pick = async v => {
    if (!v) return
    let m = v
    if (v === '__new__') { const p = await askCreateProject(); if (!p) return; m = p.maDA }
    put(x => { const d = ghiDs_(x, cur); return { ...x, on: true, ds: d.indexOf(m) >= 0 ? d : d.concat(m) } })
  }
  // = projOpts_(dự án chưa chọn): lọc trên danh sách đã xếp sẵn (sort ổn định nên cùng thứ tự)
  const conLai = projOptsCached(projects || []).filter(o => ds.indexOf(o[0]) < 0)
  return (
    <>
      <div className="qsi-dbgrid">
        <div className="qsi-field qsi-ghi-da"><label>Dự án {ds.length ? '(' + ds.length + ')' : ''}</label>
          <div className="qsi-ghi-chips">{ds.length ? ds.map(m => (
            <span className="qsi-ghi-chip" key={m}>{tenDA(m)}{duyet(m) && <em className="qsi-ghi-duyet" title="Dự án chung: Super Admin duyệt xong mới thêm vào bóc tách">{ENROLL_TAG}</em>}<button type="button" title="Bỏ dự án này" onClick={() => put(x => ({ ...x, ds: ds.filter(y => y !== m) }))}>✕</button></span>
          )) : <span className="qsi-ghi-none">Chưa chọn dự án</span>}</div>
          {/* gõ chữ để tìm, tên xếp A-Z (phiếu IT #79) */}
          <SearchSelect className="sm" inRef={projSelRef} value="" allLabel={null} placeholder="＋ Thêm dự án - gõ để tìm"
            options={conLai.concat([['__new__', '＋ Tạo dự án mới…']])} onChange={pick} noteOf={ncc ? (v => (duyet(v) ? ENROLL_TAG : '')) : undefined} /></div>
        <div className="qsi-field"><label>{qtyLabel}</label><input type="number" min="1" value={g.qty} onChange={e => { const q = e.target.value; put(x => ({ ...x, qty: q })) }} /></div>
      </div>
      <label className="qsi-ghck"><input type="checkbox" checked={!!g.on} onChange={e => { const on = e.target.checked; put(x => ({ ...x, on })) }} /> {checkLabel || ('Thêm sản phẩm này vào ' + (ds.length > 1 ? ds.length + ' dự án' : 'dự án') + ' đã chọn sau khi lưu')}</label>
    </>
  )
}
