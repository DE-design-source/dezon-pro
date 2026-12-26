/* Tab Hiệu suất: 8 KPI tổng quan, bảng Theo nhân sự, KPI theo page. Số lấy từ máy chủ (GET /marketing/performance), máy chủ cắt dòng nhân sự
   theo quyền. Lead theo nguồn, reach, buổi quay chưa có số liệu.
   viewAs = username quản trị đang "Xem với vai trò" ('' = xem như chính mình): chỉ lọc bớt dòng đã nhận */
import { useEffect, useState } from 'react'
import { PAL, TEAMN, TYPES, datesInRange, dim, dm, monday, addD, parseDate, pct, ymd } from '../lib/mktEngine'
import { perfRange, todayVN } from '../lib/perfRange'
import { useMktPerf } from '../lib/useMktPerf'
import { useMktTargets } from '../lib/useMktTargets'
import { Avatar, RangeBar } from './MktCommon'
import MktNumCell from './MktNumCell'

const NO_DATA = 'chưa có số liệu'
const shortName = n => String(n || '').trim().split(/\s+/).pop()
const barTone = r => (r >= 1 ? 'var(--mk-ok)' : r >= 0.7 ? 'var(--mk-warn)' : 'var(--mk-bad)')
const dec = v => (v == null ? '—' : v.toLocaleString('vi-VN', { maximumFractionDigits: 1 }))
const KINDS = ['post', 'video', 'long']
const ptText = v => (v == null ? 'đổi trong kỳ' : dec(v))
const rowKey = (r, i) => (r.userId ? 'u' + r.userId : 'n' + i + r.name)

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
  const lead = !!d && d.canEdit && !viewAs
  const kpi = useMktTargets(lead && editing ? scope : '')

  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem hiệu suất Marketing.</div>

  let body
  if (accessError) body = <LoadError text={`Không tải được phân quyền: ${accessError}`} onRetry={onRetryAccess} />
  else if (box.status === 'error') body = <LoadError text={`Không tải được hiệu suất: ${box.error}`} onRetry={() => box.reload(false)} />
  else if (!d) body = <div className="mk-card mk-empty" role="status">Đang tải hiệu suất…</div>
  else body = <PerfBody d={d} box={box} R={R} viewAs={viewAs} say={say} kpi={kpi} editing={editing} onEditing={setEditing} />

  return (
    <section className="mk-view">
      <div className="mk-row" style={{ marginBottom: 14 }}>
        <RangeBar ui={ui} range={R} onChangeRange={onPatchUi} />
      </div>
      {body}
    </section>
  )
}

function LoadError({ text, onRetry }) {
  return (
    <div className="mk-card mk-empty" role="alert">
      <p style={{ margin: '0 0 12px' }}>{text}</p>
      <button type="button" className="mk-btn" onClick={onRetry}>Thử lại</button>
    </div>
  )
}

function PerfBody({ d, box, R, viewAs, say, kpi, editing, onEditing }) {
  const o = d.overview
  const lead = d.canEdit && !viewAs
  const ke = lead && editing
  const saveKpi = (kind, subject, type) => (value, was) => kpi.save({ kind, subject, type, value, was, month: kpi.data.month }).then(() => box.reload(true))
  const rows = viewAs ? d.staff.filter(r => r.username.toLowerCase() === viewAs.toLowerCase()) : d.staff
  const people = rows.map((r, i) => ({ id: rowKey(r, i), name: r.name, ab: shortName(r.name).slice(0, 2), c: PAL[i % PAL.length] }))
  const mx = Math.max(1, ...rows.map(r => r.points))
  const none = !o.done && !o.posts && !o.videos && !o.longs && !rows.some(r => r.hours)
  const oneMonth = R.from.slice(0, 7) === R.to.slice(0, 7)
  const part = d.months < 0.999 || !oneMonth

  const wk = []
  for (let m = monday(parseDate(R.from)); ymd(m) <= R.to; m = addD(m, 7)) wk.push(ymd(m))
  const W = wk.slice(-6)

  return (
    <>
      {box.stale && (
        <div className="mk-row mk-small" role="status" style={{ marginBottom: 8 }}>
          <span className="mk-late">Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}</span>
          <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
        </div>
      )}
      {none && <p className="mk-small mk-muted" role="status" style={{ margin: '0 0 8px' }}>Chưa có việc hoàn thành, bài đăng hay giờ làm trong kỳ này.</p>}

      <div className="mk-kpis">
        <div>
          <small>Post đã đăng</small>
          <b>{o.posts}</b>
          <span>{o.postsWaiting} bài đang chờ đăng</span>
        </div>
        <div>
          <small>Video đã đăng</small>
          <b>{o.videos + o.longs}</b>
          <span>{o.videos} video ngắn · {o.longs} video dài</span>
        </div>
        <div>
          <small>Reach cao nhất</small>
          <b>—</b>
          <span>{NO_DATA}</span>
        </div>
        <div>
          <small>Page nhiều lead nhất</small>
          <b>—</b>
          <span>{NO_DATA}</span>
        </div>
        <div>
          <small>Đăng đúng lịch</small>
          <b>{pct(o.onSchedule)}</b>
          <span className={o.overdue ? 'mk-bad-txt' : undefined}>{o.overdue} bài tới lịch mà chưa đăng</span>
        </div>
        <div>
          <small>Buổi quay</small>
          <b>—</b>
          <span>{NO_DATA}</span>
        </div>
        <div>
          <small>Tổng reach</small>
          <b>—</b>
          <span>{NO_DATA}</span>
        </div>
        <div>
          <small>Duyệt lần đầu</small>
          <b>{pct(o.firstPass)}</b>
          <span>{dec(o.points)} điểm · {dec(o.pointsPerDay)} điểm/ngày</span>
        </div>
      </div>

      <h2 className="mk-sec">Theo nhân sự</h2>
      <div className="mk-card mk-scroll">
        <table className="mk-tbl mk-stack">
          <thead>
            <tr>
              <th>Nhân sự</th>
              <th className="n">Post</th>
              <th className="n">Video ngắn</th>
              <th className="n">Video dài</th>
              <th className="n">Buổi quay</th>
              <th>Điểm</th>
              <th className="n">Điểm/ngày</th>
              <th className="n">Giờ làm</th>
              <th className="n">Giờ/điểm</th>
              <th className="n">Đúng hạn</th>
              <th className="n">Duyệt lần đầu</th>
              <th className="n">Sao TB</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r, i) => (
              <tr key={people[i].id}>
                <td data-l="Nhân sự">
                  <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                    <Avatar id={people[i].id} staff={people} />
                    <div className="mk-tt">
                      {r.name}
                      <small>
                        {r.position || 'Chưa xếp vị trí'}
                        {r.status === 'trial' && <> · <span className="mk-warn-txt">thử việc</span></>}
                        {r.status === 'left' && <> · <span className="mk-bad-txt">đã nghỉ</span></>}
                      </small>
                    </div>
                  </div>
                </td>
                <td data-l="Post" className="n">{r.post}</td>
                <td data-l="Video ngắn" className="n">{r.video}</td>
                <td data-l="Video dài" className="n">{r.long}</td>
                <td data-l="Buổi quay" className="n">—</td>
                <td data-l="Điểm">
                  <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                    <div className="mk-bar" style={{ flex: 1 }}>
                      <i style={{ width: `${(r.points / mx) * 100}%`, background: 'var(--mk-pri)' }} />
                    </div>
                    <b>{dec(r.points)}</b>
                  </div>
                </td>
                <td data-l="Điểm/ngày" className="n">{dec(r.pointsPerDay)}</td>
                <td data-l="Giờ làm" className="n">{dec(r.hours)}</td>
                <td data-l="Giờ/điểm" className="n">{dec(r.hoursPerPoint)}</td>
                <td data-l="Đúng hạn" className="n">{pct(r.onTime)}</td>
                <td data-l="Duyệt lần đầu" className="n">{pct(r.firstPass)}</td>
                <td data-l="Sao TB" className="n">{dec(r.stars)}</td>
              </tr>
            ))}
            {!rows.length && (
              <tr>
                <td colSpan={12} className="mk-muted">{d.scope === 'all' && !viewAs ? 'Chưa có nhân sự trong kỳ này.' : 'Không có dòng nhân sự nào để hiện.'}</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <p className="mk-small mk-muted">
        Điểm quy đổi: Post = {ptText(d.points.post)}, Video ngắn = {ptText(d.points.video)}, Video dài = {ptText(d.points.long)}{d.points.long === 16 ? ' (khoảng 4 ngày dựng)' : ''}, loại tự thêm theo điểm đã đặt. Task được tính khi Head MKT đã duyệt, theo ngày nộp bản được duyệt. Người làm và người viết content đều được tính đủ điểm; task nhiều người thì cả phòng và KPI page chỉ tính một lần. Giờ làm là tổng thời gian từ lúc bấm Bắt đầu tới Tạm dừng hoặc Hoàn thành.
      </p>

      <div className="mk-grid2">
        <div>
          <div className="mk-row" style={{ justifyContent: 'space-between' }}>
            <h2 className="mk-sec">KPI theo page</h2>
            {lead && (
              <button type="button" className={`mk-btn sm${ke ? ' pri' : ''}`} onClick={() => onEditing(!editing)}>
                {ke ? 'Xong' : 'Sửa KPI tháng'}
              </button>
            )}
          </div>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr>
                  <th>Page</th>
                  <th>Post</th>
                  <th>Video ngắn</th>
                  <th>Video dài</th>
                </tr>
              </thead>
              <tbody>
                {ke && !kpi.data && (
                  <tr>
                    <td colSpan={4} className="mk-muted">
                      {kpi.status !== 'error' ? 'Đang tải KPI…' : <>Không tải được KPI: {kpi.error} <button type="button" className="mk-btn sm" onClick={() => kpi.reload(false)}>Thử lại</button></>}
                    </td>
                  </tr>
                )}
                {ke && kpi.data && kpi.data.pages.map(p => (
                  <tr key={p.id}>
                    <td>{p.name}</td>
                    {KINDS.map(ty => (
                      <td key={ty}>
                        <MktNumCell className="mk-kp-in" label={`KPI ${p.name} ${TYPES[ty]}`} value={p[ty]} disabled={!kpi.data.canEdit} onSave={saveKpi('page_kpi', p.id, ty)} say={say} />
                      </td>
                    ))}
                  </tr>
                ))}
                {!ke && d.pages.map(p => (
                  <tr key={p.id}>
                    <td>{p.name}</td>
                    {KINDS.map(ty => {
                      const { done, kpi: month, target } = p[ty]
                      if (!target) return <td key={ty} className="mk-muted mk-small">{done ? `${done} (không KPI)` : '—'}</td>
                      const ratio = done / target
                      return (
                        <td key={ty}>
                          <div className="mk-small">
                            {done} / {target}{part && month != null ? <span className="mk-muted"> (tháng {month})</span> : null}
                          </div>
                          <div className="mk-bar">
                            <i style={{ width: `${Math.min(100, ratio * 100)}%`, background: barTone(ratio) }} />
                          </div>
                        </td>
                      )
                    })}
                  </tr>
                ))}
                {!d.pages.length && <tr><td colSpan={4} className="mk-muted">Chưa có page nào.</td></tr>}
                <tr>
                  <td colSpan={4} className="mk-small mk-kp-hdr">
                    <b>Buổi quay</b> · KPI theo team, trung bình 1 buổi/tuần
                  </td>
                </tr>
                {ke && kpi.data && kpi.data.shoots.map(x => (
                  <tr key={x.team}>
                    <td>{TEAMN[x.team]}</td>
                    <td colSpan={3}>
                      <MktNumCell className="mk-kp-in" label={`KPI buổi quay ${TEAMN[x.team]}`} value={x.kpi} disabled={!kpi.data.canEdit} onSave={saveKpi('team_shoot', x.team, '')} say={say} /> buổi / tháng
                    </td>
                  </tr>
                ))}
                {!ke && d.shoots.map(x => (!x.target ? (
                  <tr key={x.team}><td>{TEAMN[x.team]}</td><td colSpan={3} className="mk-muted mk-small">— (không KPI)</td></tr>
                ) : (
                  <tr key={x.team}>
                    <td>{TEAMN[x.team]}</td>
                    <td colSpan={3}>
                      <div className="mk-small">
                        — / {x.target} buổi{part && x.kpi != null ? <span className="mk-muted"> (tháng {x.kpi})</span> : null}
                      </div>
                      <div className="mk-bar"><i style={{ width: 0 }} /></div>
                    </td>
                  </tr>
                )))}
              </tbody>
            </table>
          </div>
          <p className="mk-small mk-muted">
            {ke && kpi.stale && <span className="mk-late">Chưa cập nhật được, đang hiện số cũ: {kpi.stale} </span>}
            {ke
              ? kpi.data && `Áp dụng từ tháng ${+kpi.data.month.slice(5)}/${kpi.data.month.slice(0, 4)}, các tháng trước giữ nguyên.`
              : !part
              ? 'KPI tháng của từng page.'
              : oneMonth
                ? `KPI tháng chia theo số ngày của kỳ đang xem (${datesInRange(R).length}/${dim(R.from)} ngày), làm tròn.`
                : 'KPI của các tháng trong kỳ cộng lại, tháng không trọn thì chia theo số ngày, làm tròn.'}
          </p>
        </div>

        <div>
          <h2 className="mk-sec">Lead theo nguồn, theo tuần</h2>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr>
                  <th>Nguồn</th>
                  {W.map(w => <th key={w} className="n">{dm(w)}</th>)}
                  <th className="n">Tổng</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td colSpan={W.length + 2} className="mk-muted">Chưa có số liệu lead.</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p className="mk-small mk-muted">
            Lead lấy từ trang Kinh doanh trên Dezon Pro, tính theo nguồn (page hoặc kênh) khách đến; chưa tách được tới từng bài.
          </p>
        </div>
      </div>
    </>
  )
}
