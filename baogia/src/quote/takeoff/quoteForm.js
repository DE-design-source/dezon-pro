import { qbNorm_ } from '../../lib/format.js'
import { priceText, pctText, qtyText, readPrice, readQty, readVat } from '../quoteModel.js'
import { lineKey } from './CatalogModel.js'
import { orderCols } from './gridModel.js'

/* Hàm thuần của biểu mẫu Bảng báo giá. d = yêu cầu máy chủ trả (GET /supplier-quotes/:id).
   form = {rows, groups, vat, deliveryNote, validUntil, note}; mỗi dòng của rows giữ chữ đang gõ (price, qty, note) và nội dung;
   groups = tên các nhóm vừa thêm, chưa chắc đã có dòng. Dòng added chưa lưu có id = null */

/* Nội dung của dòng tự thêm và số ký tự tối đa máy chủ nhận (contentCols ở quoterequests/supplier_lines.go) */
const MAX = { productCode: 200, productName: 500, brand: 200, description: 5000, dimensions: 2000, image: 2000, unit: 50, productType: 200, floor: 200, room: 200, drawingCode: 200, note: 500 }
export const CONTENT = Object.keys(MAX).filter(k => k !== 'note')
export const MAX_ADDED = 500
const EDITABLE = ['price', 'qty', 'note']
const text = v => String(v == null ? '' : v)
/* Ảnh trong danh mục có thể nhiều dòng; máy chủ chỉ nhận 1 ảnh trong kho hoặc link http(s) */
const oneImage = v => { const t = text(v).split('\n')[0].trim(); return /^(https?:\/\/|\/files\/|\/media\?)/i.test(t) && t.length <= MAX.image ? t : '' }

let seq = 0
export const newKey = () => 'n' + Date.now().toString(36) + '-' + (++seq)

function rowOf(x) {
  const added = !!x.added
  const r = { key: String(x.id), id: x.id, added, excluded: !added && !!x.excluded, price: priceText(x.unitPrice), qty: qtyText(x.quantity), note: text(x.note),
    specs: x.specs, sentPrice: x.sentPrice == null ? null : Number(x.sentPrice), sentQuantity: added ? null : Number(x.sentQuantity ?? x.quantity) || 0 }
  CONTENT.forEach(k => { r[k] = text(x[k]) })
  return r
}
export const formOf = d => ({ rows: d.items.map(rowOf), groups: [], vat: pctText(d.vatPct), deliveryNote: text(d.deliveryNote), validUntil: d.validUntil || '', note: text(d.note) })

/* Dòng nhà cung cấp tự thêm. line: các khoá CONTENT + quantity, unitPrice, note */
export function addedRow(line) {
  const r = { key: newKey(), id: null, added: true, excluded: false, price: priceText(line.unitPrice), qty: qtyText(line.quantity == null ? 1 : line.quantity), note: text(line.note),
    specs: undefined, sentPrice: null, sentQuantity: null }
  CONTENT.forEach(k => { r[k] = k === 'image' ? oneImage(line[k]) : text(line[k]) })
  return r
}

/* Số lượng của 1 dòng; dòng bên gửi để nguyên số gốc (kể cả 0) thì không báo lỗi */
function qtyOf(r) {
  const p = readQty(r.qty)
  return !r.added && p.v == null && text(r.qty).trim() === qtyText(r.sentQuantity) ? { v: r.sentQuantity, err: '' } : p
}

/* ---- So sánh: 1250000 và 1.250.000 là một ---- */
const priceKey = r => { const p = readPrice(r.price); return p.err ? 'sai:' + r.price : p.v }
const qtyKey = r => { const p = qtyOf(r); return p.err ? 'sai:' + r.qty : p.v }
const vatKey = v => { const p = readVat(v); return p.err ? 'sai:' + v : p.v }
const trim = v => text(v).trim()
const FIELDS = { price: ['Đơn giá', priceKey], qty: ['Số lượng', qtyKey], note: ['Ghi chú', r => trim(r.note)], excluded: ['Không báo giá', r => r.excluded] }
const CONTENT_FIELDS = Object.fromEntries(CONTENT.map(k => [k, ['Nội dung', r => trim(r[k])]]))
const fieldsOf = r => (r.added ? { ...FIELDS, ...CONTENT_FIELDS } : FIELDS)
const rowSig = r => JSON.stringify(Object.values(fieldsOf(r)).map(f => f[1](r)))
/* Thứ tự dòng không tính là thay đổi: chỉ nhớ ở máy người xem (rowOrder) */
const sig = f => JSON.stringify([f.rows.map(r => [r.key, rowSig(r)]).sort((a, b) => (a[0] < b[0] ? -1 : 1)), vatKey(f.vat), trim(f.deliveryNote), f.validUntil, trim(f.note)])
export const isDirty = (d, f) => sig(f) !== sig(formOf(d))

/* Bản trên máy chủ đổi từ old sang now trong lúc đang nhập f: phần người dùng đã sửa thì giữ, phần chưa đụng tới lấy theo bản mới (không thì
   lần lưu sau ghi đè nội dung người cùng công ty vừa lưu). -> {form, clash: tên các ô mà cả hai bên cùng sửa, khác nhau} */
export function mergeForm(old, f, now) {
  const base = formOf(old), next = formOf(now), clash = [], rows = []
  const baseBy = new Map(base.rows.map(r => [r.key, r])), mineBy = new Map(f.rows.map(r => [r.key, r]))
  const nameOf = (r, i) => trim(r.productName) || 'dòng ' + (i + 1)
  next.rows.forEach((n, i) => {
    const b = baseBy.get(n.key), m = mineBy.get(n.key)
    if (!b) { rows.push(n); return }   // người khác vừa thêm
    if (!m) {   // mình đã xoá dòng này
      if (rowSig(n) !== rowSig(b)) clash.push('Dòng đã xoá ' + nameOf(n, i))
      return
    }
    const r = { ...n }, names = new Set()
    Object.entries(fieldsOf(n)).forEach(([k, [label, key]]) => {
      if (key(m) === key(b)) return
      r[k] = m[k]
      if (key(n) !== key(b) && key(n) !== key(m)) names.add(label + ' ' + nameOf(n, i))
    })
    clash.push(...names)
    rows.push(r)
  })
  /* Dòng mình thêm: giữ. Đã có dòng giống hệt vừa xuất hiện trên máy chủ (lần lưu trước đã ghi mà trả lời bị mất) thì không thêm lần nữa */
  const fresh = next.rows.filter(r => r.added && !baseBy.has(r.key)).map(rowSig)
  const nextKeys = new Set(next.rows.map(r => r.key))
  f.rows.forEach((m, i) => {
    if (m.id == null) {
      const at = fresh.indexOf(rowSig(m))
      if (at >= 0) fresh.splice(at, 1); else rows.push(m)
    } else if (m.added && !nextKeys.has(m.key) && rowSig(m) !== rowSig(baseBy.get(m.key) || m)) {   // mình sửa, người khác xoá
      rows.push({ ...m, key: newKey(), id: null })
      clash.push('Dòng người khác đã xoá ' + nameOf(m, i))
    }
  })
  const pick = (k, key, name) => {
    if (key(f[k]) === key(base[k])) return next[k]
    if (key(next[k]) !== key(base[k]) && key(next[k]) !== key(f[k])) clash.push(name)
    return f[k]
  }
  return {
    form: { rows, groups: f.groups, vat: pick('vat', vatKey, 'VAT'), deliveryNote: pick('deliveryNote', trim, 'Thời gian giao hàng'),
      validUntil: pick('validUntil', trim, 'Báo giá có hiệu lực đến'), note: pick('note', trim, 'Ghi chú chung') },
    clash,
  }
}

/* ---- Nhóm dòng như bảng Bóc tách ----
   Có dòng ghi tầng hoặc người dùng vừa thêm tầng thì theo tầng, không thì theo loại sản phẩm của dòng bên gửi. Sản phẩm danh mục không ghi tầng nên
   thêm sản phẩm không làm cả bảng đổi cách nhóm */
export function groupField(rows, names = []) {
  const has = (list, k) => list.some(r => trim(r[k]))
  if (names.length || has(rows, 'floor')) return 'floor'
  return has(rows.filter(r => !r.added), 'productType') ? 'productType' : ''
}
export const groupKey = name => qbNorm_(trim(name).replace(/\s+/g, ' '))
export const ALL_KEY = '*'

/* rows (dòng của form hoặc của rowsOf) + names (nhóm vừa thêm) -> [{key, name, rows}]; nhóm chưa ghi luôn ở cuối */
export function groupsOf(rows, names = []) {
  const field = groupField(rows, names)
  if (!field) return [{ key: ALL_KEY, name: 'Sản phẩm', rows }]
  const by = new Map()
  const at = name => {
    const key = groupKey(name)
    if (!by.has(key)) by.set(key, { key, name: trim(name) || (field === 'floor' ? 'Chưa ghi tầng' : 'Chưa ghi loại'), rows: [] })
    return by.get(key)
  }
  rows.forEach(r => at(r[field]).rows.push(r))
  names.forEach(at)
  return [...by.values()].sort((a, b) => !a.key - !b.key)
}

/* Dòng đã tính của bảng, đúng thứ tự hiện; stt dạng "2.1" (nhóm.dòng). Dòng không đổi thì trả lại đúng object cũ để bảng khỏi vẽ lại */
const memo = new WeakMap()
/* Ô dài quá mức máy chủ nhận: giữ nguyên chữ và báo ở ô, không tự cắt. -> {khoá: câu lỗi} | null */
function longOf(r) {
  const bad = Object.keys(r.added ? MAX : { note: 1 }).filter(k => trim(r[k]).length > MAX[k])
  return bad.length ? Object.fromEntries(bad.map(k => [k, 'Dài ' + trim(r[k]).length + ' ký tự, tối đa ' + MAX[k]])) : null
}
function calc(r, stt) {
  const old = memo.get(r)
  if (old && old.stt === stt) return old
  const p = readPrice(r.price), q = qtyOf(r), { price, qty, ...rest } = r
  const row = { ...rest, qtyRaw: qty, priceRaw: price, quantity: q.v, price: p.v, amount: r.excluded || p.v == null || q.v == null ? null : Math.round(q.v * p.v),
    qtyErr: r.excluded ? '' : q.err, priceErr: r.excluded ? '' : p.err, nameErr: r.added && !trim(r.productName) ? 'Nhập tên sản phẩm' : '', long: longOf(r), stt }
  memo.set(r, row)
  return row
}
export function sheetOf(f) {
  const groups = groupsOf(f.rows, f.groups).map((g, i) => ({ ...g, rows: g.rows.map((r, j) => calc(r, (i + 1) + '.' + (j + 1))) }))
  return { groups, rows: groups.flatMap(g => g.rows) }
}
export const rowsOf = f => sheetOf(f).rows

/* Tổng tạm tính trên màn hình, cùng cách làm tròn với máy chủ (máy chủ tính lại khi lưu). rows = rowsOf(form) */
export function totals(rows, vatRaw) {
  const live = rows.filter(r => !r.excluded), vat = readVat(vatRaw)
  const count = k => live.filter(r => r[k]).length
  const subtotal = live.reduce((n, r) => n + (r.amount || 0), 0)
  const total = Math.round(subtotal * (1 + (vat.v || 0) / 100))
  return { subtotal, total, vatVnd: total - subtotal, vatErr: vat.err, vatPct: vat.v, itemCount: live.length, priced: live.filter(r => r.price != null).length,
    badPrice: count('priceErr'), badQty: count('qtyErr'), noName: count('nameErr'), tooLong: rows.filter(r => r.long).length,
    bad: rows.filter(r => r.priceErr || r.qtyErr || r.nameErr || r.long).length,
    added: rows.filter(r => r.added).length, excluded: rows.length - live.length, changedQty: live.filter(r => !r.added && r.quantity !== r.sentQuantity).length }
}

/* Body của PUT /supplier-quotes/:id */
export function bodyOf(d, f, submit) {
  const content = r => Object.fromEntries(CONTENT.map(k => [k, trim(r[k])]))
  const answer = r => ({ unitPrice: readPrice(r.price).v, note: trim(r.note) })
  const kept = new Set(f.rows.map(r => r.key))
  return {
    version: d.version, submit,
    items: f.rows.filter(r => r.id != null).map(r => {
      const q = qtyOf(r).v
      if (r.added) return { id: r.id, ...content(r), ...answer(r), quantity: q }
      return { id: r.id, ...answer(r), quantity: q === r.sentQuantity ? null : q, excluded: r.excluded }
    }),
    addedItems: f.rows.filter(r => r.id == null).map(r => ({ ...content(r), quantity: qtyOf(r).v, ...answer(r) })),
    removedItems: d.items.filter(x => x.added && !kept.has(String(x.id))).map(x => x.id),
    vatPct: readVat(f.vat).v, deliveryNote: trim(f.deliveryNote), validUntil: f.validUntil || null, note: trim(f.note),
  }
}

/* Dòng vừa thêm (key tạm) đã được máy chủ cấp mã: {key tạm: key mới} để giữ định dạng ô của người xem. Máy chủ ghi theo thứ tự gửi */
export function savedKeys(d, f, now) {
  const had = new Set(d.items.map(x => String(x.id))), mine = f.rows.filter(r => r.id == null)
  const fresh = now.items.filter(x => x.added && !had.has(String(x.id)))
  return fresh.length === mine.length ? Object.fromEntries(mine.map((r, i) => [r.key, String(fresh[i].id)])) : {}
}

/* ---- Thao tác trên biểu mẫu: trả form mới, không đổi gì thì trả lại chính nó ---- */
export function editRows(f, edits) {
  const by = new Map()
  edits.forEach(e => { if (!by.has(e.key)) by.set(e.key, []); by.get(e.key).push(e) })
  let hit = false
  const rows = f.rows.map(r => {
    const mine = by.get(r.key)
    if (!mine) return r
    let n = r
    mine.forEach(({ field, value }) => {
      if (r.excluded && field !== 'note') return
      if (!EDITABLE.includes(field) && !(r.added && CONTENT.includes(field))) return
      const v = field === 'qty' && !r.added && !trim(value) ? qtyText(r.sentQuantity) : text(value)   // xoá trắng số lượng = trở lại số bên gửi
      if (v !== n[field]) n = { ...n, [field]: v }
    })
    if (n !== r) hit = true
    return n
  })
  return hit ? { ...f, rows } : f
}

/* Bỏ dòng: dòng added xoá thật, dòng bên gửi thành "không báo giá" */
export function removeRows(f, keys) {
  const on = new Set(keys)
  if (!f.rows.some(r => on.has(r.key) && (r.added || !r.excluded))) return f
  return { ...f, rows: f.rows.filter(r => !(r.added && on.has(r.key))).map(r => (on.has(r.key) && !r.excluded ? { ...r, excluded: true } : r)) }
}
export function restoreRows(f, keys) {
  const on = new Set(keys)
  return f.rows.some(r => r.excluded && on.has(r.key)) ? { ...f, rows: f.rows.map(r => (r.excluded && on.has(r.key) ? { ...r, excluded: false } : r)) } : f
}

/* Thêm 1 dòng vào nhóm group (khoá nhóm; null = theo tầng / loại của chính nó; đang chia theo loại thì sản phẩm đã có loại giữ loại của nó).
   after = khoá dòng: đứng ngay dưới dòng đó, cùng nhóm với nó. join: đã có dòng added của cùng sản phẩm (lineKey: mã, tên, thông
   tin chính, thông số, vì các biến thể hay trùng mã; cùng loại sản phẩm) trong nhóm đó thì cộng số lượng.
   -> {form, key: dòng vừa thêm / vừa cộng, merged}; đủ 500 dòng added thì form giữ nguyên, key = '' */
export function addLine(f, line, group, join, after) {
  const groups = groupsOf(f.rows, f.groups), field = groupField(f.rows, f.groups)
  const g = group == null ? null : groups.find(x => x.key === group)
  const row = addedRow(line)
  const at = after == null ? -1 : f.rows.findIndex(r => r.key === after)
  if (at >= 0 && field) row[field] = f.rows[at][field]
  else if (g && (field === 'floor' || (field && !trim(row[field])))) row[field] = g.key ? g.name : ''
  const where = r => (field ? groupKey(r[field]) : ALL_KEY)
  const same = join && f.rows.find(r => r.added && lineKey(r) === lineKey(row) && where(r) === where(row) && groupKey(r.productType) === groupKey(row.productType))
  if (same) {
    const sum = Math.round(((qtyOf(same).v || 0) + (qtyOf(row).v || 0)) * 1000) / 1000
    return { form: editRows(f, [{ key: same.key, field: 'qty', value: qtyText(sum) }]), key: same.key, merged: true }
  }
  if (f.rows.filter(r => r.added).length >= MAX_ADDED) return { form: f, key: '', merged: false }
  return { form: { ...f, rows: at < 0 ? [...f.rows, row] : [...f.rows.slice(0, at + 1), row, ...f.rows.slice(at + 1)] }, key: row.key, merged: false }
}

/* Nhân bản: mỗi dòng của keys có một dòng added cùng nội dung, số lượng, đơn giá ngay dưới nó. Quá 500 dòng added thì không thêm dòng nào -> {form, n} */
export function copyRows(f, keys) {
  const on = new Set(keys), n = f.rows.filter(r => on.has(r.key)).length
  if (!n || f.rows.filter(r => r.added).length + n > MAX_ADDED) return { form: f, n: 0 }
  return { form: { ...f, rows: f.rows.flatMap(r => (on.has(r.key) ? [r, { ...addedRow(r), price: r.price, qty: r.qty }] : [r])) }, n }
}

/* Đổi chỗ dòng key: to = {key: dòng đích, before} hoặc {group: khoá nhóm} (xuống cuối nhóm đó). Dòng của bên gửi, và mọi dòng khi bảng chia theo loại,
   chỉ đổi thứ tự trong nhóm của nó -> {form, err} */
export function moveRow(f, key, to) {
  const src = f.rows.find(r => r.key === key), dst = f.rows.find(r => r.key === to.key), field = groupField(f.rows, f.groups)
  const g = groupsOf(f.rows, f.groups).find(x => (dst ? x.rows.includes(dst) : x.key === to.group))
  if (!src || !g || src === dst) return { form: f, err: '' }
  let row = src
  if (!g.rows.includes(src)) {
    if (field !== 'floor') return { form: f, err: 'Chỉ đổi thứ tự trong cùng loại sản phẩm' }
    if (!src.added) return { form: f, err: 'Dòng của bên gửi chỉ đổi thứ tự trong tầng của nó' }
    row = { ...src, floor: g.key ? g.name : '' }
  }
  const rows = f.rows.filter(r => r !== src), last = g.rows.filter(r => r !== src).pop()
  rows.splice(dst ? rows.indexOf(dst) + (to.before ? 0 : 1) : last ? rows.indexOf(last) + 1 : rows.length, 0, row)
  if (row === src && rows.every((r, i) => r === f.rows[i])) return { form: f, err: '' }
  /* Xếp các dòng liền theo nhóm: nhóm đứng theo dòng đầu tiên của nó, để xen kẽ thì kéo 1 dòng làm đảo thứ tự các tầng */
  const nth = new Map()
  groupsOf(f.rows, f.groups).forEach((x, i) => x.rows.forEach(r => nth.set(r.key, i)))
  nth.set(row.key, groupsOf(f.rows, f.groups).findIndex(x => x.key === g.key))
  return { form: { ...f, rows: rows.sort((a, b) => nth.get(a.key) - nth.get(b.key)) }, err: '' }
}

/* Đổi chỗ cả nhóm key tới chỗ nhóm to: kéo xuống thì đứng sau nó, kéo lên thì đứng trước. Nhóm trống và nhóm chưa ghi tên luôn ở cuối -> {form, err} */
export function moveGroup(f, key, to) {
  const list = groupsOf(f.rows, f.groups), a = list.findIndex(g => g.key === key), b = list.findIndex(g => g.key === to)
  if (a < 0 || b < 0 || a === b) return { form: f, err: '' }
  if ([a, b].some(i => !list[i].key || !list[i].rows.length)) return { form: f, err: 'Nhóm trống hoặc chưa ghi tên luôn ở cuối bảng' }
  list.splice(b, 0, ...list.splice(a, 1))
  return { form: { ...f, rows: list.flatMap(g => g.rows) }, err: '' }
}

/* Máy chủ xếp dòng thêm sau dòng của bên gửi và không lưu thứ tự người dùng kéo / chèn, nên thứ tự khác mặc định được nhớ ở cách xem (view.rows).
   rowOrder: khoá các dòng theo thứ tự đang có, [] = đúng thứ tự mặc định. orderRows: xếp lại theo thứ tự đã nhớ */
export function rowOrder(d, f) {
  const keys = f.rows.map(r => r.key), on = new Set(keys), saved = d.items.map(x => String(x.id)).filter(k => on.has(k)), had = new Set(saved)
  const base = [...saved, ...keys.filter(k => !had.has(k))]
  return base.every((k, i) => k === keys[i]) ? [] : keys
}
export const orderRows = (f, keys) => (keys.length ? { ...f, rows: orderCols(f.rows, keys) } : f)

/* Thêm nhóm trống; trùng tên thì chọn nhóm đang có. -> {form, key} */
export function addGroup(f, name) {
  const key = groupKey(name)
  if (!key) return { form: f, key: '' }
  if (groupField(f.rows, f.groups) === 'floor' && groupsOf(f.rows, f.groups).some(g => g.key === key)) return { form: f, key }
  return { form: { ...f, groups: [...f.groups, trim(name).replace(/\s+/g, ' ')] }, key }
}
