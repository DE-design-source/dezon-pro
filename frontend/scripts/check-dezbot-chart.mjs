import assert from 'node:assert/strict'
import {
  buildPieSlices,
  chartCanPie,
  donutArcPath,
  fmtCompact,
  fmtFull,
  niceScale,
  truncLabel,
} from '../src/pages/QS/components/dezbot/chartFormat.js'

// niceScale: toàn dương, có số âm, toàn 0
const sPos = niceScale(0, 73, 4)
assert.equal(sPos.min, 0)
assert.ok(sPos.max >= 73)
assert.ok(sPos.ticks.length >= 2)
assert.ok(sPos.ticks.includes(0))

const sNeg = niceScale(-15, 25, 4)
assert.ok(sNeg.min <= -15)
assert.ok(sNeg.max >= 25)
assert.ok(sNeg.ticks.includes(0))

const sZero = niceScale(0, 0, 4)
assert.equal(sZero.min, 0)
assert.ok(sZero.max > 0)

// fmtCompact & fmtFull
assert.equal(fmtCompact(1_500_000_000, 'đ'), '1,5 tỷ')
assert.equal(fmtCompact(12_500_000, 'đ'), '12,5 tr')
assert.equal(fmtCompact(4_200, 'sản phẩm'), '4,2k')
assert.equal(fmtCompact(18.5, '%'), '18,5%')
assert.equal(fmtFull(12500000, 'đ'), '12.500.000 đ')
assert.equal(fmtFull(18.5, '%'), '18,5%')
assert.equal(fmtFull(45, 'sản phẩm'), '45 sản phẩm')
assert.equal(truncLabel('Rất dài quá giới hạn', 8), 'Rất dài…')

// chartCanPie
assert.equal(chartCanPie({ series: [{ values: [1, 2, 3] }] }), true)
assert.equal(chartCanPie({ series: [{ values: [1, 2] }, { values: [3, 4] }] }), false)
assert.equal(chartCanPie({ series: [{ values: [5, -1] }] }), false)
assert.equal(chartCanPie({ series: [{ values: [0, 0] }] }), false)
assert.equal(chartCanPie({ truncated: true, series: [{ values: [1, 2] }] }), false)

// buildPieSlices: 1 lát 100%
const one = buildPieSlices(['Duy nhất'], [42], 7)
assert.equal(one.total, 42)
assert.equal(one.slices.length, 1)
assert.equal(one.slices[0].fullCircle, true)
assert.equal(one.slices[0].pct, 100)

// buildPieSlices: > maxSlices gộp "Khác"
const labels = Array.from({ length: 10 }, (_, i) => `Mục ${i + 1}`)
const values = Array.from({ length: 10 }, (_, i) => 10 - i)
const many = buildPieSlices(labels, values, 7)
assert.equal(many.slices.length, 7)
assert.equal(many.slices[6].isOther, true)
assert.equal(many.slices[6].restCount, 4)
assert.equal(many.total, 55)
assert.ok(Math.abs(many.slices.reduce((s, x) => s + x.pct, 0) - 100) < 1e-9)

// buildPieSlices: backend đã gộp groupedOther=2 -> giữ đúng 1 lát "Khác" cộng dồn
const grpLabels = ['M21', ...Array.from({ length: 18 }, (_, i) => `M${i + 1}`), 'Khác (2 mục)']
const grpValues = [900, ...Array.from({ length: 18 }, () => 1), 2]
const grp = buildPieSlices(grpLabels, grpValues, 7, 2)
assert.equal(grp.total, 920)
const others = grp.slices.filter(s => s.isOther)
assert.equal(others.length, 1)
assert.equal(others[0].value, 15)
assert.equal(others[0].restCount, 15)
assert.ok(Math.abs(grp.slices.reduce((s, x) => s + x.pct, 0) - 100) < 1e-9)

// donutArcPath: sinh lệnh SVG hợp lệ
const d = donutArcPath(100, 100, 80, 50, 0, 90)
assert.match(d, /^M [\d.-]+ [\d.-]+ A 80 80 0 0 0 .* Z$/)

console.log('check-dezbot-chart: PASS')
