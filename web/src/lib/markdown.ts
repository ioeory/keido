import { marked } from 'marked'
import { highlightCode } from '@/lib/highlight'

marked.setOptions({ breaks: true, gfm: true })

marked.use({
  renderer: {
    code({ text, lang }: { text: string; lang?: string }) {
      const { html, language } = highlightCode(text, lang)
      const label = lang || language
      return (
        `<div class="code-block-wrap">` +
        `<div class="code-block-header"><span class="code-lang">${escapeHtml(label)}</span></div>` +
        `<pre class="code-block-pre"><code class="hljs language-${escapeHtml(language)}">${html}</code></pre>` +
        `</div>`
      )
    },
  },
})

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

export function renderMarkdown(body: string): string {
  return marked.parse(body) as string
}
