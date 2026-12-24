import { useMemo, useState } from 'react'
import QsIcon from './common/QsIcon'
import { splitIds } from './dezbot/registry'

/* Thẻ báo cáo đối chiếu & bắt lỗi chính tả sản phẩm từ file Excel trong Dezbot,
   gom chung cả thao tác chọn và xác nhận sửa (proposals sp.sua) vào một thẻ duy nhất. */
const KIND_VN = {
  chinh_ta: 'Chính tả',
  dinh_dang: 'Định dạng',
  noi_dung: 'Nội dung',
}

const fmtSrc = list => (Array.isArray(list) ? list.filter(Boolean).join(', ') : '')

function DiffRow({ d, refTag }) {
  const kind = d.kind || 'noi_dung'
  const isRef = !!refTag
  return (
    <div className={`qs-ai-sc-diff${isRef ? ' ref' : ''}`}>
      <div className="qs-ai-sc-diff-top">
        <span className="qs-ai-sc-field">{d.label || d.field}</span>
        <div className="qs-ai-sc-diff-tags">
          {isRef && (
            <span className="qs-ai-sc-ref-tag" title={refTag.title}>
              {refTag.text}
            </span>
          )}
          <span className={`qs-ai-sc-kind ${kind}`}>{KIND_VN[kind] || kind}</span>
        </div>
      </div>
      <div className="qs-ai-sc-vals">
        <span className="qs-ai-sc-old">{d.db ? d.db : '(trống)'}</span>
        <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-sc-arr" />
        <span className="qs-ai-sc-new">{d.excel ? d.excel : '(trống)'}</span>
      </div>
    </div>
  )
}

export default function DezbotSpellcheck({
  report,
  activeKey = '',
  onLocateProduct,
  proposals = [],
  propSt,
  onConfirm,
  onCancel,
}) {
  const sum = (report && report.summary) || {}
  const errors = Array.isArray(report && report.errors) ? report.errors : []
  const refRaw = report && Array.isArray(report.reference) ? report.reference : null
  const reference = refRaw || []
  const fuzzy = Array.isArray(report && report.fuzzy) ? report.fuzzy : []
  const multi = Array.isArray(report && report.multiVariant) ? report.multiVariant : []
  const missing = Array.isArray(report && report.missing) ? report.missing : []
  const missingTotal = typeof (report && report.missingTotal) === 'number' ? report.missingTotal : missing.length
  const warnings = Array.isArray(report && report.warnings) ? report.warnings.filter(Boolean) : []
  const propList = Array.isArray(proposals) ? proposals : []

  const defaultTab = errors.length > 0 ? 'errors' : reference.length > 0 ? 'reference' : fuzzy.length > 0 ? 'fuzzy' : multi.length > 0 ? 'multi' : missing.length > 0 ? 'missing' : 'errors'
  const [tab, setTab] = useState(defaultTab)
  const [off, setOff] = useState(() => new Set())

  const {
    errProps, errLinks, errLinkByKey,
    refProps, refLinks, refLinkByKey,
    propWarnings, allLinks,
  } = useMemo(() => {
    const refKeySet = new Set()
    if (refRaw) {
      refRaw.forEach(it => { if (it && it.key != null) refKeySet.add(String(it.key)) })
    }
    const eProps = []
    const eLinks = []
    const eMap = {}
    const rProps = []
    const rLinks = []
    const rMap = {}
    const links = []
    const warns = []
    const seenWarn = new Set()
    propList.forEach(p => {
      if (!p) return
      const edits = (p.thucThi && Array.isArray(p.thucThi.edits)) ? p.thucThi.edits : []
      const scope = (p.thucThi && (p.thucThi.scope === 'reference' || p.thucThi.scope === 'errors'))
        ? p.thucThi.scope
        : (edits.length > 0 && edits.every(e => e && e.key != null && refKeySet.has(String(e.key))) ? 'reference' : 'errors')
      const isRefScope = scope === 'reference'
      if (isRefScope) rProps.push(p)
      else eProps.push(p)
      edits.forEach(e => {
        if (!e || e.key == null) return
        const k = String(e.key)
        const tid = String(e.tid || '')
        const fieldKeys = new Set()
        if (Array.isArray(e.fields)) {
          e.fields.forEach(f => {
            if (!f) return
            if (f.col != null && f.col !== '') fieldKeys.add(String(f.col))
            if (f.truong != null && f.truong !== '') fieldKeys.add(String(f.truong))
          })
        }
        const entry = { prop: p, tid, key: k, id: p.id + ':' + tid, fieldKeys }
        if (isRefScope) {
          if (!rMap[k]) rMap[k] = entry
          rLinks.push(entry)
        } else {
          if (!eMap[k]) eMap[k] = entry
          eLinks.push(entry)
        }
        links.push(entry)
      })
      ;(p.canhBao || []).forEach(w => {
        if (w && !seenWarn.has(w)) { seenWarn.add(w); warns.push(w) }
      })
    })
    return {
      errProps: eProps, errLinks: eLinks, errLinkByKey: eMap,
      refProps: rProps, refLinks: rLinks, refLinkByKey: rMap,
      propWarnings: warns, allLinks: links,
    }
  }, [propList, refRaw])

  if (!report) return null

  const tabs = [
    { id: 'errors', label: 'Có lỗi', count: errors.length },
    ...(reference.length > 0 ? [{ id: 'reference', label: 'Tham khảo', count: reference.length }] : []),
    { id: 'fuzzy', label: 'Khớp mờ', count: fuzzy.length },
    ...(multi.length > 0 ? [{ id: 'multi', label: 'Biến thể', count: multi.length }] : []),
    { id: 'missing', label: 'Chưa có DB', count: missingTotal },
  ]
  const curTab = tabs.some(t => t.id === tab) ? tab : 'errors'

  const stateOf = link => {
    const pSt = propSt ? propSt(link.prop) : { st: 'cho' }
    const isSplit = !!splitIds(link.prop)
    const rSt = isSplit ? ((pSt.rows && pSt.rows[link.tid]) || null) : (pSt.st !== 'cho' ? pSt : null)
    const isDone = !!(rSt && rSt.st === 'xong')
    const isBusy = !!(rSt && rSt.st === 'dang') || pSt.st === 'dang'
    const canFix = pSt.st === 'cho' && !isDone
    return { pSt, isSplit, rSt, isDone, isBusy, canFix }
  }

  const locate = it => {
    if (typeof onLocateProduct !== 'function' || !it || !it.key) return
    onLocateProduct({ key: it.key, recordId: it.key, ma: it.ma || '', ten: it.ten || '' })
  }

  const flip = id => setOff(prev => {
    const next = new Set(prev)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    return next
  })

  const activeProps = curTab === 'reference' ? refProps : errProps
  const activeLinks = curTab === 'reference' ? refLinks : errLinks
  const openProps = activeProps.filter(p => (propSt ? propSt(p).st : 'cho') === 'cho')
  const anyBusy = allLinks.some(l => stateOf(l).isBusy)
  const doneCount = activeLinks.filter(l => stateOf(l).isDone).length
  const selectedLinks = activeLinks.filter(l => stateOf(l).canFix && !off.has(l.id))
  const totalCount = activeLinks.length
  const allDone = totalCount > 0 && doneCount === totalCount
  const anyExpired = activeProps.some(p => (propSt ? propSt(p).st : 'cho') === 'het')
  const anyCancel = activeProps.some(p => (propSt ? propSt(p).st : 'cho') === 'huy')

  const applySelected = async () => {
    if (!onConfirm || anyBusy || !selectedLinks.length) return
    const byProp = new Map()
    selectedLinks.forEach(l => {
      if (!byProp.has(l.prop.id)) byProp.set(l.prop.id, { prop: l.prop, tids: [] })
      if (l.tid) byProp.get(l.prop.id).tids.push(l.tid)
    })
    for (const { prop, tids } of byProp.values()) {
      const pSt = propSt ? propSt(prop) : { st: 'cho' }
      if (pSt.st !== 'cho') continue
      await onConfirm(prop, splitIds(prop) ? tids : undefined)
    }
  }

  const cancelAll = () => {
    if (!onCancel || anyBusy) return
    openProps.forEach(p => onCancel(p))
  }

  const mergedWarnings = [...warnings]
  propWarnings.forEach(w => { if (!mergedWarnings.includes(w)) mergedWarnings.push(w) })

  const renderActionItem = (it, idx, scope) => {
    const active = !!activeKey && activeKey === String(it.key)
    const sub = [it.ma && it.ma !== it.ten ? it.ma : '', fmtSrc(it.sources)].filter(Boolean).join(' · ')
    const link = (scope === 'reference' ? refLinkByKey : errLinkByKey)[String(it.key)] || null
    const ls = link ? stateOf(link) : null
    const isOff = !!(link && ls && ls.canFix && off.has(link.id))
    return (
      <div key={String(it.key) + '|' + scope + '|' + idx} className={`qs-ai-sc-item${active ? ' active' : ''}${ls && ls.isDone ? ' done' : ''}${isOff ? ' off' : ''}`}>
        {link && ls ? (
          <div className="qs-ai-sc-item-top">
            {ls.canFix ? (
              <input
                type="checkbox"
                className="qs-ai-sc-chk"
                checked={!off.has(link.id)}
                disabled={anyBusy}
                aria-label={'Chọn sửa ' + (it.ten || it.ma || it.key)}
                onChange={() => flip(link.id)}
              />
            ) : (
              <span className="qs-ai-sc-chk-ph">{ls.isDone && <QsIcon name="check" size={12} stroke={3} />}</span>
            )}
            <button
              type="button"
              className="qs-ai-sc-item-head in-row"
              title={'Mở ' + (it.ten || it.ma) + ' trên Danh sách sản phẩm'}
              onClick={() => locate(it)}
            >
              <span className="qs-ai-sc-item-info">
                <b>{it.ten || it.ma || it.key}</b>
                {sub && <span className="qs-ai-sc-sub">{sub}</span>}
              </span>
              <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-sc-go" />
            </button>
            {ls.isDone && <span className="qs-ai-sc-st ok">Đã sửa</span>}
            {ls.isBusy && <span className="qs-ai-sc-st">Đang ghi…</span>}
            {ls.canFix && onConfirm && (
              <button
                type="button"
                className="qsc-btn blue qs-ai-sc-fix-btn"
                disabled={anyBusy}
                title={'Sửa ' + (it.ten || it.ma)}
                onClick={() => onConfirm(link.prop, ls.isSplit ? [link.tid] : undefined)}
              >
                {ls.rSt && ls.rSt.st === 'loi' ? 'Thử lại' : 'Sửa'}
              </button>
            )}
          </div>
        ) : (
          <button
            type="button"
            className="qs-ai-sc-item-head"
            title={'Mở ' + (it.ten || it.ma) + ' trên Danh sách sản phẩm'}
            onClick={() => locate(it)}
          >
            <span className="qs-ai-sc-item-info">
              <b>{it.ten || it.ma || it.key}</b>
              {sub && <span className="qs-ai-sc-sub">{sub}</span>}
            </span>
            {it.spChung && <span className="qs-ai-sc-badge">Kho chung</span>}
            <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-sc-go" />
          </button>
        )}
        <div className="qs-ai-sc-diffs">
          {(it.diffs || []).map((d, j) => {
            let refTag = null
            if (scope === 'errors') {
              if (d.editable === false) {
                refTag = { text: 'Chỉ tham khảo', title: 'Thông số trục biến thể hoặc cột số — không tự ghi đè khi bấm Áp dụng' }
              }
            } else {
              const willEdit = !!(link && link.fieldKeys.has(String(d.field || '')))
              if (!willEdit && link) {
                refTag = { text: 'Không tự sửa', title: 'Giá trị không hợp lệ cho cột số hoặc cột bị khoá' }
              }
            }
            return <DiffRow key={String(d.field) + j} d={d} refTag={refTag} />
          })}
        </div>
        {ls && ls.rSt && ls.rSt.st === 'loi' && ls.rSt.msg && (
          <div className="qs-ai-sc-err" role="alert">{ls.rSt.msg}</div>
        )}
      </div>
    )
  }

  return (
    <div className="qs-ai-sc" role="group" aria-label="Báo cáo kiểm tra chính tả Excel">
      <div className="qs-ai-sc-head">
        <div className="qs-ai-sc-title-row">
          <QsIcon name="doc" size={14} />
          <b className="qs-ai-sc-fname" title={report.fileName || ''}>{report.fileName || 'File Excel'}</b>
        </div>
        <div className="qs-ai-sc-stats">
          <span className="qs-ai-sc-stat ok">Khớp chuẩn: <b>{sum.matchedClean || 0}</b></span>
          <span className="qs-ai-sc-stat err">Có lỗi: <b>{sum.withErrors || 0}</b></span>
          {reference.length > 0 && <span className="qs-ai-sc-stat ref">Tham khảo: <b>{reference.length}</b></span>}
        </div>
      </div>

      <div className="qs-ai-sc-tabs" role="tablist">
        {tabs.map(t => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={curTab === t.id}
            className={`qs-ai-sc-tab${curTab === t.id ? ' on' : ''}`}
            onClick={() => setTab(t.id)}
          >
            {t.label} <span>{t.count}</span>
          </button>
        ))}
      </div>

      <div className="qs-ai-sc-list">
        {curTab === 'errors' && (
          errors.length === 0 ? (
            <div className="qs-ai-sc-empty">Không phát hiện sai lệch ở các sản phẩm khớp chính xác.</div>
          ) : (
            errors.map((it, idx) => renderActionItem(it, idx, 'errors'))
          )
        )}

        {curTab === 'reference' && (
          <>
            <div className="qs-ai-sc-ref-note">
              Thông số trục biến thể, mã hoặc cột số — kiểm tra kỹ trước khi bấm Sửa hoặc Áp dụng đã chọn.
            </div>
            {reference.map((it, idx) => renderActionItem(it, idx, 'reference'))}
          </>
        )}

        {curTab === 'fuzzy' && (
          fuzzy.length === 0 ? (
            <div className="qs-ai-sc-empty">Không có sản phẩm khớp mờ cần kiểm tra.</div>
          ) : (
            fuzzy.map((it, idx) => {
              const active = !!activeKey && activeKey === String(it.key)
              const exLbl = [it.excelMa, it.excelTen].filter(Boolean).join(' · ')
              return (
                <div key={String(it.key) + '|' + idx} className={`qs-ai-sc-item${active ? ' active' : ''}`}>
                  <button
                    type="button"
                    className="qs-ai-sc-item-head"
                    title={'Mở ' + (it.ten || it.ma) + ' trên Danh sách sản phẩm'}
                    onClick={() => locate(it)}
                  >
                    <span className="qs-ai-sc-item-info">
                      <b>{it.ten || it.ma || it.key}</b>
                      <span className="qs-ai-sc-sub">Excel: {exLbl}{fmtSrc(it.sources) ? ' (' + fmtSrc(it.sources) + ')' : ''}</span>
                    </span>
                    <span className="qs-ai-sc-score">{it.score || 0}%</span>
                    <QsIcon name="left" size={11} stroke={2.4} className="qs-ai-sc-go" />
                  </button>
                  {(it.diffs || []).length > 0 && (
                    <div className="qs-ai-sc-diffs">
                      {it.diffs.map((d, j) => (
                        <DiffRow
                          key={String(d.field) + j}
                          d={d}
                          refTag={d.editable === false ? { text: 'Tham khảo', title: 'Thông số trục biến thể, mã hoặc cột số' } : null}
                        />
                      ))}
                    </div>
                  )}
                </div>
              )
            })
          )
        )}

        {curTab === 'multi' && multi.map((it, idx) => (
          <div key={idx} className="qs-ai-sc-item">
            <div className="qs-ai-sc-item-static">
              <b>{[it.excelMa, it.excelTen].filter(Boolean).join(' · ')}</b>
              {fmtSrc(it.sources) && <span className="qs-ai-sc-sub">{fmtSrc(it.sources)}</span>}
            </div>
            <div className="qs-ai-sc-cands">
              {(it.candidates || []).map(c => (
                <button key={String(c.key)} type="button" className="qs-ai-sc-cand" onClick={() => locate(c)}>
                  <span><b>{c.ten || c.ma}</b>{c.thongSo ? ' · ' + c.thongSo : ''}</span>
                  <QsIcon name="left" size={10} stroke={2.4} className="qs-ai-sc-go" />
                </button>
              ))}
            </div>
          </div>
        ))}

        {curTab === 'missing' && (
          missing.length === 0 ? (
            <div className="qs-ai-sc-empty">Mọi sản phẩm trong file đều đã có trong danh mục.</div>
          ) : (
            <>
              {missing.map((it, idx) => (
                <div key={idx} className="qs-ai-sc-item">
                  <div className="qs-ai-sc-item-static">
                    <b>{it.ten || it.ma}</b>
                    <span className="qs-ai-sc-sub">
                      {[it.ma && it.ma !== it.ten ? it.ma : '', it.thuongHieu, fmtSrc(it.sources)].filter(Boolean).join(' · ')}
                    </span>
                  </div>
                </div>
              ))}
              {missingTotal > missing.length && (
                <div className="qs-ai-sc-empty">Hiển thị {missing.length}/{missingTotal} sản phẩm chưa có trong danh mục.</div>
              )}
            </>
          )
        )}
      </div>

      {mergedWarnings.length > 0 && (
        <ul className="qs-ai-sc-warn">
          {mergedWarnings.map((w, i) => <li key={i}>{w}</li>)}
        </ul>
      )}

      {(curTab === 'errors' || curTab === 'reference') && activeProps.length > 0 && (
        <div className="qs-ai-sc-foot">
          {openProps.length > 0 ? (
            <>
              {(anyBusy || doneCount > 0) && (
                <span className="qs-ai-sc-foot-st">{anyBusy ? 'Đang ghi…' : `Đã sửa ${doneCount}/${totalCount}`}</span>
              )}
              <button type="button" className="qsc-btn" disabled={anyBusy} onClick={cancelAll}>Huỷ</button>
              <button
                type="button"
                className="qsc-btn blue"
                disabled={anyBusy || !selectedLinks.length}
                onClick={applySelected}
              >
                <QsIcon name="check" size={12} stroke={3} />
                Áp dụng đã chọn ({selectedLinks.length})
              </button>
            </>
          ) : (
            <span className={`qs-ai-sc-foot-st${allDone ? ' ok' : ''}`}>
              {allDone ? `Đã sửa hết ${totalCount} sản phẩm` : anyExpired ? 'Đề xuất đã hết hiệu lực' : anyCancel ? 'Đã huỷ' : 'Đã hoàn tất'}
            </span>
          )}
        </div>
      )}
    </div>
  )
}
