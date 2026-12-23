import { specsNow } from '../../api/specs'
import QsIcon from '../common/QsIcon'
import { checkRow, nganhLabel, rowEmpty, rowName } from './productEntry'
import './DezbotProductEntry.css'

const XEM = 5

/* Thẻ bảng nhập sản phẩm trong hội thoại: tóm tắt + nút mở bảng (DezbotProductEntry). Chưa ghi gì cho tới khi bấm Thêm trong bảng */
export default function DezbotProductForm({ form, onOpen }) {
  const specs = specsNow(), rows = form.rows.filter(r => !rowEmpty(r)), xong = form.st === 'xong'
  const loi = specs && form.loai ? rows.filter(r => checkRow(r, form.loai, specs).loi.length).length : 0
  return (
    <div className={'qs-ai-prop' + (xong ? ' done' : '')}>
      <div className="qs-ai-prop-head">
        <span className="qs-ai-prop-tag">Nhập sản phẩm</span>
        <span className="qs-ai-prop-title">{form.fileName || 'Sản phẩm mới'}</span>
        {!xong && <span className="qs-ai-prop-n">{nganhLabel(form.loai) || 'Chưa chọn ngành hàng'} · {rows.length || form.rows.length} sản phẩm</span>}
      </div>
      {!xong && rows.length > 0 && (
        <ul className="qs-ai-prop-list">
          {rows.slice(0, XEM).map(r => <li key={r.id}><span>{rowName(r) || 'Chưa có tên'}</span></li>)}
          {rows.length > XEM && <li><em>và {rows.length - XEM} sản phẩm khác</em></li>}
        </ul>
      )}
      {!xong && form.canhBao.length > 0 && <ul className="qs-ai-prop-warn">{form.canhBao.map(w => <li key={w}>{w}</li>)}</ul>}
      <div className="qs-ai-prop-foot">
        <span className={'qs-ai-prop-st' + (xong ? ' xong' : form.msg && form.st === 'cho' ? ' loi' : '')}>
          {xong && <QsIcon name="check" size={11} stroke={3} />} {xong ? 'Đã lưu ' + form.daThem + ' sản phẩm' : form.msg || (loi ? loi + ' sản phẩm cần bổ sung' : 'Chưa lưu')}
        </span>
        {!xong && <button type="button" className="qsc-btn blue" disabled={form.st === 'dang'} onClick={onOpen}>Mở bảng nhập</button>}
      </div>
    </div>
  )
}
