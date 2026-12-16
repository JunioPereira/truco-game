import {readFileSync, writeFileSync, readdirSync} from 'node:fs'
import {execFileSync} from 'node:child_process'
import assert from 'node:assert/strict'
const dir='frontend/dist/truco/browser/'
const read=f=>readFileSync(f,'utf8')
const asset=(prefix,ext)=>read(dir+readdirSync(dir).find(f=>f.startsWith(prefix+'-')&&f.endsWith(ext)))
const root=process.env.GOROOT||execFileSync('go',['env','GOROOT'],{encoding:'utf8'}).trim()
const runtime=read(root+'/lib/wasm/wasm_exec.js')
execFileSync('go',['-C','backend','build','-buildvcs=false','-ldflags','-s -w','-o','solo.wasm','game.go','solo_js.go'],{env:{...process.env,GOOS:'js',GOARCH:'wasm',GOWORK:'off'}})
const wasm=readFileSync('backend/solo.wasm')
assert(asset('main','.js').includes('viraMove'))
const script=(code,type='')=>'<script '+type+'>'+code.replaceAll(/<\/script/gi,'<\\/script')+'</script>'
const boot=`
const go=new Go()
const bytes=Uint8Array.from(atob('${wasm.toString("base64")}'),c=>c.charCodeAt(0))
const {instance}=await WebAssembly.instantiate(bytes,go.importObject)
go.run(instance)
`
const html='<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>VIRA | Truco Paulista</title><style>'+asset('styles','.css')+'</style></head><body><app-root>Carregando o jogo...</app-root>'+script(runtime)+script(asset('polyfills','.js'))+script('{'+boot+'}\n'+asset('main','.js'),'type="module"')+'</body></html>'
await import('data:text/javascript;base64,'+Buffer.from(runtime).toString('base64'))
const go=new Go()
go.run((await WebAssembly.instantiate(wasm,go.importObject)).instance)
for(let n=0;n<10;n++){
 const move=(action,card=-1)=>JSON.parse(globalThis.viraMove(action,card))
 let s=move('start')
 assert.equal(s.Hand.length,3)
 s=move('play',s.Hand[0])
 assert.equal(s.Hand.length,2)
 for(let i=0;!s.Score.includes(12);i++){
 assert(i<2000)
 s=move('tick')
 }
}
writeFileSync('Jogar-Truco.html',html)
console.log('10 complete games passed',html.length)


