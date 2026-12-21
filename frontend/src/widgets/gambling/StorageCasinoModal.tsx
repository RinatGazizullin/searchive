import { useCallback, useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  Box,
  Button,
  ButtonBase,
  Chip,
  Dialog,
  IconButton,
  Portal,
  Typography,
} from '@mui/material'
import CasinoOutlinedIcon from '@mui/icons-material/CasinoOutlined'
import CloseIcon from '@mui/icons-material/Close'
import ShuffleRoundedIcon from '@mui/icons-material/ShuffleRounded'
import WarningAmberRoundedIcon from '@mui/icons-material/WarningAmberRounded'
import { useNavigate } from 'react-router'
import { meApi } from '@/shared/api/endpoints'
import { errorMessage, setUnauthorizedSuppressed } from '@/shared/api/client'
import { useAuthStore } from '@/app/store/auth'
import { useUiStore } from '@/app/store/ui'
import { M3DoneCookie, M3VectorShape, bumpM3MorphPhase } from '@/shared/ui/expressive'
import { toast } from '@/shared/ui/toast'
import { formatBytes } from '@/shared/lib/format'

interface SlotSymbol {
  id: number
  glyph: string
  label: string
  multiplier: string
  isBomb?: boolean
}

const SLOT_SYMBOLS: SlotSymbol[] = [
  { id: 0, glyph: '🍒', label: 'Вишня', multiplier: '1.2×' },
  { id: 1, glyph: '🍋', label: 'Лимон', multiplier: '1.3×' },
  { id: 2, glyph: '🍀', label: 'Клевер', multiplier: '1.5×' },
  { id: 3, glyph: '🔔', label: 'Колокол', multiplier: '1.75×' },
  { id: 4, glyph: '💎', label: 'Алмаз', multiplier: '2×' },
  { id: 5, glyph: '7️⃣', label: 'Семёрка', multiplier: '3×' },
  { id: 6, glyph: '💣', label: 'Бомба', multiplier: '0.5×', isBomb: true },
]

// Authentic European roulette wheel pocket sequence (37 pockets: 0..36)
const ROULETTE_ORDER = [
  0, 32, 15, 19, 4, 21, 2, 25, 17, 34, 6, 27, 13, 36, 11, 30, 8, 23, 10, 5, 24, 16, 33, 1, 20, 14, 31, 9, 22, 18, 29,
  7, 28, 12, 35, 3, 26,
]

const RED_NUMBERS = new Set([1, 3, 5, 7, 9, 12, 14, 16, 18, 19, 21, 23, 25, 27, 30, 32, 34, 36])

function pocketColor(n: number): 'green' | 'red' | 'black' {
  if (n === 0) return 'green'
  return RED_NUMBERS.has(n) ? 'red' : 'black'
}

type Stage =
  | 'slot-idle'
  | 'slot-spinning'
  | 'slot-won'
  | 'slot-bomb'
  | 'slot-lost-intro'
  | 'roulette-pick'
  | 'roulette-spinning'
  | 'roulette-survived'
  | 'roulette-banned'

const CELL_HEIGHT = 92
const SPIN_CYCLES = 4

function SlotReel({
  targetSymbol,
  spinId,
  spinning,
  delayMs,
  tone,
}: {
  targetSymbol: number
  spinId: number
  spinning: boolean
  delayMs: number
  tone: 'idle' | 'win' | 'bomb'
}) {
  const [offsetIndex, setOffsetIndex] = useState(targetSymbol)
  const [animate, setAnimate] = useState(false)

  // Build strip of repeating symbols so smooth vertical spin works cleanly
  const stripLength = SLOT_SYMBOLS.length * (SPIN_CYCLES + 2)
  const strip = Array.from({ length: stripLength }, (_, i) => SLOT_SYMBOLS[i % SLOT_SYMBOLS.length])

  useEffect(() => {
    if (spinId === 0) {
      setAnimate(false)
      setOffsetIndex(targetSymbol)
      return
    }
    if (spinning) {
      setAnimate(false)
      const startIdx = targetSymbol % SLOT_SYMBOLS.length
      setOffsetIndex(startIdx)
      const raf = requestAnimationFrame(() => {
        requestAnimationFrame(() => {
          setAnimate(true)
          setOffsetIndex(SLOT_SYMBOLS.length * SPIN_CYCLES + targetSymbol)
        })
      })
      return () => cancelAnimationFrame(raf)
    }
  }, [spinId, spinning, targetSymbol])

  return (
    <Box
      sx={{
        position: 'relative',
        flex: 1,
        height: CELL_HEIGHT,
        borderRadius: '18px',
        overflow: 'hidden',
        bgcolor:
          tone === 'win'
            ? 'var(--md-ok-container)'
            : tone === 'bomb'
              ? 'var(--md-error-container)'
              : 'var(--md-surface)',
        border: '2px solid',
        borderColor:
          tone === 'win'
            ? 'var(--md-on-ok-container)'
            : tone === 'bomb'
              ? 'var(--md-error)'
              : 'var(--md-outline-variant)',
        boxShadow:
          tone === 'win'
            ? '0 0 0 3px color-mix(in srgb, var(--md-ok-container) 65%, transparent)'
            : tone === 'bomb'
              ? '0 0 0 3px color-mix(in srgb, var(--md-error-container) 75%, transparent)'
              : 'inset 0 6px 14px rgba(0,0,0,0.08), inset 0 -6px 14px rgba(0,0,0,0.08)',
        transition: 'border-color 260ms ease, background-color 260ms ease, box-shadow 260ms ease',
      }}
    >
      <Box
        sx={{
          display: 'flex',
          flexDirection: 'column',
          transform: `translateY(-${offsetIndex * CELL_HEIGHT}px)`,
          transition: animate
            ? `transform ${1350 + delayMs}ms cubic-bezier(0.14, 0.92, 0.24, 1.02)`
            : 'none',
          willChange: animate ? 'transform' : 'auto',
        }}
      >
        {strip.map((sym, idx) => (
          <Box
            key={idx}
            sx={{
              height: CELL_HEIGHT,
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 0.25,
              flexShrink: 0,
              userSelect: 'none',
            }}
          >
            <Box sx={{ fontSize: '2.35rem', lineHeight: 1 }}>{sym.glyph}</Box>
            <Typography sx={{ fontSize: '0.66rem', fontWeight: 600, color: 'var(--md-on-surface-variant)' }}>
              {sym.label} · {sym.multiplier}
            </Typography>
          </Box>
        ))}
      </Box>
    </Box>
  )
}

function RouletteWheel({
  selectedNumbers,
  targetBall,
  spinning,
  onSpinEnd,
}: {
  selectedNumbers: number[]
  targetBall: number | null
  spinning: boolean
  onSpinEnd: () => void
}) {
  const wheelRef = useRef<SVGGElement | null>(null)
  const ballGroupRef = useRef<SVGGElement | null>(null)
  const ballCircleRef = useRef<SVGCircleElement | null>(null)
  const wheelAngleRef = useRef(0)
  const onSpinEndRef = useRef(onSpinEnd)
  onSpinEndRef.current = onSpinEnd

  const selectedSet = new Set(selectedNumbers)
  const pocketAngle = 360 / ROULETTE_ORDER.length

  useEffect(() => {
    const wheelEl = wheelRef.current
    const ballGroupEl = ballGroupRef.current
    const ballCircleEl = ballCircleRef.current
    if (!wheelEl || !ballGroupEl || !ballCircleEl) return

    let rafId = 0

    if (!spinning || targetBall === null) {
      // Gentle idle drift before spin
      if (targetBall === null) {
        let last = performance.now()
        const idle = (now: number) => {
          const dt = Math.max(0, now - last)
          last = now
          wheelAngleRef.current = (wheelAngleRef.current + dt * 0.012) % 360
          wheelEl.setAttribute('transform', `rotate(${wheelAngleRef.current.toFixed(2)} 160 160)`)
          rafId = requestAnimationFrame(idle)
        }
        rafId = requestAnimationFrame(idle)
        return () => cancelAnimationFrame(rafId)
      }
      return
    }

    const startWheel = wheelAngleRef.current % 360
    const wheelSpins = 3 * 360 + 140
    const endWheel = startWheel + wheelSpins

    // Pocket index of targetBall on the wheel (0 degrees = top / 12 o'clock)
    const idx = ROULETTE_ORDER.indexOf(targetBall)
    const pocketLocalAngle = idx * pocketAngle
    const finalBallAbsolute = endWheel + pocketLocalAngle

    // Ball starts counter-clockwise ~7 full revolutions away so it races past the wheel
    const startBall = finalBallAbsolute - 7 * 360
    const duration = 4500
    const startTime = performance.now()

    const easeOutQuart = (t: number) => 1 - Math.pow(1 - t, 4)
    const easeOutQuint = (t: number) => 1 - Math.pow(1 - t, 5)

    const frame = (now: number) => {
      const t = Math.min(1, (now - startTime) / duration)
      const wAngle = startWheel + wheelSpins * easeOutQuart(t)
      wheelAngleRef.current = wAngle % 360
      wheelEl.setAttribute('transform', `rotate(${wAngle.toFixed(2)} 160 160)`)

      const bAngle = startBall + (finalBallAbsolute - startBall) * easeOutQuint(t)
      ballGroupEl.setAttribute('transform', `rotate(${bAngle.toFixed(2)} 160 160)`)

      // Ball spirals from outer rim (r=134, cy=26) into pocket ring (r=102, cy=58) with subtle bounce
      let radius = 134
      if (t > 0.56) {
        const dropT = Math.min(1, (t - 0.56) / 0.34)
        const baseDrop = 134 - 33 * (1 - Math.pow(1 - dropT, 3))
        const bounce = dropT > 0.72 && t < 0.96 ? Math.abs(Math.sin((t - 0.8) * 32)) * (1 - t) * 26 : 0
        radius = baseDrop + bounce
      }
      ballCircleEl.setAttribute('cy', (160 - radius).toFixed(2))
      ballCircleEl.setAttribute('opacity', '1')

      if (t < 1) {
        rafId = requestAnimationFrame(frame)
      } else {
        onSpinEndRef.current()
      }
    }

    rafId = requestAnimationFrame(frame)
    return () => cancelAnimationFrame(rafId)
  }, [spinning, targetBall, pocketAngle])

  const buildWedge = (index: number, rOuter: number, rInner: number) => {
    const startDeg = index * pocketAngle - pocketAngle / 2 - 90
    const endDeg = startDeg + pocketAngle
    const sr = (startDeg * Math.PI) / 180
    const er = (endDeg * Math.PI) / 180
    const x1 = 160 + rOuter * Math.cos(sr)
    const y1 = 160 + rOuter * Math.sin(sr)
    const x2 = 160 + rOuter * Math.cos(er)
    const y2 = 160 + rOuter * Math.sin(er)
    const x3 = 160 + rInner * Math.cos(er)
    const y3 = 160 + rInner * Math.sin(er)
    const x4 = 160 + rInner * Math.cos(sr)
    const y4 = 160 + rInner * Math.sin(sr)
    return `M${x1.toFixed(2)},${y1.toFixed(2)} A${rOuter},${rOuter} 0 0,1 ${x2.toFixed(2)},${y2.toFixed(2)} L${x3.toFixed(2)},${y3.toFixed(2)} A${rInner},${rInner} 0 0,0 ${x4.toFixed(2)},${y4.toFixed(2)} Z`
  }

  return (
    <Box sx={{ position: 'relative', width: 280, height: 280, mx: 'auto', flexShrink: 0 }}>
      <svg viewBox="0 0 320 320" width="100%" height="100%" style={{ display: 'block', overflow: 'visible' }}>
        <defs>
          <radialGradient id="rouletteRim" cx="50%" cy="50%" r="50%">
            <stop offset="76%" stopColor="#3B2314" />
            <stop offset="92%" stopColor="#6B3E22" />
            <stop offset="100%" stopColor="#26160C" />
          </radialGradient>
          <radialGradient id="rouletteCenter" cx="40%" cy="35%" r="65%">
            <stop offset="0%" stopColor="#F5D799" />
            <stop offset="55%" stopColor="#C99A3B" />
            <stop offset="100%" stopColor="#6D4C14" />
          </radialGradient>
        </defs>

        {/* Outer wooden rim & ball track */}
        <circle cx="160" cy="160" r="154" fill="url(#rouletteRim)" stroke="#C99A3B" strokeWidth="3" />
        <circle cx="160" cy="160" r="138" fill="none" stroke="rgba(255,255,255,0.14)" strokeWidth="1.5" />

        {/* Rotating wheel */}
        <g ref={wheelRef}>
          {ROULETTE_ORDER.map((num, idx) => {
            const col = pocketColor(num)
            const isChosen = selectedSet.has(num)
            const fill =
              col === 'green' ? '#1E8E4E' : col === 'red' ? '#C62828' : '#181A1F'
            const labelDeg = idx * pocketAngle
            return (
              <g key={num}>
                <path
                  d={buildWedge(idx, 128, 76)}
                  fill={fill}
                  stroke={isChosen ? '#FFD54F' : 'rgba(255,255,255,0.28)'}
                  strokeWidth={isChosen ? 2.2 : 0.8}
                />
                {isChosen && (
                  <path
                    d={buildWedge(idx, 128, 118)}
                    fill="rgba(255, 213, 79, 0.45)"
                  />
                )}
                <g transform={`rotate(${labelDeg.toFixed(2)} 160 160)`}>
                  <text
                    x="160"
                    y="45"
                    textAnchor="middle"
                    fill={isChosen ? '#FFF8E1' : '#FFFFFF'}
                    fontSize="8.5"
                    fontWeight={isChosen ? '800' : '600'}
                    fontFamily="Inter, sans-serif"
                  >
                    {num}
                  </text>
                </g>
              </g>
            )
          })}

          {/* Inner turret & golden spokes */}
          <circle cx="160" cy="160" r="76" fill="#231811" stroke="#C99A3B" strokeWidth="2.5" />
          <line x1="160" y1="92" x2="160" y2="228" stroke="#C99A3B" strokeWidth="3.5" strokeLinecap="round" />
          <line x1="92" y1="160" x2="228" y2="160" stroke="#C99A3B" strokeWidth="3.5" strokeLinecap="round" />
          <circle cx="160" cy="160" r="32" fill="url(#rouletteCenter)" stroke="#FFF3C4" strokeWidth="2" />
        </g>

        {/* Orbiting ivory roulette ball */}
        <g ref={ballGroupRef}>
          <circle
            ref={ballCircleRef}
            cx="160"
            cy="26"
            r="6.2"
            fill="#FFFFFF"
            stroke="#CBD5E1"
            strokeWidth="1.2"
            opacity={targetBall === null ? 0 : 1}
          />
        </g>

        {/* Center badge showing landed number */}
        {!spinning && targetBall !== null && (
          <g>
            <circle
              cx="160"
              cy="160"
              r="26"
              fill={
                pocketColor(targetBall) === 'green'
                  ? '#1E8E4E'
                  : pocketColor(targetBall) === 'red'
                    ? '#C62828'
                    : '#181A1F'
              }
              stroke="#FFD54F"
              strokeWidth="2.5"
            />
            <text
              x="160"
              y="167"
              textAnchor="middle"
              fill="#FFFFFF"
              fontSize="20"
              fontWeight="800"
              fontFamily="Plus Jakarta Sans, Inter, sans-serif"
            >
              {targetBall}
            </text>
          </g>
        )}
      </svg>
    </Box>
  )
}

export function GambleBanSplash() {
  const splash = useUiStore((s) => s.gambleBanSplash)
  const setGambleBanSplash = useUiStore((s) => s.setGambleBanSplash)
  const logout = useAuthStore((s) => s.logout)
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  if (!splash) return null

  const handleAcceptBan = () => {
    setGambleBanSplash(null)
    setUnauthorizedSuppressed(false)
    void logout().finally(() => {
      queryClient.clear()
      navigate('/login', { replace: true })
    })
  }

  return (
    <Portal>
      <Box
        sx={{
          position: 'fixed',
          inset: 0,
          zIndex: 9999,
          overflow: 'hidden',
          background:
            'radial-gradient(circle at center, rgba(175, 22, 22, 0.96) 0%, rgba(24, 5, 8, 0.99) 70%)',
          backdropFilter: 'blur(16px)',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          textAlign: 'center',
          p: 3,
          gap: 2.5,
          animation: 'm3BanShake 520ms cubic-bezier(0.36, 0.07, 0.19, 0.97)',
        }}
      >
        {/* Pulsing crimson halo */}
        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            width: 520,
            height: 520,
            borderRadius: '50%',
            background: 'radial-gradient(circle, rgba(255, 72, 72, 0.42) 0%, transparent 70%)',
            animation: 'm3BanPulse 2.2s ease-in-out infinite',
            pointerEvents: 'none',
          }}
        />

        {/* Giant spinning background stars */}
        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            left: -120,
            top: -120,
            width: 340,
            height: 340,
            color: '#F2B8B5',
            opacity: 0.14,
            animation: 'm3SlowSpin 32s linear infinite',
            pointerEvents: 'none',
          }}
        >
          <M3VectorShape kind="cookie" />
        </Box>
        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            right: -140,
            bottom: -140,
            width: 400,
            height: 400,
            color: '#FFD54F',
            opacity: 0.12,
            animation: 'm3SlowSpinRev 40s linear infinite',
            pointerEvents: 'none',
          }}
        >
          <M3VectorShape kind="clover" />
        </Box>

        {/* Fatal pocket badge */}
        <Box
          sx={{
            position: 'relative',
            zIndex: 1,
            width: 124,
            height: 124,
            display: 'grid',
            placeItems: 'center',
            animation: 'm3BanSlam 520ms cubic-bezier(0.22, 1.15, 0.36, 1) both',
          }}
        >
          <Box
            sx={{
              position: 'absolute',
              inset: 0,
              color: '#F2B8B5',
              opacity: 0.32,
              animation: 'm3SlowSpin 14s linear infinite',
            }}
          >
            <M3VectorShape kind="cookie" />
          </Box>
          <Box
            sx={{
              position: 'relative',
              zIndex: 1,
              width: 78,
              height: 78,
              borderRadius: '50%',
              bgcolor: RED_NUMBERS.has(splash.ball) ? '#C62828' : '#181A1F',
              border: '3px solid #FFD54F',
              display: 'grid',
              placeItems: 'center',
              boxShadow: '0 0 32px rgba(255, 213, 79, 0.45)',
            }}
          >
            <Typography
              sx={{
                fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                fontSize: '2.25rem',
                fontWeight: 900,
                color: '#FFFFFF',
                lineHeight: 1,
              }}
            >
              {splash.ball}
            </Typography>
          </Box>
        </Box>

        <Typography
          sx={{
            position: 'relative',
            zIndex: 1,
            fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
            fontSize: { xs: '2.8rem', sm: '4.75rem' },
            fontWeight: 900,
            letterSpacing: '-0.03em',
            color: '#FFFFFF',
            textShadow: '0 10px 42px rgba(0, 0, 0, 0.65)',
            lineHeight: 1.05,
            animation: 'm3BanSlam 600ms cubic-bezier(0.22, 1.2, 0.36, 1) 80ms both',
          }}
        >
          Ебать ты лох
        </Typography>

        <Typography
          sx={{
            position: 'relative',
            zIndex: 1,
            fontSize: '1.08rem',
            color: 'rgba(255, 232, 232, 0.92)',
            maxWidth: 480,
            animation: 'm3ToastUp 360ms cubic-bezier(0.2, 0, 0, 1) 240ms both',
          }}
        >
          Шарик попал точно в твоё число ({splash.ball}). Аккаунт заблокирован, все сессии завершены.
        </Typography>

        <Button
          variant="contained"
          size="large"
          onClick={handleAcceptBan}
          sx={{
            position: 'relative',
            zIndex: 1,
            mt: 1.5,
            height: 54,
            px: 4.5,
            borderRadius: '20px',
            bgcolor: '#FFFFFF',
            color: '#7F1D1D',
            fontWeight: 800,
            fontSize: '1rem',
            boxShadow: '0 8px 28px rgba(0, 0, 0, 0.35)',
            animation: 'm3ToastUp 360ms cubic-bezier(0.2, 0, 0, 1) 360ms both',
            '&:hover': { bgcolor: '#FEE2E2', transform: 'scale(1.04)' },
            '&:active': { transform: 'scale(0.96)' },
          }}
        >
          Принять судьбу
        </Button>
      </Box>
    </Portal>
  )
}

export default function StorageCasinoModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const queryClient = useQueryClient()
  const setGambleBanSplash = useUiStore((s) => s.setGambleBanSplash)

  const [stage, setStage] = useState<Stage>('slot-idle')
  const [reels, setReels] = useState<[number, number, number]>([4, 2, 5])
  const [spinId, setSpinId] = useState(0)
  const [slotMeta, setSlotMeta] = useState<{ multiplier: number; prevCap: number; newCap: number } | null>(null)
  const [selectedNumbers, setSelectedNumbers] = useState<number[]>([])
  const [rouletteBall, setRouletteBall] = useState<number | null>(null)
  const [rouletteHit, setRouletteHit] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const timersRef = useRef<number[]>([])
  const rouletteResultRef = useRef<{ ball: number; hit: boolean } | null>(null)

  const clearTimers = useCallback(() => {
    for (const t of timersRef.current) window.clearTimeout(t)
    timersRef.current = []
  }, [])

  useEffect(() => clearTimers, [clearTimers])

  useEffect(() => {
    if (open) {
      clearTimers()
      setStage('slot-idle')
      setReels([4, 2, 5])
      setSpinId(0)
      setSlotMeta(null)
      setSelectedNumbers([])
      setRouletteBall(null)
      setRouletteHit(false)
      setError(null)
    }
  }, [open, clearTimers])

  const lockedInRoulette =
    stage === 'slot-spinning' ||
    stage === 'slot-lost-intro' ||
    stage === 'roulette-pick' ||
    stage === 'roulette-spinning' ||
    stage === 'roulette-banned'

  const handleRequestClose = () => {
    if (lockedInRoulette) return
    onClose()
  }

  const handleSpinSlot = async () => {
    setError(null)
    setStage('slot-spinning')
    bumpM3MorphPhase()
    try {
      const res = await meApi.gambleSlot()
      setReels(res.reels)
      setSlotMeta({
        multiplier: res.multiplier,
        prevCap: res.previous_capacity,
        newCap: res.new_capacity,
      })
      setSpinId((id) => id + 1)

      // Wait for all 3 reels to finish their staggered spin (~2.45s)
      const finishTimer = window.setTimeout(() => {
        if (res.outcome === 'win') {
          setStage('slot-won')
          void queryClient.invalidateQueries({ queryKey: ['my-quota'] })
          void queryClient.invalidateQueries({ queryKey: ['quota'] })
          toast(`Выигрыш ${res.multiplier}×! Новая квота: ${formatBytes(res.new_capacity)}`)
        } else if (res.outcome === 'bomb') {
          setStage('slot-bomb')
          void queryClient.invalidateQueries({ queryKey: ['my-quota'] })
          void queryClient.invalidateQueries({ queryKey: ['quota'] })
          toast(`Три бомбы! Квота урезана до ${formatBytes(res.new_capacity)}`, { warn: true })
        } else {
          setStage('slot-lost-intro')
          const toRoulette = window.setTimeout(() => {
            setSelectedNumbers([])
            setRouletteBall(null)
            setRouletteHit(false)
            setStage('roulette-pick')
          }, 1150)
          timersRef.current.push(toRoulette)
        }
      }, 2450)
      timersRef.current.push(finishTimer)
    } catch (e) {
      setError(errorMessage(e))
      setStage('slot-idle')
    }
  }

  const toggleNumber = (num: number) => {
    if (stage !== 'roulette-pick') return
    setSelectedNumbers((prev) => {
      if (prev.includes(num)) return prev.filter((x) => x !== num)
      if (prev.length >= 5) return prev
      return [...prev, num].sort((a, b) => a - b)
    })
  }

  const pickRandomFive = () => {
    const pool = Array.from({ length: 36 }, (_, i) => i + 1)
    const picked: number[] = []
    while (picked.length < 5) {
      const idx = Math.floor(Math.random() * pool.length)
      picked.push(pool.splice(idx, 1)[0])
    }
    setSelectedNumbers(picked.sort((a, b) => a - b))
  }

  const handleSpinRoulette = async () => {
    if (selectedNumbers.length !== 5) return
    setError(null)
    setUnauthorizedSuppressed(true)
    try {
      const res = await meApi.gambleRoulette(selectedNumbers)
      if (!res.banned) {
        setUnauthorizedSuppressed(false)
      }
      rouletteResultRef.current = { ball: res.ball, hit: res.hit }
      setRouletteBall(res.ball)
      setRouletteHit(res.hit)
      setStage('roulette-spinning')
    } catch (e) {
      setUnauthorizedSuppressed(false)
      setError(errorMessage(e))
    }
  }

  const handleRouletteFinished = useCallback(() => {
    const latest = rouletteResultRef.current
    const isHit = latest ? latest.hit : rouletteHit
    const landedBall = latest ? latest.ball : rouletteBall
    if (isHit && landedBall !== null) {
      const t = window.setTimeout(() => {
        setStage('roulette-banned')
        onClose()
        setGambleBanSplash({ ball: landedBall })
      }, 450)
      timersRef.current.push(t)
    } else {
      setStage('roulette-survived')
    }
  }, [rouletteHit, rouletteBall, onClose, setGambleBanSplash])

  const showSlot =
    stage === 'slot-idle' ||
    stage === 'slot-spinning' ||
    stage === 'slot-won' ||
    stage === 'slot-bomb' ||
    stage === 'slot-lost-intro'
  const showRoulette =
    stage === 'roulette-pick' || stage === 'roulette-spinning' || stage === 'roulette-survived'

  return (
    <>
      <Dialog
        open={open && stage !== 'roulette-banned'}
        onClose={handleRequestClose}
        maxWidth={showRoulette ? 'md' : 'sm'}
        fullWidth
        slotProps={{
          paper: {
            sx: {
              position: 'relative',
              overflow: 'hidden',
              borderRadius: '28px',
              bgcolor: 'var(--md-surface)',
              border: '1px solid var(--md-outline-variant)',
              p: 0,
            },
          },
        }}
      >
        {/* Decorative spinning Material 3 stars */}
        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            right: -36,
            top: -42,
            width: 150,
            height: 150,
            color: showRoulette ? 'var(--md-error-container)' : 'var(--md-primary-container)',
            opacity: 0.48,
            animation: 'm3SlowSpin 34s linear infinite',
            pointerEvents: 'none',
          }}
        >
          <M3VectorShape kind="cookie" />
        </Box>
        <Box
          aria-hidden="true"
          sx={{
            position: 'absolute',
            left: -26,
            bottom: -30,
            width: 108,
            height: 108,
            color: 'var(--md-tertiary-container)',
            opacity: 0.36,
            animation: 'm3FloatSpin 14s ease-in-out infinite',
            pointerEvents: 'none',
          }}
        >
          <M3VectorShape kind="clover" />
        </Box>

        <Box sx={{ position: 'relative', zIndex: 1, p: { xs: 2.5, sm: 3.25 }, display: 'flex', flexDirection: 'column', gap: 2.25 }}>
          {/* Header */}
          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1.5 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
              <Box
                sx={{
                  width: 44,
                  height: 44,
                  borderRadius: '16px',
                  bgcolor: showRoulette ? 'var(--md-error-container)' : 'var(--md-primary-container)',
                  color: showRoulette ? 'var(--md-on-error-container)' : 'var(--md-on-primary-container)',
                  display: 'grid',
                  placeItems: 'center',
                  flexShrink: 0,
                }}
              >
                {showRoulette ? <WarningAmberRoundedIcon /> : <CasinoOutlinedIcon />}
              </Box>
              <Box>
                <Typography
                  sx={{
                    fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                    fontSize: '1.2rem',
                    fontWeight: 700,
                    letterSpacing: '-0.02em',
                  }}
                >
                  {showRoulette ? 'Рулетка судьбы' : 'Searchive Casino'}
                </Typography>
                <Typography sx={{ fontSize: '0.8rem', color: 'var(--md-on-surface-variant)' }}>
                  {showRoulette
                    ? 'Выбери 5 чисел из 36 (шанс проигрыша 1/3, выживания 2/3) — при попадании аккаунт блокируется'
                    : 'Выбей 3 одинаковых символа для множителя квоты — но берегись трёх бомб (0.5×)'}
                </Typography>
              </Box>
            </Box>
            {!lockedInRoulette && (
              <IconButton onClick={handleRequestClose} aria-label="Закрыть">
                <CloseIcon fontSize="small" />
              </IconButton>
            )}
          </Box>

          {error && (
            <Alert severity="error" sx={{ borderRadius: '14px' }}>
              {error}
            </Alert>
          )}

          {/* STAGE 1: SLOT MACHINE */}
          {showSlot && (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2.25 }}>
              <Box
                sx={{
                  p: 2.25,
                  borderRadius: '24px',
                  bgcolor: 'var(--md-surface-container-low)',
                  border: '1.5px solid var(--md-outline-variant)',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 1.75,
                }}
              >
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'wrap' }}>
                  {SLOT_SYMBOLS.map((sym) => (
                    <Chip
                      key={sym.id}
                      size="small"
                      label={`${sym.glyph} ${sym.multiplier}`}
                      sx={{
                        height: 25,
                        borderRadius: '12px',
                        fontSize: '0.73rem',
                        fontWeight: 600,
                        bgcolor: sym.isBomb ? 'var(--md-error-container)' : 'var(--md-surface)',
                        color: sym.isBomb ? 'var(--md-on-error-container)' : 'var(--md-on-surface)',
                        border: '1px solid',
                        borderColor: sym.isBomb ? 'transparent' : 'var(--md-outline-variant)',
                      }}
                    />
                  ))}
                </Box>

                {/* 3 Reels */}
                <Box
                  sx={{
                    display: 'flex',
                    gap: 1.5,
                    p: 1.5,
                    borderRadius: '20px',
                    bgcolor: 'var(--md-surface-container)',
                    border: '1px solid var(--md-outline-variant)',
                  }}
                >
                  <SlotReel
                    targetSymbol={reels[0]}
                    spinId={spinId}
                    spinning={stage === 'slot-spinning'}
                    delayMs={0}
                    tone={stage === 'slot-won' ? 'win' : stage === 'slot-bomb' ? 'bomb' : 'idle'}
                  />
                  <SlotReel
                    targetSymbol={reels[1]}
                    spinId={spinId}
                    spinning={stage === 'slot-spinning'}
                    delayMs={450}
                    tone={stage === 'slot-won' ? 'win' : stage === 'slot-bomb' ? 'bomb' : 'idle'}
                  />
                  <SlotReel
                    targetSymbol={reels[2]}
                    spinId={spinId}
                    spinning={stage === 'slot-spinning'}
                    delayMs={900}
                    tone={stage === 'slot-won' ? 'win' : stage === 'slot-bomb' ? 'bomb' : 'idle'}
                  />
                </Box>

                {stage === 'slot-won' && slotMeta && (
                  <Box
                    sx={{
                      p: 1.75,
                      borderRadius: '16px',
                      bgcolor: 'var(--md-ok-container)',
                      color: 'var(--md-on-ok-container)',
                      display: 'flex',
                      alignItems: 'center',
                      gap: 1.5,
                      animation: 'm3BadgePop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                    }}
                  >
                    <M3DoneCookie size={32} />
                    <Box>
                      <Typography sx={{ fontSize: '0.96rem', fontWeight: 700 }}>
                        Коэффициент {slotMeta.multiplier}×! Квота: {formatBytes(slotMeta.prevCap)} →{' '}
                        {formatBytes(slotMeta.newCap)}
                      </Typography>
                      <Typography sx={{ fontSize: '0.78rem', opacity: 0.9 }}>
                        Твоя базовая квота уже умножена. Можно остановиться… или крутить дальше.
                      </Typography>
                    </Box>
                  </Box>
                )}

                {stage === 'slot-bomb' && slotMeta && (
                  <Box
                    sx={{
                      p: 1.75,
                      borderRadius: '16px',
                      bgcolor: 'var(--md-error-container)',
                      color: 'var(--md-on-error-container)',
                      display: 'flex',
                      alignItems: 'center',
                      gap: 1.5,
                      animation: 'm3ErrShake 420ms ease',
                    }}
                  >
                    <Box sx={{ fontSize: '2rem', lineHeight: 1 }}>💣</Box>
                    <Box>
                      <Typography sx={{ fontSize: '0.96rem', fontWeight: 700 }}>
                        Бум! Три бомбы (0.5×): {formatBytes(slotMeta.prevCap)} → {formatBytes(slotMeta.newCap)}
                      </Typography>
                      <Typography sx={{ fontSize: '0.78rem', opacity: 0.9 }}>
                        Базовая квота сократилась вдвое. Зато без рулетки!
                      </Typography>
                    </Box>
                  </Box>
                )}

                {stage === 'slot-lost-intro' && (
                  <Box
                    sx={{
                      p: 1.75,
                      borderRadius: '16px',
                      bgcolor: 'var(--md-error-container)',
                      color: 'var(--md-on-error-container)',
                      textAlign: 'center',
                      animation: 'm3ErrShake 360ms ease',
                    }}
                  >
                    <Typography sx={{ fontSize: '0.96rem', fontWeight: 700 }}>
                      Мимо! Переходим к рулетке судьбы…
                    </Typography>
                  </Box>
                )}
              </Box>

              <Box sx={{ display: 'flex', justifyContent: 'flex-end', gap: 1.25 }}>
                {(stage === 'slot-won' || stage === 'slot-bomb') && (
                  <Button
                    variant="outlined"
                    onClick={handleRequestClose}
                    sx={{ borderRadius: '16px', px: 2.5, height: 48 }}
                  >
                    {stage === 'slot-won' ? 'Забрать и выйти' : 'Выйти'}
                  </Button>
                )}
                <Button
                  variant="contained"
                  size="large"
                  disabled={stage === 'slot-spinning' || stage === 'slot-lost-intro'}
                  startIcon={<CasinoOutlinedIcon />}
                  onClick={() => void handleSpinSlot()}
                  sx={{
                    flex: stage === 'slot-won' || stage === 'slot-bomb' ? undefined : 1,
                    height: 50,
                    px: 3.25,
                    borderRadius: '18px',
                    fontSize: '0.96rem',
                    fontWeight: 700,
                    boxShadow: 'none',
                    '&:hover': { boxShadow: 'none', transform: 'translateY(-1px)' },
                    '&:active': { transform: 'scale(0.98)' },
                  }}
                >
                  {stage === 'slot-spinning'
                    ? 'Крутим барабаны…'
                    : stage === 'slot-won' || stage === 'slot-bomb'
                      ? 'Крутить ещё раз'
                      : 'Крутить барабан!'}
                </Button>
              </Box>
            </Box>
          )}

          {/* STAGE 2: ROULETTE OF DOOM */}
          {showRoulette && (
            <Box
              sx={{
                display: 'grid',
                gridTemplateColumns: { xs: '1fr', md: '290px 1fr' },
                gap: 2.5,
                alignItems: 'center',
              }}
            >
              {/* Left: Real spinning European roulette wheel */}
              <Box sx={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 1.25 }}>
                <RouletteWheel
                  selectedNumbers={selectedNumbers}
                  targetBall={rouletteBall}
                  spinning={stage === 'roulette-spinning'}
                  onSpinEnd={handleRouletteFinished}
                />
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75, flexWrap: 'wrap', justifyContent: 'center' }}>
                  <Chip
                    size="small"
                    label="0 — Зеро (сейв)"
                    sx={{
                      height: 24,
                      borderRadius: '12px',
                      fontSize: '0.72rem',
                      fontWeight: 600,
                      bgcolor: '#1E8E4E',
                      color: '#FFFFFF',
                    }}
                  />
                  <Chip
                    size="small"
                    label={`Выбрано: ${selectedNumbers.length} / 5`}
                    sx={{
                      height: 24,
                      borderRadius: '12px',
                      fontSize: '0.72rem',
                      fontWeight: 600,
                      bgcolor:
                        selectedNumbers.length === 5
                          ? 'var(--md-primary-container)'
                          : 'var(--md-surface-container-high)',
                      color:
                        selectedNumbers.length === 5
                          ? 'var(--md-on-primary-container)'
                          : 'var(--md-on-surface)',
                    }}
                  />
                </Box>
              </Box>

              {/* Right: 36 juicy tactile casino buttons */}
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5, minWidth: 0 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1, flexWrap: 'wrap' }}>
                  <Typography sx={{ fontSize: '0.86rem', fontWeight: 600 }}>
                    Выбери 5 роковых чисел (1–36):
                  </Typography>
                  {stage === 'roulette-pick' && (
                    <Box sx={{ display: 'flex', gap: 0.75 }}>
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<ShuffleRoundedIcon sx={{ fontSize: 16 }} />}
                        onClick={pickRandomFive}
                        sx={{ borderRadius: '12px', fontSize: '0.75rem' }}
                      >
                        Случайные 5
                      </Button>
                      {selectedNumbers.length > 0 && (
                        <Button
                          size="small"
                          color="inherit"
                          onClick={() => setSelectedNumbers([])}
                          sx={{ borderRadius: '12px', fontSize: '0.75rem' }}
                        >
                          Сброс
                        </Button>
                      )}
                    </Box>
                  )}
                </Box>

                <Box
                  sx={{
                    p: 1.5,
                    borderRadius: '20px',
                    bgcolor: 'var(--md-surface-container-low)',
                    border: '1px solid var(--md-outline-variant)',
                    display: 'grid',
                    gridTemplateColumns: 'repeat(6, 1fr)',
                    gap: 0.85,
                  }}
                >
                  {Array.from({ length: 36 }, (_, i) => i + 1).map((num) => {
                    const isSelected = selectedNumbers.includes(num)
                    const isLanded = !lockedInRoulette && rouletteBall === num
                    const isRed = RED_NUMBERS.has(num)
                    const disabled =
                      stage !== 'roulette-pick' || (!isSelected && selectedNumbers.length >= 5)
                    return (
                      <ButtonBase
                        key={num}
                        disabled={disabled}
                        onClick={() => toggleNumber(num)}
                        aria-pressed={isSelected}
                        sx={{
                          height: 42,
                          borderRadius: '12px',
                          fontFamily: '"Plus Jakarta Sans", "Inter", sans-serif',
                          fontSize: '0.92rem',
                          fontWeight: 700,
                          fontVariantNumeric: 'tabular-nums',
                          bgcolor: isSelected
                            ? 'var(--md-primary)'
                            : isRed
                              ? '#B72727'
                              : '#23262C',
                          color: isSelected ? 'var(--md-on-primary)' : '#FFFFFF',
                          border: '2px solid',
                          borderColor: isLanded
                            ? '#4ADE80'
                            : isSelected
                              ? '#FFD54F'
                              : 'rgba(255,255,255,0.1)',
                          boxShadow: isSelected
                            ? '0 0 0 3px color-mix(in srgb, var(--md-primary) 35%, transparent)'
                            : 'none',
                          transform: isSelected ? 'scale(1.06)' : 'scale(1)',
                          opacity: disabled && !isSelected && stage === 'roulette-pick' ? 0.42 : 1,
                          transition:
                            'transform 180ms cubic-bezier(0.34, 1.4, 0.64, 1), background-color 140ms ease, border-color 140ms ease, box-shadow 180ms ease, opacity 140ms ease',
                          '&:hover': disabled
                            ? undefined
                            : {
                                transform: isSelected ? 'scale(1.08)' : 'scale(1.05)',
                                filter: 'brightness(1.12)',
                              },
                          '&:active': disabled ? undefined : { transform: 'scale(0.93)' },
                        }}
                      >
                        {num}
                      </ButtonBase>
                    )
                  })}
                </Box>

                {stage === 'roulette-survived' && (
                  <Box
                    sx={{
                      p: 1.75,
                      borderRadius: '16px',
                      bgcolor: 'var(--md-ok-container)',
                      color: 'var(--md-on-ok-container)',
                      display: 'flex',
                      alignItems: 'center',
                      gap: 1.25,
                      animation: 'm3BadgePop 320ms cubic-bezier(0.34, 1.4, 0.64, 1)',
                    }}
                  >
                    <M3DoneCookie size={30} />
                    <Box>
                      <Typography sx={{ fontSize: '0.94rem', fontWeight: 700 }}>
                        Пронесло! Выпало {rouletteBall} — продолжаешь жить
                      </Typography>
                      <Typography sx={{ fontSize: '0.78rem', opacity: 0.9 }}>
                        Шарик прошёл мимо твоих чисел ({selectedNumbers.join(', ')}). Аккаунт цел!
                      </Typography>
                    </Box>
                  </Box>
                )}

                <Box sx={{ display: 'flex', justifyContent: 'flex-end', gap: 1.25, pt: 0.5 }}>
                  {stage === 'roulette-survived' ? (
                    <>
                      <Button
                        variant="outlined"
                        onClick={() => {
                          setStage('slot-idle')
                          setSelectedNumbers([])
                          setRouletteBall(null)
                        }}
                        sx={{ borderRadius: '16px', height: 46, px: 2.25 }}
                      >
                        Ещё попытка в слот
                      </Button>
                      <Button
                        variant="contained"
                        onClick={handleRequestClose}
                        sx={{ borderRadius: '16px', height: 46, px: 2.5, fontWeight: 600 }}
                      >
                        Уйти живым
                      </Button>
                    </>
                  ) : (
                    <Button
                      variant="contained"
                      color="error"
                      size="large"
                      disabled={selectedNumbers.length !== 5 || stage === 'roulette-spinning'}
                      onClick={() => void handleSpinRoulette()}
                      sx={{
                        flex: 1,
                        height: 50,
                        borderRadius: '18px',
                        fontSize: '0.96rem',
                        fontWeight: 700,
                        boxShadow: 'none',
                        '&:hover': { boxShadow: 'none', transform: 'translateY(-1px)' },
                      }}
                    >
                      {stage === 'roulette-spinning'
                        ? 'Шарик катится…'
                        : selectedNumbers.length === 5
                          ? 'Запустить шарик!'
                          : `Выбери ещё ${5 - selectedNumbers.length}`}
                    </Button>
                  )}
                </Box>
              </Box>
            </Box>
          )}
        </Box>
      </Dialog>
    </>
  )
}
