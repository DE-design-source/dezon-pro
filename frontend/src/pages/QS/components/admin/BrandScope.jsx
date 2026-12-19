import { useMemo, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { qbNorm_ } from '../../lib/format'
import { LEVELS, LEVEL_LABEL, LEVEL_SHORT, brandNorm, brandLabel, brandList, levelOf, lvRank, capLevel } from '../../lib/brandScope'
import './admin.css'
import '../congty/congty.css'

const HINT = {
  hidden: 'Không thấy sản phẩm của thương hiệu',
  view: 'Thấy sản phẩm, ẩn giá',
  price: 'Thấy sản phẩm và giá',
}
const NO_CAP = 'Bạn chỉ được mức thấp hơn nên không cấp được mức này'

/* Dải 3 mức; lockOf(level) = true thì nút bị khoá */
function LevelSeg({ value, onPick, lockOf, short = false, label }) {
  return (
    <div className="qs-bd-seg qsa-bs-seg" role="radiogroup" aria-label={label}>
      {LEVELS.map(l => {
        const lock = l !== value && lockOf(l)
        return (
          <button key={l} type="button" role="radio" aria-checked={l === value ? 'true' : 'false'}
            className={`qsa-bs-${l}${l === value ? ' on' : ''}`} disabled={lock}
            title={lock ? NO_CAP : HINT[l]} onClick={() => { if (l !== value) onPick(l) }}>
            {short ? LEVEL_SHORT[l] : LEVEL_LABEL[l]}
          </button>
        )
      })}
    </div>
  )
}

/* Khối "Thương hiệu được xem" trong bước Phân quyền: mức mặc định (áp cho thương hiệu không đặt riêng, kể cả thương hiệu thêm sau)
   + mức riêng từng thương hiệu. Tài khoản luôn thấy cả giá sản phẩm do chính mình tạo.
   Props: st ({phase: idle|loading|ready|error, err, options, cap, noOpts, def0, map0}), def, map ({khoá: {name, level}}),
   onDef(level), onMap(map), onRetry(), unlimited (đích là quản trị / super), moved (super đang chuyển công ty), note.
   cap ({def, map}) = mức của Admin phụ đang sửa: không cấp được mức cao hơn, trừ mức tài khoản đang có (máy chủ cũng chặn) */
export default function BrandScope({ st, def, map, onDef, onMap, onRetry, unlimited = false, moved = false, note = '' }) {
  const [q, setQ] = useState('')
  const opts = st.options || []
  const cap = st.cap
  // gộp cả thương hiệu chỉ có trong mức của Admin phụ: máy chủ xét cả chúng khi lưu, phải có dòng để chỉnh / thấy cảnh báo
  const list = useMemo(() => brandList(opts, { ...(cap && cap.map), ...map }), [opts, map, cap])
  const optKeys = useMemo(() => new Set(opts.map(brandNorm)), [opts])
  const qn = qbNorm_(q.trim())
  const hits = list.filter(v => !qn || qbNorm_(brandLabel(v)).indexOf(qn) >= 0)
  const cnt = { hidden: 0, view: 0, price: 0 }
  list.forEach(v => { cnt[levelOf(def, map, v)]++ })
  const nOwn = Object.keys(map || {}).filter(k => map[k].level !== def).length
  // mức tài khoản đang có (lúc mở hộp) thì giữ được dù cao hơn mức của Admin phụ
  const over = (l, name) => !!cap && lvRank(l) > lvRank(capLevel(cap, name))
  const defLock = l => over(l, null) && l !== st.def0
  const rowLock = v => l => over(l, v) && l !== levelOf(st.def0, st.map0, v)
  const pick = (v, l) => {
    const n = { ...map }
    const k = brandNorm(v)
    if (l === def) delete n[k]
    else n[k] = { name: (n[k] && n[k].name) || v, level: l }
    onMap(n)
  }
  // giữ nguyên mức riêng: mục trùng mặc định mới tự hiện "theo mặc định" và không gửi khi lưu (bsBrands), đổi lại mặc định thì quay về
  const pickDef = l => onDef(l)

  return (
    <div className="qsa-sub qsa-ow qsa-bs">
      <div className="qsa-sub-h">Thương hiệu được xem</div>
      <div className="qsa-ow-desc">Ẩn: không thấy sản phẩm của thương hiệu. Thấy, không giá: thấy sản phẩm nhưng ẩn giá. Thấy, có giá: thấy cả giá.
        Tài khoản luôn thấy cả giá sản phẩm do chính mình tạo.</div>
      {note ? <div className="qsa-ow-desc">{note}</div> : null}
      {unlimited ? (
        <div className="qsa-am-note"><QsIcon name="eye" size={13} /><span>Không giới hạn: quản trị công ty và siêu quản trị viên thấy sản phẩm và giá của mọi thương hiệu.</span></div>
      ) : moved ? (
        <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Đang chuyển sang công ty khác: danh sách thương hiệu là của công ty cũ nên chưa chọn ở bước này.
          Lưu xong, mở lại tài khoản để chọn thương hiệu của công ty mới.</span></div>
      ) : st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được thương hiệu được xem: {st.err}
          <button type="button" className="qsa-btn sm" onClick={onRetry}>Thử lại</button></div>
      ) : st.phase !== 'ready' ? <div className="qsa-empty" style={{ padding: 14 }}>Đang tải…</div> : (
        <>
          <div className="qsa-bs-def">
            <span className="qsa-bs-def-l"><b>Mức mặc định</b><i>Áp cho thương hiệu không đặt riêng, kể cả thương hiệu thêm sau</i></span>
            <LevelSeg value={def} onPick={pickDef} lockOf={defLock} label="Mức mặc định" />
          </div>
          {def === 'hidden' ? (
            <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Mặc định Ẩn: tài khoản chỉ thấy sản phẩm của các thương hiệu được mở dưới đây,
              và chỉ thấy dự án do mình tạo hoặc có dùng thương hiệu được mở.</span></div>
          ) : null}
          {st.noOpts ? (
            <div className="qsa-am-note"><QsIcon name="lock" size={13} /><span>Chưa đọc được danh sách thương hiệu: đặt mức riêng từng thương hiệu sau khi tạo tài khoản (mở lại tài khoản để sửa).</span></div>
          ) : (
            <>
              <div className="qsa-ls-bar">
                <input className="qsa-ls-q" type="search" value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm thương hiệu…" autoComplete="off" />
                <span className="qsa-bs-cnt" title="Số thương hiệu theo từng mức">
                  {LEVELS.map(l => <span key={l} className={`qsa-bs-n qsa-bs-${l}`}>{LEVEL_SHORT[l]} <b>{cnt[l]}</b></span>)}
                </span>
                <button type="button" className="qsa-btn sm" disabled={!nOwn} onClick={() => onMap({})}
                  title="Bỏ mọi mức đặt riêng, mọi thương hiệu theo mức mặc định">Đặt tất cả về mặc định</button>
              </div>
              <div className="qsa-ls-list" role="list">
                {!hits.length ? <div className="qsa-empty" style={{ padding: 14 }}>Không có thương hiệu nào khớp</div> : null}
                {hits.map(v => {
                  const lv = levelOf(def, map, v)
                  const own = !!(map && map[brandNorm(v)]) && lv !== def
                  const warn = over(lv, v) && lv !== levelOf(st.def0, st.map0, v)
                  return (
                    <div key={'b/' + v} className={`qsa-bs-i${own ? ' own' : ''}`} role="listitem">
                      <span className={`qsa-bs-nm${v === '' ? ' none' : ''}`} title={brandLabel(v)}>{brandLabel(v)}</span>
                      {v !== '' && !optKeys.has(brandNorm(v)) ? <i className="qsa-ns-tag" title="Không còn sản phẩm nào ghi thương hiệu này">không còn sản phẩm</i> : null}
                      {!own ? <i className="qsa-bs-dft">theo mặc định</i> : null}
                      {warn ? <i className="qsa-bs-warn" title="Mức này cao hơn mức của bạn, máy chủ sẽ từ chối khi lưu"><QsIcon name="lock" size={11} /> vượt mức của bạn</i> : null}
                      <LevelSeg value={lv} onPick={l => pick(v, l)} lockOf={rowLock(v)} short label={'Mức xem thương hiệu ' + brandLabel(v)} />
                    </div>
                  )
                })}
              </div>
            </>
          )}
        </>
      )}
    </div>
  )
}
