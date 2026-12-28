/* Tab Hiệu suất: tải dữ liệu và chọn kỳ; các khối vẽ ở ./perf/. Số lấy từ máy chủ (GET /marketing/performance), máy chủ cắt dòng nhân sự
   theo quyền. Buổi Đã quay xong tính như việc hoàn thành; reach chưa có số liệu.
   viewAs = username quản trị đang "Xem với vai trò" ('' = xem như chính mình): chỉ lọc bớt dòng đã nhận */
import { useEffect, useState } from 'react'
import { perfRange, todayVN } from '../lib/perfRange'
import { useMktPerf } from '../lib/useMktPerf'
import { useMktTargets } from '../lib/useMktTargets'
import { RangeBar } from './MktCommon'
import PerfOverview from './perf/PerfOverview'
import PerfStaffTable from './perf/PerfStaffTable'
import PerfPageKpi from './perf/PerfPageKpi'
import PerfLeadSources from './perf/PerfLeadSources'
import './perf/perf.css'

export default function MktPerfTab({ ui, scope, needCompany, accessError, onRetryAccess, viewAs, say, onPatchUi }) {
  // trang để qua đêm: quay về cửa sổ thì kỳ tính lại theo ngày mới
  const [today, setToday] = useState(todayVN)
  useEffect(() => {
    const onFocus = () => setToday(todayVN())
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [])
  const R = perfRange(ui, today)
  const box = useMktPerf(needCompany || accessError ? '' : scope, R.from, R.to)
  const d = box.data
  const [editing, setEditing] = useState(false)
  const head = !!d && d.canEdit && !viewAs
  const kpi = useMktTargets(head ? scope : '')

  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem hiệu suất Marketing.</div>

  let body
  if (accessError) body = <LoadError text={`Không tải được phân quyền: ${accessError}`} onRetry={onRetryAccess} />
  else if (box.status === 'error') body = <LoadError text={`Không tải được hiệu suất: ${box.error}`} onRetry={() => box.reload(false)} />
  else if (!d) body = <div className="mk-card mk-empty" role="status">Đang tải hiệu suất…</div>
  else body = <PerfBody d={d} box={box} R={R} viewAs={viewAs} say={say} kpi={kpi} editing={editing} onEditing={setEditing} />

  return (
    <section className="mk-view mk-perf mk-qs">
      <div className="mk-row mk-perf-range">
        <RangeBar ui={ui} range={R} onChangeRange={onPatchUi} />
      </div>
      {body}
    </section>
  )
}

function LoadError({ text, onRetry }) {
  return (
    <div className="mk-card mk-empty" role="alert">
      <p className="mk-perf-error">{text}</p>
      <button type="button" className="mk-btn" onClick={onRetry}>Thử lại</button>
    </div>
  )
}

function PerfBody({ d, box, R, viewAs, say, kpi, editing, onEditing }) {
  const o = d.overview
  const rows = viewAs ? d.staff.filter(r => r.username.toLowerCase() === viewAs.toLowerCase()) : d.staff
  const none = !o.done && !o.posts && !o.videos && !o.longs && !rows.some(r => r.hours)

  return (
    <>
      {box.stale && (
        <div className="mk-perf-banner" role="status">
          <span>Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}</span>
          <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
        </div>
      )}
      {none && <p className="mk-small mk-muted mk-perf-quiet" role="status">Chưa có việc hoàn thành, bài đăng hay giờ làm trong kỳ này.</p>}

      <PerfOverview o={o} leads={d.leads} />
      <PerfStaffTable d={d} rows={rows} viewAs={viewAs} />
      <div className="mk-grid2">
        <PerfPageKpi d={d} R={R} head={d.canEdit && !viewAs} editing={editing} onEditing={onEditing} kpi={kpi} onSaved={() => box.reload(true)} say={say} />
        <PerfLeadSources leads={d.leads} />
      </div>
    </>
  )
}
