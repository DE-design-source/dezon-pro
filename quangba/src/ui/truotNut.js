/* Khối đen trượt từ nút đang chọn cũ sang nút vừa chọn, ở thanh đầu trang, dải kiểu xem, dải lọc và hàng tab (nút đang chọn có class 'on').
   Nghe một chỗ cho cả website: không cần sửa từng trang. Lúc trượt, nút gắn data-truot (CSS ở base.css: nền trong suốt, khối đen vẽ bằng ::before) */
const NHOM = '.wb-nav, .wb-seg, .qs-ntk-seg, .qs-ntk-ptabs, .qs-pd-tabs'
const nutOn = nhom => { const a = nhom.querySelectorAll('.on'); return a.length === 1 ? a[0] : null }

document.addEventListener('click', e => {
  const nut = e.target.closest && e.target.closest('button, a')
  const nhom = nut && (nut.closest('.qs-ntk-kvbox') || nut.closest(NHOM))
  if (!nhom || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const cu = nutOn(nhom); if (!cu || cu === nut) return
  const tu = cu.getBoundingClientRect()
  requestAnimationFrame(() => {
    const moi = nhom.isConnected && nutOn(nhom)
    if (!moi || moi === cu || !moi.animate) return
    const den = moi.getBoundingClientRect(), z = den.width / moi.offsetWidth || 1   // z: vùng thu phóng, đổi px màn hình về px của nút
    moi.dataset.truot = ''
    // trả nền đen về nút ngay lập tức (tắt transition đúng một nhịp), không thì nút nhạt đi rồi mới đen lại
    const xong = () => { moi.style.transition = 'none'; delete moi.dataset.truot; void getComputedStyle(moi).backgroundColor; moi.style.transition = '' }
    moi.animate([
      { transform: `translate(${(tu.left - den.left) / z}px, ${(tu.top - den.top) / z}px)`, width: tu.width / z + 'px', height: tu.height / z + 'px' },
      { transform: 'none', width: den.width / z + 'px', height: den.height / z + 'px' },
    ], { duration: 320, easing: 'cubic-bezier(.3, .8, .3, 1)', pseudoElement: '::before' }).finished.then(xong, xong)
  })
}, true)
