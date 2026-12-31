import videoPoster from '../assets/interior-after.svg'
import { useEffect, useRef, useState } from 'react'
import { mediaAccess } from '../newsfeedApi'

export default function NewsMedia({ media, controls = false }) {
  const [local, setLocal] = useState(null)
  const [fresh, setFresh] = useState(null)
  const attempted = useRef(null)
  const file = media?.file
  useEffect(() => {
    if (!file) return
    const url = URL.createObjectURL(file)
    setLocal({ file, url })
    return () => URL.revokeObjectURL(url)
  }, [file])

  const src = (fresh?.id === media?.id && fresh.original === media?.src ? fresh.url : '') || media?.src || (local?.file === file ? local.url : '')
  async function refresh() {
    const key = `${media?.id || ''}:${media?.src || ''}`
    if (!media?.id || file || attempted.current === key) return
    attempted.current = key
    try { const url = await mediaAccess(media.id, true); if (url && url !== src) setFresh({ id: media.id, original: media.src, url }) } catch { /* Quyền có thể đã thay đổi. */ }
  }
  if (!src) return null
  if (media.video) {
    return <video poster={media.poster || videoPoster} src={src} controls={controls} preload="metadata" onError={refresh} aria-label={media.name} playsInline />
  }
  return <img src={src} alt={media.name || ''} onError={refresh} loading={controls ? 'eager' : 'lazy'} />
}
