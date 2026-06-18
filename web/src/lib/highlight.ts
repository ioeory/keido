import hljs from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import c from 'highlight.js/lib/languages/c'
import cpp from 'highlight.js/lib/languages/cpp'
import csharp from 'highlight.js/lib/languages/csharp'
import css from 'highlight.js/lib/languages/css'
import diff from 'highlight.js/lib/languages/diff'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import go from 'highlight.js/lib/languages/go'
import html from 'highlight.js/lib/languages/xml'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import kotlin from 'highlight.js/lib/languages/kotlin'
import lua from 'highlight.js/lib/languages/lua'
import markdown from 'highlight.js/lib/languages/markdown'
import php from 'highlight.js/lib/languages/php'
import plaintext from 'highlight.js/lib/languages/plaintext'
import python from 'highlight.js/lib/languages/python'
import ruby from 'highlight.js/lib/languages/ruby'
import rust from 'highlight.js/lib/languages/rust'
import shell from 'highlight.js/lib/languages/shell'
import sql from 'highlight.js/lib/languages/sql'
import swift from 'highlight.js/lib/languages/swift'
import typescript from 'highlight.js/lib/languages/typescript'
import yaml from 'highlight.js/lib/languages/yaml'

const registry: [string, typeof javascript][] = [
  ['bash', bash], ['sh', shell], ['shell', shell], ['zsh', bash],
  ['c', c], ['cpp', cpp], ['csharp', csharp], ['cs', csharp],
  ['css', css], ['diff', diff], ['dockerfile', dockerfile], ['docker', dockerfile],
  ['go', go], ['golang', go],
  ['html', html], ['xml', html],
  ['java', java], ['javascript', javascript], ['js', javascript],
  ['json', json], ['kotlin', kotlin], ['kt', kotlin],
  ['lua', lua], ['markdown', markdown], ['md', markdown],
  ['php', php], ['plaintext', plaintext], ['text', plaintext],
  ['python', python], ['py', python],
  ['ruby', ruby], ['rb', ruby],
  ['rust', rust], ['rs', rust],
  ['sql', sql], ['swift', swift],
  ['typescript', typescript], ['ts', typescript],
  ['yaml', yaml], ['yml', yaml],
]

for (const [name, mod] of registry) {
  if (!hljs.getLanguage(name)) {
    hljs.registerLanguage(name, mod)
  }
}

export { hljs }

export function highlightCode(text: string, lang?: string): { html: string; language: string } {
  const normalized = lang?.toLowerCase().trim()
  const language = normalized && hljs.getLanguage(normalized) ? normalized : undefined
  if (language) {
    return { html: hljs.highlight(text, { language }).value, language }
  }
  const auto = hljs.highlightAuto(text, registry.map(([n]) => n).filter((n, i, a) => a.indexOf(n) === i))
  return { html: auto.value, language: auto.language || 'plaintext' }
}
