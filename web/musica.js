// Trilha original v2 de Vale dos Ecos (Web Audio API, zero MP3).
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
const CRUZAR=3,FRENTE=.6,URGENTE=.2,ATRASO=.05,POR_PASSO=6; // segundos (POR_PASSO: notas criadas por passo de 25 ms)
function notasCompasso(id,c){
const ev=[]; // [inst,nota,beat,dur,gain,pan,extra]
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
if(id=='login'){ // 36 compassos, 96 BPM 4/4, F Maior / Dm (90.0s exatos!)
const pI=['Dm9','Bbmaj7','F','C','Dm9','Bbmaj7','C','F'];
const pV=['Dm9','C','Bbmaj7','C','F','C','Gm7','C7sus4','Bbmaj7','C'];
const pR=['F','CE','Dm7','Bbmaj7','F','C','Gm7','C7sus4','Dm7','Bbmaj7','C','F'];
const pC=['Bbmaj7','C','Dm9','Bbmaj7','C','Dm9'];
const nm=c<8?pI[c]:c<18?pV[c-8]:c<30?pR[c-18]:pC[c-30];
const [r,ch]=AC[nm];
if(c<8){ // Intro (0..7)
if(c==0||c==4)add('sino',c==0?'D4':'A4',0,4.5,.105,c?-.35:.35);
arp('harpa',ch,[0,2,1,3,2,4],.66,1.8,.13,-.1);
if(c>=4)pno(ch,[0],3.2,.09);
if(c>=2)add('baixo',r,0,3.6,.14,0);
crd(ch,.032);
}else if(c<18){ // Verso (8..17): flauta + violao + groove
grv4(1,c);bx(r,ch[1],1.6,.17);
str(ch,[0,1.5,2.5,3.5],.65,.082,-.54);
if(c%2==0)pno(ch,[0,2],1.4,.058);
crd(ch,.042);
const m=[
'D4:1 A4:1 G4:.5 F4:.5 E4:1','G4:1.5 A4:.5 E4:2','F4:1 A4:1 C5:1.5 Bb4:.5','G4:2.5 ~:1.5',
'A4:1 C5:1 D5:1 C5:.5 A4:.5','G4:1.5 E4:.5 C4:1.5 ~:.5','D4:1 F4:1 A4:1 G4:1','G4:2 C5:1 A4:1',
'Bb4:1.5 A4:.5 F4:1 D4:1','E4:1 G4:1 C5:2',
][c-8];
fl(P(m),.19,1);
}else if(c<30){ // Refrao Epico (18..29): violino + trompa + pandeiro!
grv4(3,c);bx(r,ch[2],1.4,.28);add('baixo',ch[0],3.5,.5,.18,0);
str(ch,[0,1,2,3],.6,.115,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.11);crd(ch,.095);
if(c==18||c==24||c==29)add('sino',c==29?'F5':'F4',0,4.5,.105,.42);
const mV=[
'F5:1.5 C5:.5 D5:1 A4:1','C5:1.5 G4:.5 A4:1.5 ~:.5','D5:1 F5:1 A5:1.5 G5:.5','F5:1.5 D5:.5 Bb4:2',
'A4:1 C5:1 F5:1.5 E5:.5','G5:1.5 E5:.5 C5:1.5 ~:.5','Bb4:1 D5:1 G5:1 F5:1','E5:1.5 C5:1 G4:1.5',
'A4:1 D5:1 F5:1.5 E5:.5','D5:1 F5:1 Bb5:1.5 A5:.5','G5:1.5 E5:.5 C5:1 E5:1','F5:3 ~:1',
][c-18];
vl(P(mV),.235,1);
tr(P(['F3:2 C4:2','C4:2 G3:2','D3:2 A3:2','Bb3:2 F3:2','F3:2 A3:2','C4:2 G3:2','G3:2 D4:2','C4:3 ~:1','D3:2 A3:2','Bb3:2 D4:2','C4:2 E4:2','F3:3.5 ~:.5'][c-18]),.12);
cel(P(c%2?'C6:.5 ~:1 A5:.5 ~:1 F5:1':'~:.5 F5:.5 A5:.5 C6:1 ~:1.5'),.09);
}else{ // Coda (30..35) -> emenda 1:30 -> 0:00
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
else if(id=='vale_manha'){ // 84 compassos, 112 BPM 4/4, Sol Maior / Em (180.0s exatos!)
const p8=['G','D','Em7','C','G','D','C','D'];
const pP=['Em7','C','G','D','Em7','C','Am7','D'];
const pO=['D5','A5','G','D5','G','D5','D5','A5'];
const nm=c<8?['G','D','Em7','C','G','C','D','D'][c]
:c<24?p8[(c-8)%8]:c<40?p8[(c-24)%8]:c<56?pP[(c-40)%8]:c<76?p8[(c-56)%8]:pO[c-76];
const [r,ch]=AC[nm];
if(c<8){ // Intro (0..7)
arp('harpa',ch,[0,2,3,4,3,2],.62,1.6,.135,.08);
if(c==0||c==4)add('sino',c?'D5':'G4',0,4,.12,.3);
if(c>=4)fl(P(c==4?'G4:1 A4:1 B4:1.5 D5:.5':c==5?'E5:1.5 D5:.5 C5:2':c==6?'A4:1 B4:1 D5:2':'D5:2.5 ~:1.5'),.145,1);
crd(ch,.032);
}else if(c<24){ // Verso A (8..23): flauta celta saltitante
grv4(1,c);bx(r,ch[2],1.3,.16);str(ch,[0,1.5,2,3],.58,.08,-.54);crd(ch,.042);
const m=[
'G4:.5 B4:.5 D5:1 G5:1 F#5:.5 D5:.5','A5:1.5 F#5:.5 D5:1.5 ~:.5','B4:.5 D5:.5 G5:1 F#5:.5 E5:.5 D5:1','E5:1.5 D5:.5 C5:1.5 ~:.5',
'G4:1 B4:.5 D5:.5 G5:1 B5:1','A5:1 F#5:1 D5:1.5 ~:.5','E5:1 C5:.5 E5:.5 G5:1 E5:1','F#5:2 A5:1 D5:1',
'B5:1 G5:.5 D5:.5 G5:1 A5:1','F#5:1.5 D5:.5 A4:1.5 ~:.5','E5:1 G5:.5 B5:.5 A5:1 G5:1','C5:1 E5:1 G5:1.5 ~:.5',
'D5:.5 G5:.5 B5:1 A5:1 G5:1','A5:1.5 F#5:.5 D5:2','G5:1 E5:.5 C5:.5 E5:1 G5:1','A5:2.5 ~:1.5',
][c-8];
fl(P(m),.2,1);
}else if(c<40){ // Refrao 1 (24..39): violino + piano + pandeiro!
grv4(2,c);bx(r,ch[2],1.4,.23);str(ch,[0,1,2,3],.58,.12,-.54);pno(ch,[0,1.5,2.5,3.5],1.1,.125);crd(ch,.1);
if(c==24||c==32)add('sino','G4',0,4.5,.1,.62);
const mV=[
'G5:1.5 D5:.5 B5:1 A5:1','F#5:1.5 A5:.5 D5:1.5 ~:.5','E5:1 G5:1 B5:1.5 A5:.5','G5:1.5 E5:.5 C5:2',
'B5:1 D6:1 B5:1 G5:1','A5:1.5 F#5:.5 D5:2','E5:1 G5:1 C6:1 B5:1','A5:2 D6:1 ~:1',
'G5:1 D5:1 G5:1 B5:1','A5:1.5 D6:.5 A5:1.5 ~:.5','B5:1 G5:1 E5:1 G5:1','E5:1.5 C5:.5 G4:2',
'D5:1 G5:1 B5:1.5 A5:.5','F#5:1.5 D5:.5 A5:2','G5:1 E5:1 C5:1 E5:1','D5:3 ~:1',
][c-24];
vl(P(mV),.235,1);
if(c%2==0)tr(P(['G3:2 D4:2','D3:2 A3:2','E3:2 B3:2','C3:2 G3:2'][(c>>1)%4]),.1);
cel(P(c%2?'D6:.5 ~:1 B5:.5 ~:1 G5:1':'~:.5 G5:.5 B5:.5 D6:1 ~:1.5'),.085);
}else if(c<56){ // Ponte Lago Espelho (40..55)
if(c>=48)grv4(1,c);
bx(r,null,3.2,.16);arp('harpa',ch,[0,2,3,4,2,1],.66,1.8,.135,-.14);crd(ch,.052);
cel(P(c%2?'E6:.5 ~:.5 B5:.5 ~:1 G5:.5 ~:1':'~:.5 G5:.5 D6:.5 ~:1 B5:1 ~:.5'),.11);
if(c%2==0)fl(P(['E5:1.5 B4:1 G4:1.5','C5:1.5 E5:1 G5:1.5','D5:1.5 G5:1 B5:1.5','A4:2 D5:2'][(c>>1)%4]),.145,1);
if(c==40||c==48)add('sino','E5',0,5,.11,.36);
}else if(c<76){ // Refrao 2 + Solo chamada e resposta (56..75)
grv4(3,c);bx(r,ch[2],1.4,.28);str(ch,[0,1,2,3],.58,.115,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.115);crd(ch,.098);
const q=c-56;
if(q==0||q==12)add('sino','G5',0,4.5,.105,-.38);
if(q<8){
vl(P(['G5:1 B5:1 D6:1.5 C6:.5','A5:1.5 F#5:.5 D5:2','B5:1 G5:1 E5:1.5 D5:.5','E5:1 G5:1 C6:2'][q%4]),.24,1);
if(q%2==1)fl(P('G5:.5 A5:.5 B5:1 D6:1 ~:1'),.18,1);
}else{ // Solo dialogo violino <-> flauta
if(q%2==0)vl(P(['B5:.5 D6:.5 G6:1 F#6:.5 D6:.5 B5:1','C6:1 E6:1 G6:1.5 E6:.5'][((q>>1)%2)]),.235,1);
else fl(P(['A5:.5 F#5:.5 D5:1 A5:1 F#5:1','D5:.5 G5:.5 B5:1 A5:1 G5:1'][((q>>1)%2)]),.21,1);
}
tr(P(['G3:2 D4:2','D3:2 A3:2','E3:2 B3:2','C3:2 G3:2'][q%4]),.125);
cel(P(q%2?'G6:.5 ~:1 D6:.5 ~:1 B5:1':'~:.5 D6:.5 G6:.5 B5:1 ~:1.5'),.088);
}else{ // Outro (76..83) pousa em D5/A
bx(r,null,3.2,.15);arp('harpa',ch,[0,2,3,2],1,2.2,.12,0);crd(ch,c<81?.044:.028);
if(c==78)fl(P('D5:1.5 A4:1 G4:1 E4:2'),.12);
if(c==80||c==82)add('sino',c==80?'D4':'A4',0,4.5,.11,.24);
}
}
else if(id=='vale_bruma'){ // 78 compassos, 104 BPM 4/4, D Dorico -> F Maior (180.0s exatos!)
const pV=['Dm','C','Bbmaj7','C','Dm','F','G','A'];
const pR=['F','C','Bbmaj7','Gm7','F','C','Dm','C'];
const pG=['Dm','Gm7','Dm','A','Bbmaj7','C','Dm','A'];
const nm=c<8?['Dm','C','Bbmaj7','A','Dm','C','Gm7','A'][c]
:c<24?pV[(c-8)%8]:c<40?pR[(c-24)%8]:c<56?pG[(c-40)%8]:c<72?pR[(c-56)%8]:['A5','D5','A5','D5','A5','D5'][c-72];
const [r,ch]=AC[nm];
if(c<8){ // Intro ostinato pulsante (0..7)
arp('harpa',ch,[0,2,3,2,0,2,3,2],.5,.95,.125,-.18);
if(c>=4)pno(ch,[0,2],1.4,.085);
if(c==0||c==4)add('sino','D4',0,4.5,.13,-.35);
crd(ch,.034);
}else if(c<24){ // Verso A (8..23): dueto violino + flauta
grv4(1,c);bx(r,ch[2],1.4,.17);str(ch,[0,1.5,2.5,3.5],.62,.082,-.54);crd(ch,.05);
const q=(c-8)%8;
vl(P(['D5:1.5 F5:.5 A5:1 G5:1','E5:2 C5:1 ~:1','D5:1 F5:1 Bb5:1.5 A5:.5','G5:2.5 ~:1.5',
'A5:1 G5:1 F5:1 D5:1','C5:1.5 F5:.5 A5:1.5 ~:.5','B4:1 D5:1 G5:1.5 F5:.5','E5:3 ~:1'][q]),.2,1);
if(c>=16)fl(P(['A4:1.5 D5:.5 E5:1 C5:1','G4:2 E4:1 ~:1','F4:1 Bb4:1 D5:1.5 C5:.5','C5:2.5 ~:1.5'][q%4]),.155,1);
}else if(c<40){ // Refrao 1 (24..39): trompa heroica em F / Bb!
grv4(2,c);bx(r,ch[2],1.4,.27);str(ch,[0,1,2,3],.58,.11,-.32);pno(ch,[0,1.5,2.5,3.5],1.1,.115);crd(ch,.094);
const q=(c-24)%8;if(q==0)add('sino','F4',0,4.5,.105,.42);
tr(P(['F3:1.5 C4:1 F4:1.5','C4:2 G3:2','Bb3:1.5 D4:1 F4:1.5','G3:2 D4:2','F3:2 A3:2','C4:2 E4:2','D3:2 A3:2','C4:3 ~:1'][q]),.13);
vl(P(['A5:1.5 F5:.5 C6:1 A5:1','G5:1.5 E5:.5 C5:2','D5:1 F5:1 Bb5:1.5 A5:.5','G5:1 Bb5:1 D6:2',
'C6:1.5 A5:.5 F5:1.5 ~:.5','E5:1 G5:1 C6:1.5 G5:.5','A5:1 F5:1 D5:1 F5:1','E5:3 ~:1'][q]),.225,1);
cel(P(c%2?'F6:.5 ~:1 C6:.5 ~:1 A5:1':'~:.5 A5:.5 C6:.5 F6:1 ~:1.5'),.082);
}else if(c<56){ // Ponte Grota e Minas (40..55)
if(c>=48)grv4(1,c);
bx(r,ch[0],1.2,.18);arp('harpa',ch,[0,3,2,1,0,2],.66,1.5,.13,.22);crd(ch,.048);
cel(P(c%2?'D6:.5 ~:1 A5:.5 ~:1 F5:.5 ~:.5':'~:.5 G5:.5 D6:.5 ~:1 A5:1 ~:.5'),.11);
if(c%4==0)add('sino','G4',0,5,.12,-.36);
if(c>=44&&c%2==0)fl(P('D5:1.5 A4:1 G4:.5 E4:1'),.14,1);
}else if(c<72){ // Refrao 2 Epico (56..71)
grv4(3,c);bx(r,ch[2],1.4,.28);str(ch,[0,1,2,3],.58,.118,-.34);pno(ch,[0,1.5,2.5,3.5],1.1,.12);crd(ch,.1);
const q=(c-56)%8;if(q==0)add('sino','F5',0,4.5,.105,-.4);
tr(P(['F3:2 C4:2','C4:2 G3:2','Bb3:2 F3:2','G3:2 D4:2','F3:2 A3:2','C4:2 G3:2','D3:2 A3:2','C4:3 ~:1'][q]),.135);
vl(P(['C6:1.5 A5:.5 F5:1 A5:1','G5:1.5 E5:.5 C5:2','D5:1 Bb5:1 D6:1.5 C6:.5','Bb5:1.5 G5:.5 D5:2',
'F5:1 A5:1 C6:1.5 F6:.5','E6:1.5 C6:.5 G5:2','D6:1 A5:1 G5:1 E5:1','C6:3 ~:1'][q]),.24,1);
if(c%2==1)fl(P('A5:.5 C6:.5 F6:1 ~:2'),.17,1);
cel(P(c%2?'C6:.5 F6:.5 ~:1 A5:.5 ~:1.5':'~:.5 A5:.5 C6:.5 F6:1 ~:1.5'),.09);
}else{ // Outro (72..77): A/D sinos -> crossfade
bx(r,null,3.2,.15);arp('harpa',ch,[0,2,3,2],1,2,.115,0);crd(ch,c<76?.042:.026);
if(c==73||c==76)add('sino',c==73?'A4':'D4',0,4.5,.12,.25);
}
}
else { // vale_cinzas: 120 compassos, 6/8 (1.5s/comp = 180.0s exatos!), Dm -> D/G Maior triunfante!
const pV=['Dm','Bb','C','F','Gm','Dm','A','Dm','Dm','Bb','C','A'];
const pR=['F','C','Dm','Bb','F','C','Gm7','C'];
const pP=['Dm','C','Bb','F','Gm','Dm'];
const pX=['D','A','Bm','G','D','A','G','A','Bm','G','D','A','G','D','A'];
const nm=c<12?['Dm','Dm','Bb','C','Dm','Bb','C','F','Gm','Dm','A','A'][c]
:c<36?pV[(c-12)%12]:c<60?pR[(c-36)%8]:c<78?pP[(c-60)%6]:c<108?pX[(c-78)%15]:['G','D','G','D','G','D','G','G','D','G','G','G'][c-108];
const [r,ch]=AC[nm];
if(c<12){ // Intro 6/8 harpa + Grande Sino de Toada (0..11)
arp('harpa',ch,[0,1,2,3,2,1],1,1.8,.13,-.12);
if(c==0||c==6)add('sino',c?'A4':'D3',0,4.8,.105,c?-.32:.32);
crd(ch,.032,6.2);
}else if(c<36){ // Verso A (12..35): balada arrebatadora no violino
grv68(1,c);add('baixo',r,0,5,.17,0);arp('violao',ch,[0,1,2,3,2,1],1,1.5,.092,-.5);crd(ch,.044,6.2);
const m=[
'D5:2 F5:1 A5:2 G5:1','F5:3 D5:3','E5:2 G5:1 C6:2 B5:1','A5:4 ~:2',
'Bb5:2 A5:1 G5:2 D5:1','F5:3 A5:3','A5:2 G5:1 E5:2 C#5:1','D5:4 ~:2',
'D5:3 A5:3','G5:2 F5:1 D5:3','E5:2 G5:1 C6:3','A5:4 ~:2',
][(c-12)%12];
vl(P(m),.22,1);
}else if(c<60){ // Refrao 1 (36..59): trompa + cordas + flauta em F
grv68(2,c);add('baixo',r,0,4.8,.27,0);arp('violao',ch,[0,2,3,4,3,2],1,1.4,.115,-.32);pno(ch,[0,3],2.6,.115);crd(ch,.092,6.2);
const q=(c-36)%8;if(q==0)add('sino','F4',0,4.5,.105,.42);
tr(P(['F3:3 C4:3','C4:3 G3:3','D3:3 A3:3','Bb3:3 F3:3','F3:3 A3:3','C4:3 E4:3','G3:3 D4:3','C4:5 ~:1'][q]),.128);
fl(P(['A5:2 C6:1 F6:2 E6:1','G5:3 C6:3','D5:2 A5:1 G5:2 E5:1','F5:4 ~:2','C6:2 A5:1 F5:3','G5:2 E5:1 C5:3','Bb5:2 A5:1 G5:2 D5:1','E5:4 ~:2'][q]),.195,1);
cel(P(c%2?'F6:1 ~:1 C6:1 ~:3':'~:1 A5:1 F6:1 ~:3'),.085);
}else if(c<78){ // Ponte Picos do Inverno (60..77): estrelada!
arp('harpa',ch,[0,2,3,4,3,2],1,2,.125,.14);crd(ch,.048,6.2);
cel(P(['D6:1 A5:1 E6:2 ~:2','C6:1 G5:1 D6:2 ~:2','Bb5:1 F5:1 D6:2 ~:2','A5:1 F5:1 C6:2 ~:2'][c%4]),.115);
if(c%2==0)fl(P('D5:2 A5:1 G5:2 E5:1'),.155,1);
if(c==60||c==72)add('sino','A4',0,4.8,.125,-.36);
}else if(c<108){ // Climax Final (78..107): ELEVACAO TONAL D - A - Bm - G!
grv68(3,c);add('baixo',r,0,4.8,.3,0);add('baixo',ch[2],3,2,.2,0);
arp('violao',ch,[0,2,3,4,3,2],1,1.35,.12,-.36);pno(ch,[0,3],2.6,.125);crd(ch,.108,6.2);
const q=(c-78)%15;if(q==0||q==8)add('sino','D5',0,4.8,.105,.4);
vl(P(['D5:2 A5:1 G5:2 F#5:1','E5:3 A5:3','B5:2 F#5:1 D5:2 B5:1','G5:3 B5:3',
'A5:2 F#5:1 D5:2 A5:1','C#6:3 A5:3','B5:2 G5:1 D5:3','E5:4 ~:2',
'D6:2 B5:1 F#5:3','G5:2 B5:1 D6:3','A5:2 F#5:1 D5:3','E6:2 C#6:1 A5:3',
'B5:2 G5:1 D5:3','F#5:2 A5:1 D6:3','E6:4 ~:2'][q]),.245,1);
tr(P(['D3:3 A3:3','A3:3 E4:3','B3:3 F#3:3','G3:3 D4:3','D3:3 F#3:3'][q%5]),.14);
if(c%2==0)fl(P('D5:2 A5:1 G5:2 E5:1'),.18,1);
cel(P(c%2?'D6:1 F#6:1 A6:1 ~:3':'A5:1 D6:1 G6:1 ~:3'),.095);
}else{ // Retorno (108..119): desliza para Sol Maior -> crossfade p/ vale_manha!
add('baixo',r,0,5,.15,0);arp('harpa',ch,[0,2,3,2],1.5,2.4,.12,0);crd(ch,c<116?.042:.026,6.2);
if(c==110||c==116)add('sino',c==110?'G4':'D5',0,5,.12,.22);
if(c==112)fl(P('G4:2 B4:1 D5:3'),.125);
}
}
return ev;
}
function criarIRVale(c){
const n=Math.max(1,c.sampleRate*1.15|0),b=c.createBuffer(2,n,c.sampleRate);
const refs=[[.015,.34],[.034,-.26],[.058,.2],[.091,-.15],[.136,.1]];
for(let ch=0;ch<2;ch++){
const d=b.getChannelData(ch),r=lcg(ch?0x7f4a7c15:0x3c6ef372);let lp=0;
for(let i=0;i<n;i++){const t=i/c.sampleRate;lp+=(.36-.24*(t/1.15))*(r()-lp);d[i]=lp*Math.exp(-t*3.8)*.44;}
for(const[dt,am]of refs){const ix=((dt+ch*.0038)*c.sampleRate)|0;if(ix<n)d[ix]+=am*(ch?.93:1);}
}
return b;
}
function criarNoise(c){const n=c.sampleRate,b=c.createBuffer(1,n,c.sampleRate),d=b.getChannelData(0),r=lcg(0x13579bdf);for(let i=0;i<n;i++)d[i]=r();return b;}
function criarKS(c,freq,dur,damp,pick){
const n=Math.max(1,Math.floor(c.sampleRate*dur)),b=c.createBuffer(1,n,c.sampleRate),d=b.getChannelData(0);
const P=Math.max(2,Math.round(c.sampleRate/freq)),dl=new Float32Array(P),r=lcg(pick?0x55aa33cc:0x2468ace0);
let lp=0;for(let i=0;i<P;i++){lp+=.55*(r()-lp);dl[i]=lp*.95;}
let p=0,prev=0;for(let i=0;i<n;i++){const v=dl[p],nx=(v+prev)*.5*damp;prev=v;dl[p]=nx;d[i]=v;p=(p+1)%P;}
return b;
}
export function criarMusica(opcoes={}){
const injetado=!!opcoes.ctx,destFixo=opcoes.destino||null;
let ctx=opcoes.ctx||null,bgmG,limiter,revS,delIn,delL,delR,noiseB,ksViolao,ksHarpa,hpfNode;
const prefs=injetado?{volMusica:.65,mudoMusica:false}:lerPrefs();
let modo='login',faixaId='login',tocando=false,autoRevezar=true,duck=1,timer=null,pistaA=null,pistaB=null,visivel=true;
function ligar(c){
ctx=c;
hpfNode=c.createBiquadFilter();hpfNode.type=HP;hpfNode.frequency.value=28;hpfNode.Q.value=.7;
const busComp=c.createDynamicsCompressor();busComp.threshold.value=-12;busComp.knee.value=10;busComp.ratio.value=4.5;busComp.attack.value=.008;busComp.release.value=.14;
bgmG=c.createGain();bgmG.gain.value=curvaVol(prefs.volMusica,prefs.mudoMusica)*duck;
limiter=c.createDynamicsCompressor();limiter.threshold.value=-2.8;limiter.knee.value=1;limiter.ratio.value=20;limiter.attack.value=.001;limiter.release.value=.06;
if(typeof c.createConvolver=='function'){
const rv=c.createConvolver();rv.buffer=criarIRVale(c);const rw=c.createGain();rw.gain.value=.36;
revS=c.createGain();revS.gain.value=1;revS.connect(rv);rv.connect(rw);rw.connect(hpfNode);
}
delIn=c.createGain();delIn.gain.value=1;delL=c.createDelay(1.2);delR=c.createDelay(1.2);
delL.delayTime.value=.4;delR.delayTime.value=.4;
const fL=c.createBiquadFilter();fL.type=LP;fL.frequency.value=3200;
const fR=c.createBiquadFilter();fR.type=LP;fR.frequency.value=2800;
const fbL=c.createGain();fbL.gain.value=.38;const fbR=c.createGain();fbR.gain.value=.35;
const wetD=c.createGain();wetD.gain.value=.46;
delIn.connect(delL);delL.connect(fL);fL.connect(fbL);fbL.connect(delR);
delR.connect(fR);fR.connect(fbR);fbR.connect(delL);
if(typeof c.createStereoPanner=='function'){
const pL=c.createStereoPanner(),pR=c.createStereoPanner();pL.pan.value=-.94;pR.pan.value=.94;
fL.connect(pL);pL.connect(wetD);fR.connect(pR);pR.connect(wetD);
}else{fL.connect(wetD);fR.connect(wetD);}
wetD.connect(hpfNode);hpfNode.connect(busComp);busComp.connect(bgmG);bgmG.connect(limiter);limiter.connect(destFixo||c.destination);
noiseB=criarNoise(c);
ksViolao=criarKS(c,146.83,2.2,.9955,1); // D3
ksHarpa=criarKS(c,293.66,2.4,.9968,0);  // D4
}
if(ctx)ligar(ctx);
function desbloquear(){
if(!ctx){const AC=typeof window!='undefined'&&(window.AudioContext||window.webkitAudioContext);if(!AC)return false;try{ligar(new AC());}catch{return false;}}
if(ctx.state=='suspended'&&typeof ctx.resume=='function')try{ctx.resume().catch(()=>{});}catch{}
return true;
}
const conectarAnalisador=a=>{if(!limiter||!a)return false;try{limiter.connect(a);return true;}catch{return false;}};
function aplicarGain(){if(!bgmG||!ctx)return;const a=curvaVol(prefs.volMusica,prefs.mudoMusica||!visivel)*duck;try{bgmG.gain.cancelScheduledValues(ctx.currentTime);bgmG.gain.setTargetAtTime(a,ctx.currentTime,.08);}catch{bgmG.gain.value=a;}}
function ajustarEco(f){if(delL&&delR&&ctx){try{delL.delayTime.setTargetAtTime(f.eco,ctx.currentTime,.2);delR.delayTime.setTargetAtTime(f.eco,ctx.currentTime,.2);}catch{delL.delayTime.value=delR.delayTime.value=f.eco;}}}
const faixaDe=id=>FAIXAS.find(f=>f.id==id)||FAIXAS[0];
function ligarInst(g,out,ex,pan=0,wet=.3,eco=0){
let tail=g;if(pan&&typeof ctx.createStereoPanner=='function'){const pn=ctx.createStereoPanner();pn.pan.value=Math.max(-1,Math.min(1,pan));tail.connect(pn);tail=pn;ex.push(pn);}
tail.connect(out);
if(wet>0&&revS){const w=ctx.createGain();w.gain.value=wet;tail.connect(w);w.connect(revS);ex.push(w);}
if(eco>0&&delIn){const d=ctx.createGain();d.gain.value=eco;tail.connect(d);d.connect(delIn);ex.push(d);}
}
const fim=(n,ex)=>{let f=0;n.onended=()=>{if(f)return;f=1;try{n.disconnect();}catch{}for(const x of ex)try{x.disconnect();}catch{};};};
function tocarNota(out,inst,nota,t,d,a,pan=0,ex0=0){
const perc=inst=='bumbo'||inst=='aro'||inst=='chocalho'||inst=='pandeiro';
const f=perc?0:Hz(nota);if(!perc&&!(f>0))return;
const ex=[];
if((inst=='violao'||inst=='harpa')&&ksViolao){
const s=ctx.createBufferSource(),fl=ctx.createBiquadFilter(),g=ctx.createGain();
const base=inst=='violao'?146.83:293.66;s.buffer=inst=='violao'?ksViolao:ksHarpa;
s.playbackRate.setValueAtTime(Math.max(.25,Math.min(4,f/base)),t);
fl.type=LP;fl.frequency.setValueAtTime(inst=='violao'?3600:5200,t);fl.frequency.exponentialRampToValueAtTime(inst=='violao'?1100:1900,t+Math.min(.6,d));
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*2.1,t+.004);g.gain.exponentialRampToValueAtTime(.0001,t+d+.45);
s.connect(fl);fl.connect(g);ex.push(fl,g);ligarInst(g,out,ex,pan,inst=='harpa'?.52:.36,inst=='harpa'?.34:.18);fim(s,ex);s.start(t);s.stop(t+d+.5);
}
else if(inst=='piano'){
const fl=ctx.createBiquadFilter(),g=ctx.createGain();
fl.type=LP;fl.frequency.setValueAtTime(5200,t);fl.frequency.exponentialRampToValueAtTime(1200,t+Math.min(.65,d+.15));fl.Q.value=1.0;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.006);g.gain.exponentialRampToValueAtTime(.0001,t+d+.4);
let main=null;[[1,1,TR],[2,.34,S],[3,.12,S],[4,.05,S]].forEach(([m,amp,tp],i)=>{
const o=ctx.createOscillator(),og=ctx.createGain();o.type=tp;o.frequency.setValueAtTime(f*m,t);if(i)o.detune.value=i*1.5;og.gain.value=amp;
o.connect(og);og.connect(fl);if(i==0)main=o;else ex.push(o);ex.push(og);o.start(t);o.stop(t+d+.45);
});
fl.connect(g);ex.push(fl,g);ligarInst(g,out,ex,pan,.42,.2);fim(main,ex);
if(noiseB){const s=ctx.createBufferSource(),bf=ctx.createBiquadFilter(),ng=ctx.createGain(),nex=[bf,ng];s.buffer=noiseB;bf.type=BP;bf.frequency.value=2200;bf.Q.value=1.5;ng.gain.setValueAtTime(a*.18,t);ng.gain.exponentialRampToValueAtTime(.0001,t+.022);s.connect(bf);bf.connect(ng);ligarInst(ng,out,nex,pan,.1,0);fim(s,nex);s.start(t,.05,.03);s.stop(t+.035);}
}
else if(inst=='violino'){
const o1=ctx.createOscillator(),o2=ctx.createOscillator(),lfo=ctx.createOscillator(),lg=ctx.createGain();
const f1=ctx.createBiquadFilter(),f2=ctx.createBiquadFilter(),lp=ctx.createBiquadFilter(),g=ctx.createGain(),g2=ctx.createGain();
o1.type=SW;o2.type=SQ;g2.gain.value=.22;
const sf=ex0?f*.965:f;o1.frequency.setValueAtTime(sf,t);o2.frequency.setValueAtTime(sf,t);
if(ex0){o1.frequency.exponentialRampToValueAtTime(f,t+.055);o2.frequency.exponentialRampToValueAtTime(f,t+.055);}
lfo.frequency.value=5.6;lg.gain.setValueAtTime(.0001,t);lg.gain.linearRampToValueAtTime(Math.min(11,f*.013),t+Math.min(.22,d*.45));
lfo.connect(lg);lg.connect(o1.frequency);lg.connect(o2.frequency);
f1.type=BP;f1.frequency.value=460;f1.Q.value=1.4;f2.type=BP;f2.frequency.value=1150;f2.Q.value=1.7;lp.type=LP;lp.frequency.value=3800;
const dry=ctx.createGain();dry.gain.value=.4;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a*1.12,t+.045);g.gain.setValueAtTime(a,t+Math.max(.06,d-.08));g.gain.exponentialRampToValueAtTime(.0001,t+d+.22);
o1.connect(lp);o2.connect(g2);g2.connect(lp);lp.connect(f1);lp.connect(f2);lp.connect(dry);f1.connect(g);f2.connect(g);dry.connect(g);
ex.push(o2,lfo,lg,f1,f2,lp,dry,g,g2);ligarInst(g,out,ex,pan,.48,.22);fim(o1,ex);
o1.start(t);o2.start(t);lfo.start(t);o1.stop(t+d+.26);o2.stop(t+d+.26);lfo.stop(t+d+.26);
}
else if(inst=='trompa'){
const o1=ctx.createOscillator(),o2=ctx.createOscillator(),os=ctx.createOscillator(),sg=ctx.createGain(),fl=ctx.createBiquadFilter(),g=ctx.createGain();
o1.type=SW;o2.type=SW;os.type=TR;o1.frequency.setValueAtTime(f,t);o2.frequency.setValueAtTime(f,t);os.frequency.setValueAtTime(f*.5,t);
o1.detune.value=-5;o2.detune.value=5;sg.gain.value=.25;
fl.type=LP;fl.frequency.setValueAtTime(320,t);fl.frequency.exponentialRampToValueAtTime(1950,t+Math.min(.22,d*.35));fl.frequency.exponentialRampToValueAtTime(950,t+d);fl.Q.value=2.2;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.09);g.gain.setValueAtTime(a*.88,t+Math.max(.12,d-.18));g.gain.exponentialRampToValueAtTime(.0001,t+d+.35);
o1.connect(fl);o2.connect(fl);os.connect(sg);sg.connect(fl);fl.connect(g);
ex.push(o2,os,sg,fl,g);ligarInst(g,out,ex,pan,.56,.22);fim(o1,ex);
o1.start(t);o2.start(t);os.start(t);o1.stop(t+d+.4);o2.stop(t+d+.4);os.stop(t+d+.4);
}
else if(inst=='flauta'){
const o1=ctx.createOscillator(),o2=ctx.createOscillator(),o3=ctx.createOscillator(),lfo=ctx.createOscillator(),lg=ctx.createGain(),fl=ctx.createBiquadFilter(),g=ctx.createGain(),g2=ctx.createGain(),g3=ctx.createGain();
o1.type=S;o2.type=TR;o3.type=S;g2.gain.value=.26;g3.gain.value=.08;
if(ex0){o1.frequency.setValueAtTime(f*1.122,t);o1.frequency.setValueAtTime(f,t+.045);}else o1.frequency.setValueAtTime(f,t);
o2.frequency.setValueAtTime(f*2,t);o3.frequency.setValueAtTime(f*3,t);
lfo.frequency.value=5.4;lg.gain.setValueAtTime(.0001,t);lg.gain.linearRampToValueAtTime(Math.min(8,f*.009),t+Math.min(.24,d*.45));
lfo.connect(lg);lg.connect(o1.frequency);lg.connect(o2.frequency);
fl.type=LP;fl.frequency.value=4200;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.032);g.gain.setValueAtTime(a*.88,t+Math.max(.05,d-.08));g.gain.exponentialRampToValueAtTime(.0001,t+d+.18);
o1.connect(fl);o2.connect(g2);g2.connect(fl);o3.connect(g3);g3.connect(fl);fl.connect(g);
ex.push(o2,o3,lfo,lg,fl,g,g2,g3);ligarInst(g,out,ex,pan,.52,.32);fim(o1,ex);
o1.start(t);o2.start(t);o3.start(t);lfo.start(t);o1.stop(t+d+.22);o2.stop(t+d+.22);o3.stop(t+d+.22);lfo.stop(t+d+.22);
if(noiseB){const s=ctx.createBufferSource(),bf=ctx.createBiquadFilter(),ng=ctx.createGain(),nex=[bf,ng];s.buffer=noiseB;bf.type=BP;bf.frequency.value=Math.min(4200,Math.max(1500,f*2.5));bf.Q.value=2.8;ng.gain.setValueAtTime(.0001,t);ng.gain.linearRampToValueAtTime(a*.24,t+.012);ng.gain.exponentialRampToValueAtTime(.0001,t+.055);s.connect(bf);bf.connect(ng);ligarInst(ng,out,nex,pan,.2,0);fim(s,nex);s.start(t,.02,.08);s.stop(t+.09);}
}
else if(inst=='baixo'){
const o1=ctx.createOscillator(),o2=ctx.createOscillator(),o3=ctx.createOscillator(),fl=ctx.createBiquadFilter(),g=ctx.createGain(),g2=ctx.createGain(),g3=ctx.createGain();
o1.type=TR;o2.type=S;o3.type=SW;o1.frequency.setValueAtTime(f,t);o2.frequency.setValueAtTime(f*.5,t);o3.frequency.setValueAtTime(f,t);
g2.gain.value=.32;g3.gain.value=.18;fl.type=LP;fl.frequency.value=480;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.022);g.gain.exponentialRampToValueAtTime(.0001,t+d+.25);
o1.connect(fl);o2.connect(g2);g2.connect(fl);o3.connect(g3);g3.connect(fl);fl.connect(g);
ex.push(o2,o3,fl,g,g2,g3);ligarInst(g,out,ex,0,.12,0);fim(o1,ex);o1.start(t);o2.start(t);o3.start(t);o1.stop(t+d+.3);o2.stop(t+d+.3);o3.stop(t+d+.3);
}
else if(inst=='cordas'){
const fl=ctx.createBiquadFilter(),g=ctx.createGain(),os=[];
fl.type=LP;fl.frequency.setValueAtTime(650,t);fl.frequency.linearRampToValueAtTime(1900,t+d*.45);fl.frequency.linearRampToValueAtTime(780,t+d);
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+Math.min(.38,d*.3));g.gain.setValueAtTime(a*.9,t+Math.max(.42,d-.4));g.gain.exponentialRampToValueAtTime(.0001,t+d+1);
[-8,0,8].forEach(ct=>{const o=ctx.createOscillator(),og=ctx.createGain();o.type=ct?SW:TR;o.frequency.setValueAtTime(f,t);o.detune.value=ct;og.gain.value=ct?.3:.4;o.connect(og);og.connect(fl);os.push(o);ex.push(og);if(ct)ex.push(o);});
fl.connect(g);ex.push(fl,g);ligarInst(g,out,ex,pan,.6,.16);fim(os[1],ex);os.forEach(o=>{o.start(t);o.stop(t+d+1.05);});
}
else if(inst=='sino'){
const c=ctx.createOscillator(),m=ctx.createOscillator(),mg=ctx.createGain(),q=ctx.createOscillator(),qg=ctx.createGain(),fl=ctx.createBiquadFilter(),g=ctx.createGain();
c.type=S;m.type=S;q.type=S;c.frequency.setValueAtTime(f,t);m.frequency.setValueAtTime(f*2.756,t);q.frequency.setValueAtTime(f*1.5,t);
mg.gain.setValueAtTime(f*1.35,t);mg.gain.exponentialRampToValueAtTime(Math.max(1,f*.08),t+d*.88);qg.gain.value=.24;fl.type=LP;fl.frequency.value=5600;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.008);g.gain.exponentialRampToValueAtTime(.0001,t+d);
m.connect(mg);mg.connect(c.frequency);c.connect(fl);q.connect(qg);qg.connect(fl);fl.connect(g);ex.push(m,mg,q,qg,fl,g);
ligarInst(g,out,ex,pan,.62,.42);fim(c,ex);c.start(t);m.start(t);q.start(t);c.stop(t+d+.08);m.stop(t+d+.08);q.stop(t+d+.08);
}
else if(inst=='celesta'){
const o1=ctx.createOscillator(),o2=ctx.createOscillator(),o3=ctx.createOscillator(),g=ctx.createGain(),g2=ctx.createGain(),g3=ctx.createGain(),fl=ctx.createBiquadFilter();
o1.type=S;o2.type=S;o3.type=S;o1.frequency.setValueAtTime(f,t);o2.frequency.setValueAtTime(f*2,t);o3.frequency.setValueAtTime(f*3,t);
g2.gain.setValueAtTime(.34,t);g2.gain.exponentialRampToValueAtTime(.01,t+Math.min(.38,d));g3.gain.value=.1;fl.type=LP;fl.frequency.value=6800;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.003);g.gain.exponentialRampToValueAtTime(.0001,t+d+.5);
o1.connect(fl);o2.connect(g2);g2.connect(fl);o3.connect(g3);g3.connect(fl);fl.connect(g);ex.push(o2,o3,g,g2,g3,fl);
ligarInst(g,out,ex,pan,.55,.52);fim(o1,ex);o1.start(t);o2.start(t);o3.start(t);o1.stop(t+d+.55);o2.stop(t+d+.55);o3.stop(t+d+.55);
}
else if(inst=='bumbo'){
const o=ctx.createOscillator(),fl=ctx.createBiquadFilter(),g=ctx.createGain();
o.type=TR;o.frequency.setValueAtTime(125,t);o.frequency.exponentialRampToValueAtTime(48,t+.14);fl.type=LP;fl.frequency.value=260;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.004);g.gain.exponentialRampToValueAtTime(.0001,t+.22);
o.connect(fl);fl.connect(g);ex.push(fl,g);ligarInst(g,out,ex,pan,.14,0);fim(o,ex);o.start(t);o.stop(t+.25);
}
else if(inst=='aro'){
const o=ctx.createOscillator(),fl=ctx.createBiquadFilter(),g=ctx.createGain();
o.type=TR;o.frequency.setValueAtTime(1450,t);o.frequency.exponentialRampToValueAtTime(520,t+.038);fl.type=BP;fl.frequency.value=1450;fl.Q.value=2;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.002);g.gain.exponentialRampToValueAtTime(.0001,t+.06);
o.connect(fl);fl.connect(g);ex.push(fl,g);ligarInst(g,out,ex,pan,.16,0);fim(o,ex);o.start(t);o.stop(t+.07);
if(noiseB){const s=ctx.createBufferSource(),bf=ctx.createBiquadFilter(),ng=ctx.createGain(),nex=[bf,ng];s.buffer=noiseB;bf.type=BP;bf.frequency.value=2400;bf.Q.value=1.8;ng.gain.setValueAtTime(a*.65,t);ng.gain.exponentialRampToValueAtTime(.0001,t+.08);s.connect(bf);bf.connect(ng);ligarInst(ng,out,nex,pan,.18,0);fim(s,nex);s.start(t,.2,.1);s.stop(t+.11);}
}
else if(inst=='chocalho'&&noiseB){
const s=ctx.createBufferSource(),bf=ctx.createBiquadFilter(),g=ctx.createGain();
s.buffer=noiseB;bf.type=HP;bf.frequency.value=5500;bf.Q.value=.9;
g.gain.setValueAtTime(.0001,t);g.gain.linearRampToValueAtTime(a,t+.004);g.gain.exponentialRampToValueAtTime(.0001,t+.038);
s.connect(bf);bf.connect(g);ex.push(bf,g);ligarInst(g,out,ex,pan,.14,0);fim(s,ex);s.start(t,(t*13)%.5,.05);s.stop(t+.06);
}
else if(inst=='pandeiro'&&noiseB){
[0,.032].forEach((dt,k)=>{const s=ctx.createBufferSource(),bf=ctx.createBiquadFilter(),g=ctx.createGain(),nex=[bf,g];s.buffer=noiseB;bf.type=BP;bf.frequency.value=k?9400:8200;bf.Q.value=2;g.gain.setValueAtTime(.0001,t+dt);g.gain.linearRampToValueAtTime(a*(k?.52:1),t+dt+.003);g.gain.exponentialRampToValueAtTime(.0001,t+dt+(k?.07:.12));s.connect(bf);bf.connect(g);ligarInst(g,out,nex,pan,.28,0);fim(s,nex);s.start(t+dt,.1+k*.13,.15);s.stop(t+dt+.16);});
}
}
// O compasso entra na fila em ordem de tempo; as notas viram som aos poucos, para não travar o quadro.
function enfileirarCompasso(p,c,t0){
const f=faixaDe(p.id),bt=f.comp=='6/8'?.25:60/f.bpm;
for(const[inst,nota,b,d,g,pan,ex]of notasCompasso(f.id,c))p.fila.push([t0+b*bt,inst,nota,d*bt,g,pan,ex]);
p.fila.sort((a,b)=>a[0]-b[0]);
}
function tocarFila(p){
const now=ctx.currentTime,mudo=prefs.mudoMusica||prefs.volMusica<=0;
let i=0,n=0;
for(;i<p.fila.length;i++){
const[t,inst,nota,d,g,pan,ex]=p.fila[i];
if(t<now-ATRASO)continue; // perdida numa trava ou enquanto mudo: só esta nota, não o compasso
if(mudo||t>=now+FRENTE||(n>=POR_PASSO&&t>now+URGENTE))break;
tocarNota(p.gain,inst,nota,Math.max(t,now),d,g,pan,ex);n++;
}
p.fila.splice(0,i);
}
function criarPista(id,inicioSeg=0,fade=0){
const f=faixaDe(id),g=ctx.createGain(),now=ctx.currentTime;g.connect(hpfNode);
if(fade>0){g.gain.setValueAtTime(.0001,now);g.gain.linearRampToValueAtTime(1,now+fade);}else g.gain.value=1;
const comp=Math.max(0,Math.min(f.total-1,Math.floor(inicioSeg/f.durComp))),resto=inicioSeg-comp*f.durComp;
return{id:f.id,gain:g,fila:[],posComp:comp,nextT:now+.05-resto,inicioCtx:now-inicioSeg};
}
function matarPista(p,fade=2.2){
if(!p)return;const now=ctx.currentTime;
try{p.gain.gain.cancelScheduledValues(now);p.gain.gain.setValueAtTime(Math.max(.0001,p.gain.gain.value),now);p.gain.gain.linearRampToValueAtTime(.0001,now+fade);}catch{}
setTimeout(()=>{try{p.gain.disconnect();}catch{}if(pistaB===p)pistaB=null;},Math.round(fade*1000+250));
}
function passo(){
if(!tocando||!ctx||ctx.state!='running')return;
const now=ctx.currentTime,alvoT=now+FRENTE;
if(pistaA&&modo=='jogo'&&autoRevezar&&ORDEM_JOGO.includes(pistaA.id)){ // a próxima entra enquanto esta ainda toca o seu final
const f=faixaDe(pistaA.id);
if(pistaA.nextT+(f.total-pistaA.posComp)*f.durComp-now<=CRUZAR){trocarPara(ORDEM_JOGO[(ORDEM_JOGO.indexOf(f.id)+1)%ORDEM_JOGO.length],CRUZAR,0);return;}
}
for(const p of[pistaA,pistaB])if(p){
const f=faixaDe(p.id);
while(p.nextT<alvoT){
if(p.posComp>=f.total){
if(p!==pistaA&&p.id!='login')break; // está saindo: termina sem recomeçar
p.posComp=0;p.inicioCtx=p.nextT;
}
if(p.nextT+f.durComp>now)enfileirarCompasso(p,p.posComp,p.nextT);
p.posComp++;p.nextT+=f.durComp;
}
tocarFila(p);
}
}
const ligarTimer=()=>{if(!timer&&!injetado)timer=setInterval(passo,25);};
const desligarTimer=()=>{if(timer){clearInterval(timer);timer=null;}};
function trocarPara(id,fade=2.6,inicio=0){
if(!ctx&&!desbloquear())return false;
faixaId=faixaDe(id).id;ajustarEco(faixaDe(faixaId));
const ant=pistaA;pistaA=criarPista(faixaId,inicio,fade);if(ant){pistaB=ant;matarPista(ant,fade);}
tocando=true;ligarTimer();passo();return true;
}
function tocarFaixa(id,{fade=2,inicio=0}={}){if(!desbloquear())return false;const f=faixaDe(id);modo=f.id=='login'?'login':'jogo';return trocarPara(f.id,fade,inicio);}
function definirModo(m){
const nm=m=='jogo'?'jogo':'login',okF=nm=='login'?faixaId=='login':ORDEM_JOGO.includes(faixaId);
if(nm==modo&&pistaA&&tocando&&okF)return true;
modo=nm;const alvo=nm=='login'?'login':ORDEM_JOGO.includes(faixaId)?faixaId:ORDEM_JOGO[0];
if(!ctx)return(faixaId=alvo,true);return trocarPara(alvo,2.8,0);
}
const pausar=()=>{tocando=false;desligarTimer();if(ctx&&typeof ctx.suspend=='function'&&!injetado)try{ctx.suspend().catch(()=>{});}catch{}};
const retomar=()=>{if(!desbloquear())return false;if(!pistaA)return trocarPara(faixaId,1.5,0);tocando=true;ligarTimer();passo();return true;};
const buscar=seg=>{const f=faixaDe(faixaId);return ctx?trocarPara(f.id,.4,Math.max(0,Math.min(f.dur-.1,Number(seg)||0))):false;};
const setAutoRevezar=b=>{autoRevezar=!!b;};
const atenuar=a=>{duck=a?.42:1;aplicarGain();};
const setVolume=v=>{prefs.volMusica=clamp01(Number(v));if(!injetado)salvarPrefs(prefs);aplicarGain();};
const setMudo=m=>{prefs.mudoMusica=!!m;if(!injetado)salvarPrefs(prefs);aplicarGain();};
const listarFaixas=()=>FAIXAS.map(({id,titulo,bpm,comp,total,dur,refraoSeg,secoes})=>({id,titulo,bpm,comp,totalCompassos:total,duracao:dur,refraoSeg,secoes}));
function estado(){
const f=faixaDe(faixaId),tempo=pistaA&&ctx?Math.max(0,((ctx.currentTime-pistaA.inicioCtx)%f.dur+f.dur)%f.dur):0;
const compasso=Math.min(f.total,Math.floor(tempo/f.durComp)+1);
let secao=f.secoes[0][1];for(const[cs,nm]of f.secoes)if(compasso-1>=cs)secao=nm;
return{tocando,modo,faixa:f.id,titulo:f.titulo,tempo,duracao:f.dur,compasso,totalCompassos:f.total,secao,vol:prefs.volMusica,mudo:prefs.mudoMusica,autoRevezar};
}
function renderizarTrecho(ctxOff,id,inicioSeg,durSeg){
if(ctx!==ctxOff)ligar(ctxOff);const f=faixaDe(id),g=ctxOff.createGain();g.connect(hpfNode);
ajustarEco(f);const bt=f.comp=='6/8'?.25:60/f.bpm,seam=id!='login'&&ORDEM_JOGO.includes(id)&&inicioSeg+durSeg>f.dur;
const c0=Math.max(id=='login'?Math.floor((inicioSeg-3)/f.durComp):0,Math.floor((inicioSeg-3)/f.durComp)),c1=Math.ceil((inicioSeg+durSeg+.1)/f.durComp);
if(seam){
const cf=3,ts=Math.max(0,f.dur-cf-inicioSeg),te=f.dur-inicioSeg;
g.gain.setValueAtTime(1,ts);g.gain.linearRampToValueAtTime(.0001,Math.max(.05,te));
const g2=ctxOff.createGain();g2.connect(hpfNode);g2.gain.setValueAtTime(.0001,ts);g2.gain.linearRampToValueAtTime(1,Math.max(.05,te));
const f2=faixaDe(ORDEM_JOGO[(ORDEM_JOGO.indexOf(id)+1)%ORDEM_JOGO.length]),bt2=f2.comp=='6/8'?.25:60/f2.bpm;
for(let c=0;c<f2.total&&te+c*f2.durComp<durSeg+.1;c++)
notasCompasso(f2.id,c).forEach(([inst,nota,b,d,amp,pan,ex])=>{const tt=te+c*f2.durComp+b*bt2;if(tt>=0&&tt<=durSeg)tocarNota(g2,inst,nota,tt,d*bt2,amp,pan,ex);});
}else g.gain.value=1;
for(let ci=c0;ci<=c1;ci++){
if(id!='login'&&ci>=f.total)break;
const c=((ci%f.total)+f.total)%f.total,tBase=ci*f.durComp-inicioSeg;
notasCompasso(f.id,c).forEach(([inst,nota,b,d,amp,pan,ex])=>{
const tt=tBase+b*bt;if(tt>durSeg||tt+d*bt+.5<0)return;
if(tt>=-.01)tocarNota(g,inst,nota,Math.max(0,tt),d*bt,amp,pan,ex);
else if(inst=='cordas'||inst=='baixo'||inst=='sino'){const rest=d*bt+tt;if(rest>.25)tocarNota(g,inst,nota,0,rest,amp*.8,pan,ex);}
});
}
return true;
}
if(!injetado&&typeof document!='undefined')document.addEventListener('visibilitychange',()=>{visivel=!document.hidden;aplicarGain();if(document.hidden)desligarTimer();else if(tocando)ligarTimer();});
return{desbloquear,getCtx:()=>ctx,conectarAnalisador,tocarFaixa,pausar,retomar,buscar,definirModo,setAutoRevezar,atenuar,setVolume,setMudo,estado,listarFaixas,renderizarTrecho};
}
