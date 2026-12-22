import { useRef, useState } from 'react'
import { mediaUrl } from '../../api/files'
import QsIcon from '../common/QsIcon'
import { ROLE_LBL, roleCls_, ngayConLai } from '../admin/adminUtil'
import { roleFits, roleTypeNames, roleTypesShort } from './platformUtil'

/* Bảng phân quyền theo công ty (tab Công ty, chỉ super): mỗi cột một công ty + cột cuối "Chưa thuộc công ty", mỗi hàng một vai trò
   (3 vai trò của công ty, rồi các vai trò tự tạo; tạo vai trò ở Quản trị Dezon Pro); ô giao nhau liệt kê tài khoản.
   Tài khoản có id trong userIds của vai trò tự tạo nằm ở hàng vai trò đó, còn lại ở hàng theo role.
   Bấm tên công ty ở đầu cột để mở thẻ thông tin (onPick). Kéo thẻ tài khoản sang ô khác = đổi công ty và / hoặc vai trò (onMove,
   CongTyTab hỏi lại rồi gọi máy chủ). Quản trị hệ thống và Mod ở khối Quản trị Dezon Pro (PlatformCard), không có trong bảng. Nút + trong ô: tạo tài khoản vào đúng ô đó (onAdd).
   users = {[id công ty]: {phase, list}}, unassigned = {phase, list}, roles = {phase, list}: tải ở CongTyTab (đã bỏ tài khoản của Dezon Pro bằng ctUser).
   Trang phân quyền của một công ty (MarkUp 2026-12-15: chọn công ty -> trang công ty -> phân quyền): list = [công ty đó], showNone = false,
   onPick bỏ trống (đầu cột không bấm được); trang "Chưa thuộc công ty": list = [], showNone = true. Lỗi tải vai trò: hàng cuối có nút Thử lại.
   Vai trò tự tạo theo loại công ty (companyTypes, [] = mọi loại): có cột công ty thì chỉ hiện hàng vai trò áp được cho loại của một công ty
   trong bảng, cộng hàng vai trò đang có tài khoản trong bảng (đánh dấu "Khác loại"); ô của công ty khác loại không nhận thả / thêm tài khoản
   (máy chủ cũng chặn). Đổi loại công ty không gỡ tài khoản đang theo vai trò. */
/* Cấp tài khoản công ty theo bảng phân cấp (2026-12-15): Admin, Nhân viên. 'subadmin' (Admin phụ) là cấp cũ: chỉ có hàng khi còn tài khoản ở cấp đó,
   không thả thẻ vào, không tạo mới */
export const SYS_ROLES = ['admin', 'staff']
const LEGACY = 'subadmin'
export const NONE = '__none'
const MAX = 8

export const ctStatus = c => {
  // Công ty tự đăng ký (trangThaiDk): chờ duyệt / bị từ chối đứng trước "Tạm khoá" (cả hai đều active = false)
  if (c.trangThaiDk === 'pending') return ['pending', 'Chờ duyệt']
  if (c.trangThaiDk === 'rejected') return ['rejected', 'Đã từ chối']
  const d = ngayConLai(c.hanDung)
  return !c.active ? ['locked', 'Tạm khoá'] : (d !== null && d < 0 ? ['expired', 'Hết hạn'] : ['ok', 'Đang hoạt động'])
}
/* Tài khoản của công ty / chưa thuộc công ty: Super Admin, Dev, Mod chỉ hiện ở Quản trị Dezon Pro */
export const ctUser = u => u.role !== 'super' && !u.dev && !u.mod
export const tenOf = u => String(u.hoTen || u.username || '').trim()

export default function CongTyMatrix({ list, users, unassigned, roles, selId, busyIds, onPick, onRetry, onRetryUnassigned, onRetryRoles, onMove, onAdd, onRole, showNone = true }) {
  const [more, setMore] = useState({})   // ô đang mở hết: {'hàng|cột': true}
  const [drag, setDrag] = useState(null)   // {uid, row, col}: thẻ đang kéo
  const [over, setOver] = useState('')     // ô đang được rê qua khi kéo: 'hàng|cột'
  const dragRef = useRef(null)
  const rolesOk = roles.phase === 'ready'
  const custom = rolesOk ? roles.list : []
  // id tài khoản -> id vai trò tự tạo
  const roleOf = {}
  custom.forEach(r => (r.userIds || []).forEach(id => { roleOf[String(id)] = String(r.id) }))
  const rowOf = u => (roleOf[String(u.id)] ? 'c:' + roleOf[String(u.id)] : 'r:' + (u.role || 'staff'))
  const cols = list.map(c => ({ key: String(c.id), c })).concat(showNone ? [{ key: NONE, c: null }] : [])
  const colData = key => (key === NONE ? unassigned : users[key])
  // id tài khoản đang hiện trong bảng: giữ hàng vai trò khác loại còn tài khoản để thẻ không biến mất khỏi màn hình
  const shownIds = {}
  cols.forEach(col => { const d = colData(col.key); ((d && d.list) || []).forEach(u => { shownIds[String(u.id)] = true }) })
  const fitsAny = r => !list.length || list.some(c => roleFits(r, c.phanLoai))
  const visRoles = custom.filter(r => fitsAny(r) || (r.userIds || []).some(id => shownIds[String(id)]))
  // ô của công ty khác loại với vai trò: không thả, không thêm tài khoản (cột Chưa thuộc công ty luôn được)
  const fitCell = (row, col) => {
    if (row.indexOf('c:') !== 0 || col === NONE) return true
    const r = custom.filter(x => 'c:' + x.id === row)[0]
    const c = list.filter(x => String(x.id) === col)[0]
    return !r || !c || roleFits(r, c.phanLoai)
  }
  const hasLegacy = cols.some(col => { const d = colData(col.key); return !!d && (d.list || []).some(u => u.role === LEGACY && !roleOf[String(u.id)]) })
  const sysRows = hasLegacy ? [SYS_ROLES[0], LEGACY].concat(SYS_ROLES.slice(1)) : SYS_ROLES
  const rows = sysRows.map(r => ({ key: 'r:' + r, sys: r })).concat(visRoles.map(r => ({ key: 'c:' + r.id, role: r, khac: !fitsAny(r) })))
  // hàng cấp cũ (hàng Admin phụ, vai trò tự tạo cấp Admin phụ): không thả thẻ vào, không thêm tài khoản
  const noIn = {}
  rows.forEach(rw => { if (rw.sys === LEGACY || (rw.role && rw.role.baseRole === LEGACY)) noIn[rw.key] = true })


  const stopDrag = () => { dragRef.current = null; setDrag(null); setOver('') }
  const startDrag = (e, u, row, col) => {
    const d = { u, uid: String(u.id), row, col }
    dragRef.current = d
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', u.username || String(u.id))
    setTimeout(() => { if (dragRef.current === d) setDrag({ uid: d.uid, row, col }) }, 0)   // để ảnh kéo chụp thẻ chưa mờ
  }
  // chưa có vai trò tự tạo (lỗi tải) thì không thả: không biết thẻ đang ở hàng vai trò nào, chuyển có thể mất liên kết vai trò
  const canDrop = (row, col) => { const d = dragRef.current; return rolesOk && !!d && !noIn[row] && fitCell(row, col) && !(d.row === row && d.col === col) }
  const cellDnD = (row, col) => {
    const k = row + '|' + col
    return {
      onDragOver: e => {
        if (!canDrop(row, col)) return
        e.preventDefault()
        e.dataTransfer.dropEffect = 'move'
        if (over !== k) setOver(k)
      },
      onDragLeave: e => { if (over === k && !e.currentTarget.contains(e.relatedTarget)) setOver('') },
      onDrop: e => {
        const d = dragRef.current
        e.preventDefault()
        stopDrag()
        if (!d || !rolesOk || noIn[row] || !fitCell(row, col) || (d.row === row && d.col === col)) return
        onMove(d.u, { row: d.row, col: d.col }, { row, col })
      },
    }
  }

  return (
    <div className="qsco-mx-wrap">
      <table className={'qsco-mx' + (drag ? ' dragging' : '')}>
        <thead>
          <tr>
            <th className="qsco-mx-rh" scope="col">Vai trò</th>
            {list.map(c => <CtHead key={c.id} c={c} on={String(selId) === String(c.id)} onPick={onPick ? () => onPick(c.id) : null} />)}
            {showNone ? (
              <th scope="col">
                <div className="qsco-mx-ct none" title="Tài khoản chưa gắn công ty nào: không đăng nhập được cho tới khi được xếp vào một công ty">
                  <span className="qsco-mx-ini"><QsIcon name="building" size={14} /></span>
                  <span className="qsco-mx-t"><b>Chưa thuộc công ty</b><i>Không đăng nhập được</i></span>
                </div>
              </th>
            ) : null}
          </tr>
        </thead>
        <tbody>
          {rows.map(rw => {
            const rTen = rw.role ? rw.role.name : ROLE_LBL[rw.sys]
            const loai = rw.role ? roleTypeNames(rw.role) : []
            return (
              <tr key={rw.key} className={rw.role ? 'cr' : undefined}>
                <th className="qsco-mx-rh" scope="row">
                  {rw.role ? (
                    <button type="button" className="qsco-mx-role" onClick={() => onRole(rw.role)}
                      title={'Sửa quyền, đổi tên hoặc xoá vai trò ' + rw.role.name + ' - áp cho ' + (loai.length ? loai.join(', ') : 'mọi loại công ty')
                        + (rw.khac ? '. Vai trò không áp cho loại của công ty này: tài khoản đang gắn giữ quyền, không xếp thêm được' : '')}>
                      <b>{rw.role.name}</b>
                      <i>Cấp {ROLE_LBL[rw.role.baseRole] || rw.role.baseRole} · {(rw.role.userIds || []).length} tài khoản</i>
                      <span className="qsco-mx-rt">
                        <span className={`qsco-rtt${loai.length ? '' : ' all'}`}>{roleTypesShort(rw.role)}</span>
                        {rw.khac ? <span className="qsco-rtt khac">Khác loại</span> : null}
                      </span>
                    </button>
                  ) : <span className={`qsa-role ${roleCls_(rw.sys)}`}>{ROLE_LBL[rw.sys]}</span>}
                </th>
                {cols.map(col => {
                  const k = rw.key + '|' + col.key
                  const ctTen = col.c ? col.c.ten : 'Chưa thuộc công ty'
                  const fit = fitCell(rw.key, col.key)
                  const cls = [String(selId) === col.key ? 'on' : '', over === k ? 'drop' : '', fit ? '' : 'nofit'].filter(Boolean).join(' ')
                  return (
                    <td key={col.key} className={cls || undefined} {...cellDnD(rw.key, col.key)}
                      aria-label={drag && !noIn[rw.key] && fit ? 'Thả vào ' + ctTen + ' - ' + rTen : undefined}>
                      <Cell u={colData(col.key)} rolesPhase={roles.phase} rolesOk={rolesOk} pick={x => rowOf(x) === rw.key} busyIds={busyIds}
                        open={!!more[k]} onMore={() => setMore(m => ({ ...m, [k]: !m[k] }))} dropHint={!!drag && !noIn[rw.key] && fit && !(drag.row === rw.key && drag.col === col.key)}
                        dragId={drag ? drag.uid : ''} onStart={(e, x) => startDrag(e, x, rw.key, col.key)} onEnd={stopDrag}
                        onRetry={() => (col.key === NONE ? onRetryUnassigned() : onRetry(col.c.id))}
                        onAdd={noIn[rw.key] || !fit ? null : () => onAdd({
                          congTyId: col.c ? col.c.id : null, ma: col.c ? col.c.ma : '', ctTen,
                          role: rw.role ? rw.role.baseRole : rw.sys, roleId: rw.role ? rw.role.id : null, roleTen: rTen,
                        })}
                        addTitle={'Thêm tài khoản vào ' + ctTen + ' - ' + rTen} />
                    </td>
                  )
                })}
              </tr>
            )
          })}
          {roles.phase === 'error' ? (
            <tr className="qsco-mx-addrow">
              <th className="qsco-mx-rh" scope="row">
                <span className="qsco-mx-err">Lỗi tải vai trò <button type="button" className="qsa-btn xs" onClick={onRetryRoles}>Thử lại</button></span>
              </th>
              <td colSpan={cols.length} className="qsco-mx-note">{'Không tải được danh sách vai trò tự tạo: ' + (roles.err || '') + '. Tài khoản đang xếp theo vai trò hệ thống.'}</td>
            </tr>
          ) : null}
        </tbody>
      </table>
    </div>
  )
}

function CtHead({ c, on, onPick }) {
  const [logoBad, setLogoBad] = useState(false)
  const stt = ctStatus(c)
  const inner = (
    <>
      {c.logoUrl && !logoBad
        ? <img className="qsco-mx-lg" src={mediaUrl(c.logoUrl)} alt="" onError={() => setLogoBad(true)} />
        : <span className="qsco-mx-ini">{(c.ten || '?').trim().charAt(0).toUpperCase()}</span>}
      <span className="qsco-mx-t">
        <b>{c.ten}</b>
        <i>{c.ma} · <em className={stt[0]}>{stt[1]}</em></i>
      </span>
    </>
  )
  return (
    <th scope="col">
      {onPick ? (
        <button type="button" className={'qsco-mx-ct' + (on ? ' on' : '')} aria-expanded={on}
          title={on ? 'Đóng thông tin công ty ' + c.ten : 'Xem thông tin và thao tác của công ty ' + c.ten} onClick={onPick}>{inner}</button>
      ) : <div className="qsco-mx-ct">{inner}</div>}
    </th>
  )
}

function Cell({ u, rolesPhase, rolesOk, pick, busyIds, open, onMore, dropHint, dragId, onStart, onEnd, onRetry, onAdd, addTitle }) {
  if (!u || u.phase === 'loading' || rolesPhase === 'loading' || rolesPhase === 'idle') return <span className="qsco-mx-muted">Đang tải…</span>
  if (u.phase === 'error') {
    return <span className="qsco-mx-err">Không tải được <button type="button" className="qsa-btn xs" onClick={onRetry}>Thử lại</button></span>
  }
  const arr = (u.list || []).filter(pick).sort((a, b) => tenOf(a).localeCompare(tenOf(b), 'vi'))
  const shown = open ? arr : arr.slice(0, MAX)
  const add = onAdd ? (
    <button type="button" className="qsco-mx-add" title={addTitle} aria-label={addTitle} onClick={onAdd}><QsIcon name="plus" size={11} /></button>
  ) : null
  if (!arr.length) {
    return (
      <div className="qsco-mx-us">
        <span className="qsco-mx-muted">{dropHint ? 'Thả vào đây' : '-'}</span>{add}
      </div>
    )
  }
  return (
    <div className="qsco-mx-us">
      {shown.map(x => {
        const busy = !!(busyIds && busyIds[String(x.id)])
        const movable = x.role !== 'super'
        const can = movable && !busy && rolesOk
        const hint = busy ? ' - đang chuyển…' : can ? ' - kéo sang ô khác để đổi công ty / vai trò'
          : movable ? ' - chưa tải được vai trò tự tạo nên tạm không kéo được (bấm Thử lại ở cuối bảng)' : ''
        return (
          <span key={x.id} className={'qsco-mx-u' + (x.active ? '' : ' off') + (can ? ' dr' : '') + (dragId === String(x.id) ? ' drag' : '') + (busy ? ' busy' : '')}
            draggable={can} onDragStart={can ? e => onStart(e, x) : undefined} onDragEnd={can ? onEnd : undefined}
            title={x.username + (x.active ? '' : ' (đã khoá)') + hint}>{tenOf(x)}</span>
        )
      })}
      {arr.length > MAX ? (
        <button type="button" className="qsco-mx-more" onClick={onMore}>{open ? 'Thu gọn' : '+' + (arr.length - MAX) + ' người'}</button>
      ) : null}
      {add}
    </div>
  )
}
