import { useEffect, useRef, useState } from 'react'
import { createNewsfeedDemo } from './newsfeedDemo'
import { accessFeed } from './newsfeedStorage'
import { loadFeed } from './newsfeedApi'

export default function useNewsfeed(storageKey, preview, person) {
  const [feed, setFeed] = useState(() => preview ? createNewsfeedDemo(person) : null)
  const [loadError, setLoadError] = useState(false)
  const [attempt, setAttempt] = useState(0)
  const current = useRef(feed)
  const channel = useRef(null)

  useEffect(() => {
    if (preview) {
      if (!storageKey) return
      let active = true
      let revision = 0
      function load() {
        const request = ++revision
        accessFeed(storageKey).then(next => {
          if (!active || request !== revision) return
          current.current = next
          setFeed(next)
          setLoadError(false)
        }, () => { if (active && request === revision) setLoadError(true) })
      }
      load()
      if (typeof BroadcastChannel === 'function') {
        channel.current = new BroadcastChannel(`dezon-newsfeed:${storageKey}`)
        channel.current.onmessage = load
      }
      return () => {
        active = false
        channel.current?.close()
        channel.current = null
      }
    }
    if (!storageKey) return
    const controller = new AbortController()
    let active = true
    setLoadError(false)
    loadFeed({ signal: controller.signal }).then(next => {
      if (!active) return
      current.current = next
      setFeed(next)
      setLoadError(false)
    }, error => {
      if (!active || error?.name === 'QsAbortError' || error?.name === 'AbortError') return
      setLoadError(true)
    })
    return () => {
      active = false
      controller.abort()
    }
  }, [storageKey, preview, attempt]) // eslint-disable-line react-hooks/exhaustive-deps

  async function save(update) {
    if (preview) {
      const next = preview ? update(current.current) : await accessFeed(storageKey, update)
      current.current = next
      setFeed(next)
      channel.current?.postMessage('update')
      return next
    }
    const next = update(current.current)
    current.current = next
    setFeed(next)
    return next
  }

  return { feed, save, loadError, retry: () => { setLoadError(false); setAttempt(attempt + 1) } }
}
