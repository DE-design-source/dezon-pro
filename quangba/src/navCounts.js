import { useEffect, useSyncExternalStore } from 'react'

/* Số bản ghi trên thanh đầu trang: {dsntk, dsncc, dsduan, sanpham}. Các trang tải chậm (DezonPages) đếm rồi ghi vào đây; thiếu / null = chưa biết, không hiện 0 */
let counts = {}
const subs = new Set()
export function useSetNavCount(key, n) {
  useEffect(() => { if (counts[key] !== n) { counts = { ...counts, [key]: n }; subs.forEach(f => f()) } }, [key, n])
}
const subscribe = f => { subs.add(f); return () => subs.delete(f) }
export const useNavCounts = () => useSyncExternalStore(subscribe, () => counts)
