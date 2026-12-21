export function formatBytes(bytes?: number | null): string {
  if (bytes === undefined || bytes === null) return '—'
  if (bytes === 0) return '0 Б'
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const value = bytes / 1024 ** i
  return `${value >= 100 || i === 0 ? Math.round(value) : value.toFixed(1)} ${units[i]}`
}

const dateTimeFormatter = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

const dateFormatter = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit',
  month: 'long',
  year: 'numeric',
})

export function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateTimeFormatter.format(date)
}

export function formatDate(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateFormatter.format(date)
}

export function formatRelative(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  const diffMs = Date.now() - date.getTime()
  const diffSec = Math.round(diffMs / 1000)
  if (diffSec < 60) return 'только что'
  const rtf = new Intl.RelativeTimeFormat('ru-RU', { numeric: 'auto' })
  if (Math.abs(diffSec) < 3600) return rtf.format(-Math.round(diffSec / 60), 'minute')
  if (Math.abs(diffSec) < 86400) return rtf.format(-Math.round(diffSec / 3600), 'hour')
  if (Math.abs(diffSec) < 30 * 86400) return rtf.format(-Math.round(diffSec / 86400), 'day')
  return formatDate(value)
}

export function initials(user?: { username: string; first_name?: string | null; second_name?: string | null } | null): string {
  if (!user) return '?'
  const first = user.first_name?.trim()
  const second = user.second_name?.trim()
  if (first && second) return `${first[0]}${second[0]}`.toUpperCase()
  if (first) return first[0].toUpperCase()
  return user.username.slice(0, 2).toUpperCase()
}

export function fullName(user?: { username: string; first_name?: string | null; second_name?: string | null } | null): string {
  if (!user) return '—'
  const parts = [user.first_name, user.second_name].filter((p): p is string => Boolean(p && p.trim()))
  return parts.length ? parts.join(' ') : user.username
}

const AVATAR_COLORS = [
  '#4C1D95', '#5B21B6', '#6D28D9', '#7C3AED', '#5842D6',
  '#4338CA', '#4F46E5', '#6366F1', '#3B4CCA', '#8B5CF6',
]

export function avatarColor(seed: string | number): string {
  const str = String(seed)
  let hash = 0
  for (let i = 0; i < str.length; i++) {
    hash = (hash * 31 + str.charCodeAt(i)) >>> 0
  }
  return AVATAR_COLORS[hash % AVATAR_COLORS.length]
}