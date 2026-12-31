import { useCallback, useRef, useState } from 'react'
import { loadSpecs } from '../../api/specs'
import { qsToast } from '../common/dialogs'
import { companyKey, rowEmpty, rowName, saveRows } from './productEntry'

const MAX_TEN = 8

/* Các bảng nhập sản phẩm đang có trong hội thoại Dezbot (đóng hộp vẫn giữ dữ liệu). onDone(ok, câu) báo kết quả ghi vào hội thoại */
export default function useProductEntry(onDone) {
  const [forms, setForms] = useState({})
  const [openId, setOpenId] = useState('')
  const seq = useRef(0)
  const doneRef = useRef(onDone)
  doneRef.current = onDone
  const saving = useRef(false)

  /* form = {loai, rows, fileName, canhBao}; trả id để gắn vào tin nhắn */
  const add = useCallback(form => {
    const id = 'pf' + (++seq.current)
    setForms(f => ({ ...f, [id]: { ...form, id, ct: companyKey(), st: 'cho', msg: '', daThem: 0, sua: false } }))
    return id
  }, [])
  /* fn(form) -> phần thay đổi; đánh dấu đã sửa để hỏi lại khi xoá hội thoại */
  const patch = useCallback((id, fn) => setForms(f => (f[id] ? { ...f, [id]: { ...f[id], ...fn(f[id]), sua: true } } : f)), [])
  const clear = useCallback(() => { setForms({}); setOpenId('') }, [])

  async function save(id) {
    const form = forms[id]
    if (!form || saving.current) return
    saving.current = true
    const set = p => setForms(f => (f[id] ? { ...f, [id]: { ...f[id], ...p } } : f))
    try {
      const specs = await loadSpecs()
      const r = await saveRows(form, specs, (i, n) => set({ st: 'dang', msg: 'Đang lưu ' + i + '/' + n + '…' }))
      if (!r) { set({ st: 'cho', msg: '' }); return }
      const n = r.xong.length, loi = r.conLai.length
      const cau = (n ? 'Đã lưu ' + n + ' sản phẩm' + (r.sua ? ' (' + r.them + ' mới, ' + r.sua + ' cập nhật)' : '') : 'Chưa lưu được sản phẩm nào') + (loi ? ', ' + loi + ' sản phẩm bị lỗi' : '')
      set({ st: loi ? 'cho' : 'xong', msg: cau, rows: r.conLai, daThem: form.daThem + n, sua: !!loi })
      if (!loi) setOpenId('')
      qsToast(cau)
      const ten = r.xong.slice(0, MAX_TEN).map(rowName).join('; ') + (n > MAX_TEN ? '; và ' + (n - MAX_TEN) + ' sản phẩm khác' : '')
      doneRef.current(n > 0, cau.charAt(0).toLowerCase() + cau.slice(1) + (ten ? ': ' + ten : ''))
    } catch (e) {
      const msg = String((e && e.message) || 'Không lưu được')
      set({ st: 'cho', msg })
      qsToast(msg)
    } finally { saving.current = false }
  }

  const dirty = Object.values(forms).some(f => f.st !== 'xong' && f.sua && f.rows.some(r => !rowEmpty(r)))
  return { forms, openId, setOpenId, add, patch, clear, save, dirty }
}
