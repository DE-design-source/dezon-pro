import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { money } from '../../lib/format'
import { useQs } from '../../state/QsData'
import { useQsSession } from '../../session/QsSession'
import { getState, refreshNotifCount, setCongTyLocal, setState } from '../../state/store'
import { qsToast, qsConfirm, qsAsk, qsAlert } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserModal from './UserModal'
import AppointModal from './AppointModal'
import UsersCard, { Card, Stats, QSA_EXPAND, hrPosOf, userActs } from './UsersCard'
import { CoPicker, CoScope } from './CoScope'
import ModDlg from '../congty/ModDlg'
import ProductThumb from '../common/ProductThumb'
import { mediaUrl } from '../../api/files'

const LOG_CAP = 1000   // máy chủ trả tối đa 1000 mục nhật ký 1 lần (users.auditLimit)
import * as hrApi from '../../../ChamCong/api'
import { anTong_ } from '../../lib/purchase'
import CompanyCard from './CompanyCard'
import PurDetail from './PurDetail'
import DxDetail from './DxDetail'
import ProjectReviewCard from './ProjectReviewCard'
import EnrollReqCard from './EnrollReqCard'
import { RqItem, RvBody, RvBy, rvItems, rvPend, rvSoft, rvSoftNew, rvSt } from './ReviewRow'
import {
  admActionLabel_, fmtDateTime_, PUR_CLS, DRQ_LBL, DX_TEN_, DX_ICO_, dxStatusCls_, LY_DO_MAX,
} from './adminUtil'
import './admin.css'

/* Mục Công ty của quản trị công ty / Admin phụ / Mod (Cài đặt) — thông tin công ty, tài khoản, phân quyền;
   mục Yêu cầu, Nhật ký: duyệt yêu cầu xoá SP / đơn mua hàng / đề xuất, nhật ký.
   Port PUB/admin.js (renderAdmin 5-15, admStats_ 16-26, rqItem_ 27-34, admUsersCard_ 37-64, admPurCard_ 114-133,
   admReqCard_/drqResolve 134-155, admLogCard_ 156-159, admResetPw/admToggleActive/admDelete 273-278)
   + admDxCard_/dxResolve PUB/muahang.js:359-391.
   Tải lại TOÀN BỘ danh sách mỗi lần tab được mở (visibleSeq), như renderAdmin.
   Ý định điều hướng (từ thông báo): {purDetail: maDon} mở chi tiết đơn; {highlightDrq: id} làm nổi yêu cầu xoá;
   {dxDetail: ma} mở chi tiết phiếu đề xuất (M13.1). */
/* view: 'admin' = mọi thẻ trừ yêu cầu và nhật ký; 'nhatky' = mục Nhật ký hoạt động;'yeucau' = mục Yêu cầu của Cài đặt (Yêu cầu xóa sản phẩm + Yêu cầu mua hàng + Đề xuất mua hàng) */
export default function AdminTab({ view = 'admin' }) {
  const { visibleSeq, panelVisible, consumeIntent, reloadProducts, congTy } = useQsData()
  /* Admin (subadmin, M14.7): chỉ thẻ Tài khoản - tạo / phân quyền nhân viên trong phạm vi quyền của mình; isAdmin = false
     (không thẻ công ty, không yêu cầu / nhật ký / HR). canManageUsers = admin | super | subadmin */
  const { me, isAdmin, isSuper, viewAs, isSubAdmin, isMod, canManageUsers } = useQsSession()
  // Mod ở công ty được giao: như Admin phụ chỉ có thẻ Tài khoản, nhưng tạo / sửa được cả tài khoản Admin
  const usersOnly = isSubAdmin || isMod
  const seq = visibleSeq('admin')
  const vis = panelVisible('admin')
  const [st, setSt] = useState({ phase: 'idle', err: '', d: null })
  const [reloadN, setReloadN] = useState(0)
  /* Mục Yêu cầu / Nhật ký theo công ty: super (không "xem như" công ty nào) chọn công ty -> tải riêng dữ liệu công ty đó
     (x-view-company cho từng request, không đổi chế độ xem chung); selUser = lọc theo 1 nhân viên */
  const coView = view === 'yeucau' || view === 'nhatky'
  const [selCo, setSelCo] = useState('')
  const [selUser, setSelUser] = useState('')
  const [sc, setSc] = useState({ phase: 'idle', co: '', d: null, err: '' })
  useEffect(() => { setSelUser('') }, [selCo, viewAs, view])
  useEffect(() => {
    if (!vis || !isSuper || viewAs || !coView || !selCo) return undefined
    const ac = new AbortController(), sig = ac.signal
    setSc(s => ({ phase: 'loading', co: selCo, view, d: s.co === selCo && s.view === view ? s.d : null, err: '' }))
    Promise.all(view === 'nhatky'
      ? [api.getAuditLog(300, sig, selCo)]
      : [api.listDeleteRequests(sig, selCo), api.listPurchaseRequests(sig, selCo), api.listDeXuat(undefined, sig, selCo).catch(e => { if (isAbort(e)) throw e; return [] }),
        api.listProductReviews(sig, selCo).catch(rvSoft), api.listSupplierReviews(sig, selCo).catch(rvSoft),
        api.listProjectReviews(sig, selCo).catch(rvSoftNew)])
      .then(r => {
        if (sig.aborted) return
        setSc({ phase: 'ready', co: selCo, view, err: '', d: view === 'nhatky' ? { logs: r[0] || [] }
          : { reqs: r[0] || [], purs: r[1] || [], dxs: r[2] || [], spr: r[3] || null, ncr: r[4] || null, dar: r[5] || null } })
      }, e => { if (!isAbort(e) && !sig.aborted) setSc({ phase: 'error', co: selCo, view, d: null, err: e.message }) })
    return () => ac.abort()
  }, [vis, isSuper, viewAs, coView, selCo, view, reloadN, seq])
  const scopeCt = isSuper && !viewAs && coView && selCo ? selCo : undefined
  /* Số liệu trên thẻ chọn công ty: mỗi công ty 1 lượt tải theo x-view-company.
     Yêu cầu: {pend, total} (xoá SP + đơn mua + đề xuất + SP / NCC chờ duyệt lên kho Dezon + dự án chờ lên Danh sách dự án); Nhật ký: {logs} (tối đa LOG_CAP mục, đủ thì hiện "LOG_CAP+") */
  const [coCnt, setCoCnt] = useState({ view: '', m: {} })
  const ctsKey = st.d && st.d.cts ? st.d.cts.map(c => c.id).join(',') : ''
  useEffect(() => {
    if (!vis || !isSuper || viewAs || !coView || selCo || !ctsKey) return undefined
    const ac = new AbortController(), sig = ac.signal
    const ids = ctsKey.split(',')
    setCoCnt(s => (s.view === view ? s : { view, m: {} }))
    ids.forEach(id => {
      const p = view === 'nhatky'
        ? api.getAuditLog(LOG_CAP, sig, id).then(l => ({ logs: (l || []).length }))
        : Promise.all([api.listDeleteRequests(sig, id), api.listPurchaseRequests(sig, id), api.listDeXuat(undefined, sig, id).catch(e => { if (isAbort(e)) throw e; return [] }),
          api.listProductReviews(sig, id).catch(rvSoft), api.listSupplierReviews(sig, id).catch(rvSoft),
          api.listProjectReviews(sig, id).catch(rvSoftNew)])
          .then(r => {
            const a = r[0] || [], b = r[1] || [], c = r[2] || []
            return { pend: a.filter(x => x.status === 'pending').length + b.filter(x => x.status === 'Chờ duyệt').length + c.filter(x => x.status === 'Chờ duyệt').length
                + rvPend(r[3]) + rvPend(r[4]) + rvPend(r[5]),
              total: a.length + b.length + c.length + rvItems(r[3]).length + rvItems(r[4]).length + rvItems(r[5]).length }
          })
      p.then(v => { if (!sig.aborted) setCoCnt(s => ({ view, m: { ...(s.view === view ? s.m : {}), [id]: v } })) },
        e => { if (!isAbort(e) && !sig.aborted) setCoCnt(s => ({ view, m: { ...(s.view === view ? s.m : {}), [id]: { err: 1 } } })) })
    })
    return () => ac.abort()
  }, [vis, isSuper, viewAs, coView, selCo, view, ctsKey, reloadN, seq])
  /* Ghi danh SP vào dự án Dezon / dự án chung (N67): phiếu chờ duyệt của mọi công ty NCC, chỉ super duyệt.
     enr = {items} | {err} | {none} (máy chủ cũ chưa có route) | null (đang tải); enrN = Thử lại / nạp lại riêng khối này */
  const [enr, setEnr] = useState(null)
  const [enrN, setEnrN] = useState(0)
  useEffect(() => {
    if (!vis || !isSuper || view !== 'yeucau') return undefined
    const ac = new AbortController(), sig = ac.signal
    setEnr(s => (s && !s.err ? s : null))   // nạp lại giữ danh sách cũ (không nháy "Đang tải…"); chỉ lần đầu / sau lỗi mới về trạng thái đang tải
    api.listEnrollRequests('pending', sig).then(r => {
      if (!sig.aborted) setEnr({ items: Array.isArray(r) ? r : ((r && r.requests) || []) })
    }, e => { if (!isAbort(e) && !sig.aborted) setEnr(rvSoftNew(e)) })
    return () => ac.abort()
  }, [vis, isSuper, view, viewAs, reloadN, enrN, seq])
  const [userDlg, setUserDlg] = useState(null)   // {user, back} | null; back() = mở lại hộp Chi tiết tài khoản khi Huỷ
  const [aptUser, setAptUser] = useState(null)   // tài khoản đang bổ nhiệm vào cơ cấu tổ chức (AppointModal) | null
  /* Mod tạo Mod khác (bảng phân cấp 2026-12-15): hộp ModDlg với nhóm quyền phòng ban (GET /access/staff-roles) và chỉ các công ty
     Mod được giao (/auth/me: modCongTy; "Tất cả công ty" chỉ khi chính Mod được giao tất cả - modTatCaCt). Máy chủ kiểm tập con */
  const [modDlg, setModDlg] = useState(null)     // {roles} | null
  const [modLoad, setModLoad] = useState(false)
  function openModDlg() {
    if (modLoad) return
    setModLoad(true)
    api.listStaffRoles().then(r => {
      // ModDlg lọc nhóm cấp Nhân viên theo baseRole; nhóm vượt quyền của Mod (allowed = false) không đưa vào
      const roles = ((r && r.roles) || []).filter(x => x.allowed !== false).map(x => ({ ...x, baseRole: 'staff' }))
      setModDlg({ roles })
    }, e => qsToast('Không tải được nhóm quyền: ' + e.message)).finally(() => setModLoad(false))
  }
  /* Vị trí trong cơ cấu HR của từng tài khoản (cột Bổ nhiệm): {userId: {unit, position, head}}; công ty không có HR / không đọc được -> null (ẩn cột) */
  const [hrPos, setHrPos] = useState(null)
  useEffect(() => {
    // hồ sơ HR theo công ty đang làm việc (công ty "Xem như" của super, không thì công ty của tài khoản: mọi tài khoản, kể cả super, thuộc 1 công ty)
    const ctNow = (congTy && congTy.id) || (me && me.congTyId) || ''
    if (!vis || !isAdmin || !ctNow) { setHrPos(null); return undefined }
    let off = false
    hrApi.load().then(st => {
      if (off) return
      setHrPos(hrPosOf(st))
    }, () => { if (!off) setHrPos(null) })
    return () => { off = true }
  }, [vis, isAdmin, reloadN, viewAs, congTy && congTy.id])   // eslint-disable-line react-hooks/exhaustive-deps
  const [purCode, setPurCode] = useState('')
  const [dxMa, setDxMa] = useState('')
  /* Link record từ Workbench: /cai-dat?tab=qs-yeucau&po=<mã đơn> | &dx=<mã phiếu> (nhận thêm tên ý định cũ purDetail/dxDetail). */
  const [sp, setSp] = useSearchParams()
  const qPo = sp.get('po') || sp.get('don') || sp.get('purDetail') || ''
  const qDx = sp.get('dx') || sp.get('phieu') || sp.get('de-xuat') || sp.get('dxDetail') || ''
  const urlIntentRef = useRef('')
  const pendingHl = useRef(null)
  const pendingCard = useRef(null)   // khối cần mở + cuộn tới khi đến từ thông báo ('sprv' | 'nccrv' | 'darv' | 'gdrv')
  const pendingOrder = useRef(null)
  const qReview = sp.get('review')
  const qOrder = sp.get('order')
  useEffect(() => {
    if (!['sprv', 'pur'].includes(qReview) || !vis || !canManageUsers || view !== 'yeucau') return
    const currentCompany = (congTy && congTy.id) || (me && me.congTyId)
    if (isSuper && !viewAs && !currentCompany) return
    if (isSuper && !viewAs) setSelCo(String(currentCompany))
    pendingCard.current = qReview
    pendingOrder.current = qReview === 'pur' ? qOrder : null
    setSp(prev => { const next = new URLSearchParams(prev); next.delete('review'); next.delete('order'); return next }, { replace: true })
  }, [qReview, qOrder, vis, canManageUsers, view, setSp, isSuper, viewAs, congTy, me])
  const bodyRef = useRef(null)

  useEffect(() => {
    if (!qPo && !qDx) { urlIntentRef.current = ''; return }
    if (!vis || !canManageUsers || view !== 'yeucau') return
    const key = qPo + '|' + qDx
    if (urlIntentRef.current === key) return
    urlIntentRef.current = key
    if (qPo) setPurCode(String(qPo))
    if (qDx) setDxMa(String(qDx))
    setSp(prev => {
      const n = new URLSearchParams(prev)
      ;['po', 'don', 'purDetail', 'dx', 'phieu', 'de-xuat', 'dxDetail'].forEach(k => n.delete(k))
      return n
    }, { replace: true })
  }, [qPo, qDx, vis, canManageUsers, view, setSp])

  useEffect(() => {
    if (!vis || !canManageUsers) return undefined
    // StrictMode chạy effect 2 lần: ý định đọc 1 lần vào ref để lần chạy sau vẫn còn
    const it = consumeIntent('admin')
    if (it && it.purDetail) setPurCode(String(it.purDetail))
    if (it && it.dxDetail) setDxMa(String(it.dxDetail))
    if (it && it.highlightDrq != null) pendingHl.current = String(it.highlightDrq)
    if (it && it.revCard) pendingCard.current = String(it.revCard)
    const ac = new AbortController()
    const sig = ac.signal
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    ;(async () => {
      if (usersOnly) {
        // Admin phụ (subadmin) / Mod: chỉ danh sách tài khoản (máy chủ lọc: nhân viên công ty mình + chính mình) và quyền duyệt SP của mình;
        // các route yêu cầu / nhật ký / đề xuất / người được giao duyệt chỉ cho quản trị công ty (403) nên không gọi
        const users = await api.adminListUsers(sig)
        const rights = await api.getSpApprovalRights(sig).catch(e => { if (isAbort(e)) throw e; return null })
        return { users: users || [], reqs: [], purs: [], logs: [], dxs: [], cts: [], approvers: {},
          spr: { items: [], duyet: false }, ncr: { items: [], duyet: false }, dar: { items: [], duyet: false },
          rights: rights ? { duyet: !!rights.duyet, giaoDuyet: !!rights.giaoDuyet } : { duyet: false, giaoDuyet: false } }
      }
      const [users, reqs, purs, logs] = await Promise.all([
        api.adminListUsers(sig), api.listDeleteRequests(sig), api.listPurchaseRequests(sig), api.getAuditLog(120, sig),
      ])
      let dxs = []
      // giữ cách bản gốc (admin.js:11-12): lỗi đề xuất / công ty không chặn cả trang, nhưng phải báo rõ
      try { dxs = (await api.listDeXuat(undefined, sig)) || [] } catch (e) { if (isAbort(e)) throw e; dxs = []; if (!sig.aborted) qsToast('Lỗi tải đề xuất: ' + e.message) }
      // Duyệt sản phẩm theo phân cấp (M14.6): admin được giao duyệt {userId: bool} + quyền của tài khoản đang đăng nhập.
      // Lỗi 2 mục này không chặn cả trang (máy chủ cũ chưa có route): coi như chưa giao
      const soft = e => { if (isAbort(e)) throw e; return null }
      // SP / NCC / dự án chờ duyệt: lỗi chỉ hiện ở khối tương ứng (rvSoft)
      const [apv, rights, spr, ncr, dar] = await Promise.all([api.listProductApprovers(sig).catch(soft), api.getSpApprovalRights(sig).catch(soft),
        api.listProductReviews(sig).catch(rvSoft), api.listSupplierReviews(sig).catch(rvSoft), api.listProjectReviews(sig).catch(rvSoftNew)])
      const approvers = {}
      ;(apv || []).forEach(a => { if (a && a.id != null) approvers[String(a.id)] = !!a.duocDuyetSp })
      let cts = []
      if (isSuper) { try { cts = (await api.listCongTy(sig)) || [] } catch (e) { if (isAbort(e)) throw e; cts = []; if (!sig.aborted) qsToast('Lỗi tải danh sách công ty: ' + e.message) } }
      return { users: users || [], reqs: reqs || [], purs: purs || [], logs: logs || [], dxs, cts, approvers, spr, ncr, dar,
        rights: rights ? { duyet: !!rights.duyet, giaoDuyet: !!rights.giaoDuyet } : { duyet: isSuper, giaoDuyet: isSuper } }
    })().then(d => {
      if (sig.aborted) return
      setSt({ phase: 'ready', err: '', d })
    }, e => {
      if (isAbort(e) || sig.aborted) return
      setSt({ phase: 'error', err: e.message, d: null })
    })
    return () => ac.abort()
  }, [seq, reloadN, canManageUsers, usersOnly, isMod ? (congTy && congTy.id) || '' : ''])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Thông báo yêu cầu xoá: cuộn tới và nháy sáng đúng thẻ (notifHighlight_, PUB/app.js:56-60) */
  useEffect(() => {
    if (st.phase !== 'ready' || pendingHl.current == null || !bodyRef.current) return undefined
    const id = pendingHl.current
    pendingHl.current = null
    const el = bodyRef.current.querySelector('[data-drq="' + CSS.escape(id) + '"]') || bodyRef.current.querySelector('[data-card="drq"]')
    if (!el) return undefined
    window.dispatchEvent(new CustomEvent(QSA_EXPAND, { detail: 'drq' }))   // thẻ đang thu gọn thì mở ra trước
    let t = 0
    const t0 = setTimeout(() => {
      el.scrollIntoView({ block: 'center' })
      el.classList.add('qsa-flash')
      t = setTimeout(() => el.classList.remove('qsa-flash'), 1800)
    }, 30)
    return () => { clearTimeout(t0); clearTimeout(t); el.classList.remove('qsa-flash') }
  }, [st])

  /* Thông báo SP / NCC / dự án chờ duyệt: mở khối (nếu đang thu gọn) rồi cuộn tới */
  useEffect(() => {
    if (st.phase !== 'ready' || pendingCard.current == null || !bodyRef.current) return undefined
    const el = bodyRef.current.querySelector('[data-card="' + CSS.escape(pendingCard.current) + '"]')
    if (!el) return undefined   // super đang ở lưới chọn công ty: giữ ý định tới khi mở 1 công ty
    const card = pendingCard.current
    pendingCard.current = null
    window.dispatchEvent(new CustomEvent(QSA_EXPAND, { detail: card }))
    const order = pendingOrder.current
    pendingOrder.current = null
    const t0 = setTimeout(() => {
      const target = order ? el.querySelector('[data-purchase="' + CSS.escape(order) + '"]') : null
      ;(target || el).scrollIntoView({ block: 'start' })
      if (target) target.classList.add('qsa-flash')
    }, 30)
    return () => clearTimeout(t0)
  }, [st, sc])

  const reload = () => setReloadN(n => n + 1)

  /* Thẻ Thông tin công ty (M17.1): admin sửa công ty của phiên; super chỉ khi đang xem một công ty, bản lấy từ listCongTy.
     Admin (subadmin) không sửa cài đặt công ty */
  const coEdit = !isAdmin || isSubAdmin ? null
    : isSuper ? ((st.d && viewAs && st.d.cts.filter(x => String(x.id) === String(viewAs))[0]) || null)
      : (congTy && me && congTy.id === me.congTyId ? congTy : null)
  function coSaved(r) {
    // chỉ công ty của chính người dùng mới được áp vào phiên (màu / logo / tên trên thanh trên đổi ngay)
    if (r && me && me.congTyId && String(me.congTyId) === String(r.id)) setCongTyLocal(r)
    if (isSuper) reload()   // super: nạp lại listCongTy, không đổi S.congTy
  }

  if (!canManageUsers) {
    return (
      <div className="qsa-root">
        <div className="qsa-hd"><h2>Quản trị</h2></div>
        <div className="qsa-empty">Bạn không có quyền truy cập.</div>
      </div>
    )
  }

  /* ---- hành động (port nguyên văn thông điệp của bản gốc) ---- */
  async function purResolve(maDon, approve) {
    if (!approve && !await qsConfirm('Từ chối đơn mua hàng ' + maDon + '?')) return
    api.resolvePurchaseRequest(maDon, approve, undefined, scopeCt).then(() => {
      qsToast(approve ? 'Đã duyệt đơn ' + maDon : 'Đã từ chối đơn ' + maDon); reload(); refreshNotifCount()
    }, e => qsToast('Lỗi: ' + e.message))
  }
  async function drqResolve(id, approve) {
    let lyDo = ''
    if (!approve) {
      // M15.2: hỏi lý do từ chối (tuỳ chọn) thay cho hộp xác nhận; Huỷ = không từ chối; quá dài thì mở lại hộp với nội dung đã gõ
      for (;;) {
        lyDo = await qsAsk({
          title: 'Từ chối yêu cầu xóa này?', note: 'Lý do (nếu có, tối đa ' + LY_DO_MAX + ' ký tự) được gửi kèm thông báo cho người yêu cầu.',
          label: 'Lý do từ chối (tuỳ chọn)', value: lyDo, placeholder: 'VD: sản phẩm vẫn đang dùng trong dự án', required: false, confirmText: 'Từ chối',
        })
        if (lyDo == null) return
        if ([...lyDo].length <= LY_DO_MAX) break
        qsToast('Lý do tối đa ' + LY_DO_MAX + ' ký tự (đang có ' + [...lyDo].length + ')')
      }
    }
    api.resolveDeleteRequest(id, approve, lyDo, undefined, scopeCt).then(r => {
      qsToast(approve ? ('Đã duyệt & xóa ' + ((r && r.deleted) || 0) + ' sản phẩm' + (r && r.loi ? (' — có sản phẩm không xoá được: ' + r.loi) : '')) : 'Đã từ chối yêu cầu')
      reload(); refreshNotifCount()
      if (approve) reloadProducts().catch(e => qsToast('Lỗi tải lại danh sách sản phẩm: ' + e.message))
    }, e => qsToast('Lỗi: ' + e.message))
  }
  async function dxResolve(ma, approve) {
    if (!approve && !await qsConfirm('Từ chối phiếu ' + ma + '?')) return
    api.resolveDeXuat(ma, approve, undefined, scopeCt).then(() => {
      qsToast(approve ? ('Đã duyệt phiếu ' + ma) : ('Đã từ chối phiếu ' + ma)); reload(); refreshNotifCount()
    }, e => qsToast('Lỗi: ' + e.message))
  }
  /* Duyệt SP lên kho Dezon (công ty không phải công ty chính: chỉ super; máy chủ quyết định). Gửi id dòng như Danh sách SP */
  async function spRevApprove(ids) {
    if (!ids.length) return
    try {
      const r = await api.setSpDuyet(ids.map(String), true, undefined, scopeCt)
      const errs = (r && r.errors) || []
      if (errs.length) {
        await qsAlert({ title: errs.length + ' sản phẩm không duyệt được', ok: 'Đã hiểu',
          note: 'Đã duyệt ' + ((r && r.ok) || 0) + ' sản phẩm. Các sản phẩm dưới đây thì không:', dong: errs.map(e => e.key + ' — ' + e.error) })
      } else qsToast('Đã duyệt ' + ((r && r.ok) || 0) + ' sản phẩm')
      reload(); refreshNotifCount()
      reloadProducts().catch(e => qsToast('Lỗi tải lại danh sách sản phẩm: ' + e.message))
    } catch (e) { qsToast('Lỗi: ' + e.message) }
  }
  /* o: ghi đè chữ của hộp (vd gỡ dự án khỏi danh sách) */
  async function askRejectNote(title, o) {
    let note = ''
    for (;;) {
      note = await qsAsk({
        title, note: 'Lý do (bắt buộc, tối đa ' + LY_DO_MAX + ' ký tự) được gửi kèm thông báo cho người tạo để sửa lại.',
        label: 'Lý do từ chối', placeholder: 'VD: thiếu ảnh, sai thương hiệu', required: true, confirmText: 'Từ chối', ...o, value: note,
      })
      if (note == null) return null
      note = String(note).trim()
      if (!note) { qsToast('Cần nhập lý do từ chối'); continue }
      if ([...note].length <= LY_DO_MAX) return note
      qsToast('Lý do tối đa ' + LY_DO_MAX + ' ký tự (đang có ' + [...note].length + ')')
    }
  }
  async function spRevReject(items) {
    if (!items.length) return
    const note = await askRejectNote(items.length === 1 ? ('Từ chối sản phẩm "' + (items[0].ten || items[0].ma || '') + '"?') : ('Từ chối ' + items.length + ' sản phẩm?'))
    if (note == null) return
    return api.rejectProductReviews(items.map(x => x.id), note, scopeCt).then(r => {
      qsToast('Đã từ chối ' + ((r && r.n) || 0) + ' sản phẩm'); reload(); refreshNotifCount()
    }, e => qsToast('Lỗi: ' + e.message))
  }
  async function nccRevResolve(ten, approve) {
    let note = ''
    if (!approve) { note = await askRejectNote('Từ chối nhà cung cấp "' + ten + '"?'); if (note == null) return }
    return api.resolveSupplierReview(ten, approve, note, scopeCt).then(() => {
      qsToast(approve ? ('Đã duyệt nhà cung cấp ' + ten + ' lên kho Dezon') : ('Đã từ chối nhà cung cấp ' + ten)); reload(); refreshNotifCount()
    }, e => qsToast('Lỗi: ' + e.message))
  }
  /* Dự án lên Danh sách dự án (N63, chỉ super): approve = false với dự án đã duyệt là gỡ khỏi danh sách */
  async function daRevResolve(r, approve) {
    const ten = r.ten || r.maDA, go = r.trangThai === 'daDuyet'
    let note = ''
    if (!approve) {
      note = await (go
        ? askRejectNote('Gỡ dự án "' + ten + '" khỏi Danh sách dự án?', { label: 'Lý do gỡ', placeholder: 'VD: ảnh chưa đúng dự án', confirmText: 'Gỡ khỏi danh sách',
          note: 'Các công ty khác sẽ không còn thấy dự án này. Lý do (bắt buộc, tối đa ' + LY_DO_MAX + ' ký tự) được gửi kèm thông báo cho người gửi.' })
        : askRejectNote('Từ chối dự án "' + ten + '"?', { placeholder: 'VD: thiếu ảnh, thiếu khu vực',
          note: 'Lý do (bắt buộc, tối đa ' + LY_DO_MAX + ' ký tự) được gửi kèm thông báo cho người gửi để sửa lại.' }))
      if (note == null) return
    }
    return api.resolveProjectReview(r.maDA, approve, note, scopeCt).then(() => {
      qsToast(approve ? ('Đã duyệt dự án ' + ten + ' lên Danh sách dự án') : go ? ('Đã gỡ dự án ' + ten + ' khỏi Danh sách dự án') : ('Đã từ chối dự án ' + ten))
      reload(); refreshNotifCount()
      // không dùng reloadProjects của store: hàm đó báo tab đang mở (chính tab này) tải lại thêm 1 lượt
      api.getProjects().then(ps => {
        const cur = getState().cur
        setState({ projects: ps || [], cur: (cur && (ps || []).find(p => p.maDA === cur.maDA)) || cur })
      }).catch(e => qsToast('Lỗi tải lại danh sách dự án: ' + e.message))
    }, e => {
      qsToast('Lỗi: ' + e.message)
      if (e.status === 409) reload()   // người khác vừa xử lý: nạp lại trạng thái
    })
  }
  /* Ghi danh SP vào dự án (N67, chỉ super): duyệt = máy chủ thêm dòng vào bóc tách của dự án đích; từ chối cần lý do.
     Phiếu kind 'ncc' (N68): duyệt = thêm tên nhà cung cấp vào tab Nhà cung cấp của dự án đích */
  async function enrResolve(r, approve) {
    const sp = r.productName || r.productCode || '', da = r.projectName || r.projectCode || '', ncc = r.kind === 'ncc'
    let note = ''
    if (approve) {
      if (!await qsConfirm(ncc
        ? { title: 'Duyệt thêm nhà cung cấp "' + sp + '"?', ok: 'Duyệt',
          note: 'Thêm nhà cung cấp "' + sp + '" vào dự án "' + da + '" (yêu cầu của ' + (r.companyName || 'nhà cung cấp') + ').' }
        : { title: 'Duyệt ghi danh sản phẩm "' + sp + '"?', ok: 'Duyệt',
          note: 'Thêm ' + (r.quantity != null ? r.quantity : 1) + ' "' + sp + '" của ' + (r.companyName || 'nhà cung cấp') + ' vào bóc tách của dự án "' + da + '".' })) return
    } else {
      note = await askRejectNote((ncc ? 'Từ chối thêm nhà cung cấp "' : 'Từ chối ghi danh "') + sp + '" vào dự án "' + da + '"?',
        { placeholder: ncc ? 'VD: nhà cung cấp không tham gia dự án này' : 'VD: sản phẩm không dùng cho dự án này',
          note: 'Lý do (bắt buộc, tối đa ' + LY_DO_MAX + ' ký tự) được gửi kèm thông báo cho nhà cung cấp.' })
      if (note == null) return
    }
    return api.resolveEnrollRequest(r.id, approve, note).then(() => {
      setEnr(d => (d && d.items ? { items: d.items.filter(x => String(x.id) !== String(r.id)) } : d))
      qsToast(ncc
        ? (approve ? ('Đã duyệt, thêm nhà cung cấp "' + sp + '" vào dự án ' + da) : ('Đã từ chối thêm nhà cung cấp "' + sp + '" vào dự án ' + da))
        : (approve ? ('Đã duyệt, thêm "' + sp + '" vào dự án ' + da) : ('Đã từ chối ghi danh "' + sp + '" vào dự án ' + da)))
      refreshNotifCount()
    }, e => {
      qsToast('Lỗi: ' + e.message)
      if (e.status === 409 || e.status === 404) setEnrN(n => n + 1)   // đã có người xử lý / dự án không còn: nạp lại danh sách
    })
  }
  const uActs = userActs(undefined, reload)

  const d = st.d
  // Tài khoản công ty (không gồm super). Super đang xem 1 công ty (viewAs) chỉ thấy tài khoản của công ty đó;
  // admin công ty đã được máy chủ lọc sẵn theo công ty mình.
  const coUsers = d ? d.users.filter(u => u.role !== 'super' && !u.mod && (!isSuper || !viewAs || String(u.congTyId) === String(viewAs))) : []
  let body
  if (st.phase === 'error') {
    body = <div className="qsa-empty">Lỗi tải: {st.err}</div>
  } else if (st.phase !== 'ready' || !d) {
    body = <div className="qsa-empty">Đang tải…</div>
  } else if (coView && isSuper && !viewAs && !selCo) {
    // phiếu ghi danh chờ duyệt cộng vào số "chờ duyệt" của công ty NCC gửi (thẻ chọn công ty)
    const cm = coCnt.view === view ? coCnt.m : {}, gd = {}
    if (view === 'yeucau') rvItems(enr).forEach(r => { const k = String(r.companyId); gd[k] = (gd[k] || 0) + 1 })
    const cnt = {}
    Object.keys(cm).forEach(k => { const v = cm[k]; cnt[k] = v.err || !gd[k] ? v : { ...v, pend: v.pend + gd[k], total: v.total + gd[k] } })
    body = <>
      {view === 'yeucau' ? <EnrollReqCard data={enr} onResolve={enrResolve} onRetry={() => setEnrN(n => n + 1)} /> : null}
      <CoPicker cts={d.cts} users={d.users} kind={view} cnt={cnt} logCap={LOG_CAP} onPick={setSelCo} />
    </>
  } else if (coView) {
    // công ty đang xem: super chọn ở danh sách (selCo) hoặc đang "xem như" (viewAs); admin = công ty của mình
    const coId = isSuper ? (viewAs || selCo) : ((me && me.congTyId) || '')
    const co = isSuper ? (d.cts.filter(c => String(c.id) === String(coId))[0] || null) : congTy
    const us = d.users.filter(u => u.role !== 'super' && (!isSuper || String(u.congTyId) === String(coId)))
    const own = isSuper && !viewAs
    const src = own ? (sc.co === selCo && sc.view === view ? sc.d : null) : d
    const su = selUser ? us.filter(u => String(u.id) === selUser)[0] : null
    const nm = x => String(x || '').trim().toLowerCase()
    // Người gửi lưu theo tên (yêu cầu xoá: họ tên lúc gửi; đơn mua / đề xuất: ô "Người gửi" nhập tay) -> so khớp họ tên hoặc tên đăng nhập
    const byK = k => r => !su || (!!nm(r[k]) && (nm(r[k]) === nm(su.hoTen) || nm(r[k]) === nm(su.username)))
    const byU = byK('requester')
    const nLog = own ? 300 : 120
    const logNote = su ? <p className="qsa-cs-note">Lọc trong {nLog} mục nhật ký gần nhất của công ty.</p> : null
    const head = <CoScope co={co} users={us} sel={selUser} onSel={setSelUser} onBack={own ? () => setSelCo('') : null} />
    if (own && sc.phase === 'error' && sc.co === selCo && sc.view === view) body = <>{head}<div className="qsa-empty">Lỗi tải: {sc.err}</div></>
    else if (!src) body = <>{head}<div className="qsa-empty">Đang tải…</div></>
    else if (view === 'nhatky') body = <>{head}{logNote}<LogCard logs={src.logs.filter(l => !su || nm(l.username) === nm(su.username))} /></>
    else {
      body = (
        <>
          {head}
          {isSuper ? <EnrollReqCard data={enr} filter={r => String(r.companyId) === String(coId) && byK('requesterName')(r)}
            onResolve={enrResolve} onRetry={() => setEnrN(n => n + 1)} /> : null}
          <SpRevCard data={src.spr} byU={byK('nguoiTao')} onApprove={spRevApprove} onReject={spRevReject} onRetry={reload} />
          <NccRevCard data={src.ncr} byU={byK('nguoiGui')} onResolve={nccRevResolve} onRetry={reload} />
          <ProjectReviewCard data={src.dar} byU={byK('nguoiGui')} onResolve={daRevResolve} onRetry={reload} />
          <ReqCard reqs={src.reqs.filter(byU)} onResolve={drqResolve} />
          <PurCard purs={src.purs.filter(byU)} onOpen={setPurCode} onResolve={purResolve} />
          <DxCard dxs={src.dxs.filter(byU)} onOpen={setDxMa} onResolve={dxResolve} />
        </>
      )
    }
  } else {
    body = (
      <>
        <Stats d={d} nUsers={coUsers.length} usersOnly={usersOnly} />
        {coEdit ? (
          <CompanyCard c={coEdit} onSaved={coSaved} />
        ) : null}
        <UsersCard meId={me && me.id} mePerms={(me && me.perms) || []} users={coUsers} isSuper={isSuper} isMod={isMod} isSubAdmin={isSubAdmin} cts={d.cts} approvers={d.approvers} hrPos={hrPos} hrCt={(congTy && congTy.id) || (me && me.congTyId) || ''} onAppoint={setAptUser}
          onCreate={() => setUserDlg({ user: null })} onCreateMod={isMod ? openModDlg : null} modBusy={modLoad} onEdit={(u, back) => setUserDlg({ user: u, back })}
          onResetPw={uActs.resetPw} onToggle={uActs.toggle} onDelete={uActs.del} />
      </>
    )
  }

  const defaultCt = (congTy && congTy.id) || (me && me.congTyId) || ''
  return (
    <div className="qsa-root" ref={bodyRef}>
      <div className="qsa-hd"><h2>{view === 'nhatky' ? 'Nhật ký hoạt động' : view === 'yeucau' ? 'Yêu cầu — Duyệt sản phẩm, nhà cung cấp, dự án, ghi danh, xóa sản phẩm, mua hàng & đề xuất' : usersOnly ? 'Công ty — Người dùng' : 'Công ty — Thông tin & người dùng'}</h2>
        {view === 'admin' ? <span className="qsa-hd-note">{isSubAdmin ? 'Admin phụ chỉ tạo và phân quyền tài khoản nhân viên, trong phạm vi quyền của mình.'
          : isMod ? 'Mod tạo và phân quyền tài khoản Admin, Nhân viên ở công ty đang làm việc; tạo Mod khác trong các công ty mình được giao.'
            : 'Admin quản lý tài khoản doanh nghiệp, tạo và phân quyền tài khoản trong công ty · Nhân viên không mở được trang này.'}</span> : null}</div>
      {body}
      {userDlg ? (
        <UserModal user={userDlg.user} isSuper={isSuper} isSubAdmin={isSubAdmin} viewer={me} companies={d ? d.cts : []} defaultCt={defaultCt}
          rights={d ? d.rights : null} approved={!!(d && userDlg.user && d.approvers[String(userDlg.user.id)])} users={d ? d.users : []}
          onClose={() => { const b = userDlg.back; setUserDlg(null); if (b) b() }} onSaved={msg => { qsToast(msg); setUserDlg(null); reload() }} />
      ) : null}
      {modDlg ? (
        <ModDlg mod={null} roles={modDlg.roles} companies={Array.isArray(me && me.modCongTy) ? me.modCongTy : []} allowAll={!!(me && me.modTatCaCt)}
          onClose={() => setModDlg(null)} onSaved={msg => { qsToast(msg); setModDlg(null); reload() }} />
      ) : null}
      {aptUser ? (
        <AppointModal user={aptUser} onClose={() => setAptUser(null)} onSaved={msg => { qsToast(msg); setAptUser(null); reload() }} />
      ) : null}
      {purCode ? <PurDetail code={purCode} scopeCt={scopeCt} onClose={() => setPurCode('')} onResolve={purResolve} /> : null}
      {dxMa ? <DxDetail ma={dxMa} onClose={() => setDxMa('')} onResolve={dxResolve} /> : null}
    </div>
  )
}

/* useQs() + congTy của phiên (không nằm trong hợp đồng useQs) */
function useQsData() {
  const q = useQs()
  const s = useQsSession()
  return { ...q, congTy: s.congTy }
}

function ReqCard({ reqs, onResolve }) {
  const pending = reqs.filter(r => r.status === 'pending')
  return (
    <Card title="Yêu cầu xóa sản phẩm" icon="trash" card="drq" badge={pending.length} bodyCls="qsa-rq-body">
      {reqs.length ? reqs.map(r => {
        const items = r.items || []
        return (
          <RqItem key={r.id} cls={r.status} drq={String(r.id)} icon="trash"
            title={<><b>{r.requester || ''}</b> yêu cầu xóa {items.length} sản phẩm</>}
            meta={<>{items.map((it, i) => <span key={i} className="it">{it.ten || it.maSP}</span>)}
              {r.status !== 'pending' && r.resolver ? <span className="qsa-rq-by">Xử lý bởi {r.resolver}</span> : null}
              {r.lyDo ? <span className="qsa-rq-why"><b>Lý do:</b> {r.lyDo}</span> : null}
              {r.status === 'rejected' && r.lyDoTuChoi ? <span className="qsa-rq-why no"><b>Lý do từ chối:</b> {r.lyDoTuChoi}</span> : null}</>}
            badgeCls={r.status} badgeText={DRQ_LBL[r.status] || r.status}
            actions={r.status === 'pending' ? <>
              <button type="button" className="qsa-btn blue xs" onClick={() => onResolve(r.id, true)}>Duyệt &amp; xóa</button>
              <button type="button" className="qsa-btn ghost xs danger" onClick={() => onResolve(r.id, false)}>Từ chối</button>
            </> : null}
            time={fmtDateTime_(r.at)} />
        )
      }) : <div className="qsa-empty">Chưa có yêu cầu xóa nào.</div>}
    </Card>
  )
}

function PurCard({ purs, onOpen, onResolve }) {
  const pending = purs.filter(r => r.status === 'Chờ duyệt')
  return (
    <Card title="Yêu cầu mua hàng" icon="cart" card="pur" badge={pending.length} bodyCls="qsa-rq-body">
      {purs.length ? purs.map(r => {
        const scls = PUR_CLS[r.status] || 'pending'
        return (
          <RqItem key={r.maDon} purchase={r.maDon} cls={scls} clickable icon="cart" onClick={() => onOpen(r.maDon)}
            title={<><b>{r.maDon}</b> · {r.supplier || '—'}{anTong_(r) ? null : <> · <span className="qsa-rq-amt">{money(r.total)}đ</span></>}
              <button type="button" className="qsa-btn ghost xs" onClick={e => { e.stopPropagation(); onOpen(r.maDon) }} aria-label={`Xem chi tiết đơn ${r.maDon}`}><QsIcon name="eye" size={12} /> Xem chi tiết</button></>}
            meta={<>Người gửi <b>{r.requester || '—'}</b>{r.phongBan ? (' · ' + r.phongBan) : ''} · Dự án {r.project || '—'} · {r.soSp || 0} SP
              {r.resolver ? <span className="qsa-rq-by">Xử lý bởi {r.resolver}{r.resolvedAt ? ' · ' + fmtDateTime_(r.resolvedAt) : ''}</span> : null}</>}
            badgeCls={scls} badgeText={r.status || ''}
            actions={scls === 'pending' ? <>
              <button type="button" className="qsa-btn blue xs" onClick={e => { e.stopPropagation(); onResolve(r.maDon, true) }}>Duyệt</button>
              <button type="button" className="qsa-btn ghost xs danger" onClick={e => { e.stopPropagation(); onResolve(r.maDon, false) }}>Từ chối</button>
            </> : null}
            time={fmtDateTime_(r.at)} />
        )
      }) : <div className="qsa-empty">Chưa có đơn mua hàng nào.</div>}
    </Card>
  )
}

function DxCard({ dxs, onOpen, onResolve }) {
  const pending = dxs.filter(r => r.status === 'Chờ duyệt')
  return (
    <Card title="Đề xuất mua hàng" icon="gauge" card="dx" hint="chiết khấu · thanh toán — tách khỏi đơn mua hàng" badge={pending.length} bodyCls="qsa-rq-body">
      {dxs.length ? dxs.map(r => {
        const scls = dxStatusCls_(r.status)
        const tien = r.loai === 'tt'
          ? <>Tổng đề xuất <span className="qsa-rq-amt">{money(r.tongDeXuat)}đ</span></>
          : <>Giảm <span className="qsa-rq-amt">{money(r.tienGiam)}đ</span> · còn {money(r.tongDeXuat)}đ</>
        return (
          <RqItem key={r.ma} cls={scls} clickable icon={DX_ICO_[r.loai] || 'gauge'} onClick={() => onOpen(r.ma)}
            title={<><b>{r.ma}</b> · {DX_TEN_[r.loai] || 'Đề xuất'} · {r.supplier || '—'}
              <button type="button" className="qsa-btn ghost xs" onClick={e => { e.stopPropagation(); onOpen(r.ma) }} aria-label={`Xem chi tiết đề xuất ${r.ma}`}><QsIcon name="eye" size={12} /> Xem chi tiết</button></>}
            meta={<>Người gửi <b>{r.requester || '—'}</b>{r.phongBan ? (' · ' + r.phongBan) : ''} · Dự án {r.project || '—'}{anTong_(r) ? null : <> · {tien}</>}</>}
            badgeCls={scls} badgeText={r.status || ''}
            actions={scls === 'pending' ? <>
              <button type="button" className="qsa-btn blue xs" onClick={e => { e.stopPropagation(); onResolve(r.ma, true) }}>Duyệt</button>
              <button type="button" className="qsa-btn ghost xs danger" onClick={e => { e.stopPropagation(); onResolve(r.ma, false) }}>Từ chối</button>
            </> : null}
            time={fmtDateTime_(r.at)} />
        )
      }) : <div className="qsa-empty">Chưa có đề xuất nào.</div>}
    </Card>
  )
}

/* ---- Duyệt SP / NCC lên kho Dezon (Cài đặt > Yêu cầu). data = {items, duyet} | {err}; duyet = người xem được duyệt ở công ty này
   (công ty không phải công ty chính: chỉ Dezon Pro), không thì chỉ xem trạng thái ---- */
const rvAnh = a => (a ? mediaUrl(String(a).split('\n')[0].trim()) : '')

function SpRevCard({ data, byU, onApprove, onReject, onRetry }) {
  const [sel, setSel] = useState(() => new Set())
  const [busy, setBusy] = useState(false)
  const items = rvItems(data).filter(byU)
  const can = !!(data && data.duyet)
  const open = can ? items.filter(r => r.trangThai !== 'daDuyet') : []
  const picked = open.filter(r => sel.has(String(r.id)))
  const pickedCho = picked.filter(r => r.trangThai === 'cho')
  const allOn = open.length > 0 && picked.length === open.length
  const toggle = k => setSel(s => { const n = new Set(s); if (n.has(k)) n.delete(k); else n.add(k); return n })
  async function run(fn, arg) {
    if (busy) return
    setBusy(true)
    try { await fn(arg); setSel(new Set()) } finally { setBusy(false) }
  }
  return (
    <Card title="Sản phẩm chờ duyệt" icon="tag" card="sprv" badge={items.filter(r => r.trangThai === 'cho').length} bodyCls="qsa-rq-body"
      hint={can ? 'duyệt xong đưa vào kho Dezon' : 'chỉ Dezon Pro duyệt · bạn xem được trạng thái'}>
      <RvBody data={data} onRetry={onRetry} empty="Chưa có sản phẩm nào chờ duyệt.">
        {open.length ? (
          <div className="qsa-rv-bar">
            <label className="qsa-rv-all">
              <input type="checkbox" className="qsa-rv-chk" checked={allOn} onChange={() => setSel(allOn ? new Set() : new Set(open.map(r => String(r.id))))} />
              Chọn tất cả ({open.length})
            </label>
            <button type="button" className="qsa-btn blue xs" disabled={!picked.length || busy} onClick={() => run(onApprove, picked.map(r => r.id))}>
              Duyệt đã chọn{picked.length ? ' (' + picked.length + ')' : ''}</button>
            <button type="button" className="qsa-btn ghost xs danger" disabled={!pickedCho.length || busy} onClick={() => run(onReject, pickedCho)}>
              Từ chối đã chọn{pickedCho.length ? ' (' + pickedCho.length + ')' : ''}</button>
          </div>
        ) : null}
        {items.map(r => {
          const k = String(r.id), st = rvSt(r), act = can && r.trangThai !== 'daDuyet'
          return (
            <RqItem key={k} cls={st[0]}
              lead={<>{act ? <input type="checkbox" className="qsa-rv-chk" checked={sel.has(k)} onChange={() => toggle(k)} aria-label={'Chọn sản phẩm ' + (r.ten || r.ma || '')} /> : null}
                <ProductThumb product={r} size={34} src={rvAnh(r.anh)} /></>}
              title={<><b>{r.ten || r.ma || '—'}</b>{r.ma && r.ten ? <span className="qsa-muted"> · {r.ma}</span> : null}</>}
              meta={<>{r.thuongHieu ? <span className="it">{r.thuongHieu}</span> : null}{r.hangMuc ? <span className="it">{r.hangMuc}</span> : null}
                {r.ncc ? <span>NCC {r.ncc}</span> : null}<span>Người tạo <b>{r.nguoiTao || '—'}</b></span><RvBy r={r} /></>}
              badgeCls={st[0]} badgeText={st[1]}
              actions={act ? <>
                <button type="button" className="qsa-btn blue xs" disabled={busy} onClick={() => run(onApprove, [r.id])}>Duyệt</button>
                {r.trangThai === 'cho' ? <button type="button" className="qsa-btn ghost xs danger" disabled={busy} onClick={() => run(onReject, [r])}>Từ chối</button> : null}
              </> : null}
              time={fmtDateTime_(r.ngayTao)} />
          )
        })}
      </RvBody>
    </Card>
  )
}

function NccRevCard({ data, byU, onResolve, onRetry }) {
  const [busy, setBusy] = useState('')
  const items = rvItems(data).filter(byU)
  const can = !!(data && data.duyet)
  async function run(ten, approve) {
    if (busy) return
    setBusy(ten)
    try { await onResolve(ten, approve) } finally { setBusy('') }
  }
  return (
    <Card title="Nhà cung cấp chờ duyệt" icon="building" card="nccrv" badge={items.filter(r => r.trangThai === 'cho').length} bodyCls="qsa-rq-body"
      hint={can ? 'duyệt xong đưa vào kho Dezon' : 'chỉ Dezon Pro duyệt · bạn xem được trạng thái'}>
      <RvBody data={data} onRetry={onRetry} empty="Chưa có nhà cung cấp nào chờ duyệt.">
        {items.map(r => {
          const st = rvSt(r), act = can && r.trangThai !== 'daDuyet'
          return (
            <RqItem key={r.ten} cls={st[0]} icon="building"
              title={<b>{r.ten || '—'}</b>}
              meta={<><span>Người gửi <b>{r.nguoiGui || '—'}</b></span><RvBy r={r} /></>}
              badgeCls={st[0]} badgeText={st[1]}
              actions={act ? <>
                <button type="button" className="qsa-btn blue xs" disabled={!!busy} onClick={() => run(r.ten, true)}>Duyệt</button>
                {r.trangThai === 'cho' ? <button type="button" className="qsa-btn ghost xs danger" disabled={!!busy} onClick={() => run(r.ten, false)}>Từ chối</button> : null}
              </> : null}
              time={fmtDateTime_(r.ngayGui)} />
          )
        })}
      </RvBody>
    </Card>
  )
}

function LogCard({ logs }) {
  return (
    <Card title="Nhật ký hoạt động" icon="list">
      <div className="qsa-tblwrap">
        <table className="qsa-tbl">
          <thead><tr><th style={{ width: 170 }}>Thời gian</th><th>Người dùng</th><th>Hành động</th><th>Chi tiết</th></tr></thead>
          <tbody>
            {logs.length ? logs.map((l, i) => (
              <tr key={l.id != null ? l.id : i}>
                <td className="qsa-muted">{fmtDateTime_(l.at)}</td><td><b>{l.username || ''}</b></td>
                <td>{admActionLabel_(l.action)}</td><td className="qsa-muted">{l.detail || ''}</td>
              </tr>
            )) : <tr><td colSpan={4} className="qsa-muted">Chưa có</td></tr>}
          </tbody>
        </table>
      </div>
    </Card>
  )
}
