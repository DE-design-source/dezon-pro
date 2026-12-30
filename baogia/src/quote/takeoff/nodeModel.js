/* Hạng mục của Bảng báo giá, theo cây hạng mục của Bóc tách (TREE). node = mã trong cây ("3.2.2"), hoặc chính tên của hạng mục tự thêm; '' = tất cả,
   NO_TYPE = các dòng chưa ghi loại. kinds = CatalogModel.typeCodes: loại chi tiết ("Đèn âm trần") -> mã trong cây */
import { TREE, chuanMuc_, nodeName } from '../../dezon/pages/QS/lib/tree.js'

const trim = v => String(v == null ? '' : v).trim().replace(/\s+/g, ' ')
const norm = v => trim(v).toLowerCase()
export const TREE_NODES = TREE.filter(t => t[0] !== 'X').map(([code, name, level]) => ({ code, name, level }))
const codes = new Set(TREE_NODES.map(n => n.code)), byName = new Map(TREE_NODES.map(n => [norm(n.name), n.code]))

export const NO_TYPE = '?'
export const isTree = node => codes.has(node)
export const titleOf = node => (node === NO_TYPE ? 'Chưa ghi hạng mục' : nodeName(node))
/* Ô Loại sản phẩm của 1 dòng -> node; '' = chưa ghi */
export const nodeOfType = (type, kinds) => byName.get(norm(chuanMuc_(trim(type)))) || (kinds && kinds.get(norm(type))) || trim(type)
/* code nằm trong node, kể cả mục con */
export const inNode = (code, node) => !node || (isTree(node) && isTree(code) ? code === node || code.startsWith(node + '.') : norm(code) === norm(node))
export const rowIn = (row, node, kinds) => !node || inNode(nodeOfType(row.productType, kinds) || NO_TYPE, node)

/* Danh sách để chọn: cả cây rồi tới các hạng mục tự thêm đang có dòng (và node đang chọn), dòng chưa ghi loại -> [{code, name, level, count, custom}] */
export function nodeList(rows, node, kinds) {
  const own = rows.map(r => nodeOfType(r.productType, kinds) || NO_TYPE), more = new Map()
  ;[...own, node].forEach(c => { if (c && !isTree(c) && !more.has(norm(c))) more.set(norm(c), { code: c, name: titleOf(c), level: 1, custom: true }) })
  return [...TREE_NODES, ...more.values()].map(n => ({ ...n, count: own.filter(c => inNode(c, n.code)).length }))
}
/* Tên vừa gõ -> node; trùng hạng mục tự thêm đang có (khác hoa thường) thì dùng lại đúng tên đó */
export function nodeNamed(name, rows, kinds) {
  const c = byName.get(norm(name)) || trim(name), had = nodeList(rows, '', kinds).find(n => n.custom && norm(n.code) === norm(c))
  return had ? had.code : c
}
