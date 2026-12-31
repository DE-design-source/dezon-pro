import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsStore } from '../../state/store'
import { assignedOf, brandsOf, limitOf, storeCount } from '../../lib/supplierAssign'
import './userNcc.css'

const num = n => (Number(n) || 0).toLocaleString('vi-VN')

/* Khối "Sản phẩm kho Dezon được chỉ định" trong hộp Chi tiết tài khoản (UserDetail.jsx): chỉ với tài khoản thuộc công ty nhà cung cấp.
   Nguồn GET /supplier-accounts (chỉ Super / Mod gọi được): tìm tài khoản theo u.id trong suppliers[].taiKhoan[].
   Người xem không phải Super / Mod, không tìm thấy tài khoản hoặc lỗi (kể cả 403) thì không hiện gì. */
export default function UserNccAssign({ u }) {
  const me = useQsStore(s => s.me)
  const can = !!me && (me.role === 'super' || !!me.mod)
  const uid = u && u.id != null ? String(u.id) : ''
  const [st, setSt] = useState({ phase: 'loading', s: null, a: null })
  useEffect(() => {
    if (!can || !uid) return undefined
    const ac = new AbortController()
    setSt({ phase: 'loading', s: null, a: null })
    api.listSupplierAccounts(ac.signal).then(r => {
      const list = (r && Array.isArray(r.suppliers)) ? r.suppliers : []
      let hit = null
      list.some(s => (s.taiKhoan || []).some(a => { if (String(a.id) === uid) { hit = { s, a }; return true } return false }))
      setSt(hit ? { phase: 'ready', ...hit } : { phase: 'none', s: null, a: null })
    }, e => { if (!isAbort(e)) setSt({ phase: 'none', s: null, a: null }) })
    return () => ac.abort()
  }, [can, uid])
  if (!can || st.phase !== 'ready') return null   // chỉ hiện khi đã tìm thấy tài khoản (công ty thường không nháy dòng đang tải)
  const { s, a } = st
  const ncc = assignedOf(a), th = brandsOf(a)
  const off = s.dungSpDezon === false
  return (
    <div className="qsa-unc">
      <div className="qsco-sec-h"><h4>Sản phẩm kho Dezon được chỉ định
        {ncc.length ? <span className="qsa-unc-cnt">{num(storeCount({ dungSpDezon: s.dungSpDezon, soChiDinh: a.soChiDinh }))} sản phẩm</span> : <span className="qsa-unc-mode">Chưa chỉ định</span>}</h4>
        <p>{'Tài khoản của nhà cung cấp "' + (s.ten || '') + '". Sản phẩm được chỉ định hiện ngay ở kho Dezon của tài khoản này, chỉ xem, không sao chép.'}</p></div>
      {off ? <div className="qsa-unc-warn">Kho Dezon của công ty này đang tắt: tài khoản chưa thấy sản phẩm nào cho tới khi bật lại ở form công ty.</div> : null}
      {ncc.length ? (
        <div className="qsa-unc-list">
          {ncc.map(n => {
            const lim = limitOf(th, n)
            return (
              <div key={n} className="qsa-unc-row">
                <b className="qsa-unc-ncc">{n}</b>
                <span className="qsa-unc-th">{lim ? <><i>Chỉ thương hiệu</i> {lim.join(', ')}</> : <i>Mọi thương hiệu, gồm cả thương hiệu thêm về sau</i>}</span>
              </div>
            )
          })}
        </div>
      ) : <div className="qsa-unc-empty">Chưa chỉ định nhà cung cấp nào: tài khoản chưa thấy sản phẩm nào ở kho Dezon. Chỉ định ở Cài đặt &gt; Công ty &gt; Tài khoản nhà cung cấp.</div>}
    </div>
  )
}
