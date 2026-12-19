import QsIcon from '../common/QsIcon'
import { CT_FEATURES } from '../admin/adminUtil'

/* Nội dung bước "Tính năng" (form Tạo / Sửa công ty, hộp Tính năng công ty mới ở Quản trị Dezon Pro): công tắc kho SP Dezon + danh sách phân hệ.
   share / onShare(bool): "Cho dùng danh sách sản phẩm của Dezon"; feats / setFeats: khoá phân hệ (setFeats nhận hàm cập nhật);
   bad: viền lỗi (chưa chọn phân hệ); disabled: chỉ xem; spNote: câu phụ của công tắc (mặc định nói về một công ty). */
export default function FeatureStep({ share, onShare, feats, setFeats, bad, disabled, spNote }) {
  const allOn = feats.length === CT_FEATURES.length
  return (
    <>
      <div className="qsco-share">
        <label className={`qsco-sw${share ? ' on' : ''}`}>
          <input type="checkbox" checked={share} disabled={disabled} onChange={e => onShare(e.target.checked)} />
          <span className="qsco-sw-b" />
          <span className="qsco-sw-t"><b>Cho dùng danh sách sản phẩm của Dezon</b>
            <i>{spNote || 'Công ty thấy thêm kho SP mẫu của Dezon (chỉ xem, không sửa/xoá được). Vẫn nhập được SP riêng.'}</i></span>
        </label>
      </div>
      <div className={`qsco-feat${bad ? ' bad' : ''}`}>
        <div className="qsco-feat-h">
          <span>Tính năng được dùng<em className="qsco-req">*</em></span>
          <span className={`qsco-cnt${feats.length ? '' : ' zero'}`}>{feats.length} / {CT_FEATURES.length}</span>
          <button type="button" className="qsco-all" disabled={disabled} onClick={() => setFeats(allOn ? [] : CT_FEATURES.map(x => x[0]))}>{allOn ? 'Bỏ hết' : 'Chọn hết'}</button>
        </div>
        <div className="qsco-feat-b">
          {CT_FEATURES.map(x => {
            const on = feats.indexOf(x[0]) >= 0
            return (
              <label key={x[0]} className={`qsco-fchk${on ? ' on' : ''}`} title={x[1]}>
                <input type="checkbox" checked={on} disabled={disabled} onChange={e => setFeats(p => (e.target.checked
                  ? CT_FEATURES.map(y => y[0]).filter(k => k === x[0] || p.indexOf(k) >= 0) : p.filter(k => k !== x[0])))} />
                <span className="qsco-fchk-box">{on ? <QsIcon name="check" size={11} /> : null}</span>
                <span className="qsco-fchk-t">{x[1]}</span>
              </label>
            )
          })}
        </div>
      </div>
    </>
  )
}
