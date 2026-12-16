import {Component, Input} from '@angular/core'

const palette = [
 ['#386cbd','#ecaa77','#392137','#673950','#76cfff'],
 ['#a45330','#a15a37','#201c28','#372837','#f6b447'],
 ['#257e79','#ffbf8b','#902c1c','#e46131','#55f2c5'],
 ['#7949a5','#cc7848','#35202b','#60382a','#b490ff'],
 ['#b34164','#85442e','#201527','#463047','#ff91b9'],
 ['#326883','#e7a177','#c5b9aa','#fff1dc','#7fdbed']
]
let serial=0
@Component({selector:'table-avatar',template:`
<svg viewBox="0 0 120 120" aria-hidden="true">
 <defs>
  <radialGradient [attr.id]="uid+'bg'" cx=".35" cy=".2" r=".9"><stop [attr.stop-color]="p[4]"/><stop offset="1" [attr.stop-color]="p[0]"/></radialGradient>
  <radialGradient [attr.id]="uid+'face'" cx=".38" cy=".32" r=".69"><stop [attr.stop-color]="p[1]"/><stop offset=".68" [attr.stop-color]="p[1]"/><stop offset="1" stop-color="#803c2d"/></radialGradient>
  <linearGradient [attr.id]="uid+'hair'" x2=".3" y2="1"><stop [attr.stop-color]="p[3]"/><stop offset="1" [attr.stop-color]="p[2]"/></linearGradient>
 </defs>
 <circle cx="60" cy="60" r="60" [attr.fill]="paint('bg')"/>
 <path d="M0 94Q50 80 96 15L120 10V120H0" fill="#fff" opacity=".12"/>
 <g [attr.fill]="paint('hair')">
 @if(seat===0){<circle cx="81" cy="21" r="21"/><path d="M64 20Q83 5 94 21" stroke="#f78c89" stroke-width="5" fill="none"/>}
 @if(seat===2){<path d="M15 107Q5 18 47 15Q105 3 105 108Z"/>}
 @if(seat===4){@for(x of [25,44,64,85,97];track x){<circle [attr.cx]="x" [attr.cy]="18+(x-58)*(x-58)*.017" r="21"/>}}
 <ellipse cx="60" cy="49" rx="41" ry="40"/>
 </g>
 <path d="M7 123Q13 94 54 91H66Q106 95 113 123" fill="#162536"/>
 <path d="M18 120Q19 102 43 97L60 115L77 97Q103 102 104 120" [attr.fill]="p[0]"/>
 <path d="M48 83V98Q60 113 72 98V83" [attr.fill]="p[1]"/>
 <g [attr.fill]="p[1]"><circle cx="25" cy="62" r="10"/><circle cx="95" cy="62" r="10"/></g>
 <path d="M24 47Q25 19 60 19Q95 19 96 47L94 69Q92 95 60 98Q28 95 26 69Z" [attr.fill]="paint('face')"/>
 @if(seat===1||seat===3||seat===5){<path d="M25 57Q33 80 46 76Q60 70 74 76Q87 80 95 57Q97 99 60 101Q23 99 25 57" [attr.fill]="paint('hair')"/>}
 @for(x of [44,76];track x){
 <g [attr.transform]="'translate('+x+' 59)'">
 <path d="M-9 -10Q-2 -16 8 -11" stroke="#42252a" stroke-width="4" stroke-linecap="round" fill="none"/>
 <ellipse rx="8" ry="9" fill="#fff7e9"/><ellipse rx="5.7" ry="8" fill="#2a1b25"/>
 <circle cx="-2" cy="-3" r="2.2" fill="white"/>
 <ellipse cy="12" rx="8" ry="3" fill="#d84634" opacity=".21"/>
 </g>}
 <path d="M57 65Q52 72 63 69" fill="none" stroke="#803524" opacity=".42" stroke-width="3" stroke-linecap="round"/>
 <path d="M48 78Q60 82 72 77Q63 94 51 83Z" fill="#54202a"/><path d="M50 78Q61 81 70 78Q65 85 52 81" fill="ivory"/>
 <g [attr.fill]="paint('hair')">
 @switch(seat){
 @case(0){<path d="M23 56Q10 14 56 10Q105 7 97 57Q85 51 76 29Q55 50 23 46Z"/><path d="M28 35Q35 19 60 19" stroke="#965770" stroke-width="4" fill="none"/>}
 @case(1){@for(x of [29,43,57,71,85];track x){<circle [attr.cx]="x" [attr.cy]="22+(x-57)*(x-57)*.012" r="13"/>}}
 @case(2){<path d="M18 68Q8 14 53 10Q105 3 101 69Q77 50 70 29Q61 45 28 49Z"/><path d="M26 39Q33 18 65 17" fill="none" stroke="#ff995b" stroke-width="5"/>}
 @case(3){<path d="M18 43Q16 3 59 4Q104 3 102 44Z" fill="#183349"/><path d="M17 37Q55 25 101 37L114 46Q106 51 72 43L18 45Z" fill="#387279"/><text x="60" y="30" text-anchor="middle" font-size="25" fill="#ffd887">♣</text>}
 @case(4){<path d="M20 47Q23 23 60 24Q96 23 99 47Q61 31 20 47" fill="#ffbd48"/><path d="M60 27Q63 6 84 13L71 33Z" fill="#ffcd63"/>}
 @default{<path d="M22 53Q17 19 39 18Q70 20 91 4Q104 34 77 38L36 37Z"/><path d="M56 76Q47 67 35 82Q46 85 60 78Q70 86 85 82Q73 67 60 76" />}}
 </g>
 @if(seat===1||seat===5){<g stroke="#241e29" stroke-width="3" [attr.fill]="seat===1?'#192537':'none'"><rect x="28" y="50" width="29" height="20" rx="9"/><rect x="63" y="50" width="29" height="20" rx="9"/><path d="M57 56H63"/></g><path d="M34 61L42 54M69 61L77 54" stroke="#fff" stroke-width="3" opacity=".5"/>}
 @if(seat%2===0){<g stroke="#ffde7b" stroke-width="3" fill="none"><circle cx="22" cy="73" r="5"/><circle cx="98" cy="73" r="5"/></g>}
</svg>`})
export class TableAvatar {
 @Input() seat=0
 uid='ava'+serial+++'-'
 get p(){return palette[this.seat]??palette[0]}
 paint(part:string){return 'url(#'+this.uid+part+')'}
}
