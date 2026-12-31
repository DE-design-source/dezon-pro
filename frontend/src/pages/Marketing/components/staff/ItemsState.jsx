/* Dòng đang tải / lỗi của bảng thiết bị, phần mềm khi chưa có dữ liệu (items = useMktItems) */
export default function ItemsState({ items, cols }) {
  return (
    <tr>
      <td colSpan={cols} className="mk-muted">
        {!items.error ? 'Đang tải…' : <>Không tải được: {items.error} <button type="button" className="mk-btn sm" onClick={items.reload}>Thử lại</button></>}
      </td>
    </tr>
  )
}

/* Tải lại ngầm bị lỗi: vẫn hiện số cũ và nói rõ */
export const staleNote = items => items.data && items.error && <span className="mk-late" role="status">Chưa cập nhật được, đang hiện số cũ: {items.error}</span>
