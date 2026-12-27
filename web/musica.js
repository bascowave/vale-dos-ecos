// Trilha original v3 Zero-Glitch Mobile (Streaming Double-Buffer OfflineAudioContext, zero MP3).
const CHAVE_SOM='vale.som',S='sine',TR='triangle',SW='sawtooth',SQ='square',LP='lowpass',BP='bandpass',HP='highpass';
const SEMI={C:0,D:2,E:4,F:5,G:7,A:9,B:11};
const Hz=n=>{if(!n||n=='~'||n=='-')return 0;const m=/^([A-G])([#b]?)(-?\d)$/.exec(n);return m?440*2**((SEMI[m[1]]+(m[2]=='#'?1:m[2]=='b'?-1:0)+(Number(m[3])+1)*12-69)/12):0;};
const lcg=s=>()=>{s=(Math.imul(s,1664525)+1013904223)>>>0;return s/2147483648-1;};
const clamp01=v=>Math.max(0,Math.min(1,Number.isFinite(v)?v:0));
const curvaVol=(v,m)=>(m||v<=0?0:Math.min(1,v*v*1.12));
function lerPrefs(){try{const r=typeof localStorage!='undefined'&&localStorage.getItem(CHAVE_SOM);if(!r)return{volMusica:.65,mudoMusica:false};const p=JSON.parse(r);return{volMusica:clamp01(Number.isFinite(p.volMusica)?p.volMusica:.65),mudoMusica:!!p.mudoMusica};}catch{return{volMusica:.65,mudoMusica:false};}}
function salvarPrefs(p){try{if(typeof localStorage!='undefined'){const c=JSON.parse(localStorage.getItem(CHAVE_SOM)||'{}')||{};localStorage.setItem(CHAVE_SOM,JSON.stringify({...c,volMusica:p.volMusica,mudoMusica:p.mudoMusica}));}}catch{}}
const AC={
Dm:['D2',['D3','F3','A3','D4','F4']],Dm7:['D2',['D3','F3','A3','C4','E4']],Dm9:['D2',['D3','F3','A3','C4','E4']],
D:['D2',['D3','F#3','A3','D4','F#4']],D5:['D2',['D3','A3','D4','E4','A4']],
Bbmaj7:['Bb1',['Bb2','D3','F3','A3','D4']],Bb:['Bb1',['Bb2','D3','F3','Bb3','D4']],
F:['F2',['F3','A3','C4','F4','A4']],Fmaj7:['F2',['F3','A3','C4','E4','A4']],
C:['C2',['C3','E3','G3','C4','E4']],CE:['E2',['C3','E3','G3','C4','E4']],
C6:['C2',['C3','E3','G3','A3','E4']],C7sus4:['C2',['C3','F3','G3','Bb3','D4']],
Gm7:['G2',['G3','Bb3','D4','F4','A4']],Gm:['G2',['G3','Bb3','D4','G4']],
G:['G2',['G3','B3','D4','G4','B4']],Gadd9:['G2',['G3','B3','D4','A4','G4']],
Em7:['E2',['E3','G3','B3','D4','G4']],Em:['E2',['E3','G3','B3','E4']],
Am:['A1',['A2','C3','E3','A3','C4']],Am7:['A1',['A2','C3','E3','G3','C4']],
A:['A1',['A2','C#3','E3','A3','C#4']],A5:['A1',['A2','E3','A3','B3','E4']],A7sus4:['A1',['A2','D3','E3','G3','E4']],
Bm:['B1',['B2','D3','F#3','B3','D4']],Bm7:['B1',['B2','D3','F#3','A3','D4']],
GD:['D2',['G3','B3','D4','G4']],
};
const P=(s,o=0)=>s.trim().split(/\s+/).reduce((a,tk)=>{const[n,d='1']=tk.split(':'),du=+d;if(n!='~'&&n!='-')a.ns.push([n,a.t,du]);a.t+=du;return a;},{t:o,ns:[]}).ns;
const FAIXAS=[
{id:'login',titulo:'O Chamado do Vale',bpm:96,comp:'4/4',total:36,durComp:2.5,dur:90,eco:.46875,refraoSeg:45,secoes:[[0,'Intro'],[8,'Verso'],[18,'Refrão Épico'],[30,'Coda']]},
{id:'vale_manha',titulo:'Sol no Prado',bpm:112,comp:'4/4',total:84,durComp:240/112,dur:180,eco:.4018,refraoSeg:51.43,secoes:[[0,'Intro'],[8,'Verso A'],[24,'Refrão 1'],[40,'Lago Espelho'],[56,'Refrão 2 e Solo'],[76,'Outro']]},
{id:'vale_bruma',titulo:'Trilha da Bruma',bpm:104,comp:'4/4',total:78,durComp:240/104,dur:180,eco:.4327,refraoSeg:55.38,secoes:[[0,'Intro'],[8,'Verso A'],[24,'Refrão 1'],[40,'Grota e Minas'],[56,'Refrão 2'],[72,'Outro']]},
{id:'vale_cinzas',titulo:'Horizonte de Estelita',bpm:120,comp:'6/8',total:120,durComp:1.5,dur:180,eco:.375,refraoSeg:117,secoes:[[0,'Intro'],[12,'Verso A'],[36,'Refrão 1'],[60,'Picos do Inverno'],[78,'Clímax Final'],[108,'Retorno em G']]},
];
const ORDEM_JOGO=['vale_manha','vale_bruma','vale_cinzas'];
const CRUZAR=3,XFADE=.04,LOOK=4.2,TICK=200;
function notasCompasso(id,c){
const ev=[];
const add=(i,n,b,d,g,p=0,ex=0)=>ev.push([i,n,b,d,g,p,ex]);
const arp=(i,ch,ord,st,d,g,pn=0)=>ord.forEach((ix,k)=>add(i,ch[ix%ch.length],k*st,d,g,pn+(k%2?-.42:.42)));
const str=(ch,bs,d,g,pn=-.54)=>bs.forEach((b,j)=>ch.slice(0,4).forEach((n,k)=>add('violao',n,b+k*.028,d,g*(j%2?.72:1),Math.max(-.95,Math.min(.95,pn+k*.28)))));
const pno=(ch,bs,d,g)=>bs.forEach((b,j)=>ch.slice(0,4).forEach((n,k)=>add('piano',n,b,d,g*(j==0?1:.76),-.72+k*.48)));
const crd=(ch,g,d=4.15)=>ch.slice(0,4).forEach((n,k)=>add('cordas',n,0,d,g,[-.9,-.32,.32,.9][k]));
const fl=(ns,g,gr=0)=>ns.forEach(([n,b,d],k)=>add('flauta',n,b,d,g,-.46,gr&&d>=1&&k%2==0?1:0));
const vl=(ns,g,sl=0)=>ns.forEach(([n,b,d],k)=>add('violino',n,b,d,g,.48,sl&&k>0?1:0));
const tr=(ns,g)=>ns.forEach(([n,b,d],k)=>add('trompa',n,b,d,g,k%2?.42:-.42));
const cel=(ns,g=.11)=>ns.forEach(([n,b,d],k)=>add('celesta',n,b,d,g,k%2?.74:-.74));
const bx=(r,alt,d=1.4,g=.19)=>{add('baixo',r,0,d,g,0);if(alt)add('baixo',alt,2,d*.85,g*.84,0);};
const grv4=(lv,cc)=>{
add('bumbo','',0,.24,lv>=2?.28:.16,0);add('bumbo','',2.5,.2,lv>=2?.21:.11,0);
if(lv>=2)add('bumbo','',2,.18,.15,0);
add('aro','',1,.1,.13+(lv-1)*.03,.48);add('aro','',3,.1,.14+(lv-1)*.03,-.46);
if(lv==3&&cc%2==1)add('aro','',3.5,.08,.09,.36);
const sh=lv>=2?8:4;for(let i=0;i<sh;i++)add('chocalho','',i*(4/sh),.05,(i%2?.048:.086)*(lv>=2?1.25:1),i%2?.74:-.74);
if(lv>=2){add('pandeiro','',1,.14,.12,.82);add('pandeiro','',3,.14,.13,-.82);if(lv==3)add('pandeiro','',3.5,.1,.095,.72);}
};
const grv68=(lv,cc)=>{
add('bumbo','',0,.26,lv>=2?.28:.16,0);if(lv>=2)add('bumbo','',3,.22,.19,0);else if(cc%2==0)add('bumbo','',4,.18,.11,0);
add('aro','',3,.1,lv>=2?.15:.11,.48);if(lv==3)add('aro','',5,.09,.1,-.46);
for(let i=0;i<6;i++)add('chocalho','',i,.05,i%3==0?.092:.05,i%2?.74:-.74);
if(lv>=2){add('pandeiro','',3,.14,.13,.82);if(lv==3)add('pandeiro','',0,.12,.1,-.8);}
};
if(id=='login'){
const pI=['Dm9','Bbmaj7','F','C','Dm9','Bbmaj7','C','F'];
const pV=['Dm9','C','Bbmaj7','C','F','C','Gm7','C7sus4','Bbmaj7','C'];
const pR=['F','CE','Dm7','Bbmaj7','F','C','Gm7','C7sus4','Dm7','Bbmaj7','C','F'];
const pC=['Bbmaj7','C','Dm9','Bbmaj7','C','Dm9'];
const nm=c<8?pI[c]:c<18?pV[c-8]:c<30?pR[c-18]:pC[c-30];
const [r,ch]=AC[nm];
if(c<8){
if(c==0||c==4)add('sino',c==0?'D4':'A4',0,4.5,.105,c?-.35:.35);
arp('harpa',ch,[0,2,1,3,2,4],.66,1.8,.13,-.1);
if(c>=4)pno(ch,[0],3.2,.09);
if(c>=2)add('baixo',r,0,3.6,.14,0);
crd(ch,.032);
}else if(c<18){
grv4(1,c);bx(r,ch[1],1.6,.17);
str(ch,[0,1.5,2.5,3.5],.65,.082,-.54);
if(c%2==0)pno(ch,[0,2],1.4,.058);
crd(ch,.042);
fl(P(['D4:1 A4:1 G4:.5 F4:.5 E4:1','G4:1.5 A4:.5 E4:2','F4:1 A4:1 C5:1.5 Bb4:.5','G4:2.5 ~:1.5','A4:1 C5:1 D5:1 C5:.5 A4:.5','G4:1.5 E4:.5 C4:1.5 ~:.5','D4:1 F4:1 A4:1 G4:1','G4:2 C5:1 A4:1','Bb4:1.5 A4:.5 F4:1 D4:1','E4:1 G4:1 C5:2'][c-8]),.19,1);
}else if(c<30){
grv4(3,c);bx(r,ch[2],1.4,.28);add('baixo',ch[0],3.5,.5,.18,0);
str(ch,[0,1,2,3],.6,.115,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.11);crd(ch,.095);
if(c==18||c==24||c==29)add('sino',c==29?'F5':'F4',0,4.5,.105,.42);
vl(P(['F5:1.5 C5:.5 D5:1 A4:1','C5:1.5 G4:.5 A4:1.5 ~:.5','D5:1 F5:1 A5:1.5 G5:.5','F5:1.5 D5:.5 Bb4:2','A4:1 C5:1 F5:1.5 E5:.5','G5:1.5 E5:.5 C5:1.5 ~:.5','Bb4:1 D5:1 G5:1 F5:1','E5:1.5 C5:1 G4:1.5','A4:1 D5:1 F5:1.5 E5:.5','D5:1 F5:1 Bb5:1.5 A5:.5','G5:1.5 E5:.5 C5:1 E5:1','F5:3 ~:1'][c-18]),.235,1);
tr(P(['F3:2 C4:2','C4:2 G3:2','D3:2 A3:2','Bb3:2 F3:2','F3:2 A3:2','C4:2 G3:2','G3:2 D4:2','C4:3 ~:1','D3:2 A3:2','Bb3:2 D4:2','C4:2 E4:2','F3:3.5 ~:.5'][c-18]),.12);
cel(P(c%2?'C6:.5 ~:1 A5:.5 ~:1 F5:1':'~:.5 F5:.5 A5:.5 C6:1 ~:1.5'),.09);
}else{
if(c<34)bx(r,null,3.5,.15);
arp('harpa',ch,[0,2,1,3,2],.75,2.2,.125,-.08);crd(ch,c<34?.044:.026);
if(c==30)fl(P('D5:1.5 A4:1 G4:.5 F4:1'),.14);
if(c==31)fl(P('E4:2 G4:2'),.12);
if(c==32)fl(P('D4:2 A4:1 G4:1'),.11);
if(c==33)fl(P('E4:2.5 ~:1.5'),.09);
if(c==34)add('sino','D4',0,5.2,.105,.18);
if(c==35)add('sino','A4',1.5,3.6,.09,-.3);
}
}
else if(id=='vale_manha'){
const p8=['G','D','Em7','C','G','D','C','D'],pP=['Em7','C','G','D','Em7','C','Am7','D'],pO=['D5','A5','G','D5','G','D5','D5','A5'];
const nm=c<8?['G','D','Em7','C','G','C','D','D'][c]:c<24?p8[(c-8)%8]:c<40?p8[(c-24)%8]:c<56?pP[(c-40)%8]:c<76?p8[(c-56)%8]:pO[c-76];
const [r,ch]=AC[nm];
if(c<8){
arp('harpa',ch,[0,2,3,4,3,2],.62,1.6,.135,.08);
if(c==0||c==4)add('sino',c?'D5':'G4',0,4,.12,.3);
if(c>=4)fl(P(c==4?'G4:1 A4:1 B4:1.5 D5:.5':c==5?'E5:1.5 D5:.5 C5:2':c==6?'A4:1 B4:1 D5:2':'D5:2.5 ~:1.5'),.145,1);
crd(ch,.032);
}else if(c<24){
grv4(1,c);bx(r,ch[2],1.3,.16);str(ch,[0,1.5,2,3],.58,.08,-.54);crd(ch,.042);
fl(P(['G4:.5 B4:.5 D5:1 G5:1 F#5:.5 D5:.5','A5:1.5 F#5:.5 D5:1.5 ~:.5','B4:.5 D5:.5 G5:1 F#5:.5 E5:.5 D5:1','E5:1.5 D5:.5 C5:1.5 ~:.5','G4:1 B4:.5 D5:.5 G5:1 B5:1','A5:1 F#5:1 D5:1.5 ~:.5','E5:1 C5:.5 E5:.5 G5:1 E5:1','F#5:2 A5:1 D5:1','B5:1 G5:.5 D5:.5 G5:1 A5:1','F#5:1.5 D5:.5 A4:1.5 ~:.5','E5:1 G5:.5 B5:.5 A5:1 G5:1','C5:1 E5:1 G5:1.5 ~:.5','D5:.5 G5:.5 B5:1 A5:1 G5:1','A5:1.5 F#5:.5 D5:2','G5:1 E5:.5 C5:.5 E5:1 G5:1','A5:2.5 ~:1.5'][c-8]),.2,1);
}else if(c<40){
grv4(2,c);bx(r,ch[2],1.4,.23);str(ch,[0,1,2,3],.58,.12,-.54);pno(ch,[0,1.5,2.5,3.5],1.1,.125);crd(ch,.1);
if(c==24||c==32)add('sino','G4',0,4.5,.1,.62);
vl(P(['G5:1.5 D5:.5 B5:1 A5:1','F#5:1.5 A5:.5 D5:1.5 ~:.5','E5:1 G5:1 B5:1.5 A5:.5','G5:1.5 E5:.5 C5:2','B5:1 D6:1 B5:1 G5:1','A5:1.5 F#5:.5 D5:2','E5:1 G5:1 C6:1 B5:1','A5:2 D6:1 ~:1','G5:1 D5:1 G5:1 B5:1','A5:1.5 D6:.5 A5:1.5 ~:.5','B5:1 G5:1 E5:1 G5:1','E5:1.5 C5:.5 G4:2','D5:1 G5:1 B5:1.5 A5:.5','F#5:1.5 D5:.5 A5:2','G5:1 E5:1 C5:1 E5:1','D5:3 ~:1'][c-24]),.235,1);
if(c%2==0)tr(P(['G3:2 D4:2','D3:2 A3:2','E3:2 B3:2','C3:2 G3:2'][(c>>1)%4]),.1);
cel(P(c%2?'D6:.5 ~:1 B5:.5 ~:1 G5:1':'~:.5 G5:.5 B5:.5 D6:1 ~:1.5'),.085);
}else if(c<56){
if(c>=48)grv4(1,c);
bx(r,null,3.2,.16);arp('harpa',ch,[0,2,3,4,2,1],.66,1.8,.135,-.14);crd(ch,.052);
cel(P(c%2?'E6:.5 ~:.5 B5:.5 ~:1 G5:.5 ~:1':'~:.5 G5:.5 D6:.5 ~:1 B5:1 ~:.5'),.11);
if(c%2==0)fl(P(['E5:1.5 B4:1 G4:1.5','C5:1.5 E5:1 G5:1.5','D5:1.5 G5:1 B5:1.5','A4:2 D5:2'][(c>>1)%4]),.145,1);
if(c==40||c==48)add('sino','E5',0,5,.11,.36);
}else if(c<76){
grv4(3,c);bx(r,ch[2],1.4,.28);str(ch,[0,1,2,3],.58,.115,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.115);crd(ch,.098);
const q=c-56;
if(q==0||q==12)add('sino','G5',0,4.5,.105,-.38);
if(q<8){vl(P(['G5:1 B5:1 D6:1.5 C6:.5','A5:1.5 F#5:.5 D5:2','B5:1 G5:1 E5:1.5 D5:.5','E5:1 G5:1 C6:2'][q%4]),.24,1);if(q%2==1)fl(P('G5:.5 A5:.5 B5:1 D6:1 ~:1'),.18,1);}
else{if(q%2==0)vl(P(['B5:.5 D6:.5 G6:1 F#6:.5 D6:.5 B5:1','C6:1 E6:1 G6:1.5 E6:.5'][(q>>1)%2]),.235,1);else fl(P(['A5:.5 F#5:.5 D5:1 A5:1 F#5:1','D5:.5 G5:.5 B5:1 A5:1 G5:1'][(q>>1)%2]),.21,1);}
tr(P(['G3:2 D4:2','D3:2 A3:2','E3:2 B3:2','C3:2 G3:2'][q%4]),.125);
cel(P(q%2?'G6:.5 ~:1 D6:.5 ~:1 B5:1':'~:.5 D6:.5 G6:.5 B5:1 ~:1.5'),.088);
}else{
bx(r,null,3.2,.15);arp('harpa',ch,[0,2,3,2],1,2.2,.12,0);crd(ch,c<81?.044:.028);
if(c==78)fl(P('D5:1.5 A4:1 G4:1 E4:2'),.12);
if(c==80||c==82)add('sino',c==80?'D4':'A4',0,4.5,.11,.24);
}
}
else if(id=='vale_bruma'){
const pV=['Dm','C','Bbmaj7','C','Dm','F','G','A'],pR=['F','C','Bbmaj7','Gm7','F','C','Dm','C'],pG=['Dm','Gm7','Dm','A','Bbmaj7','C','Dm','A'];
const nm=c<8?['Dm','C','Bbmaj7','A','Dm','C','Gm7','A'][c]:c<24?pV[(c-8)%8]:c<40?pR[(c-24)%8]:c<56?pG[(c-40)%8]:c<72?pR[(c-56)%8]:['A5','D5','A5','D5','A5','D5'][c-72];
const [r,ch]=AC[nm];
if(c<8){
arp('harpa',ch,[0,2,3,2,0,2,3,2],.5,.95,.125,-.18);
if(c>=4)pno(ch,[0,2],1.4,.085);
if(c==0||c==4)add('sino','D4',0,4.5,.13,-.35);
crd(ch,.034);
}else if(c<24){
grv4(1,c);bx(r,ch[2],1.4,.17);str(ch,[0,1.5,2.5,3.5],.62,.082,-.54);crd(ch,.05);
const q=(c-8)%8;
vl(P(['D5:1.5 F5:.5 A5:1 G5:1','E5:2 C5:1 ~:1','D5:1 F5:1 Bb5:1.5 A5:.5','G5:2.5 ~:1.5','A5:1 G5:1 F5:1 D5:1','C5:1.5 F5:.5 A5:1.5 ~:.5','B4:1 D5:1 G5:1.5 F5:.5','E5:3 ~:1'][q]),.2,1);
if(c>=16)fl(P(['A4:1.5 D5:.5 E5:1 C5:1','G4:2 E4:1 ~:1','F4:1 Bb4:1 D5:1.5 C5:.5','C5:2.5 ~:1.5'][q%4]),.155,1);
}else if(c<40){
grv4(2,c);bx(r,ch[2],1.4,.27);str(ch,[0,1,2,3],.58,.11,-.32);pno(ch,[0,1.5,2.5,3.5],1.1,.115);crd(ch,.094);
const q=(c-24)%8;if(q==0)add('sino','F4',0,4.5,.105,.42);
tr(P(['F3:1.5 C4:1 F4:1.5','C4:2 G3:2','Bb3:1.5 D4:1 F4:1.5','G3:2 D4:2','F3:2 A3:2','C4:2 E4:2','D3:2 A3:2','C4:3 ~:1'][q]),.13);
vl(P(['A5:1.5 F5:.5 C6:1 A5:1','G5:1.5 E5:.5 C5:2','D5:1 F5:1 Bb5:1.5 A5:.5','G5:1 Bb5:1 D6:2','C6:1.5 A5:.5 F5:1.5 ~:.5','E5:1 G5:1 C6:1.5 G5:.5','A5:1 F5:1 D5:1 F5:1','E5:3 ~:1'][q]),.225,1);
cel(P(c%2?'F6:.5 ~:1 C6:.5 ~:1 A5:1':'~:.5 A5:.5 C6:.5 F6:1 ~:1.5'),.082);
}else if(c<56){
if(c>=48)grv4(1,c);
bx(r,ch[0],1.2,.18);arp('harpa',ch,[0,3,2,1,0,2],.66,1.5,.13,.22);crd(ch,.048);
cel(P(c%2?'D6:.5 ~:1 A5:.5 ~:1 F5:.5 ~:.5':'~:.5 G5:.5 D6:.5 ~:1 A5:1 ~:.5'),.11);
if(c%4==0)add('sino','G4',0,5,.12,-.36);
if(c>=44&&c%2==0)fl(P('D5:1.5 A4:1 G4:.5 E4:1'),.14,1);
}else if(c<72){
grv4(3,c);bx(r,ch[2],1.4,.28);str(ch,[0,1,2,3],.58,.118,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.12);crd(ch,.1);
const q=(c-56)%8;if(q==0)add('sino','F5',0,4.5,.105,-.4);
tr(P(['F3:2 C4:2','C4:2 G3:2','Bb3:2 F3:2','G3:2 D4:2','F3:2 A3:2','C4:2 G3:2','D3:2 A3:2','C4:3 ~:1'][q]),.135);
vl(P(['C6:1.5 A5:.5 F5:1 A5:1','G5:1.5 E5:.5 C5:2','D5:1 Bb5:1 D6:1.5 C6:.5','Bb5:1.5 G5:.5 D5:2','F5:1 A5:1 C6:1.5 F6:.5','E6:1.5 C6:.5 G5:2','D6:1 A5:1 G5:1 E5:1','C6:3 ~:1'][q]),.24,1);
if(c%2==1)fl(P('A5:.5 C6:.5 F6:1 ~:2'),.17,1);
cel(P(c%2?'C6:.5 F6:.5 ~:1 A5:.5 ~:1.5':'~:.5 A5:.5 C6:.5 F6:1 ~:1.5'),.09);
}else{
bx(r,null,3.2,.15);arp('harpa',ch,[0,2,3,2],1,2,.115,0);crd(ch,c<76?.042:.026);
if(c==73||c==76)add('sino',c==73?'A4':'D4',0,4.5,.12,.25);
}
}
else {
const pV=['Dm','Bb','C','F','Gm','Dm','A','Dm','Dm','Bb','C','A'],pR=['F','C','Dm','Bb','F','C','Gm7','C'],pP=['Dm','C','Bb','F','Gm','Dm'],pX=['D','A','Bm','G','D','A','G','A','Bm','G','D','A','G','D','A'];
const nm=c<12?['Dm','Dm','Bb','C','Dm','Bb','C','F','Gm','Dm','A','A'][c]:c<36?pV[(c-12)%12]:c<60?pR[(c-36)%8]:c<78?pP[(c-60)%6]:c<108?pX[(c-78)%15]:['G','D','G','D','G','D','G','G','D','G','G','G'][c-108];
const [r,ch]=AC[nm];
if(c<12){
arp('harpa',ch,[0,1,2,3,2,1],1,1.8,.13,-.12);
if(c==0||c==6)add('sino',c?'A4':'D3',0,4.8,.105,c?-.32:.32);
crd(ch,.032,6.2);
}else if(c<36){
grv68(1,c);add('baixo',r,0,5,.17,0);arp('violao',ch,[0,1,2,3,2,1],1,1.5,.092,-.5);crd(ch,.044,6.2);
vl(P(['D5:2 F5:1 A5:2 G5:1','F5:3 D5:3','E5:2 G5:1 C6:2 B5:1','A5:4 ~:2','Bb5:2 A5:1 G5:2 D5:1','F5:3 A5:3','A5:2 G5:1 E5:2 C#5:1','D5:4 ~:2','D5:3 A5:3','G5:2 F5:1 D5:3','E5:2 G5:1 C6:3','A5:4 ~:2'][(c-12)%12]),.22,1);
}else if(c<60){
grv68(2,c);add('baixo',r,0,4.8,.27,0);arp('violao',ch,[0,2,3,4,3,2],1,1.4,.115,-.32);pno(ch,[0,3],2.6,.115);crd(ch,.092,6.2);
const q=(c-36)%8;if(q==0)add('sino','F4',0,4.5,.105,.42);
tr(P(['F3:3 C4:3','C4:3 G3:3','D3:3 A3:3','Bb3:3 F3:3','F3:3 A3:3','C4:3 E4:3','G3:3 D4:3','C4:5 ~:1'][q]),.128);
fl(P(['A5:2 C6:1 F6:2 E6:1','G5:3 C6:3','D5:2 A5:1 G5:2 E5:1','F5:4 ~:2','C6:2 A5:1 F5:3','G5:2 E5:1 C5:3','Bb5:2 A5:1 G5:2 D5:1','E5:4 ~:2'][q]),.195,1);
cel(P(c%2?'F6:1 ~:1 C6:1 ~:3':'~:1 A5:1 F6:1 ~:3'),.085);
}else if(c<78){
arp('harpa',ch,[0,2,3,4,3,2],1,2,.125,.14);crd(ch,.048,6.2);
cel(P(['D6:1 A5:1 E6:2 ~:2','C6:1 G5:1 D6:2 ~:2','Bb5:1 F5:1 D6:2 ~:2','A5:1 F5:1 C6:2 ~:2'][c%4]),.115);
if(c%2==0)fl(P('D5:2 A5:1 G5:2 E5:1'),.155,1);
if(c==60||c==72)add('sino','A4',0,4.8,.125,-.36);
}else if(c<108){
grv68(3,c);add('baixo',r,0,4.8,.3,0);add('baixo',ch[2],3,2,.2,0);
arp('violao',ch,[0,2,3,4,3,2],1,1.35,.12,-.36);pno(ch,[0,3],2.6,.125);crd(ch,.108,6.2);
const q=(c-78)%15;if(q==0||q==8)add('sino','D5',0,4.8,.105,.4);
vl(P(['D5:2 A5:1 G5:2 F#5:1','E5:3 A5:3','B5:2 F#5:1 D5:2 B5:1','G5:3 B5:3','A5:2 F#5:1 D5:2 A5:1','C#6:3 A5:3','B5:2 G5:1 D5:3','E5:4 ~:2','D6:2 B5:1 F#5:3','G5:2 B5:1 D6:3','A5:2 F#5:1 D5:3','E6:2 C#6:1 A5:3','B5:2 G5:1 D5:3','F#5:2 A5:1 D6:3','E6:4 ~:2'][q]),.245,1);
tr(P(['D3:3 A3:3','A3:3 E4:3','B3:3 F#3:3','G3:3 D4:3','D3:3 F#3:3'][q%5]),.14);
if(c%2==0)fl(P('D5:2 A5:1 G5:2 E5:1'),.18,1);
cel(P(c%2?'D6:1 F#6:1 A6:1 ~:3':'A5:1 D6:1 G6:1 ~:3'),.095);
}else{
add('baixo',r,0,5,.15,0);arp('harpa',ch,[0,2,3,2],1.5,2.4,.12,0);crd(ch,c<116?.042:.026,6.2);
if(c==110||c==116)add('sino',c==110?'G4':'D5',0,5,.12,.22);
if(c==112)fl(P('G4:2 B4:1 D5:3'),.125);
}
}
return ev;
}
// ---------- Samples PCM pré-assados 1x em Float32Array (zero custo em runtime) ----------
const BANCO_CACHE=new Map();
function lp1(d,sr,f0,f1){let y=0,n=d.length;for(let i=0;i<n;i++){const fc=f0+(f1-f0)*Math.min(1,i/(sr*.6));const a=Math.min(.98,1-Math.exp(-6.283*fc/sr));y+=a*(d[i]-y);d[i]=y;}}
function fadeFim(d,sr,ms){const k=Math.min(d.length,(sr*ms)|0);for(let i=0;i<k;i++)d[d.length-k+i]*=1-i/k;}
function assarKS(sr,freq,dur,damp,pick,f0,f1){
const n=Math.max(1,sr*dur|0),d=new Float32Array(n),pl=Math.max(2,Math.round(sr/freq)),dl=new Float32Array(pl),r=lcg(pick?0x55aa33cc:0x2468ace0);
let lp=0;for(let i=0;i<pl;i++){lp+=.55*(r()-lp);dl[i]=lp*.95;}
let p=0,pr=0;for(let i=0;i<n;i++){const v=dl[p],nx=(v+pr)*.5*damp;pr=v;dl[p]=nx;d[i]=v;p=(p+1)%pl;}
lp1(d,sr,f0,f1);fadeFim(d,sr,.08);return d;
}
function assarPiano(sr,freq){
const n=sr*1.5|0,d=new Float32Array(n),w=6.2831853*freq/sr,r=lcg(0x314159+freq*7|0);let bp=0,bl=0;
const k0=Math.exp(-2.4/sr),k1=Math.exp(-1.2/sr),k2=Math.exp(-2.4/sr),k3=Math.exp(-3.8/sr),nh=sr*.024|0;
let e0=1,e1=1,e2=1,e3=1;
for(let i=0;i<n;i++){
const atk=i<sr*.005?i/(sr*.005):1;
let v=(Math.sin(w*i)*.64+Math.sin(w*2.0016*i)*.26*e1+Math.sin(w*3.006*i)*.11*e2+Math.sin(w*4.016*i)*.045*e3)*atk*e0;
if(i<nh){const x=r();bp+=.35*(x-bp);bl+=.12*(bp-bl);v+=(bp-bl)*.32*(1-i/nh);}
d[i]=v*.92;e0*=k0;e1*=k1;e2*=k2;e3*=k3;
}
lp1(d,sr,5200,1200);fadeFim(d,sr,.06);return d;
}
function assarSino(sr,f){
const n=sr*3.6|0,d=new Float32Array(n),wc=6.2831853*f/sr,wm=wc*2.756,wq=wc*1.5,ke=Math.exp(-1.35/sr),ki=Math.exp(-1.5/sr);
let e=1,idx=1.35,na=sr*.008|0;
for(let i=0;i<n;i++){
const atk=i<na?i/na:1;
d[i]=(Math.sin(wc*i+idx*Math.sin(wm*i))*.76+Math.sin(wq*i)*.22)*atk*e*.88;
e*=ke;idx*=ki;
}
lp1(d,sr,5600,2600);fadeFim(d,sr,.12);return d;
}
function assarCelesta(sr,f){
const n=sr*1.1|0,d=new Float32Array(n),w=6.2831853*f/sr,k0=Math.exp(-3.8/sr),k1=Math.exp(-5/sr),k2=Math.exp(-7/sr),na=sr*.003|0;
let e0=1,e1=1,e2=1;
for(let i=0;i<n;i++){const atk=i<na?i/na:1;d[i]=(Math.sin(w*i)+Math.sin(w*2*i)*.34*e1+Math.sin(w*3*i)*.1*e2)*atk*e0*.7;e0*=k0;e1*=k1;e2*=k2;}
lp1(d,sr,6800,3200);fadeFim(d,sr,.04);return d;
}
function assarBumbo(sr){
const n=sr*.25|0,d=new Float32Array(n),kf=Math.exp(-22/sr),ke=Math.exp(-16/sr),na=sr*.004|0;let ph=0,fr=77,e=1;
for(let i=0;i<n;i++){ph+=6.2831853*(48+fr)/sr;d[i]=Math.sin(ph)*(i<na?i/na:1)*e*.95;fr*=kf;e*=ke;}
lp1(d,sr,260,160);fadeFim(d,sr,.02);return d;
}
function assarAro(sr){
const n=sr*.11|0,d=new Float32Array(n),r=lcg(0x7711aa22),kf=Math.exp(-48/sr),k1=Math.exp(-52/sr),k2=Math.exp(-34/sr),na=sr*.002|0;let ph=0,lp=0,hp=0,fr=930,e1=1,e2=1;
for(let i=0;i<n;i++){
ph+=6.2831853*(520+fr)/sr;const x=r();lp+=.42*(x-lp);hp+=.18*(lp-hp);
d[i]=(Math.sin(ph)*.68*e1+(lp-hp)*1.35*e2)*(i<na?i/na:1);fr*=kf;e1*=k1;e2*=k2;
}
fadeFim(d,sr,.015);return d;
}
function assarChocalho(sr,seed){
const n=sr*.06|0,d=new Float32Array(n),r=lcg(seed),ke=Math.exp(-85/sr),na=sr*.004|0;let lp=0,e=1;
for(let i=0;i<n;i++){const x=r();lp+=.68*(x-lp);d[i]=(x-lp)*(i<na?i/na:1)*e*.9;e*=ke;}
fadeFim(d,sr,.01);return d;
}
function assarPandeiro(sr){
const n=sr*.16|0,d=new Float32Array(n),r=lcg(0x8833dd44),k1=Math.exp(-28/sr),k2=Math.exp(-38/sr),na=sr*.003|0,i2=sr*.032|0;let lp=0,e1=1,e2=1;
for(let i=0;i<n;i++){
const x=r();lp+=.72*(x-lp);const a1=(i<na?i/na:1)*e1;
let a2=0;if(i>i2){a2=(i-i2<na?(i-i2)/na:1)*e2*.55;e2*=k2;}
d[i]=(x-lp)*(a1+a2)*.9;e1*=k1;
}
fadeFim(d,sr,.015);return d;
}
function assarIR(sr){
const dur=.6,n=Math.max(1,sr*dur|0),d=new Float32Array(n),r=lcg(0x3c6ef372),ke=Math.exp(-5.4/sr),refs=[[.015,.34],[.034,-.26],[.058,.2],[.091,-.15],[.136,.1]];
let lp=0,e=1;
for(let i=0;i<n;i++){lp+=(.34-.22*(i/n))*(r()-lp);d[i]=lp*e*.46;e*=ke;}
for(const[dt,am]of refs){const ix=(dt*sr)|0;if(ix<n)d[ix]+=am;}
return d;
}
function obterBanco(sr){
let b=BANCO_CACHE.get(sr);if(b)return b;
const nr=sr*.6|0,noise=new Float32Array(nr),r=lcg(0x13579bdf);for(let i=0;i<nr;i++)noise[i]=r();
b={sr,violao:assarKS(sr,146.83,1.8,.9955,1,3600,1100),harpa:assarKS(sr,293.66,2,.9968,0,5200,1900),
piano:[assarPiano(sr,130.81),assarPiano(sr,261.63),assarPiano(sr,523.25)],
sino:assarSino(sr,293.66),celesta:assarCelesta(sr,1046.5),
bumbo:assarBumbo(sr),aro:assarAro(sr),chocA:assarChocalho(sr,0x11223344),chocB:assarChocalho(sr,0x55667788),
pandeiro:assarPandeiro(sr),ir:assarIR(sr),noise};
BANCO_CACHE.set(sr,b);return b;
}
function montarBufs(c,b){
const cache={};
const mk=a=>{const bf=c.createBuffer(1,a.length,c.sampleRate);bf.copyToChannel(a,0);return bf;};
return k=>cache[k]||(cache[k]=k.startsWith('p')&&k.length==2?mk(b.piano[+k[1]]):mk(b[k]));
}
// ---------- Motor Offline Enxuto (7 buses estéreo largos + Samples lazy + PeriodicWave) ----------
function criarMotorOff(c,ecoSeg,gainVal){
const b=obterBanco(c.sampleRate),getB=montarBufs(c,b);
const hpf=c.createBiquadFilter();hpf.type=HP;hpf.frequency.value=28;hpf.Q.value=.7;
const comp=c.createDynamicsCompressor();comp.threshold.value=-9.5;comp.knee.value=8;comp.ratio.value=3.6;comp.attack.value=.006;comp.release.value=.13;
const outG=c.createGain();outG.gain.value=gainVal*.98;
const rv=c.createConvolver();rv.buffer=getB('ir');const rw=c.createGain();rw.gain.value=.28;
const revS=c.createGain();revS.gain.value=1;revS.connect(rv);rv.connect(rw);rw.connect(hpf);
const delIn=c.createGain();delIn.gain.value=1;const dL=c.createDelay(1.2),dR=c.createDelay(1.2);dL.delayTime.value=ecoSeg;dR.delayTime.value=ecoSeg;
const fL=c.createBiquadFilter();fL.type=LP;fL.frequency.value=3200;const fR=c.createBiquadFilter();fR.type=LP;fR.frequency.value=2800;
const fbL=c.createGain();fbL.gain.value=.36;const fbR=c.createGain();fbR.gain.value=.34;const wd=c.createGain();wd.gain.value=.46;
delIn.connect(dL);dL.connect(fL);fL.connect(fbL);fbL.connect(dR);dR.connect(fR);fR.connect(fbR);fbR.connect(dL);
if(c.createStereoPanner){const pL=c.createStereoPanner(),pR=c.createStereoPanner();pL.pan.value=-.94;pR.pan.value=.94;fL.connect(pL);pL.connect(wd);fR.connect(pR);pR.connect(wd);}else{fL.connect(wd);fR.connect(wd);}
wd.connect(hpf);hpf.connect(comp);comp.connect(outG);outG.connect(c.destination);
// 7 buses estéreo largos (27 nós fixos vs 73 na v3.0)
const bus={};const mkBus=(k,pan,wet,eco)=>{
const g=c.createGain();let t=g;
if(pan&&c.createStereoPanner){const pn=c.createStereoPanner();pn.pan.value=pan;g.connect(pn);t=pn;}
t.connect(hpf);if(wet>0){const wg=c.createGain();wg.gain.value=wet;t.connect(wg);wg.connect(revS);}
if(eco>0){const dg=c.createGain();dg.gain.value=eco;t.connect(dg);dg.connect(delIn);}
bus[k]=g;return g;
};
mkBus('midL',-.52,.36,.2);mkBus('midR',.52,.36,.2);
mkBus('leadL',-.46,.48,.3);mkBus('leadR',.48,.46,.22);
mkBus('wideL',-.82,.54,.3);mkBus('wideR',.82,.54,.3);
mkBus('percC',0,.1,0);
const pwC=c.createPeriodicWave(new Float32Array([0,0,0,0,0,0]),new Float32Array([0,1,.52,.32,.18,.1]));
const pwV=c.createPeriodicWave(new Float32Array([0,0,0,0,0,0,0,0]),new Float32Array([0,1,.55,.42,.28,.2,.14,.08]));
const busOf=(inst,pan)=>{
if(inst=='bumbo'||inst=='baixo')return bus.percC;
if(inst=='flauta')return bus.leadL;
if(inst=='violino')return bus.leadR;
if(inst=='trompa'||inst=='sino')return pan<0?bus.leadL:bus.leadR;
if(inst=='cordas'||inst=='celesta'||inst=='aro'||inst=='chocalho'||inst=='pandeiro')return pan<0?bus.wideL:bus.wideR;
return pan<0?bus.midL:bus.midR;
};
const playS=(out,buf,t,rate,amp,dur,atk=.003)=>{
const s=c.createBufferSource(),g=c.createGain();s.buffer=buf;if(rate!=1)s.playbackRate.setValueAtTime(rate,t);
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(amp,t+atk);
const fim=Math.min(buf.duration/rate,dur);g.gain.setValueAtTime(amp,t+Math.max(atk,fim-.05));g.gain.exponentialRampToValueAtTime(.0001,t+Math.max(atk+.01,fim));
s.connect(g);g.connect(out);s.start(t);s.stop(t+fim+.02);
};
let chocSeq=0;
function nota(inst,nm,t,d,a,pan=0,ex0=0){
const perc=inst=='bumbo'||inst=='aro'||inst=='chocalho'||inst=='pandeiro';
const f=perc?0:Hz(nm);if(!perc&&!(f>0))return;
const out=busOf(inst,pan);
if(inst=='violao')playS(out,getB('violao'),t,Math.max(.25,Math.min(4,f/146.83)),a*1.75,d+.42,.004);
else if(inst=='harpa')playS(out,getB('harpa'),t,Math.max(.25,Math.min(4,f/293.66)),a*.64,d+.42,.004);
else if(inst=='piano'){const ix=f<196?0:f<392?1:2,base=ix==0?130.81:ix==1?261.63:523.25;playS(out,getB('p'+ix),t,Math.max(.4,Math.min(2.5,f/base)),a*1.08,d+.45,.004);}
else if(inst=='sino')playS(out,getB('sino'),t,Math.max(.35,Math.min(3.5,f/293.66)),a*.48,d+.15,.006);
else if(inst=='celesta')playS(out,getB('celesta'),t,Math.max(.4,Math.min(2.5,f/1046.5)),a*1.1,d+.48,.003);
else if(inst=='bumbo')playS(out,getB('bumbo'),t,1,a*1.08,.25,.002);
else if(inst=='aro')playS(out,getB('aro'),t,1,a,.11,.002);
else if(inst=='chocalho')playS(out,getB((chocSeq++&1)?'chocB':'chocA'),t,1,a,.06,.002);
else if(inst=='pandeiro')playS(out,getB('pandeiro'),t,1,a*1.08,.16,.002);
else if(inst=='baixo'){
const o=c.createOscillator(),fl=c.createBiquadFilter(),g=c.createGain();
o.setPeriodicWave(pwC);o.frequency.setValueAtTime(f,t);fl.type=LP;fl.frequency.value=480;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.18,t+.022);g.gain.exponentialRampToValueAtTime(.0001,t+d+.22);
o.connect(fl);fl.connect(g);g.connect(out);o.start(t);o.stop(t+d+.26);
}
else if(inst=='cordas'){
const o=c.createOscillator(),fl=c.createBiquadFilter(),g=c.createGain();
o.setPeriodicWave(pwC);o.frequency.setValueAtTime(f,t);o.detune.value=pan<0?-6:6;
fl.type=LP;fl.frequency.setValueAtTime(650,t);fl.frequency.linearRampToValueAtTime(1900,t+d*.45);fl.frequency.linearRampToValueAtTime(780,t+d);
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.18,t+Math.min(.38,d*.3));g.gain.setValueAtTime(a*1.06,t+Math.max(.42,d-.35));g.gain.exponentialRampToValueAtTime(.0001,t+d+.85);
o.connect(fl);fl.connect(g);g.connect(out);o.start(t);o.stop(t+d+.9);
}
else if(inst=='violino'){
const o=c.createOscillator(),lfo=c.createOscillator(),lg=c.createGain(),f1=c.createBiquadFilter(),g=c.createGain();
o.setPeriodicWave(pwV);const sf=ex0?f*.965:f;o.frequency.setValueAtTime(sf,t);if(ex0)o.frequency.exponentialRampToValueAtTime(f,t+.055);
lfo.frequency.value=5.6;lg.gain.setValueAtTime(.0001,t);lg.gain.linearRampToValueAtTime(Math.min(11,f*.013),t+Math.min(.22,d*.45));
lfo.connect(lg);lg.connect(o.frequency);f1.type=BP;f1.frequency.value=920;f1.Q.value=.9;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.56,t+.042);g.gain.setValueAtTime(a*1.36,t+Math.max(.06,d-.08));g.gain.exponentialRampToValueAtTime(.0001,t+d+.22);
o.connect(f1);f1.connect(g);g.connect(out);o.start(t);lfo.start(t);o.stop(t+d+.25);lfo.stop(t+d+.25);
}
else if(inst=='trompa'){
const o=c.createOscillator(),fl=c.createBiquadFilter(),g=c.createGain();
o.type=SW;o.frequency.setValueAtTime(f,t);o.detune.value=pan<0?-4:4;
fl.type=LP;fl.frequency.setValueAtTime(320,t);fl.frequency.exponentialRampToValueAtTime(1950,t+Math.min(.22,d*.35));fl.frequency.exponentialRampToValueAtTime(950,t+d);fl.Q.value=2.1;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.56,t+.085);g.gain.setValueAtTime(a*1.36,t+Math.max(.12,d-.16));g.gain.exponentialRampToValueAtTime(.0001,t+d+.32);
o.connect(fl);fl.connect(g);g.connect(out);o.start(t);o.stop(t+d+.36);
}
else if(inst=='flauta'){
const o=c.createOscillator(),lfo=c.createOscillator(),lg=c.createGain(),fl=c.createBiquadFilter(),g=c.createGain();
o.setPeriodicWave(pwC);if(ex0){o.frequency.setValueAtTime(f*1.122,t);o.frequency.setValueAtTime(f,t+.045);}else o.frequency.setValueAtTime(f,t);
lfo.frequency.value=5.4;lg.gain.setValueAtTime(.0001,t);lg.gain.linearRampToValueAtTime(Math.min(8,f*.009),t+Math.min(.24,d*.45));
lfo.connect(lg);lg.connect(o.frequency);fl.type=LP;fl.frequency.value=3800;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.08,t+.03);g.gain.setValueAtTime(a*.96,t+Math.max(.05,d-.08));g.gain.exponentialRampToValueAtTime(.0001,t+d+.18);
o.connect(fl);fl.connect(g);g.connect(out);o.start(t);lfo.start(t);o.stop(t+d+.22);lfo.stop(t+d+.22);
const s=c.createBufferSource(),bf2=c.createBiquadFilter(),ng=c.createGain();s.buffer=getB('noise');bf2.type=BP;bf2.frequency.value=Math.min(4200,Math.max(1500,f*2.5));bf2.Q.value=2.8;
ng.gain.setValueAtTime(.0001,t);ng.gain.linearRampToValueAtTime(a*.2,t+.012);ng.gain.exponentialRampToValueAtTime(.0001,t+.052);s.connect(bf2);bf2.connect(ng);ng.connect(out);s.start(t,.02,.07);s.stop(t+.08);
}
}
return{nota,outG};
}
let srOffCache=0;
function escolherSROff(ctx){
if(srOffCache)return srOffCache;
for(const sr of[28000,22050,ctx?.sampleRate||44100]){try{new OfflineAudioContext(2,64,sr);return srOffCache=sr;}catch{}}
return srOffCache=44100;
}
function podarBuffer(c,srcBuf,inicioSeg,durSeg){
const sr=srcBuf.sampleRate,i0=Math.max(0,Math.floor(inicioSeg*sr)),len=Math.max(1,Math.min(srcBuf.length-i0,Math.ceil(durSeg*sr)));
const out=c.createBuffer(2,len,sr);
for(let ch=0;ch<2;ch++)out.getChannelData(ch).set(srcBuf.getChannelData(ch).subarray(i0,i0+len));
return out;
}
export function criarMusica(opcoes={}){
const injetado=!!opcoes.ctx,destFixo=opcoes.destino||null;
let ctx=opcoes.ctx||null,bgmG,limiter;
const prefs=injetado?{volMusica:.65,mudoMusica:false}:lerPrefs();
let modo='login',faixaId='login',tocando=false,autoRevezar=true,duck=1,timer=null,pistaA=null,pistaB=null,visivel=true,gerGlobal=0;
const faixaDe=id=>FAIXAS.find(f=>f.id==id)||FAIXAS[0];
function ligarRT(c){
ctx=c;bgmG=c.createGain();bgmG.gain.value=curvaVol(prefs.volMusica,prefs.mudoMusica)*duck;
limiter=c.createDynamicsCompressor();limiter.threshold.value=-1.8;limiter.knee.value=1;limiter.ratio.value=16;limiter.attack.value=.001;limiter.release.value=.06;
bgmG.connect(limiter);limiter.connect(destFixo||c.destination);
if(!injetado&&typeof c.addEventListener=='function')c.addEventListener('statechange',()=>{if(c.state=='running'&&tocando&&visivel){ligarTimer();bombear();}});
}
if(ctx)ligarRT(ctx);
function desbloquear(){
if(!ctx){
const ACtx=typeof window!='undefined'&&(window.AudioContext||window.webkitAudioContext);if(!ACtx)return false;
try{ligarRT(new ACtx({latencyHint:'playback'}));}catch{try{ligarRT(new ACtx());}catch{return false;}}
}
if(ctx.state!='running'&&typeof ctx.resume=='function')try{ctx.resume().catch(()=>{});}catch{}
return true;
}
const conectarAnalisador=a=>{if(!limiter||!a)return false;try{limiter.connect(a);return true;}catch{return false;}};
function aplicarGain(){if(!bgmG||!ctx)return;const now=ctx.currentTime,a=curvaVol(prefs.volMusica,prefs.mudoMusica||!visivel)*duck;try{if(typeof bgmG.gain.cancelAndHoldAtTime=='function')bgmG.gain.cancelAndHoldAtTime(now);else{bgmG.gain.cancelScheduledValues(now);bgmG.gain.setValueAtTime(bgmG.gain.value,now);}bgmG.gain.setTargetAtTime(a,now,.06);}catch{bgmG.gain.value=a;}}
async function renderizarBlocoOffline(faixa,compIni,nComp,comPre,caudaFim,loop){
const sr=escolherSROff(ctx),bt=faixa.comp=='6/8'?.25:60/faixa.bpm;
const pre=comPre?Math.min(2.6,Math.max(1.5,faixa.durComp)):0;
const dur=nComp*faixa.durComp+caudaFim,total=pre+dur+XFADE;
const off=new OfflineAudioContext(2,Math.ceil(total*sr),sr),m=criarMotorOff(off,faixa.eco,1);
const c0=comPre?compIni-1:compIni,cFim=caudaFim>0?compIni+nComp:compIni+nComp+1;
for(let ci=c0;ci<cFim;ci++){
if(!loop&&ci<0)continue;
if(!loop&&ci>=faixa.total)break;
const c=((ci%faixa.total)+faixa.total)%faixa.total,tBase=pre+(ci-compIni)*faixa.durComp;
for(const[inst,nm,b,d,g,pn,ex]of notasCompasso(faixa.id,c)){const tt=tBase+b*bt;if(tt>=0&&tt<total)m.nota(inst,nm,tt,d*bt,g,pn,ex);}
}
const buf=await off.startRendering();
return{buf:podarBuffer(off,buf,pre,dur+XFADE),dur,tail:caudaFim};
}
function limparPista(p){if(!p)return;for(const s of p.fontes){try{s.onended=null;s.stop();s.disconnect();}catch{}}p.fontes.clear();try{p.gain.disconnect();}catch{}}
function criarPista(id,inicioSeg=0,fade=0){
const f=faixaDe(id),g=ctx.createGain(),now=ctx.currentTime;g.connect(bgmG);
if(fade>0){g.gain.setValueAtTime(.0001,now);g.gain.linearRampToValueAtTime(1,now+fade);}else g.gain.value=1;
const comp=Math.max(0,Math.min(f.total-1,Math.floor(inicioSeg/f.durComp)));
return{id:f.id,gain:g,ger:++gerGlobal,compIni:comp,posComp:comp,nextCtxT:now+.04,inicioCtx:now-comp*f.durComp,fimFaixaCtx:0,renderizando:false,agendouFim:false,primeiro:true,fontes:new Set()};
}
function matarPista(p,fade=2.2){
if(!p)return;p.ger=-1;const now=ctx.currentTime;
try{p.gain.gain.cancelScheduledValues(now);p.gain.gain.setValueAtTime(Math.max(.0001,p.gain.gain.value),now);p.gain.gain.linearRampToValueAtTime(.0001,now+fade);}catch{}
setTimeout(()=>{limparPista(p);if(pistaB===p)pistaB=null;},Math.round(fade*1000+200));
}
function bombear(){
if(!tocando||!ctx||ctx.state!='running'||!pistaA||injetado||prefs.mudoMusica||prefs.volMusica<=0)return;
const p=pistaA,f=faixaDe(p.id),now=ctx.currentTime;
if(p.agendouFim&&modo=='jogo'&&autoRevezar&&ORDEM_JOGO.includes(f.id)&&now>=p.fimFaixaCtx-CRUZAR){
trocarPara(ORDEM_JOGO[(ORDEM_JOGO.indexOf(f.id)+1)%ORDEM_JOGO.length],CRUZAR,0);return;
}
if(p.nextCtxT<now-.02){const d=now+.04-p.nextCtxT;p.nextCtxT+=d;p.inicioCtx+=d;if(p.fimFaixaCtx)p.fimFaixaCtx+=d;}
if(p.renderizando||p.agendouFim||p.nextCtxT-now>=LOOK)return;
const loop=!(modo=='jogo'&&autoRevezar&&ORDEM_JOGO.includes(f.id));
const nAlvo=p.primeiro?2:4;
const nComp=loop?nAlvo:Math.min(nAlvo,f.total-p.posComp);
if(nComp<=0){p.agendouFim=true;p.fimFaixaCtx=p.nextCtxT;return;}
const cauda=!loop&&p.posComp+nComp>=f.total?3.2:0;
const comPre=!p.primeiro||p.compIni>0;
const ger=p.ger,compAt=p.posComp;p.renderizando=true;
renderizarBlocoOffline(f,compAt,nComp,comPre,cauda,loop).then(({buf,dur})=>{
p.renderizando=false;if(!tocando||pistaA!==p||p.ger!==ger||!ctx)return;
const tNow=ctx.currentTime;
if(p.nextCtxT<tNow){const d=tNow+.04-p.nextCtxT;p.nextCtxT+=d;p.inicioCtx+=d;if(p.fimFaixaCtx)p.fimFaixaCtx+=d;}
const tPlay=p.nextCtxT,src=ctx.createBufferSource(),cg=ctx.createGain();
src.buffer=buf;src.connect(cg);cg.connect(p.gain);
if(!p.primeiro){cg.gain.setValueAtTime(.0001,tPlay);cg.gain.linearRampToValueAtTime(1,tPlay+XFADE);}else cg.gain.setValueAtTime(1,tPlay);
if(!cauda){cg.gain.setValueAtTime(1,tPlay+dur);cg.gain.linearRampToValueAtTime(.0001,tPlay+dur+XFADE);}
src.onended=()=>{p.fontes.delete(src);try{src.disconnect();cg.disconnect();}catch{}};
p.fontes.add(src);src.start(tPlay,0,Math.min(buf.duration,dur+XFADE));
const avanco=cauda?dur-cauda:dur;p.nextCtxT=tPlay+avanco;
if(loop)p.posComp=(compAt+nComp)%f.total;else{p.posComp=compAt+nComp;if(p.posComp>=f.total){p.agendouFim=true;p.fimFaixaCtx=p.nextCtxT;}}
p.primeiro=false;
if(p.nextCtxT-ctx.currentTime<LOOK&&!p.agendouFim)bombear();
}).catch(()=>{p.renderizando=false;});
}
const ligarTimer=()=>{if(!timer&&!injetado)timer=setInterval(bombear,TICK);};
const desligarTimer=()=>{if(timer){clearInterval(timer);timer=null;}};
function trocarPara(id,fade=2.6,inicio=0){
if(!ctx&&!desbloquear())return false;
faixaId=faixaDe(id).id;const ant=pistaA;pistaA=criarPista(faixaId,inicio,fade);
if(ant){if(pistaB)limparPista(pistaB);pistaB=ant;matarPista(ant,fade);}
tocando=true;ligarTimer();bombear();return true;
}
function tocarFaixa(id,{fade=2,inicio=0}={}){if(!desbloquear())return false;const f=faixaDe(id);modo=f.id=='login'?'login':'jogo';return trocarPara(f.id,fade,inicio);}
function definirModo(m){
const nm=m=='jogo'?'jogo':'login',okF=nm=='login'?faixaId=='login':ORDEM_JOGO.includes(faixaId);
if(nm==modo&&pistaA&&tocando&&okF)return true;
modo=nm;const alvo=nm=='login'?'login':ORDEM_JOGO.includes(faixaId)?faixaId:ORDEM_JOGO[0];
if(!ctx)return(faixaId=alvo,true);return trocarPara(alvo,2.8,0);
}
const pausar=()=>{tocando=false;desligarTimer();if(ctx&&typeof ctx.suspend=='function'&&!injetado)try{ctx.suspend().catch(()=>{});}catch{}};
const retomar=()=>{if(!desbloquear())return false;if(!pistaA)return trocarPara(faixaId,1.5,0);tocando=true;ligarTimer();bombear();return true;};
const buscar=seg=>{const f=faixaDe(faixaId);return ctx?trocarPara(f.id,.4,Math.max(0,Math.min(f.dur-.1,Number(seg)||0))):false;};
const setAutoRevezar=b=>{autoRevezar=!!b;};
const atenuar=a=>{duck=a?.42:1;aplicarGain();};
const setVolume=v=>{prefs.volMusica=clamp01(Number(v));if(!injetado)salvarPrefs(prefs);aplicarGain();if(!prefs.mudoMusica&&prefs.volMusica>0)bombear();};
const setMudo=m=>{prefs.mudoMusica=!!m;if(!injetado)salvarPrefs(prefs);aplicarGain();if(!prefs.mudoMusica&&prefs.volMusica>0)bombear();};
const listarFaixas=()=>FAIXAS.map(({id,titulo,bpm,comp,total,dur,refraoSeg,secoes})=>({id,titulo,bpm,comp,totalCompassos:total,duracao:dur,refraoSeg,secoes}));
function estado(){
const f=faixaDe(faixaId),tempo=pistaA&&ctx?Math.max(0,((ctx.currentTime-pistaA.inicioCtx)%f.dur+f.dur)%f.dur):0;
const compasso=Math.min(f.total,Math.floor(tempo/f.durComp)+1);
let secao=f.secoes[0][1];for(const[cs,nm]of f.secoes)if(compasso-1>=cs)secao=nm;
return{tocando,modo,faixa:f.id,titulo:f.titulo,tempo,duracao:f.dur,compasso,totalCompassos:f.total,secao,vol:prefs.volMusica,mudo:prefs.mudoMusica,autoRevezar};
}
function renderizarTrecho(ctxOff,id,inicioSeg,durSeg){
const f=faixaDe(id),gv=curvaVol(prefs.volMusica,prefs.mudoMusica)*duck*.98,m=criarMotorOff(ctxOff,f.eco,1);
if(gv>.0001)m.outG.gain.value=gv;else m.outG.gain.value=0;
const bt=f.comp=='6/8'?.25:60/f.bpm,seam=id!='login'&&ORDEM_JOGO.includes(id)&&inicioSeg+durSeg>f.dur;
const c0=Math.max(id=='login'?Math.floor((inicioSeg-3)/f.durComp):0,Math.floor((inicioSeg-3)/f.durComp)),c1=Math.ceil((inicioSeg+durSeg+.1)/f.durComp);
if(seam){
const cf=CRUZAR,ts=Math.max(0,f.dur-cf-inicioSeg),te=Math.max(ts+.05,f.dur-inicioSeg);
if(gv>.0001){m.outG.gain.setValueAtTime(gv,0);m.outG.gain.setValueAtTime(gv,ts);m.outG.gain.linearRampToValueAtTime(.0001,te);}
const f2=faixaDe(ORDEM_JOGO[(ORDEM_JOGO.indexOf(id)+1)%ORDEM_JOGO.length]),bt2=f2.comp=='6/8'?.25:60/f2.bpm;
const m2=criarMotorOff(ctxOff,f2.eco,0);
if(gv>.0001){m2.outG.gain.setValueAtTime(.0001,0);m2.outG.gain.setValueAtTime(.0001,ts);m2.outG.gain.linearRampToValueAtTime(gv,ts+cf);}
for(let c=0;c<f2.total&&ts+c*f2.durComp<durSeg+.1;c++)
for(const[inst,nm,b,d,amp,pan,ex]of notasCompasso(f2.id,c)){const tt=ts+c*f2.durComp+b*bt2;if(tt>=0&&tt<=durSeg)m2.nota(inst,nm,tt,d*bt2,amp,pan,ex);}
}
for(let ci=c0;ci<=c1;ci++){
if(id!='login'&&ci>=f.total)break;
const c=((ci%f.total)+f.total)%f.total,tBase=ci*f.durComp-inicioSeg;
for(const[inst,nm,b,d,amp,pan,ex]of notasCompasso(f.id,c)){
const tt=tBase+b*bt;if(tt>durSeg||tt+d*bt+.5<0)continue;
if(tt>=-.01)m.nota(inst,nm,Math.max(0,tt),d*bt,amp,pan,ex);
else if(inst=='cordas'||inst=='baixo'||inst=='sino'){const rest=d*bt+tt;if(rest>.25)m.nota(inst,nm,0,rest,amp*.8,pan,ex);}
}
}
return true;
}
if(!injetado&&typeof document!='undefined')document.addEventListener('visibilitychange',()=>{
visivel=!document.hidden;aplicarGain();
if(document.hidden){desligarTimer();if(ctx&&ctx.state=='running'&&typeof ctx.suspend=='function')try{ctx.suspend().catch(()=>{});}catch{}}
else if(tocando){if(ctx&&ctx.state!='running'&&typeof ctx.resume=='function')try{ctx.resume().catch(()=>{});}catch{}ligarTimer();bombear();}
});
return{desbloquear,getCtx:()=>ctx,conectarAnalisador,tocarFaixa,pausar,retomar,buscar,definirModo,setAutoRevezar,atenuar,setVolume,setMudo,estado,listarFaixas,renderizarTrecho};
}
