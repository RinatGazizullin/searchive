import type { ReactNode } from 'react'

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

const WORD_CHAR_RE = /[\p{L}\p{N}_]/u

export function highlight(text: string, query: string, exact = false): ReactNode {
  const trimmed = query.trim()
  if (!trimmed) return text

  if (exact) {
    const parts = trimmed.split(/\s+/).filter(Boolean).map(escapeRegExp)
    if (!parts.length) return text
    const body = parts.join('\\s+')
    const startsWord = WORD_CHAR_RE.test(trimmed[0])
    const endsWord = WORD_CHAR_RE.test(trimmed[trimmed.length - 1])
    const prefix = startsWord ? '(?<![\\p{L}\\p{N}_])' : ''
    const suffix = endsWord ? '(?![\\p{L}\\p{N}_])' : ''
    const pattern = new RegExp(`${prefix}(${body})${suffix}`, 'giu')

    const nodes: ReactNode[] = []
    let lastIndex = 0
    let match: RegExpExecArray | null
    let key = 0
    while ((match = pattern.exec(text)) !== null) {
      if (match.index > lastIndex) {
        nodes.push(text.slice(lastIndex, match.index))
      }
      nodes.push(<mark key={key++}>{match[0]}</mark>)
      lastIndex = match.index + match[0].length
      if (match[0].length === 0) break
    }
    if (lastIndex < text.length) {
      nodes.push(text.slice(lastIndex))
    }
    return nodes.length > 0 ? nodes : text
  }

  const rawTerms = trimmed
    .split(/\s+/)
    .map((t) => t.trim())
    .filter((t) => t.length >= 1)
  if (!rawTerms.length) return text
  const sortedTerms = [...new Set(rawTerms)].sort((a, b) => b.length - a.length)
  const termSet = new Set(sortedTerms.map((t) => t.toLowerCase()))
  const pattern = new RegExp(`(${sortedTerms.map(escapeRegExp).join('|')})`, 'giu')
  const parts = text.split(pattern)
  return parts.map((part, i) => (termSet.has(part.toLowerCase()) ? <mark key={i}>{part}</mark> : part))
}
