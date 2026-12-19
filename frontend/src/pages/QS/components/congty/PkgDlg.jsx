import { useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'
import { CT_FEATURES } from '../admin/adminUtil'
import { saveSysDefault, getSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, ctTypeTen, useCompanyTypes } from '../../lib/companyTypes'
import { newCompanyPkg, hasTypePkg, typeQuyenMap } from './platformUtil'

const ALL = CT_FEATURES.map(f => f[0])
const pkOf = p => ({ feats: p.tinhNang.slice(), limit: String(p.gioiHanUser) })
const sameP = (a, b) => (!a && !b) || (!!a && !!b && a.limit.trim() === b.limit.trim() && a.feats.join() === b.feats.join())

/* Hộp đặt gói mặc định của công ty tạo mới (mục newCompany của mặc định hệ thống, chỉ super): tính năng + giới hạn người dùng.
   Gói chung + gói riêng theo hạng mục phân loại (theoLoai, lib/companyTypes.js); hạng mục chưa có gói riêng dùng gói chung.
   Chỉ điền sẵn vào form Tạo công ty / đăng ký, công ty đang có không đổi. loai0 = hạng mục mở sẵn ('' = gói chung). onClose(), onSaved(msg). */
export default function PkgDlg({ loai0 = '', onClose, onSaved }) {
  useCompanyTypes()
  const [s0] = useState(() => {
    const sys = getSysDefaults(), nc = sys.newCompany, tl = (nc && nc.theoLoai) || {}
    const m = { '': pkOf(newCompanyPkg(sys)) }
    Object.keys(tl).filter(k => hasTypePkg(sys, k)).forEach(k => { m[k] = pkOf(newCompanyPkg(sys, k)) })
    return m
  })
  // newCompany còn giữ theoLoai[loai].quyen (trần quyền theo loại, AccessDefDlg): lưu / bỏ gói không đụng tới; khoá quyen ở gốc
  // (trần quyền chung đã bỏ) không giữ lại
  const nc0 = getSysDefaults().newCompany
  const tq = typeQuyenMap(nc0)
  const nRieng = Object.keys(s0).filter(Boolean).length
  const has = !!(nc0 && (nc0.tinhNang || nc0.gioiHanUser || nRieng))
  // Giữ trần quyền theo loại (theoLoai[k].quyen, kể cả loại không có gói riêng)
  const keepQuyen = v => {
    Object.keys(tq).forEach(k => { v.theoLoai = v.theoLoai || {}; v.theoLoai[k] = { ...(v.theoLoai[k] || {}), quyen: tq[k] } })
    return Object.keys(v).length ? v : null
  }
  const [pk, setPk] = useState(s0)
  const [sel, setSel] = useState(loai0)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const own = !!pk[sel]
  const cur = pk[sel] || pk['']
  const keys = Array.from(new Set(Object.keys(s0).concat(Object.keys(pk))))
  const dirty = keys.some(k => !sameP(s0[k], pk[k]))
  const nOf = p => (/^\d{1,5}$/.test(p.limit.trim()) ? Number(p.limit) : 0)
  const put = patch => setPk(m => ({ ...m, [sel]: { ...(m[sel] || m['']), ...patch } }))
  const toggle = k => put({ feats: ALL.filter(x => (x === k ? cur.feats.indexOf(x) < 0 : cur.feats.indexOf(x) >= 0)) })
  const allOn = cur.feats.length === ALL.length
  const setOwn = on => setPk(m => { const n = { ...m }; if (on) n[sel] = { ...m[''], feats: m[''].feats.slice() }; else delete n[sel]; return n })

  async function close() {
    if (busy) return
    if (dirty && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Gói vừa chọn chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true }))) return
    onClose()
  }
  async function run(value, msg) {
    setBusy(true); setErr('')
    try { await saveSysDefault('newCompany', value); onSaved(msg) } catch (e) { setErr(e.message); setBusy(false) }
  }
  async function clear() {
    if (busy) return
    const ok = await qsConfirm({
      title: 'Bỏ gói mặc định',
      note: 'Bỏ gói chung' + (nRieng ? ' và ' + nRieng + ' gói riêng theo loại' : '') + '. Công ty tạo mới sẽ dùng đủ tính năng, 10 người dùng. Công ty đang có không đổi.',
      ok: 'Bỏ mặc định', nguyHiem: true,
    })
    if (ok) run(keepQuyen({}), 'Đã bỏ gói mặc định')
  }
  function save() {
    for (const k of Object.keys(pk)) {
      const ten = k ? 'Gói "' + ctTypeTen(k) + '": ' : ''
      if (!pk[k].feats.length) { setSel(k); setErr(ten + 'chọn ít nhất 1 tính năng'); return }
      if (!nOf(pk[k])) { setSel(k); setErr(ten + 'giới hạn người dùng phải là số từ 1'); return }
    }
    const theoLoai = {}
    Object.keys(pk).filter(Boolean).forEach(k => { theoLoai[k] = { tinhNang: pk[k].feats, gioiHanUser: nOf(pk[k]) } })
    const v = { tinhNang: pk[''].feats, gioiHanUser: nOf(pk['']) }
    if (Object.keys(theoLoai).length) v.theoLoai = theoLoai
    run(keepQuyen(v), 'Đã lưu gói mặc định cho công ty mới')
  }

  return (
    <AdmDlg icon="layers" title="Gói mặc định của công ty mới" className="qsco-pu" onClose={close}>
      <div className="qsco-f">
        <label><span>Áp cho</span><i className="qsco-fhint">Loại chưa có gói riêng dùng gói chung</i></label>
        <select value={sel} onChange={e => { setSel(e.target.value); setErr('') }}>
          <option value="">Gói chung</option>
          {CT_GROUPS.map(g => (
            <optgroup key={g.key} label={g.ten}>
              {g.items.map(([k, ten]) => <option key={k} value={k}>{ten}{pk[k] ? ' · gói riêng' : ''}</option>)}
            </optgroup>
          ))}
        </select>
      </div>
      {sel ? (
        <label className={`qsco-sw${own ? ' on' : ''}`}>
          <input type="checkbox" checked={own} onChange={e => setOwn(e.target.checked)} />
          <span className="qsco-sw-b" />
          <span className="qsco-sw-t"><b>Gói riêng cho {ctTypeTen(sel)}</b><i>{own ? 'Tắt để dùng lại gói chung.' : 'Đang dùng gói chung. Bật để chọn tính năng riêng.'}</i></span>
        </label>
      ) : null}
      <div className={`qsco-feat${sel && !own ? ' qsco-pk-off' : ''}`}>
        <div className="qsco-feat-h">Tính năng <span className={`qsco-cnt${cur.feats.length ? '' : ' zero'}`}>{cur.feats.length} / {CT_FEATURES.length}</span>
          <button type="button" className="qsco-all" disabled={!!sel && !own} onClick={() => put({ feats: allOn ? [] : ALL.slice() })}>{allOn ? 'Bỏ chọn hết' : 'Chọn tất cả'}</button></div>
        <div className="qsco-feat-b qsco-pk">
          {CT_FEATURES.map(f => {
            const on = cur.feats.indexOf(f[0]) >= 0
            return (
              <label key={f[0]} className={`qsco-fchk${on ? ' on' : ''}`}>
                <input type="checkbox" checked={on} disabled={!!sel && !own} onChange={() => toggle(f[0])} />
                <span className="qsco-fchk-box">{on ? <QsIcon name="check" size={11} stroke={3} /> : null}</span>
                <span className="qsco-fchk-t">{f[1]}</span>
              </label>
            )
          })}
        </div>
      </div>
      <div className="qsco-f qsco-pk-n">
        <label><span>Giới hạn người dùng</span><i className="qsco-fhint">Sửa được khi tạo từng công ty</i></label>
        <input inputMode="numeric" value={cur.limit} disabled={!!sel && !own} onChange={e => put({ limit: e.target.value })} />
      </div>
      <div className="qsco-rd-f">
        {has ? <button type="button" className="qsa-btn sm danger" disabled={busy} title="Về gói gốc: đủ tính năng, 10 người dùng, bỏ mọi gói riêng" onClick={clear}>Bỏ mặc định</button> : null}
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu gói'}</button>
      </div>
    </AdmDlg>
  )
}
