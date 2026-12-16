import { createServer } from 'node:net'

export function reserve(port) {
  return new Promise((resolve, reject) => {
    const server = createServer()
    server.once('error', reject)
    server.listen({ host: '127.0.0.1', port, exclusive: true }, () => resolve(server))
  })
}

export async function selectPorts() {
  for (let i = 0; i < 500; i++) {
    const web = 20000 + (510 + 2 * i) % 1000
    let first, second
    try {
      first = await reserve(web)
      second = await reserve(web + 1)
      return { web, api: web + 1 }
    } catch (error) {
      if (!['EADDRINUSE', 'EACCES'].includes(error.code)) throw error
    } finally {
      first?.close()
      second?.close()
    }
  }
  throw new Error('No free port pair in 20000-21000')
}
