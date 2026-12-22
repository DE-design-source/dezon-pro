import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { qbNorm_ } from '../../lib/format'
import { ctTypeTen } from '../../lib/companyTypes'
import DezonBrandTable, { CAP_TIP, Seg, placesBody, placesFrom, placesKey } from './DezonBrandTable'
import '../admin/admin.css'
import './congty.css'

/* Bước "Chia sẻ Dezon" của hộp sửa công ty (chỉ super): công ty này được XEM dữ liệu nào của công ty chính (Dezon).
   Máy chủ: GET / PUT /companies/:id/dezon-share (module access). Lưu cùng nút "Lưu thay đổi" của hộp (useDezonShare().save). */

const MODES = [['none', 'Không'], ['all', 'Tất cả'], ['selected', 'Chọn dự án']]
/* Nơi thấy dự án Dezon: khoá projectDash (mặc định tắt = chỉ Danh sách dự án) */
const PJ_NOI = [['list', 'Chỉ Danh sách dự án'], ['dash', 'Cả Bảng điều khiển']]
export const SHARE_PARTS = [
  ['gia', 'Giá bán', 'Giá bán, thành tiền bán, tổng bán'],
  ['von', 'Giá vốn / NCC', 'Giá vốn, giá NCC / đại lý, chiết khấu, lợi nhuận, % lợi nhuận'],
  ['khach', 'Khách hàng', 'Khách hàng, số điện thoại, địa chỉ, người liên hệ'],
  ['boc', 'Bóc tách', 'Bảng bóc tách / dòng hạng mục; tắt thì chỉ thấy thẻ thông tin dự án'],
  ['anh', 'Ảnh dự án', 'Ảnh của dự án'],
  ['taiLieu', 'Tài liệu', 'Tài liệu BOQ, file đính kèm'],
]
const PART_DEF = { gia: true, von: false, khach: false, boc: true, anh: true, taiLieu: true }

/* share của máy chủ -> giá trị sửa {projects, codes, parts, dash, pl: {ncc, sanpham, boc: {def, map: {khoá brandNorm: {name, level}}}}} */
export function fromServer(s) {
  const parts = {}
  SHARE_PARTS.forEach(([k]) => { parts[k] = s.parts && typeof s.parts[k] === 'boolean' ? s.parts[k] : PART_DEF[k] })
  return {
    projects: MODES.some(m => m[0] === s.projects) ? s.projects : 'none',
    codes: Array.isArray(s.projectCodes) ? s.projectCodes.map(String) : [],
    parts, dash: s.projectDash === true, pl: placesFrom(s),
  }
}

/* Thân PUT: gửi đủ khoá; brandNoi đủ 3 nơi (mức bằng mặc định của nơi không gửi, máy chủ cũng bỏ) */
export function toBody(v) {
  return { projects: v.projects, projectCodes: v.codes.slice(), parts: { ...v.parts }, projectDash: !!v.dash, ...placesBody(v.pl) }
}

/* So theo mức hiệu lực từng nơi: thân cũ chưa có brandNoi và thân mới tương đương cho cùng khoá */
export const keyOf = v => JSON.stringify([v.projects, v.codes.slice().sort(), SHARE_PARTS.map(([k]) => !!v.parts[k]), !!v.dash, placesKey(v.pl)])

/* Trạng thái + lưu của bước Chia sẻ Dezon. on = super đang sửa công ty có sẵn. st.isMain: công ty chính (không chia sẻ cho chính nó).
   st.ceiling: trần theo loại công ty (Quản trị Dezon Pro, cùng dạng giá trị sửa; null = không có trần), st.typeKey: loại của công ty.
   save() trả '' hoặc đuôi câu báo lỗi (như savePq của CongTyForm); không đổi thì không gửi. */
export function useDezonShare(id, on) {
  const [st, setSt] = useState({ phase: on ? 'loading' : 'off', err: '', isMain: false, projects: [], brands: [], key0: '', ceiling: null, typeKey: '' })
  const [val, setVal] = useState(null)
  const [seq, setSeq] = useState(0)
  useEffect(() => {
    if (!on || id == null) { setSt(s => ({ ...s, phase: 'off' })); return undefined }
    const ac = new AbortController()
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    api.getDezonShare(id, ac.signal).then(r => {
      const v = r && r.share ? fromServer(r.share) : null
      const o = (r && r.options) || {}
      setSt({
        phase: 'ready', err: '', isMain: !!(r && r.isMain),
        projects: Array.isArray(o.projects) ? o.projects : [], brands: Array.isArray(o.brands) ? o.brands.map(String) : [],
        key0: v ? keyOf(v) : '',
        ceiling: r && r.ceiling && typeof r.ceiling === 'object' ? fromServer(r.ceiling) : null,
        typeKey: r && r.typeKey ? String(r.typeKey) : '',
      })
      setVal(v)
    }, e => { if (!isAbort(e)) setSt(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => ac.abort()
  }, [id, on, seq])
  const dirty = st.phase === 'ready' && !!val && keyOf(val) !== st.key0
  async function save() {
    if (!dirty) return ''
    try {
      const r = await api.setDezonShare(id, toBody(val))
      if (r) { const v = fromServer(r); setVal(v); setSt(s => ({ ...s, key0: keyOf(v) })) }
      return ''
    } catch (e) { return ' — chưa lưu được chia sẻ dữ liệu Dezon: ' + e.message }
  }
  return { st, val, setVal, dirty, save, retry: () => setSeq(x => x + 1) }
}

/* Chế độ "mặc định" (hộp Chia sẻ Dezon mặc định của Quản trị Dezon Pro, bước Chia sẻ Dezon khi tạo công ty): không gắn công ty,
   không đọc / ghi chia sẻ của công ty nào. on = đang dùng (false: không tải). Giá trị nạp bằng reset(thân PUT | null = mặc định của máy chủ),
   lấy ra bằng body() (bỏ mã dự án không còn là dự án Dezon, PUT dezon-share báo 400 với mã lạ); dirty so với lần reset gần nhất.
   Danh sách dự án / thương hiệu Dezon: GET /dezon-share/options. Trả cùng dạng useDezonShare. */
export function useDezonShareDef(on) {
  const [st, setSt] = useState({ phase: on ? 'loading' : 'off', err: '', isMain: false, projects: [], brands: [] })
  const [val, setVal] = useState(null)
  const [key0, setKey0] = useState('')
  const [seq, setSeq] = useState(0)
  useEffect(() => {
    if (!on) { setSt(s => ({ ...s, phase: 'off' })); return undefined }
    const ac = new AbortController()
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    api.getDezonShareOptions(ac.signal).then(o => setSt({
      phase: 'ready', err: '', isMain: false,
      projects: o && Array.isArray(o.projects) ? o.projects : [], brands: o && Array.isArray(o.brands) ? o.brands.map(String) : [],
    }), e => { if (!isAbort(e)) setSt(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => ac.abort()
  }, [on, seq])
  const reset = body => { const v = fromServer(body && typeof body === 'object' ? body : {}); setVal(v); setKey0(keyOf(v)) }
  const dirty = !!val && keyOf(val) !== key0
  const body = () => {
    if (!val) return null
    if (st.phase !== 'ready') return toBody(val)
    const known = new Set(st.projects.map(p => String(p.maDA)))
    return toBody({ ...val, codes: val.codes.filter(c => known.has(c)) })
  }
  return { st, val, setVal, dirty, reset, body, retry: () => setSeq(x => x + 1) }
}

/* Props: dz = useDezonShare(...) hoặc useDezonShareDef(...), spOn = công ty đang bật "Cho dùng danh sách sản phẩm của Dezon" (công tắc ở đầu bước này);
   def = chế độ mặc định theo loại công ty (chỉ đổi câu chữ: nói về công ty loại đang chọn, không phải một công ty) */
export default function DezonShareSection({ dz, spOn, def }) {
  const { st, val, setVal, retry } = dz
  const [pq, setPq] = useState('')
  const [onlySel, setOnlySel] = useState(false)
  if (st.phase === 'error') return <StatusView kind="error" title="Không tải được chia sẻ dữ liệu Dezon" message={st.err} onRetry={retry} />
  if (st.phase !== 'ready' || !val) return <StatusView kind="loading" />

  const upd = p => setVal(v => ({ ...v, ...p }))
  /* Trần theo loại (chỉ chế độ công ty): hiện giá trị hiệu lực = min(đang sửa, trần), khoá lựa chọn vượt trần; không tự sửa giá trị đang sửa */
  const cap = !def && st.ceiling ? st.ceiling : null
  const capCodes = cap && cap.projects === 'selected' ? new Set(cap.codes) : null
  const pjMode = !cap || cap.projects === 'all' ? val.projects : cap.projects === 'none' || val.projects === 'none' ? 'none' : 'selected'
  const pjOff = !cap ? null : cap.projects === 'none' ? new Set(['all', 'selected']) : cap.projects === 'selected' ? new Set(['all']) : null
  const baseCodes = val.projects === 'all' && capCodes ? cap.codes : val.codes
  const sel = new Set(capCodes ? baseCodes.filter(c => capCodes.has(c)) : baseCodes)
  const pjOk = code => !capCodes || capCodes.has(code)
  const known = new Set(st.projects.map(p => String(p.maDA)))
  const pqn = qbNorm_(pq.trim())
  const pjHits = st.projects.filter(p => (!onlySel || sel.has(String(p.maDA)))
    && (!pqn || qbNorm_(String(p.ten || '') + ' ' + String(p.maDA)).indexOf(pqn) >= 0))
  const nSel = Array.from(sel).filter(c => known.has(c)).length
  const togglePj = code => upd({ projects: 'selected', codes: sel.has(code) ? baseCodes.filter(c => c !== code) : baseCodes.concat([code]) })
  const pickHits = () => {
    const add = pjHits.map(p => String(p.maDA)).filter(c => !sel.has(c) && pjOk(c))
    if (add.length) upd({ projects: 'selected', codes: baseCodes.concat(add) })
  }
  const dashOn = !!val.dash && (!cap || !!cap.dash)
  const partOn = k => !!val.parts[k] && (!cap || !!cap.parts[k])

  return (
    <div className="qsco-dz">
      <div className="qsco-callout">
        <span className="qsco-callout-ic"><QsIcon name="eye" size={15} /></span>
        <span>{def ? 'Chỉ xem: công ty loại này không sửa, xoá được dữ liệu của Dezon. Áp ngay cho mọi công ty loại này, kể cả công ty đang có. Từng công ty chỉ chỉnh hẹp hơn ở bước Chia sẻ Dezon.'
          : 'Chỉ xem: công ty này không sửa, xoá được dữ liệu của Dezon. Dữ liệu riêng của công ty không bị ảnh hưởng.'}</span>
      </div>
      {cap ? (
        <div className="qsco-callout">
          <span className="qsco-callout-ic"><QsIcon name="lock" size={15} /></span>
          <span>Trần theo loại <b>{ctTypeTen(st.typeKey)}</b> (Quản trị Dezon Pro): công ty chỉ thấy trong phạm vi này, chỉnh ở đây chỉ hẹp hơn được.</span>
        </div>
      ) : null}

      <div className="qsco-grp">
        <div className="qsa-bs-def">
          <span className="qsa-bs-def-l"><b>Dự án Dezon</b><i>Dự án của Dezon mà {def ? 'công ty loại này' : 'công ty này'} được xem</i></span>
          <Seg items={MODES} value={pjMode} onPick={m => upd({ projects: m })} label="Dự án Dezon được xem" off={pjOff} />
        </div>
        {pjMode === 'selected' ? (
          <div className="qsco-dz-pj">
            <div className="qsa-ls-bar">
              <input className="qsa-ls-q" type="search" value={pq} onChange={e => setPq(e.target.value)} placeholder="Tìm dự án theo tên, mã…" autoComplete="off" />
              <span className={`qsco-cnt${nSel ? '' : ' zero'}`}>Đã chọn {nSel} / {st.projects.length}</span>
              <button type="button" className={`qsco-chip${onlySel ? ' on' : ''}`} aria-pressed={onlySel} onClick={() => setOnlySel(x => !x)}>Chỉ hiện đã chọn</button>
              <button type="button" className="qsa-btn sm" disabled={!pjHits.some(p => !sel.has(String(p.maDA)) && pjOk(String(p.maDA)))} onClick={pickHits}>
                {pqn ? 'Chọn ' + pjHits.length + ' kết quả' : 'Chọn hết'}</button>
              <button type="button" className="qsa-btn sm" disabled={!sel.size} onClick={() => upd({ projects: 'selected', codes: [] })}>Bỏ chọn hết</button>
            </div>
            {!st.projects.length ? <StatusView kind="empty" icon="building" title="Dezon chưa có dự án nào" message="Tạo dự án ở công ty chính rồi quay lại chọn." />
              : !pjHits.length ? <StatusView kind="empty" icon="search" title="Không tìm thấy dự án" message={onlySel && !pqn ? 'Chưa chọn dự án nào.' : 'Không có dự án khớp "' + pq.trim() + '".'} />
                : (
                  <div className="qsa-ls-list" role="list">
                    {pjHits.map(p => {
                      const code = String(p.maDA), on = sel.has(code), lock = !pjOk(code)
                      return (
                        <label key={code} className={`qsco-dz-pi${on ? ' on' : ''}${lock ? ' off' : ''}`} role="listitem" title={lock ? CAP_TIP : undefined}>
                          <input type="checkbox" checked={on} disabled={lock} onChange={() => togglePj(code)} />
                          <span className="qsco-dz-pn" title={p.ten || code}>{p.ten || code}</span>
                          <span className="qsco-dz-pc">{code}</span>
                        </label>
                      )
                    })}
                  </div>
                )}
            {!nSel ? <div className="qsco-fnote">Chưa chọn dự án nào: công ty chưa thấy dự án Dezon nào.</div> : null}
          </div>
        ) : pjMode === 'all' ? <div className="qsco-fnote qsco-dz-note">Công ty thấy mọi dự án của Dezon, kể cả dự án tạo sau.</div>
          : <div className="qsco-fnote qsco-dz-note">Công ty không thấy dự án nào của Dezon.</div>}
      </div>

      {pjMode !== 'none' ? (
        <div className="qsco-grp">
          <div className="qsa-bs-def">
            <span className="qsa-bs-def-l"><b>Nơi hiện dự án Dezon</b><i>{dashOn ? 'Hiện ở Danh sách dự án và Bảng điều khiển; số tổng của công ty không cộng dự án Dezon'
              : 'Xem được ở Danh sách dự án, không hiện ở Bảng điều khiển'}</i></span>
            <Seg items={PJ_NOI} value={dashOn ? 'dash' : 'list'} onPick={m => upd({ dash: m === 'dash' })} label="Nơi hiện dự án Dezon"
              off={cap && !cap.dash ? new Set(['dash']) : null} />
          </div>
        </div>
      ) : null}

      {pjMode !== 'none' ? (
        <div className="qsco-grp">
          <div className="qsco-feat">
            <div className="qsco-feat-h">
              <span>Phần được xem trong dự án Dezon</span>
              <span className="qsco-cnt">{SHARE_PARTS.filter(([k]) => partOn(k)).length} / {SHARE_PARTS.length}</span>
            </div>
            <div className="qsco-feat-b">
              {SHARE_PARTS.map(([k, ten, hint]) => {
                const on = partOn(k), lock = !!cap && !cap.parts[k]
                return (
                  <label key={k} className={`qsco-fchk${on ? ' on' : ''}${lock ? ' off' : ''}`} title={lock ? CAP_TIP : hint}>
                    <input type="checkbox" checked={on} disabled={lock} onChange={e => upd({ parts: { ...val.parts, [k]: e.target.checked } })} />
                    <span className="qsco-fchk-box">{on ? <QsIcon name="check" size={11} /> : null}</span>
                    <span className="qsco-fchk-t">{ten}</span>
                  </label>
                )
              })}
            </div>
          </div>
        </div>
      ) : null}

      <DezonBrandTable pl={val.pl} setPl={pl => upd({ pl })} cap={cap ? cap.pl : null} opts={st.brands} spOn={spOn} def={def} />
    </div>
  )
}
