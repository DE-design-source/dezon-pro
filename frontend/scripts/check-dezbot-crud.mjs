import assert from 'node:assert/strict'
import { existsSync, readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const REPRO = process.argv.includes('--repro')

function freshMock() {
  return {
    state: {
      cur: { maDA: 'DA-1', ten: 'Nhà phố Q7', vat: 8 },
      tab: 'boc',
      node: '3.2.6.1',
      lines: [],
      products: [],
      projects: [{ maDA: 'DA-1', ten: 'Nhà phố Q7', trangThai: 'Đang thực hiện', tienDo: 40 }],
      poSeq: 0,
    },
    canMap: {},
    tabOfFn: t => t,
    lineTabFn: (action, def) => def || 'boc',
    hasCats: false,
    lineFieldsDeniedRes: [],
    lineVisibleFn: () => true,
    colDeniedFn: () => false,
    colEditableAtFn: () => true,
    dialogState: { toast: { id: 0, on: false, text: '' } },
    toastSeq: 0,
    dialogSubs: new Set(),
    calls: [],
    storeHandlers: {
      addLine: async (prod, sl, temp) => ({ ...temp, lineId: 'S-NEW', soLuong: sl }),
      updateLine: async (id, fields) => ({ lineId: id, ...fields }),
      deleteLines: async ids => ids.length,
    },
    handlers: {
      updateLine: async (id, fields) => ({ lineId: id, ...fields }),
      addLine: async (prod, sl, temp) => ({ ...temp, lineId: 'L-NEW', soLuong: sl, _pending: false }),
      deleteLines: async ids => ids.length,
      applyEditsRec: async edits => edits.length,
      reloadProducts: async () => {},
      reloadProjects: async () => {},
      refreshNotifCount: () => {},
      updateDbProductTracked: async () => ({ updated: true, daDuyet: true }),
      setSpDuyet: async () => ({ ok: 1, errors: [] }),
      deleteDbProduct: async () => ({ ok: true }),
      requestDeleteProducts: async list => ({ count: list.length }),
      requestProjectEdit: async () => ({ applied: true }),
      getPurchaseOrders: async () => [],
      setPurchaseStatus: async () => ({ ok: true }),
      patchProducts: () => {},
      spUndoPush_: () => {},
      getCombo: async () => [],
    },
  }
}

globalThis.__dezbotMock = freshMock()

function emitToast(text) {
  const m = globalThis.__dezbotMock
  m.toastSeq++
  m.dialogState = { toast: { id: m.toastSeq, on: true, text } }
  m.dialogSubs.forEach(fn => fn())
}

const STUBS = {
  dialogs: `
    export const getDialogs = () => globalThis.__dezbotMock.dialogState
    export const subscribeDialogs = fn => { globalThis.__dezbotMock.dialogSubs.add(fn); return () => globalThis.__dezbotMock.dialogSubs.delete(fn) }
    export const qsToast = text => {
      const m = globalThis.__dezbotMock
      m.calls.push(['toast', text])
      m.toastSeq++
      m.dialogState = { toast: { id: m.toastSeq, on: true, text } }
      m.dialogSubs.forEach(fn => fn())
    }
    export const qsConfirm = async () => true
    export const qsAsk = async () => ''
  `,
  store: `
    export const getState = () => globalThis.__dezbotMock.state
    export const setState = fn => {
      const m = globalThis.__dezbotMock
      const patch = typeof fn === 'function' ? fn(m.state) : fn
      m.state = { ...m.state, ...(patch || {}) }
      m.calls.push(['setState', patch])
    }
    export const lineOf_ = id => (globalThis.__dezbotMock.state.lines || []).find(l => l && String(l.lineId) === String(id)) || null
    export const reloadProducts = async (...args) => { globalThis.__dezbotMock.calls.push(['reloadProducts', args]); return globalThis.__dezbotMock.handlers.reloadProducts(...args) }
    export const reloadProjects = async (...args) => { globalThis.__dezbotMock.calls.push(['reloadProjects', args]); return globalThis.__dezbotMock.handlers.reloadProjects(...args) }
    export const refreshNotifCount = (...args) => { globalThis.__dezbotMock.calls.push(['refreshNotifCount', args]); return globalThis.__dezbotMock.handlers.refreshNotifCount(...args) }
    export const reloadLines = async () => {}
    export const syncProj = async () => {}
    let _tmp = 0
    export const newTmpId = () => 'tmp_' + (++_tmp)
    export const isTmp = id => String(id || '').startsWith('tmp_')
    export const toast = text => globalThis.__dezbotMock.calls.push(['store.toast', text])
    export const isSharedMa = () => false
    export const SHARE_RO_MSG = 'Chỉ xem'
    export const addLine = async (...args) => { globalThis.__dezbotMock.calls.push(['store.addLine', args]); return globalThis.__dezbotMock.storeHandlers.addLine(...args) }
    export const addBlankLine = async (...args) => { globalThis.__dezbotMock.calls.push(['store.addBlankLine', args]); return null }
    export const updateLine = async (...args) => { globalThis.__dezbotMock.calls.push(['store.updateLine', args]); return globalThis.__dezbotMock.storeHandlers.updateLine(...args) }
    export const deleteLines = async (...args) => { globalThis.__dezbotMock.calls.push(['store.deleteLines', args]); return globalThis.__dezbotMock.storeHandlers.deleteLines(...args) }
    export const moveLine = async () => []
    export const reorderLines = async () => []
    export const histRunAddDel = async e => e
    export const createProject = async () => null
    export const updateProject = async () => null
    export const deleteProject = async () => null
    export const duplicateProject = async () => null
  `,
  qsGuard: `
    export const addLine = async (...args) => { globalThis.__dezbotMock.calls.push(['addLine', args]); return globalThis.__dezbotMock.handlers.addLine(...args) }
    export const updateLine = async (...args) => { globalThis.__dezbotMock.calls.push(['updateLine', args]); return globalThis.__dezbotMock.handlers.updateLine(...args) }
    export const deleteLines = async (...args) => { globalThis.__dezbotMock.calls.push(['deleteLines', args]); return globalThis.__dezbotMock.handlers.deleteLines(...args) }
    export const moveLine = async () => []
    export const updateProject = async () => {}
    export const lineFieldsDenied = (...args) => globalThis.__dezbotMock.lineFieldsDeniedRes
    export const denyLineFields = () => false
  `,
  qsAccess: `
    export const qsCan = (tab, action) => {
      const m = globalThis.__dezbotMock.canMap
      const k = tab + '/' + action
      return Object.prototype.hasOwnProperty.call(m, k) ? !!m[k] : true
    }
    export const qsTabOf = t => globalThis.__dezbotMock.tabOfFn(t)
    export const denyQs = () => false
    export const lineTab = (action, def) => globalThis.__dezbotMock.lineTabFn(action, def)
    export const qsHasCats = () => globalThis.__dezbotMock.hasCats
    export const qsItem = () => true
    export const qsCanOwn = (tab, action) => qsCan(tab, action)
  `,
  qsApi: `
    export const updateDbProductTracked = async (...args) => { globalThis.__dezbotMock.calls.push(['updateDbProductTracked', args]); return globalThis.__dezbotMock.handlers.updateDbProductTracked(...args) }
    export const setSpDuyet = async (...args) => { globalThis.__dezbotMock.calls.push(['setSpDuyet', args]); return globalThis.__dezbotMock.handlers.setSpDuyet(...args) }
    export const deleteDbProduct = async (...args) => { globalThis.__dezbotMock.calls.push(['deleteDbProduct', args]); return globalThis.__dezbotMock.handlers.deleteDbProduct(...args) }
    export const requestDeleteProducts = async (...args) => { globalThis.__dezbotMock.calls.push(['requestDeleteProducts', args]); return globalThis.__dezbotMock.handlers.requestDeleteProducts(...args) }
    export const requestProjectEdit = async (...args) => { globalThis.__dezbotMock.calls.push(['requestProjectEdit', args]); return globalThis.__dezbotMock.handlers.requestProjectEdit(...args) }
    export const getPurchaseOrders = async (...args) => { globalThis.__dezbotMock.calls.push(['getPurchaseOrders', args]); return globalThis.__dezbotMock.handlers.getPurchaseOrders(...args) }
    export const setPurchaseStatus = async (...args) => { globalThis.__dezbotMock.calls.push(['setPurchaseStatus', args]); return globalThis.__dezbotMock.handlers.setPurchaseStatus(...args) }
    export const getCombo = async (...args) => globalThis.__dezbotMock.handlers.getCombo(...args)
  `,
  files: `
    export const mediaUrl = v => String(v || '')
    export const downloadPost = async () => true
  `,
  costActions: `
    export const applyEditsRec = async (...args) => { globalThis.__dezbotMock.calls.push(['applyEditsRec', args]); return globalThis.__dezbotMock.handlers.applyEditsRec(...args) }
  `,
  spActions: `
    export const patchProducts = (...args) => { globalThis.__dezbotMock.calls.push(['patchProducts', args]); return globalThis.__dezbotMock.handlers.patchProducts(...args) }
    export const spUndoPush_ = (...args) => { globalThis.__dezbotMock.calls.push(['spUndoPush_', args]); return globalThis.__dezbotMock.handlers.spUndoPush_(...args) }
  `,
  spItems: `
    export const spHideCol = () => false
    export const spRowHid = () => false
  `,
  itemCols: `
    export const colDenied = (...args) => globalThis.__dezbotMock.colDeniedFn(...args)
    export const colEditableAt = (...args) => globalThis.__dezbotMock.colEditableAtFn(...args)
    export const lineVisible = (...args) => globalThis.__dezbotMock.lineVisibleFn(...args)
    export const prodGiaHid = () => false
  `,
  bocSync: `
    export const lnDiff_ = () => []
  `,
  son2Cols: `
    export const son2Live = () => false
  `,
  projData: `
    export const projDataSet_ = () => {}
  `,
  tkModel: `
    export const LINE_OWNER_AN = ['donGia', 'donGiaBan', 'thanhTienBan', 'lnPct']
  `,
}

const stubUrl = name => 'data:text/javascript,' + encodeURIComponent(STUBS[name])

registerHooks({
  resolve(specifier, context, nextResolve) {
    if (context.parentURL && context.parentURL.includes('/pages/QS/')) {
      const s = specifier
      if (s.endsWith('/common/dialogs')) return { url: stubUrl('dialogs'), shortCircuit: true }
      if (s.endsWith('/state/store') || (s === './store' && context.parentURL.includes('/pages/QS/state/'))) return { url: stubUrl('store'), shortCircuit: true }
      if (s.endsWith('/state/qsGuard')) return { url: stubUrl('qsGuard'), shortCircuit: true }
      if (s.endsWith('/state/qsAccess') || (s === './qsAccess' && context.parentURL.includes('/pages/QS/state/'))) return { url: stubUrl('qsAccess'), shortCircuit: true }
      if (s.endsWith('/api/qsApi')) return { url: stubUrl('qsApi'), shortCircuit: true }
      if (s.endsWith('/api/files')) return { url: stubUrl('files'), shortCircuit: true }
      if (s.endsWith('/cost/costActions')) return { url: stubUrl('costActions'), shortCircuit: true }
      if (s.endsWith('/products/list/spActions')) return { url: stubUrl('spActions'), shortCircuit: true }
      if (s === './spItems' && context.parentURL.includes('/products/list/')) return { url: stubUrl('spItems'), shortCircuit: true }
      if (s.endsWith('/lib/itemCols.js') || s.endsWith('/lib/itemCols')) return { url: stubUrl('itemCols'), shortCircuit: true }
      if (s.endsWith('/lib/bocSync.js') || s.endsWith('/lib/bocSync')) return { url: stubUrl('bocSync'), shortCircuit: true }
      if (s === './son2Cols.js' || s === './son2Cols') return { url: stubUrl('son2Cols'), shortCircuit: true }
      if (s.endsWith('/state/projData')) return { url: stubUrl('projData'), shortCircuit: true }
      if (s === './tkModel') return { url: stubUrl('tkModel'), shortCircuit: true }

      // Vite cho phép import không đuôi .js: hỗ trợ cho Node ESM
      if ((s.startsWith('./') || s.startsWith('../')) && !/\.(js|mjs|cjs|jsx|json|css)$/.test(s)) {
        const parentPath = fileURLToPath(context.parentURL)
        const cand = resolve(dirname(parentPath), s + '.js')
        if (existsSync(cand)) return { url: pathToFileURL(cand).href, shortCircuit: true }
      }
    }
    return nextResolve(specifier, context)
  },
})

const { splitIds, pickThucThi, sameVal, withToasts, withToastErr } = await import('../src/pages/QS/components/dezbot/registry.js')
const { runProposal } = await import('../src/pages/QS/components/dezbot/executors.js')
const realQsGuard = await import('../src/pages/QS/state/qsGuard.js')

const reset = () => {
  globalThis.__dezbotMock = freshMock()
  return globalThis.__dezbotMock
}

const called = (m, name) => m.calls.filter(c => c[0] === name)

// ───────────── Nhóm test luôn chạy (PASS — hồi quy CRUD Frontend) ─────────────

async function runRegressionTests() {
  // 1. registry.js
  {
    assert.equal(splitIds({ doiTuong: [{ id: 't1' }], thucThi: { edits: [{ tid: 't1' }] } }), null)
    assert.equal(splitIds({ doiTuong: [{ id: 't1' }, { id: 't2' }], thucThi: { edits: [{ tid: 't1' }, { tid: '' }] } }), null)
    assert.deepEqual(
      splitIds({ doiTuong: [{ id: 't1' }, { id: 't2' }], thucThi: { maDA: 'DA-1', edits: [{ tid: 't1' }, { tid: 't2' }] } }),
      ['t1', 't2'],
    )
    assert.deepEqual(
      pickThucThi({ maDA: 'DA-1', mode: 'xoa', items: [{ tid: 't1', key: '1' }, { tid: 't2', key: '2' }] }, ['t2']),
      { maDA: 'DA-1', mode: 'xoa', items: [{ tid: 't2', key: '2' }] },
    )
    assert.equal(sameVal(10, '10'), true)
    assert.equal(sameVal(0, ''), true)
    assert.equal(sameVal('abc', 'def'), false)
    assert.equal(sameVal(null, ''), true)

    reset()
    const { r, toasts } = await withToasts(async () => {
      emitToast('Đã lưu tạm')
      emitToast('Xung đột 409')
      emitToast('Dezbot đã sửa 1 dòng')
      return 1
    })
    assert.equal(r, 1)
    assert.equal(toasts.length, 3)
    assert.equal(withToastErr('Ghi được 0/1 dòng', toasts), 'Ghi được 0/1 dòng - Xung đột 409')
  }

  // 2. executors.js: chặn sai dự án, loại lạ, lọc tids
  {
    reset()
    const rDiff = await runProposal({ nhom: 'boc', thaoTac: 'sua', thucThi: { maDA: 'DA-2', edits: [] } }, { maDA: 'DA-1' })
    assert.equal(rDiff.ok, false)
    assert.equal(rDiff.stale, true)

    const rUnk = await runProposal({ nhom: 'khac', thaoTac: 'sua', thucThi: {} }, { maDA: 'DA-1' })
    assert.equal(rUnk.ok, false)
    assert.match(rUnk.error, /chưa hỗ trợ/)
  }

  // 3. boc.sua
  {
    const m = reset()
    m.state.lines = [
      { lineId: 'L1', ten: 'Đèn 1', soLuong: 2, nhom: '3.2.6.1', tang: '' },
      { lineId: 'L2', ten: 'Đèn 2', soLuong: 4, nhom: '3.2.6.1', tang: '' },
    ]
    const p = {
      nhom: 'boc',
      thaoTac: 'sua',
      doiTuong: [{ id: 't1' }, { id: 't2' }],
      thucThi: {
        maDA: 'DA-1',
        edits: [
          { lineId: 'L1', truoc: { soLuong: 2 }, fields: { soLuong: 5 }, tid: 't1' },
          { lineId: 'L2', truoc: { soLuong: 4 }, fields: { soLuong: 6 }, tid: 't2' },
        ],
      },
    }
    const rPart = await runProposal(p, { maDA: 'DA-1', tab: 'boc' }, ['t1'])
    assert.equal(rPart.ok, true)
    assert.equal(rPart.n, 1)
    assert.equal(called(m, 'applyEditsRec')[0][1][0].length, 1)
    assert.equal(called(m, 'applyEditsRec')[0][1][0][0].id, 'L1')

    // stale: soLuong lệch
    m.state.lines[0].soLuong = 9
    const rStale = await runProposal(p, { maDA: 'DA-1', tab: 'boc' }, ['t1'])
    assert.equal(rStale.stale, true)

    // stale: _pending
    m.state.lines[0].soLuong = 2
    m.state.lines[0]._pending = true
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'boc' }, ['t1'])).stale, true)

    // stale: đã bị xoá
    m.state.lines = []
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'boc' }, ['t1'])).stale, true)

    // lỗi ghi thiếu dòng kèm toast
    const m2 = reset()
    m2.state.lines = [{ lineId: 'L1', ten: 'Đèn 1', soLuong: 2 }]
    m2.handlers.applyEditsRec = async () => { emitToast('Lỗi 403 không có quyền'); return 0 }
    const rFail = await runProposal({
      nhom: 'boc', thaoTac: 'sua', thucThi: { maDA: 'DA-1', edits: [{ lineId: 'L1', truoc: { soLuong: 2 }, fields: { soLuong: 3 } }] },
    }, { maDA: 'DA-1', tab: 'boc' })
    assert.equal(rFail.ok, false)
    assert.match(rFail.error, /403/)
  }

  // 4. boc.xoa
  {
    const m = reset()
    m.state.lines = [{ lineId: 'L1', ten: 'Đèn 1', soLuong: 2 }]
    const p = { nhom: 'boc', thaoTac: 'xoa', thucThi: { maDA: 'DA-1', lines: [{ lineId: 'L1', ten: 'Đèn 1', soLuong: 2 }] } }
    const rOk = await runProposal(p, { maDA: 'DA-1', tab: 'boc' })
    assert.equal(rOk.ok, true)
    assert.equal(rOk.n, 1)

    m.state.lines[0].soLuong = 99
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'boc' })).stale, true)

    m.state.lines[0].soLuong = 2
    m.handlers.deleteLines = async () => { emitToast('Server từ chối xoá'); return 0 }
    const rFail = await runProposal(p, { maDA: 'DA-1', tab: 'boc' })
    assert.equal(rFail.ok, false)
    assert.match(rFail.error, /Server từ chối xoá/)
  }

  // 5. boc.them (tự reloadProducts khi thiếu cache, stale khi đổi tên, thêm mới thành công)
  {
    const m = reset()
    m.state.products = []
    m.handlers.reloadProducts = async () => {
      m.state.products = [{ recordId: '42', ma: 'DEN-01', ten: 'Đèn âm trần 9W', muc: 'Thiết bị đèn', daDuyet: true, giaBanLe: 100000, ckDaiLy: 10 }]
    }
    const p = {
      nhom: 'boc',
      thaoTac: 'them',
      thucThi: { maDA: 'DA-1', recordId: '42', ma: 'DEN-01', ten: 'Đèn âm trần 9W', soLuong: 3, tang: 'Tầng 1', nhom: '3.2.6.1' },
    }
    const rOk = await runProposal(p, { maDA: 'DA-1', tab: 'boc' })
    assert.equal(rOk.ok, true)
    assert.equal(rOk.n, 1)
    assert.equal(called(m, 'reloadProducts').length, 1)
    assert.equal(called(m, 'addLine').length, 1)

    m.state.products[0].ten = 'Đèn đã đổi tên'
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'boc' })).stale, true)
  }

  // 6. sp.sua
  {
    const m = reset()
    m.state.products = [{ recordId: '11', ma: 'DEN-01', ten: 'Đèn 1', daDuyet: true, raw: { gia_ban_le: '100000' } }]
    m.handlers.updateDbProductTracked = async () => ({ updated: true, daDuyet: false })
    const p = {
      nhom: 'sp',
      thaoTac: 'sua',
      thucThi: {
        edits: [{ key: '11', ten: 'Đèn 1', fields: [{ truong: 'giaBanLe', lark: 'GIÁ BÁN LẺ', col: 'gia_ban_le', money: true, num: true, truoc: 100000, sau: 120000 }] }],
      },
    }
    const rOk = await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' })
    assert.equal(rOk.ok, true)
    assert.equal(called(m, 'updateDbProductTracked').length, 1)
    assert.equal(called(m, 'spUndoPush_').length, 1)
    // patchProducts callback phải hạ daDuyet về false
    const patchFn = called(m, 'patchProducts')[0][1][1]
    assert.equal(patchFn(m.state.products[0]).daDuyet, false)

    // thiếu quyền edit
    m.canMap = { 'sanpham/edit': false }
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' })).ok, false)

    // spChung bị chặn
    m.canMap = {}
    m.state.products[0].spChung = true
    assert.match((await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' })).error, /kho chung Dezon/)

    // stale khi giá trị hiện tại lệch truoc
    m.state.products[0].spChung = false
    m.state.products[0].raw.gia_ban_le = '200000'
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' })).stale, true)
  }

  // 7. sp.duyet (nhóm biến thể + bỏ qua dòng chưa chọn)
  {
    const m = reset()
    m.state.products = [
      { recordId: '14', ma: 'SKU-X', ten: 'BT 1', nhomBT: 'G1', daDuyet: false },
      { recordId: '15', ma: 'SKU-X', ten: 'BT 2', nhomBT: 'G1', daDuyet: false },
    ]
    const p = {
      nhom: 'sp',
      thaoTac: 'duyet',
      doiTuong: [{ id: 't1' }, { id: 't2' }],
      thucThi: {
        approve: true,
        items: [
          { key: '14', ten: 'BT 1', truoc: { daDuyet: false }, tid: 't1' },
          { key: '15', ten: 'BT 2', truoc: { daDuyet: false }, tid: 't2' },
        ],
      },
    }
    const rPart = await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' }, ['t1'])
    assert.equal(rPart.ok, true)
    assert.deepEqual(called(m, 'setSpDuyet')[0][1][0], ['14'])

    m.state.products[0].daDuyet = true
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'sanpham' }, ['t1'])).stale, true)

    // 7b. sp.duyet: máy chủ giới hạn 5 lỗi -> không đánh dấu giả mục thứ 6 trở đi là thành công
    {
      const mk = n => Array.from({ length: n }, (_, i) => ({
        recordId: String(i + 1), ma: 'SP-' + (i + 1), ten: 'SP ' + (i + 1), daDuyet: false,
      }))
      const mkProp = n => ({
        nhom: 'sp', thaoTac: 'duyet',
        doiTuong: Array.from({ length: n }, (_, i) => ({ id: 't' + (i + 1) })),
        thucThi: {
          approve: true,
          items: Array.from({ length: n }, (_, i) => ({ key: String(i + 1), ten: 'SP ' + (i + 1), truoc: { daDuyet: false }, tid: 't' + (i + 1) })),
        },
      })
      const errs5 = Array.from({ length: 5 }, (_, i) => ({ key: String(i + 1), error: 'lỗi ' + (i + 1) }))

      // 6/6 lỗi (máy chủ trả 5 lỗi đầu)
      const mAll = reset()
      mAll.state.products = mk(6)
      mAll.handlers.setSpDuyet = async () => ({ ok: 0, daDung: 0, errors: errs5 })
      const rAll = await runProposal(mkProp(6), { maDA: 'DA-1', tab: 'sanpham' }, ['t1', 't2', 't3', 't4', 't5', 't6'])
      assert.equal(rAll.ok, false)
      assert.deepEqual(rAll.okTids, [])
      assert.deepEqual(rAll.failedTids, ['t1', 't2', 't3', 't4', 't5', 't6'])
      assert.ok(rAll.rowErrors.t6)
      assert.match(rAll.error, /^6 sản phẩm/)

      // 7 SP: SP 1 thành công, SP 2..7 lỗi (máy chủ chỉ trả 5 lỗi đầu: 2..6), reload cập nhật đúng
      const errs26 = Array.from({ length: 5 }, (_, i) => ({ key: String(i + 2), error: 'lỗi ' + (i + 2) }))
      const mMix = reset()
      mMix.state.products = mk(7)
      mMix.handlers.setSpDuyet = async () => ({ ok: 1, daDung: 0, errors: errs26 })
      mMix.handlers.reloadProducts = async () => { mMix.state.products[0].daDuyet = true }
      const rMix = await runProposal(mkProp(7), { maDA: 'DA-1', tab: 'sanpham' }, ['t1', 't2', 't3', 't4', 't5', 't6', 't7'])
      assert.equal(rMix.ok, false)
      assert.deepEqual(rMix.okTids, ['t1'])
      assert.deepEqual(rMix.failedTids, ['t2', 't3', 't4', 't5', 't6', 't7'])

      // 7 SP: cùng response nhưng reload không xác nhận -> fail-closed
      const mUnk = reset()
      mUnk.state.products = mk(7)
      mUnk.handlers.setSpDuyet = async () => ({ ok: 1, daDung: 0, errors: errs26 })
      mUnk.handlers.reloadProducts = async () => {}
      const rUnk = await runProposal(mkProp(7), { maDA: 'DA-1', tab: 'sanpham' }, ['t1', 't2', 't3', 't4', 't5', 't6', 't7'])
      assert.equal(rUnk.ok, false)
      assert.deepEqual(rUnk.okTids, [])
      assert.deepEqual(rUnk.failedTids, ['t1', 't2', 't3', 't4', 't5', 't6', 't7'])

      // 2 SP: 1 thành công, 1 lỗi (danh sách lỗi đầy đủ)
      const m2 = reset()
      m2.state.products = mk(2)
      m2.handlers.setSpDuyet = async () => ({ ok: 1, daDung: 0, errors: [{ key: '2', error: 'err' }] })
      const r2 = await runProposal(mkProp(2), { maDA: 'DA-1', tab: 'sanpham' }, ['t1', 't2'])
      assert.equal(r2.ok, false)
      assert.deepEqual(r2.okTids, ['t1'])
      assert.deepEqual(r2.failedTids, ['t2'])
    }
  }

  // 8. sp.xoa (mode xoa & yeuCau)
  {
    const m = reset()
    m.state.products = [{ recordId: '11', ma: 'DEN-01', ten: 'Đèn 1' }]
    const rDel = await runProposal({ nhom: 'sp', thaoTac: 'xoa', thucThi: { mode: 'xoa', items: [{ key: '11', ma: 'DEN-01', ten: 'Đèn 1' }] } }, { maDA: 'DA-1' })
    assert.equal(rDel.ok, true)
    assert.equal(called(m, 'deleteDbProduct').length, 1)
    assert.equal(called(m, 'reloadProducts').length, 1)

    const m2 = reset()
    m2.state.products = [{ recordId: '11', ma: 'DEN-01', ten: 'Đèn 1' }]
    const rReq = await runProposal({ nhom: 'sp', thaoTac: 'xoa', thucThi: { mode: 'yeuCau', lyDo: 'ngưng bán', items: [{ key: '11', ma: 'DEN-01', ten: 'Đèn 1' }] } }, { maDA: 'DA-1' })
    assert.equal(rReq.ok, true)
    assert.equal(called(m2, 'requestDeleteProducts').length, 1)
    assert.equal(called(m2, 'refreshNotifCount').length, 1)

    m2.state.products[0].spChung = true
    assert.match((await runProposal({ nhom: 'sp', thaoTac: 'xoa', thucThi: { mode: 'xoa', items: [{ key: '11', ma: 'DEN-01', ten: 'Đèn 1' }] } }, { maDA: 'DA-1' })).error, /kho chung Dezon/)

    m2.state.products[0].spChung = false
    m2.canMap = { 'sanpham/delete': false }
    assert.equal((await runProposal({ nhom: 'sp', thaoTac: 'xoa', thucThi: { mode: 'xoa', items: [{ key: '11', ma: 'DEN-01', ten: 'Đèn 1' }] } }, { maDA: 'DA-1' })).ok, false)
  }

  // 9. da.sua
  {
    const m = reset()
    m.handlers.requestProjectEdit = async () => ({ applied: true })
    const p = { nhom: 'da', thaoTac: 'sua', thucThi: { maDA: 'DA-1', fields: { trangThai: 'Hoàn thành' }, truoc: { trangThai: 'Đang thực hiện' } } }
    const rApp = await runProposal(p, { maDA: 'DA-1', tab: 'duan' })
    assert.equal(rApp.ok, true)
    assert.equal(rApp.meta.applied, true)
    assert.equal(called(m, 'reloadProjects').length, 1)

    m.handlers.requestProjectEdit = async () => ({ pending: true })
    const rPen = await runProposal(p, { maDA: 'DA-1', tab: 'duan' })
    assert.equal(rPen.ok, true)
    assert.equal(rPen.meta.pending, true)

    m.state.projects[0].trangThai = 'Hoàn thành'
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'duan' })).stale, true)

    m.state.projects.push({ maDA: 'DA-2', ten: 'Biệt thự Q2', trangThai: 'Đang thực hiện' })
    const rDup = await runProposal({ nhom: 'da', thaoTac: 'sua', thucThi: { maDA: 'DA-1', fields: { ten: 'biệt thự q2' }, truoc: { ten: 'Nhà phố Q7' } } }, { maDA: 'DA-1', tab: 'duan' })
    assert.equal(rDup.ok, false)
    assert.match(rDup.error, /Đã có dự án tên/)

    m.canMap = { 'duan/edit': false, 'dsduan/edit': false }
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'duan' })).ok, false)
  }

  // 10. mh.sua & mh.doiTrangThai
  {
    const m = reset()
    m.state.lines = [{ lineId: 'L1', ten: 'Đèn 1', giamGiaNcc: 0, extra: { dxGiam: 5 } }]
    const p = {
      nhom: 'mh',
      thaoTac: 'sua',
      thucThi: { maDA: 'DA-1', edits: [{ lineId: 'L1', truoc: { dxGiam: 5, giamGiaNcc: 0 }, set: { dxGiam: 0, giamGiaNcc: 3 } }] },
    }
    // sai tab
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'boc' })).ok, false)
    // đúng tab: dxGiam về 0 phải xoá khoá khỏi extra
    const rOk = await runProposal(p, { maDA: 'DA-1', tab: 'muahang' })
    assert.equal(rOk.ok, true)
    const sent = called(m, 'updateLine')[0][1][1]
    assert.equal(sent.giamGiaNcc, 3)
    assert.equal('dxGiam' in sent.extra, false)

    // dòng _an không sửa %
    m.state.lines[0]._an = ['donGiaVon']
    assert.match((await runProposal(p, { maDA: 'DA-1', tab: 'muahang' })).error, /ẩn giá/)

    // stale
    delete m.state.lines[0]._an
    m.state.lines[0].giamGiaNcc = 10
    assert.equal((await runProposal(p, { maDA: 'DA-1', tab: 'muahang' })).stale, true)

    // mh.doiTrangThai
    const m2 = reset()
    m2.handlers.getPurchaseOrders = async () => [{ maDon: 'PO-2', trangThai: 'Đã duyệt' }]
    const pSt = { nhom: 'mh', thaoTac: 'doiTrangThai', thucThi: { maDA: 'DA-1', orders: [{ maDon: 'PO-2', truoc: 'Đã duyệt', sau: 'Đã đặt hàng' }] } }
    assert.equal((await runProposal(pSt, { maDA: 'DA-1', tab: 'muahang' })).ok, true)
    assert.equal(m2.state.poSeq, 1)

    const pBad = { nhom: 'mh', thaoTac: 'doiTrangThai', thucThi: { maDA: 'DA-1', orders: [{ maDon: 'PO-2', truoc: 'Chờ duyệt', sau: 'Đã đặt hàng' }] } }
    assert.equal((await runProposal(pBad, { maDA: 'DA-1', tab: 'muahang' })).ok, false)

    m2.handlers.getPurchaseOrders = async () => [{ maDon: 'PO-2', trangThai: 'Đã đặt hàng' }]
    assert.equal((await runProposal(pSt, { maDA: 'DA-1', tab: 'muahang' })).stale, true)
  }

  // 11. realQsGuard: addLine / updateLine chặn hạng mục bị ẩn theo CatRules
  {
    const m = reset()
    m.hasCats = true
    m.lineVisibleFn = () => false
    m.state.lines = [{ lineId: 'L1', nhom: '3.2.6.1', ten: 'Đèn 1', soLuong: 1 }]
    assert.equal(await realQsGuard.addLine({ nhom: '3.2.6.1', ten: 'Đèn 2' }, 1), null)
    assert.equal(await realQsGuard.updateLine('L1', { soLuong: 2 }), null)
    assert.equal(called(m, 'store.addLine').length, 0)
    assert.equal(called(m, 'store.updateLine').length, 0)
  }
}

// ───────────── Nhóm test tái hiện bug Frontend (--repro) ─────────────

async function runReproTests() {
  const checks = [
    ['BUG-ADD-01', 'boc.them báo lỗi khi cộng dồn dòng trùng bị server từ chối', async () => {
      const m = reset()
      m.state.products = [{ recordId: '42', ma: 'DEN-01', ten: 'Đèn âm trần 9W', muc: 'Thiết bị đèn', moTa: '', hinhAnh: '', daDuyet: true, giaBanLe: 100000, ckDaiLy: 0 }]
      m.state.lines = [{ lineId: 'L1', maSP: 'DEN-01', ten: 'Đèn âm trần 9W', nhom: '3.2.6.1', tang: 'Tầng 1', moTa: '', hinhAnh: '', khuVuc: '', soLuong: 2, extra: { spId: '42' } }]
      m.handlers.updateLine = async () => { emitToast('Xung đột 409'); return null }
      const r = await runProposal({
        nhom: 'boc', thaoTac: 'them', thucThi: { maDA: 'DA-1', recordId: '42', ma: 'DEN-01', ten: 'Đèn âm trần 9W', soLuong: 3, tang: 'Tầng 1', nhom: '3.2.6.1' },
      }, { maDA: 'DA-1', tab: 'boc' })
      assert.equal(r.ok, false, `BUG-ADD-01: updateLine trả null nhưng boc.them vẫn báo ok=true: ${JSON.stringify(r)}`)
    }],

    ['BUG-DEL-02', 'sp.xoa tự reloadProducts khi sản phẩm chưa có trong cache', async () => {
      const m = reset()
      m.state.products = []
      m.handlers.reloadProducts = async () => { m.state.products = [{ recordId: '77', ma: 'SP-NEW', ten: 'SP mới tạo' }] }
      const r = await runProposal({ nhom: 'sp', thaoTac: 'xoa', thucThi: { mode: 'xoa', items: [{ key: '77', ma: 'SP-NEW', ten: 'SP mới tạo' }] } }, { maDA: 'DA-1', tab: 'sanpham' })
      assert.equal(r.ok, true, `BUG-DEL-02: sp.xoa lỗi giả khi thiếu cache: ${JSON.stringify(r)}`)
      assert.ok(called(m, 'reloadProducts').length >= 1, 'BUG-DEL-02: chưa gọi reloadProducts')
    }],

    ['BUG-EDIT-05', 'sp.sua và sp.duyet tự reloadProducts khi sản phẩm chưa có trong cache', async () => {
      const m = reset()
      m.state.products = []
      m.handlers.reloadProducts = async () => { m.state.products = [{ recordId: '77', ma: 'SP-NEW', ten: 'SP mới', daDuyet: false, raw: { ghi_chu: 'cũ' } }] }
      const rSua = await runProposal({
        nhom: 'sp', thaoTac: 'sua', thucThi: { edits: [{ key: '77', ten: 'SP mới', fields: [{ truong: 'ghiChu', lark: 'GHI CHÚ', col: 'ghi_chu', truoc: 'cũ', sau: 'mới' }] }] },
      }, { maDA: 'DA-1', tab: 'sanpham' })
      const rDuyet = await runProposal({
        nhom: 'sp', thaoTac: 'duyet', thucThi: { approve: true, items: [{ key: '77', ten: 'SP mới', truoc: { daDuyet: false } }] },
      }, { maDA: 'DA-1', tab: 'sanpham' })
      assert.equal(rSua.ok, true, `BUG-EDIT-05: sp.sua lỗi giả khi thiếu cache: ${JSON.stringify(rSua)}`)
      assert.equal(rDuyet.ok, true, `BUG-EDIT-05: sp.duyet lỗi giả khi thiếu cache: ${JSON.stringify(rDuyet)}`)
    }],

    ['BUG-DEL-03', 'boc.xoa phát hiện stale khi donGiaBan hoặc tang đã đổi', async () => {
      const m = reset()
      m.state.lines = [{ lineId: 'L1', ten: 'Đèn 1', soLuong: 2, donGiaBan: 500000, tang: 'Tầng 2' }]
      const r = await runProposal({
        nhom: 'boc', thaoTac: 'xoa', thucThi: { maDA: 'DA-1', lines: [{ lineId: 'L1', ten: 'Đèn 1', soLuong: 2, donGiaBan: 100000, tang: 'Tầng 1' }] },
      }, { maDA: 'DA-1', tab: 'boc' })
      assert.equal(r.stale, true, `BUG-DEL-03: boc.xoa không phát hiện đổi donGiaBan/tang: ${JSON.stringify(r)}`)
    }],

    ['BUG-EDIT-02', 'mh.sua chặn dòng đang _pending (chưa lưu xong)', async () => {
      const m = reset()
      m.state.lines = [{ lineId: 'L1', ten: 'Đèn 1', giamGiaNcc: 0, extra: {}, _pending: true }]
      const r = await runProposal({
        nhom: 'mh', thaoTac: 'sua', thucThi: { maDA: 'DA-1', edits: [{ lineId: 'L1', truoc: { giamGiaNcc: 0 }, set: { giamGiaNcc: 5 } }] },
      }, { maDA: 'DA-1', tab: 'muahang' })
      assert.equal(r.stale, true, `BUG-EDIT-02: mh.sua không chặn dòng _pending: ${JSON.stringify(r)}`)
      assert.equal(called(m, 'updateLine').length, 0, 'BUG-EDIT-02: vẫn gọi updateLine trên dòng _pending')
    }],

    ['BUG-GEN-02', 'sp.sua lỗi một phần trả về chi tiết mục thành công / thất bại', async () => {
      const m = reset()
      m.state.products = [
        { recordId: '1', ma: 'SP-1', ten: 'SP 1', raw: { ghi_chu: 'a' } },
        { recordId: '2', ma: 'SP-2', ten: 'SP 2', raw: { ghi_chu: 'a' } },
      ]
      let i = 0
      m.handlers.updateDbProductTracked = async () => {
        i++
        if (i === 2) throw new Error('403 forbidden')
        return { updated: true, daDuyet: false }
      }
      const r = await runProposal({
        nhom: 'sp',
        thaoTac: 'sua',
        doiTuong: [{ id: 't1' }, { id: 't2' }],
        thucThi: {
          edits: [
            { key: '1', ten: 'SP 1', tid: 't1', fields: [{ truong: 'ghiChu', lark: 'GHI CHÚ', col: 'ghi_chu', truoc: 'a', sau: 'b' }] },
            { key: '2', ten: 'SP 2', tid: 't2', fields: [{ truong: 'ghiChu', lark: 'GHI CHÚ', col: 'ghi_chu', truoc: 'a', sau: 'b' }] },
          ],
        },
      }, { maDA: 'DA-1', tab: 'sanpham' })
      assert.equal(r.n, 1)
      assert.ok(Array.isArray(r.okTids) || Array.isArray(r.failedTids), `BUG-GEN-02: partial failure thiếu okTids/failedTids nên Dezbot.jsx gán loi cho cả mục đã ghi: ${JSON.stringify(r)}`)
    }],

    ['BUG-GEN-03', 'Dezbot.jsx không huỷ nhầm thẻ danh mục sản phẩm khi đổi dự án', async () => {
      const src = readFileSync(resolve(__dirname, '../src/pages/QS/components/Dezbot.jsx'), 'utf8')
      const isProjDecl = src.match(/const isProjProp\s*=.*/)?.[0] || ''
      const expireLine = src.match(/function expireAll[\s\S]*?\n  \}/)?.[0] || ''
      const guardsInline = /nhom\s*(!==|===)\s*['"]sp['"]/.test(expireLine)
      const guardsHelper = /isProjProp\(p\)/.test(expireLine) && /nhom\s*!==\s*['"]sp['"]/.test(isProjDecl)
      assert.ok(guardsInline || guardsHelper, `BUG-GEN-03: expireAll không loại trừ thẻ danh mục sản phẩm (nhom === 'sp') khi đổi dự án:\n${isProjDecl}\n${expireLine}`)
    }],

    ['BUG-DEL-04', 'qsGuard.deleteLines chặn xoá dòng thuộc hạng mục bị ẩn (CatRules)', async () => {
      const m = reset()
      m.hasCats = true
      m.lineVisibleFn = () => false
      m.state.lines = [{ lineId: 'L1', nhom: '3.2.6.1', ten: 'Đèn 1', soLuong: 1 }]
      const n = await realQsGuard.deleteLines(['L1'], { confirm: false })
      assert.equal(n, 0, `BUG-DEL-04: qsGuard.deleteLines vẫn xoá ${n} dòng thuộc hạng mục bị ẩn`)
      assert.equal(called(m, 'store.deleteLines').length, 0, 'BUG-DEL-04: vẫn gọi store.deleteLines dù hạng mục bị ẩn')
    }],

    ['BUG-ADD-03', 'boc.them giữ đúng hạng mục nodeOfMuc khi thucThi không có nhom', async () => {
      const m = reset()
      m.state.node = '3.2.6.1'
      m.state.products = [{ recordId: '50', ma: 'TB-01', ten: 'Tủ điện', muc: 'Thiết bị điện', daDuyet: true, giaBanLe: 100000, ckDaiLy: 0 }]
      const r = await runProposal({
        nhom: 'boc',
        thaoTac: 'them',
        thucThi: { maDA: 'DA-1', recordId: '50', ma: 'TB-01', ten: 'Tủ điện', soLuong: 1, tang: '' },
      }, { maDA: 'DA-1', tab: 'boc' })
      assert.equal(r.ok, true)
      const gotNhom = called(m, 'addLine')[0][1][0].nhom
      assert.equal(gotNhom, '3.2.6', `BUG-ADD-03: hạng mục ghi xuống DB (${gotNhom}) lệch với nodeOfMuc ("3.2.6")`)
    }],
  ]

  let failed = 0
  for (const [id, desc, fn] of checks) {
    try {
      await fn()
      console.log(`[PASS] ${id}: ${desc}`)
    } catch (e) {
      failed++
      console.log(`[FAIL] ${id}: ${desc}\n       -> ${e.message}`)
    }
  }
  console.log(`\ncheck-dezbot-crud --repro: ${checks.length - failed}/${checks.length} PASS, ${failed} bug còn tái hiện`)
  if (failed > 0) process.exit(1)
}

await runRegressionTests()
if (REPRO) {
  console.log('check-dezbot-crud (regression): OK\n')
  await runReproTests()
} else {
  console.log('check-dezbot-crud: OK')
}
