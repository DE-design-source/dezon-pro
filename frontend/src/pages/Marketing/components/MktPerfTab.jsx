/* Tab Hiệu suất: 8 KPI tổng quan, bảng Theo nhân sự, KPI theo page (có sửa nhanh cho Head), Lead theo nguồn theo tuần */
import {
  CHANNELS, K, PAGES, PG, TEAMN, TS, TYPES, addD, calcPerf, chOf, datesInRange,
  dim, dm, doneIn, dzSort, fmt, fmtM, fullOf, getRange, inR, leadsIn, monday,
  parseDate, pct, pubOf, workdays, ymd,
} from '../lib/mktEngine'
import { Avatar, RangeBar } from './MktCommon'

const barTone = r => (r >= 1 ? 'var(--mk-ok)' : r >= 0.7 ? 'var(--mk-warn)' : 'var(--mk-bad)')

export default function MktPerfTab({ state, isHead, onPatchUi, onUpdateKpi, onUpdateTeamQuay }) {
  const { ui, tasks, settings, staff } = state
  const R = getRange(ui)
  const P = calcPerf(state, R)
  const wd = workdays(R)
  const done = doneIn(state, R)
  const rows = isHead ? P : P.filter(r => r.s.id === ui.me)

  const tp = done.reduce((a, t) => a + K(state, t.type), 0)
  const pub = tasks.filter(t => t.type !== 'quay' && t.st === 'posted' && t.res && inR(t.res.date, R))
  const pp = pub.filter(t => t.type === 'post').length
  const pv = pub.filter(t => t.type === 'video').length
  const pl = pub.filter(t => t.type === 'long').length
  const topR = pub.filter(t => t.res.reach > 0).reduce((a, t) => (!a || t.res.reach > a.res.reach ? t : a), null)
  const reachAll = pub.reduce((a, t) => a + (t.res.reach || 0), 0)
  const engAll = pub.reduce((a, t) => a + (t.res.eng || 0), 0)

  const L = leadsIn(state, R)
  const lp = {}
  L.forEach(l => { if (PG[chOf(l)]) lp[l.page] = (lp[l.page] || 0) + 1 })
  const lt = Object.entries(lp).sort((a, b) => b[1] - a[1])[0]
  const ltot = Object.values(lp).reduce((a, b) => a + b, 0)

  const due = tasks.filter(t => t.type !== 'quay' && t.st !== 'cancel' && inR(pubOf(t).d, R) && pubOf(t).d <= TS)
  const onS = pub.filter(t => t.res.date <= pubOf(t).d).length
  const lateNow = due.filter(t => t.st !== 'posted').length
  const sh = tasks.filter(t => t.type === 'quay' && inR(t.dl, R))
  const shDone = sh.filter(t => t.st === 'approved').length
  const shCx = sh.filter(t => t.st === 'cancel').length
  const mx = Math.max(1, ...rows.map(r => r.pts))

  const f = datesInRange(R).length / dim(R.from)
  const ke = isHead && ui.kpiEdit
  const TY = ['post', 'video', 'long']
  const TQ = settings.teamQuay || { BRANDS: 4, THAU: 4 }

  const wk = []
  for (let m = monday(parseDate(R.from)); ymd(m) <= R.to; m = addD(m, 7)) wk.push(ymd(m))
  const W = wk.slice(-6)
  const wOfL = l => ymd(monday(parseDate(l.d)))
  const rowsL = CHANNELS.slice().sort(dzSort)
    .map(c => ({ c, ls: L.filter(l => chOf(l) === c.id) }))
    .filter(x => x.ls.length)
    .sort((a, b) => b.ls.length - a.ls.length)

  return (
    <section className="mk-view">
      <div className="mk-row" style={{ marginBottom: 14 }}>
        <RangeBar ui={ui} onChangeRange={onPatchUi} />
      </div>

      <div className="mk-kpis">
        <div>
          <small>Post đã đăng</small>
          <b>{pp}</b>
          <span>{tasks.filter(t => t.type === 'post' && t.st === 'approved').length} bài đang chờ đăng</span>
        </div>
        <div>
          <small>Video đã đăng</small>
          <b>{pv + pl}</b>
          <span>{pv} video ngắn · {pl} video dài</span>
        </div>
        <div>
          <small>Reach cao nhất</small>
          <b>{topR ? fmt(topR.res.reach) : '—'}</b>
          <span>{topR ? `${PG[topR.page]?.name} · ${topR.title.replace(/^\[[^\]]+\]\s*/, '')}` : (pub.length ? 'chưa nhập reach cho bài đã đăng' : 'chưa có bài')}</span>
        </div>
        <div>
          <small>Page nhiều lead nhất</small>
          <b>{lt ? `${lt[1]} lead` : '—'}</b>
          <span>{lt ? `${PG[lt[0]]?.name} · ${Math.round(lt[1] / ltot * 100)}% lead từ page` : 'chưa có lead'}</span>
        </div>
        <div>
          <small>Đăng đúng lịch</small>
          <b>{pub.length ? `${Math.round(onS / pub.length * 100)}%` : '—'}</b>
          <span className={lateNow ? 'mk-bad-txt' : undefined}>{lateNow} bài tới lịch mà chưa đăng</span>
        </div>
        <div>
          <small>Buổi quay</small>
          <b>{shDone}</b>
          <span>đã quay · {shCx} buổi hủy</span>
        </div>
        <div>
          <small>Tổng reach</small>
          <b>{fmtM(reachAll)}</b>
          <span>{fmt(engAll)} tương tác · {reachAll ? (engAll / reachAll * 100).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) : 0}%</span>
        </div>
        <div>
          <small>Duyệt lần đầu</small>
          <b>{done.length ? `${Math.round(done.filter(t => !t.returns).length / done.length * 100)}%` : '—'}</b>
          <span>{fmt(tp)} điểm · {wd ? (tp / wd).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) : '—'} điểm/ngày</span>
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
            {rows.map(r => (
              <tr key={r.s.id}>
                <td data-l="Nhân sự">
                  <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                    <Avatar id={r.s.id} staff={staff} />
                    <div className="mk-tt">
                      {fullOf(r.s)}
                      <small>
                        {r.s.pos}
                        {r.s.status === 'trial' && <> · <span className="mk-warn-txt">thử việc</span></>}
                        {r.s.left && <> · <span className="mk-bad-txt">đã nghỉ</span></>}
                      </small>
                    </div>
                  </div>
                </td>
                <td data-l="Post" className="n">{r.c.post}</td>
                <td data-l="Video ngắn" className="n">{r.c.video}</td>
                <td data-l="Video dài" className="n">{r.c.long}</td>
                <td data-l="Buổi quay" className="n">{r.c.quay}</td>
                <td data-l="Điểm">
                  <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                    <div className="mk-bar" style={{ flex: 1 }}>
                      <i style={{ width: `${(r.pts / mx) * 100}%`, background: 'var(--mk-pri)' }} />
                    </div>
                    <b>{fmt(r.pts)}</b>
                  </div>
                </td>
                <td data-l="Điểm/ngày" className="n">{wd ? (r.pts / wd).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) : '—'}</td>
                <td data-l="Giờ làm" className="n">{r.hrs.toLocaleString('vi-VN', { maximumFractionDigits: 1 })}</td>
                <td data-l="Giờ/điểm" className="n">{r.pts ? (r.hrs / r.pts).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) : '—'}</td>
                <td data-l="Đúng hạn" className="n">{pct(r.ontime)}</td>
                <td data-l="Duyệt lần đầu" className="n">{pct(r.first)}</td>
                <td data-l="Sao TB" className="n">{r.stars ? r.stars.toLocaleString('vi-VN', { maximumFractionDigits: 1 }) : '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mk-small mk-muted">
        Điểm quy đổi: Post = 1, Video ngắn = 2, Video dài = 16 (khoảng 4 ngày dựng), Buổi quay = 3; chỉnh ở tab Nhân sự &amp; thiết lập. Task được tính khi Head MKT đã duyệt, theo ngày bấm hoàn thành. Giờ làm là tổng thời gian từ lúc bấm Bắt đầu tới Tạm dừng hoặc Hoàn thành. Content (Phượng, Thảo) được tính mọi task của team mình.
      </p>

      <div className="mk-grid2">
        <div>
          <div className="mk-row" style={{ justifyContent: 'space-between' }}>
            <h2 className="mk-sec">KPI theo page</h2>
            {isHead && (
              <button
                type="button"
                className={`mk-btn sm${ke ? ' pri' : ''}`}
                onClick={() => onPatchUi({ kpiEdit: !ui.kpiEdit })}
              >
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
                {PAGES.map(p => {
                  const k = settings.kpi[p.id] || {}
                  return (
                    <tr key={p.id}>
                      <td>{p.name}</td>
                      {TY.map(ty => {
                        if (ke) {
                          return (
                            <td key={ty}>
                              <input
                                type="number"
                                min="0"
                                step="1"
                                value={k[ty] || 0}
                                style={{ width: 72, textAlign: 'right' }}
                                aria-label={`KPI ${p.name} ${TYPES[ty]}`}
                                onChange={e => onUpdateKpi(p.id, ty, +e.target.value || 0)}
                              />
                            </td>
                          )
                        }
                        const a = done.filter(t => t.page === p.id && t.type === ty).length
                        if (!k[ty]) return <td key={ty} className="mk-muted mk-small">{a ? `${a} (không KPI)` : '—'}</td>
                        const tg = Math.max(1, Math.round(k[ty] * f))
                        const ratio = a / tg
                        return (
                          <td key={ty}>
                            <div className="mk-small">
                              {a} / {tg}{f < 0.999 ? <span className="mk-muted"> (tháng {k[ty]})</span> : null}
                            </div>
                            <div className="mk-bar">
                              <i style={{ width: `${Math.min(100, ratio * 100)}%`, background: barTone(ratio) }} />
                            </div>
                          </td>
                        )
                      })}
                    </tr>
                  )
                })}
                <tr>
                  <td colSpan={4} className="mk-small mk-kp-hdr">
                    <b>Buổi quay</b> · KPI theo team, trung bình 1 buổi/tuần
                  </td>
                </tr>
                {['BRANDS', 'THAU'].map(T => {
                  const a = done.filter(t => t.type === 'quay' && t.team === T).length
                  if (ke) {
                    return (
                      <tr key={T}>
                        <td>{TEAMN[T]}</td>
                        <td colSpan={3}>
                          <input
                            type="number"
                            min="0"
                            step="1"
                            value={TQ[T] || 0}
                            style={{ width: 72, textAlign: 'right' }}
                            aria-label={`KPI buổi quay ${TEAMN[T]}`}
                            onChange={e => onUpdateTeamQuay(T, +e.target.value || 0)}
                          /> buổi / tháng
                        </td>
                      </tr>
                    )
                  }
                  if (!TQ[T]) return <tr key={T}><td>{TEAMN[T]}</td><td colSpan={3} className="mk-muted mk-small">{a} buổi (không KPI)</td></tr>
                  const tg = Math.max(1, Math.round(TQ[T] * f))
                  const ratio = a / tg
                  return (
                    <tr key={T}>
                      <td>{TEAMN[T]}</td>
                      <td colSpan={3}>
                        <div className="mk-small">
                          {a} / {tg} buổi{f < 0.999 ? <span className="mk-muted"> (tháng {TQ[T]})</span> : null}
                        </div>
                        <div className="mk-bar">
                          <i style={{ width: `${Math.min(100, ratio * 100)}%`, background: barTone(ratio) }} />
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          <p className="mk-small mk-muted">
            {ke
              ? 'Nhập KPI mỗi tháng cho từng page và số buổi quay mỗi tháng của từng team. Để 0 nếu page không làm loại đó. Bấm Xong để xem lại tiến độ.'
              : f >= 0.999
                ? 'KPI tháng của từng page.'
                : `KPI tháng chia theo số ngày của kỳ đang xem (${datesInRange(R).length}/${dim(R.from)} ngày), làm tròn.`}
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
                {rowsL.length ? (
                  <>
                    {rowsL.map(({ c, ls }) => {
                      const closed = ls.filter(l => l.closed).length
                      return (
                        <tr key={c.id}>
                          <td>
                            <div className="mk-tt">
                              {PG[c.id] ? PG[c.id].name : c.name}
                              <small>{PG[c.id] ? TEAMN[PG[c.id].team] : 'Nguồn riêng · Decox'}</small>
                            </div>
                          </td>
                          {W.map(w => {
                            const n = ls.filter(l => wOfL(l) === w).length
                            return <td key={w} className={`n${n ? '' : ' mk-muted'}`}>{n || '·'}</td>
                          })}
                          <td className="n">
                            <b>{ls.length}</b>
                            {closed > 0 && <div className="mk-small mk-muted">{closed} chốt</div>}
                          </td>
                        </tr>
                      )
                    })}
                    <tr>
                      <td><b>Tổng</b></td>
                      {W.map(w => <td key={w} className="n"><b>{L.filter(l => wOfL(l) === w).length}</b></td>)}
                      <td className="n"><b>{L.length}</b></td>
                    </tr>
                  </>
                ) : (
                  <tr>
                    <td colSpan={W.length + 2} className="mk-muted">Chưa có lead trong kỳ này.</td>
                  </tr>
                )}
              </tbody>
              {wk.length > 6 && (
                <caption className="mk-small mk-muted" style={{ captionSide: 'bottom', textAlign: 'left', padding: '6px 10px' }}>
                  Hiện 6 tuần gần nhất; cột Tổng tính cả kỳ.
                </caption>
              )}
            </table>
          </div>
          <p className="mk-small mk-muted">
            Lead lấy từ trang Kinh doanh trên Dezon Pro, tính theo nguồn (page hoặc kênh) khách đến; chưa tách được tới từng bài.
          </p>
        </div>
      </div>
    </section>
  )
}
