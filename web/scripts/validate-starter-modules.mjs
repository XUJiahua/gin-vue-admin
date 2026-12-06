import { createServer } from 'vite'
import { fileURLToPath } from 'node:url'
const server = await createServer({ configFile: false, root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } } })
try {
  const { pages } = await server.ssrLoadModule('/src/starter/modules/index.js')
  console.log(`Validated ${pages.length} static application pages`)
} finally { await server.close() }
