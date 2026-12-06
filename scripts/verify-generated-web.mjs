// Independent syntax/compiler/lint check. Does not import generator templates.
import { readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import path from 'node:path'
const [source, candidate, name] = process.argv.slice(2)
if (!source || !candidate || !/^[a-z][a-z0-9]{2,31}$/.test(name)) throw new Error('invalid verifier arguments')
const require = createRequire(path.join(source, 'web/package.json'))
const { loadESLint } = require('eslint')
const ESLint = await loadESLint({ useFlatConfig: true })
const { parse, compileScript, compileTemplate } = require('@vue/compiler-sfc')
const eslint = new ESLint({ cwd: path.join(source, 'web') })
for (const relative of [`src/api/starter/generated/${name}.js`, `src/view/starter/generated/${name}.vue`, `src/starter/modules/${name}/index.js`]) {
  const text = await readFile(path.join(candidate, 'web', relative), 'utf8')
  const results = await eslint.lintText(text, { filePath: path.join(source, 'web', relative) })
  if (results.some((r) => r.errorCount || r.warningCount || r.fatalErrorCount)) throw new Error(JSON.stringify(results.map((r) => r.messages)))
  if (relative.endsWith('.vue')) {
    const { descriptor, errors } = parse(text)
    if (errors.length || !descriptor.template || !descriptor.scriptSetup) throw new Error(`invalid SFC: ${errors}`)
    const script = compileScript(descriptor, { id: 'candidate' })
    const template = compileTemplate({ source: descriptor.template.content, filename: relative, id: 'candidate', compilerOptions: { bindingMetadata: script.bindings } })
    if (template.errors.length) throw new Error(`invalid template: ${template.errors}`)
  }
}
console.log('candidate Vue/JS compiler and lint passed')
