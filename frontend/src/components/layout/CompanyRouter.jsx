import { useEffect, useState } from 'react'
import { BrowserRouter } from 'react-router-dom'
import { useWorkSession } from '../../services/workSession'
import { useQsStore } from '../../pages/QS/state/store'
import * as qsApi from '../../pages/QS/api/qsApi'
import { isAbort } from '../../pages/QS/api/http'
import { setCompanyBase, companyBase, splitPath, usableCode, PLATFORM_CODE } from '../../services/companyPath'

const FUTURE = { v7_startTransition: true, v7_relativeSplatPath: true }

/* Mã công ty hiệu lực của phiên: công ty của tài khoản (Mod: công ty đang làm việc); super đang "xem như" 1 công ty -> mã công ty đang xem,
   không xem công ty nào -> 'admin' (cấp Quản trị Dezon Pro).
   null = chưa biết (chưa đăng nhập, đang kiểm tra phiên, đang tìm mã công ty super đang xem) -> giữ tiền tố đang có trên URL.
   '' = tài khoản không thuộc công ty nào -> không tiền tố. */
function useCompanyCode() {
  const s = useWorkSession()
  const viewAs = useQsStore(x => x.viewAs)
  const va = useQsStore(x => x.viewAsCt)
  const qsCt = useQsStore(x => x.congTy)
  // {id, ma}: chỉ tra danh sách công ty khi bản "xem như" của store QS (vaOf_ có ma) chưa có mã: bản nhớ cũ trong máy, chưa tải xong
  const [found, setFound] = useState(null)
  const me = s.auth === 'ready' ? s.me : null
  const other = !!(me && me.role === 'super' && viewAs && String(viewAs) !== String(me.congTyId || ''))
  const vaMa = other && va && String(va.id) === String(viewAs) && va.ma ? String(va.ma) : ''
  useEffect(() => {
    if (!other || vaMa) return undefined
    const ac = new AbortController()
    // va đổi (danh sách công ty vừa tải lại, có thể vừa đổi mã) -> tra lại; lỗi mạng thì giữ URL đang có
    qsApi.listCongTy(ac.signal).then(list => {
      const c = (list || []).filter(x => String(x.id) === String(viewAs))[0]
      setFound({ id: String(viewAs), ma: (c && c.ma) || '' })
    }, e => { if (!isAbort(e)) setFound(null) })
    return () => ac.abort()
  }, [other, vaMa, viewAs, va])
  if (!me) return null
  if (me.role === 'super' && !viewAs) return PLATFORM_CODE
  if (other) return vaMa || (found && found.id === String(viewAs) ? found.ma : null)
  // công ty của mình vừa được sửa (đổi mã) ở QS: store QS có bản mới (setCongTyLocal), phiên chung còn bản lúc đăng nhập
  const own = s.ownCongTy
  const ct = qsCt && own && String(qsCt.id) === String(own.id) ? qsCt : own
  return (ct && ct.ma) || ''
}

/* Đưa URL về đúng tiền tố của mã công ty, trả basename cho router ('' hoặc '/<mã>').
   Phải chạy TRƯỚC khi dựng router: URL không khớp basename thì router không vẽ gì.
   Đoạn đầu là route (/qs, /chat?u=1: link cũ, thông báo, Lark) -> thêm tiền tố; là mã công ty khác -> thay bằng mã hiệu lực. */
function syncUrl(code) {
  const loc = window.location
  const { slug, rest } = splitPath(loc.pathname)
  if (code == null) return slug ? '/' + loc.pathname.split('/')[1] : ''
  if (slug !== code) {
    const path = code ? '/' + encodeURIComponent(code) + (rest === '/' ? '' : rest) : rest
    window.history.replaceState(window.history.state, '', path + loc.search + loc.hash)
  }
  return code ? '/' + code : ''
}

/* Router của cả app với basename = '/<mã công ty hiệu lực>' (services/companyPath.js).
   Mã đổi (đăng nhập, đổi tài khoản, super đổi công ty đang xem / đổi mã công ty mình) -> sửa URL rồi dựng lại router (key)
   để router đọc lại URL. Chưa đăng nhập: giữ nguyên URL (vd /decox/qs) để đăng nhập xong vào đúng trang. */
export default function CompanyRouter({ children }) {
  // mã không dùng được làm tiền tố (công ty cũ trùng route như 'it', ký tự lạ) -> không tiền tố (basename '')
  const raw = useCompanyCode()
  const code = raw == null ? null : usableCode(raw)
  const [tick, setTick] = useState(0)
  const base = syncUrl(code)
  setCompanyBase(base.slice(1))
  useEffect(() => {
    // quay lại mục lịch sử mang tiền tố khác (trước lúc đổi công ty đang xem / đổi mã): router không vẽ được -> sửa URL, dựng lại
    const onPop = () => {
      const { slug } = splitPath(window.location.pathname)
      if ((slug ? '/' + slug : '') !== companyBase()) setTick(t => t + 1)
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])
  return (
    <BrowserRouter key={base + '|' + tick} basename={base || '/'} future={FUTURE}>
      {children}
    </BrowserRouter>
  )
}
