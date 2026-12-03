import { useMemo, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { qbNorm_ } from '../../lib/format'
import { STAGE_LABEL, DEPT_SHORT } from '../../../../data/kinhDoanhData'
import { fmtDateTime_ } from './adminUtil'
import './admin.css'
import '../congty/congty.css'

const SHOW_MAX = 300

/* Khối "Khách hàng được thấy" trong bước Phân quyền (N25): Tất cả khách | Chỉ khách được chọn.
   Props: st ({phase: loading|ready|error, leads, err, updatedAt, updatedBy}), restricted, sel (Set id dạng chuỗi),
   onRestricted(bool), onSel(Set), onRetry(), kdOn (tài khoản đang được cấp phân hệ Kinh doanh),
   allNote (thay dòng giải thích của "Tất cả khách", vd Admin tạo tài khoản mới: nhận phạm vi của người tạo),
   username / hoTen (tài khoản đang sửa: nút "Khách đang phụ trách" tích các khách có tài khoản này trong Nhân sự KD phụ trách) */
export default function LeadScope({ st, restricted, sel, onRestricted, onSel, onRetry, kdOn = true, allNote = '', username = '', hoTen = '' }) {
  const [q, setQ] = useState('')
  const [onlySel, setOnlySel] = useState(false)
  const leads = st.leads || []
  const sorted = useMemo(() => leads.slice().sort((a, b) => String(a.name || '').localeCompare(String(b.name || ''), 'vi')), [leads])
  const idx = useMemo(() => {
    const m = {}
    leads.forEach(l => { m[String(l.id)] = qbNorm_([l.name, l.phone, l.address].filter(Boolean).join(' ')) })
    return m
  }, [leads])
  const qn = qbNorm_(q.trim())
  const hits = sorted.filter(l => (!qn || idx[String(l.id)].indexOf(qn) >= 0) && (!onlySel || sel.has(String(l.id))))
  const nSel = leads.filter(l => sel.has(String(l.id))).length
  const flip = id => { const n = new Set(sel); if (n.has(id)) n.delete(id); else n.add(id); onSel(n) }
  const pickAll = () => { const n = new Set(sel); hits.forEach(l => n.add(String(l.id))); onSel(n) }
  // Phiếu IT #37: phạm vi theo khách phụ trách - dòng phụ trách có username thì so username, dòng chỉ có tên thì so họ tên
  const un = String(username || '').trim().toLowerCase()
  const hn = qbNorm_(String(hoTen || '').trim())
  const mine = useMemo(() => (!un && !hn) ? [] : leads.filter(l => (Array.isArray(l.assignees) ? l.assignees : []).some(x => {
    if (!x) return false
    const xu = String(x.username || '').trim().toLowerCase()
    return xu ? xu === un : !!hn && qbNorm_(String(x.name || '').trim()) === hn
  })), [leads, un, hn])
  const pickMine = () => { const n = new Set(sel); mine.forEach(l => n.add(String(l.id))); onSel(n) }
  const unpick = () => {
    if (!qn && !onlySel) { onSel(new Set()); return }
    const n = new Set(sel); hits.forEach(l => n.delete(String(l.id))); onSel(n)
  }

  return (
    <div className="qsa-sub qsa-ls">
      <div className="qsa-sub-h">Kinh doanh · Khách hàng được thấy{kdOn ? '' : ' (chưa cấp phân hệ Kinh doanh)'}</div>
      {st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được danh sách khách: {st.err}
          <button type="button" className="qsa-btn sm" onClick={onRetry}>Thử lại</button></div>
      ) : st.phase !== 'ready' ? <div className="qsa-empty" style={{ padding: 14 }}>Đang tải…</div> : (
        <>
          <div className="qsa-am-bar">
            <div className="qsco-seg qsa-am-mode" role="radiogroup">
              <button type="button" role="radio" aria-checked={!restricted} className={`qsco-seg-b${restricted ? '' : ' on'}`}
                onClick={() => { if (restricted) onRestricted(false) }}>Tất cả khách</button>
              <button type="button" role="radio" aria-checked={restricted} className={`qsco-seg-b${restricted ? ' on' : ''}`}
                onClick={() => { if (!restricted) onRestricted(true) }}>Chỉ khách được chọn</button>
            </div>
            {restricted ? <span className={`qsco-cnt${nSel ? '' : ' zero'}`} title="Số khách được chọn / tổng số khách">{nSel} / {leads.length} khách</span> : null}
          </div>
          {!restricted ? (
            <div className="qsa-am-note"><QsIcon name="eye" size={13} /><span>{allNote || 'Tài khoản thấy mọi khách hàng mà quyền Kinh doanh cho phép.'}</span></div>
          ) : (
            <>
              <div className="qsa-ls-bar">
                <input className="qsa-ls-q" type="search" value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm tên, SĐT, địa chỉ…" autoComplete="off" />
                <button type="button" className={`qsco-all${onlySel ? ' qsa-ls-on' : ''}`} aria-pressed={onlySel} onClick={() => setOnlySel(v => !v)}>Đã chọn</button>
                <button type="button" className="qsco-all" disabled={!mine.length} onClick={pickMine}
                  title="Tích các khách mà tài khoản này đang có trong Nhân sự KD phụ trách">Khách đang phụ trách ({mine.length})</button>
                <button type="button" className="qsco-all" disabled={!hits.length} onClick={pickAll}>Chọn hết</button>
                <button type="button" className="qsco-all" disabled={!nSel} onClick={unpick}>Bỏ chọn</button>
              </div>
              {!nSel ? <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Chưa chọn khách nào: tài khoản sẽ không thấy khách hàng nào trong Kinh doanh.</span></div> : null}
              <div className="qsa-ls-list" role="list">
                {!hits.length ? <div className="qsa-empty" style={{ padding: 14 }}>{leads.length ? 'Không có khách nào khớp' : 'Công ty chưa có khách hàng'}</div> : null}
                {hits.slice(0, SHOW_MAX).map(l => {
                  const id = String(l.id)
                  const on = sel.has(id)
                  return (
                    <label key={id} className={`qsa-ls-i${on ? ' on' : ''}`} role="listitem">
                      <input type="checkbox" checked={on} onChange={() => flip(id)} />
                      <span className="qsa-ls-nm" title={[l.name, l.address].filter(Boolean).join(' - ')}>{l.name || '(chưa có tên)'}</span>
                      <span className="qsa-ls-ph">{l.phone || ''}</span>
                      <span className="qsa-ls-st" title={STAGE_LABEL[l.stage] || l.stage || ''}>{STAGE_LABEL[l.stage] || l.stage || ''}</span>
                      <span className="qsa-ls-dp">{DEPT_SHORT[l.dept] || ''}</span>
                    </label>
                  )
                })}
                {hits.length > SHOW_MAX ? <div className="qsa-ls-more">Còn {hits.length - SHOW_MAX} khách nữa — gõ để tìm.</div> : null}
              </div>
            </>
          )}
          {st.updatedAt ? <i className="qsa-ls-upd">Cập nhật {fmtDateTime_(st.updatedAt)}{st.updatedBy ? ' bởi ' + st.updatedBy : ''}</i> : null}
        </>
      )}
    </div>
  )
}
