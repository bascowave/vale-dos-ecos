# Criaturas: modela, anima e renderiza. Uso: blender -b --factory-startup -P criaturas.py -- PASTA [nome,nome...]
# Depois: python pixelar.py PASTA ../../web/arte   (uma folha PNG por criatura)
# Todas têm os mesmos 17 quadros: parado 0-3, andar 4-9, bater 10-15 (recolhe, ergue, segura, desce, impacto, volta) e dano 16.
# Cor de peça: '#hex' sombreada, '*#hex' acesa (sem sombra), '~#hex' fina (não some), '@#hex:LxA' olho carimbado com L×A pixels.
import bpy, sys, math, os, json, random
from mathutils import Vector, Euler, Matrix
arg = sys.argv[sys.argv.index('--') + 1:]; SAIDA = arg[0]; QUAIS = arg[1].split(',') if len(arg) > 1 else None
PX, N, ELEV = 8, 8, math.radians(20); g = math.radians
D = bpy.data; cena = bpy.context.scene; pecas, juntas, base = [], {}, {}

# ---------- peças ----------
def J(nome, pai=None, pos=(0, 0, 0)):
    o = D.objects.new(nome, None); cena.collection.objects.link(o); o.parent = juntas.get(pai); o.location = pos; juntas[nome] = o; base[nome] = Vector(pos); return o
def guarda(o, pai, pos, rot, cor): o.parent = juntas[pai]; o.location = pos; o.rotation_euler = [g(a) for a in rot]; pecas.append((o, cor)); return o
def B(pai, pos, tam, cor, ch=.25, rot=(0, 0, 0), afina=1, seg=2, torto=0):
    bpy.ops.mesh.primitive_cube_add(size=1); o = bpy.context.object
    for v in o.data.vertices:
        f = afina if v.co.z > 0 else 1; v.co = Vector((v.co.x * tam[0] * f, v.co.y * tam[1] * f, v.co.z * tam[2])) * (1 + random.uniform(-torto, torto))
    if ch: m = o.modifiers.new('c', 'BEVEL'); m.width = min(tam) * ch; m.segments = seg
    return guarda(o, pai, pos, rot, cor)
def E(pai, pos, raios, cor, rot=(0, 0, 0)):
    bpy.ops.mesh.primitive_ico_sphere_add(subdivisions=3, radius=1); o = bpy.context.object; bpy.ops.object.shade_smooth()
    for v in o.data.vertices: v.co = Vector(a * b for a, b in zip(v.co, raios))
    return guarda(o, pai, pos, rot, cor)
def C(pai, pos, r, alt, cor, rot=(0, 0, 0), lados=5, topo=0):
    """Cone apoiado em `pos`, apontando para +z antes de girar."""
    bpy.ops.mesh.primitive_cone_add(vertices=lados, radius1=r, radius2=topo, depth=alt); o = bpy.context.object
    for v in o.data.vertices: v.co.z += alt / 2
    return guarda(o, pai, pos, rot, cor)
def pedra(pai, pos, tam, cor, rot=(0, 0, 0), ch=.13): return B(pai, pos, tam, cor, ch, rot, seg=1, torto=.07)

# ---------- quadrúpedes ---------- (o tronco gira no quadril; as patas de trás ficam no chão)
def quadrupede(h, comp, larg):
    """h: altura da pata; comp: distância entre quadril e ombro."""
    J('corpo', 'raiz', (0, comp / 2, h)); J('pescoco', 'corpo', (0, -comp, .25)); J('mandibula', 'pescoco'); J('cauda', 'corpo', (0, .3, .2))
    for s, l in ((-1, 'd'), (1, 'e')): J('f' + l, 'corpo', (s * larg, -comp, 0)); J('t' + l, 'raiz', (s * larg, comp / 2, h))
def pata4(k, amp, alto):
    p = {}
    for n, f in (('fd', 0), ('te', 0), ('fe', .5), ('td', .5)):
        a = 2 * math.pi * (k / 6 + f); p[n] = (math.sin(a) * amp, 0, 0); p[n + '+'] = (0, 0, max(0, math.cos(a)) * alto)
    return p
def quadros4(amp=32, alto=.14, bote=.45, sobe=0, cauda=12):
    """sobe: graus que ergue o corpo antes de bater (o urso fica de pé)."""
    P = [{'pescoco': (a, 0, 0), 'corpo+': (0, 0, -b), 'fd+': (0, 0, b), 'fe+': (0, 0, b), 'cauda': (0, 0, c)} for a, b, c in ((0, 0, 0), (2, .015, cauda), (5, .04, 0), (2, .015, -cauda))]
    for k in range(6): b = .05 * abs(math.sin(math.pi * k / 3)); P.append({**pata4(k, amp, alto), 'corpo+': (0, 0, b), 'pescoco': (-4 + 5 * math.cos(2 * math.pi * k / 3), 0, 0), 'cauda': (-14, 0, cauda * math.sin(math.pi * k / 3))})
    if sobe: P += [{'corpo': (6, 0, 0), 'pescoco': (10, 0, 0), 'raiz+': (0, 0, 0)}, {'corpo': (-sobe * .6, 0, 0), 'fd': (-20, 0, 0), 'fe': (-10, 0, 0), 'pescoco': (sobe * .3, 0, 0)},
                   {'corpo': (-sobe, 0, 0), 'corpo+': (0, .1, .1), 'fd': (-46, 0, 0), 'fe': (-34, 0, 0), 'pescoco': (sobe * .62, 0, 0), 'mandibula': (26, 0, 0)},
                   {'corpo': (-sobe * .4, 0, 0), 'fd': (-60, 0, 0), 'fe': (-56, 0, 0), 'pescoco': (sobe * .3, 0, 0), 'mandibula': (26, 0, 0), 'raiz+': (.12, 0, 0)},
                   {'corpo': (13, 0, 0), 'fd': (-30, 0, 0), 'fe': (-26, 0, 0), 'pescoco': (8, 0, 0), 'mandibula': (22, 0, 0), 'raiz+': (.25, 0, 0)}, {'corpo': (6, 0, 0), 'fd': (-14, 0, 0), 'fe': (-12, 0, 0), 'raiz+': (.14, 0, 0)}]
    else: P += [{'corpo': (5, 0, 0), 'corpo+': (0, .1, -.1), 'fd': (-24, 0, 0), 'fe': (-20, 0, 0), 'pescoco': (14, 0, 0)}, {'corpo': (9, 0, 0), 'corpo+': (0, .18, -.12), 'fd': (-34, 0, 0), 'fe': (-30, 0, 0), 'pescoco': (6, 0, 0)}, {'corpo': (9, 0, 0), 'corpo+': (0, .2, -.13), 'fd': (-34, 0, 0), 'fe': (-30, 0, 0), 'pescoco': (2, 0, 0)},
                {'corpo': (-20, 0, 0), 'raiz+': (bote * .6, 0, .12), 'fd': (-50, 0, 0), 'fe': (-60, 0, 0), 'td': (34, 0, 0), 'te': (30, 0, 0), 'pescoco': (8, 0, 0), 'mandibula': (34, 0, 0), 'cauda': (-20, 0, 0)},
                {'corpo': (-7, 0, 0), 'raiz+': (bote, 0, .04), 'fd': (-42, 0, 0), 'fe': (-50, 0, 0), 'td': (38, 0, 0), 'te': (32, 0, 0), 'pescoco': (24, 0, 0), 'mandibula': (10, 0, 0), 'cauda': (-24, 0, 0)}, {'corpo': (3, 0, 0), 'raiz+': (bote * .4, 0, 0), 'fd': (-16, 0, 0), 'fe': (-10, 0, 0), 'pescoco': (6, 0, 0)}]
    P.append({'corpo': (-9, 0, 0), 'raiz+': (-.2, 0, 0), 'fd': (-24, 0, 0), 'fe': (10, 0, 0), 'pescoco': (-20, 0, 24), 'mandibula': (20, 0, 0), 'cauda': (30, 0, 0)}); return P

# ---------- humanoides ----------
def humanoide(perna=.62, torso=.74, ombro=.46, braco=.36, quadril=.2):
    J('corpo', 'raiz', (0, 0, perna)); J('tronco', 'corpo'); J('cabeca', 'tronco', (0, -.02, torso))
    for s, l in ((-1, 'd'), (1, 'e')): J('b' + l, 'tronco', (s * ombro, 0, torso - .12)); J('a' + l, 'b' + l, (s * .03, 0, -braco)); J('p' + l, 'raiz', (s * quadril, 0, perna))
    J('mao', 'ad', (0, 0, -braco * .72)); J('maoe', 'ae', (0, 0, -braco * .72))
def hum(alto=0, dx=0, inc=0, torce=0, cab=0, bd=12, be=8, abre=9, cd=28, ce=16, lam=-24, fora=48, lame=0, pd=0, pe=0, sd=0, se=0, giro=0, **mais):
    """Mesma linguagem das poses de arte/pessoa/pessoa.py. lam: para onde a arma aponta; lame: idem, na mão esquerda."""
    e = lambda m: tuple(math.degrees(a) for a in m.to_euler())
    solta = lambda b, c, l, f: e(Matrix.Rotation(g(b + c), 3, 'X') @ Matrix.Rotation(g(-f), 3, 'Z') @ Matrix.Rotation(g(-l), 3, 'X'))
    return {'raiz+': (dx, 0, 0), 'raiz': (0, 0, giro), 'corpo+': (0, 0, alto), 'tronco': (inc, 0, torce), 'cabeca': (cab - inc * .6, 0, -torce - giro * .5), 'bd': (-bd, abre, 0), 'be': (-be, -abre, 0), 'ad': (-cd, 0, 0), 'ae': (-ce, 0, 0),
            'mao': solta(bd, cd, lam, fora), 'maoe': solta(be, ce, lame, 0), 'pd': (-pd, 0, 0), 'pe': (-pe, 0, 0), 'pd+': (0, 0, sd), 'pe+': (0, 0, se), **mais}
def passos(amp=1, **m): return [hum(**{**m, **{k: v * amp if k in ('pd', 'pe', 'bd', 'be', 'torce') else v for k, v in p.items()}}) for p in (dict(pd=32, pe=-32, bd=-14, be=30, torce=-6), dict(pd=12, pe=-14, sd=.03, se=.13, bd=0, be=12, alto=.06), dict(pd=-16, pe=14, se=.05, bd=18, be=-8, alto=.03, torce=4), dict(pd=-32, pe=32, bd=32, be=-20, torce=6), dict(pd=-14, pe=12, sd=.13, se=.03, bd=20, be=-4, alto=.06), dict(pd=14, pe=-16, sd=.05, bd=0, be=14, alto=.03, torce=-4))]
def respira(**m): return [hum(**m), hum(**{**m, 'alto': -.015, 'abre': m.get('abre', 9) + 2}), hum(**{**m, 'alto': -.04, 'abre': m.get('abre', 9) + 4, 'cab': m.get('cab', 0) + 3}), hum(**{**m, 'alto': -.015, 'abre': m.get('abre', 9) + 2})]
def corta(dois=0, **m):
    """Ergue a arma bem alto e desce. dois: a mão esquerda acompanha."""
    b = lambda v: {'be': v, 'ce': 26} if dois else {}
    return [hum(**{**m, **p}) for p in (dict(giro=12, alto=-.05, inc=-6, torce=-16, bd=95, cd=60, lam=110, fora=0, pd=-14, pe=14, **b(88)), dict(giro=20, alto=.02, inc=-10, torce=-10, bd=150, cd=30, lam=116, fora=0, pd=-18, pe=18, **b(140)), dict(giro=20, alto=.05, inc=-13, torce=-10, bd=166, cd=18, lam=112, fora=0, pd=-20, pe=20, cab=-6, **b(156)),
        dict(giro=26, alto=-.03, inc=10, torce=8, bd=96, cd=10, lam=40, fora=0, pd=24, pe=-22, dx=.14, **b(90)), dict(giro=28, alto=-.1, inc=24, torce=14, bd=54, cd=6, lam=-22, fora=0, pd=30, pe=-28, dx=.24, cab=-10, **b(50)), dict(giro=16, alto=-.05, inc=10, torce=6, bd=32, cd=18, lam=-26, fora=14, pd=14, pe=-14, dx=.12, **b(30)))]
def apanha(**m): return [hum(**{**m, 'alto': -.04, 'inc': -20, 'torce': 10, 'bd': -26, 'cd': 40, 'be': -34, 'ce': 30, 'abre': 32, 'cab': -14, 'pd': 20, 'pe': -8, 'dx': -.2})]
def espada(pai, comp, larg, lam, guarda_, cabo='#6e4128', gr=.1):
    B(pai, (0, 0, 0), (.12, .34, .12), cabo, 0); B(pai, (0, -.2, 0), (.15, .11, larg * 2.2), guarda_, .2); B(pai, (0, -.25 - comp / 2, 0), (gr, comp, larg), '~' + lam, 0); B(pai, (0, -.25 - comp, 0), (gr, larg * .72, larg * .72), '~' + lam, 0, (45, 0, 0))

# ---------- criaturas ---------- cada uma devolve: lado do quadro, giro, escala, poses
def urso():
    p, e, f = '#8a5a3c', '#5f3c29', '#c39a70'
    quadrupede(.82, 1.5, .4)
    E('corpo', (0, .02, .22), (.66, .7, .66), p); E('corpo', (0, -.72, .26), (.62, .85, .62), p); E('corpo', (0, -1.36, .42), (.66, .62, .7), p); E('corpo', (0, -1.3, .92), (.4, .46, .34), e); E('cauda', (0, .32, .1), (.16, .16, .16), e)
    E('pescoco', (0, -.42, .18), (.5, .5, .46), p); E('pescoco', (0, -.8, .06), (.27, .32, .22), f); B('pescoco', (0, -1.12, .14), (.2, .12, .14), '#2f2030', .3); E('mandibula', (0, -.72, -.14), (.22, .3, .1), f)
    for s in (-1, 1): E('pescoco', (s * .36, -.3, .58), (.18, .11, .18), e); E('pescoco', (s * .36, -.37, .57), (.09, .08, .09), f); B('pescoco', (s * .2, -.92, .34), (.15, .12, .17), '@#2a1b33:1x2', 0)
    for s, l in ((-1, 'd'), (1, 'e')):
        E('f' + l, (0, 0, -.1), (.3, .34, .46), p); B('f' + l, (0, -.04, -.6), (.42, .5, .44), e, .3); E('t' + l, (0, 0, -.04), (.32, .42, .46), p); B('t' + l, (0, -.06, -.6), (.42, .54, .44), e, .3)
        for x in (-.12, 0, .12): B('f' + l, (x, -.3, -.74), (.08, .14, .1), '#f3e6cc', 0)
    return 80, 46, 1.36, quadros4(24, .12, sobe=62, cauda=0)
def rondante():
    n, e, k = '#6f8799', '#46586e', '#2b2a40'
    J('corpo', 'raiz', (0, 0, .5)); J('barra', 'corpo'); J('tronco', 'corpo', (0, 0, .5)); J('cabeca', 'tronco', (0, -.04, .86)); J('capuz', 'cabeca')
    for s, l in ((-1, 'd'), (1, 'e')): J('b' + l, 'tronco', (s * .46, -.04, .66)); J('a' + l, 'b' + l, (s * .03, 0, -.36)); J('mao' if s < 0 else 'maoe', 'a' + l, (0, 0, -.28))
    C('barra', (0, 0, -.22), .66, 1.5, e, lados=9, topo=.3)
    for i in range(9): a = i * 40 + 12; C('barra', (math.cos(g(a)) * .5, math.sin(g(a)) * .46, -.06), .22, .34 + .16 * (i % 3), e if i % 2 else n, (180, 0, 0), 4)
    B('tronco', (0, 0, .34), (.84, .56, .8), n, .3, afina=.84); B('tronco', (0, .02, .7), (1.08, .7, .26), e, .4); B('tronco', (.05, -.3, .3), (.12, .08, .8), '#a08a5a', 0, (0, 30, 0))
    E('capuz', (0, .04, .32), (.48, .5, .5), n); C('capuz', (0, .22, .56), .3, .56, n, (-52, 0, 0), 7); E('cabeca', (0, -.26, .26), (.34, .3, .34), k); B('capuz', (0, -.34, .62), (.7, .2, .16), e, .4)
    for s in (-1, 1): B('cabeca', (s * .16, -.56, .28), (.14, .08, .14), '@#9ff0e8:1x2', 0)
    for l, m in (('d', 'mao'), ('e', 'maoe')): B('b' + l, (0, 0, -.16), (.34, .38, .46), n, .3); B('a' + l, (0, 0, -.08), (.32, .36, .34), e, .3, afina=.8); B('a' + l, (0, 0, -.28), (.2, .22, .18), '#d8cfb8', .3); espada(m, .62, .17, '#a6e06a', '#5b4a33')
    fl = lambda i, **m: hum(**{'bd': 26, 'be': 22, 'cd': 44, 'ce': 44, 'lam': -34, 'lame': -34, 'fora': 24, 'abre': 14, **m}, barra=(0, 0, i * 9), **({}))
    b = lambda z, **m: {**fl(0, **m), 'corpo+': (0, 0, z)}
    P = [b(.06), b(.02), b(-.02), b(.02)] + [{**fl(k, inc=16, cab=-6, bd=-12 + 6 * math.sin(k), be=-16 - 6 * math.sin(k)), 'corpo+': (0, 0, .05 * math.sin(math.pi * k / 3)), 'barra': (-16 + 5 * math.sin(math.pi * k / 1.5), 0, 0)} for k in range(6)]
    P += [b(0, inc=-8, bd=70, cd=80, be=60, ce=80, lam=110, lame=110, fora=0), b(.1, inc=-12, bd=140, cd=40, be=130, ce=40, lam=130, lame=130, fora=0), b(.12, inc=-14, bd=150, cd=36, be=140, ce=36, lam=130, lame=130, fora=0),
          b(0, inc=14, bd=88, cd=12, be=80, ce=12, lam=20, lame=24, fora=0, dx=.25, giro=14), b(-.04, inc=24, bd=58, cd=6, be=48, ce=6, lam=-16, lame=-12, fora=0, dx=.45, giro=18, cab=-8), b(0, inc=8, dx=.2)]
    P.append(b(.04, inc=-20, bd=-20, be=-26, abre=36, cab=-12, dx=-.22)); return 48, 24, 1.08, P
def rato():
    p, e, r = '#b08a63', '#8c6846', '#e58c8c'
    quadrupede(.3, .62, .2)
    E('corpo', (0, -.02, .16), (.38, .44, .36), p); E('corpo', (0, -.44, .18), (.33, .42, .31), p); E('pescoco', (0, -.24, .02), (.26, .36, .25), p); B('pescoco', (0, -.6, -.03), (.11, .1, .11), r, .3); E('mandibula', (0, -.3, -.16), (.13, .2, .06), e)
    for s in (-1, 1): E('pescoco', (s * .2, -.06, .28), (.17, .08, .19), e); E('pescoco', (s * .2, -.12, .28), (.1, .06, .12), r); B('pescoco', (s * .15, -.42, .1), (.1, .08, .1), '@#2a1b33:1x1', 0)
    for i, (y, z) in enumerate(((.16, -.1), (.36, -.2), (.56, -.24), (.74, -.18), (.9, -.06))): B('cauda', (0, y, z), (.1, .24, .1), '~#d18f7c', 0, ((-24, -12, 0, 24, 40)[i], 0, 0))
    for l in 'de': B('f' + l, (0, -.05, -.18), (.15, .22, .2), e, .3); B('t' + l, (0, -.05, -.16), (.18, .28, .24), e, .3)
    return 32, 60, 1.0, quadros4(40, .06, .3, cauda=22)
def gosma():
    J('corpo', 'raiz'); J('rosto', 'corpo')
    v, e = '#7cc46a', '#4d9457'
    E('corpo', (0, 0, .5), (.8, .74, .62), v); B('corpo', (0, 0, .14), (1.62, 1.5, .28), e, .48, seg=3); E('corpo', (-.36, -.44, .84), (.17, .12, .1), '*#e6ffc4', (0, 20, 0))
    for x, y, r in ((.44, -.3, .1), (.3, .2, .12), (-.5, .1, .1)): E('corpo', (x, y, .92 - abs(x) * .5), (r, r, r), '#b9e58a')
    for s in (-1, 1): B('rosto', (s * .26, -.7, .5), (.16, .1, .24), '@#2a1b33:1x3', 0)
    B('rosto', (0, -.74, .28), (.24, .08, .08), '~#2f5c3c', 0)
    f = lambda a, z=0, **m: {'corpo*': (1 / math.sqrt(a), 1 / math.sqrt(a), a), 'corpo+': (0, 0, z), **m}
    return 32, 20, 1.0, [f(1), f(.96), f(.9), f(.96)] + [f(.74), f(1.12, .06), f(1.2, .3), f(1.08, .4), f(1.12, .16), f(.8)] + [f(.8), f(.66), f(.62), f(1.24, .4, **{'raiz+': (.3, 0, 0)}), f(.72, 0, **{'raiz+': (.5, 0, 0)}), f(1.08, 0, **{'raiz+': (.24, 0, 0)}), f(.8, 0, **{'raiz+': (-.18, 0, 0), 'corpo': (-12, 0, 0)})]
def _lobo(p, e, claro, olho, juba=0):
    quadrupede(.86, 1.2, .22)
    E('corpo', (0, .02, .1), (.29, .4, .34), p); E('corpo', (0, -.55, .08), (.27, .66, .28), p); E('corpo', (0, -1.1, .12), (.33, .44, .43), p); E('corpo', (0, -.6, .28), (.19, .84, .14), e); E('corpo', (0, -1.32, .0), (.22, .24, .3), claro)
    E('pescoco', (0, -.08, .16), (.26, .34, .36), e); E('pescoco', (0, -.36, .42), (.29, .32, .27), p); B('pescoco', (0, -.82, .33), (.19, .62, .17), e, .25, (6, 0, 0)); B('pescoco', (0, -.78, .25), (.21, .5, .12), claro, .3); B('pescoco', (0, -1.13, .37), (.15, .12, .13), '#2a1b33', .3); B('mandibula', (0, -.72, .15), (.17, .5, .09), claro, .3)
    for s in (-1, 1): C('pescoco', (s * .17, -.22, .58), .14, .52, e, (10, s * 10, 0), 4); B('pescoco', (s * .16, -.6, .5), (.12, .1, .12), f'@{olho}:1x1', 0)
    if juba:
        for s in (-1, 1):
            for y, z, a in ((-.02, .22, 30), (.08, .4, 16), (-.02, -.06, 60)): C('pescoco', (s * .2, y, z), .16, .44, p, (-40, s * a, 0), 4)
        for y in (-.2, -.5, -.8, -1.1): C('corpo', (0, y, .32), .12, .3, claro, (-46, 0, 0), 4)
    E('cauda', (0, .16, -.08), (.11, .3, .12), p, (34, 0, 0)); E('cauda', (0, .46, -.3), (.16, .36, .16), e, (38, 0, 0)); C('cauda', (0, .62, -.42), .13, .4, claro, (-126, 0, 0), 5)
    for l in 'de': E('f' + l, (0, 0, -.06), (.14, .19, .32), p); B('f' + l, (0, .0, -.5), (.14, .16, .56), e, .3); B('f' + l, (0, -.06, -.78), (.18, .27, .15), claro, .3); E('t' + l, (0, .02, -.04), (.16, .28, .34), p); B('t' + l, (0, .1, -.42), (.14, .17, .4), e, .3, (-24, 0, 0)); B('t' + l, (0, .1, -.62), (.13, .15, .36), e, .3, (14, 0, 0)); B('t' + l, (0, 0, -.78), (.18, .27, .15), claro, .3)
def lobo(): _lobo('#8d90a6', '#686a85', '#c3c4d0', '#ffd45e'); return 56, 52, 1.0, quadros4(36, .14, .5)
def lobo_branco(): _lobo('#e4edf4', '#a9bccb', '#ffffff', '#4fb4e6', 1); return 64, 52, 1.2, quadros4(36, .14, .5)
def lobo_alfa():
    """O lobo do bosque mais velho: maior, escuro, com juba grisalha e uma cicatriz clara no focinho."""
    _lobo('#565072', '#39344f', '#a79db4', '#ff9c3c', 1)
    for s in (-1, 1):
        for y, z, a in ((.1, .1, 48), (-.16, .5, 8)): C('pescoco', (s * .24, y, z), .17, .52, '#7d7494', (-52, s * a, 0), 4)
    for y in (-1.24, -.98, -.68): C('corpo', (0, y, .34), .15, .42, '#7d7494', (-50, 0, 0), 4)
    B('pescoco', (.07, -.74, .47), (.05, .4, .06), '~#e8c9b4', 0, (0, 0, 24))
    return 80, 52, 1.42, quadros4(34, .14, .5)
def espantalho():
    """Guardava uma lavoura de Toada. Palha, estopa e chapéu; a foice é da última colheita."""
    est, pal, pan, som = '#c9a56b', '#e8c65a', '#7d4a52', '#573340'; humanoide(.74, .84, .5, .42, .16)
    B('tronco', (0, .1, .36), (.12, .12, 1.1), '#6e4128', 0); B('tronco', (0, .08, .7), (1.12, .1, .1), '#6e4128', 0)
    B('tronco', (0, 0, .4), (.8, .5, .82), pan, .3, afina=.92); B('tronco', (.18, -.27, .26), (.24, .05, .24), '#b98a4a', .1); B('tronco', (0, 0, .06), (.86, .54, .12), som, .2); B('tronco', (0, -.02, .84), (.62, .46, .14), pal, .3)
    for i in range(7): a = g(i * 51); C('tronco', (math.cos(a) * .32, math.sin(a) * .2, .02), .1, .3 + .08 * (i % 2), pal, (180, 0, 0), 4)
    E('cabeca', (0, -.02, .36), (.36, .36, .38), est); B('cabeca', (0, -.36, .2), (.32, .06, .05), '~#573340', 0)
    for s in (-1, 1): B('cabeca', (s * .15, -.36, .4), (.15, .08, .16), '@#ff7a3c:2x2', 0)
    B('cabeca', (0, 0, .62), (1.24, 1.1, .09), '#a87b3a', .4); C('cabeca', (.02, .05, .64), .38, .66, '#a87b3a', (-14, 10, 0), 8, topo=.12); B('cabeca', (0, 0, .7), (.74, .72, .1), pan, .3)
    for s, l in ((-1, 'd'), (1, 'e')):
        B('b' + l, (0, 0, -.14), (.3, .34, .46), pan, .3); B('a' + l, (0, 0, -.1), (.26, .3, .32), som, .3); B('p' + l, (0, 0, -.24), (.3, .34, .5), som, .25); B('p' + l, (0, -.03, -.56), (.24, .28, .3), est, .2)
        for x in (-.09, .0, .09): C('a' + l, (x, 0, -.24), .06, .26, pal, (180, x * 160, 0), 4); C('p' + l, (x, -.04, -.6), .07, .2, pal, (180, x * 120, 0), 4)
    B('mao', (0, -.3, 0), (.1, 1.9, .1), '#6e4128', 0)
    for k in range(5): B('mao', (0, -1.18 + .035 * k * k, .1 + .2 * k), (.09, .22 - .026 * k, .26), '~#c3ccd6', 0, (k * -13, 0, 0))
    m = dict(lam=24, fora=30, abre=20); P = respira(**m) + passos(.9, inc=6, **m) + corta(1, **m) + apanha(**{**m, 'abre': 34, 'lam': 74, 'fora': 0})
    for i, p in enumerate(P): p['cabeca'] = (p['cabeca'][0], 5 * math.sin(i * 1.3), p['cabeca'][2])
    return 96, 26, 1.36, P
def aranha():
    p, e, c = '#7a5a8f', '#573d6b', '#c79be0'
    J('corpo', 'raiz', (0, 0, .62)); J('abdome', 'corpo', (0, .18, .08)); J('presas', 'corpo', (0, -.62, -.06))
    E('abdome', (0, .5, .2), (.6, .7, .54), p); E('corpo', (0, -.24, .02), (.4, .44, .3), e)
    for y, x in ((.2, .16), (.5, .24), (.8, .15)): B('abdome', (0, y, .7 - abs(y - .5) * .3), (x * 2, .13, .12), c, .2)
    for s in (-1, 1):
        B('corpo', (s * .13, -.64, .14), (.12, .1, .12), '@#ff6b5e:1x2', 0); C('presas', (s * .11, 0, 0), .08, .3, '~#fff6e0', (168, 0, 0), 4)
        for i, a in enumerate((52, 18, -16, -50)):
            n = f'p{"d" if s < 0 else "e"}{i}'; J(n, 'corpo', (s * .3, -.3 + .13 * i, .02)); juntas[n].rotation_mode = 'ZYX'; r = 0 if s > 0 else 180; az = r - s * a
            d = Vector((math.cos(g(az)), math.sin(g(az)), 0)); B(n, d * .4 + Vector((0, 0, .2)), (.92, .17, .17), '~' + p, .2, (0, -28, az)); B(n, d * .98 + Vector((0, 0, -.1)), (1.0, .13, .13), '~' + e, .2, (0, 66, az))
            E(n, d * .78 + Vector((0, 0, .38)), (.11, .11, .11), c)
    def pern(k, amp=16, sobe=14):
        q = {}
        for s in 'de':
            for i in range(4): a = 2 * math.pi * (k / 6 + (.5 if (i + (s == 'e')) % 2 else 0)); q[f'p{s}{i}'] = (0, (1 if s == 'd' else -1) * max(0, math.cos(a)) * sobe, math.sin(a) * amp)
        return q
    ergue = lambda a, z: {f'p{s}0': (0, (1 if s == 'd' else -1) * a, (1 if s == 'd' else -1) * z) for s in 'de'}
    P = [{'abdome': (0, 0, 0)}, {'corpo+': (0, 0, -.02), 'abdome': (3, 0, 0)}, {'corpo+': (0, 0, -.05), 'abdome': (6, 0, 0)}, {'corpo+': (0, 0, -.02), 'abdome': (3, 0, 0)}] + [{**pern(k), 'corpo+': (0, 0, .03 * (k % 3))} for k in range(6)]
    P += [{'corpo': (-8, 0, 0), 'corpo+': (0, .12, -.08)}, {'corpo': (-24, 0, 0), 'corpo+': (0, .16, .06), **ergue(44, -16)}, {'corpo': (-28, 0, 0), 'corpo+': (0, .16, .08), **ergue(52, -20)}, {'corpo': (4, 0, 0), 'raiz+': (.25, -.1, .1), **ergue(20, -26)}, {'corpo': (14, 0, 0), 'raiz+': (.4, -.12, 0), 'presas': (-24, 0, 0), **ergue(-4, -26)}, {'raiz+': (.2, 0, 0)}, {'corpo': (-14, 0, 6), 'raiz+': (-.2, 0, -.06), **ergue(24, 8)}]
    return 56, 38, .92, P
def _goblin(pele, esc, roupa, roupa2, capuz=0):
    humanoide(.44, .62, .4, .3, .17)
    B('tronco', (0, 0, .28), (.72, .5, .62), roupa, .28, afina=.88); B('tronco', (0, 0, .0), (.8, .56, .24), roupa2, .25, afina=.9); B('tronco', (0, -.02, .1), (.78, .56, .11), '#4a2f26', .2); B('tronco', (.12, -.3, .1), (.14, .08, .14), '#d9a441', 0)
    E('cabeca', (0, -.02, .36), (.5, .46, .42), pele); B('cabeca', (0, -.5, .3), (.16, .24, .2), esc, .35); B('cabeca', (0, -.3, .1), (.56, .36, .18), pele, .35); B('cabeca', (-.12, -.5, .16), (.08, .06, .12), '~#fff6e0', 0); B('cabeca', (0, -.42, .54), (.66, .12, .1), esc, .3)
    for s, l in ((-1, 'd'), (1, 'e')):
        C('cabeca', (s * .4, .0, .34), .17, .56, pele, (-10, s * 66, 0), 4); B('cabeca', (s * .2, -.46, .42), (.13, .1, .12), '@#ffd45e:1x1', 0)
        B('b' + l, (0, 0, -.12), (.25, .28, .38), roupa if capuz else pele, .3); B('a' + l, (0, 0, -.12), (.22, .25, .3), pele, .3); B('a' + l, (0, 0, -.06), (.27, .3, .12), roupa2, .2); B('p' + l, (0, 0, -.14), (.28, .32, .32), roupa2, .25); B('p' + l, (0, -.08, -.35), (.3, .46, .2), esc, .3)
    if capuz: E('cabeca', (0, .1, .46), (.54, .46, .42), roupa); C('cabeca', (0, .3, .66), .3, .5, roupa, (-58, 0, 0), 7); B('cabeca', (0, -.28, .7), (.8, .2, .14), roupa2, .4); B('tronco', (0, .02, .56), (.86, .62, .2), roupa2, .4)
def goblin():
    _goblin('#7ea84a', '#587d38', '#8a5138', '#63382b'); B('tronco', (0, .36, .36), (.6, .34, .6), '#a08a5a', .35); B('tronco', (.12, .4, .7), (.24, .22, .24), '#8b97a6', .2, (0, 20, 10))
    B('mao', (0, -.2, 0), (.11, .74, .11), '~#8a5a3a', 0)
    for s in (-1, 1): B('mao', (0, -.55, s * .2), (.12, .17, .34), '~#b7c0ca', 0, (s * -16, 0, 0)); C('mao', (0, -.5, s * .34), .08, .24, '~#b7c0ca', (0 if s > 0 else 180, 0, 0), 4)
    m = dict(lam=30, fora=20); return 48, 28, 1.12, respira(**m) + passos(1, inc=8, **m) + corta(**m) + apanha(**m)
def arqueiro():
    _goblin('#9aa84a', '#6d7a35', '#3f6b6b', '#2c4d50', 1); B('tronco', (.16, .38, .4), (.24, .24, .7), '#8a5138', .3, (0, -20, 0))
    for x in (.24, .34, .42): B('tronco', (x, .4, .84), (.06, .06, .2), '~#fff6e0', 0, (0, 20, 0))
    J('corda', 'maoe'); J('flecha', 'mao')
    for k in range(-3, 4): B('maoe', (0, .075 * k * k - .2, k * .21), (.11, .12, .3), '~#c98a4e', 0, (k * -24, 0, 0))
    B('corda', (0, .46, 0), (.04, .05, 1.26), '~#e6dcc8', 0); B('flecha', (0, -.36, 0), (.05, .9, .05), '~#e6dcc8', 0); C('flecha', (0, -.8, 0), .08, .18, '~#b7c0ca', (90, 0, 0), 4)
    m = dict(be=48, ce=20, lame=0, bd=14, cd=30, lam=-60, fora=20); mira = dict(be=84, ce=2, lame=0, lam=0, fora=0, pd=-10, pe=14)
    P = respira(**m) + passos(.9, inc=6, be=40, ce=24, bd=10, lam=-60, fora=20) + [hum(**{**mira, 'bd': 70, 'cd': 40, 'giro': 10}), hum(**{**mira, 'bd': 70, 'cd': 70, 'giro': 14, 'inc': -4}), hum(**{**mira, 'bd': 62, 'cd': 92, 'giro': 16, 'inc': -6}), hum(**{**mira, 'bd': 62, 'cd': 92, 'giro': 16, 'inc': -4}), hum(**{**mira, 'bd': 30, 'cd': 100, 'giro': 18, 'inc': -8, 'be': 92}), hum(**{**mira, 'bd': 30, 'cd': 50, 'giro': 8, 'be': 70})] + apanha(**m)
    for i in range(17): P[i]['flecha*'] = (1, 1, 1) if i in (10, 11, 12, 13) else (.001,) * 3
    return 48, 44, 1.12, P
def esqueleto():
    o, e, k = '#efe6cf', '#c2b392', '#4d2f55'; humanoide(.86, .84, .44, .42, .19)
    B('tronco', (0, .06, .3), (.16, .18, .7), e, .2); B('tronco', (0, .02, .02), (.56, .34, .2), o, .3)
    for i, (z, l) in enumerate(((.36, .52), (.52, .64), (.68, .7))): B('tronco', (0, -.04, z), (l, .44, .1), o, .3); B('tronco', (0, .0, z - .08), (l - .14, .34, .08), k, 0)
    B('tronco', (0, -.02, .8), (.86, .26, .12), o, .3); B('tronco', (.02, -.26, -.14), (.36, .08, .5), '#8a3b3a', .1, (-6, 0, 0), afina=1.3); B('tronco', (0, 0, .08), (.62, .42, .1), '#5b4a33', .2)
    E('cabeca', (0, .02, .46), (.42, .42, .4), o); B('cabeca', (0, -.22, .2), (.46, .34, .2), o, .3); J('queixo', 'cabeca', (0, 0, .1)); B('queixo', (0, -.22, -.04), (.4, .3, .1), e, .3); B('cabeca', (0, -.4, .28), (.1, .06, .1), k, 0)
    for x in (-.12, .02, .14): B('cabeca', (x, -.4, .12), (.05, .05, .08), k, 0)
    for s in (-1, 1): B('cabeca', (s * .18, -.4, .42), (.2, .1, .22), '@#4d2f55:2x2', 0)
    E('cabeca', (0, .08, .62), (.48, .47, .34), '#6d667a'); B('cabeca', (0, -.02, .58), (1.0, .96, .1), '#8b8496', .4); B('cabeca', (0, .06, .96), (.12, .6, .16), '#8a3b3a', .3)
    for s, l in ((-1, 'd'), (1, 'e')):
        E('b' + l, (0, 0, .02), (.24, .24, .19), '#6d667a'); B('b' + l, (0, 0, -.2), (.14, .15, .42), '~' + o, .3); E('a' + l, (0, 0, 0), (.1, .1, .1), e); B('a' + l, (0, 0, -.18), (.13, .14, .34), '~' + o, .3); B('a' + l, (0, 0, -.34), (.2, .2, .16), e, .3)
        B('p' + l, (0, 0, -.2), (.16, .17, .4), '~' + o, .3); E('p' + l, (0, -.02, -.42), (.12, .12, .11), e); B('p' + l, (0, 0, -.6), (.14, .15, .34), '~' + o, .3); B('p' + l, (0, -.08, -.79), (.24, .4, .14), e, .3)
    espada('mao', 1.0, .2, '#a08f8a', '#6d667a'); m = dict(lam=-24, fora=50)
    return 56, 26, 1.0, respira(**m) + passos(.9, **m) + corta(**m) + apanha(**m)
def _golem(P): return [{('raiz+' if False else k): v for k, v in p.items()} for p in P]
def golem_gelo():
    p, e, c = '#a9d8ee', '#6fa3cc', '#e4f7ff'; J('corpo', 'raiz', (0, 0, .92)); J('tronco', 'corpo', (0, 0, .2)); J('cabeca', 'tronco', (0, -.44, 1.3))
    pedra('corpo', (0, 0, .05), (1.1, .8, .5), e); pedra('tronco', (0, 0, .66), (1.6, 1.0, 1.16), p, (0, 3, 0)); pedra('tronco', (0, .28, 1.12), (1.1, .7, .5), e, (0, 6, 10)); B('tronco', (0, -.54, .56), (.38, .12, .38), '*#f4feff', 0, (0, 45, 0))
    for x, y, h, a, b in ((-.5, .3, .8, -18, -26), (0, .4, 1.0, -26, 4), (.46, .34, .74, -20, 28)): C('tronco', (x, y, 1.16), .26, h, c, (a, b, 0), 5)
    pedra('cabeca', (0, 0, .2), (.82, .68, .6), p); C('cabeca', (0, .05, .42), .28, .5, c, (-12, 0, 0), 5)
    for s in (-1, 1): B('cabeca', (s * .2, -.36, .18), (.24, .1, .14), '@#f4feff:2x2', 0); C('cabeca', (s * .3, .02, .4), .16, .34, c, (-8, s * 24, 0), 5)
    for s, l in ((-1, 'd'), (1, 'e')):
        J('p' + l, 'raiz', (s * .42, 0, .84)); J('b' + l, 'tronco', (s * 1.0, -.04, 1.04)); J('a' + l, 'b' + l, (s * .14, 0, -.62)); pedra('p' + l, (0, 0, -.18), (.5, .56, .5), e); pedra('p' + l, (0, -.06, -.58), (.68, .8, .5), p)
        pedra('b' + l, (s * .06, 0, .06), (.7, .74, .62), p, (0, s * 14, 0)); pedra('b' + l, (s * .12, 0, -.42), (.42, .44, .56), e); pedra('a' + l, (0, -.04, -.4), (.76, .8, .86), p)
        for y, h, a in ((-.14, .62, 20), (.18, .5, 40)): C('b' + l, (s * .16, y, .3), .2, h, c, (0, s * a, 0), 5)
        for x in (-.2, .18): C('a' + l, (x, -.12, -.72), .16, .34, c, (180, 0, 0), 5)
    def q(baixa=0, frente=0, lado=0, cab=0, br=(0, 0), ab=6, pe=(0, 0), so=(0, 0), bal=0): return {'corpo+': (bal, 0, -baixa), 'tronco': (frente, lado, 0), 'cabeca': (cab, 0, 0), 'bd': (br[0], ab, 0), 'be': (br[1], -ab, 0), 'pd': (pe[0], 0, 0), 'pe': (pe[1], 0, 0), 'pd+': (0, 0, so[0]), 'pe+': (0, 0, so[1])}
    return 64, 22, 1.08, [q(), q(.04, ab=8), q(.1, ab=10, cab=5), q(.05, ab=8), q(pe=(-28, 24), br=(22, -28), lado=-3), q(pe=(-12, 8), so=(0, .2), br=(8, -10), lado=-6, baixa=-.05, bal=-.08), q(pe=(10, -16), so=(0, .14), br=(-12, 12), lado=-3), q(pe=(24, -28), br=(-28, 22), lado=3), q(pe=(8, -12), so=(.2, 0), br=(-10, 8), lado=6, baixa=-.05, bal=.08), q(pe=(-16, 10), so=(.14, 0), br=(12, -12), lado=3),
        q(.14, 10, br=(-40, -40), cab=6), q(0, -8, br=(-125, -125), ab=0, cab=-6), q(-.05, -14, br=(-164, -164), ab=-4, cab=-10), q(.1, 18, br=(-95, -95), ab=-3), q(.3, 38, br=(-70, -70), ab=-2, cab=-22), q(.24, 32, br=(-62, -62), ab=2, cab=-14), {**q(.05, -14, br=(24, 30), ab=22, cab=-14), 'raiz+': (-.15, 0, 0)}]
def caranguejo():
    r, e, c = '#e0734f', '#a8483f', '#ffb48c'; J('corpo', 'raiz', (0, 0, .5)); J('casco', 'corpo')
    E('casco', (0, .06, .24), (1.06, .74, .52), r); B('casco', (0, .02, .06), (2.0, 1.36, .26), e, .48, seg=3); B('corpo', (0, -.56, .0), (1.0, .3, .26), c, .4)
    for x, y, h in ((-.62, .1, .34), (0, .2, .44), (.62, .1, .34), (-.32, -.22, .28), (.32, -.22, .28)): C('casco', (x, y, .58 - abs(x) * .3), .16, h, c, (-y * 40, x * 40, 0), 5)
    for s, l in ((-1, 'd'), (1, 'e')):
        J('o' + l, 'corpo', (s * .24, -.56, .24)); B('o' + l, (0, 0, .14), (.1, .1, .3), '~' + e, 0); E('o' + l, (0, 0, .34), (.13, .13, .13), '#fff6e0'); B('o' + l, (0, -.12, .34), (.12, .08, .12), '@#2a1b33:1x1', 0)
        J('b' + l, 'corpo', (s * .78, -.42, .1)); B('b' + l, (s * .16, -.12, .04), (.44, .24, .24), e, .3, (0, 0, s * -30)); J('g' + l, 'b' + l, (s * .36, -.3, .1)); E('g' + l, (0, -.12, .12), (.33, .36, .3), r); C('g' + l, (s * .12, -.3, .26), .17, .5, r, (58, 0, s * 16), 5); J('q' + l, 'g' + l); C('q' + l, (s * -.12, -.3, .02), .13, .42, c, (84, 0, s * -10), 5)
        for i, a in enumerate((24, -4, -32)):
            n = f'p{l}{i}'; J(n, 'corpo', (s * .7, .0 + .2 * i, 0)); az = (0 if s > 0 else 180) - s * a; d = Vector((math.cos(g(az)), math.sin(g(az)), 0)); B(n, d * .26 + Vector((0, 0, .06)), (.6, .17, .17), '~' + r, .2, (0, -20, az)); B(n, d * .66 + Vector((0, 0, -.16)), (.66, .13, .13), '~' + e, .2, (0, 62, az))
    def an(k):
        q = {}
        for s in 'de':
            for i in range(3): a = 2 * math.pi * (k / 6 + (.5 if (i + (s == 'e')) % 2 else 0)); q[f'p{s}{i}'] = (0, (1 if s == 'd' else -1) * max(0, math.cos(a)) * 16, math.sin(a) * 18)
        return q
    gar = lambda a, x=0, ab=0: {'bd': (-a, 0, x), 'be': (-a, 0, -x), 'qd': (ab, 0, 0), 'qe': (ab, 0, 0)}
    P = [gar(0), {**gar(3, 0, 8), 'corpo+': (0, 0, -.02)}, {**gar(6, 0, 16), 'corpo+': (0, 0, -.05)}, {**gar(3, 0, 8), 'corpo+': (0, 0, -.02)}] + [{**an(k), **gar(8 + 5 * math.sin(math.pi * k / 3), 0, 10), 'corpo+': (0, 0, .03 * (k % 3)), 'corpo': (0, 4 * math.sin(math.pi * k / 3), 0)} for k in range(6)]
    P += [{**gar(-6, 10, 20), 'corpo+': (0, .1, -.1)}, {**gar(54, 0, 30), 'corpo': (-10, 0, 0)}, {**gar(72, -6, 38), 'corpo': (-16, 0, 0), 'corpo+': (0, .06, .06)}, {**gar(30, -10, 24), 'corpo': (4, 0, 0), 'raiz+': (.1, -.15, 0)}, {**gar(-20, -14, 0), 'corpo': (14, 0, 0), 'raiz+': (.16, -.25, 0)}, {**gar(-8, -4, 8), 'corpo': (6, 0, 0), 'raiz+': (.08, -.1, 0)}, {**gar(34, 20, 30), 'corpo': (-10, 0, 0), 'corpo+': (0, .16, -.06)}]
    return 56, 14, 1.12, P
def _nobre(a, b, det, fogo, capa_):
    """Corpo de armadura pesada dos dois chefes."""
    humanoide(.8, .92, .62, .42, .27)
    B('tronco', (0, -.02, .48), (1.24, .82, .84), a, .24, afina=1.04); B('tronco', (0, 0, .0), (.98, .7, .26), b, .25); B('tronco', (0, -.02, .1), (1.04, .76, .12), det, .2); B('tronco', (0, 0, .88), (.86, .72, .2), b, .3)
    for s, l in ((-1, 'd'), (1, 'e')):
        B('b' + l, (s * .16, 0, .08), (.7, .76, .42), a, .32, (0, s * -10, 0)); B('b' + l, (s * .16, 0, -.12), (.64, .7, .1), det, .2); B('b' + l, (0, 0, -.24), (.38, .4, .38), b, .3); B('a' + l, (0, 0, -.12), (.44, .48, .42), a, .25); B('a' + l, (0, 0, -.36), (.34, .36, .24), b, .3)
        B('tronco', (s * .3, -.04, -.2), (.5, .74, .42), a, .2, (0, s * -10, 0)); B('p' + l, (0, 0, -.2), (.4, .44, .4), b, .25); B('p' + l, (0, -.05, -.54), (.48, .58, .5), a, .25); B('p' + l, (0, -.1, -.74), (.5, .72, .16), b, .3)
    J('capa', 'tronco', (0, .4, .84)); B('capa', (0, .06, -.7), (1.3, .12, 1.4), capa_, .3, (4, 0, 0), afina=.76)
    for i in range(5): C('capa', (-.5 + .25 * i, .1, -1.34), .16, .26 + .12 * (i % 2), capa_, (180, 0, 0), 4)
def _chefe(P):
    for i, p in enumerate(P): p['capa'] = ((4, 6, 8, 6) + (16, 20, 16, 15, 20, 16) + (6, 4, 6, 2, -14, -4) + (14,))[i], 0, 0
    return P
def guardiao():
    a, b, f = '#5d5268', '#443a50', '#ff8a3c'; _nobre(a, b, '#8a5a4a', f, '#6b2f33')
    for x, z, h, r in ((-.2, .6, .5, 20), (.24, .42, .44, -26), (.02, .3, .3, 50)): B('tronco', (x, -.42, z), (.07, .07, h), '*' + f, 0, (0, r, 0))
    B('cabeca', (0, 0, .34), (.72, .74, .7), a, .28); B('cabeca', (0, -.34, .3), (.6, .12, .14), '#1f1626', 0); B('cabeca', (0, -.4, .14), (.1, .08, .34), b, .2); B('cabeca', (0, -.02, .7), (.8, .8, .14), '#d9a441', .2)
    for s in (-1, 1): B('cabeca', (s * .16, -.42, .31), (.18, .06, .12), '@#ffd84a:2x1', 0)
    J('fogo', 'cabeca', (0, 0, .74))
    for i in range(6): t = g(60 * i + 10); C('cabeca', (math.cos(t) * .34, math.sin(t) * .34, .74), .1, .24, '#d9a441', (0, 0, 0), 4)
    for x, y, h, c in ((-.2, -.1, .5, '*#ff8a3c'), (.16, -.12, .62, '*#ff8a3c'), (0, .1, .8, '*#ff8a3c'), (-.04, -.2, .4, '*#ffd84a'), (.1, -.24, .3, '*#ffd84a')): C('fogo', (x, y, 0), .2, h, c, (0, x * 40, 0), 5)
    B('mao', (0, .1, 0), (.14, .9, .14), '#3a2a35', 0); B('mao', (0, -.36, 0), (.2, .16, .72), '#8a5a4a', .2); B('mao', (0, -1.22, 0), (.13, 1.6, .36), '#7a6f86', 0); B('mao', (0, -1.2, 0), (.16, 1.4, .1), '*' + f, 0); B('mao', (0, -2.02, 0), (.13, .26, .26), '#7a6f86', 0, (45, 0, 0))
    m = dict(lam=-20, fora=54, abre=14); P = _chefe(respira(**m) + passos(.7, **m) + corta(1, **m) + apanha(**{**m, 'abre': 26}))
    for i, p in enumerate(P): s = 1 + .14 * math.sin(i * 2.4); p['fogo*'] = (1, 1, s); p['fogo'] = (0, 8 * math.sin(i * 1.7), i * 25)
    return 128, 24, 1.62, P
def soberano():
    a, b, c = '#7da6cc', '#4a6d9c', '#e8fbff'; _nobre(a, b, '#dfeaf2', c, '#2f4470')
    for k in range(9): t = g(-90 + (k - 4) * 34); E('tronco', (math.cos(t) * .5, math.sin(t) * .4, .92), (.22, .2, .17), '#f2f7fb')
    E('cabeca', (0, 0, .36), (.4, .4, .42), '#7f9fc0'); B('cabeca', (0, -.3, .06), (.5, .3, .32), '#f2f7fb', .3, afina=1.2); C('cabeca', (0, -.36, -.02), .2, .5, '#f2f7fb', (172, 0, 0), 5); E('cabeca', (0, .16, .36), (.46, .38, .46), '#f2f7fb'); B('cabeca', (0, -.38, .54), (.6, .1, .08), '#4a6d9c', .3)
    for s in (-1, 1): B('cabeca', (s * .16, -.4, .36), (.14, .08, .14), '@#d8fbff:2x2', 0)
    B('cabeca', (0, 0, .68), (.86, .86, .15), a, .2)
    for i in range(8): t = g(45 * i - 90); C('cabeca', (math.cos(t) * .36, math.sin(t) * .36, .72), .13, .74 if i == 0 else .5 if i % 2 == 0 else .36, c if i % 2 == 0 else '#7fd8f0', (math.sin(t) * -14, math.cos(t) * 14, 0), 4)
    B('mao', (0, -.1, 0), (.13, 2.5, .13), b, 0); C('mao', (0, -1.3, 0), .26, .8, c, (90, 0, 0), 5); B('mao', (0, -1.3, 0), (.3, .2, .3), '#dfeaf2', .2)
    for x in (-1, 1): C('mao', (0, -1.24, x * .1), .15, .56, '#7fd8f0', (90 - x * 44, 0, 0), 4)
    for s, l in ((-1, 'd'), (1, 'e')):
        for y, h, r in ((-.1, .56, 16), (.14, .42, 36)): C('b' + l, (s * .2, y, .24), .17, h, c, (0, s * r, 0), 5)
    m = dict(lam=-10, fora=62, bd=16, cd=30, abre=16); P = _chefe(respira(**m) + [{**q} for q in passos(.7, lam=-10, fora=62, abre=16)] + corta(1, **{**m}) + apanha(**{**m, 'abre': 26})); return 128, 24, 1.62, P
TODAS = dict(urso=urso, rondante=rondante, rato=rato, gosma=gosma, lobo=lobo, lobo_branco=lobo_branco, aranha=aranha, goblin=goblin, arqueiro=arqueiro, esqueleto=esqueleto, golem_gelo=golem_gelo, caranguejo=caranguejo, guardiao=guardiao, soberano=soberano, lobo_alfa=lobo_alfa, espantalho=espantalho)

# ---------- cena ----------
def montar(nome):
    for o in list(D.objects): D.objects.remove(o)
    for m in list(D.materials): D.materials.remove(m)
    pecas.clear(); juntas.clear(); base.clear(); random.seed(7); J('raiz'); lado, giro, esc, P = TODAS[nome](); assert len(P) == 17 and len(pecas) < 126, (nome, len(P), len(pecas)); sola = 24 if lado > 100 else 12   # os chefes baixam a arma além dos pés
    juntas['raiz'].scale = (esc,) * 3
    for k, p in enumerate(P):
        for n, o in juntas.items():
            r = p.get(n, (0, 0, 0)); o.rotation_euler = [g(a) for a in r]
            if n == 'raiz': o.rotation_euler = (0, 0, g(giro + r[2]))
            o.location = base[n] + Vector(p.get(n + '+', (0, 0, 0))); o.keyframe_insert('rotation_euler', frame=k + 1); o.keyframe_insert('location', frame=k + 1)
            if any(n + '*' in q for q in P): o.scale = p.get(n + '*', (1, 1, 1)); o.keyframe_insert('scale', frame=k + 1)
    cena.frame_start, cena.frame_end = 1, len(P)
    cam = D.objects.new('camera', D.cameras.new('camera')); cena.collection.objects.link(cam); cena.camera = cam; cam.data.type = 'ORTHO'; cam.data.ortho_scale = lado / PX
    frente = Vector((0, math.cos(ELEV), -math.sin(ELEV))); cima = Vector((0, math.sin(ELEV), math.cos(ELEV))); cam.location = cima * ((lado / 2 - sola) / PX) - frente * 10; cam.rotation_euler = Euler((math.pi / 2 - ELEV, 0, 0))
    sol = D.objects.new('sol', D.lights.new('sol', 'SUN')); cena.collection.objects.link(sol); sol.data.energy = 3.0; sol.data.angle = .02; sol.rotation_euler = Vector((.5, .6, -1)).to_track_quat('-Z', 'Y').to_euler()
    cena.world = cena.world or D.worlds.new('mundo'); cena.world.use_nodes = True; f = next(n for n in cena.world.node_tree.nodes if n.type == 'BACKGROUND'); f.inputs[0].default_value = (1, 1, 1, 1); f.inputs[1].default_value = .45
    branco = D.materials.new('sombreado'); branco.use_nodes = True; nt = branco.node_tree; nt.nodes.clear(); a, b = nt.nodes.new('ShaderNodeBsdfDiffuse'), nt.nodes.new('ShaderNodeOutputMaterial'); a.inputs[0].default_value = (.8, .8, .8, 1); nt.links.new(a.outputs[0], b.inputs[0])
    cores = list(dict.fromkeys(c for _, c in pecas)); assert len(cores) < 25; ids = []
    for k, (o, cor) in enumerate(pecas):
        m = D.materials.new('id'); m.use_nodes = True; nt = m.node_tree; nt.nodes.clear(); n = {t: nt.nodes.new('ShaderNode' + t) for t in ('CameraData', 'MapRange', 'CombineColor', 'Emission', 'OutputMaterial')}
        n['MapRange'].inputs[1].default_value = 6; n['MapRange'].inputs[2].default_value = 14; n['CombineColor'].inputs[0].default_value = (k + 1) * 2 / 255; n['CombineColor'].inputs[2].default_value = cores.index(cor) * 10 / 255
        nt.links.new(n['CameraData'].outputs['View Z Depth'], n['MapRange'].inputs[0]); nt.links.new(n['MapRange'].outputs[0], n['CombineColor'].inputs[1]); nt.links.new(n['CombineColor'].outputs[0], n['Emission'].inputs[0]); nt.links.new(n['Emission'].outputs[0], n['OutputMaterial'].inputs[0]); ids.append(m); o.data.materials.append(branco)
    r = cena.render; r.engine = 'CYCLES'; r.resolution_x = r.resolution_y = lado * N; r.film_transparent = True; r.dither_intensity = 0; r.image_settings.file_format = 'PNG'; r.image_settings.color_mode = 'RGBA'; r.image_settings.compression = 0; r.threads_mode = 'FIXED'; r.threads = 3
    cy = cena.cycles; cy.device = 'CPU'; cy.use_denoising = False; cy.use_adaptive_sampling = False; cy.filter_width = .01; cena.view_settings.view_transform = 'Raw'
    pasta = f'{SAIDA}/{nome}'; os.makedirs(pasta, exist_ok=True); json.dump(dict(lado=lado, sola=sola, cores=cores, olhos={(k + 1) * 2: c for k, (_, c) in enumerate(pecas) if c[0] == '@'}), open(pasta + '/dados.json', 'w'))
    for letra, am in (('s', 12), ('i', 1)):
        cy.samples = am
        for (o, _), m in zip(pecas, ids): o.data.materials[0] = m if letra == 'i' else branco
        for q in range(len(P)): cena.frame_set(q + 1); r.filepath = f'{pasta}/{letra}{q:02}.png'; bpy.ops.render.render(write_still=True)
    for (o, c), m in zip(pecas, ids):   # o .blend guarda a cor de cada peça, para ser fácil de olhar
        h = c.split(':')[0][-6:]; m.node_tree.nodes.clear(); d = m.node_tree.nodes.new('ShaderNodeBsdfDiffuse'); s = m.node_tree.nodes.new('ShaderNodeOutputMaterial'); d.inputs[0].default_value = (*[(int(h[i:i + 2], 16) / 255) ** 2.2 for i in (0, 2, 4)], 1); m.node_tree.links.new(d.outputs[0], s.inputs[0]); o.data.materials[0] = m
    r.filepath = '//'; bpy.context.preferences.filepaths.save_version = 0; bpy.ops.wm.save_as_mainfile(filepath=f'{pasta}/{nome}.blend', compress=True)
for nome in QUAIS or TODAS: montar(nome)
