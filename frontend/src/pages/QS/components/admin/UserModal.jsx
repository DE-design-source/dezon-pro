import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import * as hrApi from '../../../ChamCong/api'
import { isAbort } from '../../api/http'
import { GRANT_TABS, useQsStore } from '../../state/store'
import { companyBase } from '../../../../services/companyPath'
import { loadAccessCatalog } from '../../../../services/accessService'
import { qsToast } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from './AdmDlg'
import AccessMatrix from './AccessMatrix'
import DeptRolePick from './DeptRolePick'
import LeadScope from './LeadScope'
import OwnerScope, { OWNER_ITEMS, cleanOwnerRules, ownerRulesKey } from './OwnerScope'
import BrandScope from './BrandScope'
import ProductScopeBox, { psSave } from './ProductScopeBox'
import { listRoles, roleLinkOf, roleOfUser } from './rolesApi'
import { bsKey, bsCap, bsInit, bsPayload } from '../../lib/brandScope'
import { PLATFORM_MA, roleFits } from '../congty/platformUtil'
import * as kdApi from '../../../KinhDoanh/api'
import { expandGrants, clipSet, clipOwn, sameSet, toGrants, legacyKeys, legacyStaffSet, setHas, countModules } from './accessUtil'
import './admin.css'
import '../congty/congty.css'

const EMAIL_RE = /^[^\s@]+@[^\s@]+$/   // như máy chủ (users.reEmail, M14.1)
const EMAIL_NOLOGIN_RE = /[*%\\]/     // đăng nhập chặn email có * % \ (auth reWildcard): lưu được nhưng không đăng nhập bằng nó
const normEmail = v => String(v || '').trim().toLowerCase()
const GRANT_KEYS = GRANT_TABS.map(t => t[0])
// Khoá quyền con do các khối riêng bên dưới quản lý (không giữ nguyên lúc lưu mà dựng lại từ lv / daDuyet)
const SUB_KEYS = ['sp_edit', 'sp_duyet', 'da_duyet']
// Luật theo người tạo từ GET /users/:id/owner-access -> dạng khối OwnerScope đang sửa
const ownerRulesOf = r => (r && Array.isArray(r.rules) ? r.rules : []).map(x => ({ ownerId: x.ownerId, ownerName: x.ownerName || '', fullName: x.fullName || '', denied: x.denied || {} }))
/* Tên đăng nhập đuôi mã công ty (2026-12-10): tài khoản không phải super có tên "<phần đầu>.<mã công ty>" (vd dung.decox), máy chủ tự nối đuôi
   nếu thiếu. Ô nhập giữ nguyên chữ đang gõ (bỏ đuôi từng phím thì gõ "nam.decox.hn" bị cắt ở ".decox"); đuôi trùng bỏ khi rời ô
   và khi tính tên gửi đi (unFull): dán cả "dung.decox" không thành "dung.decox.decox", không phân biệt hoa thường */
const unHead = (v, ma) => {
  let s = String(v || '')
  const suf = ma ? '.' + String(ma).toLowerCase() : ''
  while (suf && s.trim().toLowerCase().endsWith(suf)) s = s.trim().slice(0, -suf.length)
  return s
}
const unFull = (v, ma) => {
  const h = unHead(v, ma).trim()
  return h && ma ? h + '.' + ma : h
}

/* Hộp Thêm / Sửa tài khoản (port admUserModal / admModalRole / admSubSync_ / admPermAll / admModalSave, PUB/admin.js:162-272).
   Props: user (null = tạo mới), isSuper, companies (S._admCt), defaultCt (công ty đang làm việc), onClose(), onSaved(msg),
   rights ({duyet, giaoDuyet} của tài khoản đang đăng nhập, M14.6), approved (tài khoản admin đang sửa đã được giao duyệt SP).
   Như #admModal gốc: chỉ đóng bằng ✕ / Huỷ / bấm nền, không đóng bằng Esc để khỏi mất phần đã gõ. */
/* superMode (mục Tài khoản siêu quản trị viên, MarkUp 2026-11-12 17:55): tạo / sửa tài khoản vai trò super - tài khoản can thiệp
   hệ thống, không phải nhân viên cũng không phải admin công ty: không có lựa chọn vai trò, không có khối quyền.
   dev = tạo tài khoản Dev (Super có cờ dev, bảng phân cấp 2026-12-15): như Super nhưng không đụng được tài khoản Super Admin.
   viewer.mod = Mod đang làm việc ở công ty được giao: tạo được Nhân viên và Admin như Super (máy chủ kiểm phạm vi công ty).
   Cấp tài khoản công ty chỉ còn Admin (role 'admin') và Nhân viên; 'subadmin' cũ chỉ hiện khi sửa tài khoản đang ở cấp đó. */
/* Vai trò Admin (subadmin, M14.7): quyền dữ liệu như nhân viên (ma trận / khoá cũ), thêm quản lý tài khoản nhân viên.
   isSubAdmin = người đang đăng nhập là Admin: chỉ tạo / sửa nhân viên, trong phạm vi quyền của mình (ma trận, SP, dự án),
   không đặt "Theo mặc định cũ", không tự đổi vai trò / quyền. viewer = tài khoản đang đăng nhập (me: id, perms)
   users = danh sách tài khoản đã tải ở trang Quản trị (chọn người tạo ở khối Quyền theo người tạo)
   scopeCt (tuỳ chọn) = công ty của hộp sửa công ty đang mở hộp này: mọi request chạy trong công ty đó (x-view-company), tạo mới
   mặc định vào công ty đó; bỏ trống = theo phiên */
export default function UserModal({ user, isSuper, isSubAdmin = false, viewer = null, companies, defaultCt, onClose, onSaved, superMode = false, dev = false, rights = null, approved = false, users = [], scopeCt }) {
  const isEdit = !!user
  const u = user || { role: 'staff', perms: [] }
  const perms0 = u.perms || []
  const isSelf = isEdit && !!viewer && String(u.id) === String(viewer.id)
  const vPerms = (viewer && viewer.perms) || []
  // Admin chỉ được sửa sản phẩm (chờ duyệt): không cấp được mức "Không giới hạn" (= sửa + duyệt) cho nhân viên (máy chủ cũng chặn)
  const lvCap = isSubAdmin && vPerms.indexOf('sp_duyet') < 0 && vPerms.indexOf('sp_edit') >= 0
  // Admin chưa có quyền duyệt sửa thông tin dự án thì không cấp mới được quyền này
  const daLock = isSubAdmin && vPerms.indexOf('da_duyet') < 0 && perms0.indexOf('da_duyet') < 0
  const [username, setUsername] = useState(u.username || '')
  const [hoTen, setHoTen] = useState(u.hoTen || '')
  const [phongBan, setPhongBan] = useState(u.phongBan || '')
  const [email, setEmail] = useState(u.email || '')
  const [pw, setPw] = useState('')
  const sessCt = useQsStore(s => s.congTy)
  const viewAs = useQsStore(s => s.viewAs)
  /* Tài khoản chưa thuộc công ty (congTyId rỗng, chỉ super thấy): không đăng nhập được cho tới khi được xếp vào công ty.
     Sửa tài khoản này không tự chọn sẵn công ty nào (lưu mà không chọn = vẫn chưa thuộc công ty, không gửi congTyId) */
  const unassigned = isEdit && u.role !== 'super' && !u.congTyId
  // mặc định = công ty của hộp sửa công ty (scopeCt), không có thì công ty đang làm việc (super đang "xem như" -> công ty đang xem); super chỉ đổi khi muốn tạo cho công ty khác
  const mac = unassigned ? '' : (u.congTyId || scopeCt || (isSuper && viewAs) || defaultCt || '')
  const [ct, setCt] = useState(mac)
  // Công ty cho từng request: tạo mới theo công ty đang chọn trong form (khách, phạm vi SP của tài khoản chỉ đọc / ghi được trong công ty của nó)
  const reqCt = scopeCt ? (!isEdit && ct) || scopeCt : undefined
  const role0 = superMode || u.role === 'super' ? 'super' : (u.role === 'admin' || u.role === 'subadmin' ? u.role : 'staff')
  const [role, setRole] = useState(role0)
  /* Mã công ty làm đuôi tên đăng nhập: super lấy theo công ty chọn trong form; admin / Admin theo công ty của phiên
     (thiếu thì theo tiền tố công ty trên đường dẫn). Tạo tài khoản super: đuôi cấp hệ thống .dezonpro */
  const maOf = id => { const c = (companies || []).filter(x => String(x.id) === String(id))[0]; return (c && c.ma) || '' }
  const unMa = role === 'super' ? (superMode && !isEdit ? PLATFORM_MA : '') : isSuper ? maOf(ct) : ((sessCt && sessCt.ma) || companyBase().slice(1))
  const unFullNow = unFull(username, unMa)
  // Super chuyển tài khoản sang công ty khác: máy chủ đổi đuôi ".<mã cũ>" thành ".<mã mới>"; tên không theo quy tắc thì giữ nguyên
  const maOld = isEdit && isSuper && u.role !== 'super' ? maOf(u.congTyId) : ''
  const unMoved = maOld && unMa && maOld !== unMa && String(u.username || '').toLowerCase().endsWith('.' + maOld.toLowerCase())
    ? String(u.username).slice(0, -maOld.length) + unMa : ''
  const unShow = isEdit ? (unMoved || username) : unFullNow
  // Admin (subadmin) có quyền dữ liệu như nhân viên: cùng khối Phân quyền, khoá cũ, quyền con SP / dự án
  const staffLike = role === 'staff' || role === 'subadmin'
  // Khoá trang / tab kiểu cũ đã lưu: giữ nguyên khi tài khoản còn "Theo mặc định cũ" (chưa đặt ma trận phân quyền)
  const [perms] = useState(() => GRANT_KEYS.filter(k => perms0.indexOf(k) >= 0))
  // Khoá đã lưu mà giao diện này không biết (bản mới hơn / cũ hơn thêm vào): giữ nguyên khi lưu, không âm thầm xoá
  const [extra] = useState(() => perms0.filter((k, i) => k && GRANT_KEYS.indexOf(k) < 0 && SUB_KEYS.indexOf(k) < 0 && perms0.indexOf(k) === i))
  // Quyền trong tab Danh sách SP: CHỌN MỘT — chỉ sửa, hoặc sửa và duyệt
  const [lv, setLv] = useState(perms0.indexOf('sp_duyet') >= 0 ? 'sp_duyet' : (perms0.indexOf('sp_edit') >= 0 || lvCap ? 'sp_edit' : ''))
  // Duyệt yêu cầu sửa thông tin dự án (migration 0037, trang chi tiết dự án): quyền riêng, không gắn với tab nào
  const [daDuyet, setDaDuyet] = useState(perms0.indexOf('da_duyet') >= 0)
  // Duyệt sản phẩm theo phân cấp (M14.6): chỉ super hoặc admin được giao duyệt mới cấp được 'sp_duyet' cho nhân viên;
  // nhân viên đã có sẵn 'sp_duyet' thì vẫn chọn được để giữ / bỏ. apr = super giao quyền duyệt cho tài khoản admin
  // Admin (subadmin) không bao giờ cấp được 'sp_duyet' (máy chủ: spDuyetGate)
  const canGrantDuyet = isSuper || (!isSubAdmin && !!(rights && rights.giaoDuyet))
  const hadDuyet = perms0.indexOf('sp_duyet') >= 0
  const [apr, setApr] = useState(!!approved)
  const [busy, setBusy] = useState(false)
  // Bố cục từng bước như hộp Tạo công ty (CongTyForm): tab = bước đang mở, tried = bước đã bấm Tiếp tục (hiện ô đỏ)
  const [tab, setTab] = useState('info')
  const [tried, setTried] = useState({})
  // Hồ sơ nhân sự (HR) gắn với tài khoản: nhân viên phải được gắn mới dùng được tab Nhân sự. Chỉ khi sửa tài khoản của công ty
  // đang làm việc (danh sách hồ sơ lấy theo công ty đó); công ty chưa có HR / không đọc được -> ẩn
  const [hrEmps, setHrEmps] = useState(null)
  const [hrEmp, setHrEmp] = useState('')
  const hrOld = useRef(null)
  /* Phân quyền 3 cấp (N21). Không áp cho tài khoản super; admin công ty không tự phân quyền cho mình.
     pq.raw0 = tập quyền đã lưu (null = chưa đặt); pq.mine = quyền được cấp cho người khác của người đang đăng nhập (không phải super);
     accBy = tập quyền đang sửa theo vai trò (đổi vai trò Nhân viên <-> Admin <-> Quản trị không trộn lẫn); ctCeil = trần quyền công ty (super).
     Admin (subadmin) đang đăng nhập: chỉ phân quyền nhân viên khác, không tự phân quyền cho mình */
  // Mod hạ Admin xuống Nhân viên: vẫn có bước Phân quyền như Super
  const pqOn = !superMode && u.role !== 'super' && (isSuper || !!(viewer && viewer.mod) || u.role !== 'admin') && !(isSubAdmin && (isSelf || u.role !== 'staff'))
  const [pq, setPq] = useState({ phase: 'loading', cat: null, raw0: null, mine: null, err: '', link: null })
  const [accBy, setAccBy] = useState({ staff: isEdit ? null : {}, subadmin: isEdit ? null : {}, admin: null })
  const [ctCeil, setCtCeil] = useState({ ct: '', set: null, err: '' })
  const [pqSeq, setPqSeq] = useState(0)
  /* Vai trò tự tạo: tài khoản gắn vai trò thì quyền = trần công ty ∩ quyền của vai trò, sửa ở Quản lý công ty; PUT /users/:id/access
     và đổi cấp (trừ super) bị từ chối (409). Có gắn hay không đọc từ GET /users/:id/access (roleId, roleName) cho MỌI người gọi.
     Super đọc thêm danh sách vai trò để biết cấp gốc (baseRole); lỗi / chưa tải xong thì coi cấp gốc = cấp đang lưu của tài khoản */
  const rlOn = pqOn && isSuper && isEdit
  const [rl, setRl] = useState(null)
  useEffect(() => {
    if (!rlOn) return undefined
    const ac = new AbortController()
    listRoles(ac.signal).then(roles => setRl(roleOfUser(roles, u.id)), () => {})
    return () => ac.abort()
  }, [])   // eslint-disable-line react-hooks/exhaustive-deps
  const link = pq.link
  const linkBase = (link && rl && String(rl.id) === link.id && rl.baseRole) || role0
  // super đổi cấp khác cấp gốc của vai trò: lưu xong máy chủ bỏ vai trò -> hiện lại ma trận, lưu quyền riêng như thường
  const linkDrop = !!link && isSuper && role !== linkBase
  /* Nhóm quyền phòng ban (vai trò tự tạo cấp Nhân viên do Dezon Pro đặt): quản trị công ty xếp nhân viên của mình vào. dept = lựa chọn đang sửa
     ({v: {id, name} | null}), null = chưa đụng tới -> theo nhóm đang gắn; lưu ở setDept */
  const deptOn = pqOn && !isSuper && !isSubAdmin && role === 'staff' && (!isEdit || u.role === 'staff')
  const [dept, setDeptSel] = useState(null)
  const linkedRole = deptOn && dept ? dept.v : link && !linkDrop ? link : null
  const deptChanged = deptOn && !!dept && ((dept.v && dept.v.id) || '') !== ((link && link.id) || '')
  useEffect(() => {
    if (!pqOn) return undefined
    const ac = new AbortController()
    setPq(s => ({ ...s, phase: 'loading', err: '' }))
    Promise.all([loadAccessCatalog(), isEdit ? api.getUserAccess(u.id, ac.signal, reqCt) : null, isSuper ? null : api.getMyAccess(ac.signal, reqCt)]).then(([cat, r, me]) => {
      const raw0 = r && r.grants ? expandGrants(r.grants, cat) : null
      const mine = me ? expandGrants(me.grantable, cat) : null
      const lk = roleLinkOf(r)
      setPq({ phase: 'ready', cat, raw0, mine, err: '', link: lk })
      // không phải super: cấp của tài khoản theo vai trò bị khoá (máy chủ 409) -> trả về cấp đang lưu nếu lỡ đổi lúc đang tải
      if (lk && !isSuper) setRole(role0)
      // Admin (subadmin) không đặt được "Theo mặc định cũ": nhân viên chưa có ma trận -> bắt đầu từ quyền kiểu cũ trong phạm vi của mình
      const start = raw0 == null && isSubAdmin ? clipOwn(legacyStaffSet(perms0, cat), mine, cat) : raw0
      // Nhân viên <-> Admin cùng kiểu quyền (như nhân viên): đổi qua lại giữa hai vai trò này giữ tập quyền đã lưu
      const sl = u.role === 'staff' || u.role === 'subadmin'
      if (isEdit) setAccBy({ staff: sl ? start : null, subadmin: sl ? raw0 : null, admin: u.role === 'admin' ? raw0 : null })
    }, e => { if (!isAbort(e)) setPq(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => ac.abort()
  }, [pqSeq])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!pqOn || !isSuper || !ct) return undefined
    const ac = new AbortController()
    setCtCeil({ ct, set: null, err: '' })
    Promise.all([loadAccessCatalog(), api.getCompanyAccess(ct, ac.signal, reqCt)]).then(([cat, r]) => setCtCeil({ ct, set: expandGrants(r && r.effective, cat), err: '' }),
      e => { if (!isAbort(e)) setCtCeil({ ct, set: null, err: e.message }) })
    return () => ac.abort()
  }, [ct, pqSeq])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    // Admin (subadmin) không gắn hồ sơ HR (việc của quản trị công ty) -> không tải, ẩn ô chọn
    if (isSubAdmin || !isEdit || unassigned || String(u.congTyId || '') !== String(scopeCt || defaultCt || '')) return
    hrApi.load(reqCt).then(st => {
      const list = (st.employees || []).filter(e => e.status !== 'left' || e.userId === u.id)
      const mine = list.find(e => e.userId === u.id)
      hrOld.current = mine ? mine.id : null
      setHrEmp(mine ? String(mine.id) : '')
      setHrEmps(list)
    }, () => {})
  }, [])

  /* Khách hàng được thấy trong Kinh doanh (N25): chỉ cho nhân viên / Admin (subadmin), tải khi mở bước Phân quyền.
     ls.r0 / ls.ids0 = phạm vi đã lưu; lsRes / lsSel = đang sửa (lsSel: Set id dạng chuỗi) */
  const [ls, setLs] = useState({ phase: 'idle', leads: [], err: '', r0: false, ids0: [], updatedAt: '', updatedBy: '' })
  const [lsRes, setLsRes] = useState(false)
  const [lsSel, setLsSel] = useState(() => new Set())
  // tài khoản chưa thuộc công ty: máy chủ không có phạm vi khách / sản phẩm / thương hiệu (404) -> xếp vào công ty, lưu rồi mở lại để đặt
  const lsOn = pqOn && !unassigned && (role === 'staff' || role === 'subadmin')
  /* lsTry: tăng khi bấm Thử lại. Không đưa ls.phase vào deps: effect tự đặt phase 'loading' -> chạy lại -> hàm dọn
     của lần đầu bỏ kết quả mà lần chạy lại thấy phase không còn 'idle' nên không tải -> đứng mãi ở "Đang tải…" */
  const [lsTry, setLsTry] = useState(0)
  const lsWant = lsOn && tab === 'pq'
  const lsLoaded = useRef(-1)
  useEffect(() => {
    if (!lsWant || lsLoaded.current === lsTry) return undefined
    lsLoaded.current = lsTry
    let live = true, done = false
    setLs(s => ({ ...s, phase: 'loading', err: '' }))
    Promise.all([kdApi.listLeads(reqCt), isEdit ? kdApi.getLeadScope(u.id, undefined, false, reqCt) : null]).then(([leads, r]) => {
      done = true
      if (!live) return
      const r0 = !!(r && r.restricted)
      const ids0 = r0 ? (r.leadIds || []).map(String) : []
      setLs({ phase: 'ready', leads, err: '', r0, ids0, updatedAt: (r && r.updatedAt) || '', updatedBy: (r && r.updatedBy) || '' })
      setLsRes(r0)
      setLsSel(new Set(ids0))
    }, e => {
      done = true
      if (!live) return
      qsToast('Lỗi tải khách hàng: ' + e.message)
      setLs(s => ({ ...s, phase: 'error', err: e.message }))
    })
    // rời bước khi CHƯA tải xong: bỏ kết quả, lần sau mở bước thì tải lại (đã xong thì giữ, không mất phần đang tích)
    return () => { live = false; if (!done && lsLoaded.current === lsTry) lsLoaded.current = -1 }
  }, [lsWant, lsTry])   // eslint-disable-line react-hooks/exhaustive-deps
  // Chỉ gửi id khách có trong danh sách người sửa thấy được; không đổi so với bản đã lưu thì không ghi lại
  const lsIds = () => {
    const vis = new Set(ls.leads.map(l => String(l.id)))
    return [...lsSel].filter(id => vis.has(id))
  }
  const lsChanged = () => {
    if (ls.phase !== 'ready') return false
    if (lsRes !== ls.r0) return true
    if (!lsRes) return false
    const vis = new Set(ls.leads.map(l => String(l.id)))
    const a = lsIds(), b = ls.ids0.filter(id => vis.has(id))
    return a.length !== b.length || a.some(id => b.indexOf(id) < 0)
  }

  /* Quyền theo người tạo: bỏ Xem / Sửa từng mục trên sản phẩm, công tác do tài khoản khác cùng công ty tạo. Cùng điều kiện và cách tải
     như khối khách hàng (tải khi mở bước Phân quyền, osTry tăng khi bấm Thử lại). os.key0 = dạng chuẩn của luật đã lưu để biết có đổi */
  const [os, setOs] = useState({ phase: 'idle', err: '', items: [], cat: null, key0: '[]' })
  const [osRules, setOsRules] = useState([])
  // Máy chủ chỉ áp luật cho nhân viên và Admin (subadmin): quản trị công ty, super không có khối này, đổi sang hai vai trò đó thì không gửi
  const osOn = lsOn
  const [osTry, setOsTry] = useState(0)
  const osWant = osOn && tab === 'pq'
  const osLoaded = useRef(-1)
  useEffect(() => {
    if (!osWant || osLoaded.current === osTry) return undefined
    osLoaded.current = osTry
    const ac = new AbortController()
    let done = false
    setOs(s => ({ ...s, phase: 'loading', err: '' }))
    Promise.all([loadAccessCatalog(), isEdit ? api.getUserOwnerAccess(u.id, ac.signal, reqCt) : null]).then(([cat, r]) => {
      done = true
      if (ac.signal.aborted) return
      const rules = ownerRulesOf(r)
      setOs({ phase: 'ready', err: '', items: r && Array.isArray(r.items) && r.items.length ? r.items : OWNER_ITEMS, cat, key0: ownerRulesKey(rules) })
      setOsRules(rules)
    }, e => {
      done = true
      if (ac.signal.aborted || isAbort(e)) return
      setOs(s => ({ ...s, phase: 'error', err: e.message }))
    })
    // rời bước khi CHƯA tải xong: huỷ, lần sau mở bước thì tải lại (đã xong thì giữ phần đang sửa)
    return () => { if (!done) { ac.abort(); if (osLoaded.current === osTry) osLoaded.current = -1 } }
  }, [osWant, osTry])   // eslint-disable-line react-hooks/exhaustive-deps
  // Người tạo chọn được: cùng công ty với tài khoản đang sửa, không phải super, không phải chính tài khoản này
  // Phòng ban đã dùng ở các tài khoản cùng công ty: gợi ý để chọn; gõ tên mới thì lần sau có trong danh sách
  const pbSugg = [...new Set((users || []).filter(x => x && x.phongBan && (!ct || String(x.congTyId || '') === String(ct)))
    .map(x => String(x.phongBan).trim()).filter(Boolean))].sort((a, b) => a.localeCompare(b, 'vi'))
  const osOwners = (users || []).filter(x => x && x.role !== 'super' && (!isEdit || String(x.id) !== String(u.id))
    && (!isSuper || String(x.congTyId || '') === String(ct || '')))

  /* Thương hiệu được xem (3 mức Ẩn / Thấy, không giá / Thấy, có giá): cùng điều kiện, cách tải như khối Quyền theo người tạo.
     bs.key0 = dạng chuẩn của mức ban đầu (không đổi thì không gửi). Tạo mới: danh sách thương hiệu lấy qua tài khoản đang đăng nhập
     (đích chưa có); super tạo mới không có công ty để đọc -> chỉ chọn được mức mặc định. Admin phụ: cap = mức của chính mình;
     tạo mới bắt đầu từ mức đó (máy chủ tự cho tài khoản mới kế thừa nên không đổi thì không gửi) */
  const [bs, setBs] = useState({ phase: 'idle', err: '', options: [], cap: null, noOpts: false, def0: 'view', map0: {}, key0: bsKey('view', {}) })
  const [bsDef, setBsDef] = useState('view')
  const psSt = useRef({})   // phạm vi danh sách sản phẩm (N60), lưu cùng thương hiệu được xem
  const [bsMap, setBsMap] = useState({})
  const bsOn = lsOn
  const [bsTry, setBsTry] = useState(0)
  const bsWant = bsOn && tab === 'pq'
  const bsLoaded = useRef(-1)
  useEffect(() => {
    if (!bsWant || bsLoaded.current === bsTry) return undefined
    bsLoaded.current = bsTry
    const ac = new AbortController()
    let done = false
    setBs(s => ({ ...s, phase: 'loading', err: '' }))
    const vid = viewer && viewer.id != null ? viewer.id : null
    const mineP = isSubAdmin && vid != null ? api.getUserBrandAccess(vid, ac.signal, reqCt) : Promise.resolve(null)
    const tgtP = isEdit ? api.getUserBrandAccess(u.id, ac.signal, reqCt) : Promise.resolve(null)
    Promise.all([tgtP, mineP, !isEdit && !isSuper && !isSubAdmin && vid != null ? api.getUserBrandAccess(vid, ac.signal, reqCt) : null]).then(([r, mine, self]) => {
      done = true
      if (ac.signal.aborted) return
      // Admin phụ có mặc định "Thấy, có giá" và không thương hiệu nào thấp hơn: không giới hạn
      const cap0 = bsCap(mine)
      const cap = cap0 && (cap0.def !== 'price' || Object.keys(cap0.map).some(k => cap0.map[k].level !== 'price')) ? cap0 : null
      const src = r || mine || self
      const options = src && Array.isArray(src.options) ? src.options.map(String) : []
      // đích đang là quản trị công ty / super mà hạ xuống nhân viên / Admin phụ: bắt đầu từ mặc định "Thấy, không giá", luôn gửi (bsInit)
      const { def0, map0, key0 } = bsInit(isEdit, u.role, r, cap0)
      setBs({ phase: 'ready', err: '', options, cap, noOpts: !src, def0, map0, key0 })
      setBsDef(def0)
      setBsMap(map0)
    }, e => {
      done = true
      if (ac.signal.aborted || isAbort(e)) return
      setBs(s => ({ ...s, phase: 'error', err: e.message }))
    })
    return () => { if (!done) { ac.abort(); if (bsLoaded.current === bsTry) bsLoaded.current = -1 } }
  }, [bsWant, bsTry])   // eslint-disable-line react-hooks/exhaustive-deps

  // Trần ma trận: super -> trần công ty của tài khoản; admin / Admin (subadmin) -> quyền của chính mình (máy chủ chặn cấp vượt)
  const ceiling = isSuper ? (ctCeil.ct === ct ? ctCeil.set : null) : pq.mine
  const pqReady = pqOn && pq.phase === 'ready' && !!ceiling
  const accRole = role === 'admin' ? 'admin' : role === 'subadmin' ? 'subadmin' : 'staff'
  const acc = accBy[accRole]
  const setAcc = v => setAccBy(s => ({ ...s, [accRole]: v }))
  // Chỉ để hiển thị / suy khoá cũ (có cả mục bị trần ẩn); lưu thì dùng clipOwn
  const accEff = pqReady && acc != null ? clipSet(acc, ceiling, pq.cat) : null
  // Ma trận có đổi so với bản đã lưu (đổi vai trò cũng tính là đổi). Không đổi thì không ghi lại - quyền vượt phạm vi người sửa
  // (do cấp trên đặt) không bị cắt khi chỉ sửa họ tên / email
  const accChanged = pqReady && !(isEdit && role === u.role && (acc == null ? pq.raw0 == null : pq.raw0 != null && sameSet(acc, pq.raw0, pq.cat)))
  const staffFallback = pqReady ? clipSet(legacyStaffSet(perms0, pq.cat), ceiling, pq.cat) : null
  // Tab Danh sách SP được xem: theo ma trận nếu đã tuỳ chỉnh, không thì theo khoá cũ
  const spOn = staffLike && accEff ? setHas(accEff, 'qs', 'sanpham', 'view') : perms.indexOf('sanpham') >= 0
  // Sửa: email không đổi (bỏ qua hoa thường / khoảng trắng) thì không kiểm, không gửi - email cũ sai dạng vẫn sửa được trường khác
  const emailChanged = !isEdit || normEmail(email) !== normEmail(u.email)
  const ctMoved = isEdit && isSuper && String(ct || '') !== String(u.congTyId || '')
  // super chuyển tài khoản theo vai trò sang công ty khác loại với vai trò: báo trước (máy chủ từ chối khi lưu)
  const ctTo = ctMoved && ct ? (companies || []).filter(c => String(c.id) === String(ct))[0] : null
  const roleNoFit = !!(ctTo && link && !linkDrop && rl && String(rl.id) === link.id && !roleFits(rl, ctTo.phanLoai))
  const emailBad = emailChanged && normEmail(email) !== '' && !EMAIL_RE.test(normEmail(email))
  const emailOldBad = !emailChanged && normEmail(email) !== '' && !EMAIL_RE.test(normEmail(email))
  const emailNoLogin = !emailBad && !emailOldBad && EMAIL_NOLOGIN_RE.test(normEmail(email))

  function save() {
    // quyền = các tab được tích + mức quyền trong tab Danh sách SP (radio, có thể bỏ trống)
    let ps = []
    if (staffLike) {
      // Đã tuỳ chỉnh ma trận: vẫn ghi khoá cũ (trang / tab được xem) để các cổng cũ (canPage / canTab, máy chủ) chạy đúng
      ps = (accEff && accChanged ? legacyKeys(accEff) : perms).concat(extra)
      // Admin chỉ được sửa SP: nhân viên luôn mang 'sp_edit' (không có khoá nào = sửa + duyệt, máy chủ chặn)
      if (lvCap && lv !== 'sp_duyet') ps.push('sp_edit')
      // khối SP đang tắt (chưa cấp tab Danh sách SP): giữ nguyên mức đã lưu, không âm thầm bỏ (mất 'sp_edit' = "Không giới hạn")
      else if (lv && (spOn || perms0.indexOf(lv) >= 0)) ps.push(lv)
      if (daDuyet) ps.push('da_duyet')
    }
    // Email đăng nhập (M14.1): trim + chữ thường, rỗng = không có / xoá; máy chủ kiểm trùng trong công ty khi sửa
    const em = normEmail(email)
    if (emailBad) { qsToast('Email không hợp lệ'); return }
    // máy chủ chưa kiểm loại công ty khi sửa tài khoản đổi công ty (PATCH /users/:id): chặn ở đây, không để tài khoản theo vai trò sai loại
    if (roleNoFit) { qsToast('Vai trò "' + link.name + '" không dùng cho loại công ty này'); return }
    setBusy(true)
    // super giao / thu quyền duyệt SP cho tài khoản admin sau khi lưu xong; lỗi bước này không huỷ phần đã lưu
    const setApproval = (id, msg) => {
      const want = isSuper && role === 'admin' && apr
      if (!isSuper || role !== 'admin' || id == null || want === !!(isEdit && approved)) return Promise.resolve(msg)
      return api.setProductApproval(id, want, undefined, reqCt).then(() => msg, e => msg + ' — lỗi giao quyền duyệt sản phẩm: ' + e.message)
    }
    // Nhóm quyền phòng ban: máy chủ xoá quyền riêng khi đổi nhóm nên BỎ nhóm trước khi lưu tài khoản (quyền riêng lưu sau đó), XẾP nhóm sau khi lưu
    const setDept = (id, msg) => (!deptChanged || !dept.v || id == null ? Promise.resolve(msg)
      : api.setDepartmentRole(id, dept.v.id, undefined, reqCt).then(() => msg, e => msg + ' — lỗi xếp nhóm quyền: ' + e.message))
    // Lưu ma trận phân quyền sau khi lưu tài khoản (chỉ khi đổi); lỗi bước này không huỷ phần đã lưu
    const setAccess = (id, msg) => {
      // tài khoản theo vai trò tự tạo (super không đổi cấp): quyền sửa ở vai trò, máy chủ từ chối 409. Chưa tải xong -> accChanged false, không gửi
      if (linkedRole) return Promise.resolve(msg)
      if (!pqStep || !accChanged || id == null || (acc == null && (!isEdit || pq.raw0 == null))) return Promise.resolve(msg)
      return api.setUserAccess(id, acc == null ? null : toGrants(clipOwn(acc, ceiling, pq.cat), pq.cat), undefined, reqCt).then(() => msg, e => msg + ' — lỗi lưu phân quyền: ' + e.message)
    }
    // Lưu phạm vi khách được thấy (N25) sau khi lưu tài khoản (chỉ khi đổi); lỗi bước này không huỷ phần đã lưu
    const setScope = (id, msg) => {
      // chuyển công ty: danh sách khách đang hiện là của công ty cũ, không gửi (máy chủ 404)
      if (ctMoved) return Promise.resolve(lsOn && lsChanged() ? msg + ' — phạm vi khách hàng: mở lại tài khoản để đặt ở công ty mới' : msg)
      // Nhân viên / Admin (subadmin) chuyển thành quản trị công ty: xoá phạm vi cũ (quản trị luôn thấy mọi khách) để không còn dòng sót.
      // Lỗi 4xx (tài khoản không có phạm vi, không đủ quyền...) bỏ qua; chỉ báo khi không kết nối được máy chủ
      if (isEdit && role === 'admin' && (u.role === 'staff' || u.role === 'subadmin') && id != null) {
        return kdApi.setLeadScope(id, { restricted: false, leadIds: [] }, reqCt).then(() => msg, e => {
          if (e && e.name === 'QsUnreachableError') qsToast('Lỗi xoá phạm vi khách hàng được thấy: ' + e.message)
          else if (!(e && e.status >= 400 && e.status < 500)) return msg + ' — lỗi xoá phạm vi khách hàng được thấy: ' + e.message
          return msg
        })
      }
      // Tạo mới: chỉ gửi khi chọn "Chỉ khách được chọn". "Tất cả khách" không gửi: máy chủ tự chép phạm vi của Admin (subadmin)
      // đang bị giới hạn sang tài khoản mới, gửi restricted:false từ Admin bị giới hạn sẽ bị chặn (403)
      if (!isEdit && !lsRes) return Promise.resolve(msg)
      if (!lsOn || id == null || !lsChanged()) return Promise.resolve(msg)
      const leadIds = lsRes ? lsIds().map(x => (/^\d+$/.test(x) ? Number(x) : x)) : []
      return kdApi.setLeadScope(id, { restricted: lsRes, leadIds }, reqCt).then(() => msg, e => msg + ' — lỗi lưu khách hàng được thấy: ' + e.message)
    }
    // Lưu quyền theo người tạo sau khi lưu tài khoản (chỉ khi đổi, PUT thay toàn bộ); lỗi bước này không huỷ phần đã lưu
    // force: Admin (subadmin) sửa nhân viên thì gửi cả khi không đổi để máy chủ gộp hạn chế của Admin vào luật
    const setOwnerScope = (id, msg, force) => {
      const loi = e => msg + ' — lỗi lưu quyền theo người tạo: ' + e.message
      if (!osOn || id == null) return Promise.resolve(msg)
      // chưa mở bước Phân quyền (hoặc đang tải / lỗi): đọc luật đang lưu rồi gửi lại nguyên văn để máy chủ gộp, không thì bước sửa bị chặn 403
      if (force && os.phase !== 'ready') {
        return api.getUserOwnerAccess(id, undefined, reqCt).then(r => api.setUserOwnerAccess(id, cleanOwnerRules(ownerRulesOf(r)), undefined, reqCt)).then(() => msg, loi)
      }
      if (os.phase !== 'ready' || (!force && ownerRulesKey(osRules) === os.key0)) return Promise.resolve(msg)
      return api.setUserOwnerAccess(id, cleanOwnerRules(osRules), undefined, reqCt).then(() => msg, loi)
    }
    // Lưu thương hiệu được xem (PUT thay toàn bộ) sau khi lưu tài khoản; chưa tải xong / không đổi thì không gửi (không ghi đè).
    // Lỗi (vd Admin phụ cấp mức cao hơn mức của mình) không huỷ phần đã lưu, câu lỗi của máy chủ hiện trong thông báo
    const setBrandScope = (id, msg) => setBrandOnly(id, msg).then(m => psSave(psSt, id, m, lsOn && !ctMoved, reqCt))
    const setBrandOnly = (id, msg) => {
      // super chuyển tài khoản sang công ty khác: danh sách thương hiệu đang hiện là của công ty cũ, lưu lúc này sẽ ghi vào công ty cũ.
      // Không gửi, báo mở lại tài khoản sau khi chuyển để chọn thương hiệu của công ty mới
      if (bsOn && id != null && ctMoved) return Promise.resolve(msg + ' — đã chuyển công ty: mở lại tài khoản để chọn thương hiệu được xem của công ty mới')
      const body = id == null ? null : bsPayload(bsOn, bs.phase, ctMoved, isEdit && (u.role === 'admin' || u.role === 'super'), bsDef, bsMap, bs.key0)
      if (!body) return Promise.resolve(msg)
      return api.setUserBrandAccess(id, body, undefined, reqCt)
        .then(() => msg, e => msg + ' — lỗi lưu thương hiệu được xem: ' + e.message)
    }
    const done = msg => onSaved(msg)
    const fail = e => { qsToast('Lỗi: ' + e.message); setBusy(false) }
    if (isEdit) {
      const patch = { hoTen, role, perms: ps, phongBan }
      // Admin (subadmin) sửa chính mình: không gửi quyền (máy chủ cũng bỏ qua), vai trò giữ nguyên
      if (isSubAdmin && isSelf) delete patch.perms
      if (isSuper && ct) patch.congTyId = ct
      // chuyển công ty mà giữ email: vẫn gửi để máy chủ kiểm trùng ở công ty mới (không kiểm lại dạng)
      if (emailChanged || (isSuper && em && String(ct || '') !== String(u.congTyId || ''))) patch.email = em
      // đổi hồ sơ HR: bỏ gắn hồ sơ cũ trước (1 tài khoản chỉ gắn 1 hồ sơ), rồi gắn hồ sơ mới
      const to = hrEmp ? Number(hrEmp) : null
      const linkHr = async () => {
        // chuyển công ty: danh sách hồ sơ là của công ty cũ, không gắn / gỡ
        if (!hrEmps || ctMoved || to === hrOld.current) return
        if (hrOld.current) await hrApi.setUserRole({ empId: hrOld.current, userId: '' }, reqCt)
        if (to) await hrApi.setUserRole({ empId: to, userId: u.id }, reqCt)
      }
      // Tài khoản đang là nhân viên / Admin: lưu quyền theo người tạo TRƯỚC khi sửa tài khoản. Admin (subadmin) sửa nhân viên chưa chịu đủ
      // hạn chế của mình thì bước sửa bị chặn; máy chủ tự gộp hạn chế của Admin vào luật khi lưu nên đi trước là gỡ được
      const osFirst = u.role === 'staff' || u.role === 'subadmin'
      // thương hiệu được xem đi cùng quyền theo người tạo (trước khi sửa tài khoản khi đích đang là nhân viên / Admin phụ)
      const pre = osFirst ? setOwnerScope(u.id, '', isSubAdmin && !isSelf).then(m => setBrandScope(u.id, m)) : Promise.resolve('')
      const boNhom = deptChanged && !dept.v ? api.setDepartmentRole(u.id, null, undefined, reqCt) : Promise.resolve()
      boNhom.then(() => pre).then(osMsg => api.adminUpdateUser(u.id, patch, undefined, reqCt).then(linkHr).then(() => setApproval(u.id, 'Đã cập nhật' + osMsg)
        .then(m => setDept(u.id, m)).then(m => setAccess(u.id, m)).then(m => setScope(u.id, m)).then(m => (osFirst ? m : setOwnerScope(u.id, m).then(m2 => setBrandScope(u.id, m2)))).then(done)), fail)
    } else {
      api.adminCreateUser({ username: unFullNow, hoTen, email: em, role, password: pw, perms: ps, phongBan, congTyId: (isSuper && ct) || undefined, dev: devAcc || undefined }, undefined, reqCt)
        .then(r => setApproval(r && r.id, 'Đã tạo tài khoản').then(m => setDept(r && r.id, m)).then(m => setAccess(r && r.id, m)).then(m => setScope(r && r.id, m)).then(m => setOwnerScope(r && r.id, m))
          .then(m => setBrandScope(r && r.id, m)).then(done), fail)
    }
  }

  const isSup = role === 'super'
  const devAcc = isSup && (isEdit ? !!u.dev : dev)
  const vMod = !!(viewer && viewer.mod)
  const canAdm = isSuper || vMod   // tạo / đổi sang cấp Admin công ty
  const subLegacy = role0 === 'subadmin'
  // admin công ty (không phải super) sửa chính mình: vai trò cố định (máy chủ chặn tự đổi vai trò); Admin (subadmin) sửa chính mình cũng vậy
  // không phải super: tài khoản theo vai trò tự tạo khoá cấp (máy chủ 409), câu giải thích là ghi chú vai trò
  const linkLock = !isSuper && isEdit && !!link && u.role !== 'admin' && !(isSubAdmin && isSelf)
  const roleLocked = !isSuper && isEdit && ((u.role === 'admin' && !vMod) || (isSubAdmin && isSelf) || linkLock)
  const showCtAdm = canAdm || (isEdit && u.role === 'admin')
  const steps = [['info', 'Thông tin', 'Đăng nhập, liên hệ', 'lock'], ['role', 'Vai trò', isSup ? (devAcc ? 'Dev' : 'Super Admin') : showCtAdm ? 'Nhân viên / Admin' : 'Nhân viên', 'building']]
  // Bước Phân quyền: nhân viên, Admin (subadmin); tài khoản quản trị công ty khi super sửa (giới hạn trong trần công ty)
  const pqStep = pqOn && (staffLike || (isSuper && role === 'admin'))
  if (pqStep) steps.push(['pq', 'Phân quyền', staffLike ? 'Phân hệ, tab, thao tác' : 'Trong trần công ty', 'layers'])
  const idx = Math.max(0, steps.findIndex(s => s[0] === tab))
  const last = idx === steps.length - 1
  // Lỗi từng ô (tạo mới: tên đăng nhập, họ tên, mật khẩu bắt buộc; email đúng dạng nếu có)
  function fieldErrs(t) {
    const e = {}
    if (t === 'info') {
      if (!isEdit && !unHead(username, unMa).trim()) e.username = 1
      if (!isEdit && !String(hoTen).trim()) e.hoTen = 1
      if (!isEdit && String(pw).length < 4) e.pw = 1
      if (emailBad) e.email = 1
      // tài khoản chưa thuộc công ty: super lưu mà không chọn công ty thì giữ nguyên chưa thuộc công ty
      if (isSuper && !ct && !unassigned) e.ct = 1
    }
    return e
  }
  const stepMsg = t => {
    const e = fieldErrs(t), n = Object.keys(e).length
    if (!n) return ''
    if (n > 1) return 'Vui lòng nhập đủ các trường bắt buộc'
    return e.username ? 'Chưa nhập tên đăng nhập' : e.hoTen ? 'Chưa nhập họ tên' : e.pw ? 'Mật khẩu tối thiểu 4 ký tự'
      : e.email ? 'Email không hợp lệ' : 'Chưa chọn công ty'
  }
  const E = tried[tab] ? fieldErrs(tab) : {}
  const stepAt = useRef(0)
  function goTo(i) {
    if (!isEdit) {
      for (let k = idx; k < i; k++) {
        const m = stepMsg(steps[k][0])
        if (m) { qsToast(m); setTried(s => ({ ...s, [steps[k][0]]: true })); if (k !== idx) setTab(steps[k][0]); return }
      }
    }
    stepAt.current = Date.now()
    setTab(steps[i][0])
  }
  const once = fn => e => { if ((e && e.detail > 1) || (!isEdit && Date.now() - stepAt.current < 400)) return; fn() }
  function submit() {
    const m = stepMsg('info')
    if (m) { qsToast(m); setTried(s => ({ ...s, info: true })); setTab('info'); return }
    save()
  }
  const done = isEdit ? {} : { info: idx > 0 && !stepMsg('info'), role: idx > 1 }
  const sec = {
    info: ['Thông tin tài khoản', 'Tên đăng nhập, họ tên, email và mật khẩu để đăng nhập.'],
    role: ['Vai trò', isSup ? 'Tài khoản thuộc dòng Siêu quản trị viên của Dezon Pro.'
      : 'Nhân viên dùng các chức năng được Admin cấp; Admin quản lý tài khoản doanh nghiệp, tạo và phân quyền tài khoản trong công ty.'],
    pq: ['Phân quyền', staffLike
      ? 'Cấp quyền theo Phân hệ > Tab > Thao tác, mở từng tab để ẩn bớt mục bên trong; chỉ trong phạm vi quyền của người cấp. Thu quyền ở cấp trên thì cấp dưới tự mất theo.'
      : 'Giới hạn quyền của Admin trong trần quyền của công ty; nhân viên do tài khoản này cấp cũng bị giới hạn theo.'],
  }[tab] || ['', '']
  const ctName = (companies || []).filter(c => String(c.id) === String(ct))[0]
  const supTen = devAcc ? 'Dev' : 'Super Admin'
  const title = isSup ? (isEdit ? 'Sửa ' + supTen : 'Thêm ' + supTen) : (isEdit ? 'Sửa tài khoản' : 'Thêm tài khoản')

  return (
    <AdmDlg icon="lock" title={title} wide className="qsco-dlg qsco-xl qsa-um2" onClose={onClose}>
      <div className="qsco-wz">
        <aside className="qsco-wz-side">
          <ol className="qsco-steps">
            {steps.map((s, i) => (
              <li key={s[0]}>
                <button type="button" className={`qsco-step${tab === s[0] ? ' on' : ''}${done[s[0]] && tab !== s[0] ? ' done' : ''}`}
                  onClick={() => goTo(i)} aria-current={tab === s[0] ? 'step' : undefined}>
                  <span className="qsco-step-n">{done[s[0]] && tab !== s[0] ? <QsIcon name="check" size={13} /> : (isEdit ? <QsIcon name={s[3]} size={13} /> : i + 1)}</span>
                  <span className="qsco-step-t"><b>{s[1]}</b><i>{s[2]}</i></span>
                </button>
              </li>
            ))}
          </ol>
          <div className="qsco-pv">
            <div className="qsco-pv-l"><QsIcon name="eye" size={12} /> Xem trước</div>
            <div className="qsco-pv-card">
              <div className="qsco-pv-strip" />
              <div className="qsco-pv-h">
                <span className="qsco-ini">{String(hoTen || unShow || '?').trim().charAt(0).toUpperCase()}</span>
                <div className="qsco-card-t">
                  <div className={`qsco-nm${hoTen ? '' : ' ph'}`}>{hoTen || 'Họ tên'}</div>
                  <div className="qsco-sub">{unShow ? '@' + unShow : 'tên đăng nhập'}</div>
                </div>
              </div>
              <span className={`qsa-role ${isSup ? 'sup' : (role === 'admin' ? 'adm' : role === 'subadmin' ? 'sub' : 'stf')}`} style={{ alignSelf: 'flex-start' }}>{isSup ? supTen : role === 'admin' ? 'Admin' : role === 'subadmin' ? 'Admin phụ (cũ)' : 'Nhân viên'}</span>
              {isSuper ? <div className="qsco-pv-row"><span>Công ty</span><b className="qsa-um2-em" title={ctName ? (ctName.ten || ctName.ma) : ''}>{ctName ? (ctName.ten || ctName.ma) : unassigned && !ct ? 'Chưa thuộc công ty' : '—'}</b></div> : null}
              <div className="qsco-pv-row"><span>Email</span><b className="qsa-um2-em">{normEmail(email) || '—'}</b></div>
              <div className="qsco-pv-row"><span>Quyền</span><b className={linkedRole ? 'qsa-um2-em' : undefined} title={linkedRole ? linkedRole.name : undefined}>{linkedRole ?'Vai trò "' + (linkedRole.name || '') + '"' : staffLike ?(accEff ? countModules(accEff) + ' phân hệ' : perms.length + ' / ' + GRANT_KEYS.length)
                : role === 'admin' && pqStep && accEff ? countModules(accEff) + ' phân hệ' : 'Toàn quyền'}</b></div>
            </div>
          </div>
        </aside>

        <section className="qsco-wz-main">
          <div className="qsco-sec-h"><h4>{sec[0]}</h4><p>{sec[1]}</p></div>

          {tab === 'info' ? (
            <>
              <div className="qsco-grp">
                <div className="qsco-grp-t">Đăng nhập</div>
                <div className="qsco-form">
                  <Fld label="Tên đăng nhập" req={!isEdit} hint={isEdit ? 'Không đổi được' : ''} bad={E.username}>
                    {isEdit ? <input disabled value={username} readOnly />
                      : unMa ? (
                        <div className="qsa-um2-un">
                          <input value={username} onChange={e => setUsername(e.target.value)} autoComplete="off" autoFocus
                            onBlur={() => { const h = unHead(username, unMa); if (h !== username) setUsername(h) }} placeholder="vd: nguyenvana"
                            aria-label={'Tên đăng nhập, đuôi .' + unMa + ' tự thêm'} />
                          <span className="qsa-um2-suf" title={'Mã công ty: ' + unMa}>.{unMa}</span>
                        </div>
                      ) : <input value={username} onChange={e => setUsername(e.target.value)} placeholder="vd: nguyenvana" autoComplete="off" autoFocus />}
                    {!isEdit && unMa && unFullNow ? <i className="qsa-f-hint">Tên đăng nhập sẽ là <b>{unFullNow}</b></i> : null}
                    {unMoved && unMoved !== username ? <i className="qsa-f-hint">Chuyển công ty: tên đăng nhập sẽ là <b>{unMoved}</b></i> : null}
                  </Fld>
                  {isEdit ? <Fld label="Mật khẩu" hint="Đổi bằng nút Đặt MK"><input disabled value="••••••" readOnly /></Fld> : (
                    <Fld label="Mật khẩu" req hint="Tối thiểu 4 ký tự" bad={E.pw}><PassInput value={pw} onChange={setPw} /></Fld>
                  )}
                  <Fld label="Email đăng nhập" bad={E.email || emailBad} wide>
                    <input type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder="vd: nguyenvana@congty.vn" autoComplete="off" />
                    {emailBad ? <i className="qsa-f-warn">Email không hợp lệ</i>
                      : !emailOldBad && !emailNoLogin ? <i className="qsa-f-hint">Đăng nhập được bằng email này; để trống nếu không dùng.</i> : null}
                    {emailOldBad || emailNoLogin ? <i className="qsa-f-warn">{emailOldBad ? 'Email cũ chưa đúng dạng — để nguyên thì vẫn lưu được các mục khác; sửa lại để đăng nhập bằng email.'
                      : 'Email có ký tự * % hoặc \\ nên không dùng để đăng nhập được — đăng nhập bằng tên đăng nhập.'}</i> : null}
                  </Fld>
                </div>
              </div>
              <div className="qsco-grp">
                <div className="qsco-grp-t">Nhân viên</div>
                <div className="qsco-form">
                  <Fld label="Họ tên" req={!isEdit} bad={E.hoTen}><input value={hoTen} onChange={e => setHoTen(e.target.value)} placeholder="Nguyễn Văn A" /></Fld>
                  <Fld label="Phòng ban" hint={pbSugg.length ? 'Chọn trong danh sách hoặc gõ tên mới' : ''}><input value={phongBan} onChange={e => setPhongBan(e.target.value)} list="qsa-um-pb" placeholder="vd: Kinh doanh, Thiết kế" /><datalist id="qsa-um-pb">{pbSugg.map(p => <option key={p} value={p} />)}</datalist></Fld>
                  {isSuper ? (
                    <Fld label="Công ty" req={!unassigned} bad={E.ct} hint={unassigned ? '' : scopeCt ? 'Mặc định: công ty đang sửa' : 'Mặc định: công ty đang làm việc'}>
                      <select value={ct} onChange={e => { setCt(e.target.value); if (scopeCt && !isEdit) lsLoaded.current = -1 /* danh sách khách theo công ty: mở bước Phân quyền thì tải lại */ }}>
                        {(companies || []).map(c => <option key={c.id} value={c.id}>{c.ten || c.ma}</option>)}
                        {mac ? null : <option value="">{unassigned ? '— Chưa thuộc công ty —' : '— Chọn công ty —'}</option>}
                      </select>
                      {roleNoFit ? <i className="qsa-f-warn">Vai trò "{link.name}" không dùng cho loại của công ty này nên không lưu được. Kéo tài khoản sang vai trò khác ở Cài đặt &gt; Công ty trước.</i> : null}
                      {unassigned && !ct ? <i className="qsa-f-warn">Tài khoản chưa thuộc công ty nào nên chưa đăng nhập được. Chọn công ty ở đây, hoặc kéo tài khoản vào một công ty ở Cài đặt &gt; Công ty.</i> : null}
                    </Fld>
                  ) : null}
                  {hrEmps && !isSubAdmin && !ctMoved ? (
                    <Fld label="Hồ sơ nhân sự (HR)" hint="Cần gắn để dùng tab Nhân sự">
                      <select value={hrEmp} onChange={e => setHrEmp(e.target.value)}>
                        <option value="">— Chưa gắn —</option>
                        {hrEmps.map(e => <option key={e.id} value={e.id}>{e.code} · {e.name}{e.userId && e.userId !== u.id ? ' (đang gắn tài khoản khác)' : ''}</option>)}
                      </select>
                    </Fld>
                  ) : null}
                </div>
              </div>
            </>
          ) : null}

          {tab === 'role' ? (
            isSup ? (
              <div className="qsa-seg qsa-um2-roles">
                <label className="qsa-seg-i on">
                  <input type="radio" name="qsa_role" value="super" checked readOnly />
                  <span><b>{supTen}</b><i>{devAcc ? 'Quản lý toàn bộ hệ thống. Tạo được mọi tài khoản trừ Super Admin; không sửa, khoá hay xoá được Super Admin.'
                    : 'Quản lý toàn bộ hệ thống, tạo được mọi tài khoản.'}</i></span>
                </label>
              </div>
            ) : (
              <>
              <div className={`qsa-seg qsa-um2-roles${showCtAdm && subLegacy ? ' c3' : ''}`}>
                <label className={`qsa-seg-i${role === 'staff' ? ' on' : ''}${roleLocked ? ' dis' : ''}`}>
                  <input type="radio" name="qsa_role" value="staff" checked={role === 'staff'} disabled={roleLocked} onChange={() => setRole('staff')} />
                  <span><b>Nhân viên</b><i>Dùng các chức năng được Admin cấp. Chọn quyền ở bước Phân quyền.</i></span>
                </label>
                {/* Admin phụ (subadmin, M14.7) đã bỏ: không tạo mới, không đổi sang. Tài khoản đang ở cấp này chỉ hiện nhãn cũ (không chọn được),
                    chuyển sang Nhân viên / Admin thì không quay lại được */}
                {subLegacy ? (
                  <label className={`qsa-seg-i${role === 'subadmin' ? ' on' : ''} dis`}>
                    <input type="radio" name="qsa_role" value="subadmin" checked={role === 'subadmin'} disabled readOnly />
                    <span><b>Admin phụ (cũ)</b><i>Cấp cũ, không chọn lại được. Chuyển sang Admin hoặc Nhân viên khi cần.</i></span>
                  </label>
                ) : null}
                {/* Admin công ty: Super / Dev / Mod tạo được; Admin công ty không thấy lựa chọn này (trừ khi đang sửa chính tài khoản Admin) */}
                {showCtAdm ? (
                  <label className={`qsa-seg-i${role === 'admin' ? ' on' : ''}${!canAdm ? ' dis' : ''}`}>
                    <input type="radio" name="qsa_role" value="admin" checked={role === 'admin'} disabled={!canAdm} onChange={() => setRole('admin')} />
                    <span><b>Admin</b><i>Quản lý tài khoản doanh nghiệp được Siêu quản trị viên cấp: tạo và phân quyền tài khoản trong công ty.</i></span>
                  </label>
                ) : null}
              </div>
              {isSuper && role === 'admin' ? (
                <label className={`qsco-sw qsa-um2-apr${apr ? ' on' : ''}`}>
                  <input type="checkbox" checked={apr} onChange={e => setApr(e.target.checked)} />
                  <span className="qsco-sw-b" />
                  <span className="qsco-sw-t"><b>Được duyệt sản phẩm và giao quyền duyệt cho nhân viên</b>
                    <i>Sản phẩm chưa duyệt không hiện trong Bóc tách. Tắt thì tài khoản này không duyệt được và không cấp được quyền “Được sửa và duyệt” cho nhân viên.</i></span>
                </label>
              ) : null}
              {linkedRole ? <p className="qsa-um2-note"><QsIcon name={isSuper ? 'layers' : 'lock'} size={13} /> Tài khoản đang theo vai trò "{linkedRole.name}". Quyền sửa ở Cài đặt &gt; Công ty (bấm tên vai trò).</p> : null}
              {linkDrop ? <div className="qsa-warn qsa-um2-drop"><span className="qsa-warn-ic">!</span><span>Đổi cấp sẽ bỏ vai trò "{link.name}"</span></div> : null}
              {!isSuper && !linkLock ? <p className="qsa-um2-note"><QsIcon name="lock" size={13} /> {roleLocked
                ? 'Bạn không tự đổi được vai trò của tài khoản đang đăng nhập.'
                : isSubAdmin ? 'Admin phụ chỉ tạo và phân quyền được nhân viên, trong phạm vi quyền của mình.'
                  : vMod ? 'Mod tạo được tài khoản Nhân viên và Admin ở công ty được giao.'
                    : 'Bạn tạo được tài khoản Nhân viên. Tài khoản Admin do Siêu quản trị viên cấp.'}</p> : null}
              </>
            )
          ) : null}

          {tab === 'pq' && pqStep ? (
            <>
              {deptOn && pq.phase === 'ready' ? <DeptRolePick value={linkedRole} onChange={v => setDeptSel({ v })} scopeCt={reqCt} /> : null}
              {pq.phase === 'error' || ctCeil.err ? (
                <div className="qsa-am-err">Không tải được phân quyền: {pq.err || ctCeil.err}
                  <button type="button" className="qsa-btn sm" onClick={() => setPqSeq(x => x + 1)}>Thử lại</button></div>
              ) : isSuper && !ct ? <div className="qsa-empty" style={{ padding: 20 }}>Chọn công ty ở bước Thông tin trước.</div>
                : !pqReady ? <div className="qsa-empty" style={{ padding: 20 }}>Đang tải…</div>
                : linkedRole ? <p className="qsa-um2-note"><QsIcon name="layers" size={13} /> {isSuper ? 'Tài khoản đang theo vai trò "' + linkedRole.name + '". Quyền sửa ở Cài đặt > Công ty (bấm tên vai trò).'
                  : 'Nhân viên dùng quyền của nhóm "' + linkedRole.name + '" do Dezon Pro đặt, trong phạm vi quyền của công ty. Quyền riêng không áp dụng.'}</p> : (
                  <>
                  {linkDrop ? <div className="qsa-warn qsa-um2-drop"><span className="qsa-warn-ic">!</span><span>Đổi cấp sẽ bỏ vai trò "{link.name}"</span></div> : null}
                  <AccessMatrix catalog={pq.cat} value={acc} onChange={setAcc} ceiling={ceiling} allowDefault={!isSubAdmin}
                    fallback={staffLike ? staffFallback : ceiling}
                    defaultText={staffLike
                      ? 'Chưa đặt riêng: quyền theo các trang / tab đã cấp kiểu cũ (mỗi trang được cấp = mọi thao tác). Chọn "Tuỳ chỉnh" để cấp đến từng thao tác.'
                      : 'Chưa đặt riêng: Admin có toàn bộ quyền trong trần của công ty. Chọn "Tuỳ chỉnh" để giới hạn.'} />
                  </>
                )}
              {staffLike ? (
                <div className="qsa-um2-subs">
                  <div className={`qsa-sub${spOn ? '' : ' dis'}`}>
                    <div className="qsa-sub-h">Trong tab Danh sách sản phẩm{spOn ? '' : ' (cần cấp tab này)'}</div>
                    {[['', 'Không giới hạn', 'Sửa thẳng, không cần duyệt'],
                      ['sp_edit', 'Chỉ được sửa', 'Sửa xong chuyển về “Chưa duyệt”'],
                      ['sp_duyet', 'Được sửa và duyệt', 'Sửa thẳng, đánh dấu “Đã duyệt”']].map(r => {
                      const noGrant = r[0] === 'sp_duyet' && !canGrantDuyet && !hadDuyet
                      // Admin chỉ được sửa SP: không cấp được "Không giới hạn" (= sửa + duyệt)
                      const capped = r[0] === '' && lvCap
                      const why = noGrant ? (isSubAdmin ? 'Admin phụ không cấp được quyền duyệt sản phẩm' : 'Cần Siêu quản trị viên giao quyền duyệt sản phẩm')
                        : capped ? 'Bạn chỉ được sửa sản phẩm (chờ duyệt) nên không cấp được mức này' : ''
                      return (
                        <label key={r[0]} className={`qsa-rd${lv === r[0] ? ' on' : ''}${noGrant || capped ? ' dis' : ''}`}
                          title={why || undefined}>
                          <input type="radio" name="qsa_splv" value={r[0]} checked={lv === r[0]} disabled={!spOn || noGrant || capped} onChange={() => setLv(r[0])} />
                          <span><b>{r[1]}</b><i>{r[2]}</i>
                            {why ? <i className="qsa-rd-warn"><QsIcon name="lock" size={11} /> {why}</i> : null}</span>
                        </label>
                      )
                    })}
                  </div>
                  <div className="qsa-sub">
                    <div className="qsa-sub-h">Dự án</div>
                    <label className={`qsa-ck${daDuyet ? ' on' : ''}${daLock ? ' dis' : ''}`}
                      title={daLock ? 'Bạn chưa có quyền duyệt sửa thông tin dự án nên không cấp được quyền này' : undefined}>
                      <input type="checkbox" checked={daDuyet} disabled={daLock} onChange={e => setDaDuyet(e.target.checked)} />
                      Duyệt yêu cầu sửa thông tin dự án (sửa thẳng, nhận thông báo khi nhân viên gửi yêu cầu)
                    </label>
                  </div>
                </div>
              ) : null}
              {lsOn ? (
                <LeadScope st={ls} restricted={lsRes} sel={lsSel} onRestricted={setLsRes} onSel={setLsSel}
                  onRetry={() => setLsTry(n => n + 1)} username={isEdit ? (u.username || '') : ''} hoTen={isEdit ? (u.hoTen || '') : ''}
                  kdOn={!pqReady || !!((accEff || staffFallback || {}).kinhdoanh)}
                  allNote={isSubAdmin && !isEdit ? 'Bạn đang bị giới hạn khách thì tài khoản mới nhận đúng danh sách khách của bạn; không thì thấy mọi khách hàng mà quyền Kinh doanh cho phép.' : ''} />
              ) : null}
              {osOn ? (
                <OwnerScope st={os} rules={osRules} onRules={setOsRules} onRetry={() => setOsTry(n => n + 1)} owners={osOwners}
                  note={isSubAdmin ? 'Admin phụ: các hạn chế của bạn tự áp cho nhân viên bạn quản lý' : ''} />
              ) : null}
              {lsOn ? <ProductScopeBox st={psSt} userId={isEdit ? u.id : null} moved={ctMoved} scopeCt={reqCt} /> : null}
              {bsOn || role === 'admin' ? (
                <BrandScope st={bs} def={bsDef} map={bsMap} onDef={setBsDef} onMap={setBsMap} onRetry={() => setBsTry(n => n + 1)}
                  unlimited={!bsOn} moved={bsOn && ctMoved}
                  note={isSubAdmin ? (isEdit ? 'Admin phụ: chỉ cấp được mức không cao hơn mức của bạn ở từng thương hiệu.'
                    : 'Admin phụ: tài khoản mới nhận đúng mức thương hiệu của bạn; chỉ cấp được mức không cao hơn mức của bạn.') : ''} />
              ) : null}
            </>
          ) : null}
        </section>
      </div>

      <div className="qsco-f-btn">
        <button type="button" className="qsa-btn ghost sm" onClick={onClose}>Huỷ</button>
        {!isEdit ? <span className="qsco-f-step">Bước {idx + 1} / {steps.length}</span> : null}
        <span className="qsco-f-sp" />
        {!isEdit && idx > 0 ? <button key="back" type="button" className="qsa-btn sm" onClick={() => goTo(idx - 1)}>Quay lại</button> : null}
        {!isEdit && !last
          ? <button key="next" type="button" className="qsa-btn blue" onClick={once(() => goTo(idx + 1))}>Tiếp tục</button>
          : (
            <button key="save" type="button" className="qsa-btn blue" disabled={busy} onClick={once(submit)}>
              {isEdit ? <><QsIcon name="check" size={15} /> Lưu thay đổi</> : <><QsIcon name="plus" size={15} /> Tạo tài khoản</>}
            </button>
          )}
      </div>
    </AdmDlg>
  )
}

function Fld({ label, req, hint, bad, wide, children }) {
  return (
    <div className={`qsco-f${wide ? ' wide' : ''}${bad ? ' bad' : ''}`}>
      <label><span>{label}{req ? <em className="qsco-req">*</em> : null}</span>{hint ? <i className="qsco-fhint">{hint}</i> : null}</label>
      {children}
    </div>
  )
}

function PassInput({ value, onChange }) {
  const [show, setShow] = useState(false)
  return (
    <div className="qsco-pass">
      <input type={show ? 'text' : 'password'} value={value} onChange={e => onChange(e.target.value)} placeholder="••••" autoComplete="new-password" />
      <button type="button" className="qsco-pass-b" title={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'} onClick={() => setShow(s => !s)}><QsIcon name="eye" size={14} /></button>
    </div>
  )
}
