import { useEffect, useRef, type ReactNode } from 'react'
import { Box, Tooltip, Typography } from '@mui/material'
import CheckIcon from '@mui/icons-material/Check'
import CheckRoundedIcon from '@mui/icons-material/CheckRounded'
import CloseRoundedIcon from '@mui/icons-material/CloseRounded'
import SearchIcon from '@mui/icons-material/Search'
import type { JobStatus } from '@/shared/api/types'

const M3_PTS = 48
const STATIC_PTS = 96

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

const STATIC_COOKIE_RADII = Array.from({ length: STATIC_PTS }, (_, i) =>
  M3_SHAPE_FNS[0]((i / STATIC_PTS) * Math.PI * 2),
)
const STATIC_CLOVER_RADII = Array.from({ length: STATIC_PTS }, (_, i) =>
  M3_SHAPE_FNS[1]((i / STATIC_PTS) * Math.PI * 2),
)

function buildSmoothPolarPath(radii: ArrayLike<number>, cx = 50, cy = 50, rot = 0, scale = 1): string {
  const n = radii.length
  const xs = new Float64Array(n)
  const ys = new Float64Array(n)
  for (let i = 0; i < n; i++) {
    const a = (i / n) * Math.PI * 2 + rot
    const r = radii[i] * scale
    xs[i] = cx + r * Math.cos(a)
    ys[i] = cy + r * Math.sin(a)
  }
  let d = `M${xs[0].toFixed(3)},${ys[0].toFixed(3)}`
  for (let i = 0; i < n; i++) {
    const p0 = (i - 1 + n) % n
    const p1 = i
    const p2 = (i + 1) % n
    const p3 = (i + 2) % n
    const c1x = xs[p1] + (xs[p2] - xs[p0]) / 6
    const c1y = ys[p1] + (ys[p2] - ys[p0]) / 6
    const c2x = xs[p2] - (xs[p3] - xs[p1]) / 6
    const c2y = ys[p2] - (ys[p3] - ys[p1]) / 6
    d += `C${c1x.toFixed(3)},${c1y.toFixed(3)} ${c2x.toFixed(3)},${c2y.toFixed(3)} ${xs[p2].toFixed(3)},${ys[p2].toFixed(3)}`
  }
  return d + 'Z'
}

export const M3_COOKIE_PATH = buildSmoothPolarPath(STATIC_COOKIE_RADII, 50, 50, 0, 1.08)
export const M3_CLOVER_PATH = buildSmoothPolarPath(STATIC_CLOVER_RADII, 50, 50, Math.PI / 4, 1.08)
const M3_COOKIE_CLIP_PATH = buildSmoothPolarPath(STATIC_COOKIE_RADII, 0.5, 0.5, 0, 0.0111)
const M3_CLOVER_CLIP_PATH = buildSmoothPolarPath(STATIC_CLOVER_RADII, 0.5, 0.5, Math.PI / 4, 0.0111)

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
    entry.el.setAttribute('d', buildSmoothPolarPath(radiiBuf, 50, 50, rot, 1))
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

export function M3VectorShape({
  kind = 'cookie',
  className,
}: {
  kind?: 'cookie' | 'clover'
  className?: string
}) {
  return (
    <svg
      className={className}
      viewBox="0 0 100 100"
      width="100%"
      height="100%"
      aria-hidden="true"
      style={{ display: 'block', overflow: 'visible' }}
    >
      <path d={kind === 'clover' ? M3_CLOVER_PATH : M3_COOKIE_PATH} fill="currentColor" />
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
        '& .m3-brand-cookie-shape': {
          position: 'absolute',
          inset: 0,
          color: 'var(--md-primary-container)',
          transition: 'transform 460ms cubic-bezier(0.34, 1.4, 0.64, 1)',
        },
        '& > svg:not(.m3-brand-cookie-shape)': { position: 'relative', zIndex: 1 },
      }}
    >
      <M3VectorShape kind="cookie" className="m3-brand-cookie-shape" />
      {icon ?? <SearchIcon sx={{ fontSize: Math.round(size * 0.5) }} />}
    </Box>
  )
}

export function M3DoneCookie({ size = 28 }: { size?: number }) {
  return (
    <Box
      sx={{
        position: 'relative',
        width: size,
        height: size,
        color: 'var(--md-on-ok-container)',
        display: 'grid',
        placeItems: 'center',
        flexShrink: 0,
        animation: 'm3CheckPop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)',
      }}
    >
      <Box sx={{ position: 'absolute', inset: 0, color: 'var(--md-ok-container)' }}>
        <M3VectorShape kind="cookie" />
      </Box>
      <CheckIcon sx={{ position: 'relative', zIndex: 1, fontSize: Math.round(size * 0.55) }} />
    </Box>
  )
}

const WORKER_STATUS_META: Record<
  JobStatus,
  {
    label: string
    compactLabel: string
    tooltip: string
    bg: string
    fg: string
  }
> = {
  pending: {
    label: 'В очереди',
    compactLabel: 'В очереди',
    tooltip: 'Файл ожидает обработки воркером',
    bg: 'var(--md-secondary-container)',
    fg: 'var(--md-on-secondary-container)',
  },
  acquired: {
    label: 'Обработка',
    compactLabel: 'Обработка',
    tooltip: 'Воркер обрабатывает файл: извлечение текста, EXIF и авто-тегов',
    bg: 'var(--md-tertiary-container)',
    fg: 'var(--md-on-tertiary-container)',
  },
  done: {
    label: 'Проиндексирован',
    compactLabel: 'Готов',
    tooltip: 'Файл обработан и проиндексирован воркером',
    bg: 'var(--md-ok-container)',
    fg: 'var(--md-on-ok-container)',
  },
  failed: {
    label: 'Ошибка обработки',
    compactLabel: 'Ошибка',
    tooltip: 'Воркер не смог обработать файл',
    bg: 'var(--md-error-container)',
    fg: 'var(--md-on-error-container)',
  },
}

export function M3WorkerStatusBadge({
  status,
  compact = false,
}: {
  status: JobStatus | null | undefined
  compact?: boolean
}) {
  if (!status) return null
  const meta = WORKER_STATUS_META[status]
  if (!meta) return null

  const isRunning = status === 'acquired'
  const isPending = status === 'pending'
  const isDone = status === 'done'
  const isFailed = status === 'failed'

  return (
    <Tooltip title={meta.tooltip} placement="top">
      <Box
        key={status}
        component="span"
        sx={{
          position: 'relative',
          overflow: 'hidden',
          display: 'inline-flex',
          alignItems: 'center',
          gap: compact ? '5px' : '6px',
          px: compact ? '9px' : '11px',
          py: compact ? '2.5px' : '3.5px',
          borderRadius: '9999px',
          bgcolor: meta.bg,
          color: meta.fg,
          fontSize: compact ? '0.72rem' : '0.75rem',
          fontWeight: 500,
          lineHeight: 1.3,
          whiteSpace: 'nowrap',
          userSelect: 'none',
          flexShrink: 0,
          animation: isDone
            ? 'm3BadgePop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)'
            : isFailed
              ? 'm3ErrShake 320ms ease'
              : 'm3ToastUp 200ms cubic-bezier(0.2, 0, 0, 1)',
          ...(isRunning
            ? {
                '&::after': {
                  content: '""',
                  position: 'absolute',
                  inset: 0,
                  width: '48%',
                  background:
                    'linear-gradient(110deg, transparent 0%, rgba(255, 255, 255, 0.28) 50%, transparent 100%)',
                  animation: 'm3BadgeShimmer 2.1s cubic-bezier(0.4, 0, 0.2, 1) infinite',
                  pointerEvents: 'none',
                },
              }
            : {}),
        }}
      >
        {isRunning && <M3MorphLoader size={compact ? 12 : 13} />}
        {isPending && (
          <Box
            component="span"
            sx={{
              width: 7,
              height: 7,
              borderRadius: '50%',
              bgcolor: 'currentColor',
              flexShrink: 0,
              animation: 'm3PulseDot 1.3s ease-in-out infinite',
            }}
          />
        )}
        {isDone && (
          <CheckRoundedIcon
            sx={{
              fontSize: compact ? 13 : 14,
              flexShrink: 0,
              animation: 'm3CheckPop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)',
            }}
          />
        )}
        {isFailed && <CloseRoundedIcon sx={{ fontSize: compact ? 13 : 14, flexShrink: 0 }} />}
        <Box component="span" sx={{ position: 'relative', zIndex: 1 }}>
          {compact ? meta.compactLabel : meta.label}
        </Box>
      </Box>
    </Tooltip>
  )
}

interface WavyEntry {
  el: SVGPathElement
  width: number
}

const wavyEntries = new Set<WavyEntry>()
let wavyRaf = 0

function buildWavyPath(width: number, phase: number): string {
  const pad = 3
  const x0 = pad
  const x1 = Math.max(pad + 1, width - pad)
  const span = x1 - x0
  const steps = Math.max(8, Math.ceil(span / 2))
  const cy = 6
  const amp = 2.1
  const k = (Math.PI * 2) / 26
  let d = ''
  for (let i = 0; i <= steps; i++) {
    const x = x0 + (span * i) / steps
    const y = cy + amp * Math.sin(x * k - phase)
    d += (i === 0 ? 'M' : 'L') + x.toFixed(2) + ',' + y.toFixed(2)
  }
  return d
}

function stepWavy(now: number) {
  const phase = now * 0.0055
  wavyEntries.forEach((entry) => {
    if (entry.width > 6) {
      entry.el.setAttribute('d', buildWavyPath(entry.width, phase))
    }
  })
  if (wavyEntries.size > 0) {
    wavyRaf = requestAnimationFrame(stepWavy)
  } else {
    wavyRaf = 0
  }
}

function registerWavy(entry: WavyEntry) {
  wavyEntries.add(entry)
  if (!wavyRaf) wavyRaf = requestAnimationFrame(stepWavy)
}

function unregisterWavy(entry: WavyEntry) {
  wavyEntries.delete(entry)
  if (wavyEntries.size === 0 && wavyRaf) {
    cancelAnimationFrame(wavyRaf)
    wavyRaf = 0
  }
}

export function M3WavyProgress({ value, done = false }: { value: number; done?: boolean }) {
  const clamped = Math.max(6, Math.min(100, value))
  const boxRef = useRef<HTMLDivElement | null>(null)
  const pathRef = useRef<SVGPathElement | null>(null)

  useEffect(() => {
    if (done) return
    const box = boxRef.current
    const pathEl = pathRef.current
    if (!box || !pathEl) return
    const entry: WavyEntry = { el: pathEl, width: Math.max(12, box.clientWidth) }
    pathEl.setAttribute('d', buildWavyPath(entry.width, performance.now() * 0.0055))
    registerWavy(entry)
    const ro = new ResizeObserver(() => {
      entry.width = Math.max(12, box.clientWidth)
      pathEl.setAttribute('d', buildWavyPath(entry.width, performance.now() * 0.0055))
    })
    ro.observe(box)
    return () => {
      ro.disconnect()
      unregisterWavy(entry)
    }
  }, [done])

  if (done) {
    return (
      <Box sx={{ height: 5, borderRadius: 9999, bgcolor: 'var(--md-surface-container-high)', overflow: 'hidden' }}>
        <Box sx={{ height: '100%', width: '100%', bgcolor: 'var(--md-primary)', borderRadius: 9999 }} />
      </Box>
    )
  }

  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: '6px', height: 12, width: '100%' }}>
      <Box
        ref={boxRef}
        sx={{
          position: 'relative',
          height: 12,
          width: `${clamped}%`,
          flexShrink: 0,
          transition: 'width 320ms ease',
        }}
      >
        <svg
          className="m3-wavy-svg"
          width="100%"
          height="12"
          aria-hidden="true"
          style={{ display: 'block', overflow: 'visible', color: 'var(--md-primary)' }}
        >
          <path
            ref={pathRef}
            d=""
            fill="none"
            stroke="currentColor"
            strokeWidth="4.4"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      </Box>
      {clamped < 98 && (
        <Box
          sx={{
            flex: 1,
            minWidth: 6,
            height: 4.4,
            borderRadius: 9999,
            bgcolor: 'color-mix(in srgb, var(--md-primary) 26%, var(--md-surface-container-high))',
          }}
        />
      )}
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
            color: 'var(--md-secondary-container)',
            animation: 'm3SlowSpin 28s linear infinite',
          }}
        >
          <M3VectorShape kind="cookie" />
        </Box>
        <Box
          sx={{
            position: 'absolute',
            right: -6,
            top: -4,
            width: 20,
            height: 20,
            color: 'var(--md-tertiary-container)',
            animation: 'm3FloatSpin 7s ease-in-out infinite',
          }}
        >
          <M3VectorShape kind="clover" />
        </Box>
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
    const rawRadius = getComputedStyle(active).borderRadius
    const prev = prevRectRef.current
    const parsedPrev = prev ? parseFloat(prev.radius) : 0
    const parsedRaw = parseFloat(rawRadius) || 0
    const explicitRadius = active.dataset.glideRadius
    const restingRadius =
      explicitRadius ?? (kind === 'pill' && parsedPrev > parsedRaw ? prev!.radius : rawRadius)
    const next = {
      left: ar.left - cr.left + container.scrollLeft,
      top: ar.top - cr.top + container.scrollTop,
      width: ar.width,
      height: ar.height,
      radius: restingRadius,
    }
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
    active.classList.add('m3-glide-no-bg-transition')
    if (kind === 'underline') active.style.borderBottomColor = 'transparent'
    else active.style.backgroundColor = 'transparent'

    const squishPx = Math.max(8, Math.round(Math.min(parsedPrev || parsedRaw, 12)))
    const keyframes =
      kind === 'underline'
        ? [
            { left: `${prev.left}px`, top: `${prev.top + prev.height - 3}px`, width: `${prev.width}px`, height: '3px' },
            { left: `${next.left}px`, top: `${next.top + next.height - 3}px`, width: `${next.width}px`, height: '3px' },
          ]
        : [
            { left: `${prev.left}px`, top: `${prev.top}px`, width: `${prev.width}px`, height: `${prev.height}px`, borderRadius: prev.radius },
            {
              left: `${(prev.left + next.left) / 2}px`,
              top: `${(prev.top + next.top) / 2}px`,
              width: `${(prev.width + next.width) / 2}px`,
              height: `${(prev.height + next.height) / 2}px`,
              borderRadius: `${squishPx}px`,
              offset: 0.42,
            },
            { left: `${next.left}px`, top: `${next.top}px`, width: `${next.width}px`, height: `${next.height}px`, borderRadius: next.radius },
          ]

    const anim = ghost.animate(keyframes, {
      duration: 280,
      easing: 'cubic-bezier(0.22, 1.1, 0.36, 1)',
      fill: 'forwards',
    })

    const finish = () => {
      active.classList.add('m3-glide-no-bg-transition')
      active.style.backgroundColor = prevBg
      active.style.borderBottomColor = prevBorder
      void active.offsetWidth
      ghost.remove()
      requestAnimationFrame(() => {
        active.classList.remove('m3-glide-no-bg-transition')
      })
    }

    anim.onfinish = finish
    anim.oncancel = finish
  }, [activeKey, kind])

  return containerRef
}
