import { useState } from 'react'
import QsIcon from '../common/QsIcon'
import AccessCats, { Cell, Na } from './AccessCats'
import { useQsSession } from '../../session/QsSession'
import { setHas, normSet, countSet, clipSet, clipOwn, tabsOnly, dropCats, itemHas, itemDenied, setItem, countItems, itemGroups, countCats } from './accessUtil'
import './admin.css'
import '../congty/congty.css'

const SECURE_TIP = 'Số nhạy cảm: bỏ hết các mục cùng nhóm ở mọi tab thì máy chủ cũng không gửi số này'

const itemTip = x => [x.hidden ? 'Đang ẩn: ' + x.hiddenLabels.join(', ') : '', x.readonly ? 'Chỉ xem: ' + x.readonlyLabels.join(', ') : ''].filter(Boolean).join('\n')

/* Ma trận phân quyền (N21): nhóm = module (thu gọn được), dòng = tab, cột = thao tác. Tab có mục nhỏ (items: cột, số liệu, khối)
   mở thêm được cấp 4: mỗi mục Xem / Sửa, mặc định được hết theo tab, chỉ lưu mục bị bỏ (accessUtil, khoá "!").
   Tab có "cats": true mở thêm nhóm "Hạng mục" (AccessCats.jsx, khoá "^"): ẩn hạng mục, bỏ Xem / Sửa cột theo hạng mục.
   Props:
   - catalog: {actions: [{key, label}], modules: [{key, label, tabs: [{key, label, actions, items?: [{key, label, group, actions, secure?}]}]}]}
     (GET /api/v1/access/catalog; tab có thể có cats: true)
   - value: tập quyền {module: {tab: [thao tác]}} | null (null = "Theo mặc định cũ", chưa đặt riêng)
   - onChange(next | null)
   - ceiling: tập quyền tối đa được tích (quyền người cấp / trần công ty); null = không giới hạn
   - fallback: tập quyền đang áp dụng khi value = null (chỉ hiển thị; chọn "Tuỳ chỉnh" bắt đầu từ quyền tab của nó, không chép mục bị trần ẩn)
   - allowDefault: cho chọn "Theo mặc định cũ"; defaultText: mô tả chế độ đó
   - autoCustom: đang "Theo mặc định cũ" mà bấm một ô thì tự chuyển sang Tuỳ chỉnh (bắt đầu từ fallback như nút Tuỳ chỉnh) và áp luôn ô vừa bấm
   - readOnly */
export default function AccessMatrix({ catalog, value, onChange, ceiling = null, fallback = null, allowDefault = true, defaultText = '', readOnly = false, autoCustom = false }) {
  const [open, setOpen] = useState({})
  const [openT, setOpenT] = useState({})   // tab đang mở mục nhỏ, khoá 'module/tab'
  // Mục riêng bị bỏ khi ẩn hạng mục (AccessCats), khoá 'module/tab' -> {mã: {mã: mục}}: giữ khi thu gọn tab, mất khi đóng hộp
  const [catStash, setCatStash] = useState({})
  const { isSuper } = useQsSession()
  if (!catalog) return null
  const custom = value != null
  const shown = custom ? value : (fallback || {})
  const edit = (custom || autoCustom) && !readOnly
  // Tập gốc để sửa: chưa tuỳ chỉnh (autoCustom) thì bắt đầu từ fallback, giống nút "Tuỳ chỉnh"
  const base = custom ? value : autoCustom ? clipOwn(tabsOnly(fallback), ceiling, catalog) : null
  const acts = catalog.actions
  const sup = (t, a) => t.actions.indexOf(a) >= 0
  const inCeil = (m, t, a) => !ceiling || setHas(ceiling, m, t, a)
  const ok = (m, t, a) => sup(t, a) && inCeil(m.key, t.key, a)
  // Ô tích được của 1 nhóm: [[module, tab, action]...]
  const cellsOf = (mods, tabFilter, actFilter) => {
    const out = []
    mods.forEach(m => m.tabs.forEach(t => {
      if (tabFilter && tabFilter !== t.key) return
      acts.forEach(a => { if ((!actFilter || actFilter === a.key) && ok(m, t, a.key)) out.push([m.key, t.key, a.key]) })
    }))
    return out
  }
  const stateOf = cells => {
    const n = cells.filter(c => setHas(shown, c[0], c[1], c[2])).length
    return !cells.length ? 'dis' : n === cells.length ? 'on' : n ? 'mixed' : 'off'
  }

  const partOf = cells => cells.filter(c => setHas(shown, c[0], c[1], c[2])).length + '/' + cells.length   // chỉ hiện ở ô "một phần"

  /* Bật / tắt nhiều ô: bật thao tác khác "Xem" thì bật luôn "Xem" của tab; tắt "Xem" thì bỏ hết tab đó */
  function apply(cells, on) {
    if (!edit) return
    const next = JSON.parse(JSON.stringify(base || {}))
    const add = (m, t, a) => {
      next[m] = next[m] || {}
      const l = next[m][t] = next[m][t] || []
      if (l.indexOf(a) < 0) l.push(a)
    }
    cells.forEach(([m, t, a]) => {
      if (on) {
        add(m, t, a)
        if (a !== 'view' && inCeil(m, t, 'view')) add(m, t, 'view')
      } else if (next[m] && next[m][t]) {
        if (a === 'view') delete next[m][t]
        else next[m][t] = next[m][t].filter(x => x !== a)
      }
    })
    onChange(normSet(next, catalog, true))   // giữ danh sách mục đã ẩn kể cả khi tab đang tắt xem
  }
  const toggle = cells => apply(cells, stateOf(cells) !== 'on')

  /* ---- Mục nhỏ (cấp 4) ---- */
  const hasItems = catalog.modules.some(m => m.tabs.some(t => (t.items || []).length))
  const hasCats = catalog.modules.some(m => m.tabs.some(t => t.cats))
  const catTabs = [].concat(...catalog.modules.map(m => m.tabs.filter(t => t.cats).map(t => t.label))).join(', ')
  const itemInCeil = (m, t, it, a) => !ceiling || itemHas(ceiling, m, t, it.key, a)
  // Thao tác a của mục bật / tắt được: tab đang có thao tác đó, không bị trần chặn
  const itemOk = (m, t, it, a) => it.actions.indexOf(a) >= 0 && setHas(shown, m, t, a) && itemInCeil(m, t, it, a)
  const itemSt = (m, t, it, a) => (!itemOk(m, t, it, a) ? 'dis' : itemDenied(shown, m, t, it.key, a) ? 'off' : 'on')
  const itemsSt = (m, t, its, a) => {
    const l = its.filter(it => itemOk(m, t, it, a))
    const n = l.filter(it => !itemDenied(shown, m, t, it.key, a)).length
    return { list: l, st: !l.length ? 'dis' : n === l.length ? 'on' : n ? 'mixed' : 'off', part: n + '/' + l.length }
  }
  const setItems = (m, t, its, a, on) => { if (edit) onChange(setItem(base || {}, catalog, m, t, its.map(it => it.key), a, on, ceiling)) }
  const whyDis = (m, t, it, a) => (!itemInCeil(m, t, it, a) ? ' — ngoài phạm vi được cấp' : !setHas(shown, m, t, a) ? ' — tab chưa được cấp thao tác này' : '')
  // Tập để đếm mục: cả phần bị trần chặn
  const eff = ceiling ? clipSet(shown, ceiling, catalog) : shown
  // Hạng mục đặt riêng: "Theo mặc định cũ" không có (phần "^" trong fallback là của trần, AccessCats hiện riêng là giới hạn ở cấp trên)
  const catShown = custom || !hasCats ? shown : dropCats(shown)

  const all = cellsOf(catalog.modules)
  const total = all.length
  const onN = countSet(ceiling ? eff : normSet(shown, catalog))
  const over = custom && ceiling ? countSet(normSet(value, catalog)) - countSet(clipSet(value, ceiling, catalog)) : 0
  const allOpen = catalog.modules.every(m => open[m.key])
  const allSt = stateOf(all)

  return (
    <div className={`qsa-am${edit ? '' : ' ro'}`}>
      <div className="qsa-am-bar">
        {allowDefault && !readOnly ? (
          <div className="qsco-seg qsa-am-mode" role="radiogroup">
            <button type="button" role="radio" aria-checked={!custom} className={`qsco-seg-b${custom ? '' : ' on'}`}
              onClick={() => { if (custom) onChange(null) }}>Theo mặc định cũ</button>
            <button type="button" role="radio" aria-checked={custom} className={`qsco-seg-b${custom ? ' on' : ''}`}
              onClick={() => { if (!custom) onChange(clipOwn(tabsOnly(fallback), ceiling, catalog)) }}>Tuỳ chỉnh</button>
          </div>
        ) : null}
        <span className={`qsco-cnt${onN ? '' : ' zero'}`} title="Số ô quyền đang bật / số ô được phép">Đang bật {onN} / {total} quyền</span>
        <span className="qsco-f-sp" />
        <button type="button" className="qsco-all" onClick={() => {
          const o = {}; if (!allOpen) catalog.modules.forEach(m => { o[m.key] = true }); setOpen(o)
        }}>{allOpen ? 'Thu gọn tất cả' : 'Mở tất cả tab'}</button>
        {edit ? <button type="button" className="qsco-all qsa-am-all" onClick={() => apply(all, allSt !== 'on')}>{allSt === 'on' ? 'Bỏ hết' : 'Chọn hết'}</button> : null}
      </div>
      {!custom && defaultText ? (
        <div className="qsa-am-note"><QsIcon name={autoCustom ? 'sliders' : 'lock'} size={13} /><span>{defaultText}</span></div>
      ) : null}
      {over > 0 ? <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>{over} quyền vượt phạm vi được cấp (ô viền cam) — sẽ bị bỏ khi lưu.</span></div> : null}

      <div className="qsa-am-lg" aria-hidden="true">
        <span><i className="qsa-am-ck on"><QsIcon name="check" size={16} /></i>Được dùng</span>
        <span><i className="qsa-am-ck mixed" />Một phần (số quyền bật / tổng)</span>
        <span><i className="qsa-am-ck off" />Chưa cấp</span>
        {ceiling ? <span><i className="qsa-am-ck dis" />Ngoài phạm vi được cấp</span> : hasItems ? <span><i className="qsa-am-ck dis" />Mục của tab chưa được cấp</span> : null}
        <span><i className="qsa-am-na">–</i>Không có thao tác này</span>
      </div>

      {hasItems ? (
        <div className="qsa-am-hint"><QsIcon name="eye" size={14} /><span>Bấm vào tên tab có ghi số <b>mục</b> để ẩn / hiện từng cột, số liệu, khối trong tab. Mặc định mọi mục đều hiện theo quyền của tab;
          mục có <i className="qsa-am-sec" title={SECURE_TIP}><QsIcon name="lock" size={12} /></i> là số nhạy cảm: bỏ hết các mục cùng nhóm ở mọi tab thì máy chủ cũng không gửi số đó.</span></div>
      ) : null}
      {hasCats ? (
        <div className="qsa-am-hint"><QsIcon name="list" size={14} /><span>Nhóm <b>Hạng mục</b> áp cho tab {catTabs}: bỏ Xem để ẩn dòng của hạng mục ở chính tab đó
          (không hiện, không cộng vào tổng, không xuất ra file), hoặc mở hạng mục để bỏ Xem / Sửa từng cột. Hạng mục con theo hạng mục cha gần nhất có đặt riêng;
          ẩn hạng mục cha thì ẩn cả nhánh.</span></div>
      ) : null}

      <div className="qsa-am-scroll">
        <div className="qsa-am-grid" role="table" aria-label="Ma trận phân quyền">
          <div className="qsa-am-row qsa-am-head" role="row">
            <span className="qsa-am-lbl" role="columnheader">Phân hệ / Tab</span>
            {acts.map(a => {
              const cells = cellsOf(catalog.modules, null, a.key)
              return (
                <span key={a.key} className="qsa-am-c" role="columnheader">
                  {edit && cells.length ? <button type="button" className="qsa-am-hb" title={'Bật / tắt "' + a.label + '" cho mọi phân hệ'} onClick={() => toggle(cells)}>{a.label}</button> : a.label}
                </span>
              )
            })}
            <span className="qsa-am-c" role="columnheader">Tất cả</span>
          </div>

          {catalog.modules.map(m => {
            const mc = cellsOf([m])
            const isOpen = !!open[m.key]
            const out = !mc.length
            const on = mc.filter(c => setHas(shown, c[0], c[1], c[2])).length
            const mi = countItems(eff, catalog, m.key)
            return (
              <div key={m.key} className={`qsa-am-grp${isOpen ? ' open' : ''}${out ? ' out' : ''}`} role="rowgroup">
                <div className="qsa-am-row qsa-am-mod" role="row">
                  <button type="button" className="qsa-am-lbl qsa-am-tg" aria-expanded={isOpen} onClick={() => setOpen(o => ({ ...o, [m.key]: !o[m.key] }))}>
                    <svg className="qsa-am-car" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
                    <span className="qsa-am-nm"><b>{m.label}</b>
                      <em title={m.tabs.map(t => t.label).join(', ')}>{m.tabs.length} tab: {m.tabs.map(t => t.label).join(', ')}</em>
                      {!out && (mi.hidden || mi.readonly) ? <i className="qsa-am-n warn" title={itemTip(mi)}>{[mi.hidden ? 'ẩn ' + mi.hidden + ' mục' : '', mi.readonly ? mi.readonly + ' mục chỉ xem' : ''].filter(Boolean).join(' · ')}</i> : null}</span>
                    {out ? <i className="qsa-am-out">Ngoài phạm vi</i> : <i className={`qsa-am-n${on ? ' on' : ''}`}>{on}/{mc.length}</i>}
                  </button>
                  {acts.map(a => {
                    if (!m.tabs.some(t => sup(t, a.key))) return <Na key={a.key} />
                    const cells = cellsOf([m], null, a.key)
                    return <Cell key={a.key} st={stateOf(cells)} part={partOf(cells)} edit={edit} title={m.label + ' · ' + a.label + ' (mọi tab)'} onClick={() => toggle(cells)} />
                  })}
                  <Cell st={stateOf(mc)} part={partOf(mc)} edit={edit} title={m.label + ' · mọi thao tác'} onClick={() => toggle(mc)} />
                </div>
                {isOpen ? m.tabs.map(t => {
                  const rc = cellsOf([m], t.key)
                  const items = t.items || []
                  const tk = m.key + '/' + t.key
                  const xp = items.length > 0 || !!t.cats
                  const tOpen = xp && !!openT[tk]
                  const ti = items.length ? countItems(eff, catalog, m.key, t.key) : null
                  const tc = t.cats ? countCats(catShown, catalog, m.key, t.key) : null
                  const row = (
                    <div key={t.key} className={`qsa-am-row qsa-am-tab${tOpen ? ' open' : ''}`} role="row">
                      {xp ? (
                        <button type="button" className="qsa-am-lbl qsa-am-tg" aria-expanded={tOpen} title={m.label + ' > ' + t.label + (tOpen ? ': thu gọn các mục' : items.length ? ': mở ' + items.length + ' mục trong tab' : ': mở hạng mục')}
                          onClick={() => setOpenT(o => ({ ...o, [tk]: !o[tk] }))}>
                          <svg className="qsa-am-car2" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
                          <span className="qsa-am-tn"><span>{t.label}</span>
                            {!items.length ? null : !ti.total ? <i className="qsa-am-n">{items.length} mục</i>
                              : <i className={`qsa-am-n${ti.hidden || ti.readonly ? ' warn' : ''}`}
                                title={itemTip(ti) || 'Mọi mục đều hiện'}>
                                {ti.shown}/{ti.total} mục{ti.readonly ? ' · ' + ti.readonly + ' chỉ xem' : ''}</i>}
                            {tc && tc.limited ? <i className="qsa-am-n warn" title="Số hạng mục bị ẩn hoặc bỏ cột ở tab này">{tc.limited} hạng mục giới hạn</i> : null}
                          </span>
                        </button>
                      ) : <span className="qsa-am-lbl" role="rowheader" title={m.label + ' > ' + t.label}>{t.label}</span>}
                      {acts.map(a => {
                        if (!sup(t, a.key)) return <Na key={a.key} />
                        const has = setHas(shown, m.key, t.key, a.key)
                        const inC = inCeil(m.key, t.key, a.key)
                        const st = !inC ? (has && custom ? 'over' : 'dis') : has ? 'on' : 'off'
                        return <Cell key={a.key} st={st} edit={edit} title={m.label + ' > ' + t.label + ' · ' + a.label + (inC ? '' : ' — ngoài phạm vi được cấp')}
                          onClick={() => apply([[m.key, t.key, a.key]], !has)} />
                      })}
                      <Cell st={stateOf(rc)} part={partOf(rc)} edit={edit} title={t.label + ' · mọi thao tác'} onClick={() => toggle(rc)} />
                    </div>
                  )
                  if (!tOpen) return row
                  const cats = t.cats ? [<AccessCats key={tk + '/^'} catalog={catalog} m={m} t={t} acts={acts} shown={catShown} value={edit ? base : value}
                    ceiling={ceiling} ceilMerge={!!ceiling && !isSuper} edit={edit} onChange={onChange}
                    stash={catStash[tk]} onStash={fn => setCatStash(o => ({ ...o, [tk]: fn(o[tk] || {}) }))} />] : []
                  return [row].concat(itemGroups(t).map(g => (
                    <div key={tk + '/' + g.label} className="qsa-am-its" role="presentation">
                      {g.label ? (
                        <div className="qsa-am-row qsa-am-ig" role="row">
                          <span className="qsa-am-lbl" role="rowheader">{g.label}<em>{g.items.length} mục</em></span>
                          {acts.map(a => {
                            if (!g.items.some(it => it.actions.indexOf(a.key) >= 0)) return <Na key={a.key} />
                            const x = itemsSt(m.key, t.key, g.items, a.key)
                            return <Cell key={a.key} st={x.st} part={x.part} edit={edit} title={t.label + ' > ' + g.label + ' · ' + a.label + ' cả nhóm'}
                              onClick={() => setItems(m.key, t.key, x.list, a.key, x.st !== 'on')} />
                          })}
                          <Na />
                        </div>
                      ) : null}
                      {g.items.map(it => {
                        const hid = itemDenied(eff, m.key, t.key, it.key)
                        return (
                          <div key={it.key} className={`qsa-am-row qsa-am-item${hid ? ' hid' : ''}`} role="row">
                            <span className="qsa-am-lbl" role="rowheader"><span className="qsa-am-il">{it.label}</span>
                              {it.secure ? <i className="qsa-am-sec" title={SECURE_TIP}><QsIcon name="lock" size={12} /></i> : null}</span>
                            {acts.map(a => {
                              if (it.actions.indexOf(a.key) < 0) return <Na key={a.key} />
                              const st = itemSt(m.key, t.key, it, a.key)
                              return <Cell key={a.key} st={st} edit={edit} title={t.label + ' > ' + it.label + ' · ' + a.label + whyDis(m.key, t.key, it, a.key)}
                                onClick={() => setItems(m.key, t.key, [it], a.key, st !== 'on')} />
                            })}
                            <Na />
                          </div>
                        )
                      })}
                    </div>
                  )), cats)
                }) : null}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
