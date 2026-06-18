import { marked } from 'marked'

marked.setOptions({ breaks: true, gfm: true })

export function renderMarkdown(body: string): string {
  return marked.parse(body) as string
}
