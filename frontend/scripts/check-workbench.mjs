// Kiểm hàm thuần + fixture hợp đồng của Bàn làm việc - chạy: node frontend/scripts/check-workbench.mjs
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import {
  DEFAULT_WIDGETS, SOURCE_KEYS, SOURCE_LABELS, TABS, TAB_IDS, WIDGETS, WIDGET_IDS, addDaysIso, buildTodoPatch, charLen, daysInclusive, effectiveWidgets,
  HR_REQUEST_STATUSES, HR_REQUEST_VIEWS, HR_STATUS_LABELS, HR_STEP_LABELS, hrRequestProgress, hrRequesterName, isValidTimestamp, isValidVnTimeText, validateHrRequestId,
  REQUEST_CATALOG, REQUEST_CATALOG_GROUPS, REQUEST_FORM_PREVIEW, requestCatalogState, requestPreviewNotice,
  REQUEST_CENTER_TYPES, REQUEST_CENTER_SCHEMAS, REQUEST_CENTER_STATUS_LABELS, REQUEST_CENTER_STEP_LABELS, normalizeRequestCatalog, requestCenterStateFor,
  validateRequestCenterDraft, parseVndAmount, normalizeRequestPolicyList, validateRequestPolicyDraft, normalizeRequestView, normalizeRequestPage,
  normalizeRequestTemplate, normalizeRequestAccountsPage, REQUEST_CREATE_FORMS, validateRequestFormDraft,
  requestCenterErrorMessage, requestViewIds, canConfigureRequestPolicies, validateCenterRequestId,
  SALES_QUICK_WRITE_ENABLED, errorInfo, fmtDateVN, groupSources, hrErrorMessage, isUuidV4, normalizePrefs, orderWithDefaults, parseDecimal,
  prefsSupported, sanitizeDestination, safeInternalPath, sourceStateOf, todoDepartment, todoDepartmentId, todayVN, uuidV4, validateHrDraft, validatePrefsValue,
  validateRangeParams, validateTodoDraft, weekOfIso, widgetAllowed, widgetColumns, sortRequestsOldestFirst } from '../src/pages/BanLamViec/model.js'

const here = dirname(fileURLToPath(import.meta.url))
const fixture = JSON.parse(readFileSync(join(here, 'fixtures/workbench-contract.json'), 'utf8'))

// Ngày lịch / khoảng / tuần VN
assert.equal(validateRangeParams('', '').ok, true)
assert.equal(validateRangeParams('2026-12-29', '').ok, false)
assert.equal(validateRangeParams('2026-02-29', '2026-03-01').ok, false)
assert.equal(validateRangeParams('2024-02-29', '2024-02-29').ok, true)
assert.equal(validateRangeParams('2026-12-30', '2026-12-29').ok, false)
assert.equal(validateRangeParams('2026-12-01', '2027-01-31').ok, true) // 62 ngày
assert.equal(validateRangeParams('2026-12-01', '2027-02-01').ok, false) // 63 ngày
assert.equal(validateRangeParams('2026-12-29', '2027-01-05').ok, true)
assert.equal(daysInclusive('2026-12-01', '2027-01-31'), 62)
assert.equal(todayVN(new Date('2026-12-29T18:00:00Z')), '2026-12-30')
assert.equal(addDaysIso('2024-02-28', 1), '2024-02-29')
const week = weekOfIso('2026-12-30')
assert.equal(week.from, '2026-12-28')
assert.equal(week.to, '2027-01-03')
assert.equal(week.days.length, 7)
assert.equal(weekOfIso('2027-01-03').from, '2026-12-28')
assert.equal(weekOfIso('2027-01-04').to, '2027-01-10')
assert.equal(fmtDateVN('2026-12-29'), '29/12/2026')
assert.equal(fmtDateVN('bad'), '—')

// Tùy chọn widget
assert.deepEqual(normalizePrefs(null), { version: 1, hidden: [], order: [] })
assert.deepEqual(normalizePrefs({ version: 1, hidden: ['todos', 'todos', 'bad'], order: ['agenda', 'agenda', 'sales'] }),
  { version: 1, hidden: ['todos'], order: [] })
assert.deepEqual(normalizePrefs({ version: 1, hidden: ['agenda', 'todos'], order: ['agenda', 'tasks', 'legacy'] }),
  { version: 1, hidden: ['todos'], order: ['tasks'] })
assert.equal(validatePrefsValue({ version: 1, hidden: [], order: [] }).ok, true)
assert.equal(validatePrefsValue({ version: 1, hidden: ['leave'], order: DEFAULT_WIDGETS }).ok, true)
assert.deepEqual(widgetColumns(null, DEFAULT_WIDGETS)[0].slice(0, 3), ['missions', 'tasks', 'todos'])
assert.deepEqual(widgetColumns(null, DEFAULT_WIDGETS)[1].slice(0, 3), ['hrAttendance', 'leave', 'otherStats'])
assert.deepEqual(widgetColumns({ version: 1, hidden: ['hrAttendance'], order: [] }, DEFAULT_WIDGETS)[1].slice(0, 2), ['leave', 'otherStats'])
assert.equal(widgetColumns({ version: 1, hidden: [], order: ['todos', 'tasks'] }, DEFAULT_WIDGETS)[0][0], 'todos')
assert.equal(validatePrefsValue({ version: 1, hidden: [], order: [], extra: 1 }).ok, false)
assert.equal(validatePrefsValue({ version: 2, hidden: [], order: [] }).ok, false)
assert.equal(validatePrefsValue({ version: 1, hidden: ['todos', 'todos'], order: [] }).ok, false)
assert.equal(validatePrefsValue({ version: 1, hidden: ['nope'], order: [] }).ok, false)
assert.deepEqual(orderWithDefaults({ version: 1, hidden: [], order: ['legacy'] }), DEFAULT_WIDGETS)
assert.deepEqual(effectiveWidgets({ version: 1, hidden: ['todos'], order: ['legacy'] }, ['todos', 'notifications']), ['notifications'])
// Capability additive workbenchPrefs: thiếu field mặc định chưa hỗ trợ; Sales quick-write tắt tới khi có CAS
assert.equal(prefsSupported(fixture.overview.capabilities), true)
assert.equal(prefsSupported({}), false)
assert.equal(prefsSupported({ workbenchPrefs: false }), false)
assert.equal(prefsSupported({ workbenchPrefs: true }), true)
assert.equal(SALES_QUICK_WRITE_ENABLED, false)

// Trạng thái nguồn + quyền hiển thị widget từ fixture
for (const key of SOURCE_KEYS) assert.ok(fixture.overview.sources[key], 'fixture thiếu nguồn ' + key)
assert.deepEqual(sourceStateOf(fixture.overview, 'sales'), { state: 'ok', coverage: 'complete' })
assert.deepEqual(sourceStateOf(fixture.overview, 'delivery'), { state: 'ok', coverage: 'truncated' })
assert.deepEqual(sourceStateOf(fixture.overview, 'it'), { state: 'forbidden' })
assert.equal(sourceStateOf(fixture.overview, 'missing').state, 'error')

const tasksGroup = groupSources(fixture.overview, ['sales', 'delivery', 'marketing', 'it'])
assert.deepEqual(tasksGroup.okKeys, ['sales', 'delivery', 'marketing'])
assert.deepEqual(tasksGroup.forbiddenKeys, ['it'])
assert.deepEqual(tasksGroup.incompleteKeys, ['delivery'])
assert.equal(tasksGroup.emptySafe, false)
assert.equal(tasksGroup.allowed, true)
assert.equal(widgetAllowed(fixture.overview, 'tasks'), true)
assert.equal(widgetAllowed(fixture.overview, 'agenda'), false)
assert.equal(widgetAllowed(fixture.overview, 'approvals'), true)
assert.equal(widgetAllowed({ sources: { todos: { state: 'forbidden' } } }, 'todos'), false)
assert.equal(groupSources({ sources: { a: { state: 'ok', coverage: 'complete' }, b: { state: 'ok', coverage: 'complete' } } }, ['a', 'b']).emptySafe, true)
assert.equal(effectiveWidgets({ version: 1, hidden: [], order: [] }, DEFAULT_WIDGETS.filter(id => widgetAllowed(fixture.overview, id))).includes('notifications'), true)

// Đích nội bộ allowlist
assert.equal(safeInternalPath('/kinh-doanh?lead=12'), '/kinh-doanh?lead=12')
assert.equal(safeInternalPath('//evil.example'), '')
assert.equal(safeInternalPath('https://evil.example'), '')
assert.equal(safeInternalPath('/\\evil'), '')
assert.equal(safeInternalPath('/foo\nbar'), '')
assert.equal(safeInternalPath('javascript:alert(1)'), '')
assert.equal(sanitizeDestination({ kind: 'record', path: '/it?ticket=1', label: 'Mở ticket' }).kind, 'record')
assert.equal(sanitizeDestination({ kind: 'record', path: '//bad', label: 'x' }), null)
assert.equal(sanitizeDestination({ path: '/lich' }).label, 'Mở')
for (const task of fixture.overview.tasks) assert.ok(task.destination == null || safeInternalPath(task.destination.path))
for (const item of fixture.overview.notifications) assert.ok(item.destination == null || safeInternalPath(item.destination.path))

// Việc cá nhân
assert.equal(charLen('😀'), 1)
assert.equal(validateTodoDraft({ title: '   ', note: '', dueDate: '', priority: 'med' }).ok, false)
assert.equal(validateTodoDraft({ title: 'x'.repeat(300), note: '', dueDate: '', priority: 'med' }).ok, true)
assert.equal(validateTodoDraft({ title: 'x'.repeat(301), note: '', dueDate: '', priority: 'med' }).ok, false)
assert.equal(validateTodoDraft({ title: 'A', note: 'n'.repeat(2000), dueDate: '', priority: 'low' }).ok, true)
assert.equal(validateTodoDraft({ title: 'A', note: 'n'.repeat(2001), dueDate: '', priority: 'low' }).ok, false)
assert.equal(validateTodoDraft({ title: 'A', note: '', dueDate: '2026-02-30', priority: 'med' }).ok, false)
assert.deepEqual(validateTodoDraft({ title: '  Việc  ', note: ' giữ \n note ', dueDate: '', priority: 'high' }).values,
  { title: 'Việc', note: ' giữ \n note ', dueDate: null, priority: 'high' })
const baseTodo = fixture.overview.todos[0]
let patch = buildTodoPatch(baseTodo, { title: baseTodo.title, note: baseTodo.note, dueDate: baseTodo.dueDate, priority: baseTodo.priority })
assert.equal(patch.changed, false)
assert.equal(patch.patch, null)
patch = buildTodoPatch(baseTodo, { title: 'Tên mới', note: baseTodo.note, dueDate: '', priority: baseTodo.priority })
assert.deepEqual(patch.patch, { version: 3, title: 'Tên mới', dueDate: null })

// Đơn HR
const key = uuidV4()
assert.equal(isUuidV4(key), true)
assert.equal(isUuidV4('not-a-uuid'), false)
let hr = validateHrDraft({ type: 'leave', from: '2026-12-30', to: '2026-12-31', leaveKind: 'annual', days: '2', reason: '  ' }, key)
assert.equal(hr.ok, true)
assert.deepEqual(hr.body, { type: 'leave', from: '2026-12-30', idempotencyKey: key, leaveKind: 'annual', days: 2, to: '2026-12-31' })
assert.equal('reason' in hr.body, false)
hr = validateHrDraft({ type: 'leave', from: '2026-12-30', leaveKind: 'sick', days: '0,5', to: '2026-12-29', reason: 'ốm' }, key)
assert.equal(hr.ok, false)
assert.ok(hr.errors.to)
hr = validateHrDraft({ type: 'leave', from: '2026-12-30', leaveKind: 'annual', days: '0.25' }, key)
assert.equal(hr.ok, false)
assert.ok(hr.errors.days)
hr = validateHrDraft({ type: 'leave', from: '2026-12-30', leaveKind: 'annual', days: '366' }, key)
assert.equal(hr.ok, true)
assert.equal(hr.body.days, 366)
hr = validateHrDraft({ type: 'late', from: '2026-12-30', empId: '999', title: 'tự đặt', createdAt: 'x', reason: 'đi khám' }, key)
assert.equal(hr.ok, true)
assert.deepEqual(Object.keys(hr.body).sort(), ['from', 'idempotencyKey', 'reason', 'type'])
hr = validateHrDraft({ type: 'ot', from: '2026-12-30', hours: '24' }, key)
assert.equal(hr.ok, true)
assert.equal(hr.body.hours, 24)
assert.equal(validateHrDraft({ type: 'ot', from: '2026-12-30', hours: '0' }, key).ok, false)
assert.equal(validateHrDraft({ type: 'ot', from: '2026-12-30', hours: '24.5' }, key).ok, false)
assert.equal(validateHrDraft({ type: 'leave', from: '2026-12-30', leaveKind: 'annual', days: '1', reason: 'a'.repeat(2001) }, key).ok, false)
assert.equal(parseDecimal('2,5'), 2.5)

// Lỗi / mã lỗi ổn định
const e403 = Object.assign(new Error('no'), { status: 403, code: 'FORBIDDEN' })
assert.equal(errorInfo(e403).kind, 'forbidden')
assert.equal(errorInfo(Object.assign(new Error('tenant'), { status: 403, code: 'TENANT_REQUIRED' })).code, 'TENANT_REQUIRED')
assert.equal(errorInfo(Object.assign(new Error('old'), { status: 409, code: 'VERSION_CONFLICT' })).kind, 'conflict')
assert.equal(errorInfo(Object.assign(new Error('code'), { status: 400, code: 'INVALID_CURSOR' })).code, 'INVALID_CURSOR')
assert.equal(errorInfo(Object.assign(new Error('not found'), { status: 404, code: 'NOT_FOUND' })).kind, 'notfound')
assert.equal(errorInfo(Object.assign(new Error('mất mạng'), { name: 'QsUnreachableError' })).uncertain, true)
assert.equal(errorInfo(Object.assign(new Error('timeout'), { name: 'WorkbenchTimeoutError' })).uncertain, true)
assert.match(hrErrorMessage({ code: 'HR_PROFILE_REQUIRED' }), /hồ sơ nhân sự/)
assert.match(hrErrorMessage({ code: 'HR_PERIOD_CLOSED' }), /Kỳ công/)
assert.match(hrErrorMessage({ code: 'IDEMPOTENCY_CONFLICT' }), /Mã chống trùng/)
assert.match(hrErrorMessage({ code: 'IDEMPOTENCY_EXPIRED' }), /hết hạn/)

// Danh mục yêu cầu: đúng 10 mẫu prototype gốc (không còn nhóm Nhân sự/Đề nghị thôi việc).
const catalogKeys = REQUEST_CATALOG_GROUPS.flatMap(g => g.types)
assert.equal(catalogKeys.length, 10)
assert.equal(new Set(catalogKeys).size, 10)
assert.ok(!catalogKeys.includes('resignation'))
for (const k of ['leave', 'late', 'ot', 'attendance_explain', 'business_trip', 'advance', 'reimbursement', 'payment_request', 'purchase_request', 'equipment_request']) {
  assert.ok(REQUEST_CATALOG[k], 'catalog thiếu loại ' + k)
  assert.ok(REQUEST_CATALOG[k].title && REQUEST_CATALOG[k].source && REQUEST_CATALOG[k].note)
}
assert.deepEqual(REQUEST_CATALOG_GROUPS.map(g => g.label), ['Nghỉ phép & chấm công', 'Tài chính', 'Hành chính & tài sản'])
for (const k of ['leave', 'late', 'ot']) {
  const unavailable = requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: false }, true, false)
  assert.equal(unavailable.label, 'Chưa sẵn sàng gửi tại Workbench')
  assert.equal(unavailable.canLaunch, false)
  assert.match(unavailable.note, /chưa thể gửi đơn HR/i)
  assert.match(unavailable.note, /quyền tạo đơn HR/)
  assert.match(unavailable.note, /hồ sơ nhân sự/)
  assert.doesNotMatch(unavailable.note, /đang tắt/i)
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: true }, true, false).label, 'Gửi được tại Workbench')
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: true }, true, false).canLaunch, true)
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], {}, false, true).label, 'Đang kiểm tra khả năng gửi…')
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], {}, false, true).canLaunch, false)
}
for (const k of ['attendance_explain', 'business_trip', 'advance', 'reimbursement', 'payment_request', 'purchase_request', 'equipment_request', 'resignation']) {
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: true }, true, false).label, 'Chưa sẵn sàng gửi tại Workbench')
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: true }, true, false).tone, 'muted')
  assert.equal(requestCatalogState(REQUEST_CATALOG[k], { hrRequestCreate: true }, true, false).canLaunch, false)
}

// Không còn lịch trong Workbench; tab cũ được xử lý ở URL
assert.equal(TAB_IDS.includes('agenda'), false)
assert.equal(TABS.some(t => t.id === 'agenda'), false)
assert.equal(DEFAULT_WIDGETS.includes('agenda'), false)
assert.equal(WIDGET_IDS.includes('agenda'), false)
assert.equal('agenda' in WIDGETS, false)
assert.equal(SOURCE_KEYS.includes('calendar'), false)
assert.equal(SOURCE_KEYS.includes('salesAppointments'), false)
assert.equal('calendar' in SOURCE_LABELS, false)
assert.equal('salesAppointments' in SOURCE_LABELS, false)

// Việc cá nhân: phòng ban optional, DTO department {id,name}|null, giữ ID bigint dạng chuỗi
assert.deepEqual(todoDepartment({ department: { id: '9007199254740993', name: 'Phòng A' } }), { id: '9007199254740993', name: 'Phòng A' })
assert.equal(todoDepartmentId({ department: { id: '9007199254740993', name: 'Phòng A' } }), '9007199254740993')
assert.equal(todoDepartmentId({ department: null }), '')
assert.equal(todoDepartment({ department: 'x' }), null)
assert.equal('departmentId' in validateTodoDraft({ title: 'A', note: '', dueDate: '', priority: 'med' }).values, false)
assert.equal(validateTodoDraft({ title: 'A', departmentId: '9007199254740993' }).values.departmentId, '9007199254740993')
const deptBase = { id: '1', title: 'A', note: '', dueDate: null, priority: 'med', version: 2, department: null }
assert.deepEqual(buildTodoPatch(deptBase, { title: 'A', note: '', dueDate: '', priority: 'med', departmentId: 'dept-1' }).patch,
  { version: 2, departmentId: 'dept-1' })
assert.deepEqual(buildTodoPatch({ ...deptBase, department: { id: 'dept-1', name: 'Phòng A' } },
  { title: 'A', note: '', dueDate: '', priority: 'med', departmentId: 'dept-1' }).patch, null)
assert.equal(buildTodoPatch({ ...deptBase, department: { id: 'dept-1', name: 'Phòng A' } },
  { title: 'A', note: '', dueDate: '', priority: 'med', departmentId: 'dept-1' }).changed, false)
assert.deepEqual(buildTodoPatch({ ...deptBase, department: { id: 'dept-1', name: 'Phòng A' } },
  { title: 'A', note: '', dueDate: '', priority: 'med', departmentId: '' }).patch,
  { version: 2, departmentId: null })
// Metadata ẩn (department null) và không chọn gì: PATCH không gửi departmentId (không tự xoá liên kết cũ)
assert.equal(buildTodoPatch(deptBase, { title: 'A', note: '', dueDate: '', priority: 'med' }).patch, null)
assert.equal(buildTodoPatch(deptBase, { title: 'A', note: '', dueDate: '', priority: 'med' }).changed, false)
// Đổi tên thường khi đã có phòng ban: departmentId vắng mặt
assert.deepEqual(buildTodoPatch({ ...deptBase, department: { id: '9007199254740993', name: 'Phòng A' } },
  { title: 'B', note: '', dueDate: '', priority: 'med', departmentId: '9007199254740993' }).patch,
  { version: 2, title: 'B' })

// Biểu mẫu xem trước theo prototype
for (const k of catalogKeys) assert.ok(REQUEST_FORM_PREVIEW[k], 'thiếu biểu mẫu xem trước ' + k)
assert.ok(REQUEST_FORM_PREVIEW.late.fields.some(f => f.key === 'time' && f.type === 'time'))
assert.ok(REQUEST_FORM_PREVIEW.ot.fields.some(f => f.key === 'project'))
assert.ok(REQUEST_FORM_PREVIEW.equipment_request.fields.some(f => f.key === 'kind' && f.options.length === 6))
assert.ok(REQUEST_FORM_PREVIEW.resignation.fields.some(f => f.key === 'leaveDate'))
assert.equal(Object.values(REQUEST_FORM_PREVIEW).some(cfg => 'approvers' in cfg), false)
assert.match(requestPreviewNotice(REQUEST_CATALOG.business_trip, {}, true, false), /chưa được kết nối/)
assert.match(requestPreviewNotice(REQUEST_CATALOG.leave, { hrRequestCreate: false }, true, false), /Chưa xác định được nguyên nhân/)
assert.doesNotMatch(requestPreviewNotice(REQUEST_CATALOG.leave, { hrRequestCreate: false }, true, false), /đang tắt/i)
assert.match(requestPreviewNotice(REQUEST_CATALOG.leave, { hrRequestCreate: true }, true, false), /Gửi yêu cầu/)
assert.match(requestPreviewNotice(REQUEST_CATALOG.leave, {}, false, true), /Đang kiểm tra/)

// Lịch sử/chi tiết đơn HR lát A: URL id, progressState/steps thật, không bịa bước/người duyệt
assert.deepEqual(HR_REQUEST_VIEWS.map(v => v.id), ['mine', 'catalog', 'inbox'])
assert.deepEqual(HR_REQUEST_STATUSES.map(f => f.id), ['all', 'pending', 'approved', 'rejected'])
assert.equal(HR_STATUS_LABELS.pending, 'Đang chờ xử lý')
assert.equal(HR_STATUS_LABELS.rejected, 'Đã từ chối')
assert.equal(HR_STATUS_LABELS.unknown, 'Chưa rõ trạng thái')
assert.equal(HR_STEP_LABELS.rejected, 'Đã từ chối')
assert.equal(validateHrRequestId('9007199254740993'), '9007199254740993')
assert.equal(validateHrRequestId(' 42 '), '42')
assert.equal(validateHrRequestId('0'), '')
assert.equal(validateHrRequestId('01'), '')
assert.equal(validateHrRequestId('1.5'), '')
assert.equal(validateHrRequestId('abc'), '')
assert.equal(validateHrRequestId('9223372036854775807'), '9223372036854775807')
assert.equal(validateHrRequestId('9223372036854775808'), '')
assert.equal(validateHrRequestId('900719925474099312345'), '')
let prog = hrRequestProgress({ progressState: 'available', status: 'pending', steps: [{ order: 1, state: 'done' }, { order: 2, state: 'active', name: 'Bí mật', note: 'Nội bộ' }] })
assert.equal(prog.available, true)
assert.deepEqual(prog.steps, [{ order: '1', state: 'done' }, { order: '2', state: 'active' }])
assert.equal(prog.doneCount, 1)
assert.equal(prog.total, 2)
assert.equal(JSON.stringify(prog).includes('Bí mật'), false)
prog = hrRequestProgress({ progressState: 'unavailable', status: 'unknown', steps: [] })
assert.equal(prog.available, false)
assert.equal(prog.steps.length, 0)
assert.equal(prog.text, 'Chưa có chi tiết các bước')
assert.equal(hrRequestProgress({ progressState: 'unavailable', status: 'pending', steps: [{ order: 1, state: 'active' }] }).available, false)
assert.equal(hrRequestProgress({ progressState: 'available', status: 'pending', steps: [{ order: 1, state: 'skipped' }] }).available, false)
assert.equal(hrRequestProgress({ progressState: 'available', status: 'pending', steps: [{ order: 0, state: 'waiting' }] }).available, false)
assert.equal(hrRequestProgress({ progressState: 'available', status: 'pending', steps: [{ order: 1, state: 'active', name: 'X' }] }).available, true)
assert.equal(hrRequestProgress({ status: 'pending', steps: [{ order: 1, state: 'done' }] }).available, true) // tương thích phản hồi cũ thiếu progressState
assert.equal(hrRequestProgress({ status: 'unknown', steps: [{ order: 1, state: 'done' }] }).available, false)
assert.equal(isValidTimestamp('2026-12-29T06:00:00Z'), true)
assert.equal(isValidTimestamp('bad'), false)
assert.equal(isValidTimestamp(''), false)

// Spec 11 mục 10: chi tiết có người/bộ phận dự kiến + người xử lý thực, thời gian VN, ý kiến; thiếu/hỏng thì bỏ qua an toàn
prog = hrRequestProgress({
  progressState: 'available', status: 'pending', steps: [
    { order: 1, state: 'done', assigneeName: 'Nguyễn Văn A', assigneeRole: 'Quản lý', handledBy: 'tran_b', handledAt: '30/12/2026 · 09:15', note: '  Đồng ý <b>ok</b>  ', name: 'Không lấy', role: 'Không lấy', by: 'không lấy', time: 'không lấy' },
    { order: 2, state: 'active', assigneeName: 'Phòng nhân sự', handledBy: 'không được hiện', handledAt: '30/12/2026 · 10:00', note: 'không được hiện' },
    { order: 3, state: 'waiting' },
  ],
})
assert.deepEqual(prog.steps[0], {
  order: '1', state: 'done', assigneeName: 'Nguyễn Văn A', assigneeRole: 'Quản lý',
  handledBy: 'tran_b', handledAt: '30/12/2026 · 09:15', note: 'Đồng ý <b>ok</b>',
})
assert.deepEqual(prog.steps[1], { order: '2', state: 'active', assigneeName: 'Phòng nhân sự' })
assert.deepEqual(prog.steps[2], { order: '3', state: 'waiting' })
assert.equal(JSON.stringify(prog).includes('Không lấy'), false)
assert.equal(JSON.stringify(prog).includes('không được hiện'), false)
prog = hrRequestProgress({ progressState: 'available', steps: [
  { order: 1, state: 'rejected', assigneeName: { x: 1 }, assigneeRole: ['bad'], handledBy: 123, handledAt: '2026-12-30', note: { html: '<script>' } },
  { order: 2, state: 'done', handledBy: '  ', handledAt: '31/02/2026 · 09:15', note: 'x'.repeat(2001) },
] })
assert.deepEqual(prog.steps, [
  { order: '1', state: 'rejected' },
  { order: '2', state: 'done' },
])
assert.equal(isValidVnTimeText('30/12/2026 · 09:15'), '30/12/2026 · 09:15')
assert.equal(isValidVnTimeText('30/12/2026 · 23:59'), '30/12/2026 · 23:59')
assert.equal(isValidVnTimeText('31/02/2026 · 09:15'), '')
assert.equal(isValidVnTimeText('30/12/2026 · 24:00'), '')
assert.equal(isValidVnTimeText('2026-12-30T09:15:00Z'), '')
assert.equal(isValidVnTimeText(123), '')
assert.equal(hrRequesterName({ requesterName: '  Trần Thị B  ' }), 'Trần Thị B')
assert.equal(hrRequesterName({ requesterName: { name: 'x' } }), '')
assert.equal(hrRequesterName({ requesterName: 'x'.repeat(201) }), '')
assert.equal(hrRequesterName({}), '')


// Spec 12/13: Trung tâm yêu cầu liên phòng
assert.deepEqual(REQUEST_CENTER_TYPES, ['attendance_explain', 'business_trip', 'advance', 'reimbursement', 'payment_request', 'purchase_request', 'equipment_request', 'resignation'])
for (const t of REQUEST_CENTER_TYPES) assert.ok(REQUEST_CENTER_SCHEMAS[t] && REQUEST_CENTER_SCHEMAS[t].fields.length > 0, 'thiếu schema ' + t)
assert.equal(canConfigureRequestPolicies({ role: 'admin' }), true)
assert.equal(canConfigureRequestPolicies({ role: 'super' }), true)
assert.equal(canConfigureRequestPolicies({ role: 'subadmin' }), false)
assert.equal(canConfigureRequestPolicies({ role: 'staff' }), false)
assert.deepEqual(requestViewIds(false), ['mine', 'catalog', 'inbox'])
assert.deepEqual(requestViewIds(true), ['mine', 'catalog', 'inbox', 'config'])
assert.equal(validateCenterRequestId(' 42 '), '42')
assert.equal(validateCenterRequestId('0'), '')
assert.equal(validateCenterRequestId('9223372036854775808'), '')

// Catalog server: 8 loại, reasonCode phân biệt chưa cấu hình / thiếu quyền
const catRaw = {
  types: [
    { type: 'advance', label: 'Tạm ứng', configured: true, canSubmit: true, reasonCode: null },
    { type: 'business_trip', label: 'Đi công tác', configured: false, canSubmit: false, reasonCode: 'POLICY_NOT_CONFIGURED' },
    { type: 'reimbursement', label: 'Hoàn ứng', configured: true, canSubmit: false, reasonCode: 'FORBIDDEN' },
    { type: 'resignation', label: 'Đề nghị thôi việc', configured: true, canSubmit: false, reasonCode: 'POLICY_NOT_CONFIGURED' },
  ],
}
const cat = normalizeRequestCatalog(catRaw)
assert.deepEqual(Object.keys(cat).sort(), ['advance', 'business_trip', 'reimbursement', 'resignation'])
assert.deepEqual(cat.advance, { type: 'advance', configured: true, canSubmit: true, reasonCode: '', reason: '' })
const stReady = requestCatalogState(REQUEST_CATALOG.advance, {}, true, false, requestCenterStateFor('advance', cat, 'ready'))
assert.equal(stReady.canLaunch, true)
assert.equal(stReady.label, 'Gửi được tại Workbench')
const stOff = requestCatalogState(REQUEST_CATALOG.business_trip, {}, true, false, requestCenterStateFor('business_trip', cat, 'ready'))
assert.equal(stOff.canLaunch, false)
assert.equal(stOff.label, 'Chưa thiết lập quy trình')
const stForbidden = requestCatalogState(REQUEST_CATALOG.reimbursement, {}, true, false, requestCenterStateFor('reimbursement', cat, 'ready'))
assert.equal(stForbidden.canLaunch, false)
assert.match(stForbidden.note, /quyền gửi/)
const stNoApprover = requestCatalogState(REQUEST_CATALOG.resignation, {}, true, false, requestCenterStateFor('resignation', cat, 'ready'))
assert.equal(stNoApprover.canLaunch, false)
assert.match(stNoApprover.note, /người duyệt khả dụng/)
const stMissing = requestCatalogState(REQUEST_CATALOG.advance, {}, true, false, requestCenterStateFor('advance', {}, 'ready'))
assert.equal(stMissing.label, 'Chưa thiết lập quy trình')
const stErr = requestCatalogState(REQUEST_CATALOG.advance, {}, true, false, requestCenterStateFor('advance', cat, 'error'))
assert.equal(stErr.canLaunch, false)
assert.equal(stErr.label, 'Chưa rõ khả năng gửi')
assert.match(requestPreviewNotice(REQUEST_CATALOG.advance, {}, true, false, requestCenterStateFor('advance', cat, 'ready')), /Gửi yêu cầu/)
assert.match(requestPreviewNotice(REQUEST_CATALOG.business_trip, {}, true, false, requestCenterStateFor('business_trip', cat, 'ready')), /chưa thiết lập quy trình/i)

// Tiền VND: chuỗi chữ số 1..18 chữ số, không 0/decimals/leading zero
assert.equal(parseVndAmount('5000000'), '5000000')
assert.equal(parseVndAmount('999999999999999999'), '999999999999999999')
assert.equal(parseVndAmount('1000000000000000000'), null)
assert.equal(parseVndAmount('0'), null)
assert.equal(parseVndAmount('01'), null)
assert.equal(parseVndAmount('1.5'), null)
assert.equal(parseVndAmount('1e3'), null)
assert.equal(parseVndAmount(' 5 '), null)
assert.equal(parseVndAmount(5000), null)

const ridKey = uuidV4()
// 8 loại hợp lệ
const okDrafts = {
  attendance_explain: { from: '2026-12-31', start: '08:05', end: '17:30', reason: 'Máy lỗi' },
  business_trip: { place: 'Công trường A', from: '2026-12-31', to: '2027-01-02', amount: '3000000', reason: 'Khảo sát' },
  advance: { from: '2026-12-31', amount: '5000000', reason: 'Tạm ứng công tác' },
  reimbursement: { from: '2026-12-31', amount: '1200000', advanceRefId: '123', reason: 'Quyết toán' },
  payment_request: { payee: 'Công ty Thép', amount: '2500000', from: '2027-01-05', reason: 'Thanh toán' },
  purchase_request: { item: 'Máy đo', qty: '2 cái', amount: '4600000', from: '2027-01-10', reason: 'Đo đạc' },
  equipment_request: { kind: 'Laptop', item: 'Laptop Revit', from: '2027-01-15', reason: 'Công việc' },
  resignation: { leaveDate: '2027-01-31', handoverNote: 'Bàn giao A', reason: '' },
}
for (const [typ, draft] of Object.entries(okDrafts)) {
  const out = validateRequestCenterDraft(typ, draft, ridKey)
  assert.equal(out.ok, true, typ + ': ' + out.error)
  assert.equal(out.payload.type, typ)
  assert.equal(out.payload.idempotencyKey, ridKey)
  assert.equal(Object.keys(out.payload).sort().join(','), 'fields,idempotencyKey,reason,type')
}
assert.deepEqual(validateRequestCenterDraft('advance', { from: '2026-12-31', amount: '5000000', reason: '  Lý do  ' }, ridKey).payload,
  { type: 'advance', fields: { from: '2026-12-31', amount: '5000000' }, reason: 'Lý do', idempotencyKey: ridKey })
// attendance_explain: bắt buộc ít nhất một giờ; nếu cả hai thì end > start
assert.equal(validateRequestCenterDraft('attendance_explain', { from: '2026-12-31', reason: 'Quên' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('attendance_explain', { from: '2026-12-31', start: '08:00', reason: 'Quên' }, ridKey).ok, true)
assert.equal(validateRequestCenterDraft('attendance_explain', { from: '2026-12-31', start: '08:00', end: '08:00', reason: 'Quên' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('attendance_explain', { from: '2026-12-31', start: '17:00', end: '08:00', reason: 'Quên' }, ridKey).ok, false)
// business_trip: to >= from; reason required
assert.equal(validateRequestCenterDraft('business_trip', { place: 'A', from: '2027-01-02', to: '2027-01-01', reason: 'x' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('business_trip', { place: 'A', from: '2027-01-01', to: '2027-01-01', reason: 'x' }, ridKey).ok, true)
assert.equal(validateRequestCenterDraft('advance', { from: '2026-12-31', amount: '1' }, ridKey).ok, false)
// resignation: reason optional; handoverNote optional
const resign = validateRequestCenterDraft('resignation', { leaveDate: '2027-01-31', handoverNote: '', reason: '' }, ridKey)
assert.equal(resign.ok, true)
assert.deepEqual(resign.payload.fields, { leaveDate: '2027-01-31' })
// lỗi kiểu, field lạ bị bỏ khỏi payload, XSS giữ nguyên text, control chars bị từ chối
const advBad = validateRequestCenterDraft('advance', { from: '2026-02-30', amount: '0', reason: 'x', extra: 'y' }, 'bad-key')
assert.equal(advBad.ok, false)
assert.ok(advBad.errors.from && advBad.errors.amount && advBad.errors.idempotencyKey)
assert.equal('extra' in advBad.errors, false)
const xss = validateRequestCenterDraft('advance', { from: '2026-12-31', amount: '1', reason: '<img src=x onerror=1>' }, ridKey)
assert.equal(xss.ok, true)
assert.equal(xss.payload.reason, '<img src=x onerror=1>')
assert.equal(validateRequestCenterDraft('advance', { from: '2026-12-31', amount: '1', reason: 'a\u0007b' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('reimbursement', { from: '2026-12-31', amount: '1', advanceRefId: 'abc', reason: 'x' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('reimbursement', { from: '2026-12-31', amount: '1', advanceRefId: '9007199254740993', reason: 'x' }, ridKey).ok, true)
assert.equal(validateRequestCenterDraft('purchase_request', { item: 'A', qty: 'x'.repeat(101), from: '2027-01-01', reason: 'x' }, ridKey).ok, false)
assert.equal(validateRequestCenterDraft('equipment_request', { kind: 'Không có', item: 'A', from: '2027-01-01', reason: 'x' }, ridKey).ok, false)

// Policies: normalize server shape + validation strict
const polRaw = {
  types: [
    { type: 'advance', label: 'Tạm ứng', enabled: true, steps: [{ label: 'Quản lý', approverIds: ['11111111-1111-1111-1111-111111111111'] }], version: 2, updatedAt: null },
    { type: 'business_trip', label: 'Đi công tác', enabled: false, steps: [], version: 0, updatedAt: null },
  ],
  accounts: [
    { id: '11111111-1111-1111-1111-111111111111', name: 'Trần B', username: 'tran.b' },
    { id: '22222222-2222-2222-2222-222222222222', name: 'Lê C', username: 'le.c' },
  ],
}
const pol = normalizeRequestPolicyList(polRaw)
assert.equal(pol.items.length, 8)
assert.equal(pol.accounts.length, 2)
assert.equal(pol.accounts.find(a => a.id === '11111111-1111-1111-1111-111111111111').label, 'Trần B')
assert.deepEqual(pol.items.find(x => x.type === 'advance'), { type: 'advance', enabled: true, version: 2, steps: [{ label: 'Quản lý', approverIds: ['11111111-1111-1111-1111-111111111111'] }], exists: true })
assert.equal(pol.items.find(x => x.type === 'resignation').version, 0)
assert.equal(pol.items.find(x => x.type === 'resignation').enabled, false)
assert.equal(normalizeRequestPolicyList({ types: [{ type: 'advance', steps: [], version: 0 }], accounts: [{ id: 'x', name: 'Inactive', username: 'off', active: false }] }).accounts.length, 0)
const polDraft = validateRequestPolicyDraft({ enabled: true, steps: [{ label: ' Quản lý ', approverIds: ['11111111-1111-1111-1111-111111111111'] }] }, pol.accounts)
assert.equal(polDraft.ok, true)
assert.deepEqual(polDraft.value, { enabled: true, steps: [{ label: 'Quản lý', approverIds: ['11111111-1111-1111-1111-111111111111'] }] })
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: [] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: false, steps: [] }, pol.accounts).ok, true)
assert.equal(validateRequestPolicyDraft({ enabled: false, steps: [{ label: '', approverIds: [] }] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: [{ label: 'A', approverIds: [] }] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: [{ label: 'A', approverIds: ['11111111-1111-1111-1111-111111111111', '11111111-1111-1111-1111-111111111111'] }] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: [{ label: 'A', approverIds: ['33333333-3333-3333-3333-333333333333'] }] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: [{ label: 'x'.repeat(101), approverIds: ['11111111-1111-1111-1111-111111111111'] }] }, pol.accounts).ok, false)
assert.equal(validateRequestPolicyDraft({ enabled: true, steps: Array.from({ length: 11 }, () => ({ label: 'A', approverIds: ['11111111-1111-1111-1111-111111111111'] })) }, pol.accounts).ok, false)

// Spec 15: template/accounts normalize + steps validation (self/empty/duplicate/limit/payload)
const tpl = normalizeRequestTemplate({
  type: 'advance', label: 'Tạm ứng', version: 3,
  steps: [{ label: ' Quản lý ', approvers: [{ id: '11111111-1111-1111-1111-111111111111', name: 'Trần B', username: 'tran.b', department: 'Kỹ thuật' }] }],
})
assert.equal(tpl.type, 'advance')
assert.equal(tpl.steps[0].label, 'Quản lý')
assert.equal(tpl.steps[0].approvers[0].department, 'Kỹ thuật')
assert.equal(tpl.steps[0].approvers[0].label, 'Trần B')
assert.equal(normalizeRequestTemplate({ type: 'nope', steps: [] }), null)
const ap = normalizeRequestAccountsPage({ items: [{ id: 'a', name: 'A', department: 'Phòng A' }, { id: 'a', name: 'Trùng' }, { id: 'b', username: 'b' }], nextCursor: 'cur-2' })
assert.equal(ap.items.length, 2)
assert.equal(ap.items[0].department, 'Phòng A')
assert.equal(ap.nextCursor, 'cur-2')
const stepDraft = { from: '2026-12-31', amount: '5000000', reason: 'Tạm ứng', steps: [{ label: 'Quản lý', approverIds: ['11111111-1111-1111-1111-111111111111'] }] }
const stepOk = validateRequestCenterDraft('advance', stepDraft, ridKey, { selfId: '22222222-2222-2222-2222-222222222222', requireSteps: true })
assert.equal(stepOk.ok, true)
assert.deepEqual(stepOk.payload.steps, [{ label: 'Quản lý', approverIds: ['11111111-1111-1111-1111-111111111111'] }])
assert.equal(validateRequestCenterDraft('advance', stepDraft, ridKey, { selfId: '11111111-1111-1111-1111-111111111111', requireSteps: true }).ok, false)
assert.equal(validateRequestCenterDraft('advance', { ...stepDraft, steps: [] }, ridKey, { requireSteps: true }).ok, false)
assert.equal(validateRequestCenterDraft('advance', { ...stepDraft, steps: [{ label: 'A', approverIds: ['11111111-1111-1111-1111-111111111111', '11111111-1111-1111-1111-111111111111'] }] }, ridKey, { requireSteps: true }).ok, false)
assert.equal(validateRequestCenterDraft('advance', { ...stepDraft, steps: Array.from({ length: 11 }, () => ({ label: 'A', approverIds: ['11111111-1111-1111-1111-111111111111'] })) }, ridKey, { requireSteps: true }).ok, false)
assert.equal(validateRequestCenterDraft('advance', { ...stepDraft, steps: undefined }, ridKey, { requireSteps: true }).ok, false)
assert.equal('steps' in validateRequestCenterDraft('advance', { from: '2026-12-31', amount: '1', reason: 'x' }, ridKey).payload, false)
assert.equal(requestCatalogState(REQUEST_CATALOG.leave, { hrRequestCreate: true }, true, false).note, 'Gửi được theo luồng HR hiện có; chưa hỗ trợ chọn người duyệt theo bước.')
// 11 form tạo đơn theo prototype gốc: đủ 11 loại, field/nhãn đúng mẫu, không còn field cũ ngoài mẫu.
assert.equal(Object.keys(REQUEST_CREATE_FORMS).length, 11)
for (const [typ, cfg] of Object.entries(REQUEST_CREATE_FORMS)) {
  assert.ok(Array.isArray(cfg.fields) && cfg.fields.length > 0, 'form ' + typ + ' thiếu field')
  assert.ok(cfg.reasonLabel, 'form ' + typ + ' thiếu reasonLabel')
}
assert.deepEqual(REQUEST_CREATE_FORMS.leave.fields.map(f => f.key), ['kind', 'from', 'to'])
assert.deepEqual(REQUEST_CREATE_FORMS.late.fields.map(f => f.key), ['kind', 'from', 'time'])
assert.deepEqual(REQUEST_CREATE_FORMS.ot.fields.map(f => f.key), ['from', 'start', 'end', 'project'])
assert.deepEqual(REQUEST_CREATE_FORMS.reimbursement.fields.map(f => f.key), ['from', 'amount'])
assert.equal(REQUEST_CREATE_FORMS.equipment_request.fields.find(f => f.key === 'kind').options.length, 6)
const formToday = todayVN()
assert.equal(REQUEST_CREATE_FORMS.leave.fields.find(f => f.key === 'from').def(), formToday)
assert.equal(REQUEST_CREATE_FORMS.leave.fields.find(f => f.key === 'to').def(), formToday)
assert.equal(REQUEST_CREATE_FORMS.late.fields.find(f => f.key === 'from').def(), formToday)
assert.equal(REQUEST_CREATE_FORMS.late.fields.find(f => f.key === 'time').def, undefined)
assert.equal(REQUEST_CREATE_FORMS.ot.fields.find(f => f.key === 'start').def, undefined)
assert.equal(REQUEST_CREATE_FORMS.ot.fields.find(f => f.key === 'end').def, undefined)
assert.equal(REQUEST_CREATE_FORMS.business_trip.fields.find(f => f.key === 'to').def(), addDaysIso(formToday, 1))
assert.equal(REQUEST_CREATE_FORMS.advance.fields.find(f => f.key === 'from').def(), formToday)
assert.equal(REQUEST_CREATE_FORMS.purchase_request.fields.find(f => f.key === 'from').def(), addDaysIso(formToday, 7))
const hrLeave = validateRequestFormDraft('leave', { kind: 'sick', from: '2026-12-30', to: '2027-01-01', reason: 'Ốm' }, ridKey)
assert.equal(hrLeave.ok, true)
assert.deepEqual(hrLeave.payload, { type: 'leave', idempotencyKey: ridKey, reason: 'Ốm', from: '2026-12-30', to: '2027-01-01', leaveKind: 'sick', days: 3 })
const hrLate = validateRequestFormDraft('late', { kind: 'early', from: '2026-12-30', time: '15:30', reason: 'Đón con' }, ridKey)
assert.equal(hrLate.ok, true)
assert.deepEqual(hrLate.payload, { type: 'late', idempotencyKey: ridKey, reason: 'Đón con', from: '2026-12-30', kind: 'early', time: '15:30' })
const hrOt = validateRequestFormDraft('ot', { from: '2026-12-30', start: '17:30', end: '20:30', project: 'Sàn tầng 3', reason: 'Tăng ca' }, ridKey)
assert.equal(hrOt.ok, true)
assert.equal(hrOt.payload.hours, 3)
assert.equal(validateRequestFormDraft('ot', { from: '2026-12-30', start: '20:30', end: '17:30', project: '', reason: 'x' }, ridKey).ok, false)
assert.equal(validateRequestFormDraft('late', { kind: 'late', from: '2026-12-30', time: '99:99', reason: 'x' }, ridKey).ok, false)
assert.equal(validateRequestFormDraft('leave', { kind: 'annual', from: '2027-01-02', to: '2027-01-01', reason: 'x' }, ridKey).ok, false)
const twoApprovers = [{ label: 'A', approverIds: ['11111111-1111-4111-8111-111111111111', '22222222-2222-4222-8222-222222222222'] }]
assert.equal(validateRequestFormDraft('leave', { kind: 'annual', from: '2026-12-30', reason: 'x', steps: twoApprovers }, ridKey, { requireSteps: true }).ok, false)
assert.equal(validateRequestFormDraft('advance', { from: '2026-12-31', amount: '1', reason: 'x', steps: twoApprovers }, ridKey, { requireSteps: true }).ok, true)

// RequestView: contract shape + timeline + skipped + canDecide + an toàn
const viewRaw = {
  id: '101', type: 'advance', typeLabel: 'Tạm ứng', title: 'Tạm ứng — 5.000.000 đ', status: 'pending', version: 1,
  requesterId: 'req-1', requesterName: 'Nguyễn Văn A', reason: 'Tạm ứng <b>công tác</b>',
  fields: { from: '2026-12-31', amount: '5000000' }, policyVersion: 1,
  createdAt: '2026-12-30T07:15:00Z', updatedAt: '2026-12-30T07:15:00Z', resolvedAt: null,
  steps: [
    { stepNo: 1, label: 'Quản lý', state: 'active', approvers: [{ id: 'u1', name: 'Trần B' }], decidedBy: null, decidedAt: null, note: null },
    { stepNo: 2, label: 'Kế toán', state: 'waiting', approvers: [{ id: 'u2', name: 'Lê C' }], decidedBy: null, decidedAt: null, note: null },
  ],
  timeline: [{ event: 'created', stepNo: null, actor: { id: 'req-1', name: 'Nguyễn Văn A' }, at: '2026-12-30T07:15:00Z', note: null }],
  canDecide: true,
  // field lạ/không hợp lệ bị bỏ qua
  companyId: 'must-not-leak',
}
const view = normalizeRequestView(viewRaw)
assert.equal(view.id, '101')
assert.equal(view.title, 'Tạm ứng — 5.000.000 đ')
assert.equal(view.typeLabel, 'Tạm ứng')
assert.equal(view.statusLabel, 'Đang chờ xử lý')
assert.equal(view.activeStep.stepNo, 1)
assert.equal(view.capabilities.canDecide, true)
assert.equal(view.steps[0].approvers[0].label, 'Trần B')
assert.equal(view.timeline[0].actor.name, 'Nguyễn Văn A')
assert.equal(view.fields.amount, '5000000')
assert.equal('companyId' in view, false)
assert.equal(JSON.stringify(view).includes('must-not-leak'), false)
const rejected = normalizeRequestView({
  ...viewRaw, status: 'rejected', version: 2, canDecide: false,
  steps: [
    { stepNo: 1, label: 'Quản lý', state: 'rejected', approvers: [{ id: 'u1', name: 'Trần B' }], decidedBy: { id: 'u1', name: 'Trần B' }, decidedAt: '2026-12-30T08:00:00Z', note: 'Thiếu chứng từ' },
    { stepNo: 2, label: 'Kế toán', state: 'skipped', approvers: [{ id: 'u2', name: 'Lê C' }], decidedBy: null, decidedAt: null, note: null },
  ],
  timeline: [
    { event: 'created', stepNo: null, actor: { id: 'req-1', name: 'Nguyễn Văn A' }, at: '2026-12-30T07:15:00Z', note: null },
    { event: 'rejected', stepNo: 1, actor: { id: 'u1', name: 'Trần B' }, at: '2026-12-30T08:00:00Z', note: 'Thiếu chứng từ' },
  ],
})
assert.equal(rejected.statusLabel, 'Đã từ chối')
assert.equal(rejected.capabilities.canDecide, false)
assert.equal(rejected.steps[0].decidedBy, 'Trần B')
assert.equal(rejected.steps[1].state, 'skipped')
assert.equal(rejected.timeline[1].event, 'rejected')
assert.equal(REQUEST_CENTER_STATUS_LABELS.approved, 'Đã duyệt đề nghị')
assert.equal(REQUEST_CENTER_STEP_LABELS.skipped, 'Không tới lượt')
assert.equal(normalizeRequestView({ id: '0' }), null)
assert.equal(normalizeRequestView({ id: '101', type: 'advance', status: 'approved', canDecide: true, steps: [] }).capabilities.canDecide, false)
const page = normalizeRequestPage({ items: [viewRaw, { id: 'bad' }], nextCursor: 'abc' })
assert.equal(page.items.length, 1)
assert.equal(page.nextCursor, 'abc')
assert.deepEqual(normalizeRequestPage({ items: [], nextCursor: null }), { items: [], nextCursor: null })
assert.match(requestCenterErrorMessage({ status: 409, code: 'POLICY_NOT_CONFIGURED' }), /chưa thiết lập quy trình/i)
assert.match(requestCenterErrorMessage({ status: 409, code: 'VERSION_CONFLICT' }), /tải lại|thay đổi/i)

assert.deepEqual(WIDGET_IDS, DEFAULT_WIDGETS)
console.log('check-workbench: ok')

// Sắp xếp danh sách phiếu chờ xử lý theo thời gian tạo tăng dần (tạo trước nằm trên)
{
  const sorted = sortRequestsOldestFirst([
    { id: '3', createdAt: '2026-12-30T10:00:00Z' },
    { id: '1', createdAt: '2026-12-28T09:00:00Z' },
    { id: '2', createdAt: '2026-12-29T09:00:00Z' },
    { id: '4' },
  ])
  assert.deepEqual(sorted.map(x => x.id), ['1', '2', '3', '4'])
}
