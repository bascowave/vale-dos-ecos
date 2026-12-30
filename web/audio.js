// SFX v4 ("Meio Termo"): Stereo Offline-Baked Foley, ataque 0ms, IR 0.22s, polifonia 1:1 (MAX_FAM=3, MAX_FAM_PERIGO=4, MAX_VOZES=14).
export const SR_SFX=24000;
const CHAVE='vale.som',MAX_VOZES=14,MAX_FAM=3,MAX_FAM_PERIGO=4,TETO=.215,JOELHO=.155,D0=3,D1=14,TWO=Math.PI*2;
const RR_R=[.968,1.014,.988,1.035],RR_G=[.96,1.03,.98,1.04];
const S='sine',TR='triangle',SW='sawtooth',LP='lowpass',BP='bandpass',HP='highpass';
const clamp01=v=>Math.max(0,Math.min(1,Number.isFinite(v)?v:0));
const cVol=(v,m)=>(m||v<=0?0:Math.min(1,v*v*.92));
const aten=d=>(!Number.isFinite(d)||d<=D0?1:d>=D1?0:(1-(d-D0)/(D1-D0))**1.5);
const lcg=s=>()=>{s=(Math.imul(s,1664525)+1013904223)>>>0;return s/2147483648-1;};
function lerP(){try{const r=typeof localStorage!='undefined'&&localStorage.getItem(CHAVE);if(!r)return{mudo:false,vol:.75};const p=JSON.parse(r);return{mudo:!!p.mudo,vol:clamp01(Number.isFinite(p.vol)?p.vol:.75)};}catch{return{mudo:false,vol:.75};}}
function salP(p){try{if(typeof localStorage!='undefined'){const c=JSON.parse(localStorage.getItem(CHAVE)||'{}')||{};localStorage.setItem(CHAVE,JSON.stringify({...c,mudo:p.mudo,vol:p.vol}));}}catch{}}

// ---------- Buffers globais 24 kHz ----------
let baseRuido=null,baseIR=null,baseTeto=null;const shCurvas=new Map();
function obterRuido(){
  if(baseRuido)return baseRuido;
  const n=Math.round(SR_SFX*1.2),d=new Float32Array(n),r=lcg(0x51a7c3d1);
  for(let i=0;i<n;i++)d[i]=r();return baseRuido=d;
}
// IR estéreo enxuta 0.22s (decay -10.5*t) p/ combos rápidos sem embolar.
function obterIR(){
  if(baseIR)return baseIR;
  const dur=.22,n=Math.round(SR_SFX*dur),L=new Float32Array(n),R=new Float32Array(n);
  const rf=[[[.008,.56],[.019,-.4],[.033,.28],[.049,-.18]],[[.012,-.52],[.025,.38],[.041,-.26],[.057,.17]]];
  for(let ch=0;ch<2;ch++){
    const d=ch?R:L,r=lcg(ch?0x9e3779b9:0x2c1b3c6d);let lp=0;
    for(let i=0;i<n;i++){const t=i/SR_SFX;lp+=(.48-.26*(t/dur))*(r()-lp);d[i]=lp*Math.exp(-t*10.5)*.62;}
    for(const[dt,a]of rf[ch]){const ix=(dt*SR_SFX)|0;if(ix<n)d[ix]+=a;}
  }
  return baseIR=[L,R];
}
function obterCurva(k){
  const key=Math.round(k*10);if(shCurvas.has(key))return shCurvas.get(key);
  const n=256,a=new Float32Array(n),nm=Math.tanh(k);
  for(let i=0;i<n;i++)a[i]=Math.tanh((i*2/(n-1)-1)*k)/nm;
  shCurvas.set(key,a);return a;
}
function obterTeto(){
  if(baseTeto)return baseTeto;
  const n=2049,a=new Float32Array(n),r=TETO-JOELHO;
  for(let i=0;i<n;i++){const x=i*2/(n-1)-1,ax=Math.abs(x);a[i]=ax<=JOELHO?x:Math.sign(x)*Math.min(TETO,JOELHO+r*Math.tanh((ax-JOELHO)/r));}
  return baseTeto=a;
}

// ---------- Rig Offline Web Audio (Convolver + WaveShaper + StereoPanner + Biquad + FM) ----------
function criarRig(off,drive=2.2,wet=.36){
  const nB=off.createBuffer(1,obterRuido().length,SR_SFX);nB.copyToChannel(obterRuido(),0);
  const ir=obterIR(),irB=off.createBuffer(2,ir[0].length,SR_SFX);irB.copyToChannel(ir[0],0);irB.copyToChannel(ir[1],1);
  const hpf=off.createBiquadFilter();hpf.type=HP;hpf.frequency.value=26;hpf.Q.value=.7;
  hpf.connect(off.destination);
  const sh=off.createWaveShaper();sh.curve=obterCurva(drive);
  const satB=off.createGain();satB.gain.value=1;const sOut=off.createGain();sOut.gain.value=.86;
  satB.connect(sh);sh.connect(sOut);sOut.connect(hpf);
  const rv=off.createConvolver();rv.buffer=irB;const rw=off.createGain();rw.gain.value=wet*1.35;
  const revS=off.createGain();revS.gain.value=1;revS.connect(rv);rv.connect(rw);rw.connect(hpf);

  const env=(g,t,a,ak,d,hd=0)=>{
    const s=Math.max(.0015,ak);
    g.gain.setValueAtTime(.0001,t);
    g.gain.linearRampToValueAtTime(Math.max(.001,a),t+s);
    if(hd>0)g.gain.setValueAtTime(Math.max(.001,a*.86),t+s+hd);
    g.gain.exponentialRampToValueAtTime(.0001,t+Math.max(s+hd+.012,d));
  };
  const rot=(g,t,d,o)=>{
    let n=g;
    if((o.p||o.p1)&&off.createStereoPanner){
      const pn=off.createStereoPanner(),p0=Math.max(-1,Math.min(1,o.p||0));
      pn.pan.setValueAtTime(p0,t);
      if(o.p1!=null&&o.p1!=p0)pn.pan.linearRampToValueAtTime(Math.max(-1,Math.min(1,o.p1)),t+Math.max(.02,d));
      g.connect(pn);n=pn;
    }
    n.connect(o.s?satB:hpf);
    if(o.r>0){const wg=off.createGain();wg.gain.value=o.r;n.connect(wg);wg.connect(revS);}
  };
  const flt=(src,t,d,o)=>{
    if(!(o.h>0))return src;
    const f=off.createBiquadFilter();f.type=o.ft||LP;f.frequency.setValueAtTime(Math.max(35,o.h),t);f.Q.value=o.q??1.2;
    if(o.h2>0){f.frequency.exponentialRampToValueAtTime(Math.max(35,o.h1),t+d*.42);f.frequency.exponentialRampToValueAtTime(Math.max(35,o.h2),t+d);}
    else if(o.h1>0)f.frequency.exponentialRampToValueAtTime(Math.max(35,o.h1),t+Math.max(.012,d));
    src.connect(f);return f;
  };
  const T=(t,d,f0,f1,a,o={})=>{
    const oc=off.createOscillator(),g=off.createGain();oc.type=o.w||S;
    oc.frequency.setValueAtTime(Math.max(20,f0),t);
    if(f1>0)oc.frequency.exponentialRampToValueAtTime(Math.max(20,f1),t+Math.max(.01,d));
    env(g,t,a,o.ak??.002,d,o.hd||0);flt(oc,t,d,o).connect(g);rot(g,t,d,o);
    oc.start(t);oc.stop(t+d+.025);
  };
  const N=(t,d,a,h,o={})=>{
    const s=off.createBufferSource(),g=off.createGain();s.buffer=nB;
    env(g,t,a,o.ak??.002,d,o.hd||0);flt(s,t,d,{...o,h}).connect(g);rot(g,t,d,o);
    s.start(t,Math.abs(o.o??(t*1.73))%.7,Math.min(1.15,d+.025));s.stop(t+d+.03);
  };
  const FM=(t,d,f0,f1,mf,i0,i1,a,o={})=>{
    const c=off.createOscillator(),m=off.createOscillator(),mg=off.createGain(),g=off.createGain();
    c.type=o.ct||S;m.type=o.mt||S;const cMin=Math.max(24,f0),mx=Math.min(i0,cMin*.82);
    c.frequency.setValueAtTime(cMin,t);if(f1>0)c.frequency.exponentialRampToValueAtTime(Math.max(24,f1),t+d);
    m.frequency.setValueAtTime(Math.max(10,mf),t);
    mg.gain.setValueAtTime(Math.max(.5,mx),t);mg.gain.exponentialRampToValueAtTime(Math.max(.5,Math.min(i1,mx)),t+d);
    m.connect(mg);mg.connect(c.frequency);env(g,t,a,o.ak??.002,d,o.hd||0);flt(c,t,d,o).connect(g);rot(g,t,d,o);
    c.start(t);m.start(t);c.stop(t+d+.025);m.stop(t+d+.025);
  };
  const M=(t,list,a,o={})=>{
    for(const[f,d,amp,pn]of list){
      T(t,d,f,f*(o.slip??.988),a*amp,{w:o.w||S,ak:o.ak??.0018,hd:o.hd||0,p:pn,r:o.r??.46,s:o.s});
      if(o.q)N(t,Math.min(.1,d*.4),a*amp*.85,f,{ft:BP,q:o.q,ak:.0015,p:pn,r:o.r??.42});
    }
  };
  return{T,N,FM,M};
}

// ---------- 33 receitas v4: impacto imediato em t=0 + corpo estéreo ágil ----------
const FX={
  ui_clique:[.09,.66,1.6,.34,({T,N})=>{
    T(0,.06,540,360,.62,{w:TR,ak:.0015,p:-.45,r:.42});
    N(0,.025,.5,2600,{ft:BP,q:3,h1:1100,p:.38,r:.4,o:.04});
    T(.012,.068,900,680,.36,{ak:.002,p:.55,r:.5});
  }],
  golpe_leve:[.3,.8,2.1,.42,({T,N,M})=>{
    T(0,.15,155,50,.9,{ak:.0015,hd:.02,s:1,r:.32});
    N(0,.055,.68,1850,{ft:BP,h1:620,q:2.1,ak:.0015,p:.38,r:.46,o:.12});
    N(0,.13,.46,480,{ft:BP,h1:2400,h2:720,q:2,ak:.003,p:-.55,p1:.55,r:.5,o:.03});
    M(.006,[[240,.24,.38,-.52],[410,.22,.3,.54],[690,.18,.22,-.25]],.58,{w:TR,q:12,r:.58});
  }],
  golpe_metal:[.38,.84,2.3,.46,({T,N,FM,M})=>{
    T(0,.15,185,54,.88,{ak:.0015,hd:.018,s:1,r:.32});
    N(0,.026,.68,5800,{ft:HP,q:1.1,ak:.0015,p:.32,r:.44,o:.16});
    N(0,.14,.5,2600,{ft:LP,h1:520,q:1.2,ak:.0015,s:1,r:.46,o:.29});
    N(0,.145,.46,460,{ft:BP,h1:3300,h2:880,q:2.1,ak:.003,p:-.58,p1:.58,r:.48,o:.02});
    FM(.003,.33,1080,1025,2800,720,24,.48,{h:9800,hd:.03,p:-.3,r:.6});
    M(.005,[[780,.33,.34,-.6],[1340,.3,.28,.6],[2180,.28,.22,-.32],[3290,.24,.15,.38]],.62,{q:16,r:.62});
  }],
  golpe_nobre:[.45,.86,2.1,.52,({T,N,FM,M})=>{
    T(0,.18,136,42,.9,{ak:.0015,hd:.02,s:1,r:.36});
    N(0,.026,.64,6400,{ft:HP,q:1.1,ak:.0015,p:.42,r:.48,o:.11});
    N(0,.16,.48,500,{ft:BP,h1:4400,h2:980,q:2.2,ak:.003,p:-.7,p1:.7,r:.52,o:.03});
    FM(.003,.4,1380,1350,3805,840,26,.46,{h:10800,hd:.03,p:-.28,r:.64});
    M(.005,[[920,.38,.3,-.64],[1480,.36,.28,.64],[2420,.32,.22,-.36],[3660,.28,.16,.4]],.58,{q:18,r:.66});
    [[2637,.035,-.68],[3520,.085,.68],[4699,.14,0]].forEach(([f,dt,pn],i)=>FM(dt,.25,f,f*.992,f*2.756,420,16,.2-i*.02,{p:pn,r:.7}));
  }],
  def_couro:[.3,.8,2.3,.4,({T,N,M})=>{
    T(0,.17,165,48,.92,{ak:.0015,hd:.02,s:1,r:.34});
    N(0,.11,.66,1200,{ft:LP,h1:280,q:1.1,ak:.0015,s:1,r:.42,o:.14});
    M(.005,[[195,.25,.42,-.54],[335,.22,.32,.56],[540,.19,.2,-.2]],.62,{w:TR,q:10,r:.58});
    N(.045,.17,.5,1720,{ft:BP,h1:620,h2:1180,q:3.2,ak:.003,p:.58,p1:-.5,r:.58,o:.38});
  }],
  def_metal:[.42,.86,2.5,.48,({T,N,FM,M})=>{
    T(0,.17,130,40,.92,{ak:.0015,hd:.018,s:1,r:.32});
    T(0,.09,320,88,.54,{w:SW,h:900,ak:.0015,s:1});
    N(0,.12,.64,1680,{ft:LP,h1:300,q:1.1,ak:.0015,s:1,r:.4,o:.18});
    N(0,.024,.66,6200,{ft:HP,q:1,ak:.0015,p:-.48,r:.48,o:.28});
    FM(.003,.36,610,582,1488,460,24,.48,{h:9400,hd:.03,r:.62,s:1});
    M(.005,[[420,.38,.36,-.62],[685,.35,.32,.62],[1140,.32,.26,-.34],[1790,.28,.2,.4],[2640,.24,.14,0]],.68,{q:22,r:.64});
    N(.055,.14,.4,4200,{ft:BP,h1:1800,q:4.5,ak:.002,p:.62,p1:-.45,r:.58,o:.46});
    T(.06,.2,1240,1190,.26,{ak:.002,p:.58,r:.6});
  }],
  tiro_flecha:[.28,.8,1.8,.42,({T,N})=>{
    T(0,.18,210,122,.88,{w:TR,ak:.0015,hd:.03,p:-.66,r:.46});
    T(0,.14,420,244,.46,{w:SW,h:1300,ak:.0015,p:.5,r:.46});
    N(0,.21,.76,4600,{ft:BP,h1:2200,h2:780,q:2.4,ak:.002,hd:.05,p:-.8,p1:.8,r:.58,o:.16});
    N(.004,.16,.44,6400,{ft:HP,h1:2400,q:1.4,ak:.002,p:-.55,p1:.7,r:.5,o:.42});
  }],
  col_corte:[.42,.82,2.2,.44,({T,N,M})=>{
    T(0,.16,142,46,.92,{ak:.0015,hd:.018,s:1,r:.34});
    N(0,.095,.66,1380,{ft:BP,h1:440,q:1.8,ak:.0015,p:.28,r:.44,o:.12});
    M(.005,[[220,.28,.34,-.56],[390,.26,.28,.58],[640,.22,.2,-.2]],.58,{w:TR,q:14,r:.56});
    [[.065,1720,-.62],[.14,2180,.62]].forEach(([dt,f,pn])=>{
      N(dt,.09,.58,f,{ft:BP,h1:f*.55,q:4.2,ak:.0015,p:pn,r:.58,o:dt*2});
      T(dt,.1,f*.32,f*.18,.36,{w:TR,ak:.0015,p:pn,r:.54});
    });
  }],
  col_minerio:[.38,.82,2.2,.48,({T,N,FM,M})=>{
    T(0,.12,215,72,.78,{ak:.0015,s:1,r:.3});
    N(0,.028,.64,4800,{ft:HP,q:1.4,ak:.0015,p:.3,r:.48,o:.04});
    FM(.002,.32,1180,1135,2820,580,22,.5,{h:9800,hd:.025,p:-.28,r:.62});
    M(.004,[[1180,.34,.32,-.6],[1920,.3,.26,.6],[2850,.26,.2,0]],.62,{q:20,r:.62});
    [[.055,2200,-.66],[.115,1680,.66],[.18,2640,-.4]].forEach(([dt,f,pn])=>{
      N(dt,.075,.48,f,{ft:BP,h1:f*.55,q:4.8,ak:.0015,p:pn,r:.56,o:dt*1.9});
      T(dt,.085,f*.42,f*.28,.24,{p:pn,r:.52});
    });
  }],
  col_minerio_raro:[.5,.84,2,.54,({T,N,FM,M})=>{
    T(0,.14,190,54,.82,{ak:.0015,s:1,r:.34});
    N(0,.09,.56,3400,{ft:HP,h1:1200,q:1.6,ak:.0015,p:.2,r:.48,o:.1});
    FM(.002,.36,1280,1250,3520,740,24,.46,{h:10800,p:-.18,r:.62});
    M(.004,[[1320,.38,.26,-.45],[1980,.34,.22,.45],[2640,.3,.18,-.2]],.54,{q:22,r:.64});
    [[.04,1320,-.62],[.095,1760,.62],[.155,2349,-.38],[.22,3520,.44]].forEach(([dt,f,pn],i)=>FM(dt,.25,f,f*.994,f*2.756,420,16,.24-i*.02,{p:pn,r:.68}));
  }],
  col_pesca:[.45,.8,1.8,.44,({T,N})=>{
    N(0,.1,.52,980,{ft:BP,h1:4200,h2:1800,q:2.4,ak:.002,p:-.6,p1:.5,r:.42,o:.02});
    T(.01,.18,380,155,.82,{ak:.002,p:0,r:.42});
    N(.01,.18,.6,1950,{ft:BP,h1:520,q:1.3,ak:.002,p:-.22,p1:.25,r:.52,o:.18});
    N(.018,.12,.36,4800,{ft:HP,h1:1800,q:1.5,ak:.002,r:.48,o:.38});
    [[.065,240,560,-.5],[.13,310,720,.54],[.2,390,890,-.3]].forEach(([dt,a,b,pn])=>{
      T(dt,.11,a,b,.36,{ak:.003,p:pn,r:.54});
      N(dt,.04,.24,b*1.7,{ft:BP,q:5,ak:.002,p:pn,r:.44,o:dt*1.9});
    });
  }],
  col_erva:[.32,.76,1.6,.42,({T,N})=>{
    N(0,.05,.68,2900,{ft:BP,h1:1200,q:4.8,ak:.0015,p:.15,r:.42,o:.08});
    T(0,.095,560,250,.58,{w:TR,ak:.0015,p:-.28,r:.44});
    N(.035,.18,.5,2100,{ft:BP,h1:4800,h2:1600,q:2.1,ak:.003,p:-.56,p1:.5,r:.54,o:.24});
    N(.12,.17,.42,1850,{ft:BP,h1:3600,h2:1200,q:2.4,ak:.003,p:.52,p1:-.4,r:.54,o:.52});
  }],
  oficio_fogo:[.46,.78,2,.44,({T,N})=>{
    N(0,.22,.64,420,{ft:BP,h1:2100,h2:950,q:1.6,ak:.002,hd:.04,p:-.6,p1:.6,r:.52,o:.04});
    T(0,.2,128,74,.52,{w:TR,ak:.002,s:1,r:.4});
    N(.02,.38,.4,3400,{ft:BP,h1:1600,h2:2600,q:1.8,ak:.006,hd:.1,p:-.5,p1:.5,r:.56,o:.22});
    [[.055,3800,-.62],[.13,4600,.62],[.215,3100,-.38]].forEach(([dt,f,pn])=>{
      N(dt,.055,.58,f,{ft:BP,h1:f*.5,q:4.2,ak:.0015,p:pn,r:.56,o:dt*1.9});
      T(dt,.07,f*.18,f*.09,.3,{w:TR,ak:.0015,p:pn,r:.48});
    });
  }],
  oficio_forja:[.5,.86,2.4,.5,({T,N,FM,M})=>{
    [[0,1,-.26],[.13,.88,.24]].forEach(([dt,sc,pn])=>{
      T(dt,.13,185,48,.82*sc,{ak:.0015,s:1,r:.3});
      N(dt,.026,.58*sc,5200,{ft:HP,q:1.1,ak:.0015,p:pn,r:.4,o:dt*2});
      FM(dt+.001,.34,1040,1012,2740,680,22,.42*sc,{p:pn,r:.6});
      M(dt+.003,[[1040,.34,.28,-.42],[1690,.31,.24,.42],[2740,.27,.18,0]],.54*sc,{q:22,r:.62});
    });
    N(.19,.27,.46,6200,{ft:BP,h1:2400,h2:1100,q:2,ak:.012,hd:.06,p:-.58,p1:.58,r:.58,o:.44});
  }],
  oficio_bancada:[.42,.78,2,.4,({T,N,M})=>{
    [[0,265,-.28,1],[.175,315,.28,.86]].forEach(([dt,f,pn,sc])=>{
      T(dt,.14,f,f*.36,.84*sc,{ak:.0015,s:1,r:.38});
      N(dt,.065,.58*sc,1450,{ft:BP,h1:580,q:2.2,ak:.0015,p:pn,r:.44,o:dt*2});
      M(dt+.004,[[f*1.4,.2,.24,-pn],[f*2.3,.18,.16,pn]],.46*sc,{w:TR,q:14,r:.52});
    });
    N(.075,.14,.46,1400,{ft:BP,h1:3400,h2:1600,q:2.6,ak:.006,p:-.58,p1:.58,r:.44,o:.04});
  }],
  mob_fera:[.38,.84,2.4,.42,({T,N,FM})=>{
    T(0,.12,185,54,.84,{ak:.0015,s:1,r:.32});
    N(0,.06,.66,3400,{ft:BP,h1:1200,q:2.4,ak:.0015,p:.26,r:.42,o:.38});
    FM(.002,.25,215,112,56,145,28,.5,{h:980,h1:1600,h2:520,q:2.4,ak:.004,hd:.04,s:1,r:.46});
    T(.004,.24,265,120,.4,{w:SW,h:280,h1:780,h2:210,q:3.2,ft:BP,ak:.004,p:-.38,r:.46});
    T(.006,.23,134,70,.42,{w:TR,h:520,h1:1100,h2:420,q:2.8,ft:BP,ak:.004,p:.38,r:.44});
  }],
  mob_viscoso:[.4,.8,1.9,.42,({T,N,FM})=>{
    T(0,.16,172,62,.78,{ak:.0015,h:520,r:.3});
    N(0,.2,.62,360,{ft:BP,h1:1560,h2:280,q:6.2,ak:.002,p:-.35,p1:.35,r:.42,o:.04});
    FM(.002,.26,180,108,28,98,22,.48,{h:920,q:2.2,ak:.003,r:.4});
    [[.045,195,560,-.58],[.11,275,780,.56],[.18,340,860,-.32]].forEach(([dt,a,b,pn])=>{
      T(dt,.11,a,b,.4,{ak:.003,p:pn,r:.46});
      N(dt,.04,.28,b*1.6,{ft:BP,q:5,ak:.002,p:pn,r:.38,o:dt*1.9});
    });
  }],
  mob_osso:[.36,.82,2.1,.38,({T,N,M})=>{
    [[0,580,-.58],[.045,1180,.56],[.1,740,-.36],[.16,1420,.44]].forEach(([dt,f,pn])=>{
      N(dt,.04,.68,f,{ft:BP,h1:f*.72,q:9,ak:.0015,p:pn,r:.32,o:dt*2});
      T(dt,.065,f*.82,f*.52,.48,{w:TR,ak:.0015,p:pn,r:.34});
    });
    N(.02,.24,.46,2800,{ft:BP,h1:1350,q:3.2,ak:.004,p:.28,p1:-.28,r:.4,o:.34});
    M(.03,[[540,.24,.24,-.38],[980,.22,.2,.4]],.38,{q:16,r:.44});
  }],
  mob_colosso:[.48,.86,2.6,.48,({T,N,M})=>{
    T(0,.28,98,28,.94,{ak:.0015,hd:.04,s:1,r:.4});
    T(0,.2,148,44,.56,{w:SW,h:380,ak:.0015,s:1,r:.38});
    N(0,.24,.7,680,{ft:LP,h1:140,q:1.2,ak:.0015,s:1,r:.46,o:.14});
    N(.05,.24,.54,440,{ft:BP,h1:980,h2:240,q:2,ak:.008,hd:.05,p:-.66,p1:.66,r:.58,o:.34});
    M(.01,[[120,.34,.32,-.56],[240,.3,.26,.56],[420,.26,.18,-.2]],.54,{w:TR,q:12,r:.56});
    [[.16,1450,-.62],[.25,1880,.62]].forEach(([dt,f,pn])=>N(dt,.09,.4,f,{ft:BP,h1:f*.45,q:4,ak:.002,p:pn,r:.58,o:dt*1.6}));
  }],
  aviso_aoe:[.44,.84,2.1,.44,({T,N})=>{
    [[0,.94,-.4],[.15,1.15,.4]].forEach(([dt,m,pn])=>{
      T(dt,.18,220*m,460*m,.66,{w:SW,h:760,h1:2200,q:2.8,ak:.002,hd:.02,p:pn,s:1,r:.42});
      T(dt+.004,.17,226*m,472*m,.4,{w:TR,ak:.002,p:-pn,r:.42});
      T(dt,.16,110*m,82*m,.48,{ak:.002,s:1});
      N(dt,.16,.38,680*m,{ft:BP,h1:2100*m,q:2.8,ak:.004,p:pn,r:.44,o:dt*2});
    });
  }],
  estouro_aoe:[.56,.86,2.8,.52,({T,N,M})=>{
    T(0,.34,115,30,.96,{ak:.0015,hd:.04,s:1,r:.42});
    T(0,.2,230,52,.58,{w:SW,h:860,ak:.0015,s:1});
    N(0,.36,.74,2600,{ft:LP,h1:170,q:1.1,ak:.0015,s:1,r:.54,o:.15});
    N(.002,.09,.56,5400,{ft:HP,h1:1400,q:1.2,ak:.0015,r:.52,o:.38});
    [[.06,1900,-.6],[.15,1320,.6],[.26,2380,-.38],[.38,1140,.44]].forEach(([dt,f,pn])=>N(dt,.11,.36,f,{ft:BP,h1:f*.4,q:3.8,ak:.002,p:pn,r:.6,o:dt*1.5}));
    M(.008,[[160,.36,.24,-.38],[310,.32,.18,.38]],.48,{q:10,r:.56});
  }],
  veneno:[.4,.78,2,.44,({T,N,FM})=>{
    N(0,.3,.58,3400,{ft:BP,h1:1200,h2:2600,q:3,ak:.002,p:-.52,p1:.52,r:.46,o:.06});
    FM(.002,.3,290,195,72,140,34,.44,{h:1200,ak:.003,r:.42});
    [[.05,320,760,-.55],[.11,380,820,.55],[.175,420,910,-.3]].forEach(([dt,a,b,pn])=>T(dt,.1,a,b,.36,{ak:.003,p:pn,r:.48}));
    T(.06,.26,466,440,.28,{w:SW,h:1800,q:2,ak:.004,p:.32,r:.5});
  }],
  equip_quebra:[.46,.84,2.4,.48,({T,N,FM,M})=>{
    T(0,.12,760,180,.72,{w:SW,h:2800,ak:.0015,s:1,r:.42});
    N(0,.065,.72,4200,{ft:BP,h1:1300,q:2.4,ak:.0015,s:1,r:.48,o:.12});
    FM(.003,.28,1240,390,2680,580,24,.5,{hd:.02,p:-.3,r:.6});
    [[.065,1620,-.68],[.13,2180,.66],[.205,1340,-.44]].forEach(([dt,f,pn],i)=>{
      N(dt,.085,.54-i*.05,f,{ft:BP,h1:f*.55,q:5.4,ak:.0015,p:pn,r:.6,o:dt*1.9});
      M(dt,[[f*.9,.18,.26,pn]],.5,{q:18,r:.62});
    });
  }],
  queda_morte:[.78,.86,2.4,.52,({T,N})=>{
    T(0,.22,155,38,.9,{ak:.0015,s:1,r:.38});
    N(0,.18,.62,1100,{ft:LP,h1:200,q:1.2,ak:.0015,s:1,r:.44,o:.08});
    [[0,220,-.3],[.165,174.6,.3],[.33,130.8,0]].forEach(([dt,f,pn],i)=>{
      T(dt,.42,f,f*.94,.54-i*.05,{w:SW,h:680,h1:220,q:1.8,ak:.004,p:pn,s:1,r:.56});
      T(dt,.44,f*1.5,f*1.44,.3,{w:TR,ak:.005,p:-pn,r:.58});
      T(dt,.38,f*.5,f*.47,.38,{ak:.006,p:0,r:.5});
    });
  }],
  chefe_guardiao:[.8,.86,2.6,.54,({T,N,FM,M})=>{
    T(0,.44,85,28,.92,{ak:.002,hd:.04,s:1,r:.4});
    [[82,52,-.36,.4],[85,54,.36,.4],[123,78,0,.3]].forEach(([a,b,pn,am])=>T(0,.58,a,b,am,{w:SW,h:320,h1:880,h2:220,q:2.2,ak:.008,p:pn,s:1,r:.52}));
    FM(.01,.52,195,126,56,140,28,.44,{h:760,ak:.008,s:1,r:.48});
    N(.01,.5,.48,480,{ft:BP,h1:1450,h2:340,q:2.4,ak:.008,p:-.6,p1:.6,r:.52,o:.1});
    [[.1,620,-.48],[.24,440,.48],[.4,780,-.28]].forEach(([dt,f,pn])=>N(dt,.12,.4,f,{ft:BP,h1:f*.6,q:5.2,ak:.003,p:pn,r:.48,o:dt*1.5}));
    M(.08,[[146.8,.62,.32,-.36],[220,.58,.26,.36],[293.7,.54,.18,0]],.5,{w:SW,ak:.02,r:.6});
  }],
  chefe_soberano:[.84,.86,2.3,.56,({T,N,FM})=>{
    T(0,.5,58,34,.82,{ak:.002,s:1,r:.38});
    N(0,.055,.64,5400,{ft:HP,q:1.2,ak:.0015,p:.2,r:.52,o:.62});
    [[92,44,-.32,.4],[94,45.5,.32,.4],[138,66,0,.28]].forEach(([a,b,pn,am])=>T(0,.62,a,b,am,{w:SW,h:360,h1:920,h2:200,q:2.2,ak:.006,p:pn,s:1,r:.52}));
    N(0,.66,.4,620,{ft:BP,h1:2600,h2:520,q:2.6,ak:.016,p:-.68,p1:.68,r:.58,o:.04});
    N(.02,.62,.34,760,{ft:BP,h1:2750,h2:560,q:2.6,ak:.018,p:.68,p1:-.68,r:.58,o:.4});
    [[1980,.05,-.68],[2540,.13,.62],[3080,.21,-.42],[3760,.3,.46],[4320,.39,0]].forEach(([f,dt,pn],i)=>FM(dt,.34,f,f*.988,f*1.414,480-i*30,16,.24-i*.015,{h:10800,p:pn,r:.66}));
  }],
  chefe_escora:[.78,.86,2.6,.54,({T,N,FM,M})=>{
    T(0,.34,102,28,.94,{ak:.0015,hd:.04,s:1,r:.4});
    N(0,.28,.64,520,{ft:LP,h1:120,q:1.2,ak:.002,s:1,r:.46,o:.04});
    N(.05,.24,.5,820,{ft:BP,h1:3200,h2:920,q:2.4,ak:.006,p:-.68,p1:.68,r:.46,o:.2});
    FM(.06,.54,140,52,44,105,22,.5,{h:680,ak:.01,s:1,r:.48});
    T(.07,.5,140,52,.4,{w:SW,h:460,h1:920,h2:180,q:2.6,ak:.01,p:-.3,s:1,r:.5});
    [[.2,1240,-.58],[.34,1620,.56],[.48,980,-.34]].forEach(([dt,f,pn])=>{
      N(dt,.11,.42,f,{ft:BP,h1:f*.45,q:4.4,ak:.002,p:pn,r:.54,o:dt*1.4});
      M(dt,[[f*.32,.18,.18,pn]],.42,{q:12,r:.52});
    });
  }],
  chefe_eco_sino:[.92,.88,2.4,.62,({T,N,FM,M})=>{
    T(0,.62,64,32,.88,{ak:.002,s:1,r:.44});
    FM(0,.84,220,218,606,520,18,.58,{h:6400,p:-.22,r:.68});
    FM(.005,.76,440,436,1212,480,16,.44,{h:8200,p:.28,r:.72});
    M(.006,[[330,.66,.34,-.48],[554.4,.58,.28,.48],[880,.46,.22,0]],.56,{q:16,r:.72});
    N(0,.18,.52,2200,{ft:BP,h1:740,q:2.6,ak:.002,p:-.4,p1:.4,r:.48,o:.12});
  }],
  chefe_ferido:[.24,.76,2.2,.38,({T,N,FM,M})=>{
    T(0,.11,148,46,.88,{ak:.0015,hd:.012,s:1,r:.24});
    N(0,.022,.62,4600,{ft:HP,q:1.2,ak:.0012,p:.25,r:.3,o:.09});
    N(0,.075,.44,1500,{ft:BP,h1:520,q:2.2,ak:.0015,p:-.35,p1:.35,r:.32,o:.21});
    FM(.002,.18,520,485,1340,360,20,.4,{h:6800,hd:.015,p:-.2,r:.42,s:1});
    M(.004,[[380,.18,.34,-.52],[690,.16,.28,.52],[1180,.13,.2,-.24]],.52,{q:14,r:.44});
  }],
  comida_solida:[.42,.78,1.9,.36,({T,N})=>{
    [[0,1980,-.38,1],[.125,1650,.38,.92]].forEach(([dt,f,pn,sc])=>{
      N(dt,.08,.68*sc,f,{ft:BP,h1:f*.46,q:2.2,ak:.0015,p:pn,r:.34,o:dt*2});
      T(dt,.075,185*sc,92,.44*sc,{w:TR,ak:.0015,p:pn,r:.28});
      N(dt+.04,.055,.32*sc,f*.65,{ft:BP,h1:520,q:2,ak:.002,p:-pn,r:.28,o:dt*2+.11});
    });
    T(.24,.14,290,145,.36,{ak:.004,p:0,r:.38});
  }],
  bebida_cura:[.52,.8,1.6,.5,({T,N,FM})=>{
    T(0,.065,420,940,.68,{ak:.0015,p:-.32,r:.38});
    N(0,.038,.5,2600,{ft:BP,h1:1200,q:3,ak:.0015,p:-.32,r:.36,o:.04});
    [[.07,250,560,-.4],[.17,310,690,.4]].forEach(([dt,a,b,pn])=>{
      T(dt,.1,a,b,.52,{ak:.003,p:pn,r:.44});
      N(dt,.07,.3,1400,{ft:BP,h1:620,q:2.8,ak:.003,p:pn,r:.38,o:dt*2});
    });
    [[523.3,.22,-.52],[659.3,.27,.52],[784,.32,-.26],[1046.5,.37,0]].forEach(([f,dt,pn],i)=>FM(dt,.22,f,f*.994,f*2.5,240,12,.26-i*.012,{p:pn,r:.62}));
  }],
  sino_marco:[.46,.8,1.6,.52,({T,FM})=>{
    FM(0,.44,880,876,2425,520,16,.52,{h:9800,p:-.16,r:.58});
    T(0,.44,880,878,.42,{ak:.0015,p:-.22,r:.58});
    T(.002,.4,1320,1316,.28,{ak:.002,p:.34,r:.6});
    T(.004,.32,1760,1754,.18,{ak:.002,p:-.42,r:.58});
  }],
  evento_derrota:[.72,.85,2.2,.52,({T,N})=>{
    N(0,.58,.46,420,{ft:LP,h1:120,q:1.2,ak:.003,p:-.5,p1:.5,r:.58,o:.2});
    [[0,293.7,-.38],[.145,233.1,.38],[.29,196,0]].forEach(([dt,f,pn],i)=>{
      T(dt,.38,f,f*.965,.52-i*.03,{w:SW,h:820,h1:260,q:1.8,ak:.004,p:pn,s:1,r:.52});
      T(dt,.4,f*.5,f*.48,.46,{ak:.005,p:0,r:.46});
      T(dt,.36,f*1.5,f*1.46,.24,{w:TR,ak:.005,p:-pn,r:.54});
    });
  }],
  sussurro_vale:[.72,.76,1.4,.58,({T,N})=>{
    N(0,.66,.4,1200,{ft:BP,h1:2800,h2:980,q:3.4,ak:.018,hd:.18,p:-.65,p1:.65,r:.62,o:.06});
    N(.03,.6,.28,1800,{ft:BP,h1:3200,h2:1100,q:3.8,ak:.02,hd:.15,p:.65,p1:-.65,r:.62,o:.44});
    [[587.3,.02,-.42,.3],[880,.07,.42,.26],[1174.7,.13,0,.2]].forEach(([f,dt,pn,a])=>{
      T(dt,.54,f,f*.985,a,{ak:.018,hd:.08,p:pn,r:.66});
      T(dt+.01,.5,f*1.006,f*.99,a*.52,{ak:.02,p:-pn,r:.66});
    });
  }],
};

const GRP=['Combate','Coleta','Consumo e ofício','Criaturas','Interface e marcos','Exclusivos'];
const SONS=[
['golpe_leve','Golpe leve','golpe',0,0,'Impacto 0ms + ar paralelo','desarmado:Desarmado|espada_treino:Espada treino:1.08:.96'],
['golpe_metal','Golpe metálico','golpe',0,0,'Ferro 0ms + crunch + 4 modais','espada_cobre:Cobre:.94|espada_ferro:Ferro:1.06'],
['golpe_nobre','Golpe nobre','golpe',0,0,'Prata 0ms + arco lunar + faíscas','espada_lua:Prata-lua|espada_estelar:Estelita:1.12|espada_eco:Ecolita:1.22'],
['def_couro','Defesa couro','defesa',0,0,'Couro 0ms + estalo de tira','sem_armadura:Sem armadura:.92|gibao_couro:Gibão|manto_seda:Seda:1.15:.9|ponto_evento:Mourão/Nico:.88'],
['def_metal','Defesa metálica','defesa',0,0,'Escudo 0ms + rebite + 5 modais','cota_ferro:Cota ferro:.95|cota_lua:Cota lua:1.08|cota_estelar:Cota estelita:1.2|cota_eco:Cota ecolita:1.28'],
['col_corte','Corte madeira','coleta',0,1,'Machadada 0ms + 2 estalos fibra','pinheiro:Pinheiro:1.06|carvalho:Carvalho|arvore_aroeira:Aroeira:.95|arvore_brasa:Pau-brasa:.9|arvore_cedro:Cedro:.86|arvore_sino:Árvore-sino:.82'],
['col_minerio','Picareta comum','coleta',0,1,'Picaretada 0ms + 3 pedrinhas','cobre:Cobre:1.06|ferro:Ferro:.96|hulha:Hulha:.88'],
['col_pesca','Pesca','coleta',0,1,'Fisgada 0ms + mergulho + 3 bolhas','cardume_lambari:Lambari:1.06|cardume_dourado:Dourado|cardume_tucunare:Tucunaré:.95|cardume_lua:Peixe-lua:.9|cardume_eco:Peixe-eco:.85'],
['col_erva','Colheita erva','coleta',0,1,'Caule 0ms + 2 farfalhares','erva_sol:Erva-do-sol:1.06|flor_noturna:Flor-noturna|arnica:Arnica:.95|lirio:Lírio-de-sal:.9|flor_eco:Flor-de-eco:.86'],
['comida_solida','Comida sólida','consumo',0,2,'2 mordidas crocantes + engolir','pao:Pão:1.04|lambari_assado:Peixe assado:.96|peixe_eco_assado:Peixe-eco assado:.92'],
['bebida_cura','Poção / tônico','consumo',0,2,'Rolha 0ms + 2 goles + acorde cura','pocao_vida:Poção:.95|tonico:Tônico:1.04|elixir:Elixir:1.12|elixir_eco:Elixir do Eco:1.18'],
['oficio_fogo','Fogueira','oficio',0,2,'Labareda 0ms + 3 estalos','fogueira:Assar/preparar'],
['oficio_forja','Forja','oficio',0,2,'Bigorna 0ms + repique + vapor','barra_cobre:Cobre:1.05|espada_ferro:Ferro/Aço:.98|espada_estelar:Estelita:.9|espada_eco:Ecolita:.84|conserto:Conserto:1.1:.92'],
['oficio_bancada','Bancada','oficio',0,2,'Malho 0ms + plaina + 2º toque','bancada:Fabricar peça'],
['mob_fera','Mob: Fera','mob',0,3,'Mordida 0ms + rosno FM vocal','rato:Rato:1.42:.88|lobo:Lobo|lobo_branco:Lobo-branco:.92|cao_cinza:Cão-de-cinza:.86:1.04|urso:Urso:.7:1.05|lobo_alfa:Lobo Alfa:.76:1.08|ferido:Ferido:1.22:.7'],
['mob_viscoso','Mob: Viscoso','mob',0,3,'Squelch 0ms + 3 bolhas','gosma:Gosma|aranha:Aranha:1.26:.95|caranguejo:Caranguejo:.85:1.02|covil_casulo:Casulo:.92:.95|ferido:Ferido:1.22:.7'],
['mob_osso','Mob: Osso','mob',0,3,'Estalo 0ms + 3 ossos + lâmina','goblin:Goblin:1.05:.96|esqueleto:Esqueleto:.92|arqueiro:Arqueiro:1.16:.94|espantalho:Espantalho:.8:1.04|ferido:Ferido:1.22:.7'],
['mob_colosso','Mob: Colosso','mob',0,3,'Pisão 0ms + arrasto rocha/gelo','golem:Golem:.82:1.06|golem_gelo:Golem gelo:1.08|colosso_sino:Colosso do Sino:.76:1.08|rondante:Rondante:1.2:.94|covil_raiz:Raiz:.9|ferido:Ferido:1.22:.7'],
['chefe_ferido','Chefe ferido','mob',0,3,'Impacto seco 0ms + ressonância curta','ferido:Hit chefe'],
['ui_clique','Clique UI','ui',0,4,'Trava seca 0ms','clique:Clique'],
['sino_marco','Sino de marco','marco',0,4,'Sino/harpa p/ 8 fanfarras','ui_abrir:Abrir painel|saque_item:Saque item|moedas_venda:Moedas/venda|missao_pronta:Missão/contrato|subir_nivel:Subir nível|subir_patente:Nova patente|conquista_epica:Conquista épica|evento_vitoria:Vitória'],
['col_minerio_raro','Minério raro','coleta',1,5,'Fratura 0ms + 4 sinos cristal','prata_lua:Prata-lua|estelita:Estelita:1.12:1.04|ecolita:Ecolita:1.2:1.06'],
['tiro_flecha','Tiro de flecha','perigo',1,5,'Twang 0ms + assobio pan','tiro:Flecha'],
['veneno','Veneno','perigo',1,5,'Ferrão ácido 0ms + 3 bolhas','veneno:Veneno'],
['aviso_aoe','Aviso em área','perigo',1,5,'2 pulsos urgentes 0/+150ms','aviso:Alerta'],
['estouro_aoe','Estouro em área','perigo',1,5,'Explosão 0ms + detritos','estouro:Explosão'],
['queda_morte','Queda / morte','perigo',1,5,'Queda 0ms + 3 badaladas','queda:Queda'],
['equip_quebra','Desgaste / quebra','perigo',1,5,'Ruptura 0ms + 3 estilhaços','quebra:Quebra'],
['chefe_guardiao','Guardião de Cinzas','chefe',1,5,'Impacto 0ms + rugido + trompa','guardiao:Guardião|contadora_cinzas:Contadora:1.12'],
['chefe_soberano','Soberano do Inverno','chefe',1,5,'Gelo 0ms + brado + 5 cristais','soberano:Soberano|lanterneira_gelo:Lanterneira:1.15'],
['chefe_escora','Escora Viva','chefe',1,5,'Tremor 0ms + chicote + brasa','escora_viva:Escora Viva'],
['chefe_eco_sino','Eco do Sino','chefe',1,5,'Badalada 0ms + brado + ressonância','eco_sino:Eco do Sino'],
['evento_derrota','Derrota / fúria','marco',1,5,'Trovão 0ms + cadência','derrota:Derrota|furia:Fúria:1.22:1.04'],
['sussurro_vale','Sussurro do Vale','marco',1,5,'Sopro 18ms + coro cristal','sussurro:Sussurro'],
].map(([id,nome,familia,ex,gi,desc,pr])=>({id,nome,familia,tipo:ex?'exclusivo':'compartilhado',grupo:GRP[gi],desc,presets:pr.split('|').map(x=>{const[a,b,r,g]=x.split(':');return{id:a,nome:b,rate:+(r||1),ganho:+(g||1)};})}));
const MS={},PM={},MOB={},CHF={};
for(const s of SONS){MS[s.id]=s;for(const p of s.presets){if(s.familia!='oficio'&&p.id!='ferido'&&!PM[p.id])PM[p.id]=[s.id,p.rate,p.ganho];if(s.familia=='mob'&&p.id!='ferido')MOB[p.id]=[s.id,p.rate];if(s.familia=='chefe')CHF[p.id]=[s.id,p.rate];}}
const DB=Object.fromEntries('rebenta_forno:goblin surdo:golem gosma_mae:gosma tres_patas:lobo papa_farinha:urso orelha_rasgada:lobo fiandeira:aranha desgarrado:lobo_branco capataz:goblin primeiro_turno:golem olho_so:arqueiro porta_estandarte:esqueleto tecela_do_oeste:aranha mensageiro:rondante escavador:golem velha_couraca:caranguejo dono_da_trilha:urso vigia_da_neve:golem_gelo sineiro:esqueleto moedor:golem sem_coleira:lobo_branco quebra_escora:goblin voz_da_lama:gosma carregador:golem_gelo brasa_velha:cao_cinza badalo_rachado:colosso_sino'.split(' ').map(x=>x.split(':')));
const MARCOS={
  ui_abrir:[[.67,0,.58],[1,.068,.48]],saque_item:[[.75,0,.68],[1,.072,.8]],
  moedas_venda:[[1.12,0,.72],[1.5,.068,.8],[1.68,.136,.66]],
  missao_pronta:[[.56,0,.66],[.75,.075,.74],[1,.15,.86]],
  subir_nivel:[[.5,0,.64],[.63,.07,.7],[.75,.14,.76],[1,.21,.9]],
  subir_patente:[[.45,0,.66],[.56,.082,.72],[.75,.164,.8],[1.12,.246,.92]],
  conquista_epica:[[.6,0,.7],[.75,.072,.76],[1,.144,.84],[1.26,.216,.94]],
  evento_vitoria:[[.56,0,.72],[.75,.08,.78],[1.12,.16,.9]],
};

function polirBuffer(buf,alvoPk){
  const n=buf.length,L=buf.getChannelData(0),R=buf.getChannelData(1);
  // Alargador Haas estéreo (>60Hz, 12ms) preservando o sub no centro
  const hd=Math.min(n-1,Math.round(SR_SFX*.012)),k=1-Math.exp(-TWO*60/SR_SFX);
  const cL=Float32Array.from(L),cR=Float32Array.from(R);let lL=0,lR=0;
  for(let i=hd;i<n;i++){
    const a=cL[i-hd],b=cR[i-hd];lL+=k*(a-lL);lR+=k*(b-lR);
    const sL=a-lL,sR=b-lR;L[i]+=sR*.56-sL*.26;R[i]-=sL*.56-sR*.26;
  }
  const fi=Math.min(n,Math.round(SR_SFX*.0015)),fo=Math.min(n,Math.round(SR_SFX*.014));
  let pk=0;
  for(const d of[L,R]){
    for(let i=0;i<fi;i++)d[i]*=i/fi;
    for(let i=0;i<fo;i++){const t=1-i/fo;d[n-fo+i]*=t*t;}
    let s=0;for(let i=0;i<n;i++)s+=d[i];const dc=s/n;
    if(Math.abs(dc)>1e-5)for(let i=0;i<n;i++)d[i]-=dc;
    for(let i=0;i<16&&i<n;i++){d[i]*=i/16;d[n-1-i]*=i/16;}
    for(let i=0;i<n;i++){const a=Math.abs(d[i]);if(a>pk)pk=a;}
  }
  if(pk>1e-5){const g=alvoPk/pk;for(const d of[L,R])for(let i=0;i<n;i++)d[i]*=g;}
  return buf;
}
async function renderizarSom(id){
  const sp=FX[id];if(!sp)return null;
  const[dur,pk,drive,wet,build]=sp,off=new OfflineAudioContext(2,Math.ceil(dur*SR_SFX),SR_SFX);
  build(criarRig(off,drive,wet));
  return polirBuffer(await off.startRendering(),pk);
}

export function criarAudio(opcoes={}){
  const injetado=!!opcoes.ctx,destFixo=opcoes.destino||null;
  let ctx=opcoes.ctx||null,master,limiter,saida,rr=0,lruCap=SONS.length;
  const prefs=injetado?{mudo:false,vol:.75}:lerP(),ultimo=new Map(),ativas=[],cache=new Map(),pend=new Map(),hist=[];

  function ligar(c){
    ctx=c;master=c.createGain();master.gain.value=cVol(prefs.vol,prefs.mudo);
    const dest=destFixo||c.destination;
    if(opcoes.semLimiter){limiter=saida=null;master.connect(dest);return;}
    limiter=c.createDynamicsCompressor();
    limiter.threshold.value=-8;limiter.knee.value=12;limiter.ratio.value=6;limiter.attack.value=.003;limiter.release.value=.14;
    const pre=c.createGain();pre.gain.value=.25;
    const sh=c.createWaveShaper();sh.curve=obterTeto();sh.oversample='4x';
    saida=c.createGain();saida.gain.value=4;
    master.connect(limiter);limiter.connect(pre);pre.connect(sh);sh.connect(saida);saida.connect(dest);
  }
  if(ctx)ligar(ctx);
  function desbloquear(){
    if(!ctx){const AC=typeof window!='undefined'&&(window.AudioContext||window.webkitAudioContext);if(!AC)return false;try{ligar(new AC({latencyHint:'interactive'}));}catch{try{ligar(new AC());}catch{return false;}}}
    if(ctx.state!='running'&&typeof ctx.resume=='function')try{ctx.resume().catch(()=>{});}catch{}return true;
  }
  const conectarAnalisador=a=>{const n=saida||limiter||master;if(!n||!a)return false;try{n.connect(a);return true;}catch{return false;}};
  const aplicar=()=>{if(!master||!ctx)return;const a=cVol(prefs.vol,prefs.mudo);try{master.gain.cancelScheduledValues(ctx.currentTime);master.gain.setTargetAtTime(a,ctx.currentTime,.015);}catch{master.gain.value=a;}};
  const setMudo=m=>{prefs.mudo=!!m;if(!injetado)salP(prefs);aplicar();};
  const setVolume=v=>{prefs.vol=clamp01(Number(v));if(!injetado)salP(prefs);aplicar();};
  const tocarLRU=(id,b)=>{if(cache.has(id))cache.delete(id);cache.set(id,b);while(cache.size>lruCap)cache.delete(cache.keys().next().value);};
  function garantir(id){
    if(cache.has(id)){const b=cache.get(id);tocarLRU(id,b);return Promise.resolve(b);}
    if(pend.has(id))return pend.get(id);
    const pr=renderizarSom(id).then(b=>{pend.delete(id);if(b)tocarLRU(id,b);return b;}).catch(()=>{pend.delete(id);return null;});
    pend.set(id,pr);return pr;
  }
  // Lotes rápidos (2 buffers/fatia via requestIdleCallback ou setTimeout(8)) -> <0.5s.
  function preaquecer(ids,onProg){
    const lista=(Array.isArray(ids)&&ids.length?ids:SONS.map(s=>s.id)).filter(id=>FX[id]);
    if(lista.length>lruCap)lruCap=Math.min(SONS.length,lista.length);
    return new Promise(res=>{
      let i=0,feitos=0;
      const prox=()=>{
        const lote=[];
        while(i<lista.length&&lote.length<2){const id=lista[i++];if(cache.has(id))feitos++;else lote.push(garantir(id).then(()=>{feitos++;}));}
        if(!lote.length){onProg?.(feitos,lista.length);res(cache.size);return;}
        Promise.all(lote).then(()=>{
          onProg?.(feitos,lista.length);
          if(i>=lista.length){res(cache.size);return;}
          typeof requestIdleCallback=='function'?requestIdleCallback(prox,{timeout:32}):setTimeout(prox,8);
        });
      };
      prox();
    });
  }
  const soltar=(v)=>{
    const i=ativas.indexOf(v);if(i>=0)ativas.splice(i,1);
    if(v.m)return;v.m=1;
    try{v.s.onended=null;v.s.disconnect();v.g.disconnect();}catch{}
  };
  // Micro-fade 14ms anti-clique ao roubar voz excedente (sem stop seco).
  const roubar=(v)=>{
    if(v.m)return;
    const i=ativas.indexOf(v);if(i>=0)ativas.splice(i,1);
    v.m=1;const now=ctx.currentTime;
    try{
      v.g.gain.cancelScheduledValues(now);
      v.g.gain.setValueAtTime(Math.max(.0001,v.gn),now);
      v.g.gain.linearRampToValueAtTime(.0001,now+.014);
      v.s.onended=()=>{try{v.s.disconnect();v.g.disconnect();}catch{}};
      v.s.stop(now+.016);
    }catch{try{v.s.stop();v.s.disconnect();v.g.disconnect();}catch{}}
  };
  // Corte rápido 5ms anti-estalo para troca de arma/canal e rajadas 1:1.
  const cortarRapido=(v)=>{
    if(v.m)return 0;
    const i=ativas.indexOf(v);if(i>=0)ativas.splice(i,1);
    v.m=1;const now=ctx.currentTime;
    try{
      v.g.gain.cancelScheduledValues(now);
      v.g.gain.setValueAtTime(Math.max(.0001,v.gn),now);
      v.g.gain.linearRampToValueAtTime(.0001,now+.005);
      v.s.onended=()=>{try{v.s.disconnect();v.g.disconnect();}catch{}};
      v.s.stop(now+.007);
    }catch{try{v.s.stop();v.s.disconnect();v.g.disconnect();}catch{}}
    return 1;
  };
  const cortar=(pref='')=>{
    if(!pref||!ctx)return 0;let n=0;
    for(let i=ativas.length-1;i>=0;i--){const c=ativas[i].c;if(c===pref||c.startsWith(pref))n+=cortarRapido(ativas[i]);}
    return n;
  };
  const pararTudo=()=>{if(!ctx)return 0;let n=0;while(ativas.length)n+=cortarRapido(ativas[ativas.length-1]);return n;};
  // Ducking suave nas vozes anteriores da família + corte imediato no mesmo canal + prioridade + teto MAX_FAM=3 (perigo=4) / MAX_VOZES=14.
  const escolherVit=(lista,prio)=>{let vit=null;for(const v of lista)if(v.p<=prio&&(!vit||v.p<vit.p))vit=v;return vit;};
  const prepararPolifonia=(fam,enc,canal,prio=1)=>{
    const now=ctx.currentTime,limFam=fam=='perigo'?MAX_FAM_PERIGO:MAX_FAM;
    if(canal&&!enc)for(let i=ativas.length-1;i>=0;i--)if(ativas[i].c===canal)(canal.startsWith('coleta:')?roubar:cortarRapido)(ativas[i]);
    if(!enc){
      let daFam=ativas.filter(v=>v.f==fam);
      while(daFam.length>=limFam){const vit=escolherVit(daFam,prio);if(!vit)return false;roubar(vit);daFam=daFam.filter(v=>v!==vit);}
    }
    while(ativas.length>=MAX_VOZES){const vit=escolherVit(ativas,prio);if(!vit)return false;roubar(vit);}
    for(const v of ativas)if(v.f==fam){
      v.gn*=.55;
      try{v.g.gain.cancelScheduledValues(now);v.g.gain.setTargetAtTime(Math.max(.0001,v.gn),now,.008);}catch{}
    }
    return true;
  };
  const pode=(id,o)=>{
    const prev=!!o.preview;
    if(!prev&&!injetado&&typeof document!='undefined'&&document.hidden)return 0;
    if(!prev&&(prefs.mudo||prefs.vol<=0))return 0;
    if(!ctx&&!desbloquear())return 0;
    if(!injetado&&!prev&&ctx.state!='running')return 0;
    if(prev&&ctx.state!='running')desbloquear();
    if(!prev&&!injetado&&o.dedupe){const now=typeof performance!='undefined'?performance.now():Date.now();if(now-(ultimo.get(id)??-1e9)<4)return 0;ultimo.set(id,now);}
    return 1;
  };
  function disparar(id,b,o){
    const fam=MS[id].familia,prev=!!o.preview,att=prev?1:aten(o.dist);if(att<=.01)return false;
    const canal=o.canal?String(o.canal):'',prio=(fam=='perigo'||fam=='marco')?3:(o.prioridade??1);
    if(!prepararPolifonia(fam,!!o.enc,canal,prio))return false;
    const ix=o.exato||o.enc?0:(rr++&3);
    const s=ctx.createBufferSource(),g=ctx.createGain();
    const rt=Math.max(.38,Math.min(2.4,(o.rate??1)*(o.exato||o.enc?1:RR_R[ix])));
    const gn=Math.min(1,Math.max(.02,(o.ganho??1)*att*(o.exato||o.enc?1:RR_G[ix])));
    s.buffer=b;if(rt!=1)s.playbackRate.value=rt;g.gain.value=gn;s.connect(g);g.connect(master);
    const v={s,g,id,f:fam,c:canal,gn,p:prio,m:0};ativas.push(v);
    s.onended=()=>soltar(v);
    const t0=ctx.currentTime+(o.atraso??0),maxD=o.maxDur?Math.min(b.duration/rt,o.maxDur):b.duration/rt;
    s.start(t0);s.stop(t0+maxD+.02);
    hist.push({id,canal,rate:+rt.toFixed(3),ganho:+gn.toFixed(3),em:typeof performance!='undefined'?Math.round(performance.now()):Date.now()});
    if(hist.length>40)hist.shift();
    return true;
  }
  function tocarBuffer(id,o={}){
    const meta=MS[id];if(!meta||!pode(id,o))return false;
    if(cache.has(id)){const b=cache.get(id);tocarLRU(id,b);return disparar(id,b,o);}
    return garantir(id).then(b=>b&&ctx?disparar(id,b,o):false);
  }
  function marco(q,o={}){
    if(q=='evento_derrota'||q=='derrota'||q=='furia')return tocarBuffer('evento_derrota',{...o,rate:q=='furia'?1.22:o.rate??1});
    if(q=='sussurro'||q=='sussurro_vale')return tocarBuffer('sussurro_vale',o);
    const sn=MARCOS[q];if(!sn||!pode('marco:'+q,o))return false;
    const go=b=>{for(let i=ativas.length-1;i>=0;i--)if(ativas[i].f=='marco')roubar(ativas[i]);let ok=false;for(const[rate,atraso,ganho]of sn)ok=disparar('sino_marco',b,{...o,rate,atraso,ganho:ganho*(o.ganho??1),maxDur:.76-atraso,enc:1,exato:1})||ok;return ok;};
    if(cache.has('sino_marco')){const b=cache.get('sino_marco');tocarLRU('sino_marco',b);return go(b);}
    return garantir('sino_marco').then(b=>b&&ctx?go(b):false);
  }
  const byP=(k,fb,o={})=>{const m=PM[k]||fb;return tocarBuffer(m[0],{...o,rate:m[1]*(o.rate??1),ganho:(m[2]??1)*(o.ganho??1)});};
  const espada=(a,o)=>byP(a,['golpe_leve',1,1],o),escudo=(a,o)=>byP(a,['def_couro',.92,1],o);
  const coleta=(p,r='',o={})=>p=='mineracao'&&/lua|estel|ecol/.test(r)?byP(/ecol/.test(r)?'ecolita':/estel/.test(r)?'estelita':'prata_lua',['col_minerio_raro',1,1],o):byP(r,{corte:['col_corte',1,1],mineracao:['col_minerio',1,1],pesca:['col_pesca',1,1]}[p]||['col_erva',1,1],o);
  const oficio=(e,o={})=>tocarBuffer(e=='fogueira'?'oficio_fogo':e=='forja'||e=='conserto'?'oficio_forja':'oficio_bancada',{...o,rate:e=='conserto'?1.1:o.rate??1});
  const consumir=(i='',o={})=>tocarBuffer(/pocao|tonico|elixir/.test(i)?'bebida_cura':'comida_solida',{...o,rate:/elixir_eco/.test(i)?1.18:/elixir/.test(i)?1.12:/tonico/.test(i)?1.04:/pocao/.test(i)?.95:/pao/.test(i)?1.04:1});
  const CHF_HIT={escora_viva:.92,guardiao:1,contadora_cinzas:1.1,soberano:1.06,lanterneira_gelo:1.18,eco_sino:.96};
  const resM=c=>{const k=String(c||'').toLowerCase();return CHF[k]?[...CHF[k],1]:MOB[k]?[...MOB[k],1]:DB[k]?[...MOB[DB[k]],.86]:['mob_fera',1,1];};
  const mobAtaque=(c,o={})=>{const[id,r,g]=resM(c);return tocarBuffer(id,{...o,rate:r*g*(o.rate??1)});};
  const mobFerido=(c,o={})=>{
    const k=String(c||'').toLowerCase();
    if(CHF[k])return tocarBuffer('chefe_ferido',{...o,rate:(CHF_HIT[k]??CHF[k][1])*(o.rate??1),ganho:(o.ganho??1)*.72});
    const[id,r,g]=resM(k);
    return tocarBuffer(id,{...o,rate:r*g*1.22*(o.rate??1),ganho:(o.ganho??1)*.7});
  };
  const chefe=(id,o={})=>{
    const k=String(id||'').toLowerCase();
    if(CHF[k])return tocarBuffer(CHF[k][0],{...o,rate:CHF[k][1]*(o.rate??.88)});
    const[s,r,g]=resM(k);
    return tocarBuffer(s,{...o,rate:r*g*(o.rate??.82),ganho:o.ganho??1});
  };
  const perigo=(t,o={})=>tocarBuffer({tiro:'tiro_flecha',veneno:'veneno',aviso:'aviso_aoe',estouro:'estouro_aoe',queda:'queda_morte',morte:'queda_morte',quebra:'equip_quebra'}[t]||t,o);
  const ui=(t,o={})=>t=='abrir'?marco('ui_abrir',o):tocarBuffer('ui_clique',o);
  const tocar=(t,o={})=>{const k=String(t||'');return MS[k]?tocarBuffer(k,o):MARCOS[k]||/^(derrota|furia|sussurro)$/.test(k)?marco(k,o):CHF[k]?chefe(k,o):k.startsWith('espada_')?espada(k,o):k.startsWith('cota_')||k=='gibao_couro'||k=='manto_seda'?escudo(k,o):perigo(k,o);};
  const limparHistorico=()=>{hist.length=0;};
  const canaisAtivos=()=>ativas.filter(v=>!v.m).map(v=>({id:v.id,canal:v.c}));
  const estado=()=>{let bytes=0;for(const b of cache.values())bytes+=b.length*8;return{mudo:prefs.mudo,vol:prefs.vol,ativo:!!ctx&&ctx.state=='running',vozes:ativas.length,maxVozes:MAX_VOZES,maxFam:MAX_FAM,sr:SR_SFX,buffers:SONS.length,cache:cache.size,lruMax:lruCap,ramKB:Math.round(bytes/1024),ultimos:hist.slice()};};
  const listarSons=()=>SONS.map(s=>({...s,dur:+FX[s.id][0].toFixed(2),presets:s.presets.map(p=>({...p}))}));
  return{desbloquear,getCtx:()=>ctx,conectarAnalisador,setVolume,setMudo,cortar,pararTudo,limparHistorico,canaisAtivos,estado,listarSons,tocarBuffer,preaquecer,marco,espada,escudo,coleta,oficio,consumir,mobAtaque,mobFerido,chefe,perigo,ui,tocar};
}
