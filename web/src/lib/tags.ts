export function parseTagsInput(raw: string): string[] {
  return raw
    .split(/[,，\s]+/)
    .map((t) => t.trim().replace(/^\[|\]$/g, ''))
    .filter(Boolean)
}

export function formatTagsInput(tags: string[] | string | unknown): string {
  if (Array.isArray(tags)) return tags.join(', ')
  if (typeof tags === 'string') {
    try {
      const parsed = JSON.parse(tags)
      if (Array.isArray(parsed)) return parsed.join(', ')
    } catch {
      return tags
    }
    return tags
  }
  return ''
}
