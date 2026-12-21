import type { ReactNode } from 'react'

export function highlight(text: string, query: string): ReactNode {
  const rawTerms = query
    .split(/\s+/)
    .map((t) => t.trim())
    .filter((t) => t.length >= 2)
  if (!rawTerms.length) return text
  const termSet = new Set(rawTerms.map((t) => t.toLowerCase()))
  const escaped = rawTerms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  const pattern = new RegExp(`(${escaped.join('|')})`, 'gi')
  const parts = text.split(pattern)
  return parts.map((part, i) =>
    termSet.has(part.toLowerCase()) ? (
      <mark key={i}>{part}</mark>
    ) : (
      part
    ),
  )
}