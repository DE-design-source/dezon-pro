/* Thẻ có thanh tiêu đề như thẻ quản trị của tab QS (.qsa-card), dùng trong vùng .mk-qs. actions = nút bên phải tiêu đề; note = dòng chú thích ở chân thẻ */
import Icon from '../../../components/ui/Icon'
import './card.css'

export default function MktCard({ icon, title, actions, note, children }) {
  return (
    <section className="mk-card mk-card-box">
      <div className="mk-card-h">
        <span className="mk-card-ic"><Icon name={icon} size={14} /></span>
        <h2>{title}</h2>
        {actions}
      </div>
      <div className="mk-scroll">{children}</div>
      {note && <p className="mk-card-note">{note}</p>}
    </section>
  )
}
