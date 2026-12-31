import { useEffect, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { uploadRaw, mediaUrl } from '../../api/files'
import { qsToast as toast, qsConfirm, qsAsk } from '../common/dialogs'

/* Ảnh công trình của dự án (dữ liệu phụ khoá 'anhDuAn', ảnh đầu = ảnh bìa). Mỗi phần tử là chuỗi URL (bản cũ, chưa phân phòng)
   hoặc {url, phong}.
   HeroSlider: trình chiếu đầu trang chi tiết - 1 ảnh lớn phủ kín khung 5:3 ở giữa trang (như dezon.vn), mũi tên trái / phải lướt qua,
   tối đa 8 chấm tròn dưới ảnh chỉ vị trí; bấm ảnh xem cỡ lớn, xem tất cả ở tab Hình ảnh;
   chưa có ảnh -> ô "Thêm hình ảnh dự án".
   ImageManager: tab Hình ảnh như trang dự án dezon.vn — mỗi phòng 1 hàng: tên phòng bên trái, dải ảnh cuộn ngang ‹ › bên phải;
   ô kéo thả / bấm để tải ảnh vào phòng đang chọn; mỗi ảnh có nút đặt làm ảnh bìa / đổi phòng / xoá.
   onSave(list) ghi lên máy chủ (ProjectDetail gọi api.setProjData). */
export const anhUrl_ = x => (x && typeof x === 'object' ? String(x.url || '') : String(x || ''))
const anhPhong_ = x => (x && typeof x === 'object' ? String(x.phong || '').trim() : '')
const anhOf_ = (url, phong) => (phong ? { url, phong } : url)
const KHAC = 'Chưa phân phòng'

const CHAM_MAX = 8
export function HeroSlider({ list: raw, onAdd, onView, readOnly }) {
  const list = raw.map(anhUrl_)
  const [idx, setIdx] = useState(0)
  const [bad, setBad] = useState(false)
  const n = list.length
  useEffect(() => { setIdx(i => (n ? Math.min(i, n - 1) : 0)) }, [n])
  useEffect(() => { setBad(false) }, [idx, list[idx]]) // eslint-disable-line react-hooks/exhaustive-deps
  if (!n && readOnly) return <div className="qs-pd-hero empty"><b>Chưa có hình ảnh dự án</b></div>
  if (!n) {
    return (
      <button type="button" className="qs-pd-hero empty" onClick={onAdd}>
        <span className="ic"><Icon name="upload" size={30} /></span>
        <b>Chưa có hình ảnh dự án</b>
        <span>Bấm để thêm ảnh công trình (ảnh đầu tiên là ảnh bìa)</span>
      </button>
    )
  }
  const cur = Math.min(idx, n - 1), src = mediaUrl(list[cur])
  const go = d => setIdx((cur + d + n) % n)
  // nhiều ảnh: chỉ hiện CHAM_MAX chấm quanh ảnh đang xem, không kéo thành một hàng dài
  const dau = Math.max(0, Math.min(cur - Math.floor(CHAM_MAX / 2), n - CHAM_MAX))
  return (
    <div className="qs-pd-hero">
      <div className="qs-pd-hbox">
        <button type="button" className="qs-pd-hslide" onClick={() => onView(src)} title={'Xem ảnh ' + (cur + 1) + ' / ' + n + ' cỡ lớn'}>
          {bad ? <span className="qs-pd-hbad"><Icon name="alert" size={18} /><span>Không tải được ảnh</span></span>
            : <img key={src} src={src} alt={'Ảnh dự án ' + (cur + 1)} onError={() => setBad(true)} />}
        </button>
        {n > 1 && <>
          <button type="button" className="qs-pd-hnav prev" onClick={() => go(-1)} title="Ảnh trước" aria-label="Ảnh trước"><Icon name="chevronRight" size={20} className="qs-pd-hflip" /></button>
          <button type="button" className="qs-pd-hnav next" onClick={() => go(1)} title="Ảnh sau" aria-label="Ảnh sau"><Icon name="chevronRight" size={20} /></button>
        </>}
      </div>
      {n > 1 && <div className="qs-pd-hdots">
        {list.slice(dau, dau + CHAM_MAX).map((u, k) => {
          const x = dau + k
          return <button type="button" key={x} className={x === cur ? 'on' : ''} title={'Ảnh ' + (x + 1) + ' / ' + n} aria-label={'Ảnh ' + (x + 1)} onClick={() => setIdx(x)} />
        })}
      </div>}
    </div>
  )
}

const isImg_ = f => /^image\//.test(f.type) || /\.(jpe?g|png|webp|gif|heic|avif|bmp)$/i.test(f.name)

/* Tab Hình ảnh: mỗi phòng 1 hàng, dải ảnh cuộn ngang; ảnh thêm qua nút "+ ảnh" của từng phòng (RoomRow) hoặc dán Ctrl+V.
   + các phòng. Thư mục: thư mục con cấp 1 = tên phòng (vd Verona/Phòng khách/a.jpg -> Phòng khách); ảnh lẻ vào phòng đang chọn. */
/* readOnly (dự án của Dezon được chia sẻ, chỉ xem): ảnh không có nút sửa */
export function ImageManager({ list, onSave, onView, inputRef, readOnly }) {
  const [prog, setProg] = useState(null)        // {done, total} khi đang tải lên
  const [phong, setPhong] = useState('')       // phòng gán cho ảnh lẻ thêm tiếp theo
  const own = useRef(null)
  const inp = inputRef || own
  const listRef = useRef(list)
  listRef.current = list
  // Nhóm theo phòng, giữ thứ tự gặp đầu tiên; ảnh chưa phân phòng xếp cuối. j = vị trí trong list (ảnh bìa = 0)
  const rooms = []
  const byName = {}
  list.forEach((x, j) => {
    const ten = anhPhong_(x) || KHAC
    if (!byName[ten]) rooms.push(byName[ten] = { ten, items: [] })
    byName[ten].items.push({ u: anhUrl_(x), j })
  })
  if (byName[KHAC]) rooms.push(rooms.splice(rooms.indexOf(byName[KHAC]), 1)[0])
  const ph0 = () => phong.trim()

  /* Tải lên [{file, phong}]: 3 file song song, giữ đúng thứ tự, lưu 1 lần khi xong */
  async function upload(items) {
    items = items.filter(x => isImg_(x.file))
    if (!items.length) { toast('Không có file ảnh (jpg, png, webp…)'); return }
    setProg({ done: 0, total: items.length })
    const out = new Array(items.length)
    let i = 0
    let loi = 0
    const worker = async () => {
      while (i < items.length) {
        const k = i++
        const it = items[k]
        try { const r = await uploadRaw(it.file); if (r && r.url) out[k] = anhOf_(r.url, it.phong) } catch (e) { loi++; if (loi <= 3) toast('Tải "' + it.file.name + '" lỗi: ' + e.message) }
        setProg(p => p && { ...p, done: p.done + 1 })
      }
    }
    await Promise.all([0, 1, 2].map(worker))
    setProg(null)
    const added = out.filter(Boolean)
    if (!added.length) return
    await onSave([...listRef.current, ...added])
    const ph = [...new Set(added.map(anhPhong_).filter(Boolean))]
    toast('Đã thêm ' + added.length + ' ảnh' + (ph.length === 1 ? ' vào ' + ph[0] : ph.length > 1 ? ' vào ' + ph.length + ' phòng' : '') + (loi ? ' · ' + loi + ' ảnh lỗi' : ''))
  }
  const addFiles = files => upload([...files].map(f => ({ file: f, phong: ph0() })))
  // Ctrl+V ảnh (chụp màn hình, ảnh copy từ web) khi đang ở tab Hình ảnh; dán chữ vào ô nhập thì để yên
  const pasteRef = useRef(null)
  pasteRef.current = e => {
    const fs = [...((e.clipboardData && e.clipboardData.files) || [])].filter(isImg_)
    if (readOnly || !fs.length || prog) return
    e.preventDefault()
    const t = Date.now()
    upload(fs.map((f, k) => ({ file: new File([f], 'dan-anh-' + t + '-' + k + '.' + ((f.type.split('/')[1] || 'png').replace('jpeg', 'jpg')), { type: f.type || 'image/png' }), phong: ph0() })))
  }
  useEffect(() => {
    const h = e => pasteRef.current(e)
    document.addEventListener('paste', h)
    return () => document.removeEventListener('paste', h)
  }, [])

  const pick = ten => { setPhong(ten === KHAC ? '' : ten); if (inp.current) inp.current.click() }
  async function del(j) {
    if (!await qsConfirm('Xoá ảnh này khỏi dự án?')) return
    onSave(list.filter((x, i) => i !== j))
  }
  const cover = j => onSave([list[j], ...list.filter((x, i) => i !== j)])
  async function move(j) {
    const v = await qsAsk({ title: 'Đổi phòng của ảnh', label: 'Tên phòng (bỏ trống = chưa phân phòng)', value: anhPhong_(list[j]), required: false, ok: 'Lưu' })
    if (v == null) return
    onSave(list.map((x, i) => (i === j ? anhOf_(anhUrl_(x), v) : x)))
  }
  async function rename(r) {
    const v = await qsAsk({ title: 'Đổi tên phòng', label: 'Tên phòng', value: r.ten === KHAC ? '' : r.ten, required: false, ok: 'Lưu' })
    if (v == null) return
    const js = new Set(r.items.map(it => it.j))
    onSave(list.map((x, i) => (js.has(i) ? anhOf_(anhUrl_(x), v) : x)))
  }
  return (
    <div className="qs-pim">
      <input ref={inp} type="file" accept="image/*" multiple hidden onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
      {!list.length && <div className="qs-pd-empty">Chưa có hình ảnh dự án.</div>}
      {prog && (
        <div className="qs-pim-prog">
          <span>Đang tải lên {prog.done}/{prog.total} ảnh…</span>
          <div className="tr"><i style={{ width: (prog.done / prog.total * 100) + '%' }} /></div>
        </div>
      )}
      {rooms.map(r => (
        <RoomRow key={r.ten} r={r} readOnly={readOnly} onView={onView} onPick={() => pick(r.ten)} onRename={() => rename(r)}
          onCover={cover} onMove={move} onDel={del} />
      ))}
    </div>
  )
}

/* 1 phòng: tên bên trái, dải ảnh cuộn ngang bên phải (từ 6 ảnh xếp 2 hàng như dezon.vn); ‹ › chỉ hiện khi còn ảnh để cuộn */
function RoomRow({ r, readOnly, onView, onPick, onRename, onCover, onMove, onDel }) {
  const ref = useRef(null)
  const [nav, setNav] = useState([false, false])
  const upd = () => {
    const el = ref.current
    if (el) setNav([el.scrollLeft > 4, el.scrollLeft + el.clientWidth < el.scrollWidth - 4])
  }
  useEffect(() => {
    upd()
    const ro = new ResizeObserver(upd)
    ro.observe(ref.current)
    return () => ro.disconnect()
  }, [r.items.length])   // eslint-disable-line react-hooks/exhaustive-deps
  const go = d => ref.current.scrollBy({ left: d * ref.current.clientWidth * 0.9, behavior: 'smooth' })
  return (
    <section className="qs-pim-room">
      <div className="qs-pim-rh">
        <h3 className={r.ten === KHAC ? 'nil' : ''}>{r.ten}</h3>
        <small>{r.items.length} ảnh</small>
        {!readOnly && <div className="acts">
          <button type="button" title="Thêm ảnh vào phòng này" onClick={onPick}><Icon name="plus" size={14} />Thêm ảnh</button>
          <button type="button" title="Đổi tên phòng (mọi ảnh trong phòng)" onClick={onRename}><Icon name="edit" size={13} />Đổi tên</button>
        </div>}
      </div>
      <div className="qs-pim-rail">
        <div ref={ref} className={'qs-pim-track' + (r.items.length >= 6 ? ' r2' : '')} onScroll={upd}>
          {r.items.map(({ u, j }) => (
            <div key={u + j} className="qs-pim-it">
              <button type="button" className="img" onClick={() => onView(mediaUrl(u))}><img src={mediaUrl(u)} alt="" loading="lazy" /></button>
              {j === 0 ? <span className="cover">Ảnh bìa</span>
                : !readOnly && <button type="button" className="act cv" title="Đặt làm ảnh bìa" onClick={() => onCover(j)}><Icon name="star" size={14} /></button>}
              {!readOnly && <button type="button" className="act mv" title="Đổi phòng" onClick={() => onMove(j)}><Icon name="tag" size={13} /></button>}
              {!readOnly && <button type="button" className="act del" title="Xoá ảnh" onClick={() => onDel(j)}><Icon name="x" size={14} /></button>}
            </div>
          ))}
        </div>
        {nav[0] && <button type="button" className="qs-pim-nav l" aria-label="Ảnh trước" onClick={() => go(-1)}><Icon name="chevronRight" size={34} /></button>}
        {nav[1] && <button type="button" className="qs-pim-nav r" aria-label="Ảnh sau" onClick={() => go(1)}><Icon name="chevronRight" size={34} /></button>}
      </div>
    </section>
  )
}
