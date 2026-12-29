import Icon from './Icon'

/* Trạng thái giao diện, vẽ bằng biến màu của .qs-page (sáng + tối).
   Props: kind, title (ghi đè tiêu đề), message (chữ phụ / lỗi từ máy chủ), onRetry (có thì hiện nút "Thử lại").
   kind: 'loading' dòng "Đang tải…" · 'empty' thẻ trống (icon, children = nút thêm) · 'error' lỗi tải dữ liệu ·
         'unreachable' không kết nối được máy chủ (apiUrl) · 'notConfigured' thiếu VITE_API_URL */
const ERR = {
  error: ['x', 'Không tải được dữ liệu'],
  unreachable: ['plug', 'Không kết nối được máy chủ'],
  notConfigured: ['sliders', 'Chưa cấu hình VITE_API_URL'],
}

export default function StatusView({ kind, title, message, onRetry, apiUrl, icon = 'layers', children }) {
  if (kind === 'loading') return <div className="qsc-loading">{message || 'Đang tải…'}</div>
  if (kind === 'empty') {
    return (
      <div className="qsc-state empty">
        <Icon name={icon} size={40} className="qsc-ico" />
        {title ? <h3>{title}</h3> : null}
        {message ? <p>{message}</p> : null}
        {children}
      </div>
    )
  }
  const [ic, head] = ERR[kind] || ERR.error
  const note = message || (kind === 'notConfigured' ? 'Đặt VITE_API_URL (địa chỉ máy chủ, không có dấu / ở cuối) trong .env rồi chạy lại Vite.' : '')
  return (
    <div className="qsc-state err" role="alert">
      <Icon name={ic} size={34} className="qsc-ico" />
      <h3>{title || head + (kind === 'unreachable' && apiUrl ? ' (' + apiUrl + ')' : '')}</h3>
      {note ? <p className="qsc-state-detail">{note}</p> : null}
      {onRetry ? <div className="qsc-state-actions"><button type="button" className="qsc-btn blue" onClick={onRetry}>Thử lại</button></div> : null}
      {children}
    </div>
  )
}
