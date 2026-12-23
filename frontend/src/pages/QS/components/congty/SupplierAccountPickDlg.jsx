import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { qbNorm_ } from '../../lib/format'
import { brandNorm } from '../../lib/brandScope'
import { accName, assignedOf, brandAccessNotes, brandsOf, brandTargets, patchAssign, seesTarget, setBrandAccess, withBrands } from '../../lib/supplierAssign'
import { qsConfirm, qsToast } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import { assignErr, useSupplierOptions } from './SupplierPick'
import './congty.css'

const SEARCH_MIN = 6   // nhiều hơn số tài khoản này thì hiện ô tìm
const num = n => (Number(n) || 0).toLocaleString('vi-VN')
const lockOf = x => (x.trangThaiDk === 'pending' ? ['pending', 'Chờ duyệt'] : x.trangThaiDk === 'rejected' ? ['rejected', 'Đã từ chối'] : x.active === false ? ['locked', 'Đã khoá'] : null)
const badge = x => { const l = lockOf(x); return l ? <span className={`qsco-badge ${l[0]}`}>{l[1]}</span> : null }

/* Hộp Chỉ định một trang Nhà cung cấp (trang chi tiết ở QS; Super Admin, Dev, Mod) cho nhiều tài khoản nhà cung cấp: chiều ngược của
   SupplierAssignDlg. Trang gom theo thương hiệu nên ncc (tên trang) là thương hiệu: đích = mọi nhà cung cấp ở kho Dezon có thương hiệu đó
   (brandTargets), chỉ định kèm giới hạn đúng thương hiệu này. Tích = tài khoản thấy sản phẩm của thương hiệu qua mọi đích (chỉ xem);
   phần khác của tài khoản giữ đúng phạm vi đang thấy (setBrandAccess). Lưu gọi PUT chỉ định của từng tài khoản đổi trạng thái, tuần tự. */
export default function SupplierAccountPickDlg({ ncc, onClose }) {
  const opts = useSupplierOptions()
  const [acc, setAcc] = useState({ phase: 'loading', list: [], err: '' })
  const [n, setN] = useState(0)
  const [sel, setSel] = useState({})   // id tài khoản -> tích mới (chỉ các tài khoản đã đổi)
  const [q, setQ] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const sending = useRef(false)
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  useEffect(() => {
    const ac = new AbortController()
    setAcc(s => ({ ...s, phase: s.phase === 'ready' ? 'ready' : 'loading', err: '' }))
    api.listSupplierAccounts(ac.signal).then(r => setAcc({ phase: 'ready', list: (r && r.suppliers) || [], err: '' }),
      e => { if (!isAbort(e)) setAcc(s => (s.phase === 'ready' ? s : { phase: 'error', list: [], err: assignErr(e) })) })
    return () => ac.abort()
  }, [n])

  const ten = String(ncc || '')
  const targets = opts.phase === 'ready' ? brandTargets(opts.list, ten) : []
  const opt = targets.length > 0
  const tk = new Set(targets.map(t => brandNorm(t.ncc)))
  const seen = u => targets.filter(t => seesTarget(u, t)).length
  const has = u => opt && seen(u) === targets.length
  const part = u => opt && seen(u) > 0 && seen(u) < targets.length
  const on = u => (Object.prototype.hasOwnProperty.call(sel, u.id) ? sel[u.id] : has(u))
  const rows = acc.list.flatMap(s => (s.taiKhoan || []).map(u => ({ s, u })))
  const changes = rows.filter(r => Object.prototype.hasOwnProperty.call(sel, r.u.id))
  const doi = changes.length > 0
  const ready = opts.phase === 'ready' && acc.phase === 'ready'

  function flip(u) {
    if (busy) return
    const next = !on(u)
    setSel(m => { const o = { ...m }; if (next === has(u)) delete o[u.id]; else o[u.id] = next; return o })
  }

  async function close() {
    if (sending.current) return
    if (doi && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Các tài khoản vừa tích / bỏ tích chưa được lưu.', ok: 'Bỏ', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    if (sending.current || !doi || !opt) return
    sending.current = true
    const them = changes.filter(r => sel[r.u.id]), bo = changes.filter(r => !sel[r.u.id])
    const done = []
    try {
      const them2 = changes.map(r => ({ r, l: brandAccessNotes(r.u, targets, sel[r.u.id]) })).filter(x => x.l.length && sel[x.r.u.id])
      if (them2.length && !(await qsConfirm({
        title: 'Chỉ định ' + ten + ' sẽ mở rộng phạm vi', ok: 'Vẫn lưu',
        note: them2.map(x => '"' + accName(x.r.u) + '": ' + x.l.join('; ')).join('. ') + '.',
      }))) return
      if (bo.length && !(await qsConfirm({
        title: 'Bỏ chỉ định ' + ten, ok: 'Bỏ chỉ định', nguyHiem: true,
        note: 'Tài khoản ' + bo.map(r => '"' + accName(r.u) + '"').join(', ') + ' sẽ không còn thấy sản phẩm có sẵn của ' + ten + ' ở kho Dezon. Nhà cung cấp khác đã chỉ định cho các tài khoản này giữ nguyên.'
          + bo.map(r => { const l = brandAccessNotes(r.u, targets, false); return l.length ? ' "' + accName(r.u) + '": ' + l.join('; ') + '.' : '' }).join(''),
      }))) return
      setBusy(true); setErr('')
      for (const r of changes) {
        const x = setBrandAccess(r.u, opts.list, targets, sel[r.u.id])
        const res = await api.setSupplierAssign(r.s.id, r.u.id, x.nhaCungCap, x.thuongHieuNcc)
        if (alive.current) setAcc(a => ({ ...a, list: patchAssign(a.list, r.s.id, r.u.id, res || {}) }))   // lỗi ở tài khoản sau vẫn thấy đúng phần đã lưu
        done.push(r.u.id)
      }
      qsToast(them.length && bo.length ? 'Đã chỉ định ' + ten + ' cho ' + num(them.length) + ' tài khoản, bỏ ở ' + num(bo.length) + ' tài khoản'
        : them.length ? 'Đã chỉ định ' + ten + ' cho ' + num(them.length) + ' tài khoản' : 'Đã bỏ chỉ định ' + ten + ' ở ' + num(bo.length) + ' tài khoản')
      onClose()
    } catch (e) {
      if (!alive.current) return
      setErr(assignErr(e) + (done.length ? '. Đã lưu ' + num(done.length) + '/' + num(changes.length) + ' tài khoản' : ''))
      if (done.length) setSel(m => { const o = { ...m }; done.forEach(id => { delete o[id] }); return o })
    } finally { sending.current = false; if (alive.current) setBusy(false) }
  }

  const retry = () => { if (opts.phase === 'error') opts.retry(); if (acc.phase === 'error') setN(x => x + 1) }
  const qn = qbNorm_(q.trim())
  const hit = r => !qn || qbNorm_(accName(r.u) + ' ' + r.u.username + ' ' + r.s.ten).indexOf(qn) >= 0
  const groups = acc.list.map(s => ({ s, us: (s.taiKhoan || []).filter(u => hit({ s, u })) })).filter(g => g.us.length)

  let body
  if (opts.phase === 'error' || acc.phase === 'error') {
    body = <div className="qsco-sa-st err" role="alert">Không tải được {acc.phase === 'error' ? 'tài khoản nhà cung cấp: ' + acc.err : 'nhà cung cấp ở kho Dezon: ' + opts.err}
      <button type="button" className="qsa-btn xs" onClick={retry}>Thử lại</button></div>
  } else if (!ready) body = <div className="qsco-sa-st" role="status">Đang tải tài khoản nhà cung cấp…</div>
  else if (!opt) body = <div className="qsco-sa-warn" role="status">{ten} chưa có sản phẩm nào ở kho Dezon nên chưa chỉ định được.</div>
  else if (!rows.length) body = <div className="qsco-sa-st">Chưa có tài khoản nhà cung cấp nào. Tạo ở Cài đặt &gt; Công ty &gt; Tài khoản nhà cung cấp.</div>
  else {
    body = <>
      {rows.length > SEARCH_MIN ? (
        <div className="qsco-f qsco-sap-q"><input type="search" value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm tài khoản hoặc công ty"
          aria-label="Tìm tài khoản nhà cung cấp" /></div>
      ) : null}
      <div className="qsco-sap-list">
        {groups.length ? groups.map(({ s, us }) => (
          <div key={s.id} className="qsco-sap-g" role="group" aria-label={'Tài khoản của ' + s.ten}>
            <div className="qsco-sap-gh"><b title={s.ten}>{s.ten}</b>{badge(s)}</div>
            {s.dungSpDezon === false ? <div className="qsco-sa-warn" role="status">Kho Dezon của {s.ten} đang tắt nên mọi tài khoản của họ chưa thấy sản phẩm có sẵn nào. Lưu tài khoản còn nhà cung cấp chỉ định sẽ bật lại cho cả công ty.</div> : null}
            {us.map(u => {
              const name = accName(u), mot = !Object.prototype.hasOwnProperty.call(sel, u.id) && part(u)
              const khac = assignedOf(u).filter(v => !tk.has(brandNorm(v)))
              return (
                <label key={u.id} className={`qsco-sap-u${on(u) ? ' on' : ''}`}>
                  <input type="checkbox" checked={on(u)} disabled={busy} onChange={() => flip(u)} ref={el => { if (el) el.indeterminate = mot }} />
                  <span className="qsco-sap-ut">
                    <span className="qsco-sap-n"><b title={name}>{name}</b>{name !== u.username ? <i title={u.username}>{u.username}</i> : null}{badge(u)}</span>
                    {khac.length ? <small title={withBrands(khac, brandsOf(u)).join(', ')}>Đang thấy {num(khac.length)} nhà cung cấp khác</small> : null}
                    {mot ? <small className="qsco-sap-lim">Đang thấy một phần: {targets.filter(t => seesTarget(u, t)).map(t => t.ncc).join(', ')}. Tích để thấy đủ.</small> : null}
                  </span>
                </label>
              )
            })}
          </div>
        )) : <div className="qsco-sa-st">Không tìm thấy tài khoản nào khớp "{q.trim()}".</div>}
      </div>
    </>
  }

  const nOn = ready && opt ? rows.filter(r => on(r.u)).length : 0
  return (
    <AdmDlg icon="tag" title={<span className="qsco-sa-tt" title={ten}>Chỉ định {ten} cho tài khoản</span>} className="qsco-pu" onClose={close}>
      <p className="qsco-sa-note">Tài khoản được tích thấy các sản phẩm có sẵn của {ten} ở kho Dezon (chỉ xem, không sao chép); sản phẩm mới của {ten} cũng tự hiện. Phần khác đã chỉ định cho từng tài khoản giữ nguyên.
        {opt ? <> Sản phẩm {ten} ở kho Dezon: {targets.map(t => t.ncc + ' (' + num(t.soSp) + ' SP)').join(', ')}.</> : null}
        {opt && !targets[0].th ? <> Kho Dezon không ghi thương hiệu {ten}: chỉ định sẽ áp cho cả nhà cung cấp {targets[0].ncc} (mọi thương hiệu).</> : null}</p>
      {body}
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err" role="alert">{err}</span>
          : ready && opt && rows.length ? <span className="qsco-sa-sum qsco-f-sp">Đang chọn <b>{num(nOn)}</b> tài khoản{doi ? ', ' + num(changes.length) + ' thay đổi chưa lưu' : ''}</span>
            : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn blue" disabled={busy || !doi || !opt} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu'}</button>
      </div>
    </AdmDlg>
  )
}
