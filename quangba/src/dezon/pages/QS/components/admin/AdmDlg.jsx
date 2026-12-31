import { useContext, useRef, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { MrootPortal, QsSecCtx } from '../common/Mroot'
import './admin.css'

/* Khung hộp chi tiết kiểu .sp-modal-ov > .sp-modal.pd của bản gốc (purDetail admin.js:66-71, dxDetail muahang.js:392-397,
   ctForm_ congty.js:94-97). Vẽ trong .qs-mroot. Bấm nền / nút ✕ -> onClose. Không đóng bằng Esc như bản gốc
   (#ctOv/#purOv/#dxOv): Esc của hộp hỏi lồng bên trên không được đóng luôn form đang sửa.
   Props: icon, title, wide (khung rộng như .pur-modal), className, onClose, children. */
export default function AdmDlg({ icon, title, wide, className = '', onClose, children }) {
  // Chỉ đóng khi bấm xuống và nhả đều trên nền: kéo bôi đen chữ trong ô nhập rồi nhả chuột ra ngoài hộp không đóng hộp
  const downOnOv = useRef(false)
  // Trong Cài đặt: hộp thuộc mục lúc mở; sang mục khác thì ẩn (giữ dữ liệu đang sửa), quay lại thì hiện lại
  const sec = useContext(QsSecCtx)
  const [sec0] = useState(sec)
  const off = sec0 != null && sec !== sec0
  return (
    <MrootPortal>
      <div className="qsa-ov" onMouseDown={e => { downOnOv.current = e.target === e.currentTarget }}
        onClick={e => { const ok = downOnOv.current; downOnOv.current = false; if (ok && e.target === e.currentTarget) onClose() }}>
        <div className={`qsa-dlg${wide ? ' wide' : ''}${off ? ' qsa-off' : ''}${className ? ' ' + className : ''}`} role="dialog" aria-modal="true">
          <div className="qsa-dlg-h">
            <h3>{icon ? <QsIcon name={icon} size={16} /> : null}{title}</h3>
            <button type="button" className="qsa-x" onClick={onClose}>✕</button>
          </div>
          {children}
        </div>
      </div>
    </MrootPortal>
  )
}
