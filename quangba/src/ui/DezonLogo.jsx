import raw from '../assets/dezon-pro-logo.svg?raw'

/* Logo Dezon Pro (chép từ frontend/src/assets/logo). Chữ DEZON theo màu chữ, chữ PRO theo biến --dz-logo-pro (xanh ở nền sáng, trắng ở nền tối; đặt ở .wb-logo, .bgl-brand) */
const inner = raw.replace(/^[\s\S]*?<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '').replace(/<title>[\s\S]*?<\/title>/, '')
const wordmark = inner.replace('fill="#000000"', 'fill="currentColor"').replace('fill="#1A44AB"', 'style="fill:var(--dz-logo-pro, #1A44AB)"')
const viewBox = (raw.match(/viewBox="([^"]+)"/) || [])[1]

export default function DezonLogo() {
  return <svg viewBox={viewBox} role="img" aria-label="Dezon Pro" dangerouslySetInnerHTML={{ __html: wordmark }} />
}
