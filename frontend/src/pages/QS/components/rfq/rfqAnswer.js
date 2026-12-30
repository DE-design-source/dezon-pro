/* Phần nhà cung cấp đổi so với yêu cầu đã gửi (N73): thêm dòng, đổi số lượng, không báo giá.
   Máy chủ chỉ trả các khoá này sau lần gửi báo giá đầu tiên; máy chủ cũ không có khoá thì coi như không đổi. Bóc tách không đổi theo. */
export const isAdded = x => x.added === true
export const isExcluded = x => x.excluded === true
export const askedQty = x => (isAdded(x) ? null : x.sentQuantity == null ? x.quantity : x.sentQuantity)
export const qtyChanged = x => !isAdded(x) && !isExcluded(x) && Number(askedQty(x)) !== Number(x.quantity)
export const priceOf = x => (!x || isExcluded(x) || x.unitPrice == null ? null : Number(x.unitPrice))
export const missingOf = items => items.filter(x => !isExcluded(x) && x.unitPrice == null).length
/* Số lượng tối đa 3 số lẻ như máy chủ nhận (ptQty chỉ có 2, 1,001 và 1,002 sẽ trông giống nhau) */
export const qty = n => (Number(n) || 0).toLocaleString('vi-VN', { maximumFractionDigits: 3 })

/* Câu tóm tắt: thêm n dòng, đổi số lượng m dòng, không báo giá k dòng; không đổi gì thì '' */
export function diffText(items) {
  const n = items.filter(isAdded).length, m = items.filter(qtyChanged).length, k = items.filter(isExcluded).length
  return [n && 'thêm ' + n + ' dòng', m && 'đổi số lượng ' + m + ' dòng', k && 'không báo giá ' + k + ' dòng'].filter(Boolean).join(', ')
}
/* Dòng nhà cung cấp thêm luôn đứng cuối, giữ thứ tự */
export const addedLast = items => items.filter(x => !isAdded(x)).concat(items.filter(isAdded))
/* Dòng của bên gửi theo mã dòng gốc: Map(khoá -> dòng). Dòng không có mã thì đứng riêng (k = thứ tự nhà cung cấp), không ghép với ai */
export const byLine = (items, k) => new Map(items.filter(x => !isAdded(x)).map((x, i) => [x.lineId ? 'd' + x.lineId : 'x' + k + '_' + i, x]))
