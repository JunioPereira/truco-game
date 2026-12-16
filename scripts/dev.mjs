import { spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, writeFileSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { selectPorts } from './ports.mjs'

const env = { ...process.env, GOWORK: 'off', NG_CLI_ANALYTICS: 'false' }
const cache = resolve('../.cache/mod')
if (!env.GOMODCACHE && existsSync(resolve(cache, 'github.com/gorilla/websocket@v1.5.3'))) {
  env.GOMODCACHE = cache
}
mkdirSync('.dev', {recursive:true})
const exe = resolve('.dev', process.platform === 'win32' ? 'vira.exe' : 'vira')
console.log('Building Go backend...')
const build = spawnSync('go', ['-C','backend','build','-buildvcs=false','-o',exe,'.'], {env,stdio:'inherit'})
if (build.error) throw build.error
if (build.status !== 0) process.exit(1)

const { web, api } = await selectPorts()
env.VIRA_ADDR = '127.0.0.1:' + api
const proxy = JSON.parse(readFileSync('frontend/proxy.conf.json', 'utf8'))
proxy['/ws'].target = 'http://' + env.VIRA_ADDR
const config = '.dev/proxy-' + web + '.json'
writeFileSync(config, JSON.stringify(proxy))
console.log('Go: ' + env.VIRA_ADDR + ' | Angular: http://127.0.0.1:' + web + '/')
const children = new Set()
let stopping = false
function stop(code) {
  if (stopping) return
  stopping = true
  process.exitCode = code
  for (const child of children) child.kill()
}
function run(command,args,cwd=process.cwd()) {
  const child = spawn(command,args,{env,cwd,stdio:'inherit'})
  children.add(child)
  child.on('error',err=>{console.error(err);stop(1)})
  child.once('exit',code=>{children.delete(child);stop(code ?? 1)})
}
process.on('SIGINT',()=>stop(0))
process.on('SIGTERM',()=>stop(0))
run(exe,[])
run(process.execPath,[resolve('node_modules/@angular/cli/bin/ng.js'),'serve','truco','--port',String(web),'--proxy-config',resolve(config)],resolve('frontend'))


