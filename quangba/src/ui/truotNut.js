/* Khối đen trượt từ nút đang chọn cũ sang nút vừa chọn, ở thanh đầu trang, dải kiểu xem, dải lọc và hàng tab (nút đang chọn có class 'on').
   Nghe một chỗ cho cả website: không cần sửa từng trang. Lúc trượt, nút gắn data-truot (CSS ở base.css: nền trong suốt, khối đen vẽ bằng ::before) */
const NHOM = '.wb-nav, .wb-seg, .qs-ntk-seg, .qs-ntk-ptabs, .qs-pd-tabs, .qs-pd-spv, .qs-pd-nganh'
const nutOn = nhom => { const a = nhom.querySelectorAll('.on'); return a.length === 1 ? a[0] : null }
const dangTruot = new WeakMap()   // nhóm -> {nut, anim}: mỗi nhóm chỉ có một khối đen

/* Mục mới ngắn hơn mục cũ thì trình duyệt kéo khung cuộn lên, cả trang tụt xuống dưới tay người bấm: giữ trang cao vừa đủ cho chỗ đang xem.
   Người dùng cuộn lên tới đâu thì bỏ phần giữ tới đó, nên không để lại khoảng trống */
function giuCho(nut) {
  const khung = nut.closest('.wb-scroll'), trang = khung && nut.closest('.wb-panel')
  if (!trang) return
  const day_ = () => khung.scrollTop + khung.clientHeight + 1   // +1: clientHeight bị làm tròn, thiếu nửa px là trang tự trôi dần lên đầu
  let giu = khung.scrollTop > 0 ? day_() : 0
  if (trang.boGiu) trang.boGiu()
  if (!giu) return
  // qua biến --giu (base.css), không đặt thẳng min-height: trang đang ẩn phải co về 0
  const dat = () => trang.style.setProperty('--giu', giu + 'px')
  const cuon = () => {
    if (trang.classList.contains('an')) return   // đang ở trang khác
    if (khung.scrollTop <= 0) { trang.boGiu(); return }
    const day = day_()
    if (day < giu) { giu = day; dat() }
  }
  trang.boGiu = () => { khung.removeEventListener('scroll', cuon); khung.style.overflowAnchor = ''; trang.style.removeProperty('--giu'); trang.boGiu = null }
  dat()
  khung.style.overflowAnchor = 'none'   // Chrome neo theo nội dung cũ, đang ở đáy thì tự cuộn khi nội dung đổi
  khung.addEventListener('scroll', cuon, { passive: true })
}

/* trả nền đen về nút ngay lập tức (tắt transition đúng một nhịp), không thì nút nhạt đi rồi mới đen lại */
function goTruot(nut) {
  nut.style.transition = 'none'
  delete nut.dataset.truot
  void getComputedStyle(nut).backgroundColor
  nut.style.transition = ''
}

/* Khung (px màn hình) của khối đen lúc này: đang trượt dở thì lấy đúng chỗ nó đang ở */
function khungDen(nut) {
  const r = nut.getBoundingClientRect(), o = { left: r.left, top: r.top, width: r.width, height: r.height }
  if (nut.dataset.truot === undefined) return o
  const z = r.width / nut.offsetWidth || 1, s = getComputedStyle(nut, '::before'), m = new DOMMatrix(s.transform === 'none' ? '' : s.transform)
  return { left: r.left + m.e * z, top: r.top + m.f * z, width: parseFloat(s.width) * z || r.width, height: parseFloat(s.height) * z || r.height }
}

document.addEventListener('click', e => {
  const nut = e.target.closest && e.target.closest('button, a')
  if (!nut) return
  const nhom = nut.closest('.qs-ntk-kvbox') || nut.closest(NHOM)
  if (nhom || nut.closest('.wb-head, .qs-ntk-top')) giuCho(nut)
  const cu = nhom && nutOn(nhom); if (!cu || cu === nut) return
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const tu = khungDen(cu), goc = nhom.getBoundingClientRect()
  requestAnimationFrame(() => {
    const moi = nhom.isConnected && nutOn(nhom)
    if (!moi || moi === cu || !moi.animate) return
    const truoc = dangTruot.get(nhom)
    if (truoc) { dangTruot.delete(nhom); goTruot(truoc.nut); truoc.anim.cancel() }
    goTruot(cu)   // nút cũ bỏ nền đen ngay, để nhạt dần thì thấy hai khối
    moi.dataset.truot = ''   // gắn trước khi đo: nút thôi co (:active) nên số đo đúng cỡ thật
    const den = moi.getBoundingClientRect(), z = den.width / moi.offsetWidth || 1   // z: vùng thu phóng, đổi px màn hình về px của nút
    const g = nhom.getBoundingClientRect(), dx = tu.left - goc.left - (den.left - g.left), dy = tu.top - goc.top - (den.top - g.top)   // so theo hàng nút: hàng có xê dịch thì khối đen đi cùng
    moi.style.setProperty('--truot-v', moi.clientLeft + 'px')   // ::before tính từ trong viền
    const anim = moi.animate([
      { transform: `translate(${dx / z}px, ${dy / z}px)`, width: tu.width / z + 'px', height: tu.height / z + 'px' },
      { transform: 'none', width: den.width / z + 'px', height: den.height / z + 'px' },
    ], { duration: 320, easing: 'cubic-bezier(.3, .8, .3, 1)', pseudoElement: '::before' })
    const ban = { nut: moi, anim }
    dangTruot.set(nhom, ban)
    const xong = () => { if (dangTruot.get(nhom) !== ban) return; dangTruot.delete(nhom); goTruot(moi) }
    anim.finished.then(xong, xong)
  })
}, true)
