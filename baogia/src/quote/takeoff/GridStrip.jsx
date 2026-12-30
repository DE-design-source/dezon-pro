import ToolIcon from './ToolIcon'

/* Các dải ngay trên bảng: ô còn sai (đang chặn Lưu / Gửi), tìm, lọc theo từ khoá, bộ lọc cột đang bật, dòng đang đánh dấu */
export default function GridStrip({ panel, onClose, find, setFind, hits, goHit, text, setText, shown, total, filters, setFilter, clearFilters, picked, onRemove, onRestore, onUnpick, wrong, onWrong }) {
  const close = <button type="button" className="qs-bd-strip-close bgt-end" title="Đóng" aria-label="Đóng" onClick={onClose}><ToolIcon name="x" size={15} /></button>
  return (
    <>
      {wrong && (
        <div className="qs-bd-strip slim bgt-wrong" role="status">
          <ToolIcon name="alert" size={15} /><span>Chưa lưu, chưa gửi được: {wrong}</span>
          {onWrong && <button type="button" className="qs-bd-strip-btn bgt-red" onClick={onWrong}>Tới ô sai</button>}
        </div>
      )}
      {panel === 'find' && (
        <div className="qs-bd-strip">
          <span className="qs-bd-strip-label">Tìm</span>
          <input autoFocus className="qs-bd-strip-input" value={find.q} placeholder="Nội dung cần tìm…" aria-label="Nội dung cần tìm" onChange={e => setFind({ q: e.target.value, at: 0 })}
            onKeyDown={e => { if (e.key === 'Enter') goHit(e.shiftKey ? -1 : 1); else if (e.key === 'Escape') { e.preventDefault(); onClose() } }} />
          <span className="qs-bd-strip-note" role="status">{hits ? find.at % hits + 1 + '/' + hits : find.q.trim() ? 'Không thấy' : ''}</span>
          <button type="button" className="qs-bd-strip-btn" disabled={!hits} onClick={() => goHit(-1)}>Trước</button>
          <button type="button" className="qs-bd-strip-btn" disabled={!hits} onClick={() => goHit(1)}>Sau</button>
          {close}
        </div>
      )}
      {panel === 'filter' && (
        <div className="qs-bd-strip">
          <span className="qs-bd-strip-label">Lọc dòng</span>
          <input autoFocus className="qs-bd-strip-input" value={text} placeholder="Chỉ hiện dòng có chứa…" aria-label="Chỉ hiện dòng có chứa" onChange={e => setText(e.target.value)} onKeyDown={e => { if (e.key === 'Escape') { e.preventDefault(); onClose() } }} />
          <span className="qs-bd-strip-note" role="status">{shown}/{total} dòng đang hiện</span>
          {text && <button type="button" className="qs-bd-strip-btn" onClick={() => setText('')}>Bỏ lọc</button>}
          {close}
        </div>
      )}
      {(filters.length > 0 || (text.trim() && panel !== 'filter')) && (
        <div className="qs-bd-strip slim">
          <span className="qs-bd-strip-note">Đang lọc, hiện {shown}/{total} dòng:</span>
          {text.trim() && panel !== 'filter' && <button type="button" className="bgt-chip" title="Bỏ lọc từ khoá" onClick={() => setText('')}>có chữ "{text.trim()}"<ToolIcon name="x" size={12} /></button>}
          {filters.map(([c, v]) => <button type="button" key={c.key} className="bgt-chip" title={'Bỏ lọc ' + c.label} onClick={() => setFilter(c.key, undefined)}><span>{c.label}: {v || 'trống'}</span><ToolIcon name="x" size={12} /></button>)}
          <button type="button" className="qs-bd-strip-btn" onClick={clearFilters}>Bỏ lọc</button>
        </div>
      )}
      {picked.length > 0 && (
        <div className="qs-bd-strip slim">
          <span className="qs-bd-strip-label">Đã chọn {picked.length} dòng</span>
          {picked.some(r => r.added || !r.excluded) && <button type="button" className="qs-bd-strip-btn bgt-red" onClick={onRemove}>{picked.every(r => !r.added) ? 'Không báo giá' : 'Xoá dòng'}</button>}
          {picked.some(r => r.excluded) && <button type="button" className="qs-bd-strip-btn" onClick={onRestore}>Khôi phục</button>}
          <button type="button" className="qs-bd-strip-btn" onClick={onUnpick}>Bỏ chọn</button>
        </div>
      )}
    </>
  )
}
