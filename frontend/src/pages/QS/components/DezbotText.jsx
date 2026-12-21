import { memo } from 'react'
import { safeUrl_ } from '../lib/format'
import { API_BASE } from '../api/http'

/* Chữ trả lời của Dezbot: markdown gọn (Gemini) -> phần tử React, không dùng HTML từ máy chủ.
   Hỗ trợ: # tiêu đề, **đậm**, *nghiêng* / _nghiêng_, ***đậm nghiêng***, `mã`, [liên kết](https://...), danh sách - * • + và 1. / 1)
   (lồng 1 cấp), bảng | a | b |, khối ``` mã ```, > trích dẫn, --- vạch ngăn, xuống đoạn.
   Số tiền dạng 24.229.300 đ không bị ngắt dòng giữa chừng. mdPlain: bản chữ sạch để sao chép.
   Mọi regex chạy trên 1 dòng và không lồng lượng từ chồng nhau, để câu trả lời dài / lạ không làm treo tab. */

const HEAD = /^(#{1,6})\s+(.*)$/                 // trên dòng đã trim
const HR = /^([-*_])(?:[ \t]*\1){2,}$/           // trên dòng đã trim
const BULLET = /^(\s*)[-*•+]\s+(.*)$/
const NUM = /^(\s*)(\d{1,3})[.)]\s+(.*)$/
const FENCE = /^(```|~~~)/
const TSEP = /^:?-+:?$/
const NUMCELL = /^[-+]?[\d.,\s%]+(?:đ|₫|VNĐ|VND)?$/u
/* `mã` | [chữ](url) | ***đậm nghiêng*** | **đậm** | __đậm__ | *nghiêng* | _nghiêng_
   (không bắt dấu * của phép nhân "2 * 3" hay tên_có_gạch / __ten__ dính chữ; nội dung **…** không vượt qua ** kế tiếp) */
const INLINE = /`([^`\n]+)`|\[([^\]\n]+)\]\(([^()\s]+)\)|\*\*\*(?=[^\s*])([^*\n]*?[^\s*])\*\*\*|\*\*(?=\S)((?:[^*\n]|\*(?!\*))+?)(?<=\S)\*\*|(?<![\p{L}\p{N}_])__(?=\S)((?:[^_\n]|_(?!_))+?)(?<=\S)__(?![\p{L}\p{N}_])|\*(?=[^\s*])([^*\n]*?[^\s*]|[^\s*])\*(?!\*)|(?<![\p{L}\p{N}_])_(?=[^\s_])([^_\n]*?[^\s_]|[^\s_])_(?![\p{L}\p{N}_])/gu
const MONEY = /\d{1,3}(?:\.\d{3})+(?:,\d+)?(?:\s?(?:đ|₫|VNĐ|VND)(?![\p{L}]))?/gu

const indentOf = s => s.replace(/\t/g, '    ').length
/* chỉ mở liên kết http(s) đã qua safeUrl_, và chỉ tới chính trang này / máy chủ API: liên kết ra ngoài do câu trả lời tự viết
   (có thể bị dữ liệu chèn chỉ dẫn) có thể mang dữ liệu đi khi bấm, nên hiện thành chữ thường */
const hostOf = u => { try { return new URL(u, window.location.href).host } catch { return '' } }
const linkOf = u => {
  const s = safeUrl_(u)
  if (!/^https?:\/\//i.test(s)) return ''
  const h = hostOf(s)
  return h && (h === window.location.host || h === hostOf(API_BASE || window.location.href)) ? s : ''
}

/* Chữ thường: bỏ ** lẻ còn sót, bọc số tiền để không ngắt dòng */
function plain(s, key) {
  const t = s.replace(/\*{2,}/g, '')
  const out = []
  let last = 0
  for (const m of t.matchAll(MONEY)) {
    if (m.index > last) out.push(t.slice(last, m.index))
    out.push(<span key={key + 'n' + m.index} className={/\d\s?\D+$/.test(m[0]) ? 'qs-ai-num money' : 'qs-ai-num'}>{m[0]}</span>)
    last = m.index + m[0].length
  }
  if (last < t.length) out.push(t.slice(last))
  return out
}

function inline(s, key = 'i', codeMap = null, onLocateProduct = null) {
  const out = []
  let last = 0
  for (const m of s.matchAll(INLINE)) {
    if (m.index > last) out.push(...plain(s.slice(last, m.index), key + last))
    const k = key + '-' + m.index
    if (m[1] != null) {
      const sp = onLocateProduct && codeMap ? codeMap.get(m[1].trim().toLowerCase()) : null
      if (sp) {
        out.push(
          <button
            key={k}
            type="button"
            className="qs-ai-sp-code"
            title={'Đi tới sản phẩm ' + (sp.ten || sp.ma || m[1])}
            onClick={() => onLocateProduct(sp)}
          >
            {m[1]}
          </button>,
        )
      } else {
        out.push(<code key={k} className={m[1].length <= 32 ? 'nw' : undefined}>{m[1]}</code>)   // mã ngắn không gãy giữa chừng
      }
    } else if (m[2] != null) {
      const href = linkOf(m[3])
      out.push(href ? <a key={k} href={href} target="_blank" rel="noopener noreferrer">{inline(m[2], k, codeMap, onLocateProduct)}</a> : <span key={k}>{inline(m[2], k, codeMap, onLocateProduct)}</span>)
    } else if (m[4] != null) out.push(<strong key={k}><em>{inline(m[4], k, codeMap, onLocateProduct)}</em></strong>)
    else if (m[5] != null || m[6] != null) out.push(<strong key={k}>{inline(m[5] ?? m[6], k, codeMap, onLocateProduct)}</strong>)
    else out.push(<em key={k}>{inline(m[7] ?? m[8], k, codeMap, onLocateProduct)}</em>)
    last = m.index + m[0].length
  }
  if (last < s.length) out.push(...plain(s.slice(last), key + last))
  return out
}

/* Nhiều dòng trong 1 đoạn / 1 mục: nối bằng <br> */
function lines(arr, key, codeMap, onLocateProduct) {
  return arr.flatMap((l, i) => (i ? [<br key={key + 'br' + i} />, ...inline(l, key + i, codeMap, onLocateProduct)] : inline(l, key + i, codeMap, onLocateProduct)))
}

/* "## Tiêu đề ##" -> "Tiêu đề" (vòng lặp thay regex để không backtrack) */
function headText(s) {
  let e = s.length
  while (e > 0 && s[e - 1] === '#') e--
  return e < s.length && (e === 0 || s[e - 1] === ' ' || s[e - 1] === '\t') ? s.slice(0, e).trim() : s
}

/* "| a | b |" -> ['a', 'b'] (trên dòng đã trim) */
function cells(t) {
  let s = t
  if (s[0] === '|') s = s.slice(1)
  if (s.endsWith('|')) s = s.slice(0, -1)
  return s.split('|').map(x => x.trim())
}
const isSep = t => t.includes('-') && t.includes('|') && cells(t).every(c => TSEP.test(c))

function parse(text) {
  const src = String(text || '').replace(/\r\n?/g, '\n').split('\n')
  const blocks = []
  let para = null
  let list = null      // danh sách cấp 1 đang mở
  let gap = false      // vừa qua dòng trống
  const reset = () => { para = null; list = null; gap = false }
  for (let i = 0; i < src.length; i++) {
    const raw = src[i]
    const t = raw.trim()
    if (!t) { para = null; gap = true; continue }
    const ind = indentOf(/^\s*/.exec(raw)[0])
    const fence = FENCE.exec(t)
    if (fence) {
      const body = []
      let j = i + 1
      while (j < src.length && !src[j].trim().startsWith(fence[1])) body.push(src[j++])
      blocks.push({ type: 'code', text: body.join('\n').replace(/^\n+/, '').trimEnd() })
      i = j
      reset()
      continue
    }
    if (ind <= 3 && HR.test(t)) { reset(); blocks.push({ type: 'hr' }); continue }
    const h = ind <= 3 ? HEAD.exec(t) : null
    if (h) { reset(); blocks.push({ type: 'h', level: h[1].length, text: headText(h[2]) }); continue }
    if (t[0] === '|' && i + 1 < src.length && isSep(src[i + 1].trim())) {
      const head = cells(t)
      const aligns = cells(src[i + 1].trim()).map(c => (c.endsWith(':') ? (c[0] === ':' ? 'c' : 'r') : ''))
      const rows = []
      let j = i + 2
      while (j < src.length && src[j].trim()[0] === '|') rows.push(cells(src[j++].trim()))
      blocks.push({ type: 'table', head, aligns, rows })
      i = j - 1
      reset()
      continue
    }
    if (ind <= 3 && t[0] === '>') {
      const body = t.replace(/^>\s?/, '')
      const prev = blocks[blocks.length - 1]
      if (prev && prev.type === 'quote' && !gap) prev.lines.push(body)
      else blocks.push({ type: 'quote', lines: [body] })
      reset()
      continue
    }
    const b = BULLET.exec(raw)
    const n = b ? null : NUM.exec(raw)
    if (b || n) {
      para = null
      const ordered = !!n
      const body = b ? b[2] : n[3]
      if (list && ind >= list.indent + 2 && list.items.length) {
        const parent = list.items[list.items.length - 1]
        let child = parent.children[parent.children.length - 1]
        if (!child || child.ordered !== ordered) { child = { ordered, start: n ? Number(n[2]) : 1, items: [] }; parent.children.push(child) }
        child.items.push({ lines: [body], children: [] })
      } else if (list && list.ordered === ordered && ind < list.indent + 2) {
        list.items.push({ lines: [body], children: [] })
      } else {
        list = { type: 'list', ordered, start: n ? Number(n[2]) : 1, indent: ind, items: [{ lines: [body], children: [] }] }
        blocks.push(list)
      }
      gap = false
      continue
    }
    /* dòng thụt vào ngay dưới 1 mục danh sách: viết tiếp mục đó */
    if (list && (ind >= 2 || !gap)) {
      const top = list.items[list.items.length - 1]
      const child = top.children[top.children.length - 1]
      const target = child && ind >= list.indent + 4 ? child.items[child.items.length - 1] : top
      target.lines.push(t)
      gap = false
      continue
    }
    list = null
    if (para && !gap) para.lines.push(t)
    else { para = { type: 'p', lines: [t] }; blocks.push(para) }
    gap = false
  }
  return blocks
}

function List({ list, k, codeMap, onLocateProduct }) {
  const items = list.items.map((it, j) => (
    <li key={j}>
      {lines(it.lines, k + 'l' + j, codeMap, onLocateProduct)}
      {it.children.map((c, ci) => <List key={ci} list={c} k={k + 'c' + j + '-' + ci} codeMap={codeMap} onLocateProduct={onLocateProduct} />)}
    </li>
  ))
  return list.ordered ? <ol start={list.start}>{items}</ol> : <ul>{items}</ul>
}

/* Bảng nhỏ trong thẻ: đầu navy; cột số (hoặc khai --:) căn phải */
function Table({ b, k, codeMap, onLocateProduct }) {
  const cols = b.head.length
  const al = (j, txt) => b.aligns[j] || (NUMCELL.test(txt) && /\d/.test(txt) ? 'r' : '')
  return (
    <div className="qs-ai-md-tbl">
      <table>
        <thead><tr>{b.head.map((c, j) => <th key={j} className={b.aligns[j] || undefined}>{inline(c, k + 'h' + j, codeMap, onLocateProduct)}</th>)}</tr></thead>
        <tbody>
          {b.rows.map((r, ri) => (
            <tr key={ri}>
              {Array.from({ length: cols }, (_, j) => {
                const txt = r[j] || ''
                return <td key={j} className={al(j, txt) || undefined}>{inline(txt, k + 'r' + ri + 'c' + j, codeMap, onLocateProduct)}</td>
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

/* Ánh xạ mã SP duy nhất (không trùng) trong products để chip `mã` trong lời đáp cũng bấm nhảy tới sản phẩm */
function buildCodeMap(products) {
  if (!Array.isArray(products) || !products.length) return null
  const m = new Map()
  const dup = new Set()
  for (const p of products) {
    const code = String((p && p.ma) || '').trim().toLowerCase()
    if (!code) continue
    if (dup.has(code)) continue
    if (m.has(code)) { m.delete(code); dup.add(code) } else m.set(code, p)
  }
  return m.size ? m : null
}

function DezbotText({ text, products, onLocateProduct }) {
  const codeMap = onLocateProduct ? buildCodeMap(products) : null
  return (
    <div className="qs-ai-md">
      {parse(text).map((b, i) => {
        if (b.type === 'hr') return <hr key={i} />
        if (b.type === 'h') return <div key={i} className={'qs-ai-md-h' + (b.level <= 2 ? ' lg' : '')} role="heading" aria-level={Math.min(b.level + 2, 6)}>{inline(b.text, 'h' + i, codeMap, onLocateProduct)}</div>
        if (b.type === 'p') return <p key={i}>{lines(b.lines, 'p' + i, codeMap, onLocateProduct)}</p>
        if (b.type === 'code') return <pre key={i} className="qs-ai-md-pre">{b.text}</pre>
        if (b.type === 'quote') return <div key={i} className="qs-ai-md-quote">{lines(b.lines, 'q' + i, codeMap, onLocateProduct)}</div>
        if (b.type === 'table') return <Table key={i} b={b} k={'T' + i} codeMap={codeMap} onLocateProduct={onLocateProduct} />
        return <List key={i} list={b} k={'L' + i} codeMap={codeMap} onLocateProduct={onLocateProduct} />
      })}
    </div>
  )
}

/* chỉ vẽ lại khi chữ đổi (gõ ở ô nhập không parse lại các tin cũ) */
export default memo(DezbotText)

/* Bản chữ sạch để sao chép: bỏ dấu markdown, giữ gạch đầu dòng / số thứ tự, bảng tách cột bằng Tab */
export function mdPlain(text) {
  const strip = s => {
    let t = s
    for (let n = 0; n < 3; n++) t = t.replace(INLINE, (all, c, lt, lu, bi, b1, b2, i1, i2) => (lt != null ? lt + (linkOf(lu) ? ' (' + lu + ')' : '') : c ?? bi ?? b1 ?? b2 ?? i1 ?? i2))
    return t.replace(/\*{2,}/g, '')
  }
  const listText = (l, pad) => l.items.map((it, j) => {
    const mark = l.ordered ? (l.start + j) + '. ' : '- '
    const own = pad + mark + it.lines.map(strip).join('\n' + pad + ' '.repeat(mark.length))
    return [own, ...it.children.map(c => listText(c, pad + '  '))].join('\n')
  }).join('\n')
  return parse(text).map(b => {
    if (b.type === 'hr') return ''
    if (b.type === 'h') return strip(b.text)
    if (b.type === 'code') return b.text
    if (b.type === 'table') return [b.head, ...b.rows].map(r => r.map(strip).join('\t')).join('\n')
    if (b.type === 'list') return listText(b, '')
    return b.lines.map(strip).join('\n')
  }).filter(Boolean).join('\n\n').trim()
}
