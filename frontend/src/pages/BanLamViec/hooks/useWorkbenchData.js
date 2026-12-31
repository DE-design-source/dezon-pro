/* Tải dữ liệu Workbench theo ngữ cảnh phiên/công ty/khoảng/bộ lọc; bỏ phản hồi cũ và huỷ request khi đổi ngữ cảnh. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import * as api from '../api'
import { errorInfo, normalizeRequestCatalog, normalizeRequestPage, normalizeRequestPolicyList, normalizeRequestView } from '../model'

export function useOverview({ ctxKey, from, to, enabled = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', data: null, error: null, refreshing: false, refreshError: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, from, to, enabled })
  curRef.current = { ctxKey, from, to, enabled }

  const run = useCallback(keepData => {
    const { ctxKey: key, from: f, to: t, enabled: on } = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!on) {
      setSt({ key, status: 'idle', data: null, error: null, refreshing: false, refreshError: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt(prev => {
      if (keepData && prev.key === key && prev.data) return { ...prev, refreshing: true, refreshError: null, error: null }
      return { key, status: 'loading', data: null, error: null, refreshing: false, refreshError: null }
    })
    const query = f && t ? { from: f, to: t } : {}
    return api.getOverview(query, ac.signal).then(data => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      setSt({ key, status: 'ready', data, error: null, refreshing: false, refreshError: null })
      return data
    }, e => {
      if (seq !== seqRef.current || isAbort(e)) return null
      const info = errorInfo(e)
      const dropData = info.kind === 'forbidden' || info.kind === 'auth'
      setSt(prev => {
        if (keepData && !dropData && prev.key === key && prev.data) return { ...prev, refreshing: false, refreshError: info }
        return { key, status: info.kind === 'forbidden' ? 'forbidden' : 'error', data: null, error: info, refreshing: false, refreshError: null }
      })
      return null
    })
  }, [])

  useEffect(() => {
    run(false)
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, from, to, enabled, run])

  const reload = useCallback(() => run(true), [run])
  const live = st.key === ctxKey
    ? st
    : { key: ctxKey, status: enabled ? 'loading' : 'idle', data: null, error: null, refreshing: false, refreshError: null }
  return { ...live, reload }
}

function usePagedResource({ key, active, loadPage }) {
  const [st, setSt] = useState({ key: '', status: 'idle', items: [], nextCursor: null, error: null, moreError: null, loadingMore: false })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ key, active, loadPage })
  curRef.current = { key, active, loadPage }
  const stRef = useRef(st)
  stRef.current = st

  const loadFirst = useCallback(() => {
    const { key: k, active: on, loadPage: lp } = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!on) {
      setSt({ key: k, status: 'idle', items: [], nextCursor: null, error: null, moreError: null, loadingMore: false })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt({ key: k, status: 'loading', items: [], nextCursor: null, error: null, moreError: null, loadingMore: false })
    return Promise.resolve().then(() => lp(null, ac.signal)).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      const data = r && typeof r === 'object' ? r : {}
      setSt({
        key: k, status: 'ready',
        items: Array.isArray(data.items) ? data.items : [],
        nextCursor: data.nextCursor || null,
        error: null, moreError: null, loadingMore: false,
      })
      return data
    }, e => {
      if (seq !== seqRef.current || isAbort(e)) return null
      const info = errorInfo(e)
      setSt({
        key: k, status: info.kind === 'forbidden' ? 'forbidden' : 'error',
        items: [], nextCursor: null, error: info, moreError: null, loadingMore: false,
      })
      return null
    })
  }, [])

  useEffect(() => {
    loadFirst()
    return () => { if (acRef.current) acRef.current.abort() }
  }, [key, active, loadPage, loadFirst])

  const loadMore = useCallback(() => {
    const { key: k, active: on, loadPage: lp } = curRef.current
    const s = stRef.current
    if (!on || s.key !== k || s.status !== 'ready' || !s.nextCursor || s.loadingMore) return Promise.resolve(null)
    const cursor = s.nextCursor
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    const ac = new AbortController()
    acRef.current = ac
    setSt(prev => (prev.key === k ? { ...prev, loadingMore: true, moreError: null } : prev))
    return Promise.resolve().then(() => lp(cursor, ac.signal)).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      const data = r && typeof r === 'object' ? r : {}
      setSt(prev => {
        if (prev.key !== k) return prev
        const seen = new Set(prev.items.map(x => x && x.id))
        const add = (Array.isArray(data.items) ? data.items : []).filter(x => x && !seen.has(x.id))
        return { ...prev, items: prev.items.concat(add), nextCursor: data.nextCursor || null, loadingMore: false, moreError: null }
      })
      return data
    }, e => {
      if (seq !== seqRef.current || isAbort(e)) return null
      const info = errorInfo(e)
      const dropData = info.kind === 'forbidden' || info.kind === 'auth'
      setSt(prev => {
        if (prev.key !== k) return prev
        if (dropData) return { ...prev, status: info.kind === 'forbidden' ? 'forbidden' : 'error', items: [], nextCursor: null, error: info, moreError: null, loadingMore: false }
        return { ...prev, loadingMore: false, moreError: info }
      })
      return null
    })
  }, [])

  const live = st.key === key
    ? st
    : { key, status: active ? 'loading' : 'idle', items: [], nextCursor: null, error: null, moreError: null, loadingMore: false }
  return { ...live, reload: loadFirst, loadMore }
}

export function useDepartments({ ctxKey, active = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', items: [], error: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, active })
  curRef.current = { ctxKey, active }

  const load = useCallback(() => {
    const { ctxKey: key, active: on } = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!on) {
      setSt({ key, status: 'idle', items: [], error: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt({ key, status: 'loading', items: [], error: null })
    return api.listDepartments(ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      if (!r || !Array.isArray(r.items)) {
        setSt({ key, status: 'error', items: [], error: { kind: 'error', message: 'Máy chủ trả danh mục phòng ban không hợp lệ.' } })
        return null
      }
      const items = []
      const seen = new Set()
      for (const d of r.items) {
        if (!d || typeof d !== 'object') continue
        const id = d.id == null ? '' : String(d.id).trim()
        const name = d.name == null ? '' : String(d.name).trim()
        if (!id || !name || seen.has(id)) continue
        seen.add(id)
        items.push({ id, name })
      }
      setSt({ key, status: 'ready', items, error: null })
      return items
    }, e => {
      if (seq !== seqRef.current || isAbort(e) || ac.signal.aborted) return null
      const info = errorInfo(e)
      setSt({ key, status: info.kind === 'forbidden' ? 'forbidden' : 'error', items: [], error: info })
      return null
    })
  }, [])

  useEffect(() => {
    load()
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, active, load])

  const live = st.key === ctxKey
    ? st
    : { key: ctxKey, status: active ? 'loading' : 'idle', items: [], error: null }
  return { ...live, reload: load }
}

export function useTodosPage({ ctxKey, status, active }) {
  const key = ctxKey + '|' + status
  const loadPage = useCallback((cursor, signal) => {
    const query = { status, limit: 25 }
    if (cursor) query.cursor = cursor
    return api.listTodos(query, signal)
  }, [status])
  return usePagedResource({ key, active, loadPage })
}

export function useHrRequestsPage({ ctxKey, status = 'all', active }) {
  const key = ctxKey + '|hrlist|' + status
  const loadPage = useCallback((cursor, signal) => {
    const query = { status, limit: 25 }
    if (cursor) query.cursor = cursor
    return api.listHrRequests(query, signal)
  }, [status])
  return usePagedResource({ key, active, loadPage })
}

export function useHrRequestDetail({ ctxKey, id, active = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', item: null, error: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, id, active })
  curRef.current = { ctxKey, id, active }
  const key = ctxKey + '|hrdetail|' + (id || '')

  const load = useCallback(() => {
    const cur = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!cur.active || !cur.id) {
      setSt({ key: cur.ctxKey + '|hrdetail|' + (cur.id || ''), status: 'idle', item: null, error: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt({ key: cur.ctxKey + '|hrdetail|' + cur.id, status: 'loading', item: null, error: null })
    return api.getHrRequest(cur.id, ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      if (!r || typeof r !== 'object' || Array.isArray(r)) {
        setSt({ key: cur.ctxKey + '|hrdetail|' + cur.id, status: 'error', item: null, error: { kind: 'error', message: 'Máy chủ trả chi tiết đơn không hợp lệ.' } })
        return null
      }
      setSt({ key: cur.ctxKey + '|hrdetail|' + cur.id, status: 'ready', item: r, error: null })
      return r
    }, e => {
      if (seq !== seqRef.current || isAbort(e) || ac.signal.aborted) return null
      const info = errorInfo(e)
      const status = info.kind === 'forbidden' ? 'forbidden' : info.kind === 'notfound' ? 'notfound' : 'error'
      setSt({ key: cur.ctxKey + '|hrdetail|' + cur.id, status, item: null, error: info })
      return null
    })
  }, [])

  useEffect(() => {
    load()
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, id, active, load])

  const live = st.key === key ? st : { key, status: active && id ? 'loading' : 'idle', item: null, error: null }
  return { ...live, reload: load }
}

/* ---------- 2026-12-30: Trung tâm yêu cầu liên phòng (spec 12; DTO chờ chốt ở 13) ---------- */
export function useRequestCatalog({ ctxKey, active = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', data: null, error: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, active })
  curRef.current = { ctxKey, active }

  const load = useCallback(() => {
    const { ctxKey: key, active: on } = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!on) {
      setSt({ key, status: 'idle', data: null, error: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt(prev => (prev.key === key && prev.data ? { ...prev, status: 'ready', error: null } : { key, status: 'loading', data: null, error: null }))
    return api.getRequestCatalog(ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      if (r == null || typeof r !== 'object') {
        setSt({ key, status: 'error', data: null, error: { kind: 'error', message: 'Máy chủ trả danh mục quy trình không hợp lệ.' } })
        return null
      }
      const data = normalizeRequestCatalog(r)
      setSt({ key, status: 'ready', data, error: null })
      return data
    }, e => {
      if (seq !== seqRef.current || isAbort(e) || ac.signal.aborted) return null
      const info = errorInfo(e)
      setSt({ key, status: info.kind === 'forbidden' ? 'forbidden' : 'error', data: null, error: info })
      return null
    })
  }, [])

  useEffect(() => {
    load()
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, active, load])

  const live = st.key === ctxKey ? st : { status: active ? 'loading' : 'idle', data: null, error: null }
  return { ...live, reload: load }
}

export function useRequestPolicies({ ctxKey, active = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', items: [], accounts: [], error: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, active })
  curRef.current = { ctxKey, active }

  const load = useCallback(() => {
    const { ctxKey: key, active: on } = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    if (!on) {
      setSt({ key, status: 'idle', items: [], accounts: [], error: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt(prev => (prev.key === key && prev.status === 'ready' ? { ...prev, status: 'ready', error: null } : { key, status: 'loading', items: [], accounts: [], error: null }))
    return api.getRequestPolicies(ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      if (r == null || typeof r !== 'object') {
        setSt({ key, status: 'error', items: [], accounts: [], error: { kind: 'error', message: 'Máy chủ trả cấu hình duyệt không hợp lệ.' } })
        return null
      }
      const out = normalizeRequestPolicyList(r)
      setSt({ key, status: 'ready', items: out.items, accounts: out.accounts, error: null })
      return out
    }, e => {
      if (seq !== seqRef.current || isAbort(e) || ac.signal.aborted) return null
      const info = errorInfo(e)
      setSt({ key, status: info.kind === 'forbidden' ? 'forbidden' : 'error', items: [], accounts: [], error: info })
      return null
    })
  }, [])

  useEffect(() => {
    load()
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, active, load])

  const live = st.key === ctxKey ? st : { status: active ? 'loading' : 'idle', items: [], accounts: [], error: null }
  return { ...live, reload: load }
}

export function useRequestMine({ ctxKey, status = 'all', active = true }) {
  const key = ctxKey + '|reqmine|' + status
  const loadPage = useCallback((cursor, signal) => {
    const query = { status, limit: 25 }
    if (cursor) query.cursor = cursor
    return api.listMyRequests(query, signal).then(normalizeRequestPage)
  }, [status])
  return usePagedResource({ key, active, loadPage })
}

export function useRequestInbox({ ctxKey, active = true }) {
  const key = ctxKey + '|reqinbox'
  const loadPage = useCallback((cursor, signal) => {
    const query = { limit: 25 }
    if (cursor) query.cursor = cursor
    return api.listInboxRequests(query, signal).then(normalizeRequestPage)
  }, [])
  return usePagedResource({ key, active, loadPage })
}

export function useRequestDetail({ ctxKey, id, active = true }) {
  const [st, setSt] = useState({ key: '', status: 'idle', item: null, error: null })
  const seqRef = useRef(0)
  const acRef = useRef(null)
  const curRef = useRef({ ctxKey, id, active })
  curRef.current = { ctxKey, id, active }
  const key = ctxKey + '|reqdetail|' + (id || '')

  const load = useCallback((keep = false) => {
    const cur = curRef.current
    const seq = ++seqRef.current
    if (acRef.current) acRef.current.abort()
    acRef.current = null
    const nextKey = cur.ctxKey + '|reqdetail|' + (cur.id || '')
    if (!cur.active || !cur.id) {
      setSt({ key: nextKey, status: 'idle', item: null, error: null })
      return Promise.resolve(null)
    }
    const ac = new AbortController()
    acRef.current = ac
    setSt(prev => (keep && prev.key === nextKey && prev.item
      ? { ...prev, status: 'ready', error: null }
      : { key: nextKey, status: 'loading', item: null, error: null }))
    return api.getRequestDetail(cur.id, ac.signal).then(r => {
      if (seq !== seqRef.current || ac.signal.aborted) return null
      const item = normalizeRequestView(r)
      if (!item) {
        setSt({ key: nextKey, status: 'error', item: null, error: { kind: 'error', message: 'Máy chủ trả chi tiết phiếu không hợp lệ.' } })
        return null
      }
      setSt({ key: nextKey, status: 'ready', item, error: null })
      return item
    }, e => {
      if (seq !== seqRef.current || isAbort(e) || ac.signal.aborted) return null
      const info = errorInfo(e)
      const status = info.kind === 'forbidden' ? 'forbidden' : info.kind === 'notfound' ? 'notfound' : 'error'
      setSt({ key: nextKey, status, item: null, error: info })
      return null
    })
  }, [])

  useEffect(() => {
    load(false)
    return () => { if (acRef.current) acRef.current.abort() }
  }, [ctxKey, id, active, load])

  const reload = useCallback(() => load(true), [load])
  const live = st.key === key ? st : { key, status: active && id ? 'loading' : 'idle', item: null, error: null }
  return { ...live, reload }
}
