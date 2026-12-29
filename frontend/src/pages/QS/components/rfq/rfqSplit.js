/* Chia dòng cho từng nhà cung cấp trong một lần gửi (N73). split = {mã nhà cung cấp: {mã dòng: 1}}; một dòng gửi được cho nhiều nhà cung cấp.
   Nhà cung cấp không có dòng nào thì không nhận yêu cầu. */

/* Bật / tắt các dòng lineIds cho nhà cung cấp supId -> split mới; hết dòng thì bỏ hẳn nhà cung cấp */
export function setSplit(split, supId, lineIds, on) {
  const cur = { ...split[supId] }
  lineIds.forEach(id => { if (on) cur[id] = 1; else delete cur[id] })
  const out = { ...split }
  if (Object.keys(cur).length) out[supId] = cur
  else delete out[supId]
  return out
}

/* [{sup, lines}] sẽ gửi: theo thứ tự sups, dòng theo thứ tự trong dự án. canSend(dòng) = dòng gửi được (có số lượng) */
export function splitGroups(split, sups, lines, canSend) {
  return (sups || []).map(sup => ({ sup, lines: (lines || []).filter(l => split[sup.id] && split[sup.id][l.lineId] && canSend(l)) })).filter(g => g.lines.length)
}

/* {mã dòng: 'Tên A, Tên B'} từ kết quả splitGroups; dòng chưa chia cho ai thì không có khoá */
export function namesByLine(groups) {
  const m = {}
  groups.forEach(g => g.lines.forEach(l => { m[l.lineId] = (m[l.lineId] ? m[l.lineId] + ', ' : '') + g.sup.name }))
  return m
}
