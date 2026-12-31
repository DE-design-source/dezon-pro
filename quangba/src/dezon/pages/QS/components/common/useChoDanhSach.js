import { useLayoutEffect, useRef } from 'react'

const khung_ = () => document.querySelector('.wb-scroll')

/* Danh sách và trang chi tiết dùng chung một khung cuộn: mở chi tiết thì về đầu trang, đóng thì trả danh sách về chỗ đang xem.
   khoa: mục đang mở ('' = đang ở danh sách). Trả về nho(): gọi ngay trước khi mở, lúc danh sách còn trên màn hình */
export function useChoDanhSach(khoa) {
  const cho = useRef(0)
  const truoc = useRef(khoa)
  useLayoutEffect(() => {
    if (truoc.current === khoa) return
    truoc.current = khoa
    const sc = khung_(); if (!sc) return
    const trang = sc.querySelector(':scope > .wb-panel:not(.an)')
    if (trang && trang.boGiu) trang.boGiu()   // phần giữ chỗ của ui/truotNut.js thuộc nội dung cũ
    sc.scrollTop = khoa ? 0 : cho.current
    if (!khoa) cho.current = 0
  }, [khoa])
  return () => { const sc = khung_(); if (!truoc.current && sc) cho.current = sc.scrollTop }
}
