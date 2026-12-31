import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import Icon from '../../../../components/ui/Icon'
import { mediaUrl, uploadRaw, DOC_MAX_MB } from '../../api/files'
import { fmtDate, safeUrl_ } from '../../lib/format.js'
import { qsToast as toast, qsConfirm } from '../common/dialogs'
import { CAT_ACCEPT, TY, dropFiles_, ext_, isHttp_, kind_, src_ } from '../supplier/SupplierInfo'
import { khoaUrl_, linkWeb_, tenLink_ } from './profileModel.js'

/* Tab Profile ở hồ sơ KTS: hồ sơ năng lực (PDF, ảnh, Word, PowerPoint, Excel hoặc link), lưu ở trường profile của hồ sơ (profileModel.js).
   ds: danh sách hiện; mục co: true là link ở form Sửa hồ sơ, sửa ở form đó.
   onSave(sua): sua(danh sách mới nhất trên máy chủ) -> danh sách ghi; trả Promise<true nếu đã lưu> */
const FILE_RE = /\.(pdf|xlsx?|pptx?|docx?|png|jpe?g|webp|gif)$/i   // đuôi máy chủ nhận
const coFile_ = e => [...(e.dataTransfer.types || [])].includes('Files')

/* Việc đang chạy của từng hồ sơ để ngoài component: đổi tab hay đóng hồ sơ thì file vẫn tải tiếp, quay lại vẫn thấy.
   {up: tên file đang tải, luu: đang lưu, loi: [câu lỗi], chua: [mục đã tải lên nhưng chưa lưu được]} */
const RANH = { up: '', luu: false, loi: [], chua: [] }
const viec = new Map(), subs = new Set()
const lay_ = k => viec.get(k) || RANH
const dat_ = (k, p) => { viec.set(k, { ...lay_(k), ...p }); subs.forEach(f => f()) }
const nghe_ = f => { subs.add(f); return () => { subs.delete(f) } }

export default function ProfileTab({ khoa, ten, ds, canEdit, onSave }) {
  const { up, luu, loi, chua } = useSyncExternalStore(nghe_, () => lay_(khoa))
  const [over, setOver] = useState(false)
  const [lk, setLk] = useState(null)   // ô dán link: null = đóng
  const fileRef = useRef(null), linkRef = useRef(null), veLink = useRef(false)
  const ban = !!up || luu
  /* nút vừa bấm bị khoá hoặc gỡ đi làm rơi tiêu điểm bàn phím: xong việc thì đưa về hàng nút, trừ khi người dùng đã sang chỗ khác */
  useEffect(() => {
    if (!veLink.current || ban) return
    veLink.current = false
    const o = linkRef.current
    if (o && (!document.activeElement || document.activeElement === document.body) && !document.querySelector('.qsc-ov')) o.focus({ preventScroll: true })
  })
  const dongLink = () => { veLink.current = true; setLk(null) }

  async function ghi(sua, msg) {
    veLink.current = true
    dat_(khoa, { luu: true })
    let ok = false
    try { ok = await onSave(sua); if (ok) toast(msg) } catch (e) { toast('Lỗi lưu profile: ' + ((e && e.message) || e)) } finally { dat_(khoa, { luu: false }) }
    return ok
  }
  async function luuFile(moi, hong = 0) {
    const ok = await ghi(cu => [...cu, ...moi.filter(x => !cu.some(y => y.url === x.url))], 'Đã thêm ' + moi.length + ' file vào profile của ' + ten + (hong ? ', ' + hong + ' file không thêm được' : ''))
    dat_(khoa, { chua: ok ? [] : moi })
  }
  async function themFile(files) {
    const ban_ = lay_(khoa)
    if (ban_.up || ban_.luu) { toast('Đang tải file khác, chờ xong rồi thêm tiếp'); return }
    const ds_ = [...files], loi_ = []
    const ok = ds_.filter(f => {
      const vi = !FILE_RE.test(f.name) ? 'chỉ nhận PDF, ảnh, Word, PowerPoint, Excel' : !f.size ? 'file rỗng' : ''
      if (vi) loi_.push(f.name + ': ' + vi)
      return !vi
    })
    if (!ds_.length) { toast('Không có file nào thêm được (chỉ nhận PDF, ảnh, Word, PowerPoint, Excel)'); return }
    veLink.current = true
    dat_(khoa, { loi: loi_ })
    const moi = [...ban_.chua]
    for (const f of ok) {
      dat_(khoa, { up: f.name })
      try {
        const r = await uploadRaw(f)
        if (!r || !r.url) throw new Error('máy chủ không trả đường dẫn')
        moi.push({ url: r.url, name: f.name, at: new Date().toISOString() })
      } catch (e) { loi_.push(f.name + ': ' + ((e && e.message) || e)); dat_(khoa, { loi: [...loi_] }) }
    }
    dat_(khoa, { up: '' })
    if (moi.length) await luuFile(moi, loi_.length)
    else toast('Không thêm được ' + loi_.length + ' file vào profile của ' + ten)
  }
  async function themLink(e) {
    e.preventDefault()
    if (ban) return
    const url = linkWeb_(lk)
    if (!url) { toast('Dán link đầy đủ, ví dụ https://behance.net/ten'); return }
    const trung = x => khoaUrl_(x.url) === khoaUrl_(url)
    if (ds.some(trung)) { toast('Link này đã có trong profile'); return }
    if (await ghi(cu => (cu.some(trung) ? cu : [...cu, { url, name: tenLink_(url), at: new Date().toISOString() }]), 'Đã thêm link vào profile của ' + ten)) dongLink()
  }
  async function xoa(f, nut) {
    if (ban) return
    if (!await qsConfirm({ title: 'Xoá "' + f.name + '"?', note: 'Mục này sẽ không còn trong profile của ' + ten + '.', ok: 'Xoá', nguyHiem: true })) { nut.focus({ preventScroll: true }); return }
    ghi(cu => cu.filter(x => khoaUrl_(x.url) !== khoaUrl_(f.url)), 'Đã xoá khỏi profile của ' + ten)
  }
  const dnd = canEdit ? {
    onDragOver: e => { if (coFile_(e)) { e.preventDefault(); if (ban) e.dataTransfer.dropEffect = 'none'; else setOver(true) } },
    onDragLeave: e => { if (!e.currentTarget.contains(e.relatedTarget)) setOver(false) },
    onDrop: e => { if (!coFile_(e)) return; e.preventDefault(); setOver(false); dropFiles_(e.dataTransfer).then(themFile) },
  } : {}

  return (
    <div className={'qs-ntk-pf' + (over ? ' over' : '')} {...dnd}>
      {canEdit && (
        <div className="add">
          <input ref={fileRef} type="file" accept={CAT_ACCEPT} multiple hidden onChange={e => { const fs = [...e.target.files]; e.target.value = ''; if (fs.length) themFile(fs) }} />
          <button type="button" className="qs-pd-btn primary" disabled={ban} onClick={() => fileRef.current.click()}><Icon name="upload" size={14} /> {up ? 'Đang tải lên…' : luu ? 'Đang lưu…' : 'Tải profile lên'}</button>
          {lk == null
            ? <button ref={linkRef} type="button" className="qs-pd-btn" disabled={ban} onClick={() => setLk('')}><Icon name="link" size={14} /> Thêm link</button>
            : (
              <form onSubmit={themLink}>
                <input ref={linkRef} autoFocus readOnly={luu} value={lk} inputMode="url" placeholder="Dán link profile" title="Link Behance, Google Drive, website…" aria-label="Link profile"
                  onChange={e => setLk(e.target.value)} onKeyDown={e => { if (e.key === 'Escape') dongLink() }} />
                <button type="submit" className="qs-pd-btn" disabled={ban}>Lưu link</button>
                <button type="button" className="qs-pd-btn ic" title="Đóng ô dán link" aria-label="Đóng ô dán link" onClick={dongLink}><Icon name="x" size={14} /></button>
              </form>
            )}
          <span className="hint" role="status">{up || 'PDF, ảnh, Word, PowerPoint, Excel, tối đa ' + DOC_MAX_MB + 'MB mỗi file. Có thể kéo thả vào đây.'}</span>
        </div>
      )}
      {canEdit && (loi.length > 0 || chua.length > 0) && !ban && (
        <div className="loi" role="alert">
          <div>
            {chua.length > 0 && <p>Đã tải lên {chua.length} file nhưng chưa lưu được vào hồ sơ.</p>}
            {loi.length > 0 && <><b>Không thêm được {loi.length} file</b>{loi.map((x, i) => <p key={i}>{x}</p>)}</>}
          </div>
          {chua.length > 0 && <button type="button" className="qs-pd-btn" onClick={() => luuFile(chua)}>Lưu lại</button>}
          <button type="button" className="qs-pd-btn ic" title="Đóng thông báo lỗi" aria-label="Đóng thông báo lỗi" onClick={() => { veLink.current = true; dat_(khoa, { loi: [], chua: [] }) }}><Icon name="x" size={14} /></button>
        </div>
      )}
      {ds.length ? (
        <div className="qs-sui-cgrid">
          {ds.map(f => {
            const e = ext_(f), ty = TY[e] || [e.toUpperCase().slice(0, 4), 'oth'], src = src_(f.url)
            const href = safeUrl_(isHttp_(f.url) ? f.url : mediaUrl(f.url))
            return (
              <div key={f.url} className="qs-sui-cc">
                <a className="cv" href={href} target="_blank" rel="noopener noreferrer" title={'Mở ' + f.name}>
                  {kind_(f) === 'img' ? <img src={mediaUrl(f.url)} alt="" loading="lazy" /> : <span className={'ty ' + ty[1]}>{ty[0]}</span>}
                  {src && <span className="sr"><Icon name="link" size={11} /><span>{src}</span></span>}
                </a>
                <a className="nm" href={href} target="_blank" rel="noopener noreferrer" title={f.name}>{f.name}</a>
                <small>{f.co ? 'Link trong hồ sơ' : f.at && !isNaN(new Date(f.at)) ? fmtDate(f.at) : ''}</small>
                {canEdit && !f.co && <button type="button" className="del" disabled={ban} title={'Xoá ' + f.name} aria-label={'Xoá ' + f.name} onClick={ev => xoa(f, ev.currentTarget)}><Icon name="x" size={13} /></button>}
              </div>
            )
          })}
        </div>
      ) : <div className="qs-pd-empty">Chưa có profile của {ten}.{canEdit ? ' Tải file hồ sơ năng lực lên hoặc thêm link.' : ''}</div>}
    </div>
  )
}
