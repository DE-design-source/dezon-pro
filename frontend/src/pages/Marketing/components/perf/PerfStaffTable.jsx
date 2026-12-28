/* Bảng Theo nhân sự. d = dữ liệu /marketing/performance; rows = dòng được hiện; viewAs = username quản trị đang "Xem với vai trò" ('' = chính mình) */
import { PAL, pct } from '../../lib/mktEngine'
import { dec } from '../../lib/perfFormat'
import { Avatar } from '../MktCommon'
import MktCard from '../MktCard'

const shortName = n => String(n || '').trim().split(/\s+/).pop()
const ptText = v => (v == null ? 'đổi trong kỳ' : dec(v))
const rowKey = (r, i) => (r.userId ? 'u' + r.userId : 'n' + i + r.name)

// số 0 và ô trống hiện mờ để số có thật nổi lên
function Num({ label, value, text = dec(value) }) {
  return <td data-l={label} className={`n${!value ? ' mk-muted' : ''}`}>{text}</td>
}

export default function PerfStaffTable({ d, rows, viewAs }) {
  const people = rows.map((r, i) => ({ id: rowKey(r, i), name: r.name, ab: shortName(r.name).slice(0, 2), c: PAL[i % PAL.length] }))
  const mx = Math.max(1, ...rows.map(r => r.points))

  return (
    <>
      <MktCard icon="users" title="Theo nhân sự">
        <table className="mk-tbl mk-stack mk-perf-staff">
          <thead>
            <tr>
              <th>Nhân sự</th>
              <th className="n">Post</th>
              <th className="n">Video ngắn</th>
              <th className="n">Video dài</th>
              <th className="n">Buổi quay</th>
              <th className="n">Điểm</th>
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
                  <div className="mk-row mk-perf-line">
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
                <Num label="Post" value={r.post} />
                <Num label="Video ngắn" value={r.video} />
                <Num label="Video dài" value={r.long} />
                <td data-l="Buổi quay" className="n mk-muted">—</td>
                <td data-l="Điểm">
                  <div className="mk-row mk-perf-line">
                    <div className="mk-bar mk-perf-grow">
                      <i style={{ width: `${(r.points / mx) * 100}%`, background: 'var(--mk-pri)' }} />
                    </div>
                    <b className="mk-perf-pts">{dec(r.points)}</b>
                  </div>
                </td>
                <Num label="Điểm/ngày" value={r.pointsPerDay} />
                <Num label="Giờ làm" value={r.hours} />
                <Num label="Giờ/điểm" value={r.hoursPerPoint} />
                <Num label="Đúng hạn" value={r.onTime} text={pct(r.onTime)} />
                <Num label="Duyệt lần đầu" value={r.firstPass} text={pct(r.firstPass)} />
                <Num label="Sao TB" value={r.stars} />
              </tr>
            ))}
            {!rows.length && (
              <tr>
                <td colSpan={12} className="mk-muted mk-perf-none">{d.scope === 'all' && !viewAs ? 'Chưa có nhân sự trong kỳ này.' : 'Không có dòng nhân sự nào để hiện.'}</td>
              </tr>
            )}
          </tbody>
        </table>
      </MktCard>
      {/* <p className="mk-small mk-muted">
        Điểm quy đổi: Post = {ptText(d.points.post)}, Video ngắn = {ptText(d.points.video)}, Video dài = {ptText(d.points.long)}{d.points.long === 16 ? ' (khoảng 4 ngày dựng)' : ''}, loại tự thêm theo điểm đã đặt. Task được tính khi Head MKT đã duyệt, theo ngày nộp bản được duyệt. Người làm và người viết content đều được tính đủ điểm; task nhiều người thì cả phòng và KPI page chỉ tính một lần. Giờ làm là tổng thời gian từ lúc bấm Bắt đầu tới Tạm dừng hoặc Hoàn thành.
      </p> */}
    </>
  )
}
