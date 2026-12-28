/* 8 ô tổng quan của tab Hiệu suất. o = overview, leads = số lead máy chủ trả; ô chưa có nguồn số liệu (reach) hiện mờ */
import { pct } from '../../lib/mktEngine'
import { dec } from '../../lib/perfFormat'

const NO_DATA = 'chưa có số liệu'

function Tile({ label, value = '—', note = NO_DATA, noteClass, empty }) {
  return (
    <div className={empty ? 'mk-perf-nodata' : undefined}>
      <small>{label}</small>
      <b>{value}</b>
      <span className={noteClass}>{note}</span>
    </div>
  )
}

export default function PerfOverview({ o, leads }) {
  const top = leads.top
  return (
    <div className="mk-kpis">
      <Tile label="Post đã đăng" value={o.posts} note={`${o.postsWaiting} bài đang chờ đăng`} />
      <Tile label="Video đã đăng" value={o.videos + o.longs} note={`${o.videos} video ngắn · ${o.longs} video dài`} />
      <Tile label="Reach cao nhất" empty />
      <Tile label="Page nhiều lead nhất" value={top ? `${top.total} lead` : undefined}
        note={top ? `${top.name} · ${Math.round(top.total / leads.fromPages * 100)}% lead từ page` : 'chưa có lead'} />
      <Tile label="Đăng đúng lịch" value={pct(o.onSchedule)} note={`${o.overdue} bài tới lịch mà chưa đăng`} noteClass={o.overdue ? 'mk-bad-txt' : undefined} />
      <Tile label="Buổi quay" value={o.shoots} note={`đã quay · ${o.shootsCancelled} buổi hủy`} />
      <Tile label="Tổng reach" empty />
      <Tile label="Duyệt lần đầu" value={pct(o.firstPass)} note={`${dec(o.points)} điểm · ${dec(o.pointsPerDay)} điểm/ngày`} />
    </div>
  )
}
