/* Công tắc "Cho dùng danh sách sản phẩm của Dezon": bước Chia sẻ Dezon của form công ty và hộp Chia sẻ Dezon mặc định (TypeShareDlg).
   note: câu phụ (mặc định nói về một công ty) */
export default function SpDezonSwitch({ share, onShare, disabled, note }) {
  return (
    <div className="qsco-share">
      <label className={`qsco-sw${share ? ' on' : ''}`}>
        <input type="checkbox" checked={share} disabled={disabled} onChange={e => onShare(e.target.checked)} />
        <span className="qsco-sw-b" />
        <span className="qsco-sw-t"><b>Cho dùng danh sách sản phẩm của Dezon</b>
          <i>{note || 'Công ty thấy thêm kho SP mẫu của Dezon (chỉ xem, không sửa/xoá được). Vẫn nhập được SP riêng.'}</i></span>
      </label>
    </div>
  )
}
