import { useMemo, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { qbNorm_ } from '../../lib/format'
import { supplierList, supplierKey, nccKey, nccList } from '../../lib/nccScope'
import './admin.css'
import '../congty/congty.css'

const NO_NCC = 'Chưa ghi NCC'
const nccLabel = v => (v === '' ? NO_NCC : v)

export { supplierList, supplierKey }

/* Ô tích cùng kiểu ma trận quyền (qsa-am-ck); nằm trong <label> nên bấm vào tên cũng đổi */
function Tick({ on, lock, label, onClick }) {
  return (
    <button type="button" className={`qsa-am-ck ${on ? 'on' : lock ? 'dis' : 'off'}`} role="checkbox" aria-checked={on ? 'true' : 'false'}
      aria-label={label} title={lock ? undefined : label} disabled={lock} onClick={onClick}>
      {on ? <QsIcon name="check" size={16} /> : null}
    </button>
  )
}

/* Khối "Giá theo nhà cung cấp" trong bước Phân quyền (N47): tài khoản chỉ thấy giá sản phẩm của các NCC được mở
   (luôn thấy giá sản phẩm do chính mình tạo). Props: st ({phase: idle|loading|ready|error, err, options, cap, noOpts}),
   all, sel (Set tên NCC, "" = Chưa ghi NCC), onAll(bool), onSel(Set), onRetry(), unlimited (đích là quản trị / super), note.
   cap ({all, suppliers}) = phạm vi của Admin phụ đang sửa: chỉ mở được trong phạm vi đó (máy chủ cũng chặn).
   moved: super đang chuyển tài khoản sang công ty khác (danh sách là của công ty cũ, không chọn ở bước này) */
export default function SupplierScope({ st, all, sel, onAll, onSel, seller = false, onSeller, selfOK = true, onSelfOK, onRetry, unlimited = false, moved = false, note = '' }) {
  const [q, setQ] = useState('')
  const opts = st.options || []
  // NCC đã lưu mà không còn sản phẩm nào vẫn hiện để bỏ được; "" luôn đứng đầu
  const list = useMemo(() => nccList(opts, sel), [opts, sel])
  const optKeys = useMemo(() => new Set(opts.map(nccKey)), [opts])
  const selKeys = useMemo(() => new Set([...(sel || [])].map(nccKey)), [sel])
  const isOn = v => selKeys.has(nccKey(v))
  const cap = st.cap
  const capSet = useMemo(() => new Set(((cap && cap.suppliers) || []).map(v => String(v).trim().toLowerCase())), [cap])
  const within = v => !cap || !!cap.all || capSet.has(String(v).trim().toLowerCase())
  const allLock = !!cap && !cap.all && !all
  const qn = qbNorm_(q.trim())
  const hits = list.filter(v => !qn || qbNorm_(nccLabel(v)).indexOf(qn) >= 0)
  const nSel = list.filter(isOn).length
  // bỏ chọn: bỏ mọi cách viết cùng khoá (tên đã lưu có thể khác hoa thường với tên trên sản phẩm)
  const drop = (n, v) => { const k = nccKey(v); [...n].forEach(x => { if (nccKey(x) === k) n.delete(x) }) }
  const flip = v => { const n = new Set(sel); if (isOn(v)) drop(n, v); else n.add(v); onSel(n) }
  const canPick = hits.filter(v => within(v) && !isOn(v))
  const pickAll = () => { const n = new Set(sel); canPick.forEach(v => n.add(v)); onSel(n) }
  const unpick = () => {
    if (!qn) { onSel(new Set()); return }
    const n = new Set(sel); hits.forEach(v => drop(n, v)); onSel(n)
  }

  return (
    <div className="qsa-sub qsa-ow qsa-ns">
      <div className="qsa-sub-h">Giá theo nhà cung cấp</div>
      <div className="qsa-ow-desc">Tài khoản luôn thấy giá sản phẩm do chính mình tạo. Chỉ thấy giá sản phẩm của các nhà cung cấp được mở dưới đây.</div>
      {note ? <div className="qsa-ow-desc">{note}</div> : null}
      {unlimited ? (
        <div className="qsa-am-note"><QsIcon name="eye" size={13} /><span>Không giới hạn: quản trị công ty và siêu quản trị viên thấy giá sản phẩm của mọi nhà cung cấp.</span></div>
      ) : moved ? (
        <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Đang chuyển sang công ty khác: danh sách nhà cung cấp là của công ty cũ nên chưa chọn ở bước này.
          Lưu xong, mở lại tài khoản để chọn nhà cung cấp của công ty mới.</span></div>
      ) : st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được giá theo nhà cung cấp: {st.err}
          <button type="button" className="qsa-btn sm" onClick={onRetry}>Thử lại</button></div>
      ) : st.phase !== 'ready' ? <div className="qsa-empty" style={{ padding: 14 }}>Đang tải…</div> : (
        <>
          {onSeller ? (
            <label className={`qsa-ck${seller ? ' on' : ''}`}>
              <Tick on={!!seller} label="Tài khoản nhà cung cấp" onClick={() => onSeller(!seller)} />
              Tài khoản nhà cung cấp: chỉ thấy sản phẩm, dự án của các nhà cung cấp được mở dưới đây
            </label>
          ) : null}
          {onSeller && seller && onSelfOK ? (
            <label className={`qsa-ck${selfOK ? ' on' : ''}`} style={{ marginLeft: 24 }}>
              <Tick on={!!selfOK} label="Tự duyệt sản phẩm của nhà cung cấp mình" onClick={() => onSelfOK(!selfOK)} />
              Tự duyệt sản phẩm của nhà cung cấp mình (chỉ sản phẩm của các nhà cung cấp được mở; dự án mới vẫn chờ nhân sự Dezon duyệt)
            </label>
          ) : null}
          {seller && all ? (
            <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Đang mở tất cả nhà cung cấp nên tài khoản vẫn thấy mọi sản phẩm. Bỏ "Tất cả" và chọn nhà cung cấp của tài khoản.</span></div>
          ) : null}
          <label className={`qsa-ck${all ? ' on' : ''}${allLock ? ' dis' : ''}`}
            title={allLock ? 'Bạn chưa được mở mọi nhà cung cấp nên không cấp được mục này' : undefined}>
            <Tick on={!!all} lock={allLock} label="Mở giá tất cả nhà cung cấp, kể cả nhà cung cấp thêm sau" onClick={() => onAll(!all)} />
            Tất cả nhà cung cấp (kể cả NCC thêm sau)
          </label>
          {all ? (
            <div className="qsa-am-note"><QsIcon name="eye" size={13} /><span>Tài khoản thấy giá sản phẩm của mọi nhà cung cấp, kể cả nhà cung cấp thêm sau này.</span></div>
          ) : st.noOpts ? (
            <div className="qsa-am-note"><QsIcon name="lock" size={13} /><span>Chưa mở nhà cung cấp nào: tài khoản chỉ thấy giá sản phẩm do chính mình tạo.
              Chọn từng nhà cung cấp sau khi tạo tài khoản (mở lại tài khoản để sửa).</span></div>
          ) : (
            <>
              <div className="qsa-ls-bar">
                <input className="qsa-ls-q" type="search" value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm nhà cung cấp…" autoComplete="off" />
                <span className={`qsco-cnt${nSel ? '' : ' zero'}`} title="Số nhà cung cấp được mở / tổng số">Đã mở {nSel}/{list.length}</span>
                <button type="button" className="qsco-all" disabled={!canPick.length} onClick={pickAll}>Chọn hết</button>
                <button type="button" className="qsco-all" disabled={!nSel} onClick={unpick}>Bỏ hết</button>
              </div>
              {!nSel ? <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Chưa mở nhà cung cấp nào: tài khoản chỉ thấy giá sản phẩm do chính mình tạo.</span></div> : null}
              <div className="qsa-ls-list" role="list">
                {!hits.length ? <div className="qsa-empty" style={{ padding: 14 }}>Không có nhà cung cấp nào khớp</div> : null}
                {hits.map(v => {
                  const on = isOn(v)
                  const lock = !on && !within(v)
                  return (
                    <label key={'n/' + v} className={`qsa-ns-i${on ? ' on' : ''}${lock ? ' dis' : ''}`} role="listitem"
                      title={lock ? 'Bạn chưa được mở nhà cung cấp này nên không cấp được' : undefined}>
                      <Tick on={on} lock={lock} label={'Mở giá nhà cung cấp ' + nccLabel(v)} onClick={() => flip(v)} />
                      <span className={`qsa-ns-nm${v === '' ? ' none' : ''}`}>{nccLabel(v)}</span>
                      {v !== '' && !optKeys.has(nccKey(v)) ? <i className="qsa-ns-tag" title="Không còn sản phẩm nào ghi nhà cung cấp này">không còn sản phẩm</i> : null}
                    </label>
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
