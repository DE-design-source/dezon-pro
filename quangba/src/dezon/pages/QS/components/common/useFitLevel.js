import { useLayoutEffect } from 'react'

/* Co giao diện theo chỗ trống THẬT (không đoán mốc px, không phụ thuộc mức thu phóng / cỡ chữ):
   gán data-fit = 0, 1, ... max lên phần tử ref, lấy mức nhỏ nhất mà chính nó và các phần tử con khớp `sel` hết tràn chữ
   (scrollWidth > clientWidth). CSS theo [data-fit="n"] quyết định mỗi mức gọn đi thế nào (mức sau gọn hơn mức trước).
   Đo lại khi phần tử đổi kích thước, nội dung bên trong đổi (kể cả nội dung portal vào) hoặc font nạp xong.
   Đỡ tốn layout: đo từ mức đang có (tràn thì tăng, vừa thì thử lùi) thay vì từ 0; phần tử đang ẩn (panel display:none) thì bỏ qua,
   hiện lại thì ResizeObserver báo và đo; ResizeObserver báo mà kích thước không đổi so với lần đo trước (thường do chính lần đo) thì thôi. */
export function useFitLevel(ref, max, sel, deps = []) {
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return undefined
    let raf = 0, shown = true, w = -1, h = -1
    const over = () => [el, ...el.querySelectorAll(sel)].some(n => n.offsetParent !== null && n.scrollWidth > n.clientWidth + 1)
    const set = n => { const v = String(n); if (el.dataset.fit !== v) el.dataset.fit = v }
    const fit = () => {
      raf = 0
      if (!el.getClientRects().length) { shown = false; return }
      shown = true
      let n = Math.min(Number(el.dataset.fit) || 0, max)
      set(n)
      if (over()) {
        while (n < max) { set(++n); if (!over()) break }
      } else {
        while (n > 0) { set(n - 1); if (over()) { set(n); break } n-- }
      }
      w = el.clientWidth; h = el.clientHeight
    }
    const later = () => { if (!raf && shown) raf = requestAnimationFrame(fit) }
    const ro = new ResizeObserver(entries => {
      const e = entries[entries.length - 1], b = e.borderBoxSize && e.borderBoxSize[0]
      const was = shown
      shown = b ? b.inlineSize > 0 || b.blockSize > 0 : e.contentRect.width > 0 || e.contentRect.height > 0
      if (shown && (!was || el.clientWidth !== w || el.clientHeight !== h)) later()
    })
    ro.observe(el)
    const mo = new MutationObserver(later)
    mo.observe(el, { childList: true, subtree: true, characterData: true })
    if (document.fonts) document.fonts.ready.then(later)
    fit()
    return () => { ro.disconnect(); mo.disconnect(); if (raf) cancelAnimationFrame(raf) }
  }, deps)   // eslint-disable-line react-hooks/exhaustive-deps
}
