/* Hàng đợi hộp thoại dùng chung, gọi được ở bất kỳ đâu; <ModalHost/> đọc hàng đợi này và vẽ ra trong .qs-mroot.
     qsToast(msg)                    -> hiện 2,2 giây, lần gọi sau thay chữ và đếm lại
     qsConfirm(o) -> Promise<bool>   o = chuỗi tiêu đề hoặc {title, note, ok, huy, nguyHiem, chiBao}
     qsAlert(o)   -> Promise<bool>   qsConfirm với chiBao, nguyHiem mặc định true
     qsAsk(o)     -> Promise<string | null>   o = {title, note, label, value, placeholder, confirmText, check}; Huỷ -> null
   subscribeDialogs(fn) / getDialogs() dành cho ModalHost (useSyncExternalStore). */

const TOAST_MS = 2200

let state = { toast: null, confirm: null, asks: [] }
const subs = new Set()
let toastTimer = null
let seq = 0

function emit(patch) {
  state = { ...state, ...patch }
  subs.forEach(fn => fn())
}

export function subscribeDialogs(fn) {
  subs.add(fn)
  return () => subs.delete(fn)
}

export function getDialogs() {
  return state
}

export function qsToast(msg) {
  clearTimeout(toastTimer)
  emit({ toast: { id: ++seq, text: String(msg == null ? '' : msg), on: true } })
  toastTimer = setTimeout(() => {
    if (state.toast) emit({ toast: { ...state.toast, on: false } })
  }, TOAST_MS)
}

export function qsConfirm(o) {
  o = typeof o === 'string' ? { title: o } : (o || {})
  /* Mở hộp mới khi hộp cũ còn mở thì hộp cũ coi như "Huỷ" */
  if (state.confirm) state.confirm.resolve(false)
  return new Promise(resolve => {
    const item = { id: ++seq, opts: o, resolve: null }
    item.resolve = v => {
      if (state.confirm && state.confirm.id === item.id) emit({ confirm: null })
      resolve(v)
    }
    emit({ confirm: item })
  })
}

export function qsAlert(o) {
  o = typeof o === 'string' ? { title: o } : (o || {})
  return qsConfirm({ ...o, chiBao: true, nguyHiem: o.nguyHiem !== false })
}

export function qsAsk(o) {
  o = o || {}
  return new Promise(resolve => {
    const item = { id: ++seq, opts: o, resolve: null }
    item.resolve = v => {
      emit({ asks: state.asks.filter(a => a.id !== item.id) })
      resolve(v)
    }
    emit({ asks: [...state.asks, item] })
  })
}

/* Đóng mọi hộp đang mở (rời trang, đăng xuất): confirm -> false, hộp nhập -> null */
export function qsCloseDialogs() {
  if (state.confirm) state.confirm.resolve(false)
  state.asks.slice().forEach(a => a.resolve(null))
  clearTimeout(toastTimer)
  if (state.toast) emit({ toast: null })
}
