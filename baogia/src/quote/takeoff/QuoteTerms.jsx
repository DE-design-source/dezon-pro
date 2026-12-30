import Icon from '../../ui/Icon'
import DatePicker from '../../ui/DatePicker'
import { fmtDate } from '../../lib/format'
import ToolPop from './ToolPop'

const Field = ({ label, err, children }) => <label className="bgt-tf"><span>{label}</span>{children}{err && <small className="bgn-err">{err}</small>}</label>

/* Ô chữ dừng nhận ở mức tối đa: phải nói ra, không thì phần dán dư mất mà không ai biết */
const full = (v, max) => (String(v || '').length >= max ? 'Đã đủ ' + max + ' ký tự, phần vượt quá không được ghi' : '')

/* Bảng nhỏ "Điều khoản" của báo giá: VAT, thời gian giao hàng, hiệu lực, ghi chú chung. Props: anchor, form, vatErr, ro, set(khoá, giá trị), onClose */
export default function QuoteTerms({ anchor, form, vatErr, ro, set, onClose }) {
  const hint = t => (ro ? '' : t)
  return (
    <ToolPop anchor={anchor} width={440} className="bgt-bp bgt-terms" label="Điều khoản báo giá" onClose={onClose}>
      <div className="qsc-pop-h bgt-bp-h"><b>Điều khoản báo giá</b>
        <button type="button" className="qsc-x" title="Đóng" aria-label="Đóng điều khoản báo giá" onClick={onClose}><Icon name="x" size={11} /></button></div>
      <div className="bgt-tg">
        <Field label="VAT (%)" err={vatErr}><input value={form.vat} readOnly={ro} inputMode="decimal" placeholder={hint('VD: 8')} aria-invalid={!!vatErr} onChange={e => set('vat', e.target.value)} /></Field>
        {ro ? <Field label="Báo giá có hiệu lực đến"><input value={form.validUntil ? fmtDate(form.validUntil) : ''} readOnly /></Field>
          : <div className="bgt-tf"><span>Báo giá có hiệu lực đến</span><DatePicker value={form.validUntil} onChange={v => set('validUntil', v || '')} clearable ariaLabel="Báo giá có hiệu lực đến" /></div>}
      </div>
      <Field label="Thời gian giao hàng" err={!ro && full(form.deliveryNote, 500)}><input value={form.deliveryNote} readOnly={ro} maxLength={500} placeholder={hint('VD: 15 ngày từ khi đặt cọc')} onChange={e => set('deliveryNote', e.target.value)} /></Field>
      <Field label="Ghi chú chung" err={!ro && full(form.note, 2000)}><textarea rows={4} value={form.note} readOnly={ro} maxLength={2000} placeholder={hint('Điều kiện thanh toán, bảo hành, sản phẩm thay thế')} onChange={e => set('note', e.target.value)} /></Field>
    </ToolPop>
  )
}
