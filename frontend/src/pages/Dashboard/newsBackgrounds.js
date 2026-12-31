import sky from './assets/post-backgrounds/10.jpg'
import lilac from './assets/post-backgrounds/7.jpg'
import peach from './assets/post-backgrounds/9.jpg'
import green from './assets/post-backgrounds/8.jpg'
import dusk from './assets/post-backgrounds/1.jpg'

export const backgroundLimit = 125
export const newsBackgrounds = {
  sky: { label: 'Xanh da trời', image: sky, color: '#333' },
  lilac: { label: 'Tím nhạt', image: lilac, color: '#333' },
  peach: { label: 'Cam đào', image: peach, color: '#333' },
  green: { label: 'Xanh lá', image: green, color: '#333' },
  dusk: { label: 'Hoàng hôn', image: dusk, color: '#fff' },
}

export function backgroundStyle(key) {
  const background = newsBackgrounds[key]
  if (background) return { backgroundImage: `url(${background.image})`, color: background.color }
}
