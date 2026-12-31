// Kiểm fixture hợp đồng lát 3 (IT/Purchasing/QS) + hàm thuần liên quan; chạy: node frontend/scripts/check-workbench-slice3.mjs
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  APPROVAL_KIND_LABELS, SALES_QUICK_WRITE_ENABLED, SOURCE_KEYS, TASK_SOURCE_LABELS, WIDGETS,
  approvalKindLabel, groupSources, safeInternalPath, sanitizeDestination, sourceStateOf,
} from '../src/pages/BanLamViec/model.js'

const here = dirname(fileURLToPath(import.meta.url))
const { overview } = JSON.parse(readFileSync(join(here, 'fixtures/workbench-slice3.json'), 'utf8'))
for (const key of SOURCE_KEYS) assert.ok(overview.sources[key], 'thiếu nguồn ' + key)
assert.equal(sourceStateOf(overview, 'it').coverage, 'complete')
assert.equal(sourceStateOf(overview, 'purchasing').coverage, 'truncated')
assert.equal(sourceStateOf(overview, 'qs').coverage, 'unknown')
assert.deepEqual(sourceStateOf({ sources: { it: { state: 'forbidden' } } }, 'it'), { state: 'forbidden' })
assert.equal(sourceStateOf({ sources: { purchasing: { state: 'error' } } }, 'purchasing').code, 'PROVIDER_UNAVAILABLE')
assert.ok(WIDGETS.tasks.sources.includes('it'))
assert.ok(WIDGETS.approvals.sources.includes('purchasing') && WIDGETS.approvals.sources.includes('qs'))
assert.equal(TASK_SOURCE_LABELS.it, 'IT')
assert.equal(approvalKindLabel('purchaseOrder'), APPROVAL_KIND_LABELS.purchaseOrder)
assert.equal(approvalKindLabel('purchaseProposal'), APPROVAL_KIND_LABELS.purchaseProposal)
assert.equal(approvalKindLabel('projectEdit'), APPROVAL_KIND_LABELS.projectEdit)
assert.equal(SALES_QUICK_WRITE_ENABLED, false)

const tg = groupSources(overview, WIDGETS.tasks.sources)
assert.deepEqual(tg.okKeys, ['it'])
assert.deepEqual(tg.forbiddenKeys, ['sales', 'delivery', 'marketing'])
assert.equal(tg.allowed, true)
const ag = groupSources(overview, WIDGETS.approvals.sources)
assert.deepEqual(ag.okKeys, ['purchasing', 'qs'])
assert.equal(ag.emptySafe, false) // purchasing truncated, qs unknown

for (const t of overview.tasks) {
  assert.equal(t.source, 'it')
  assert.ok(['created', 'assigned'].includes(t.relation))
  assert.equal(t.destination.kind, 'record')
  assert.equal(t.destination.path, '/it?ticket=' + t.sourceId)
  assert.equal(safeInternalPath(t.destination.path), t.destination.path)
  assert.equal(t.canComplete, false)
}
for (const a of overview.approvals) {
  const d = sanitizeDestination(a.destination)
  assert.ok(d && d.kind === 'record')
  assert.equal(safeInternalPath(d.path), d.path)
  assert.ok(APPROVAL_KIND_LABELS[a.kind], 'thiếu nhãn kind ' + a.kind)
  assert.equal('price' in a || 'total' in a || 'items' in a, false, 'không mang giá/chứng từ vào Workbench')
}
assert.equal(overview.approvals.find(x => x.kind === 'projectEdit').destination.path, '/qs?da=DA-260101&tab=dsduan&yc=55')
assert.equal(sanitizeDestination({ kind: 'record', path: '//evil.example/it?ticket=1', label: 'x' }), null)
for (const d of Object.values(overview.sourceDestinations)) assert.equal(safeInternalPath(d.path), d.path)

// Nguồn lỗi/cấm không kéo nguồn còn lại thành rỗng hoặc 0 giả
const mixed = {
  sources: {
    sales: { state: 'forbidden' }, delivery: { state: 'forbidden' }, marketing: { state: 'forbidden' },
    it: { state: 'error', code: 'PROVIDER_UNAVAILABLE', retryable: true },
    hrApprovals: { state: 'forbidden' }, marketingReview: { state: 'forbidden' },
    purchasing: { state: 'forbidden' },
    qs: { state: 'ok', coverage: 'complete' },
  },
}
const tg2 = groupSources(mixed, WIDGETS.tasks.sources)
assert.equal(tg2.allowed, true)
const ag2 = groupSources(mixed, WIDGETS.approvals.sources)
assert.deepEqual(ag2.okKeys, ['qs'])
assert.deepEqual(ag2.forbiddenKeys, ['hrApprovals', 'marketingReview', 'purchasing'])
assert.deepEqual(ag2.errorKeys, [])
assert.equal(ag2.emptySafe, false)
console.log('check-workbench-slice3: ok')
