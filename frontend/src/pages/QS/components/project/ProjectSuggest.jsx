import { useEffect, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import * as api from '../../api/qsApi'
import { mediaUrl } from '../../api/files'
import { safeUrl_, qbNorm_ } from '../../lib/format.js'
import { dezonUrl_ } from '../../lib/dashModel.js'

/* "Dự án đề xuất" của tài khoản nhà cung cấp (phiếu IT #118): các dự án khác của công ty để nhà cung cấp tìm thêm dự án.
   Chỉ đọc, bản tóm tắt từ GET /project-suggestions (không dòng báo giá, không giá, không nhà cung cấp khác, chỉ khu vực thay địa chỉ).
   Props: bar (nút chuyển Dự án của tôi / Dự án đề xuất), nCol (số cột lưới), pgv (chế độ xem của Danh sách dự án), hue / ini (màu + chữ cái đầu khi chưa có ảnh). */
const PAGE = 60
export default function ProjectSuggest({ nCol, pgv, hue, ini, bar }) {
  const [st, setSt] = useState({ phase: 'loading', list: [], err: '' })
  const [q, setQ] = useState('')
  const [lim, setLim] = useState(PAGE)
  const [tick, setTick] = useState(0)
  useEffect(() => {
    const ctl = new AbortController()
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    api.getProjectSuggestions(ctl.signal).then(r => {
      if (!ctl.signal.aborted) setSt({ phase: 'ready', list: (r && r.projects) || [], err: '' })
    }, e => { if (!ctl.signal.aborted && e && e.name !== 'QsAbortError') setSt({ phase: 'error', list: [], err: e.message || String(e) }) })
    return () => ctl.abort()
  }, [tick])
  useEffect(() => { setLim(PAGE) }, [q])
  const qq = qbNorm_(q.trim())
  const shown = st.list.filter(x => !qq || [x.ten, x.kienTrucSu, x.studio, x.khuVuc, x.loaiHinh, x.phanKhuc, x.trangThai, x.nenTang]
    .some(v => qbNorm_(String(v || '')).indexOf(qq) >= 0))
  const page = shown.length > lim ? shown.slice(0, lim) : shown
  return (
    <>
      <div className="qs-pg-head">
        {bar}
        <span className="qs-pg-total" title={shown.length + ' dự án đề xuất đang hiện'}>{shown.length}</span>
        <div className="qs-pg-search qs-pg-mod">
          <Icon name="search" size={16} />
          <input placeholder="Tìm dự án đề xuất: tên, kiến trúc sư, studio, khu vực, loại dự án…" value={q} onChange={e => setQ(e.target.value)} />
          {q && <button type="button" className="qs-pg-x" title="Xoá" onClick={() => setQ('')}><Icon name="x" size={16} /></button>}
        </div>
      </div>
      {st.phase === 'loading' ? <div className="qs-pg-empty">Đang tải dự án đề xuất…</div>
        : st.phase === 'error' ? <div className="qs-pg-empty">Không tải được dự án đề xuất: {st.err} <button type="button" className="qs-pg-chip" onClick={() => setTick(n => n + 1)}>Thử lại</button></div>
        : !shown.length ? <div className="qs-pg-empty">{st.list.length ? 'Không có dự án khớp tìm kiếm.' : 'Chưa có dự án đề xuất.'}</div>
        : (
          <div className={'qs-pg-grid ' + pgv} style={pgv !== 'list' ? { '--cols': nCol } : undefined}>
            {page.map(x => {
              const link = String(x.linkDezon || '').trim()
              const sub = [x.loaiHinh, x.khuVuc, x.namHoanThien].filter(Boolean).join(' · ')
              const tk = [x.kienTrucSu, x.studio].filter(Boolean).join(' · ')
              return (
                <div key={x.maDA} className="qs-pg-card" title={x.ten}>
                  <div className="qs-pg-cover" style={{ '--h': hue(x.ten) }}>
                    {x.anh ? <img className="cv" src={mediaUrl(x.anh)} alt="" loading="lazy" /> : <span className="ini">{ini(x.ten)}</span>}
                    <span className="st">{x.trangThai || 'Bản nháp'}</span>
                    {link && (
                      <a className="dz" href={safeUrl_(dezonUrl_(link))} target="_blank" rel="noopener noreferrer" title="Mở bài dự án trên dezon.vn"
                        onClick={e => e.stopPropagation()}><Icon name="link" size={13} /><span className="t">Dezon.vn</span></a>
                    )}
                  </div>
                  <div className="qs-pg-info">
                    <div className="qs-pg-name">{x.ten || x.maDA}</div>
                    <div className="qs-pg-ncc">{sub ? <span>{sub}</span> : <i className="nil">Chưa có thông tin dự án</i>}</div>
                    <div className="qs-pg-bg">{tk ? <b>{tk}</b> : <i className="nil">Chưa có đơn vị thiết kế</i>}</div>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      {shown.length > lim && (
        <div style={{ display: 'flex', justifyContent: 'center', padding: '16px 0' }}>
          <button type="button" className="qs-pg-chip" onClick={() => setLim(l => l + PAGE)}>Xem thêm ({shown.length - lim} dự án)</button>
        </div>
      )}
    </>
  )
}
