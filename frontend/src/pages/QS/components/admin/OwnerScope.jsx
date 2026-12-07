import { useEffect, useRef, useState } from 'react'
import QsIcon from '../common/QsIcon'
import SearchSelect from '../common/SearchSelect'
import { qsConfirm } from '../common/dialogs'
import { Cell, Na } from './AccessCats'
import './admin.css'

const SECURE_TIP = 'Số nhạy cảm'
// Mục dùng được cho quyền theo người tạo (tab qs/sanpham), như OWNER_ITEMS của máy chủ (module access).
// Chỉ dùng khi chưa có danh sách từ GET /users/:id/owner-access (đang tạo tài khoản mới)
export const OWNER_ITEMS = ['thumb', 'ma_sp', 'thuong_hieu', 'nha_cung_cap', 'hang_muc', 'dong_sp', 'nhom_sp', 'gia_ban_le', 'ck_dai_ly_pct', 'giaDaiLy',
  'gia_ban_bo_nguon', 'thongSo', 'dvt', 'trang_thai', 'ghi_chu', 'taiLieu', 'tinh_nang', 'ptDgnt', 'ptDg'].map(key => ({ module: 'qs', tab: 'sanpham', key }))
// Nút "Ẩn mọi giá"; PRICE3 suy ra được nhau nên máy chủ ẩn cả ba khi bỏ xem một
const PRICE_KEYS = ['gia_ban_le', 'gia_ban_bo_nguon', 'ck_dai_ly_pct', 'giaDaiLy', 'ptDgnt', 'ptDg']
const PRICE3 = ['gia_ban_le', 'ck_dai_ly_pct', 'giaDaiLy']

const actsOf = (denied, it) => {
  const a = denied && denied[it.module] && denied[it.module][it.tab] && denied[it.module][it.tab][it.key]
  return Array.isArray(a) ? a : []
}

/* Bỏ / trả 1 thao tác của 1 mục; bỏ Xem = bỏ cả Sửa (chỉ lưu "view"), trả Xem thì mục về được hết */
function setAct(denied, it, act, deny) {
  const next = JSON.parse(JSON.stringify(denied || {}))
  const m = next[it.module] = next[it.module] || {}
  const t = m[it.tab] = m[it.tab] || {}
  let a = Array.isArray(t[it.key]) ? t[it.key].slice() : []
  if (act === 'view') a = deny ? ['view'] : []
  else if (deny) { if (a.indexOf('edit') < 0) a.push('edit') } else a = a.filter(x => x !== 'edit')
  if (a.length) t[it.key] = a; else delete t[it.key]
  if (!Object.keys(t).length) delete m[it.tab]
  if (!Object.keys(m).length) delete next[it.module]
  return next
}

/* Dạng gửi lên máy chủ: chỉ thao tác view / edit (có view thì chỉ giữ view), bỏ người tạo không còn mục nào, sắp theo id */
export function cleanOwnerRules(rules) {
  const sk = o => Object.keys(o).sort()
  return (rules || []).map(r => {
    const d = {}
    const src = r.denied || {}
    sk(src).forEach(mk => sk(src[mk] || {}).forEach(tk => sk(src[mk][tk] || {}).forEach(ik => {
      const a = Array.isArray(src[mk][tk][ik]) ? src[mk][tk][ik] : []
      const v = a.indexOf('view') >= 0 ? ['view'] : a.indexOf('edit') >= 0 ? ['edit'] : null
      if (!v) return
      d[mk] = d[mk] || {}
      d[mk][tk] = d[mk][tk] || {}
      d[mk][tk][ik] = v
    })))
    return { ownerId: r.ownerId, denied: d }
  }).filter(r => Object.keys(r.denied).length).sort((a, b) => String(a.ownerId).localeCompare(String(b.ownerId)))
}
export const ownerRulesKey = rules => JSON.stringify(cleanOwnerRules(rules))

const countDenied = denied => cleanOwnerRules([{ ownerId: '', denied }]).reduce((n, r) =>
  n + Object.values(r.denied).reduce((x, m) => x + Object.values(m).reduce((y, t) => y + Object.keys(t).length, 0), 0), 0)

function metaOf(cat, it) {
  const m = cat && (cat.modules || []).find(x => x.key === it.module)
  const t = m && (m.tabs || []).find(x => x.key === it.tab)
  const c = t && (t.items || []).find(x => x.key === it.key)
  return { ...it, label: c ? c.label : it.key, group: c ? c.group || '' : '', actions: c ? c.actions || ['view'] : ['view', 'edit'], secure: c ? c.secure || '' : '' }
}
const userLabel = u => (u.hoTen ? u.hoTen + ' (' + u.username + ')' : u.username || String(u.id))
const ruleLabel = r => r.fullName || r.ownerName || String(r.ownerId)

/* Khối "Quyền theo người tạo" trong bước Phân quyền: mỗi người tạo (chủ dữ liệu) một khối, bỏ Xem / Sửa từng mục của tài khoản
   đang sửa trên sản phẩm, công tác do người đó tạo. Không có khối = không giới hạn thêm.
   Props: st ({phase: idle|loading|ready|error, err, items: [{module, tab, key}], cat}), rules ([{ownerId, ownerName, fullName, denied}]),
   onRules(next), onRetry(), owners (tài khoản cùng công ty chọn được: đã bỏ chính tài khoản này và super) */
export default function OwnerScope({ st, rules, onRules, onRetry, owners, note = '' }) {
  const [adding, setAdding] = useState(false)
  const [open, setOpen] = useState({})
  const inRef = useRef(null)
  useEffect(() => { if (adding && inRef.current) inRef.current.focus() }, [adding])
  const items = (st.items && st.items.length ? st.items : OWNER_ITEMS).map(it => metaOf(st.cat, it))
  const groups = []
  items.forEach(it => {
    let g = groups.find(x => x.label === it.group)
    if (!g) groups.push(g = { label: it.group, items: [] })
    g.items.push(it)
  })
  const priceIts = items.filter(it => PRICE_KEYS.indexOf(it.key) >= 0)
  const have = new Set((rules || []).map(r => String(r.ownerId)))
  const opts = (owners || []).filter(u => !have.has(String(u.id))).map(u => [String(u.id), userLabel(u)])
  const upd = (id, fn) => onRules(rules.map(r => (String(r.ownerId) === id ? { ...r, denied: fn(r.denied || {}) } : r)))
  const add = id => {
    const u = (owners || []).find(x => String(x.id) === String(id))
    setAdding(false)
    if (!u || have.has(String(u.id))) return
    onRules(rules.concat({ ownerId: u.id, ownerName: u.username || '', fullName: u.hoTen || '', denied: {} }))
    setOpen(o => ({ ...o, [String(u.id)]: true }))
  }
  async function remove(r) {
    const n = countDenied(r.denied)
    if (n && !await qsConfirm({ title: 'Bỏ giới hạn theo người tạo ' + ruleLabel(r) + '?',
      note: 'Tài khoản này sẽ xem / sửa lại được ' + n + ' mục trên sản phẩm, công tác do ' + ruleLabel(r) + ' tạo (áp dụng khi bấm Lưu).',
      ok: 'Bỏ giới hạn', nguyHiem: true })) return
    onRules(rules.filter(x => x !== r))
  }

  return (
    <div className="qsa-sub qsa-ow">
      <div className="qsa-sub-h">Quyền theo người tạo</div>
      <div className="qsa-ow-desc">Bỏ quyền xem / sửa các trường trên sản phẩm, công tác do tài khoản khác tạo</div>
      {note ? <div className="qsa-ow-desc">{note}</div> : null}
      {st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được quyền theo người tạo: {st.err}
          <button type="button" className="qsa-btn sm" onClick={onRetry}>Thử lại</button></div>
      ) : st.phase !== 'ready' ? <div className="qsa-empty" style={{ padding: 14 }}>Đang tải…</div> : (
        <>
          <div className="qsa-ow-bar">
            {adding ? (
              <>
                <SearchSelect value="" options={opts} onChange={add} allLabel={null} className="qsa-ow-pick" inRef={inRef}
                  placeholder="Chọn tài khoản cùng công ty - gõ để tìm" />
                <button type="button" className="qsa-btn sm" onClick={() => setAdding(false)}>Huỷ</button>
              </>
            ) : (
              <button type="button" className="qsa-btn sm" disabled={!opts.length} onClick={() => setAdding(true)}
                title={opts.length ? 'Chọn tài khoản tạo dữ liệu để bỏ bớt quyền xem / sửa' : 'Không còn tài khoản nào cùng công ty để thêm'}>
                <QsIcon name="plus" size={13} /> Thêm người tạo</button>
            )}
            {!adding && !opts.length ? <span className="qsa-ow-none">Không còn tài khoản nào cùng công ty để thêm.</span> : null}
          </div>
          {!rules.length ? (
            <div className="qsa-am-note"><QsIcon name="eye" size={13} /><span>Chưa giới hạn theo người tạo nào: tài khoản xem / sửa theo phân quyền ở trên.
              Bấm "Thêm người tạo" để bỏ quyền trên dữ liệu do một tài khoản tạo.</span></div>
          ) : (
            <div className="qsa-am-hint"><QsIcon name="lock" size={14} /><span>Ô đã tích là được phép; bỏ tích để ẩn (Xem) hoặc khoá (Sửa) mục đó trên dòng do người tạo này tạo.
              Bỏ xem một trong Giá bán lẻ, %Chiết khấu, Giá đại lý thì cả ba cùng bị ẩn (suy ra được nhau).</span></div>
          )}
          {rules.map(r => {
            const id = String(r.ownerId)
            const nm = ruleLabel(r)
            const isOpen = !!open[id]
            const denied = r.denied || {}
            const n = countDenied(denied)
            const p3 = items.some(it => PRICE3.indexOf(it.key) >= 0 && actsOf(denied, it).indexOf('view') >= 0)
            // không được sửa Giá đại lý thì máy chủ cũng không cho sửa Giá bán lẻ / %CK (hai cột sinh ra nó)
            const dlKhoa = items.some(it => it.key === 'giaDaiLy' && actsOf(denied, it).length > 0)
            const allPrice = priceIts.length > 0 && priceIts.every(it => actsOf(denied, it).indexOf('view') >= 0)
            return (
              <div key={id} className={`qsa-ow-blk${isOpen ? ' open' : ''}`}>
                <div className="qsa-ow-h">
                  <button type="button" className="qsa-ow-tg" aria-expanded={isOpen} title={(isOpen ? 'Thu gọn các mục của ' : 'Mở các mục của ') + nm}
                    onClick={() => setOpen(o => ({ ...o, [id]: !o[id] }))}>
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
                    <span className="qsa-ow-nm"><b>{nm}</b>{r.fullName && r.ownerName ? <i>@{r.ownerName}</i> : null}</span>
                    <i className={`qsa-am-n${n ? ' warn' : ''}`}>{n ? n + ' mục bị bỏ' : 'Chưa bỏ mục nào'}</i>
                  </button>
                  <button type="button" className="qsa-btn xs" disabled={allPrice || !priceIts.length}
                    title={allPrice ? 'Mọi giá đã ẩn' : 'Bỏ xem mọi giá (giá bán lẻ, chiết khấu, giá đại lý, đơn giá công tác) trên dữ liệu do ' + nm + ' tạo'}
                    onClick={() => upd(id, d => priceIts.reduce((acc, it) => setAct(acc, it, 'view', true), d))}>Ẩn mọi giá</button>
                  <button type="button" className="qsa-ow-x" title={'Bỏ giới hạn theo người tạo ' + nm} aria-label={'Bỏ giới hạn theo người tạo ' + nm}
                    onClick={() => remove(r)}><QsIcon name="trash" size={14} /></button>
                </div>
                {isOpen ? (
                  <div className="qsa-ow-tbl" role="table" aria-label={'Mục bị bỏ trên dữ liệu do ' + nm + ' tạo'}>
                    <div className="qsa-ow-row qsa-ow-head" role="row">
                      <span className="qsa-am-lbl" role="columnheader">Mục</span>
                      <span className="qsa-am-c" role="columnheader">Xem</span>
                      <span className="qsa-am-c" role="columnheader">Sửa</span>
                    </div>
                    {groups.map(g => [
                      g.label ? (
                        <div key={'g/' + g.label} className="qsa-ow-row qsa-ow-gr" role="row">
                          <span className="qsa-am-lbl" role="rowheader">{g.label}<em>{g.items.length} mục</em></span>
                        </div>
                      ) : null,
                    ].concat(g.items.map(it => {
                      const a = actsOf(denied, it)
                      const vOff = a.indexOf('view') >= 0
                      const eOff = vOff || a.indexOf('edit') >= 0
                      // ẩn / khoá theo nhóm giá: ô hiện đúng trạng thái thật (bỏ tích, khoá), bỏ ở chính mục gây ra
                      const byGrp = !vOff && p3 && PRICE3.indexOf(it.key) >= 0
                      const eGrp = !eOff && !byGrp && dlKhoa && (it.key === 'gia_ban_le' || it.key === 'ck_dai_ly_pct')
                      const tl = nm + ' > ' + it.label
                      return (
                        <div key={it.module + '/' + it.tab + '/' + it.key} className={`qsa-ow-row qsa-ow-it${vOff || byGrp ? ' hid' : ''}`} role="row">
                          <span className="qsa-am-lbl" role="rowheader"><span className="qsa-am-il">{it.label}</span>
                            {it.secure ? <i className="qsa-am-sec" title={SECURE_TIP}><QsIcon name="lock" size={12} /></i> : null}
                            {byGrp ? <i className="qsa-am-n warn" title="Đã bỏ xem một giá cùng nhóm nên giá này cũng bị ẩn">ẩn theo nhóm giá</i> : null}
                            {eGrp ? <i className="qsa-am-n warn" title="Đã bỏ sửa Giá đại lý nên giá này cũng không sửa được">khoá theo Giá đại lý</i> : null}</span>
                          <Cell st={byGrp ? 'dis' : vOff ? 'off' : 'on'} edit title={tl + ' · Xem' + (byGrp ? ' — đã bỏ xem một giá cùng nhóm' : '')}
                            onClick={() => upd(id, d => setAct(d, it, 'view', !vOff))} />
                          {it.actions.indexOf('edit') < 0 ? <Na /> : (
                            <Cell st={vOff || byGrp || eGrp ? 'dis' : eOff ? 'off' : 'on'} edit
                              title={tl + ' · Sửa' + (vOff ? ' — đã bỏ Xem' : byGrp ? ' — đã bỏ xem một giá cùng nhóm' : eGrp ? ' — đã bỏ sửa Giá đại lý' : '')}
                              onClick={() => upd(id, d => setAct(d, it, 'edit', !eOff))} />
                          )}
                        </div>
                      )
                    })))}
                  </div>
                ) : null}
              </div>
            )
          })}
        </>
      )}
    </div>
  )
}
