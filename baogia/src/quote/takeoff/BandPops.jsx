import Icon from '../../ui/Icon'
import ToolPop from './ToolPop'

const Head = ({ title, note, onClose }) => (
  <div className="qsc-pop-h bgt-bp-h"><b>{title}</b>{note && <small>{note}</small>}
    <button type="button" className="qsc-x" title="Đóng" aria-label={'Đóng ' + title} onClick={onClose}><Icon name="x" size={11} /></button></div>
)

/* Ẩn / hiện cột. Props: cols (allCols), isOn(col), onToggle(col), onReset() = hiện đúng các cột của yêu cầu */
export function ColsPop({ anchor, cols, isOn, onToggle, onReset, onClose }) {
  const part = (title, list) => !!list.length && (
    <div className="bgt-cp">
      <span className="h">{title}</span>
      <div className="l">
        {list.map(c => (
          <button type="button" key={c.key} className={isOn(c) ? 'on' : ''} aria-pressed={isOn(c)} disabled={c.locked} title={c.locked ? 'Cột bắt buộc, không ẩn được' : undefined} onClick={() => onToggle(c)}>
            {isOn(c) && <Icon name={c.locked ? 'lock' : 'check'} size={11} stroke={c.locked ? 2 : 3} />}{c.label}
          </button>
        ))}
      </div>
    </div>
  )
  return (
    <ToolPop anchor={anchor} width={520} className="bgt-bp" label="Cột hiển thị" onClose={onClose}>
      <Head title="Cột hiển thị" onClose={onClose} />
      {part('Cột của yêu cầu', cols.filter(c => c.sent))}
      {part('Cột bên gửi không gửi, dùng cho dòng bạn thêm', cols.filter(c => !c.sent))}
      <div className="bgt-bp-f"><button type="button" className="qsc-btn" onClick={onReset}>Về cột của yêu cầu</button></div>
    </ToolPop>
  )
}

/* Lời nhắn và ghi chú của yêu cầu. notes = [[kiểu màu, icon, tiêu đề, nội dung]] */
export function NotesPop({ anchor, notes, onClose }) {
  return (
    <ToolPop anchor={anchor} width={440} className="bgt-bp" label="Lời nhắn và ghi chú" onClose={onClose}>
      <Head title="Lời nhắn và ghi chú" onClose={onClose} />
      <div className="bgt-np">
        {notes.map(([tone, icon, title, body]) => (
          <div key={title} className={'bgn-note ' + tone}><Icon name={icon} size={15} /><span><b>{title}</b>{body}</span></div>
        ))}
      </div>
    </ToolPop>
  )
}
