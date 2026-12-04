import QsIcon from '../../common/QsIcon'

/* Băng xanh của Danh sách SP ở chế độ 3.1 Phần thô: CÙNG markup / lớp qspl-* với băng của list/ProductList (nhánh sản phẩm thường),
   nhưng nối với dữ liệu công tác (pt/index.jsx vẽ vào ô .qspl-toolbar của ProductList bằng portal nên dùng chung trạng thái với bảng).
   Thứ tự: nút mở lại panel · chọn hạng mục · Bộ lọc · ô tìm · Tất cả / Chưa duyệt / Đã duyệt · ★ · Bảng / Lưới / Danh sách ·
   Cột hiển thị + Chọn nhanh · thẻ lọc đang bật · Edit, Tải Excel · nút + (Nhập dữ liệu).
   Props: lead (nút mở lại panel, ProductList vẽ), catBtn, q, onQ(v), tabs ([khoá, nhãn, số]), view, onView(k), favN, layout, onLayout(k),
     editOn, hideFlt, fltN, fltOpen, onFlt(anchor), colN, colTotal, folded, onCols(), presetOpen, quick ({nhan, on, total}), onPreset(anchor),
     tags ([khoá, nhãn, giá trị, bỏ]), fltAny, onFltReset(), nS (số công tác đã sửa giá), onResetOvr(), quickOk, edit, onEdit(),
     xlsBusy, nSel, onXlsx(), onAdd (null = không có quyền thêm) */
const SEARCH_IC = <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" /></svg>
const FILTER_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M3 4h18l-7 8.5V19l-4 2v-8.5z" /></svg>
const EDIT_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 20h9" /><path d="M16.38 3.62a2.12 2.12 0 0 1 3 3L7.37 18.64a2 2 0 0 1-.86.5l-3.51 1 1-3.51a2 2 0 0 1 .5-.86z" /></svg>
const DONE_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>
const XLS_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 15V3" /><path d="m7 10 5 5 5-5" /><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /></svg>
export const PT_LAYOUTS = [
  ['table', 'Bảng', <svg key="t" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 10h18M3 15h18M9 10v10" /></svg>],
  ['grid', 'Lưới', <svg key="g" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></svg>],
  ['list', 'Danh sách', <QsIcon key="l" name="list" size={15} />],
]

export default function PtBand(p) {
  const tabs = p.tabs.filter(t => t[0] !== '__fav')
  return (
    <>
      {p.lead || null}
      <div className="qspl-catmod">{p.catBtn}</div>
      {!p.hideFlt && <button type="button" className={`qspl-fltbtn${p.fltN ? ' on' : ''}`} title={p.fltN ? 'Bộ lọc (' + p.fltN + ' đang bật)' : 'Bộ lọc'} aria-label="Bộ lọc"
        onClick={e => p.onFlt(e.currentTarget)}>
        {FILTER_IC}{p.fltN > 0 && <span className="qspl-fbadge">{p.fltN}</span>}
      </button>}
      <div className="qspl-search">{SEARCH_IC}
        <input placeholder="Tìm theo tên, mã sản phẩm hoặc dòng sản phẩm…" value={p.q} onChange={e => p.onQ(e.target.value)} />
      </div>
      <div className="qspl-vtabs qspl-mod">
        {tabs.map(t => (
          <button type="button" key={t[0]} className={`qspl-vt${p.view === t[0] ? ' on' : ''}${t[0] === '__chua' ? ' warn' : ''}`} onClick={() => p.onView(t[0])}>
            {t[1]}{t[2] ? <span className="n">{t[2]}</span> : null}
          </button>
        ))}
      </div>
      <div className="qspl-favmod qspl-mod">
        <button type="button" className={`qspl-vt fav${p.view === '__fav' ? ' on' : ''}`} title="Công tác yêu thích" aria-label="Công tác yêu thích" onClick={() => p.onView('__fav')}>
          <QsIcon name="star" size={15} />{p.favN > 0 && <span className="n">{p.favN}</span>}
        </button>
      </div>
      <div className="qspl-lay qspl-mod" role="group" aria-label="Chế độ xem">
        {PT_LAYOUTS.map(l => (
          <button type="button" key={l[0]} className={p.layout === l[0] ? 'on' : ''} disabled={p.editOn && l[0] !== 'table'}
            title={p.editOn && l[0] !== 'table' ? 'Đang sửa nhanh — chỉ xem được dạng Bảng' : 'Xem dạng ' + l[1]} onClick={() => p.onLayout(l[0])}>
            {l[2]}<span>{l[1]}</span>
          </button>
        ))}
      </div>
      <div className="qspl-lay qspl-colmod qspl-mod" role="group" aria-label="Cột hiển thị">
        <button type="button" className={`qspl-colbtn${p.folded ? '' : ' on'}`} title="Ẩn / hiện các chip cột" onClick={p.onCols}>
          <span>Cột hiển thị</span><b>{p.colN}/{p.colTotal}</b><i className="fold-ic" />
        </button>
        <button type="button" className={`qspl-presetbtn${p.presetOpen ? ' on' : ''}`} aria-label="Chọn nhanh bộ cột"
          title={'Chọn nhanh bộ cột — đang dùng: ' + p.quick.nhan + ' ' + p.quick.on + '/' + p.quick.total} onClick={e => p.onPreset(e.currentTarget)}>
          <QsIcon name="sliders" size={15} />
        </button>
      </div>
      <span className="qspl-flex" />
      {(p.tags.length > 0 || p.fltAny || p.nS > 0) && (
        <div className="qspl-bar qspl-mod">
          <div className="qspl-filtrow">
            {p.tags.length > 0 && (
              <div className="qspl-fltags">
                {p.tags.map(t => <span key={t[0]} className="qspl-fltag" title={t[1]}><i>{t[1]}</i>{t[2]}<b title="Bỏ lọc này" onClick={t[3]}>✕</b></span>)}
              </div>
            )}
            {p.nS > 0 && <button type="button" className="qsc-btn qspl-xs qsppt-sua" title="Trả các công tác đã sửa về đúng bảng giá gốc" onClick={p.onResetOvr}>{p.nS} công tác đã sửa giá ✕</button>}
            {p.fltAny && <button type="button" className="qsc-btn qspl-xs" onClick={p.onFltReset}>Xoá lọc</button>}
          </div>
        </div>
      )}
      <div className="qspl-acts qspl-mod">
        {p.quickOk && (
          <button type="button" className={`qsc-btn qspl-sm${p.edit ? ' on' : ''}`} onClick={p.onEdit}
            title={p.edit ? 'Tắt chế độ sửa nhanh' : 'Sửa nhanh ngay trên bảng — hiện tất cả cột nhập liệu'}>
            {p.edit ? DONE_IC : EDIT_IC}<span className="t">{p.edit ? 'Xong' : 'Edit'}</span>
          </button>
        )}
        <button type="button" className="qsc-btn qspl-sm" disabled={p.xlsBusy} onClick={p.onXlsx}
          title={p.nSel ? ('Tải ' + p.nSel + ' công tác đã chọn ra Excel') : 'Tải toàn bộ danh sách đang lọc ra Excel'}>
          {XLS_IC}<span className="t">{p.xlsBusy ? 'Đang tạo file…' : (p.nSel ? ('Tải Excel (' + p.nSel + ')') : 'Tải Excel')}</span>
        </button>
      </div>
      {p.onAdd && <button type="button" className="qspl-addbtn" title="Thêm công tác" aria-label="Thêm công tác" onClick={p.onAdd}><QsIcon name="plus" size={20} stroke={2.6} /></button>}
    </>
  )
}
