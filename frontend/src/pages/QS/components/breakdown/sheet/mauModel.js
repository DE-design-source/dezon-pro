/* Màu sơn của dòng Bóc tách (ngành Sơn nước - son2): nạp bảng màu hãng, ghi màu vào dòng, bật / tắt 4 cột màu.
   Hàm thuần (họ màu, HEX, chú thích) ở lib/paintColor.js. */
import { useSyncExternalStore } from 'react'
import * as api from '../../../api/qsApi'
import { getState, lineOf_ } from '../../../state/store'
import { updateLine } from '../../../state/qsGuard'
import { qbNorm_ } from '../../../lib/format.js'
import { spSon2_ } from '../../../lib/catalogFilters.js'
import { MAU_HO, MAU_KEYS, hsl, mauHo, hexOf, mauFromColor, lineMau, mauNode } from '../../../lib/paintColor.js'
import { qsToast as toast } from '../../common/dialogs'

export const MAU_HANG = 'Dulux'
const HO_IDX = {}
MAU_HO.forEach((h, i) => { HO_IDX[h[0]] = i })

/* Sản phẩm ngành Sơn nước, hoặc thêm vào đề mục Sơn nước -> mở bảng màu sau khi thêm; công tác sơn (thư viện công tác) thì không hỏi, vẫn cộng dồn như đề mục khác */
export const mauProduct = (p, node) => spSon2_(p) || (mauNode(node) && !(p && p.laCongTac))
/* Dòng chọn màu được: đã có màu, thuộc đề mục Sơn nước, hoặc sản phẩm của dòng thuộc ngành Sơn nước */
export const mauLineOk = (l, sp) => !!lineMau(l) || mauNode(l && l.nhom) || spSon2_(sp)
export const mauBrand = l => String((l && l.thuongHieu) || '').trim() || MAU_HANG

/* ---- Bảng màu theo hãng: nạp 1 lần / phiên, giữ trong bộ nhớ ---- */
const cache = new Map()
function prep(r, brand) {
  /* File màu của hãng có dòng cùng mã nhưng RGB khác để trống Hiệu ứng / Tên màu: lấy từ dòng cùng mã có điền (cùng 1 màu) */
  const ds = (r && r.colors) || []
  const cung = {}
  ds.forEach(x => { const k = String(x.code || '').trim(); if (!k) return
    const c = cung[k] || (cung[k] = {})
    if (!c.effect && x.effect) c.effect = x.effect
    if (!c.name && x.name) c.name = x.name })
  const colors = ds.map(x => {
    const c = cung[String(x.code || '').trim()] || {}
    const v = { ...x, effect: x.effect || c.effect || '', name: x.name || c.name || '', hex: hexOf(x) }
    const t = hsl(v.r, v.g, v.b)
    v.ho = mauHo(v.r, v.g, v.b); v.l = v.ho ? t.l : 0; v.h = v.ho ? t.h : 0   // thiếu RGB: ho = '', xếp cuối
    v.q = qbNorm_([v.code, v.name, v.effect].join(' '))
    return v
  })
  const hi = c => (c.ho in HO_IDX ? HO_IDX[c.ho] : MAU_HO.length)
  colors.sort((a, b) => (hi(a) - hi(b)) || (b.l - a.l) || (a.h - b.h))
  return { brand, colors, brands: Array.isArray(r && r.brands) ? r.brands.map(String) : [] }
}
export function loadPaintColors(brand) {
  const key = String(brand || '').trim().toLowerCase()
  if (!cache.has(key)) {
    cache.set(key, api.paintColors(brand).then(r => prep(r, brand)).catch(e => { cache.delete(key); throw e }))
  }
  return cache.get(key)
}

/* ---- Ghi màu vào dòng: extra gửi đủ các khoá đang có (máy chủ thay cả extra) ---- */
export function saveLineMau(id, color, hang) {
  const l = lineOf_(id)
  if (!l) return Promise.resolve(null)
  const ex = { ...(l.extra || {}) }
  if (color) ex.mau = mauFromColor(color, hang)
  else if (!ex.mau) return Promise.resolve(null)
  else delete ex.mau
  return updateLine(id, { extra: ex }).then(u => {
    if (u) toast(color ? 'Đã chọn màu ' + [ex.mau.ma, ex.mau.ten].filter(Boolean).join(' · ') + ' cho dòng ' + (l.ten || '') : 'Đã bỏ màu của dòng ' + (l.ten || ''))
    return u
  })
}

/* ---- Bật / tắt 4 cột màu: tách khỏi bộ cột chung. Ngữ cảnh 'son2' (đề mục có Sơn nước) mặc định hiện, 'khac' mặc định ẩn.
   Lưu trên máy theo tài khoản (localStorage qs_tkmau_<user>) ---- */
const DEF = { son2: true, khac: false }
/* Cột bật / tắt theo ngữ cảnh: 'son2' thêm các cột của file "sơn nước v2.xlsx" mà bộ cột chung mặc định ẩn.
   Bỏ "Key Product Info" (kpi) theo yêu cầu: cột này về bộ cột chung, mặc định ẩn, muốn xem thì bật ở Cột hiển thị */
const SON2_THEM = ['maBanVe', 'hmSp', 'maSP', 'ncc', 'moTa', 'kichThuoc']
export const ctxKeys = ctx => (ctx === 'son2' ? MAU_KEYS.concat(SON2_THEM) : MAU_KEYS)
const subs = new Set()
let S = null
let U = null
const userOf = () => String((getState().me && getState().me.username) || '').toLowerCase()
function load() {
  const u = userOf()
  if (S && U === u) return S
  U = u
  let v = null
  try { v = JSON.parse(localStorage.getItem('qs_tkmau_' + u) || 'null') } catch (e) { v = null }
  S = v && typeof v === 'object' ? v : {}
  return S
}
export function mauColsOn(ctx) {
  const s = load()[ctx] || {}
  const m = {}
  ctxKeys(ctx).forEach(k => { m[k] = k in s ? !!s[k] : !!DEF[ctx] })
  return m
}
export function setMauCols(ctx, patch) {
  const next = { ...mauColsOn(ctx), ...patch }
  S = { ...load(), [ctx]: next }
  try { localStorage.setItem('qs_tkmau_' + U, JSON.stringify(S)) } catch (e) { /* bỏ qua */ }
  subs.forEach(fn => fn())
}
function subscribe(fn) { subs.add(fn); return () => subs.delete(fn) }
export function useMauCols() { return useSyncExternalStore(subscribe, load, load) }
