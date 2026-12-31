import { useEffect, useRef, useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'
import AccessMatrix from '../admin/AccessMatrix'
import { toGrants } from '../admin/accessUtil'
import { loadAccessCatalog } from '../../../../services/accessService'
import { saveSysDefault, getSysDefaults, useSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, CT_TYPES, ctType, customTypes, customGroups, newGroupKey, newTypeKey, saveCompanyTypes, typeOverrides, useCompanyTypes } from '../../lib/companyTypes'
import { hasTypeQuyen, typeQuyenAcc, withTypeQuyen } from './platformUtil'

const STEPS = [
  ['loai', 'Nhóm và loại', 'Chọn hoặc tạo nhóm, rồi đặt tên loại'],
  ['quyen', 'Trần quyền', 'Quyền tối đa của công ty mới thuộc loại này'],
]
const gon = x => x.trim().replace(/\s+/g, ' ')
const trung = (a, b) => a.toLowerCase() === b.toLowerCase()

/* Hộp "Tạo quyền mới" (tab Quyền > Danh sách quyền, chỉ super), hai bước:
   1. Nhóm (chọn nhóm có sẵn hoặc tạo nhóm mới) + loại (đặt tên loại mới, hoặc chọn loại có sẵn của nhóm đó);
   2. Trần quyền riêng cho loại vừa chọn / tạo (AccessMatrix, bắt đầu từ trần đang lưu của loại hoặc quyền mặc định chung).
   Bấm Lưu: lưu nhóm + loại mới (companyTypes) rồi lưu trần quyền (newCompany.theoLoai[loai].quyen). Lưu trần lỗi thì loại đã tạo
   được giữ (made), bấm lại chỉ lưu trần quyền. onClose(), onSaved(msg). */
export default function QuyenNewDlg({ onClose, onSaved }) {
  useCompanyTypes()
  useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', cat: null, err: '' })
  const [n, setN] = useState(0)
  const [at, setAt] = useState(0)
  const [gMode, setGMode] = useState('co')   // co = nhóm có sẵn, moi = tạo nhóm mới
  const [gKey, setGKey] = useState(CT_GROUPS[0].key)
  const [gTen, setGTen] = useState('')
  const [tMode, setTMode] = useState('moi')  // moi = loại mới, co = loại có sẵn của nhóm
  const [tKey, setTKey] = useState('')
  const [tTen, setTTen] = useState('')
  const [acc, setAcc] = useState(null)
  const [accFor, setAccFor] = useState('')
  const [tried, setTried] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const made = useRef(null)   // {key, ten}: loại đã lưu ở lần bấm Lưu trước
  useEffect(() => {
    let alive = true
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    loadAccessCatalog().then(cat => { if (alive) setSt({ phase: 'ready', cat, err: '' }) },
      e => { if (alive) setSt({ phase: 'error', cat: null, err: e.message }) })
    return () => { alive = false }
  }, [n])
  const ready = st.phase === 'ready'

  const grp = gMode === 'co' ? CT_GROUPS.filter(g => g.key === gKey)[0] || null : null
  const items = grp ? grp.items : []
  const tm = gMode === 'moi' || !items.length ? 'moi' : tMode
  const gTenC = gon(gTen), tTenC = gon(tTen)
  const bad = {}
  if (gMode === 'moi') {
    if (!gTenC) bad.g = 'Nhập tên nhóm mới'
    else if (CT_GROUPS.some(g => trung(g.ten, gTenC))) bad.g = 'Đã có nhóm "' + gTenC + '"'
  } else if (!grp) bad.g = 'Chọn một nhóm'
  if (tm === 'moi') {
    if (!tTenC) bad.t = 'Nhập tên loại mới'
    else if (CT_TYPES.some(t => trung(t.ten, tTenC))) bad.t = 'Đã có loại "' + tTenC + '"'
  } else if (!items.some(x => x[0] === tKey)) bad.t = 'Chọn một loại'
  const tgt = made.current || (tm === 'co' ? { key: tKey, ten: (ctType(tKey) || {}).ten || '' } : { key: '', ten: tTenC })
  const grpTen = gMode === 'moi' ? gTenC : grp ? grp.ten : ''
  const dirty = at > 0 || !!gTenC || !!tTenC || (tm === 'co' && !!tKey)

  async function close() {
    if (busy) return
    if (dirty && !(await qsConfirm({ title: 'Bỏ thay đổi?', ok: 'Bỏ thay đổi', nguyHiem: true,
      note: made.current ? 'Loại "' + made.current.ten + '" đã tạo nhưng trần quyền chưa lưu: loại này đang dùng quyền mặc định chung.' : 'Nhóm, loại và trần quyền vừa chọn chưa được lưu.' }))) return
    onClose()
  }
  function next() {
    setTried(true)
    if (busy || !ready || bad.g || bad.t) return
    const f = tm === 'co' ? tKey : '#moi'
    if (f !== accFor || acc == null) { setAcc(typeQuyenAcc(getSysDefaults(), tm === 'co' ? tKey : '', st.cat).acc); setAccFor(f) }
    setErr(''); setAt(1)
  }
  async function save() {
    if (busy || !ready || acc == null) return
    setBusy(true); setErr('')
    try {
      let t = made.current
      if (!t) {
        if (tm === 'moi') {
          let nhom = gKey, groups = customGroups()
          if (gMode === 'moi') { nhom = newGroupKey(gTenC); groups = [...groups, { key: nhom, ten: gTenC }] }
          const key = newTypeKey(tTenC)
          await saveCompanyTypes([...customTypes(), { key, ten: tTenC, nhom }], typeOverrides(), groups)
          t = { key, ten: tTenC }
        } else t = { key: tKey, ten: tgt.ten }
        made.current = t
      }
      await saveSysDefault('newCompany', withTypeQuyen(getSysDefaults().newCompany, t.key, toGrants(acc, st.cat, true)))
      setBusy(false)
      onSaved(tm === 'moi' ? 'Đã tạo loại "' + t.ten + '" và lưu trần quyền riêng' : 'Đã lưu trần quyền riêng cho ' + t.ten)
      onClose()
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  const fErr = k => (tried && bad[k] ? <i className="qsco-ferr">{bad[k]}</i> : null)
  const fCls = k => `qsco-f${tried && bad[k] ? ' bad' : ''}`
  const seg = (val, set, opts) => (
    <div className="qsco-seg qsco-qn-seg" role="radiogroup">
      {opts.map(([k, label]) => (
        <button key={k} type="button" role="radio" aria-checked={val === k} className={'qsco-seg-b' + (val === k ? ' on' : '')} disabled={busy}
          onClick={() => { set(k); setErr('') }}>{label}</button>
      ))}
    </div>
  )
  const enter = e => { if (e.key === 'Enter') next() }

  const step1 = (
    <section className="qsco-wz-main">
      <div className="qsco-sec-h"><h4>Nhóm và loại công ty</h4><p>Chọn nhóm có sẵn hoặc tạo nhóm mới, rồi đặt tên loại. Loại mới hiện ở trang Đăng ký và form Tạo công ty.</p></div>
      <div className="qsco-qn">
        <div className={fCls('g')}>
          <label><span>Nhóm<em className="qsco-req">*</em></span></label>
          {seg(gMode, setGMode, [['co', 'Chọn nhóm có sẵn'], ['moi', 'Tạo nhóm mới']])}
          {gMode === 'co' ? (
            <div className="qsco-qn-chips" role="radiogroup" aria-label="Nhóm có sẵn">
              {CT_GROUPS.map(g => (
                <button key={g.key} type="button" role="radio" aria-checked={g.key === gKey} className={'qsco-chip' + (g.key === gKey ? ' on' : '')} disabled={busy}
                  onClick={() => { setGKey(g.key); setTKey(''); setErr('') }}>{g.ten}<i>{g.items.length} loại</i></button>
              ))}
            </div>
          ) : (
            <input value={gTen} maxLength={60} disabled={busy} autoFocus placeholder="VD: Đối tác, Đại lý…" aria-label="Tên nhóm mới"
              onChange={e => setGTen(e.target.value)} onKeyDown={enter} />
          )}
          {fErr('g')}
        </div>
        <div className={fCls('t')}>
          <label><span>Tên loại<em className="qsco-req">*</em></span><i className="qsco-fhint">Hiện ở trang Đăng ký và form Tạo công ty</i></label>
          {gMode === 'co' && items.length ? seg(tMode, setTMode, [['moi', 'Tạo loại mới'], ['co', 'Chọn loại có sẵn']]) : null}
          {tm === 'moi' ? (
            <input value={tTen} maxLength={60} disabled={busy} placeholder="VD: Thầu phụ, Nhà phân phối…" aria-label="Tên loại mới"
              onChange={e => setTTen(e.target.value)} onKeyDown={enter} />
          ) : (
            <div className="qsco-qn-chips" role="radiogroup" aria-label={'Loại của nhóm ' + grpTen}>
              {items.map(([k, ten]) => (
                <button key={k} type="button" role="radio" aria-checked={k === tKey} className={'qsco-chip' + (k === tKey ? ' on' : '')} disabled={busy}
                  onClick={() => { setTKey(k); setErr('') }}>{ten}{hasTypeQuyen(getSysDefaults(), k) ? <i>trần riêng</i> : null}</button>
              ))}
            </div>
          )}
          {fErr('t')}
          {tm === 'co' && tKey && hasTypeQuyen(getSysDefaults(), tKey) ? <i className="qsco-fnote">Loại này đã có trần quyền riêng: bước sau bắt đầu từ trần đang lưu, lưu sẽ thay trần cũ.</i> : null}
        </div>
      </div>
    </section>
  )

  const step2 = (
    <section className="qsco-wz-main">
      <div className="qsco-sec-h"><h4>Trần quyền cho {tgt.ten}</h4>
        <p>Nhóm {grpTen}{tm === 'moi' && !made.current ? ' (loại mới, tạo khi bấm Lưu)' : ''}. Công ty loại này đăng ký hoặc được tạo mới chỉ có các quyền này; công ty đang có không đổi.</p></div>
      {ready && acc != null ? <AccessMatrix catalog={st.cat} value={acc} onChange={v => { if (v) setAcc(v) }} allowDefault={false} /> : null}
    </section>
  )

  return (
    <AdmDlg icon="plus" title="Tạo quyền mới" wide className="qsco-dlg qsco-xl" onClose={close}>
      <div className="qsco-wz">
        <aside className="qsco-wz-side">
          <ol className="qsco-steps qsco-sa-steps">
            {STEPS.map((s, i) => (
              <li key={s[0]}>
                <div className={`qsco-step${i === at ? ' on' : ''}${i < at ? ' done' : ''}`} aria-current={i === at ? 'step' : undefined}>
                  <span className="qsco-step-n">{i < at ? <QsIcon name="check" size={13} /> : i + 1}</span>
                  <span className="qsco-step-t"><b>{s[1]}</b><i>{i === 0 && at > 0 ? grpTen + ' · ' + tgt.ten : s[2]}</i></span>
                </div>
              </li>
            ))}
          </ol>
        </aside>
        {at === 0 ? step1 : step2}
      </div>
      <div className="qsco-f-btn">
        <span className="qsco-f-step">Bước {at + 1} / {STEPS.length}</span>
        {err ? <span className="qsco-ferr qsco-rd-err" role="alert">{err}</span>
          : st.phase === 'error' ? <span className="qsco-ferr qsco-rd-err" role="alert">Không tải được danh mục quyền: {st.err} <button type="button" className="qsa-btn xs" onClick={() => setN(x => x + 1)}>Thử lại</button></span>
          : <span className="qsco-f-sp" />}
        {at === 0 ? <>
          <button key="cancel" type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
          <button key="next" type="button" className="qsa-btn blue" disabled={busy || !ready} onClick={next}>{ready ? 'Tiếp: Trần quyền' : 'Đang tải quyền…'}</button>
        </> : <>
          <button key="back" type="button" className="qsa-btn sm" disabled={busy || !!made.current} title={made.current ? 'Loại đã tạo, chỉ còn lưu trần quyền' : undefined}
            onClick={() => { setErr(''); setAt(0) }}>Quay lại</button>
          <button key="save" type="button" className="qsa-btn blue" disabled={busy || acc == null} onClick={save}>{busy ? 'Đang lưu…' : tm === 'moi' && !made.current ? 'Tạo loại và lưu trần quyền' : 'Lưu trần quyền'}</button>
        </>}
      </div>
    </AdmDlg>
  )
}
