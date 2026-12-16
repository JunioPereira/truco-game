import { reserve, selectPorts } from './ports.mjs'
import assert from 'node:assert/strict'
const initial = await selectPorts()
console.log('Initial', initial)
for (const port of [initial.api,initial.web]) {
 const server=await reserve(port)
 try {
   const next=await selectPorts()
   console.log('Occupied',port,'selected',next)
   assert.notEqual(next.web,initial.web)
   assert.equal(next.api,next.web+1)
 } finally { server.close() }
}
assert.deepEqual(await selectPorts(),initial)
console.log('Released')
