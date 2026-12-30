import { useEffect, useLayoutEffect, useRef } from 'react'
import Icon from '../../ui/Icon'
import CatalogIcon from './CatalogIcon'
import ToolPop from './ToolPop'

const pad2 = n => String(n).padStart(2, '0')

/* Chọn hạng mục như ô Hạng mục của Bóc tách: cả cây kèm số dòng đang có. Chọn xong bảng và danh mục chỉ còn hạng mục đó.
   Props: nodes (nodeModel.nodeList), node, total (số dòng của cả báo giá), onPick(node), onAdd() (thiếu = không có nút Thêm hạng mục) */
export default function NodePop({ anchor, nodes, node, total, onPick, onAdd, onClose }) {
  const list = useRef(null)
  useLayoutEffect(() => { const on = list.current.querySelector('.on'); if (on) list.current.scrollTop = on.offsetTop - list.current.clientHeight / 2 }, [])
  /* Mở ra thì tiêu điểm vào mục đang chọn (phím lên / xuống để đổi), đóng thì về lại nút mở */
  useEffect(() => {
    const box = list.current
    const cur = box.querySelector('.on') || box.firstChild
    cur.focus({ preventScroll: true })
    return () => { const a = document.activeElement; if (!a || a === document.body || box.contains(a)) anchor.focus({ preventScroll: true }) }
  }, [anchor])
  const onKey = e => {
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key], all = [...list.current.children], to = step && all[all.indexOf(document.activeElement) + step]
    if (step) e.preventDefault()
    if (to) to.focus()
  }
  const item = (code, name, level, count) => (
    <button type="button" key={code || '*'} className={'l' + level + (code === node ? ' on' : '')} aria-current={code === node || undefined} onClick={() => { onPick(code); onClose() }}>
      <i className="rd" /><span className="t">{name}</span><span className={'n' + (count ? ' has' : '')}>[{pad2(count)}]</span>
    </button>
  )
  return (
    <ToolPop anchor={anchor} width={400} className="bgt-bp bgt-tree" label="Chọn hạng mục" onClose={onClose}>
      <div className="qsc-pop-h bgt-bp-h"><b>Chọn hạng mục</b>
        <button type="button" className="qsc-x" title="Đóng" aria-label="Đóng chọn hạng mục" onClick={onClose}><Icon name="x" size={11} /></button></div>
      <div className="bgt-tree-l" ref={list} onKeyDown={onKey}>
        {item('', 'Tất cả hạng mục', 1, total)}
        {nodes.map(n => item(n.code, n.custom ? n.name : n.code + '. ' + n.name, n.level, n.count))}
      </div>
      {onAdd && <button type="button" className="bgt-tree-add" onClick={() => { onClose(); onAdd() }}><CatalogIcon name="plus" size={13} />Thêm hạng mục</button>}
    </ToolPop>
  )
}
