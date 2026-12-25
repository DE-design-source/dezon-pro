/* Logic, hằng số dữ liệu, công thức hiệu suất và phân bổ chi phí cho trang Marketing demo. */
import { REAL } from '../data/mktRealData'

/* ---------- Định dạng & ngày tháng ---------- */
export const num = v => +String(v || '').replace(/[^\d]/g, '') || 0
export const fmt = n => Math.round(n || 0).toLocaleString('vi-VN')
export const fmtM = n => {
  const v = n || 0
  return Math.abs(v) >= 1e6 ? (v / 1e6).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + ' tr' : fmt(v)
}
export const pad = n => String(n).padStart(2, '0')
export const ymd = d => d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate())
export const parseDate = s => { const a = s.split('-'); return new Date(+a[0], a[1] - 1, +a[2]) }
export const addD = (d, n) => { const x = new Date(d); x.setDate(x.getDate() + n); return x }
export const dm = s => { const d = typeof s === 'string' ? parseDate(s) : new Date(s); return pad(d.getDate()) + '/' + pad(d.getMonth() + 1) }
export const hm = t => { const d = new Date(t); return pad(d.getHours()) + ':' + pad(d.getMinutes()) }
export const dur = ms => { const m = Math.round(ms / 6e4); return m < 60 ? m + ' phút' : Math.floor(m / 60) + 'g' + (m % 60 ? pad(m % 60) : '') }
export const monday = d => { const x = new Date(d); x.setHours(0, 0, 0, 0); x.setDate(x.getDate() - ((x.getDay() + 6) % 7)); return x }
export const dim = s => { const d = parseDate(s.length === 7 ? s + '-01' : s); return new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate() }
export const pct = v => (v == null ? '—' : Math.round(v * 100) + '%')
export const fsz = b => (!b ? '' : b >= 1e6 ? (b / 1e6).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + ' MB' : Math.round(b / 1e3) + ' KB')
export const DOW = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']

export const todayDate = () => { const d = new Date(); d.setHours(0, 0, 0, 0); return d }
export const TODAY = todayDate()
export const TS = ymd(TODAY)

/* ---------- Danh mục tham chiếu ---------- */
export const PAGES = [
  { id: 'decox', name: 'Decox', team: 'BRANDS', code: 'D.F', ch: 'Facebook Decox', ads: 1140000, lr: 0.5 },
  { id: 'design', name: 'Decox Design', team: 'BRANDS', code: 'DE.F', ch: 'Facebook Design', ads: 310000, lr: 0.15 },
  { id: 'dezon', name: 'Dezon', team: 'BRANDS', code: 'Z', ch: 'Facebook Dezon', ads: 180000, lr: 0.1 },
  { id: 'indust', name: 'Indust Design', team: 'BRANDS', code: 'ID.F', ch: 'Facebook Indust Design (cần thêm kênh)', ads: 120000, lr: 0.05 },
  { id: 'mas', name: 'MAS Architects', team: 'BRANDS', code: 'M.F', ch: 'Facebook MAS Architects (cần thêm kênh)', ads: 100000, lr: 0.05 },
  { id: 'dc', name: 'Decox Construction', team: 'THAU', code: 'DC.F', ch: 'Facebook Decox Construction', ads: 470000, lr: 0.2 },
  { id: 'kp', name: 'Kiến Phong Legend', team: 'THAU', code: 'KP', ch: 'Facebook Kiến Phong', ads: 1030000, lr: 0.3 },
  { id: 'smt', name: 'Smart Cons Tech', team: 'THAU', code: 'SMT', ch: 'Facebook Smart Cons Tech', ads: 520000, lr: 0.2 },
  { id: 'hmc', name: 'HMcons', team: 'THAU', code: 'HMC', ch: 'Facebook HM Cons', ads: 720000, lr: 0.25 },
  { id: 'hmp', name: 'Hoàng Minh Phát', team: 'THAU', code: 'HMP', ch: 'Facebook Hoàng Minh Phát', ads: 560000, lr: 0.2 },
  { id: 'tn', name: 'Tín Nghĩa', team: 'THAU', code: 'TN', ch: 'Facebook Tín Nghĩa', ads: 490000, lr: 0.35 },
  { id: 'vt', name: 'Vua Thầu', team: 'THAU', code: 'VT', ch: 'Facebook Vua Thầu', ads: 430000, lr: 0.2 },
]
export const PG = Object.fromEntries(PAGES.map(p => [p.id, p]))
export const XCH = [
  { id: 'gg', page: 'decox', name: 'Ads Google Website', cost: true, ads: 250000, lr: 0.1 },
  { id: 'zalo', page: 'decox', name: 'Zalo', cost: false, lr: 0.15 },
  { id: 'hotline', page: 'decox', name: 'Hotline', cost: false, lr: 0.1 },
]
export const CHANNELS = [...PAGES.map(p => ({ id: p.id, page: p.id, name: p.ch, cost: true })), ...XCH]
export const chOf = l => l.ch || l.page
export const DZ_ORDER = ['gg', 'decox', 'design', 'dc', 'kp', 'smt', 'hmc', 'hmp', 'tn', 'vt', 'dezon', 'indust', 'mas', 'zalo', 'hotline']
export const dzSort = (a, b) => DZ_ORDER.indexOf(a.id) - DZ_ORDER.indexOf(b.id)

export const TEAMN = { BRANDS: 'Team BRANDS', THAU: 'Team THẦU' }
export const TYPES = { post: 'Post', video: 'Video ngắn', long: 'Video dài', quay: 'Buổi quay' }
/* Page / loại người dùng tự thêm (S.custom = {pages: [{id, name, team, code}], types: [{id, name}]}, điểm loại ở S.settings.k):
   gắn vào PAGES, PG, CHANNELS, TYPES dùng chung của trang (gọi lại an toàn nhiều lần) */
export function applyCustom(S) {
  const c = (S && S.custom) || {}
  ;(c.pages || []).forEach(p => {
    if (PG[p.id]) return
    const pg = { ads: 0, lr: 0, ch: 'Facebook ' + p.name, ...p }
    PAGES.push(pg)
    PG[pg.id] = pg
    CHANNELS.splice(PAGES.length - 1, 0, { id: pg.id, page: pg.id, name: pg.ch, cost: true })
  })
  ;(c.types || []).forEach(t => { if (!TYPES[t.id]) TYPES[t.id] = t.name })
  return S
}
export const codeOf = name => (String(name || '').trim().split(/\s+/).filter(Boolean).map(w => w[0]).join('').toUpperCase().slice(0, 3) || 'P') + '.F'
export const ST = { todo: 'Cần làm', doing: 'Đang làm', review: 'Chờ duyệt', fix: 'Cần sửa', approved: 'Đã duyệt', posted: 'Đã đăng', cancel: 'Đã hủy' }
export const CANCEL_R = [
  'Mưa lớn, công trình không quay được',
  'Chủ nhà dời lịch sang tuần sau',
  'Diễn viên báo bận đột xuất',
  'Công trình chưa hoàn thiện hạng mục cần quay',
]
export const FLOW = ['todo', 'doing', 'review', 'approved', 'posted']
export const FLEX = ['dezon']
export const AB = { thai: 'Tá', thao: 'Tả', hang: 'MH' }
export const RP = [
  ['today', 'Hôm nay'],
  ['week', 'Tuần này'],
  ['lweek', 'Tuần trước'],
  ['month', 'Tháng này'],
  ['lmonth', 'Tháng trước'],
  ['30', '30 ngày'],
  ['custom', 'Tùy chọn'],
]
export const CK = [
  ['ns', 'Nhân sự', 'var(--mk-ck-ns)'],
  ['tb', 'Thiết bị', 'var(--mk-ck-tb)'],
  ['pm', 'Phần mềm', 'var(--mk-ck-pm)'],
  ['ps', 'Phát sinh', 'var(--mk-ck-ps)'],
  ['ads', 'Ads', 'var(--mk-ck-ads)'],
]
export const POS = [
  ['Content Creator', 'content'],
  ['Media', 'prod'],
  ['Intern Media', 'prod'],
  ['Intern Content Creator', 'prod'],
  ['Intern Video', 'prod'],
  ['Chạy ads', 'ads'],
  ['CTV trả theo job', 'ctv'],
]
export const PAL = ['#1a56c4', '#0f766e', '#7c3aed', '#db2777', '#ea580c', '#0891b2', '#4d7c0f', '#be123c', '#a16207', '#475569', '#b91c1c']
const PAL_VARS = PAL.map((hex, i) => [hex, `var(--mk-av-${i})`])
const PAL_MAP = Object.fromEntries(PAL_VARS)
export const avatarColorVar = c => PAL_MAP[String(c || '').toLowerCase()] || 'var(--mk-av-fallback)'

export const STAFF0 = [
  { id: 'hang', name: 'Minh Hằng', ab: 'MH', pos: 'Head Marketing', team: 'ALL', role: 'head', sal: 18e6, does: 'Duyệt cuối mọi task, chạy ads các page còn lại', c: '#1a56c4' },
  { id: 'thai', name: 'Thái', ab: 'Tá', pos: 'Media 2 · thiết kế, quay', team: 'ALL', role: 'prod', sal: 16e6, does: 'Post, video ngắn, buổi quay', c: '#0f766e' },
  { id: 'vu', name: 'Vũ', pos: 'Media 3 · dựng video', team: 'ALL', role: 'prod', sal: 15e6, does: 'Video ngắn, video dài, buổi quay', c: '#7c3aed' },
  { id: 'phuong', name: 'Phượng', pos: 'Content BRANDS', team: 'BRANDS', role: 'content', sal: 9e6, does: 'Content mọi task BRANDS', c: '#db2777' },
  { id: 'minh', name: 'Minh', pos: 'Video, quay', team: 'BRANDS', role: 'prod', sal: 8.5e6, does: 'Video ngắn, buổi quay', c: '#ea580c' },
  { id: 'quynh', name: 'Quỳnh', pos: 'Thiết kế', team: 'BRANDS', role: 'prod', sal: 8e6, does: 'Post', c: '#0891b2' },
  { id: 'dai', name: 'Đại', pos: 'Dựng phim', team: 'BRANDS', role: 'prod', sal: 9e6, does: 'Video ngắn, video dài (podcast Dezon)', c: '#4d7c0f' },
  { id: 'thao', name: 'Thảo', ab: 'Tả', pos: 'Content THẦU', team: 'THAU', role: 'content', sal: 8e6, does: 'Content mọi task THẦU', c: '#be123c' },
  { id: 'my', name: 'My', pos: 'Thiết kế, đăng bài', team: 'THAU', role: 'prod', sal: 7e6, does: 'Post', c: '#a16207' },
  { id: 'hoang', name: 'Hoàng', pos: 'Video diễn viên', team: 'THAU', role: 'prod', sal: 6.5e6, does: 'Video ngắn, buổi quay', c: '#475569' },
  { id: 'nghia', name: 'Nghĩa', pos: 'Chạy ads', team: 'ADS', role: 'ads', sal: 5e6, does: 'Ads Kiến Phong, Smart Cons, HMcons, Hoàng Minh Phát, Tín Nghĩa', pages: ['kp', 'smt', 'hmc', 'hmp', 'tn'], c: '#b91c1c' },
]
export const KPI0 = {
  decox: { post: 15, video: 6, long: 0, quay: 1 },
  design: { post: 15, video: 6, long: 0, quay: 1 },
  dezon: { post: 8, video: 23, long: 3, quay: 3 },
  indust: { post: 11, video: 0, long: 0, quay: 0 },
  mas: { post: 11, video: 0, long: 0, quay: 0 },
  dc: { post: 26, video: 15, long: 0, quay: 1 },
  kp: { post: 26, video: 15, long: 0, quay: 1 },
  smt: { post: 26, video: 15, long: 0, quay: 2 },
  hmc: { post: 26, video: 15, long: 0, quay: 1 },
  hmp: { post: 26, video: 15, long: 0, quay: 1 },
  tn: { post: 26, video: 15, long: 0, quay: 2 },
  vt: { post: 26, video: 15, long: 0, quay: 1 },
}
export const STAFF_FIX = {
  hang: { name: 'Minh Hằng', full: 'Nguyễn Thị Minh Hằng', pos: 'Head MKT' },
  phuong: { full: 'Nguyễn Thị Thu Phượng', pos: 'Content Creator Brand' },
  thao: { full: 'Trịnh Hồ Nguyên Thảo', pos: 'Content Creator Thầu' },
  thai: { full: 'Nguyễn Quang Thái', pos: 'Media' },
  vu: { full: 'Phạm Hoài Vũ', pos: 'Media' },
  minh: { name: 'Hồng Minh', ab: 'HM', full: 'Nguyễn Thị Hồng Minh', pos: 'Intern Media' },
  my: { full: 'Hà My', pos: 'Intern Content Creator' },
  quynh: { full: 'Hồ Trúc Quỳnh', pos: 'Intern Media' },
}
export const ORDER = ['hang', 'phuong', 'thao', 'thai', 'vu', 'my', 'minh', 'quynh', 'nghia', 'hoang', 'dai']
export const EQ0 = [
  ['a7iii', 'Sony A7 III', 944444, 1], ['a7s', 'Sony A7S III', 2083333, 1], ['l50', 'Lens FE 1.8/50', 166667, 1],
  ['tam', 'Lens Tamron 17-28mm', 444444, 1], ['tri', 'Tripod (3)', 83333, 1], ['zsyb', 'Đèn ZSYB 500GRB', 72222, 1],
  ['yzyb', 'Đèn YZYB Y500S', 111111, 1], ['soft', 'Softbox (2)', 83333, 1], ['dji', 'Mic DJI', 47222, 1],
  ['rode', 'Mic RODE (2)', 208333, 1], ['pmic', 'Mic chân podcast (2)', 194444, 1], ['pc', 'Máy tính dựng (4)', 833333, 0],
  ['nas', 'Ổ cứng Synology 12TB', 305556, 0],
]
export const SW0 = [
  ['Adobe Creative Cloud', 133333, 1600000, 'y'], ['CapCut Pro', 93333, 1120000, 'y'],
  ['Render video AI', 780000, 780000, 'm'], ['Công cụ AI khác', 600000, 600000, 'm'], ['Claude', 5300000, 5300000, 'm'],
]
export const EQ_REAL = {
  a7iii: [34e6, 1], a7s: [75e6, 1], l50: [6e6, 1], tam: [16e6, 1], tri: [1e6, 3], zsyb: [2.6e6, 1],
  yzyb: [4e6, 1], soft: [1.5e6, 2], dji: [1.7e6, 1], rode: [3.75e6, 2], pmic: [3.5e6, 2], pc: [7.5e6, 4], nas: [11e6, 1],
}

export const KEY = 'dezonMktDemo.v1'
export const UI0 = {
  tab: 'tasks', me: 'hang', list: 'review', q: '', fp: '', grp: 'week', vm: 'kb', vmDefV: 1,
  rp: 'month', from: '', to: '', cm: 'all', cpg: '', cal: 0, calm: 'pub', calT: '', calP: '',
  collapsed: {}, open: null, star: 4, salShow: false, salM: TS.slice(0, 7), kpiEdit: false,
}

/* ---------- Hàm tiện ích nghiệp vụ ---------- */
export const contentOf = team => (team === 'BRANDS' ? 'phuong' : team === 'THAU' ? 'thao' : null)
export const cOf = t => (t.contentBy !== undefined ? t.contentBy : contentOf(t.team))
export const people = t => { const c = cOf(t); return c && !t.who.includes(c) ? [...t.who, c] : t.who }
export const nameOf = (id, staff) => { const s = (staff || []).find(x => x.id === id); return s ? s.name : id }
export const fullOf = s => s.full || s.name
export const active = (s, d) => !s.left || (d || TS) < s.left
export const goneIn = (s, ym) => !!s.left && (s.left.slice(0, 7) < ym || (s.left.slice(0, 7) === ym && s.left.endsWith('-01')))
export const K = (S, t) => +S.settings.k[t] || 0
export const pubOf = t => {
  if (t.type === 'quay') return null
  const p = t.pub || { d: t.res ? t.res.date : ymd(addD(parseDate(t.dl), 1)), time: '19:30' }
  if (t.res && p.d > t.res.date) return { ...p, d: t.res.date }
  return p
}
export const lateOf = t => !['approved', 'posted', 'review'].includes(t.st) && t.dl < TS
export const workMs = (t, by) => t.ses.filter(x => !by || x.by === by).reduce((a, x) => a + ((x.e || Date.now()) - x.s), 0)
export const openSes = (t, by) => t.ses.find(x => x.by === by && !x.e)
export const canTime = (t, m) => people(t).includes(m) && ['todo', 'doing', 'fix'].includes(t.st)
export const allowedTabsForRole = role => (role === 'head' ? ['tasks', 'perf', 'ads', 'cost', 'staff'] : role === 'ads' ? ['tasks', 'perf', 'ads'] : ['tasks', 'perf'])
export const listDefs = (m, head) => {
  const L = [['mine', 'Việc của tôi', t => people(t).includes(m) && t.st !== 'posted' && t.st !== 'cancel' && !(t.type === 'quay' && t.st === 'approved')]]
  if (head) L.push(['review', 'Chờ tôi duyệt', t => t.st === 'review'])
  L.push(['BRANDS', 'Team BRANDS', t => t.team === 'BRANDS'], ['THAU', 'Team THẦU', t => t.team === 'THAU'], ['done', 'Đã hoàn thành', t => t.st === 'posted' || t.st === 'approved'])
  return L
}

/* ---------- Khởi tạo & chuẩn hoá dữ liệu thật ---------- */
export function fixEq(e) {
  if (e.price == null) { e.price = Math.round(e.dep * 36); e.years = 3 }
  if (e.qty == null) {
    const m = /\s*\((\d+)\)\s*$/.exec(e.name || '')
    const r = EQ_REAL[e.id]
    e.qty = m ? +m[1] : 1
    if (m) e.name = e.name.replace(m[0], '')
    if (r && Math.abs(e.price - Math.round(e.dep * 36)) < 100 && r[1] === e.qty) e.price = r[0]
    else if (e.qty > 1) e.price = Math.round(e.price / e.qty)
    e.dep = Math.round(e.qty * e.price / ((+e.years || 1) * 12))
  }
}

export function workSes(a, b, who) {
  const A = new Date(a), B = new Date(b), out = []
  if (!(B > A)) return out
  for (let d = new Date(A.getFullYear(), A.getMonth(), A.getDate()); d <= B; d = addD(d, 1)) {
    if (d.getDay() === 0 && ymd(d) !== ymd(A) && ymd(d) !== ymd(B)) continue
    ;[[8, 12], [13, 18.5]].forEach(([h0, h1]) => {
      const s0 = Math.max(A.getTime(), d.getTime() + h0 * 36e5)
      const e0 = Math.min(B.getTime(), d.getTime() + h1 * 36e5)
      if (e0 > s0) who.forEach(w => out.push({ by: w, s: s0, e: e0 }))
    })
  }
  return out
}

function mulberry(a) {
  return () => {
    a |= 0
    a = (a + 0x6D2B79F5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

export function addX(o, rnd) {
  Object.keys(o.ads || {}).forEach(s => {
    const dd = o.ads[s]
    if (dd.gg == null) dd.gg = Math.round(250000 * (0.7 + rnd() * 0.6) / 1000) * 1000
    XCH.forEach(c => {
      let n = 0
      const L = Math.exp(-c.lr)
      let q = rnd()
      while (q > L) { n++; q *= rnd() }
      for (let i = 0; i < n; i++) o.leads.push({ d: s, page: c.page, ch: c.id, post: null, closed: rnd() < 0.12 })
    })
  })
  o.v = 2
  return o
}

export function applyReal(o) {
  const H = (ds, hh) => parseDate(ds).getTime() + hh * 36e5
  const tasks = []
  REAL.tasks.forEach(r => {
    const P = PG[r.page]
    if (!P) return
    const t = {
      id: r.id, team: P.team, page: r.page, type: r.type, title: r.title, who: r.who.slice(), dl: r.d,
      created: H(r.d, -39), by: 'hang',
      desc: r.type === 'quay' ? 'Lịch quay lấy từ Lark Calendar.' : 'Task lấy từ Lark (' + (P.team === 'BRANDS' ? 'danh sách BRANDS' : 'danh sách THẦU') + ').',
      ses: [], returns: 0, stars: 0, res: null, costs: [], cm: [], log: [], draft: [], draftCap: '', prod: [], src: 'lark',
    }
    if (r.page === 'dezon') t.contentBy = 'phuong'
    t.log.push({ at: t.created, by: 'hang', txt: 'đã tạo task và giao cho ' + t.who.map(w => nameOf(w, o.staff)).join(', ') })
    if (r.k === 'shoot') {
      t.created = H(r.d, -63)
      t.log[0].at = t.created
      t.shoot = { time: r.time, place: r.title.replace(/^\[[^\]]+\]\s*/, ''), equip: [] }
      if (r.d <= TS) {
        t.st = 'approved'
        t.doneAt = H(r.d, 17)
        t.log.push({ at: t.doneAt, by: t.who[0], txt: 'bấm Đã quay xong' })
      } else t.st = 'todo'
    } else if (r.k === 'done') {
      t.doneAt = H(r.d, 17)
      const tm = REAL.times[r.id]
      if (tm) {
        t.dl = tm[1].slice(0, 10)
        t.ses = workSes(tm[0], tm[1], t.who)
        if (t.ses.length) t.log.splice(1, 0, { at: t.ses[0].s, by: t.who[0], txt: 'bắt đầu (giờ trên Lark)' })
      }
      t.log.push({ at: t.doneAt, by: t.who[0], txt: 'hoàn thành trên Lark' })
      if (r.pub > TS) {
        t.st = 'approved'
        t.pub = { d: r.pub, time: '' }
      } else {
        t.st = 'posted'
        const pd = r.pub < r.d ? r.d : r.pub
        t.pub = { d: r.pub, time: '' }
        t.res = { link: '', date: pd, reach: null, eng: null }
        t.log.push({ at: H(pd, 19), by: t.who[0], txt: 'đánh dấu Đã đăng' })
      }
    } else {
      t.st = r.d < TS ? 'doing' : 'todo'
      t.pub = { d: r.pub, time: '' }
    }
    tasks.push(t)
  })
  o.tasks = tasks
  o.ads = JSON.parse(JSON.stringify(REAL.ads))
  o.leads = REAL.leads.map(l => ({ ...l }))
  o.notes = []
  o.seq = 1000
  o.ui = { ...UI0, ...(o.ui || {}), open: null, list: 'THAU' }
  o.realV = 2
  return o
}

export function fixStaff(o) {
  if ((o.staffV || 0) < 2) {
    o.staff.forEach(x => Object.assign(x, STAFF_FIX[x.id] || {}))
    o.staffV = 2
  }
  if (o.staffV < 3) {
    o.staff.forEach(x => {
      if (x.id === 'dai') Object.assign(x, { left: '2026-12-01', pos: 'Dựng phim · đã nghỉ từ 12/2026' })
      if (x.id === 'hoang') Object.assign(x, { role: 'ctv', sal: 0, rate: 300000, pos: 'CTV trả theo job', does: 'Video diễn viên' })
    })
    o.tasks.forEach(t => {
      if (t.who.includes('dai') && t.dl >= '2026-12-01') {
        t.who = t.who.map(w => (w === 'dai' ? 'vu' : w)).filter((w, i, a) => a.indexOf(w) === i)
        t.ses.forEach(x => { if (x.by === 'dai') x.by = 'vu' })
        if (t.prod) t.prod.forEach(v => { if (v.by === 'dai') v.by = 'vu' })
      }
    })
    o.staffV = 3
  }
  if (o.staffV < 4) {
    o.staff.forEach(x => { if (x.id === 'dai') x.pos = 'Dựng phim' })
    o.staffV = 4
  }
  if ((o.settings.kpiV || 0) < 2) {
    Object.keys(KPI0).forEach(k => { o.settings.kpi[k] = { ...KPI0[k], quay: (o.settings.kpi[k] || KPI0[k]).quay } })
    o.settings.kpiV = 2
  }
  if ((o.settings.kpiV || 0) < 3) {
    o.settings.teamQuay = { BRANDS: 4, THAU: 4 }
    Object.keys(o.settings.kpi).forEach(k => { o.settings.kpi[k].quay = 0 })
    o.settings.kpiV = 3
  }
  o.staff.sort((a, b) => {
    const i = ORDER.indexOf(a.id), j = ORDER.indexOf(b.id)
    return (i < 0 ? 50 : i) - (j < 0 ? 50 : j)
  })
  if ((o.realV || 0) < 2) applyReal(o)
  ;(o.settings.equip || []).forEach(fixEq)
  ;(o.settings.soft || []).forEach(x => {
    if (x.cost == null) {
      const sw = SW0.find(z => z[0] === x.name)
      x.cost = sw ? sw[2] : x.m
      x.cyc = sw ? sw[3] : 'm'
    }
  })
  return o
}

export function fresh() {
  const settings = {
    k: { post: 1, video: 2, long: 16, quay: 3 },
    h: { post: 2, video: 4, long: 32, quay: 6 },
    kpi: JSON.parse(JSON.stringify(KPI0)),
    teamQuay: { BRANDS: 4, THAU: 4 },
    kpiV: 3,
    equip: EQ0.map(e => ({ id: e[0], name: e[1], dep: e[2], shoot: !!e[3] })),
    soft: SW0.map(s => ({ name: s[0], m: s[1], cost: s[2], cyc: s[3] })),
    adsKpi: { nghia: { base: 5e6, moc: 35, atMoc: 5e6, h1: 7e5, h2: 3e4, start: 35, min: 30 } },
  }
  const staff = STAFF0.map(s => ({ ...s, hist: {} }))
  const o = { v: 2, tasks: [], leads: [], ads: {}, settings, staff, notes: [], seq: 1000, ui: { ...UI0 } }
  return fixStaff(applyReal(o))
}

export function loadMktState() {
  return applyCustom(loadRaw())
}

function loadRaw() {
  try {
    const j = localStorage.getItem(KEY)
    if (j) {
      const o = JSON.parse(j)
      if (o && o.tasks && o.v === 2) {
        if (!o.ui) o.ui = {}
        if (!o.ui.vmDefV) { o.ui.vm = 'kb'; o.ui.vmDefV = 1 }
        return fixStaff(o)
      }
      if (o && o.tasks && o.v === 1) {
        if (!o.ui) o.ui = {}
        if (!o.ui.vmDefV) { o.ui.vm = 'kb'; o.ui.vmDefV = 1 }
        return fixStaff(addX(o, mulberry(7)))
      }
    }
  } catch { /* bỏ qua lỗi JSON */ }
  return fresh()
}

export function saveMktState(S) {
  try { localStorage.setItem(KEY, JSON.stringify(S)) } catch { /* đầy bộ nhớ */ }
}

/* ---------- Kỳ thời gian & tính toán ---------- */
export function getRange(ui) {
  const t = TODAY
  let f, e
  if (ui.rp === 'today') f = e = t
  else if (ui.rp === 'week') { f = monday(t); e = t }
  else if (ui.rp === 'lweek') { f = addD(monday(t), -7); e = addD(f, 6) }
  else if (ui.rp === 'lmonth') { f = new Date(t.getFullYear(), t.getMonth() - 1, 1); e = new Date(t.getFullYear(), t.getMonth(), 0) }
  else if (ui.rp === '30') { f = addD(t, -29); e = t }
  else if (ui.rp === 'custom' && ui.from && ui.to) {
    f = parseDate(ui.from)
    e = parseDate(ui.to)
    if (e < f) [f, e] = [e, f]
  } else { f = new Date(t.getFullYear(), t.getMonth(), 1); e = t }
  return { from: ymd(f), to: ymd(e) }
}
export const datesInRange = R => { const a = []; for (let d = parseDate(R.from); ymd(d) <= R.to; d = addD(d, 1)) a.push(ymd(d)); return a }
export const inR = (ts, R) => { if (ts == null) return false; const d = typeof ts === 'string' ? ts : ymd(new Date(ts)); return d >= R.from && d <= R.to }
export const workdays = R => datesInRange(R).filter(d => parseDate(d).getDay() !== 0).length
export const doneIn = (S, R) => S.tasks.filter(t => (t.st === 'approved' || t.st === 'posted') && t.doneAt && inR(t.doneAt, R))
export const getSal = (s, ym) => (s.role === 'ctv' || goneIn(s, ym) ? 0 : s.hist && s.hist[ym] != null ? s.hist[ym] : s.sal)
export const leadsIn = (S, R) => S.leads.filter(l => inR(l.d, R))

export function calcPerf(S, R) {
  const done = doneIn(S, R)
  const L = leadsIn(S, R)
  return S.staff
    .filter(s => (s.role === 'prod' || s.role === 'content') && (!s.left || s.left > R.from))
    .map(s => {
      const mine = done.filter(t => people(t).includes(s.id))
      const c = { post: 0, video: 0, long: 0, quay: 0 }
      mine.forEach(t => { c[t.type]++ })
      const ids = new Set(mine.map(t => t.id))
      const hrs = S.tasks.reduce((a, t) => a + t.ses.filter(x => x.by === s.id && x.e && inR(x.s, R)).reduce((b, x) => b + x.e - x.s, 0), 0) / 36e5
      const n = mine.length
      const st = mine.filter(t => t.stars)
      return {
        s, c, n,
        pts: mine.reduce((a, t) => a + K(S, t.type), 0),
        hrs,
        ontime: n ? mine.filter(t => ymd(new Date(t.doneAt)) <= t.dl).length / n : null,
        first: n ? mine.filter(t => !t.returns).length / n : null,
        stars: st.length ? st.reduce((a, t) => a + t.stars, 0) / st.length : null,
        leads: L.filter(l => ids.has(l.post)).length,
      }
    })
}

export function adsPay(S, s, ym) {
  const k = S.settings.adsKpi[s.id] || {}
  const L = S.leads.filter(l => l.d.slice(0, 7) === ym && (s.pages || []).includes(l.page)).length
  const base = L >= k.min ? getSal(s, ym) : 0
  const x = L - k.start
  const bonus = L >= k.moc ? k.atMoc + k.h1 * x + k.h2 * x * x : 0
  return { L, base, bonus, total: base + bonus }
}

export function calcCosts(S, R) {
  const ds = datesInRange(R)
  const done = doneIn(S, R)
  const res = {}
  const un = { ns: 0, tb: 0 }
  PAGES.forEach(p => { res[p.id] = { ns: 0, tb: 0, pm: 0, ps: 0, ads: 0, lead: 0, closed: 0, pts: 0, post: 0, video: 0, long: 0, quay: 0 } })
  XCH.forEach(c => { res[c.id] = { ns: 0, tb: 0, pm: 0, ps: 0, ads: 0, lead: 0, closed: 0, pts: 0, post: 0, video: 0, long: 0, quay: 0 } })
  done.forEach(t => { if (res[t.page]) { res[t.page].pts += K(S, t.type); res[t.page][t.type] = (res[t.page][t.type] || 0) + 1 } })
  const totPts = PAGES.reduce((a, p) => a + res[p.id].pts, 0)
  const teamPts = { BRANDS: 0, THAU: 0 }
  PAGES.forEach(p => { teamPts[p.team] += res[p.id].pts })
  const part = (m, s) => ds.reduce((a, d) => (s && s.left && d >= s.left ? a : a + m(d.slice(0, 7)) / dim(d)), 0)
  const byPts = (amt, key) => {
    if (!totPts) { un[key === 'pm' ? 'tb' : key] += amt; return }
    PAGES.forEach(p => { res[p.id][key] += amt * res[p.id].pts / totPts })
  }
  const spend = {}
  CHANNELS.forEach(c => { spend[c.id] = c.cost ? ds.reduce((a, d) => a + ((S.ads[d] || {})[c.id] || 0), 0) : 0 })
  S.staff.forEach(s => {
    if (s.role === 'head') {
      const amt = part(ym => getSal(s, ym), s)
      ;['BRANDS', 'THAU'].forEach(T => {
        if (!teamPts[T]) { un.ns += amt / 2; return }
        PAGES.filter(p => p.team === T).forEach(p => { res[p.id].ns += (amt / 2) * res[p.id].pts / teamPts[T] })
      })
      return
    }
    if (s.role === 'ads') {
      const amt = part(ym => adsPay(S, s, ym).total)
      const pg = s.pages || []
      const sp = pg.reduce((a, p) => a + (spend[p] || 0), 0)
      pg.forEach(p => { if (res[p]) res[p].ns += sp ? amt * spend[p] / sp : amt / (pg.length || 1) })
      return
    }
    const amt = part(ym => getSal(s, ym), s)
    const mine = done.filter(t => people(t).includes(s.id))
    const tot = mine.reduce((a, t) => a + K(S, t.type), 0)
    if (!tot) { un.ns += amt; return }
    mine.forEach(t => { if (res[t.page]) res[t.page].ns += amt * K(S, t.type) / tot })
  })
  const shoots = S.tasks.filter(t => t.type === 'quay' && t.st === 'approved' && inR(t.dl, R))
  S.settings.equip.forEach(e => {
    const amt = part(() => +e.dep || 0)
    if (!e.shoot) { byPts(amt, 'tb'); return }
    const us = shoots.filter(t => t.shoot && t.shoot.equip.includes(e.id))
    if (!us.length) { un.tb += amt; return }
    us.forEach(t => { if (res[t.page]) res[t.page].tb += amt / us.length })
  })
  byPts(part(() => S.settings.soft.reduce((a, s) => a + (+s.m || 0), 0)), 'pm')
  S.staff.filter(x => x.role === 'ctv').forEach(c => {
    done.forEach(t => { if (t.who.includes(c.id) && res[t.page]) res[t.page].ps += +c.rate || 0 })
  })
  S.tasks.forEach(t => {
    if (!t.costs.length || !res[t.page]) return
    const d = t.type === 'quay' ? t.dl : t.doneAt ? ymd(new Date(t.doneAt)) : t.dl
    if (inR(d, R)) res[t.page].ps += t.costs.reduce((a, c) => a + (+c.amt || 0), 0)
  })
  CHANNELS.forEach(c => { res[c.id].ads = spend[c.id] })
  leadsIn(S, R).forEach(l => { const r = res[chOf(l)]; if (r) { r.lead++; if (l.closed) r.closed++ } })
  PAGES.forEach(p => {
    const r = res[p.id]
    const inn = r.ns + r.tb + r.pm + r.ps
    const per = r.pts ? inn / r.pts : 0
    const ty = { post: r.post * K(S, 'post') * per, video: r.video * K(S, 'video') * per, long: r.long * K(S, 'long') * per }
    const q = r.quay * K(S, 'quay') * per
    const vp = ty.video + ty.long
    if (q) {
      if (vp) { ty.video += q * ty.video / vp; ty.long += q * ty.long / vp }
      else if (ty.post) ty.post += q
      else ty.video += q
    }
    if (!r.pts && inn) {
      const c = r.post + r.video + r.long
      if (c) { ty.post = inn * r.post / c; ty.video = inn * r.video / c; ty.long = inn * r.long / c }
    }
    r.ty = ty
  })
  return { res, un }
}

/* ---------- Đọc file ảnh / video / tài liệu kèm ảnh thu nhỏ ---------- */
export function readDroppedFiles(files) {
  return Promise.all([...files].map(f => new Promise(resolve => {
    const it = { k: /^image\//.test(f.type) ? 'img' : /^video\//.test(f.type) ? 'video' : 'file', name: f.name, size: f.size }
    if (it.k !== 'img') { resolve(it); return }
    const url = URL.createObjectURL(f)
    const im = new Image()
    im.onload = () => {
      try {
        const sc = Math.min(1, 320 / Math.max(im.width, im.height))
        const c = document.createElement('canvas')
        c.width = Math.round(im.width * sc)
        c.height = Math.round(im.height * sc)
        c.getContext('2d').drawImage(im, 0, 0, c.width, c.height)
        it.thumb = c.toDataURL('image/jpeg', 0.7)
      } catch { /* bỏ qua nếu canvas lỗi */ }
      URL.revokeObjectURL(url)
      resolve(it)
    }
    im.onerror = () => { URL.revokeObjectURL(url); resolve(it) }
    im.src = url
  })))
}

/* ---------- Helpers ghi log / thông báo / bấm giờ ---------- */
export function appendLog(t, by, txt) {
  t.log = [...t.log, { at: Date.now(), by, txt }]
}
export function appendNotify(notes, fromId, staff, to, txt, taskId) {
  if (!to || to === fromId) return notes
  const nm = nameOf(fromId, staff)
  return [{ to, at: Date.now(), txt: nm + ' ' + txt, task: taskId, read: false }, ...notes]
}
export function startTaskInList(tasks, taskId, m) {
  const now = Date.now()
  const target = tasks.find(x => x.id === taskId)
  if (!target) return tasks
  return tasks.map(t => {
    if (t.id !== taskId) {
      const open = openSes(t, m)
      if (!open) return t
      return {
        ...t,
        ses: t.ses.map(x => (x === open ? { ...x, e: now } : x)),
        log: [...t.log, { at: now, by: m, txt: 'tự tạm dừng vì chuyển sang "' + target.title + '"' }],
      }
    }
    const had = t.ses.some(x => x.by === m)
    return {
      ...t,
      st: t.st === 'todo' || t.st === 'fix' ? 'doing' : t.st,
      ses: [...t.ses, { by: m, s: now, e: null }],
      log: [...t.log, { at: now, by: m, txt: had ? 'bấm Tiếp tục' : 'bấm Bắt đầu' }],
    }
  })
}
export function pauseTaskInList(tasks, taskId, m) {
  const now = Date.now()
  return tasks.map(t => {
    if (t.id !== taskId) return t
    const open = openSes(t, m)
    if (!open) return t
    return {
      ...t,
      ses: t.ses.map(x => (x === open ? { ...x, e: now } : x)),
      log: [...t.log, { at: now, by: m, txt: 'bấm Tạm dừng' }],
    }
  })
}
