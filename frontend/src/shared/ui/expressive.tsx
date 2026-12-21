import { useEffect, useRef, type ReactNode } from 'react'
import { Box, Typography } from '@mui/material'
import CheckIcon from '@mui/icons-material/Check'
import SearchIcon from '@mui/icons-material/Search'

const M3_PTS = 64

const M3_SHAPE_FNS: Array<(a: number) => number> = [
  (a) => 39 + 5.6 * Math.cos(8 * a),
  (a) => 33.5 + 11.2 * Math.cos(4 * a),
  (a) => 39.5 + 5.2 * Math.cos(12 * a),
  (a) => 34.5 + 10.5 * Math.cos(2 * a),
  (a) => 36 + 8.5 * Math.cos(6 * a),
  (a) => 35.5 + 8.8 * Math.cos(3 * a - Math.PI / 2),
  (a) => 38 + 6.2 * Math.cos(4 * a + Math.PI / 4),
]

const M3_RADII = M3_SHAPE_FNS.map((fn) =>
  Array.from({ length: M3_PTS }, (_, i) => fn((i / M3_PTS) * Math.PI * 2)),
)

function buildPolarPath(radii: ArrayLike<number>, cx = 50, cy = 50, rot = 0, scale = 1): string {
  let d = ''
  for (let i = 0; i < M3_PTS; i++) {
    const a = (i / M3_PTS) * Math.PI * 2 + rot
    const r = radii[i] * scale
    const x = (cx + r * Math.cos(a)).toFixed(3)
    const y = (cy + r * Math.sin(a)).toFixed(3)
    d += (i === 0 ? 'M' : 'L') + x + ',' + y
  }
  return d + 'Z'
}

export const M3_COOKIE_PATH = buildPolarPath(M3_RADII[0])
const M3_COOKIE_CLIP_PATH = buildPolarPath(M3_RADII[0], 0.5, 0.5, 0, 0.0111)
const M3_CLOVER_CLIP_PATH = buildPolarPath(M3_RADII[1], 0.5, 0.5, Math.PI / 4, 0.0111)

function easeOutBack(t: number): number {
  const c1 = 1.70158
  const c3 = c1 + 1
  return 1 + c3 * Math.pow(t - 1, 3) + c1 * Math.pow(t - 1, 2)
}

interface MorphEntry {
  el: SVGPathElement
  phase: number
}

const morphEntries = new Set<MorphEntry>()
let morphRaf = 0
let globalPhaseOffset = 0
const radiiBuf = new Float32Array(M3_PTS)

function stepMorph(now: number) {
  const stepMs = 820
  morphEntries.forEach((entry) => {
    const total = now / stepMs + entry.phase + globalPhaseOffset
    const idx = ((Math.floor(total) % M3_RADII.length) + M3_RADII.length) % M3_RADII.length
    const next = (idx + 1) % M3_RADII.length
    const frac = total - Math.floor(total)
    const t = frac < 0.34 ? 0 : easeOutBack(Math.min(1, (frac - 0.34) / 0.66))
    const a = M3_RADII[idx]
    const b = M3_RADII[next]
    for (let i = 0; i < M3_PTS; i++) radiiBuf[i] = a[i] + (b[i] - a[i]) * t
    const rot = now * 0.00135 + entry.phase * 0.9
    entry.el.setAttribute('d', buildPolarPath(radiiBuf, 50, 50, rot, 1))
  })
  if (morphEntries.size > 0) {
    morphRaf = requestAnimationFrame(stepMorph)
  } else {
    morphRaf = 0
  }
}

function registerMorph(entry: MorphEntry) {
  morphEntries.add(entry)
  if (!morphRaf) morphRaf = requestAnimationFrame(stepMorph)
}

function unregisterMorph(entry: MorphEntry) {
  morphEntries.delete(entry)
  if (morphEntries.size === 0 && morphRaf) {
    cancelAnimationFrame(morphRaf)
    morphRaf = 0
  }
}

export function bumpM3MorphPhase() {
  globalPhaseOffset += 1
}

export function M3ClipDefs() {
  return (
    <svg width={0} height={0} style={{ position: 'absolute', pointerEvents: 'none' }} aria-hidden="true">
      <defs>
        <clipPath id="m3-cookie-clip" clipPathUnits="objectBoundingBox">
          <path d={M3_COOKIE_CLIP_PATH} />
        </clipPath>
        <clipPath id="m3-clover-clip" clipPathUnits="objectBoundingBox">
          <path d={M3_CLOVER_CLIP_PATH} />
        </clipPath>
      </defs>
    </svg>
  )
}

export function M3MorphLoader({
  size = 16,
  phase = 0,
  contained = false,
  onClick,
  title,
}: {
  size?: number
  phase?: number
  contained?: boolean
  onClick?: () => void
  title?: string
}) {
  const pathRef = useRef<SVGPathElement | null>(null)

  useEffect(() => {
    const el = pathRef.current
    if (!el) return
    const entry: MorphEntry = { el, phase }
    registerMorph(entry)
    return () => unregisterMorph(entry)
  }, [phase])

  const svg = (
    <svg
      className="m3-morph"
      width={size}
      height={size}
      viewBox="0 0 100 100"
      aria-hidden="true"
      style={{ display: 'inline-block', flexShrink: 0, verticalAlign: 'middle' }}
    >
      <path ref={pathRef} d={M3_COOKIE_PATH} fill="currentColor" />
    </svg>
  )

  if (!contained) return svg

  const boxSize = Math.round(size * 1.78)
  return (
    <Box
      onClick={onClick}
      title={title}
      sx={{
        width: boxSize,
        height: boxSize,
        borderRadius: `${Math.round(boxSize / 2)}px`,
        bgcolor: 'var(--md-primary-container)',
        color: 'var(--md-on-primary-container)',
        display: 'grid',
        placeItems: 'center',
        flexShrink: 0,
        cursor: onClick ? 'pointer' : 'default',
        transition:
          'transform 260ms cubic-bezier(0.34, 1.4, 0.64, 1), border-radius 220ms cubic-bezier(0.2, 0, 0, 1)',
        ...(onClick
          ? {
              '&:hover': { transform: 'scale(1.07)', borderRadius: '14px' },
              '&:active': { transform: 'scale(0.93)' },
            }
          : {}),
      }}
    >
      {svg}
    </Box>
  )
}

export function M3CookieBrand({ size = 38, icon }: { size?: number; icon?: ReactNode }) {
  return (
    <Box
      className="m3-brand-cookie"
      sx={{
        width: size,
        height: size,
        position: 'relative',
        color: 'var(--md-on-primary-container)',
        display: 'grid',
        placeItems: 'center',
        flexShrink: 0,
        '&::before': {
          content: '""',
          position: 'absolute',
          inset: 0,
          bgcolor: 'var(--md-primary-container)',
          clipPath: 'url(#m3-cookie-clip)',
          transition: 'transform 460ms cubic-bezier(0.34, 1.4, 0.64, 1)',
        },
        '& > svg': { position: 'relative', zIndex: 1 },
      }}
    >
      {icon ?? <SearchIcon sx={{ fontSize: Math.round(size * 0.5) }} />}
    </Box>
  )
}

export function M3DoneCookie({ size = 28 }: { size?: number }) {
  return (
    <Box
      sx={{
        width: size,
        height: size,
        bgcolor: 'var(--md-ok-container)',
        color: 'var(--md-on-ok-container)',
        clipPath: 'url(#m3-cookie-clip)',
        display: 'grid',
        placeItems: 'center',
        flexShrink: 0,
        animation: 'm3CheckPop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)',
      }}
    >
      <CheckIcon sx={{ fontSize: Math.round(size * 0.55) }} />
    </Box>
  )
}

export function M3WavyProgress({ value, done = false }: { value: number; done?: boolean }) {
  const clamped = Math.max(4, Math.min(100, value))
  if (done) {
    return (
      <Box sx={{ height: 6, borderRadius: 9999, bgcolor: 'var(--md-surface-container-high)', overflow: 'hidden' }}>
        <Box sx={{ height: '100%', width: '100%', bgcolor: 'var(--md-primary)', borderRadius: 9999 }} />
      </Box>
    )
  }
  return (
    <Box sx={{ position: 'relative', height: 10, width: '100%', display: 'flex', alignItems: 'center' }}>
      <Box
        sx={{
          position: 'absolute',
          left: 0,
          right: 0,
          height: 4,
          borderRadius: 9999,
          bgcolor: 'var(--md-surface-container-high)',
        }}
      />
      <Box sx={{ position: 'relative', height: 10, width: `${clamped}%`, overflow: 'hidden', zIndex: 1, transition: 'width 320ms ease' }}>
        <svg
          className="m3-wavy-svg"
          viewBox="0 0 240 10"
          preserveAspectRatio="none"
          aria-hidden="true"
          style={{
            display: 'block',
            width: 240,
            height: 10,
            color: 'var(--md-primary)',
            animation: 'm3WaveSlide 1.1s linear infinite',
          }}
        >
          <path
            d="M0 5 Q6 1 12 5 T24 5 T36 5 T48 5 T60 5 T72 5 T84 5 T96 5 T108 5 T120 5 T132 5 T144 5 T156 5 T168 5 T180 5 T192 5 T204 5 T216 5 T228 5 T240 5"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.6"
            strokeLinecap="round"
          />
        </svg>
      </Box>
    </Box>
  )
}

export function M3EmptyEmblem({
  icon,
  title,
  description,
  action,
}: {
  icon: ReactNode
  title: string
  description?: string
  action?: ReactNode
}) {
  return (
    <Box
      sx={{
        py: 6,
        px: 3,
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 1.25,
        textAlign: 'center',
      }}
    >
      <Box sx={{ position: 'relative', width: 64, height: 64, display: 'grid', placeItems: 'center', mb: 0.5 }}>
        <Box
          sx={{
            position: 'absolute',
            inset: 0,
            bgcolor: 'var(--md-secondary-container)',
            clipPath: 'url(#m3-cookie-clip)',
            animation: 'm3SlowSpin 28s linear infinite',
          }}
        />
        <Box
          sx={{
            position: 'absolute',
            right: -6,
            top: -4,
            width: 20,
            height: 20,
            bgcolor: 'var(--md-tertiary-container)',
            clipPath: 'url(#m3-clover-clip)',
            animation: 'm3FloatSpin 7s ease-in-out infinite',
          }}
        />
        <Box sx={{ position: 'relative', zIndex: 1, color: 'var(--md-on-secondary-container)', display: 'grid', placeItems: 'center' }}>
          {icon}
        </Box>
      </Box>
      <Typography sx={{ fontSize: '0.94rem', fontWeight: 500, color: 'text.primary' }}>{title}</Typography>
      {description && (
        <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-muted)', maxWidth: 320 }}>
          {description}
        </Typography>
      )}
      {action && <Box sx={{ mt: 1 }}>{action}</Box>}
    </Box>
  )
}

export function useTabGlide(activeKey: string | number | null | undefined, kind: 'pill' | 'underline' = 'pill') {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const prevRectRef = useRef<{ left: number; top: number; width: number; height: number; radius: string } | null>(null)
  const prevKeyRef = useRef<string | number | null | undefined>(activeKey)

  useEffect(() => {
    const container = containerRef.current
    if (!container) return
    const active = container.querySelector<HTMLElement>('[data-glide-active="true"]')
    if (!active) {
      prevRectRef.current = null
      prevKeyRef.current = activeKey
      return
    }
    const cr = container.getBoundingClientRect()
    const ar = active.getBoundingClientRect()
    const next = {
      left: ar.left - cr.left + container.scrollLeft,
      top: ar.top - cr.top + container.scrollTop,
      width: ar.width,
      height: ar.height,
      radius: getComputedStyle(active).borderRadius,
    }
    const prev = prevRectRef.current
    const changed = prevKeyRef.current !== activeKey
    prevRectRef.current = next
    prevKeyRef.current = activeKey

    if (!changed || !prev) return
    if (Math.abs(prev.left - next.left) < 1 && Math.abs(prev.top - next.top) < 1 && Math.abs(prev.width - next.width) < 1) {
      return
    }

    container.querySelectorAll('.m3-tab-glide').forEach((el) => el.remove())
    const ghost = document.createElement('span')
    ghost.className = 'm3-tab-glide'
    ghost.style.position = 'absolute'
    ghost.style.pointerEvents = 'none'
    ghost.style.zIndex = kind === 'underline' ? '2' : '0'
    ghost.style.background = kind === 'underline' ? 'var(--md-primary)' : 'var(--md-secondary-container)'
    if (kind === 'underline') ghost.style.borderRadius = '3px 3px 0 0'
    container.insertBefore(ghost, container.firstChild)

    const prevBg = active.style.backgroundColor
    const prevBorder = active.style.borderBottomColor
    active.style.transition = 'none'
    if (kind === 'underline') active.style.borderBottomColor = 'transparent'
    else active.style.backgroundColor = 'transparent'

    const fromStyle =
      kind === 'underline'
        ? { left: `${prev.left}px`, top: `${prev.top + prev.height - 3}px`, width: `${prev.width}px`, height: '3px' }
        : { left: `${prev.left}px`, top: `${prev.top}px`, width: `${prev.width}px`, height: `${prev.height}px`, borderRadius: prev.radius }
    const toStyle =
      kind === 'underline'
        ? { left: `${next.left}px`, top: `${next.top + next.height - 3}px`, width: `${next.width}px`, height: '3px' }
        : { left: `${next.left}px`, top: `${next.top}px`, width: `${next.width}px`, height: `${next.height}px`, borderRadius: next.radius }

    const anim = ghost.animate([fromStyle, toStyle], {
      duration: 260,
      easing: 'cubic-bezier(0.22, 1.12, 0.36, 1)',
      fill: 'forwards',
    })

    const finish = () => {
      active.style.transition = 'none'
      active.style.backgroundColor = prevBg
      active.style.borderBottomColor = prevBorder
      void active.offsetWidth
      ghost.remove()
      requestAnimationFrame(() => {
        active.style.transition = ''
      })
    }

    anim.onfinish = finish
    anim.oncancel = finish
  }, [activeKey, kind])

  return containerRef
}
