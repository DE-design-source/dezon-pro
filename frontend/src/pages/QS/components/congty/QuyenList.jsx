import { useEffect, useState } from 'react'
import { qsToast, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import { normSet, countSet, countModules, fullSet } from '../admin/accessUtil'
import { loadAccessCatalog } from '../../../../services/accessService'
import { useSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, typesLoaded, loadCompanyTypes, useCompanyTypes } from '../../lib/companyTypes'
import { typeQuyenAcc, clearTypeQuyen } from './platformUtil'
import AccessDefDlg from './AccessDefDlg'
import QuyenNewDlg from './QuyenNewDlg'

/* Tab Quyền của Quản trị Dezon Pro (MarkUp 2026-12-22): danh sách trần quyền công ty mới theo loại công ty.
   Mỗi loại một dòng: đặt riêng / mặc định chung, số phân hệ được xem, số ô quyền (đếm như AccessMatrix "Đang bật x / y quyền").
   Sửa mở AccessDefDlg; Tạo quyền mới mở QuyenNewDlg (bước 1 nhóm + loại, bước 2 trần quyền); bỏ trần riêng ghi thẳng (clearTypeQuyen).
   Công ty đang có không đổi. */
export default function QuyenList() {
  useCompanyTypes()
  const sys = useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', cat: null, err: '' })
  const [n, setN] = useState(0)
  const [dlg, setDlg] = useState(null)     // {loai} (sửa) | {isNew: true} (tạo quyền mới) | null
  const [busy, setBusy] = useState('')     // khoá loại đang bỏ trần riêng
  const [tDone, setTDone] = useState(typesLoaded())   // đã thử tải loại tự thêm (lỗi thì vẫn hiện loại có sẵn)
  useEffect(() => { let alive = true; loadCompanyTypes().then(() => { if (alive) setTDone(true) }); return () => { alive = false } }, [])
  useEffect(() => {
    let alive = true
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    loadAccessCatalog().then(cat => { if (alive) setSt({ phase: 'ready', cat, err: '' }) },
      e => { if (alive) setSt({ phase: 'error', cat: null, err: e.message }) })
    return () => { alive = false }
  }, [n])

  const groups = CT_GROUPS.filter(g => g.items.length)
  const first = (groups[0] && groups[0].items[0] && groups[0].items[0][0]) || ''

  function create() {
    if (st.phase !== 'ready' || !(tDone || typesLoaded()) || !first || busy) return
    setDlg({ isNew: true })
  }
  async function clear(k, ten) {
    if (busy) return
    if (!(await qsConfirm({ title: 'Bỏ trần quyền riêng của "' + ten + '"?',
      note: 'Công ty mới thuộc loại "' + ten + '" sẽ dùng quyền mặc định chung. Công ty đang có không đổi.', ok: 'Bỏ trần riêng', nguyHiem: true }))) return
    setBusy(k)
    try { await clearTypeQuyen(k); qsToast(ten + ' dùng quyền mặc định chung') }
    catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setBusy('') }
  }

  let body
  if (st.phase === 'loading' || !(tDone || typesLoaded())) body = <div className="qsco-pf-st">Đang tải…</div>
  else if (st.phase === 'error') {
    body = <div className="qsco-pf-st"><span className="qsco-mx-err">Không tải được danh mục quyền: {st.err} <button type="button" className="qsa-btn xs" onClick={() => setN(x => x + 1)}>Thử lại</button></span></div>
  } else if (!groups.length) body = <div className="qsco-pf-st">Chưa có loại công ty nào.</div>
  else {
    const cat = st.cat
    const totalMod = cat.modules.length
    const totalQ = countSet(fullSet(cat))
    body = (
      <div className="qsco-ql-tw"><table className="qsa-tbl qsco-ql">
        <thead><tr><th>Loại công ty</th><th>Trần quyền</th><th className="r">Phân hệ</th><th className="r">Quyền</th><th /></tr></thead>
        <tbody>
          {groups.map(g => [
            <tr key={'g-' + g.key} className="qsco-ql-grp"><td colSpan={5}>{g.ten}<i>{g.items.length} loại</i></td></tr>,
            ...g.items.map(([k, ten, custom]) => {
              const r = typeQuyenAcc(sys, k, cat)
              const acc = normSet(r.acc, cat)
              const off = !!busy
              return (
                <tr key={k}>
                  <td className="qsco-ql-l"><span className="qsco-ql-ten"><b>{ten}</b>{custom ? <span className="qsco-rtt" title="Loại do Super Admin tự thêm">Tự thêm</span> : null}</span></td>
                  <td>{r.own ? <span className="qsco-badge ok">Đặt riêng</span> : <span className="qsco-badge locked">Mặc định chung</span>}</td>
                  <td className="r qsco-ql-n"><b>{countModules(acc)}</b> <i>/ {totalMod}</i></td>
                  <td className="r qsco-ql-n"><b>{countSet(acc)}</b> <i>/ {totalQ}</i></td>
                  <td className="qsco-pf-a"><div className="qsa-act">
                    <button type="button" className="qsa-btn xs" disabled={off} title={'Sửa trần quyền của ' + ten} aria-label={'Sửa trần quyền của ' + ten}
                      onClick={() => setDlg({ loai: k })}><QsIcon name="edit" size={12} /> Sửa</button>
                    {r.own ? <button type="button" className="qsa-btn ghost xs danger" disabled={off} title={'Bỏ trần quyền riêng của ' + ten + ', dùng quyền mặc định chung'}
                      aria-label={'Bỏ trần quyền riêng của ' + ten} onClick={() => clear(k, ten)}>
                      <QsIcon name="trash" size={12} /> {busy === k ? 'Đang bỏ…' : 'Bỏ trần riêng'}</button> : null}
                  </div></td>
                </tr>
              )
            }),
          ])}
        </tbody>
      </table></div>
    )
  }

  return (
    <div className="qsco-pf-c">
      <div className="qsco-pf-h">
        <span className="qsa-card-ic"><QsIcon name="lock" size={16} /></span>
        <div className="qsco-pf-t"><h3>Danh sách quyền</h3><i>Trần quyền của công ty mới theo loại công ty. Công ty đang có không đổi.</i></div>
        <button type="button" className="qsa-btn sm blue" disabled={st.phase !== 'ready' || !(tDone || typesLoaded()) || !first || !!busy} onClick={create}><QsIcon name="plus" size={13} /> Tạo quyền mới</button>
      </div>
      {body}
      {dlg && dlg.isNew ? <QuyenNewDlg onClose={() => setDlg(null)} onSaved={msg => qsToast(msg)} /> : null}
      {dlg && !dlg.isNew ? <AccessDefDlg initLoai={dlg.loai} onClose={() => setDlg(null)} onSaved={msg => qsToast(msg)} /> : null}
    </div>
  )
}
