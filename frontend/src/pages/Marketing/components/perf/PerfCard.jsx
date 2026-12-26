/* Thẻ có thanh tiêu đề như thẻ quản trị của tab QS (.qsa-card). actions = nút bên phải tiêu đề; note = dòng chú thích ở chân thẻ */
import Icon from '../../../../components/ui/Icon'

export default function PerfCard({ icon, title, actions, note, children }) {
  return (
    <section className="mk-card mk-perf-card">
      <div className="mk-perf-card-h">
        <span className="mk-perf-card-ic"><Icon name={icon} size={14} /></span>
        <h2>{title}</h2>
        {actions}
      </div>
      <div className="mk-scroll">{children}</div>
      {note && <p className="mk-perf-note">{note}</p>}
    </section>
  )
}
