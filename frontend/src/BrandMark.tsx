// Edited by nc.ai 1.3.8 on macbook 2026-12-20 21:37:35
import {useEffect, useState} from 'react'
/** Served from frontend/public/brand (stable for Vite/Wails asset pipeline). */
const FRAMES = Array.from({length: 12}, (_, i) => `./brand/frame-${i + 1}.png`)
const FRAME_MS = 110

type Props = {
  size?: number
  title?: string
  className?: string
  /** Показывать анимацию кадров. Без активных процессов иконка статична. */
  animated?: boolean
}

/**
 * In-app brand mark: кадры 1–12 крутятся, пока идёт работа агента. Когда процессов
 * нет — показываем первый кадр статично (анимация не жжёт CPU в фоне).
 *
 * Кадры предзагружаются и декодируются до старта цикла: иначе на первом проходе
 * браузер дорисовывает их на ходу и иконка «моргает», а уже потом шиммер идёт
 * ровно (в доке кадры из Go-embed, поэтому там такого нет).
 */
export default function BrandMark({
  size = 34,
  title = 'NotCursor.ai',
  className = '',
  animated = false,
}: Props) {
  const [idx, setIdx] = useState(0)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    let alive = true
    const images = FRAMES.map((src) => {
      const im = new Image()
      im.src = src
      return im
    })
    Promise.all(
      images.map((im) =>
        typeof im.decode === 'function' ? im.decode().catch(() => undefined) : Promise.resolve(),
      ),
    ).then(() => {
      if (alive) setReady(true)
    })
    return () => {
      alive = false
    }
  }, [])

  useEffect(() => {
    if (!animated || !ready) {
      setIdx(0)
      return
    }
    const id = window.setInterval(() => {
      setIdx((v) => (v + 1) % FRAMES.length)
    }, FRAME_MS)
    return () => window.clearInterval(id)
  }, [animated, ready])

  const shown = animated && ready ? idx : 0

  return (
    <span
      className={`nc-brand-mark nc-brand-mark-frames ${animated ? '' : 'is-static'} ${className}`.trim()}
      title={animated ? `${title} — идёт работа` : title}
      style={{width: size, height: size}}
      aria-label={animated ? `${title} — идёт работа` : title}
      role="img"
    >
      {FRAMES.map((src, i) => (
        <img
          key={src}
          src={src}
          alt=""
          aria-hidden
          draggable={false}
          decoding="async"
          className={i === shown ? 'is-active' : undefined}
        />
      ))}
    </span>
  )
}
