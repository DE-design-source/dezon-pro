import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'

// spModel.js import './spItems' (không đuôi .js, có phụ thuộc React store): giả lập chỉ cho môi trường Node test.
const STUB_ITEMS = 'data:text/javascript,export const spHideCol = () => false; export const spRowHid = () => false;'
registerHooks({
  resolve(specifier, context, nextResolve) {
    if (specifier === './spItems' && context.parentURL && context.parentURL.includes('/products/list/')) {
      return { url: STUB_ITEMS, shortCircuit: true }
    }
    return nextResolve(specifier, context)
  },
})

const { spLocatePlan_ } = await import('../src/pages/QS/components/products/list/spOpen.js')
const { SP_FLT_EMPTY } = await import('../src/pages/QS/components/products/list/spModel.js')
const { extractProposalTargets, previewProposalTargets, targetForRow } = await import('../src/pages/QS/components/dezbot/proposalTargets.js')

function mkProd(id, ma, ten, muc, extra = {}) {
  return {
    recordId: String(id),
    ma,
    ten,
    muc,
    hangMuc: extra.hangMuc || 'Đèn downlight',
    thuongHieu: extra.thuongHieu || 'Philips',
    ncc: extra.ncc || 'NCC A',
    daDuyet: extra.daDuyet !== undefined ? extra.daDuyet : true,
    yeuThich: !!extra.yeuThich,
    nhomBT: extra.nhomBT || '',
    donGiaBan: extra.donGiaBan || 100000,
    raw: extra.raw || {},
  }
}

const list = [
  mkProd(1, 'SP-01', 'Đèn 1', 'Thiết bị đèn'),
  mkProd(2, 'SP-02', 'Đèn 2', 'Thiết bị đèn'),
  mkProd(3, 'SP-03', 'Đèn 3', 'Thiết bị đèn'),
  mkProd(4, 'SP-04', 'Đèn 4', 'Thiết bị đèn'),
  mkProd(5, 'SP-05', 'Đèn 5', 'Thiết bị đèn'),
  mkProd(6, 'SP-06', 'Đèn 6 biến thể A', 'Thiết bị đèn', { nhomBT: 'GRP-1' }),
  mkProd(7, 'SP-07', 'Đèn 7 biến thể B', 'Thiết bị đèn', { nhomBT: 'GRP-1' }),
  mkProd(8, 'VS-01', 'Bồn cầu 1 khối', 'Thiết bị vệ sinh', { hangMuc: 'Bồn cầu', thuongHieu: 'TOTO', daDuyet: false }),
]

// 1. SP ở trang 3 (per = 2), không lọc q thành 1 dòng
{
  const plan = spLocatePlan_(list, list[4], { node: '', q: 'cũ', view: 'all', f: SP_FLT_EMPTY(), sort: { k: '', dir: 'asc' }, per: 2, btOpen: {} })
  assert.equal(plan.key, '5')
  assert.equal(plan.q, '')
  assert.equal(plan.page, 3)
  assert.equal(plan.node, '')
  assert.equal(plan.nodeChanged, false)
}

// 2. SP là biến thể con trong nhóm gộp -> bật btOpen và tính đúng trang của nhóm cha
{
  const plan = spLocatePlan_(list, list[6], { node: '3.2.6.1', q: '', view: 'all', f: SP_FLT_EMPTY(), sort: { k: '', dir: 'asc' }, per: 2, btOpen: {} }, { gopBT: true })
  assert.equal(plan.key, '7')
  assert.equal(plan.page, 3) // 5 SP đơn + 1 nhóm biến thể = 6 nhóm -> nhóm thứ 6 ở trang 3
  assert.equal(Object.values(plan.btOpen).some(v => v === 1), true)
}

// 3. Đang ở hạng mục khác (3.2.5) hoặc Phần thô (3.1) -> chuyển sang hạng mục của SP
{
  const pOther = spLocatePlan_(list, list[0], { node: '3.2.5', q: '', view: 'all', f: SP_FLT_EMPTY(), sort: { k: '', dir: 'asc' }, per: 50, btOpen: {} })
  assert.equal(pOther.node, '3.2.6.1')
  assert.equal(pOther.nodeChanged, true)

  const pPt = spLocatePlan_(list, list[7], { node: '3.1', q: '', view: 'all', f: SP_FLT_EMPTY(), sort: { k: '', dir: 'asc' }, per: 50, btOpen: {} })
  assert.equal(pPt.node, '3.2.5')
  assert.equal(pPt.nodeChanged, true)
}

// 4. Đang có lọc cột và view 'chua' làm ẩn SP đã duyệt -> tự reset bộ lọc / về 'all'
{
  const dirty = { ...SP_FLT_EMPTY(), brand: 'TOTO' }
  const plan = spLocatePlan_(list, list[1], { node: '', q: '', view: 'chua', f: dirty, sort: { k: '', dir: 'asc' }, per: 50, btOpen: {} })
  assert.equal(plan.view, 'all')
  assert.equal(plan.f.brand, undefined)
  assert.equal(plan.page, 1)
}

// 5. SP không tồn tại trong danh sách -> trả null
{
  const ghost = mkProd(999, 'NOPE', 'Không có', 'Thiết bị đèn')
  const plan = spLocatePlan_(list, ghost, { node: '', q: '', view: 'all', f: SP_FLT_EMPTY(), sort: { k: '', dir: 'asc' }, per: 50, btOpen: {} })
  assert.equal(plan, null)
}

// 6. extractProposalTargets: sp.sua (full + split tids)
{
  const p = {
    nhom: 'sp',
    thaoTac: 'sua',
    doiTuong: [
      { id: 't1', ma: 'SP-01', ten: 'Đèn 1', chiTiet: 'Trắng' },
      { id: 't2', ma: 'SP-02', ten: 'Đèn 2', chiTiet: 'Vàng' },
    ],
    thayDoi: [
      { tid: 't1', ma: 'SP-01', nhan: 'Giá bán', truoc: 120000, sau: 150000 },
      { tid: 't2', ma: 'SP-02', nhan: 'Giá bán', truoc: 200000, sau: 220000 },
    ],
    thucThi: {
      edits: [
        { key: '1', ten: 'Đèn 1', tid: 't1', fields: [] },
        { key: '2', ten: 'Đèn 2', tid: 't2', fields: [] },
      ],
    },
  }
  const all = extractProposalTargets(p, null, { ok: true, n: 2 })
  assert.equal(all.length, 2)
  assert.equal(all[0].navKey, 'sp:1')
  assert.equal(all[0].tabLabel, 'Sản phẩm')
  assert.ok(all[0].sub.includes('120.000 → 150.000'))
  const split = extractProposalTargets(p, ['t2'], { ok: true, n: 1 })
  assert.equal(split.length, 1)
  assert.equal(split[0].navKey, 'sp:2')
}

// 7. sp.duyet (approve + unapprove + split)
{
  const p = {
    nhom: 'sp',
    thaoTac: 'duyet',
    doiTuong: [
      { id: 't1', ma: 'SP-01', ten: 'Đèn 1' },
      { id: 't2', ma: 'SP-02', ten: 'Đèn 2' },
    ],
    thucThi: {
      approve: false,
      items: [
        { key: '1', ten: 'Đèn 1', tid: 't1' },
        { key: '2', ten: 'Đèn 2', tid: 't2' },
      ],
    },
  }
  const res = extractProposalTargets(p, ['t1'], { ok: true, n: 1 })
  assert.equal(res.length, 1)
  assert.equal(res[0].kind, 'sp')
  assert.ok(res[0].sub.startsWith('Bỏ duyệt'))
}

// 8. sp.xoa (yeuCau navigable, hard delete empty)
{
  const base = {
    nhom: 'sp',
    thaoTac: 'xoa',
    doiTuong: [{ id: 't1', ma: 'SP-01', ten: 'Đèn 1' }],
    thucThi: { mode: 'yeuCau', items: [{ key: '1', ma: 'SP-01', ten: 'Đèn 1', tid: 't1' }] },
  }
  const yc = extractProposalTargets(base, null, { ok: true, n: 1 })
  assert.equal(yc.length, 1)
  assert.equal(yc[0].navKey, 'sp:1')
  assert.ok(yc[0].sub.includes('Yêu cầu xoá'))

  const hard = extractProposalTargets({ ...base, thucThi: { ...base.thucThi, mode: 'xoa' } }, null, { ok: true, n: 1 })
  assert.equal(hard.length, 0)
}

// 9. boc.sua (enrich nhom/tang from snap.lines + split) & boc.xoa empty
{
  const p = {
    nhom: 'boc',
    thaoTac: 'sua',
    doiTuong: [
      { id: 't1', ma: 'SP-01', ten: 'Đèn 1' },
      { id: 't2', ma: 'SP-02', ten: 'Đèn 2' },
    ],
    thayDoi: [{ tid: 't1', nhan: 'Số lượng', truoc: 2, sau: 5 }],
    thucThi: {
      maDA: 'DA-01',
      edits: [
        { lineId: 'L1', tid: 't1', fields: { soLuong: 5 } },
        { lineId: 'L2', tid: 't2', fields: { soLuong: 3 } },
      ],
    },
  }
  const snap = { lines: [{ lineId: 'L1', nhom: '3.2.6.1', tang: 'Tầng 1', maSP: 'SP-01', ten: 'Đèn 1' }] }
  const res = extractProposalTargets(p, ['t1'], { ok: true, n: 1 }, snap)
  assert.equal(res.length, 1)
  assert.equal(res[0].kind, 'boc')
  assert.equal(res[0].nhom, '3.2.6.1')
  assert.equal(res[0].tang, 'Tầng 1')
  assert.equal(res[0].navKey, 'boc:DA-01:L1')

  const del = extractProposalTargets({ nhom: 'boc', thaoTac: 'xoa', thucThi: { maDA: 'DA-01', lines: [{ lineId: 'L1' }] } })
  assert.equal(del.length, 0)
}

// 10. boc.them (meta.lineId -> boc target, fallback -> sp target)
{
  const p = {
    nhom: 'boc',
    thaoTac: 'them',
    doiTuong: [{ id: 't1', ma: 'SP-01', ten: 'Đèn 1' }],
    thucThi: { maDA: 'DA-01', recordId: '1', ma: 'SP-01', ten: 'Đèn 1', soLuong: 4, tang: 'Tầng 2', nhom: '3.2.6.1' },
  }
  const withLine = extractProposalTargets(p, null, { ok: true, n: 1, meta: { lineId: 'L99', nhom: '3.2.6.1', tang: 'Tầng 2', merged: true } })
  assert.equal(withLine.length, 1)
  assert.equal(withLine[0].kind, 'boc')
  assert.equal(withLine[0].lineId, 'L99')
  assert.ok(withLine[0].sub.includes('Đã gộp dòng'))

  const fallback = extractProposalTargets(p, null, { ok: true, n: 1 })
  assert.equal(fallback.length, 1)
  assert.equal(fallback[0].kind, 'sp')
  assert.equal(fallback[0].key, '1')
}

// 11. da.sua (applied vs pending, preserves fields)
{
  const p = {
    nhom: 'da',
    thaoTac: 'sua',
    doiTuong: [{ id: 't1', ma: 'DA-01', ten: 'Biệt thự A' }],
    thayDoi: [{ nhan: 'Trạng thái', truoc: 'Bản nháp', sau: 'Hoàn thành' }],
    thucThi: { maDA: 'DA-01', fields: { trangThai: 'Hoàn thành', tienDo: 100 } },
  }
  const applied = extractProposalTargets(p, null, { ok: true, n: 2, meta: { applied: true, pending: false } })
  assert.equal(applied.length, 1)
  assert.equal(applied[0].kind, 'da')
  assert.equal(applied[0].pending, false)
  assert.deepEqual(applied[0].fields, ['trangThai', 'tienDo'])

  const pending = extractProposalTargets(p, null, { ok: true, n: 2, meta: { applied: false, pending: true } })
  assert.equal(pending[0].pending, true)
  assert.ok(pending[0].sub.includes('Chờ duyệt'))
}

// 12. mh.sua & mh.doiTrangThai + targetForRow
{
  const mhSua = {
    nhom: 'mh',
    thaoTac: 'sua',
    doiTuong: [
      { id: 't1', ma: 'SP-01', ten: 'Đèn 1' },
      { id: 't2', ma: 'SP-02', ten: 'Đèn 2' },
    ],
    thayDoi: [{ tid: 't1', nhan: 'Tiến độ', truoc: '', sau: 'Đã đặt' }],
    thucThi: {
      maDA: 'DA-01',
      edits: [
        { lineId: 'L1', tid: 't1', set: { tienDo: 'Đã đặt' } },
        { lineId: 'L2', tid: 't2', set: { tienDo: 'Đã đặt' } },
      ],
    },
  }
  const lineTargets = extractProposalTargets(mhSua, null, { ok: true, n: 2 }, { lines: [{ lineId: 'L1', maSP: 'SP-01', ten: 'Đèn 1', nhom: '3.2.6.1' }] })
  assert.equal(lineTargets.length, 2)
  assert.equal(lineTargets[0].kind, 'mh-line')
  assert.equal(targetForRow(lineTargets, 't1', '').lineId, 'L1')
  assert.equal(targetForRow(lineTargets, '', 'SP-02').lineId, 'L2')
  assert.equal(targetForRow(lineTargets, '', ''), null)
  assert.equal(targetForRow([lineTargets[0]], '', '').lineId, 'L1')

  const mhOrder = {
    nhom: 'mh',
    thaoTac: 'doiTrangThai',
    doiTuong: [{ id: 'o1', ma: 'PO-001', ten: 'PO-001' }],
    thucThi: { maDA: 'DA-01', orders: [{ maDon: 'PO-001', truoc: 'Đã duyệt', sau: 'Đã đặt hàng', tid: 'o1' }] },
  }
  const orderTargets = extractProposalTargets(mhOrder, null, { ok: true, n: 1 })
  assert.equal(orderTargets.length, 1)
  assert.equal(orderTargets[0].kind, 'mh-order')
  assert.equal(orderTargets[0].sub, 'Đã duyệt → Đã đặt hàng')
}

// 13. previewProposalTargets: chỉ cho nhóm sp (sua, duyet, xoa kể cả hard delete trước khi xác nhận)
{
  const spSua = {
    nhom: 'sp',
    thaoTac: 'sua',
    doiTuong: [
      { id: 't1', ma: 'SP-01', ten: 'Đèn 1' },
      { id: 't2', ma: 'SP-02', ten: 'Đèn 2' },
    ],
    thucThi: {
      edits: [
        { key: '1', ten: 'Đèn 1', tid: 't1', fields: [] },
        { key: '2', ten: 'Đèn 2', tid: 't2', fields: [] },
      ],
    },
  }
  const pvSua = previewProposalTargets(spSua)
  assert.equal(pvSua.length, 2)
  assert.equal(pvSua[0].navKey, 'sp:1')
  assert.equal(pvSua[0].tid, 't1')
  assert.equal(pvSua[1].kind, 'sp')

  const spDuyet = {
    nhom: 'sp',
    thaoTac: 'duyet',
    doiTuong: [{ id: 't1', ma: 'SP-01', ten: 'Đèn 1' }],
    thucThi: { approve: true, items: [{ key: '1', ten: 'Đèn 1', tid: 't1' }] },
  }
  const pvDuyet = previewProposalTargets(spDuyet)
  assert.equal(pvDuyet.length, 1)
  assert.equal(pvDuyet[0].navKey, 'sp:1')

  const spXoaHard = {
    nhom: 'sp',
    thaoTac: 'xoa',
    doiTuong: [{ id: 't1', ma: 'SP-01', ten: 'Đèn 1' }],
    thucThi: { mode: 'xoa', items: [{ key: '1', ma: 'SP-01', ten: 'Đèn 1', tid: 't1' }] },
  }
  const pvXoaHard = previewProposalTargets(spXoaHard)
  assert.equal(pvXoaHard.length, 1)
  assert.equal(pvXoaHard[0].navKey, 'sp:1')
  assert.equal(pvXoaHard[0].kind, 'sp')

  const spXoaYC = { ...spXoaHard, thucThi: { ...spXoaHard.thucThi, mode: 'yeuCau' } }
  assert.equal(previewProposalTargets(spXoaYC).length, 1)

  assert.deepEqual(previewProposalTargets({ nhom: 'boc', thaoTac: 'sua', thucThi: { edits: [{ lineId: 'L1' }] } }), [])
  assert.deepEqual(previewProposalTargets({ nhom: 'da', thaoTac: 'sua', thucThi: { maDA: 'DA-01' } }), [])
}

console.log('check-dezbot-locate: OK')
