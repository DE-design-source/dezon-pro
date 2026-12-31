/* Phân trang dạng nút viên: 1 2 3 … N. Props: page, pages, onGo(n) */
export default function WbPager({ page, pages, onGo }) {
  if (pages <= 1) return null
  const near = new Set([1, pages, page - 1, page, page + 1, ...(page <= 2 ? [2, 3] : []), ...(page >= pages - 1 ? [pages - 1, pages - 2] : [])])
  const ns = [...near].filter(n => n >= 1 && n <= pages).sort((a, b) => a - b)
  return (
    <nav className="wb-pager" aria-label="Phân trang">
      {ns.map((n, i) => [
        i > 0 && n - ns[i - 1] > 1 ? <span key={'g' + n} className="gap">…</span> : null,
        <button type="button" key={n} className={'wb-btn' + (n === page ? ' ink' : '')} aria-label={'Trang ' + n} aria-current={n === page ? 'page' : undefined} onClick={() => onGo(n)}>{n}</button>,
      ])}
    </nav>
  )
}
