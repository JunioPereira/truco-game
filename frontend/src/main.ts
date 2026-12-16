import {apiHost} from './api-host'
import {TableAvatar} from './avatar'
import { Component, Input } from '@angular/core'
import { bootstrapApplication } from '@angular/platform-browser'
import { FormsModule } from '@angular/forms'

@Component({selector:'playing-card',template:`
<div class="face" [class.red]="card%4===0||card%4===2">
 <b>{{rank}}<br>{{suit}}</b><strong>{{suit}}</strong><b>{{rank}}<br>{{suit}}</b>
</div>`})
class Card {
 @Input() card=0
 get rank(){return '4567QJKA23'[Math.floor(this.card/4)]}
 get suit(){return '♦♠♥♣'[this.card%4]}
}
interface Listing {Room:string; Name:string; Avatar:number; Players:number; Stake:number}
interface State {
 Public:boolean; Avatars?:number[];
 Room:string; Started:boolean; Stake:number; Host:number; You:number; Rev:number;
 Names:string[]; Counts:number[]; Score:number[]; Tricks:number[]; Hand:number[];
 Table:{Seat:number,Card:number}[]|null; Turn:number; Vira:number; Value:number;
 Offer:number; Caller:number; Next:number; Result:string
}
@Component({selector:'app-root', imports:[FormsModule,Card,TableAvatar],templateUrl:'./app.html'})
class App {
 s?:State
 rooms:Listing[]=[]
 listed=false
 delayed=false
 visible=true
 avatar=0
 faces=['Lia','Bento','Nina','Zeca','Flora','Otto']
 get people(){return this.s?.Names.filter(Boolean).length??0}
 face(i:number){
 const taken=this.s!.Names.map((n,j)=>n?(this.s!.Avatars?.[j]??(j===this.s!.You?this.avatar:j)):-1)
 if(taken[i]>=0)return taken[i]
 const free=this.faces.map((_,j)=>j).filter(j=>!taken.includes(j))
 return free[taken.slice(0,i).filter(x=>x<0).length]
 }
 enter(code:string){
 if(!this.name.trim()){this.error='Escolha um apelido para entrar.';document.querySelector('input')?.focus();return}
 this.send('join',-1,code)
 }
 name=''
 room=new URLSearchParams(location.search).get('mesa')||''
 stake=10
 status='Conectando'
 error=''
 copied=''
 seats=[0,1,2,3]
 teams=['Azul','Vermelho']
 solo=typeof (window as any).viraMove==='function'
 home=this.solo?location.href:'/'
 timer?:number
 ws?:WebSocket
 move(action:string,card:number){
 clearTimeout(this.timer)
 const state=JSON.parse((window as any).viraMove(action,card))
 this.s={...state,Names:[this.name.trim(),'','',''],You:0,Host:0,Started:true,Stake:this.stake}
 if(!this.finished){
 const delay=state.Result||state.Table?.length===4?2100:state.Turn===0?30000:850
 this.timer=window.setTimeout(()=>this.move('tick',-1),delay)
 }
 }
 constructor(){
 if(this.solo){this.status='Modo solo';return}
 this.ws=new WebSocket(apiHost ? 'wss://'+apiHost+'/ws' : (location.protocol==='https:'?'wss://':'ws://')+location.host+'/ws')
 this.ws.binaryType='arraybuffer'
 this.ws.onopen=()=>{this.status='Online';if(!this.room){this.send('lobby');window.setTimeout(()=>this.delayed=!this.listed,5000)}}
 this.ws.onclose=()=>{this.status='Desconectado';this.s=undefined;this.rooms=[];this.listed=false}
 this.ws.onmessage=e=>{
 const data=JSON.parse(new TextDecoder().decode(e.data))
 if(data.Rooms){this.listed=true;this.rooms=data.Rooms;return}
 this.error=data.Error||''
 if(!this.error)this.s=data
 }
 }
 send(Action:string,Card=-1,Room=this.room){
 if(this.solo){this.move(Action==='join'?'start':Action,Card);return}
 if(this.ws?.readyState===1)this.ws.send(new TextEncoder().encode(JSON.stringify({
 Action,Card,Name:this.name.trim(),Room,Public:this.visible&&this.listed,Avatar:this.avatar,Stake:this.stake,Rev:this.s?.Rev
 })))
 }
 get finished(){return this.s?.Score.includes(12)}
 get mine(){return this.s&&this.s.Turn===this.s.You&&!this.s.Result&&this.s.Table?.length!==4}
 // Screen positions run clockwise, while turns advance counterclockwise.
 pos(i:number){return (this.s!.You-i+4)%4}
 player(i:number){return this.s!.Names[i]||['Lia','Bento','Nina','Zeca'][i]}
 async invite(){
 const url=location.origin+'/?mesa='+this.s!.Room
 try{await navigator.clipboard.writeText(url);this.copied='Link copiado!'}catch{this.copied=url}
 }
}
bootstrapApplication(App)








