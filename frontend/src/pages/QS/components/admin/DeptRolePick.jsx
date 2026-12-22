import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'

/* Ô chọn nhóm quyền phòng ban ở bước Phân quyền (UserModal), cho quản trị công ty khi tạo / sửa NHÂN VIÊN của mình.
   Nhóm quyền do Dezon Pro đặt theo loại công ty (GET /access/staff-roles: máy chủ chỉ trả nhóm áp cho loại công ty của người xem);
   nhóm có quyền vượt quyền của người xếp thì khoá.
   Props: value {id, name} | null = nhóm đang chọn, onChange({id, name} | null), scopeCt (công ty riêng cho request, như UserModal). Chưa có nhóm nào thì không hiện. */
export default function DeptRolePick({ value, onChange, scopeCt }) {
  const [st, setSt] = useState({ phase: 'loading', list: [], err: '' })
  const [n, setN] = useState(0)
  useEffect(() => {
    const ac = new AbortController()
    setSt({ phase: 'loading', list: [], err: '' })
    api.listStaffRoles(ac.signal, scopeCt).then(r => setSt({ phase: 'ready', list: (r && r.roles) || [], err: '' }),
      e => { if (!isAbort(e)) setSt({ phase: 'error', list: [], err: e.message }) })
    return () => ac.abort()
  }, [n, scopeCt])
  if (st.phase === 'error') {
    return <div className="qsa-am-err">Không tải được nhóm quyền phòng ban: {st.err} <button type="button" className="qsa-btn sm" onClick={() => setN(x => x + 1)}>Thử lại</button></div>
  }
  if (st.phase === 'ready' && !st.list.length && !value) return null
  const cur = value ? String(value.id) : ''
  // nhóm đang gắn không có trong danh sách (chưa tải xong, vừa bị xoá): vẫn hiện tên để không trông như chưa chọn
  const miss = value && !st.list.some(r => String(r.id) === cur)
  return (
    <div className="qsco-f qsa-dept">
      <label htmlFor="qsa-dept-sel"><span>Nhóm quyền phòng ban</span><i className="qsco-fhint">Dezon Pro đặt sẵn theo loại công ty</i></label>
      <select id="qsa-dept-sel" value={cur} disabled={st.phase === 'loading'}
        onChange={e => { const r = st.list.find(x => String(x.id) === e.target.value); onChange(r ? { id: String(r.id), name: r.name } : null) }}>
        <option value="">Không theo nhóm - tự chọn quyền bên dưới</option>
        {miss ? <option value={cur}>{value.name || 'Nhóm đang gắn'}</option> : null}
        {st.list.map(r => <option key={r.id} value={String(r.id)} disabled={!r.allowed && String(r.id) !== cur}>{r.name}{r.allowed ? '' : ' (vượt quyền của bạn)'}</option>)}
      </select>
    </div>
  )
}
