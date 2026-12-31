/* Ô chọn người duyệt thật (cùng công ty, active) — combobox/listbox lấy từ /workbench/requests/accounts. */
import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import { isAbort } from '../../QS/api/http'
import * as api from '../api'
import { errorInfo, normalizeRequestAccountsPage } from '../model'

function asAccount(x) {
  if (!x || typeof x !== 'object' || !x.id) return null
  return { id: String(x.id), name: x.name || x.label || x.username || String(x.id), label: x.label || x.name || x.username || String(x.id), username: x.username || '', department: x.department || '' }
}

export default function RequestPeoplePicker({
  value, onChange, excludeIds, disabled = false, maxSelected = 0, ariaLabel = 'Tìm người duyệt', placeholder = 'Tìm theo tên, tài khoản hoặc phòng ban…', error,
}) {
  const listId = useId()
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(false)
  const [hi, setHi] = useState(0)
  const [page, setPage] = useState({ status: 'idle', items: [], nextCursor: null, error: null, loadingMore: false })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const selected = useMemo(() => (Array.isArray(value) ? value.map(asAccount).filter(Boolean) : []), [value])
  const atMax = maxSelected > 0 && selected.length >= maxSelected
  const selectedIds = useMemo(() => new Set(selected.map(x => x.id.toLowerCase())), [selected])
  const excludeSet = useMemo(() => new Set((excludeIds || []).map(x => String(x).toLowerCase())), [excludeIds])

  const runSearch = useCallback((q, cursor, append) => {
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    const ac = new AbortController()
    acRef.current = ac
    const params = { limit: 20 }
    if (q.trim()) params.q = q.trim()
    if (cursor) params.cursor = cursor
    setPage(prev => (append
      ? { ...prev, loadingMore: true }
      : { status: 'loading', items: [], nextCursor: null, error: null, loadingMore: false }))
    return api.searchRequestAccounts(params, ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      const data = normalizeRequestAccountsPage(r)
      setPage(prev => {
        if (!append) return { status: 'ready', items: data.items, nextCursor: data.nextCursor, error: null, loadingMore: false }
        const seen = new Set(prev.items.map(x => x.id))
        const add = data.items.filter(x => !seen.has(x.id))
        return { ...prev, status: 'ready', items: prev.items.concat(add), nextCursor: data.nextCursor, error: null, loadingMore: false }
      })
      return data
    }, e => {
      if (seq !== seqRef.current || ac.signal.aborted || isAbort(e)) return null
      const info = errorInfo(e)
      setPage(prev => (append
        ? { ...prev, loadingMore: false, error: info }
        : { status: 'error', items: [], nextCursor: null, error: info, loadingMore: false }))
      return null
    })
  }, [])

  useEffect(() => {
    if (!open) return undefined
    // Bỏ kết quả cũ ngay khi đổi từ khóa để không lỡ chọn nhầm người của lần tìm trước.
    setPage(prev => (prev.items.length || prev.error ? { status: 'loading', items: [], nextCursor: null, error: null, loadingMore: false } : prev))
    const t = setTimeout(() => { runSearch(query, '', false) }, 180)
    return () => clearTimeout(t)
  }, [open, query, runSearch])

  useEffect(() => () => { if (acRef.current) acRef.current.abort() }, [])

  const available = useMemo(() => {
    const out = []
    const seen = new Set()
    for (const item of page.items) {
      const id = item.id.toLowerCase()
      if (seen.has(id) || selectedIds.has(id) || excludeSet.has(id)) continue
      seen.add(id)
      out.push(item)
    }
    return out
  }, [page.items, selectedIds, excludeSet])

  useEffect(() => { setHi(0) }, [query, page.items.length])

  function add(acc) {
    if (!acc || disabled || atMax) return
    const id = acc.id.toLowerCase()
    if (selectedIds.has(id) || excludeSet.has(id)) return
    onChange(selected.concat([{ id: acc.id, label: acc.label, name: acc.label, username: acc.username, department: acc.department }]))
    setQuery('')
    setOpen(false)
    setHi(0)
  }

  function drop(id) {
    if (disabled) return
    onChange(selected.filter(x => x.id !== id))
  }

  function onKeyDown(e) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setOpen(true)
      setHi(h => (available.length ? Math.min(h + 1, available.length - 1) : 0))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setHi(h => Math.max(h - 1, 0))
    } else if (e.key === 'Enter') {
      if (open) { e.preventDefault(); add(available[hi] || available[0]) }
    } else if (e.key === 'Escape') {
      if (open) { e.preventDefault(); e.stopPropagation(); setOpen(false) }
    } else if (e.key === 'Backspace' && !query && selected.length) {
      drop(selected[selected.length - 1].id)
    }
  }

  let note = ''
  const err = page.error
  if (page.status === 'loading') note = 'Đang tải danh bạ…'
  else if (!err && page.status === 'ready' && !available.length) {
    if (!page.items.length) note = query.trim() ? 'Không tìm thấy người phù hợp.' : 'Chưa có tài khoản nào được phép duyệt trong công ty.'
    else note = query.trim() ? 'Không tìm thấy người phù hợp (đã loại người đã chọn và chính bạn).' : 'Đã chọn hết người trong danh bạ hiện có.'
  }

  return (
    <div className="blv-people">
      <div className={`blv-people-box${selected.length ? ' has-selection' : ''}`} onClick={() => setOpen(true)}>
        {selected.map(a => (
          <span key={a.id} className="blv-people-chip" title={[a.name || a.label, a.username ? '@' + a.username : '', a.department].filter(Boolean).join(' · ')}>
            <span>{a.label}</span>
            <button type="button" className="blv-people-chip-x" disabled={disabled} title={`Bỏ ${a.label}`} aria-label={`Bỏ ${a.label}`}
              onClick={e => { e.stopPropagation(); drop(a.id) }}>
              <Icon name="x" size={11} stroke={2.6} />
            </button>
          </span>
        ))}
        <input
          type="search"
          value={query}
          disabled={disabled || atMax}
          placeholder={atMax ? 'Chỉ chọn 1 người duyệt cho đơn HR' : (selected.length ? '' : placeholder)}
          role="combobox"
          aria-label={ariaLabel}
          aria-expanded={open}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={open && available[hi] ? `${listId}-opt-${hi}` : undefined}
          aria-invalid={!!error}
          onFocus={() => setOpen(true)}
          onClick={() => setOpen(true)}
          onBlur={() => setOpen(false)}
          onChange={e => {
            setQuery(e.target.value)
            setOpen(true)
            setPage(prev => (prev.items.length || prev.error ? { status: 'loading', items: [], nextCursor: null, error: null, loadingMore: false } : prev))
          }}
          onKeyDown={onKeyDown}
        />
      </div>
      {open ? (
        <div id={listId} className="blv-people-list" role="listbox" aria-label={`${ariaLabel} — kết quả`} onMouseDown={e => e.preventDefault()}>
          {err ? (
            <div className="blv-people-note err" role="alert">
              <span>{err.message || 'Không tải được danh bạ.'}</span>
              <button type="button" className="blv-btn ghost sm" onClick={() => runSearch(query, '', false)}>Thử lại</button>
            </div>
          ) : null}
          {note ? <div className="blv-people-note" role="status">{note}</div> : null}
          {available.map((acc, i) => (
            <div
              key={acc.id}
              id={`${listId}-opt-${i}`}
              role="option"
              aria-selected={i === hi}
              className={`blv-people-opt${i === hi ? ' hi' : ''}`}
              onMouseEnter={() => setHi(i)}
              onClick={() => add(acc)}
            >
              <strong>{acc.label}</strong>
              <span>
                {acc.username ? `@${acc.username}` : 'Chưa có tài khoản'}
                {acc.department ? ` · ${acc.department}` : ''}
              </span>
            </div>
          ))}
          {page.nextCursor ? (
            <div className="blv-people-more">
              <button type="button" className="blv-btn ghost sm" disabled={page.loadingMore} onClick={() => runSearch(query, page.nextCursor, true)}>
                {page.loadingMore ? 'Đang tải thêm…' : 'Tải thêm'}
              </button>
            </div>
          ) : null}
          {page.error && page.items.length ? (
            <div className="blv-people-note err" role="alert">Không tải thêm được: {page.error.message || 'lỗi kết nối.'}</div>
          ) : null}
        </div>
      ) : null}
      {error ? <div className="blv-field-err" role="alert">{error}</div> : null}
    </div>
  )
}
