/* Mục nhỏ bị bỏ quyền (N21 cấp 4): tab còn quyền action nhưng mục bị bỏ (như ItemDenied ở máy chủ). Khác !qsItem ở chỗ tab
   không có quyền thì KHÔNG tính là mục bị bỏ: khối dùng chung nhiều tab (hộp Thông tin dự án mở từ Bóc tách...) giữ như cũ.
   itemOff dùng ngoài React; useItemOff() -> itemOff, vẽ lại khi quyền đổi. */
import { qsCan, qsItem, useQsItem } from '../../state/qsAccess'

export const itemOff = (tab, item, action = 'view') => qsCan(tab, action) && !qsItem(tab, item, action)
export function useItemOff() {
  useQsItem()
  return itemOff
}
