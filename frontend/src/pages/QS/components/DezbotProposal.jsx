import { useState } from 'react'
import { ptQty } from '../lib/format'
import { imgUrl } from '../api/files'
import ProductThumb from './common/ProductThumb'
import QsIcon from './common/QsIcon'
import { splitIds } from './dezbot/registry'
import { previewProposalTargets, targetForRow } from './dezbot/proposalTargets'

const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')

/* Thẻ đề xuất ghi của Dezbot (N54): xem trước trước -> sau, nút Huỷ / Xác nhận. Không tự ghi: Dezbot.jsx chạy hàm thực thi
   (dezbot/executors.js) sau khi người dùng bấm Xác nhận (xoá: hỏi lại bằng qsConfirm nguy hiểm).
   Props: p = thẻ máy chủ {id, nhom, thaoTac, tieuDe, doiTuong[{id, ten, ma, chiTiet}], thayDoi[{truong, nhan, truoc, sau, ma?, tid?}],
   nguyHiem, soDong, canhBao[], thucThi}; st = {st: cho | dang | xong | loi | huy | het, msg, rows?: {tid: {st: dang | xong | loi, msg}}};
   onConfirm(p, tids?), onCancel(p).
   Thẻ nhiều đối tượng tách được (splitIds): mỗi đối tượng 1 dòng có ô chọn, điểm khác nhau (chiTiet), thay đổi riêng và nút Xác nhận
   riêng; chân thẻ "Xác nhận đã chọn (n)". Dòng đã ghi hiện "Đã ghi", dòng còn lại xác nhận tiếp được tới khi hết hạn / Huỷ. */
export const NHOM_VN = { boc: 'Bóc tách', sp: 'Sản phẩm', da: 'Dự án', mh: 'Mua hàng' }
export const OP_VN = { sua: 'Sửa', them: 'Thêm', themLo: 'Thêm lô', xoa: 'Xoá', duyet: 'Duyệt', doiTrangThai: 'Đổi trạng thái' }

/* Tên đối tượng kèm điểm phân biệt (chiTiet) hoặc mã: dùng trong hộp hỏi lại, tin kết quả gửi Dezbot */
export const dtLabel = d => (d.ten || d.ma || '') + (d.chiTiet ? ' [' + d.chiTiet + ']' : d.ma && d.ma !== d.ten ? ' (' + d.ma + ')' : '')

const fmtVal = v => {
  if (v == null || v === '') return <span className="qs-ai-prop-nil">(trống)</span>
  if (typeof v === 'number') return ptQty(v)
  if (typeof v === 'boolean') return v ? 'Có' : 'Không'
  return String(v)
}

const ST_TEXT = { dang: 'Đang ghi...', huy: 'Đã huỷ, không ghi gì', xong: 'Đã ghi', loi: 'Không ghi được', het: 'Đề xuất đã hết hiệu lực, không ghi gì' }

export default function DezbotProposal({ p, st, productsMap, onConfirm, onCancel, onLocate, activeNavKey, onOpenBatch, onUndoBatch }) {
  if (p && p.nhom === 'boc' && p.thaoTac === 'themLo') {
    return <BatchCard p={p} st={st} onCancel={onCancel} onOpenBatch={onOpenBatch} onUndoBatch={onUndoBatch} />
  }
  const ids = splitIds(p)
  return ids ? <SplitCard p={p} st={st} ids={ids} productsMap={productsMap} onConfirm={onConfirm} onCancel={onCancel} onLocate={onLocate} activeNavKey={activeNavKey} />
    : <OneCard p={p} st={st} productsMap={productsMap} onConfirm={onConfirm} onCancel={onCancel} onLocate={onLocate} activeNavKey={activeNavKey} />
}

/* Thẻ tóm tắt riêng cho đề xuất thêm lô bóc tách (boc.themLo): tách khỏi SplitCard, không liệt kê 50 dòng trong khung chat */
function BatchCard({ p, st, onCancel, onOpenBatch, onUndoBatch }) {
  const s = (st && st.st) || 'cho'
  const t = p.thucThi || {}
  const items = Array.isArray(t.items) ? t.items : []
  const meta = (t.meta && typeof t.meta === 'object') ? t.meta : {}
  const hmSet = new Set(items.map(it => String((it && it.nhom) || '')).filter(Boolean))
  const highRisk = items.filter(it => it && it.riskLevel === 'high').length
  const doneRows = Array.isArray(st && st.xong) ? st.xong : []
  const errRows = Array.isArray(st && st.loi) ? st.loi : []
  const undone = !!(st && st.undone)
  const canOpen = (s === 'cho' || (errRows.length > 0 && s !== 'het' && s !== 'huy')) && s !== 'dang'
  const canUndo = doneRows.length > 0 && !undone && s !== 'dang' && typeof onUndoBatch === 'function'
  const nganSach = Number(meta.nganSach || 0)
  const baoGomVAT = meta.baoGomVAT !== false

  return (
    <div className={`qs-ai-prop${s !== 'cho' && s !== 'dang' ? ' done' : ''}`} role="group" aria-label={'Đề xuất thêm lô: ' + p.tieuDe}>
      <Head p={p} />
      <div className="qs-ai-prop-vlist">
        <div className="qs-ai-prop-vrow">
          <span className="qs-ai-prop-vlb">Quy mô bản nháp</span>
          <span className="qs-ai-prop-vval">
            <b>{items.length || p.soDong} dòng</b>
            {hmSet.size > 0 && <span>· {hmSet.size} hạng mục</span>}
            {highRisk > 0 && <span>· {highRisk} dòng cần rà soát kỹ</span>}
          </span>
        </div>
        {nganSach > 0 && (
          <div className="qs-ai-prop-vrow">
            <span className="qs-ai-prop-vlb">Mục tiêu ngân sách ({baoGomVAT ? 'sau VAT' : 'trước VAT'})</span>
            <span className="qs-ai-prop-vval"><b>{ptQty(nganSach)} đ</b></span>
          </div>
        )}
      </div>
      <Warn list={p.canhBao || []} />
      <div className="qs-ai-prop-foot">
        {s === 'dang' && <span className="qs-ai-prop-st">{ST_TEXT.dang}</span>}
        {s !== 'cho' && s !== 'dang' && (
          <span className={`qs-ai-prop-st ${s}`} role={s === 'loi' ? 'alert' : 'status'}>
            {(st && st.msg) || ST_TEXT[s] || ''}
          </span>
        )}
        {canUndo && (
          <button type="button" className="qsc-btn" onClick={() => onUndoBatch(p)}>
            Gỡ lô vừa thêm ({doneRows.length})
          </button>
        )}
        {s === 'cho' && (
          <button type="button" className="qsc-btn" onClick={() => onCancel(p)}>Huỷ</button>
        )}
        {canOpen && (
          <button type="button" className="qsc-btn blue" onClick={() => onOpenBatch && onOpenBatch(p)}>
            {errRows.length > 0 ? 'Thử lại phần lỗi (' + errRows.length + ')' : 'Mở bảng duyệt (' + (items.length || p.soDong) + ' dòng)'}
          </button>
        )}
      </div>
    </div>
  )
}

function Head({ p }) {
  return (
    <div className="qs-ai-prop-head">
      <span className="qs-ai-prop-tag">{OP_VN[p.thaoTac] || p.thaoTac} · {NHOM_VN[p.nhom] || p.nhom}</span>
      <b className="qs-ai-prop-title">{p.tieuDe}</b>
      {p.soDong > 1 && <span className="qs-ai-prop-n">{p.soDong} mục</span>}
    </div>
  )
}

function Warn({ list }) {
  return list.length > 0 ? (
    <ul className="qs-ai-prop-warn">
      {list.map((w, i) => <li key={i}>{w}</li>)}
    </ul>
  ) : null
}

/* Thẻ 1 đối tượng / không tách được: bảng trước -> sau, xác nhận cả thẻ */
function OneCard({ p, st, productsMap, onConfirm, onCancel, onLocate, activeNavKey }) {
  const s = (st && st.st) || 'cho'
  const doiTuong = p.doiTuong || []
  const thayDoi = p.thayDoi || []
  const tenOf = ma => {
    const d = doiTuong.find(x => x.ma === ma)
    return d ? d.ten || d.ma : ma
  }
  const coDt = thayDoi.some(c => c.ma) || doiTuong.length > 1
  const xoa = p.thaoTac === 'xoa'
  const done = s !== 'cho' && s !== 'dang'
  const navTargets = s === 'xong' ? (Array.isArray(st && st.targets) ? st.targets : []) : previewProposalTargets(p)
  const canNav = navTargets.length > 0 && typeof onLocate === 'function'
  const spTarget = p.nhom === 'sp' && doiTuong.length === 1 && !xoa && canNav ? navTargets[0] : null
  const spProd = spTarget && productsMap ? productsMap[String(spTarget.key)] || null : null
  const hasSpStrip = !!spTarget
  const spSub = hasSpStrip
    ? [
        (spProd && spProd.ma) || spTarget.ma,
        spProd && spProd.thuongHieu,
        (spProd && (spProd.deMuc || spProd.hangMuc)) || '',
      ].filter(x => x && x !== spTarget.label).join(' · ')
    : ''
  const showObj = !hasSpStrip && coDt
  return (
    <div className={`qs-ai-prop${p.nguyHiem ? ' danger' : ''}${done ? ' done' : ''}`} role="group" aria-label={'Đề xuất: ' + p.tieuDe}>
      <Head p={p} />
      {hasSpStrip && (
        <button
          type="button"
          className={`qs-ai-prop-sp${activeNavKey === spTarget.navKey ? ' active' : ''}`}
          title={'Mở ' + spTarget.label + ' trên ' + spTarget.tabLabel}
          onClick={() => onLocate(spTarget)}
        >
          {spProd && spProd.hinhAnh && (
            <ProductThumb product={spProd} src={img1(spProd.hinhAnh)} size={36} className="qs-ai-prop-sp-thumb" />
          )}
          <span className="qs-ai-prop-sp-info">
            <b>{spTarget.label}</b>
            {spSub && <span className="qs-ai-prop-sp-sub">{spSub}</span>}
          </span>
          <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-prop-rarr" />
        </button>
      )}
      {thayDoi.length > 0 ? (
        <div className="qs-ai-prop-vlist">
          {thayDoi.map((c, i) => {
            const rowTarget = !hasSpStrip && canNav ? targetForRow(navTargets, c.tid, c.ma) : null
            const inner = (
              <>
                {showObj && <span className="qs-ai-prop-vobj">{c.ma ? tenOf(c.ma) : 'Tất cả'}</span>}
                <span className="qs-ai-prop-vlb">{c.nhan || c.truong}</span>
                <span className="qs-ai-prop-vval">
                  <span className="qs-ai-prop-old">{fmtVal(c.truoc)}</span>
                  <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-prop-arr" />
                  <span className="qs-ai-prop-new">{fmtVal(c.sau)}</span>
                </span>
              </>
            )
            if (rowTarget) {
              return (
                <button key={i} type="button" className={`qs-ai-prop-vrow is-nav${activeNavKey === rowTarget.navKey ? ' active' : ''}`}
                  title={'Mở ' + rowTarget.label + ' trên ' + rowTarget.tabLabel} onClick={() => onLocate(rowTarget)}>
                  {inner}
                  <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-prop-rarr" />
                </button>
              )
            }
            return <div key={i} className="qs-ai-prop-vrow">{inner}</div>
          })}
        </div>
      ) : null}
      {(thayDoi.length === 0 || xoa) && doiTuong.length > 0 && (
        <ul className="qs-ai-prop-list">
          {doiTuong.map((d, i) => {
            const rowTarget = canNav ? targetForRow(navTargets, d.id, d.ma) : null
            if (rowTarget) {
              return (
                <li key={i} className="is-nav">
                  <button type="button" className={`qs-ai-prop-li-btn${activeNavKey === rowTarget.navKey ? ' active' : ''}`}
                    title={'Mở ' + rowTarget.label + ' trên ' + rowTarget.tabLabel} onClick={() => onLocate(rowTarget)}>
                    <span className="qs-ai-prop-li-info">
                      <span>{d.ten}</span>
                      {(d.chiTiet || d.ma) && <em>{d.chiTiet || d.ma}</em>}
                    </span>
                    <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-prop-rarr" />
                  </button>
                </li>
              )
            }
            return <li key={i}><span>{d.ten}</span>{(d.chiTiet || d.ma) && <em>{d.chiTiet || d.ma}</em>}</li>
          })}
        </ul>
      )}
      <Warn list={p.canhBao || []} />
      <div className="qs-ai-prop-foot">
        {s === 'cho' || s === 'dang' ? (
          <>
            {s === 'dang' && <span className="qs-ai-prop-st">{ST_TEXT.dang}</span>}
            <button type="button" className="qsc-btn" disabled={s === 'dang'} title={'Huỷ đề xuất: ' + p.tieuDe} onClick={() => onCancel(p)}>Huỷ</button>
            <button type="button" className={`qsc-btn ${p.nguyHiem ? 'red' : 'blue'}`} disabled={s === 'dang'} title={(xoa ? 'Xác nhận xoá: ' : 'Xác nhận: ') + p.tieuDe} onClick={() => onConfirm(p)}>
              <QsIcon name={xoa ? 'trash' : 'check'} size={12} stroke={xoa ? 2 : 3} />
              {xoa ? 'Xác nhận xoá' : 'Xác nhận'}
            </button>
          </>
        ) : (
          <>
            <span className={`qs-ai-prop-st ${s}`} role={s === 'loi' ? 'alert' : 'status'}>{(st && st.msg) || ST_TEXT[s] || ''}</span>
            {s === 'xong' && canNav && navTargets.length === 1 && (
              <button type="button" className="qs-ai-prop-go" title={'Mở ' + navTargets[0].label + ' trên ' + navTargets[0].tabLabel} onClick={() => onLocate(navTargets[0])}>
                Xem
                <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-prop-go-arr" />
              </button>
            )}
          </>
        )}
      </div>
    </div>
  )
}

/* Thay đổi -> id đối tượng: theo tid; máy chủ chưa gửi tid thì theo mã khi mã chỉ thuộc 1 đối tượng; còn lại là thay đổi chung */
function changesByTid(doiTuong, thayDoi) {
  const ids = new Set(doiTuong.map(d => String(d.id)))
  const byMa = {}
  doiTuong.forEach(d => { if (d.ma) byMa[d.ma] = byMa[d.ma] === undefined ? String(d.id) : '' })
  const out = {}, chung = []
  thayDoi.forEach(c => {
    const tid = c.tid != null && ids.has(String(c.tid)) ? String(c.tid) : !c.tid && c.ma ? byMa[c.ma] || '' : ''
    if (tid) (out[tid] = out[tid] || []).push(c)
    else chung.push(c)
  })
  return { out, chung }
}

function Changes({ list }) {
  return list.map((c, i) => (
    <div key={i} className="qs-ai-prop-chg">
      <span className="qs-ai-prop-chg-lb">{c.nhan || c.truong}</span>
      <span className="qs-ai-prop-old">{fmtVal(c.truoc)}</span>
      <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-prop-arr" />
      <span className="qs-ai-prop-new">{fmtVal(c.sau)}</span>
    </div>
  ))
}

const ROW_TEXT = { dang: 'Đang ghi...', xong: 'Đã ghi', loi: 'Lỗi' }

/* Thẻ nhiều đối tượng: chọn / xác nhận từng đối tượng */
function SplitCard({ p, st, ids, productsMap, onConfirm, onCancel, onLocate, activeNavKey }) {
  const [off, setOff] = useState(() => new Set())   // id bỏ chọn (mặc định chọn hết)
  const s = (st && st.st) || 'cho'
  const rows = (st && st.rows) || {}
  const doiTuong = p.doiTuong || []
  const { out, chung } = changesByTid(doiTuong, p.thayDoi || [])
  const previewTargets = previewProposalTargets(p)
  const xoa = p.thaoTac === 'xoa'
  const mo = s === 'cho'                                   // còn xác nhận được (chưa hết hạn / huỷ / ghi hết)
  const dang = ids.some(t => rows[t] && rows[t].st === 'dang')
  const conLai = ids.filter(t => !(rows[t] && rows[t].st === 'xong'))
  const chon = conLai.filter(t => !off.has(t))
  const daGhi = ids.length - conLai.length
  const flip = t => setOff(prev => { const n = new Set(prev); if (n.has(t)) n.delete(t); else n.add(t); return n })
  const tenRow = d => (d.ten || d.ma || '') + (d.chiTiet ? ' (' + d.chiTiet + ')' : d.ma && d.ma !== d.ten ? ' (' + d.ma + ')' : '')
  return (
    <div className={`qs-ai-prop split${p.nguyHiem ? ' danger' : ''}${mo ? '' : ' done'}`} role="group" aria-label={'Đề xuất: ' + p.tieuDe}>
      <Head p={p} />
      {chung.length > 0 && (
        <div className="qs-ai-prop-all">
          <span className="qs-ai-prop-all-lb">Áp cho mọi đối tượng</span>
          <Changes list={chung} />
        </div>
      )}
      <ul className="qs-ai-prop-objs">
        {doiTuong.map(d => {
          const t = String(d.id)
          const r = rows[t] || null
          const xong = !!r && r.st === 'xong'
          const coBtn = mo && !xong
          const doneTarget = xong && r && r.target && typeof onLocate === 'function' ? r.target : null
          const liveTarget = !doneTarget && typeof onLocate === 'function' ? targetForRow(previewTargets, t, d.ma) : null
          const rowTarget = doneTarget
          const navRef = doneTarget || liveTarget
          const prod = productsMap && navRef ? productsMap[String(navRef.key)] || null : null
          const thumb = prod && prod.hinhAnh ? (
            <ProductThumb product={prod} src={img1(prod.hinhAnh)} size={30} className="qs-ai-prop-sp-thumb" />
          ) : null
          const rowBody = (
            <>
              <div className="qs-ai-prop-it-top">
                {coBtn ? (
                  <input type="checkbox" className="qs-ai-prop-chk" checked={!off.has(t)} disabled={dang} aria-label={'Chọn ' + tenRow(d)} onChange={() => flip(t)} />
                ) : (
                  <span className="qs-ai-prop-chk-ph">{xong && <QsIcon name="check" size={12} stroke={3} />}</span>
                )}
                {liveTarget ? (
                  <button
                    type="button"
                    className="qs-ai-prop-it-name qs-ai-prop-it-link"
                    title={'Mở ' + liveTarget.label + ' trên ' + liveTarget.tabLabel}
                    onClick={() => onLocate(liveTarget)}
                  >
                    {thumb}
                    <span className="qs-ai-prop-it-txt">
                      <b>{d.ten || d.ma}</b>
                      {(d.chiTiet || (d.ma && d.ma !== d.ten)) && <span className="qs-ai-prop-it-sub">{d.chiTiet || d.ma}</span>}
                    </span>
                    <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-prop-rarr" />
                  </button>
                ) : (
                  <div className={`qs-ai-prop-it-name${thumb ? ' has-thumb' : ''}`}>
                    {thumb}
                    <span className="qs-ai-prop-it-txt">
                      <b>{d.ten || d.ma}</b>
                      {(d.chiTiet || (d.ma && d.ma !== d.ten)) && <span className="qs-ai-prop-it-sub">{d.chiTiet || d.ma}</span>}
                    </span>
                  </div>
                )}
                {r && (r.st !== 'loi' || !coBtn) && <span className={`qs-ai-prop-badge ${r.st}`}>{ROW_TEXT[r.st] || ''}</span>}
                {rowTarget && <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-prop-rarr" />}
                {coBtn && (
                  <button type="button" className={`qsc-btn ${p.nguyHiem ? 'red' : 'blue'} qs-ai-prop-it-btn`} disabled={dang}
                    title={(xoa ? 'Xác nhận xoá: ' : 'Xác nhận: ') + tenRow(d)} onClick={() => onConfirm(p, [t])}>
                    <QsIcon name={xoa ? 'trash' : 'check'} size={11} stroke={xoa ? 2 : 3} />
                    {r && r.st === 'loi' ? 'Thử lại' : 'Xác nhận'}
                  </button>
                )}
              </div>
              {(out[t] || []).length > 0 && <div className="qs-ai-prop-it-chg"><Changes list={out[t]} /></div>}
              {r && r.st === 'loi' && r.msg && <div className="qs-ai-prop-it-err" role="alert">{r.msg}</div>}
            </>
          )
          return (
            <li key={t} className={`qs-ai-prop-it${r ? ' ' + r.st : ''}${coBtn && off.has(t) ? ' off' : ''}${rowTarget ? ' is-nav' : ''}${liveTarget && activeNavKey === liveTarget.navKey ? ' active' : ''}`}>
              {rowTarget ? (
                <button type="button" className={`qs-ai-prop-it-nav${activeNavKey === rowTarget.navKey ? ' active' : ''}`}
                  title={'Mở ' + rowTarget.label + ' trên ' + rowTarget.tabLabel} onClick={() => onLocate(rowTarget)}>
                  {rowBody}
                </button>
              ) : rowBody}
            </li>
          )
        })}
      </ul>
      <Warn list={p.canhBao || []} />
      <div className="qs-ai-prop-foot">
        {mo ? (
          <>
            {(dang || daGhi > 0) && <span className="qs-ai-prop-st">{dang ? ST_TEXT.dang : 'Đã ghi ' + daGhi + '/' + ids.length + ' đối tượng'}</span>}
            <button type="button" className="qsc-btn" disabled={dang} title={(daGhi ? 'Huỷ phần còn lại của đề xuất: ' : 'Huỷ đề xuất: ') + p.tieuDe} onClick={() => onCancel(p)}>Huỷ</button>
            <button type="button" className={`qsc-btn ${p.nguyHiem ? 'red' : 'blue'}`} disabled={dang || !chon.length}
              title={(xoa ? 'Xác nhận xoá ' : 'Xác nhận ') + chon.length + ' đối tượng đã chọn: ' + p.tieuDe} onClick={() => onConfirm(p, chon)}>
              <QsIcon name={xoa ? 'trash' : 'check'} size={12} stroke={xoa ? 2 : 3} />
              Xác nhận đã chọn ({chon.length})
            </button>
          </>
        ) : (
          <span className={`qs-ai-prop-st ${s}`} role={s === 'loi' ? 'alert' : 'status'}>{(st && st.msg) || ST_TEXT[s] || ''}</span>
        )}
      </div>
    </div>
  )
}
