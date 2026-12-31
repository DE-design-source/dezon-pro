import { useEffect, useRef } from 'react'

export default function NewsDialog({ title, onClose, children, wide = false, focusContent = false, className = '' }) {
  const dialog = useRef(null)
  useEffect(() => {
    const element = dialog.current
    const previous = document.activeElement
    element.showModal()
    if (focusContent) element.querySelector('textarea')?.focus()
    return () => {
      element.close()
      if (previous?.isConnected) previous.focus()
    }
  }, [focusContent])

  return (
    <dialog
      ref={dialog}
      className={`db-compose-dialog${wide ? ' db-dialog-wide' : ''} ${className}`}
      aria-label={title}
      onCancel={event => { event.preventDefault(); onClose() }}
      onClick={event => {
        if (event.target !== event.currentTarget) return
        const { top, bottom, left, right } = event.currentTarget.getBoundingClientRect()
        if (event.clientX < left || event.clientX > right || event.clientY < top || event.clientY > bottom) onClose()
      }}
    >
      <header className="db-compose-header">
        <h2>{title}</h2>
        <button type="button" className="db-compose-close" onClick={onClose} aria-label={`Đóng ${title.toLowerCase()}`}>×</button>
      </header>
      {children}
    </dialog>
  )
}
