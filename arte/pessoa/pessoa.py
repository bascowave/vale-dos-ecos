# Personagens: modela, anima e renderiza cada peça como uma camada solta. Quem junta e pinta as camadas é o jogo (web/personagem.js).
# Uso: blender -b --factory-startup -P pessoa.py -- PASTA [parte/total]     Depois: python camadas.py PASTA web/arte/pessoa.bin
# Cada quadro sai em duas imagens: "s" (sombreado) e "i" (peça, profundidade e material).
import bpy, sys, math, os, json, random
from mathutils import Vector, Euler, Matrix
arg = sys.argv[sys.argv.index('--') + 1:]; SAIDA = arg[0]; parte, total = map(int, (arg[1] if len(arg) > 1 else '0/1').split('/'))
PX, LADO, N, SOLA = 8, 48, 8, 12
ELEV = math.radians(20); g = math.radians
D = bpy.data; cena = bpy.context.scene
for o in list(D.objects): D.objects.remove(o)
# METAL e METAL2: cores da armadura. RALO: cabelo rente à pele. LINHO: camisa de baixo. CABO: madeira. FITA: laço do cabelo.
MATERIAIS = 'PELE CABELO ROUPA CALCA BOTA METAL DETALHE LAMINA OLHO RASTRO RALO METAL2 LINHO CABO FITA'.split()
PELE, CABELO, ROUPA, CALCA, BOTA, METAL, DETALHE, LAMINA, OLHO, RASTRO, RALO, METAL2, LINHO, CABO, FITA = range(15)
pecas = []; grupos = {}
def junta(nome, pai, pos=(0, 0, 0)):
    o = D.objects.new(nome, None); cena.collection.objects.link(o); o.parent = pai; o.location = pos; return o
def guarda(o, pai, pos, rot, mat, grupo):
    o.parent = pai; o.location = pos; o.rotation_euler = [g(a) for a in rot]; pecas.append((o, mat, grupo)); grupos.setdefault(grupo, []).append(o); return o
def bloco(grupo, pai, pos, tam, mat, chanfro=.25, rot=(0, 0, 0), afina=1, seg=2):
    """Cubo chanfrado; `afina` estreita o topo (ou alarga, acima de 1)."""
    bpy.ops.mesh.primitive_cube_add(size=1); o = bpy.context.object
    for v in o.data.vertices:
        f = afina if v.co.z > 0 else 1; v.co = Vector((v.co.x * tam[0] * f, v.co.y * tam[1] * f, v.co.z * tam[2]))
    if chanfro: m = o.modifiers.new('c', 'BEVEL'); m.width = min(tam) * chanfro; m.segments = seg
    return guarda(o, pai, pos, rot, mat, grupo)
def bola(grupo, pai, pos, r, mat, escala=(1, 1, 1)):
    bpy.ops.mesh.primitive_ico_sphere_add(subdivisions=2, radius=r); o = bpy.context.object; bpy.ops.object.shade_smooth()
    for v in o.data.vertices: v.co = Vector(a * b for a, b in zip(v.co, escala))
    return guarda(o, pai, pos, (0, 0, 0), mat, grupo)
def ponta(grupo, pai, pos, r, alt, mat, rot=(0, 0, 0), lados=5):
    """Cone apoiado em `pos`: mechas espetadas e cristais."""
    bpy.ops.mesh.primitive_cone_add(vertices=lados, radius1=r, radius2=0, depth=alt); o = bpy.context.object
    for v in o.data.vertices: v.co.z += alt / 2
    return guarda(o, pai, pos, rot, mat, grupo)

raiz = junta('raiz', None); corpo = junta('corpo', raiz, (0, 0, .78)); tronco = junta('tronco', corpo)
busto = junta('busto', tronco)   # só o que veste o tronco: estreita no corpo de mulher
cabeca = junta('cabeca', tronco, (0, -.02, .76)); cabeca.scale = (.95, .95, .92)
bracos, antes, pernas = {}, {}, {}
for s in (-1, 1):
    bracos[s] = junta(f'braco{s}', tronco, (s * .5, 0, .62)); antes[s] = junta(f'ante{s}', bracos[s], (s * .04, 0, -.34)); pernas[s] = junta(f'perna{s}', corpo, (s * .22, 0, -.02))
mao = junta('empunhadura', antes[-1], (0, 0, -.26))   # a mão direita, que com o corpo de lado fica na frente

# ---------- corpo ----------
bloco('base', busto, (0, 0, .34), (.74, .46, .72), PELE, .25, afina=.92)
bloco('base', busto, (0, 0, -.02), (.78, .5, .26), CALCA, .25)
bloco('base', cabeca, (0, 0, .5), (1.12, 1.0, .98), PELE, .3, seg=3)
for s in (-1, 1):
    bloco('base', cabeca, (s * .57, .04, .4), (.14, .22, .26), PELE, .3); bloco('base', cabeca, (s * .25, -.5, .4), (.17, .1, .26), OLHO, 0)
    bloco('base', bracos[s], (s * .03, 0, -.16), (.25, .28, .42), PELE, .3); bloco('base', antes[s], (0, 0, -.2), (.26, .29, .36), PELE, .3)
    bloco('base', pernas[s], (0, 0, -.24), (.36, .42, .54), CALCA, .22); bloco('base', pernas[s], (0, -.05, -.62), (.4, .54, .3), BOTA, .28); bloco('base', pernas[s], (0, 0, -.45), (.41, .46, .1), BOTA, .2)

# ---------- cabelos ---------- (testa em y = -0,5; olhos entre z = 0,27 e 0,53)
def cab(n, *l):
    for pos, tam, *r in l: bloco(f'cabelo{n}', cabeca, pos, tam, CABELO, .32, r[0] if r else (0, 0, 0), seg=3)
def calota(n, alto=.5, mat=CABELO, folga=0):
    bloco(f'cabelo{n}', cabeca, (0, .08, .9), (1.2 + folga, 1.08 + folga, alto), mat, .5, seg=4); bloco(f'cabelo{n}', cabeca, (0, .3, .6), (1.2 + folga, .6 + folga, .76), mat, .35, seg=3)
cost = lambda n: cab(n, ((-.56, -.12, .52), (.14, .3, .34)), ((.56, -.12, .52), (.14, .3, .34)))  # costeletas
calota(1); cost(1); cab(1, ((-.36, -.46, .82), (.46, .28, .32), (0, 24, 0)), ((.02, -.5, .86), (.5, .28, .34), (0, 18, 0)), ((.38, -.46, .86), (.42, .28, .28), (0, -22, 0)), ((-.1, .0, 1.14), (.6, .5, .22), (0, 10, 24)), ((.24, .22, 1.12), (.5, .5, .24), (0, -14, -16)))
calota(2, .36, RALO, -.04)
calota(3); cost(3)
for x, y, a, b, h in ((-.42, -.1, 0, -44, .56), (-.2, -.36, 34, -18, .6), (.16, -.4, 40, 12, .56), (.42, -.12, 6, 42, .56), (-.18, .12, -8, -16, .74), (.2, .1, -10, 18, .72), (0, .42, -46, 0, .7), (-.45, .36, -30, -52, .6), (.45, .36, -30, 52, .6)): ponta('cabelo3', cabeca, (x, y, .94), .3, h, CABELO, (a, b, 0))
calota(4, .56); cost(4); cab(4, ((.2, -.44, .94), (.9, .4, .38), (0, 14, 0)), ((-.36, -.47, .74), (.5, .26, .46), (0, 34, 0)), ((-.58, -.2, .52), (.2, .5, .56), (0, 6, 0)), ((.1, -.1, 1.18), (.8, .7, .2), (0, 8, 0)))
calota(5, .54, folga=.06); cab(5, ((0, -.48, .8), (1.08, .22, .3)), ((-.6, .02, .38), (.26, .86, .84), (0, 5, 0)), ((.6, .02, .38), (.26, .86, .84), (0, -5, 0)), ((0, .42, .4), (1.24, .46, .9)), ((-.62, -.08, .08), (.32, .8, .24), (0, 10, 0)), ((.62, -.08, .08), (.32, .8, .24), (0, -10, 0)))
calota(6, .54, folga=.04); cab(6, ((-.3, -.47, .84), (.6, .26, .28), (0, 26, 0)), ((.34, -.47, .84), (.52, .26, .28), (0, -26, 0)), ((-.6, .0, .34), (.24, .6, .96), (0, 3, 0)), ((.6, .0, .34), (.24, .6, .96), (0, -3, 0)), ((0, .46, .1), (1.24, .4, 1.5)), ((-.52, .26, -.32), (.36, .36, .66), (0, 6, 0)), ((.52, .26, -.32), (.36, .36, .66), (0, -6, 0)))
calota(7); cost(7); cab(7, ((-.28, -.45, .88), (.6, .24, .24), (0, 20, 0)), ((.3, -.45, .88), (.56, .24, .24), (0, -20, 0)), ((-.62, .5, .98), (.42, .42, .4), (0, -30, 0)), ((-.86, .56, .62), (.38, .38, .6), (0, 10, 0)), ((-.84, .56, .18), (.3, .32, .56), (0, -8, 0)), ((-.78, .56, -.12), (.18, .2, .3), (0, -14, 0)))
bloco('cabelo7', cabeca, (-.44, .46, 1.0), (.18, .36, .36), FITA, .2, (0, -30, 0))
calota(8); cost(8); cab(8, ((-.28, -.45, .88), (.6, .24, .24), (0, 20, 0)), ((.3, -.45, .88), (.56, .24, .24), (0, -20, 0))); bola('cabelo8', cabeca, (-.08, .14, 1.42), .36, CABELO, (1.1, 1.1, .9)); bola('cabelo8', cabeca, (.12, .02, 1.5), .22, CABELO); bloco('cabelo8', cabeca, (-.05, .14, 1.17), (.5, .5, .12), FITA, .3)
bola('cabelo9', cabeca, (0, .26, .92), .92, CABELO, (1.02, .84, .86)); rnd = random.Random(4)
for k in range(30):
    a, b = k * 2.39996, 1 - k / 30 * 1.25; r = math.sqrt(max(0, 1 - b * b)); p = Vector((math.cos(a) * r * .92, .26 + math.sin(a) * r * .74, .92 + b * .76))
    if not (p.y < -.2 and p.z < .8): bola('cabelo9', cabeca, p, rnd.uniform(.2, .27), CABELO)
calota(10); cab(10, ((-.3, -.46, .86), (.62, .24, .28), (0, 22, 0)), ((.3, -.46, .86), (.62, .24, .28), (0, -22, 0)))
for s in (-1, 1):
    for k in range(4): bola('cabelo10', cabeca, (s * (.6 + .03 * k), -.22 - .05 * k, .36 - .24 * k), .2 - .012 * k, CABELO, (1, 1, .85))
    bloco('cabelo10', cabeca, (s * .7, -.4, -.52), (.24, .24, .12), FITA, .3); ponta('cabelo10', cabeca, (s * .7, -.4, -.56), .13, .2, CABELO, (180, 0, 0))
calota(11, .34, RALO, -.05)
for y, z, h, a in ((-.44, .94, .66, 26), (-.2, 1.06, .92, 12), (.08, 1.08, 1.0, 0), (.34, 1.0, .9, -16), (.56, .8, .6, -40), (.64, .5, .46, -64)): bloco('cabelo11', cabeca, (0, y, z + .14), (.36, .36, h), CABELO, .3, (a, 0, 0), afina=.6)
calota(12, .5); rnd = random.Random(9)
for k in range(34):
    a, b = k * 2.39996, 1 - k / 34 * 1.75; r = math.sqrt(max(0, 1 - b * b)); p = Vector((math.cos(a) * r * .68, .14 + math.sin(a) * r * .62, .74 + b * .52))
    if not (p.y < -.12 and p.z < .74 and abs(p.x) < .56): bola('cabelo12', cabeca, p, rnd.uniform(.19, .25), CABELO)
for s in (-1, 1):
    for z in (.42, .14): bola('cabelo12', cabeca, (s * .64, -.06, z), .2, CABELO)

# ---------- barbas ----------
bloco('barba1', cabeca, (0, -.06, .13), (1.15, .92, .28), RALO, .4, seg=3)
def bigode(n):
    for s in (-1, 1): bloco(n, cabeca, (s * .15, -.52, .19), (.34, .14, .13), CABELO, .3, (0, s * 14, 0))
bigode('barba2')
for s in (-1, 1): bloco('barba2', cabeca, (s * .33, -.5, .12), (.12, .14, .2), CABELO, .3)
bigode('barba3'); bloco('barba3', cabeca, (0, -.48, .0), (.34, .2, .3), CABELO, .3, afina=1.2)
bigode('barba4'); bloco('barba4', cabeca, (0, -.36, .04), (.84, .4, .34), CABELO, .3); bloco('barba4', cabeca, (0, -.42, -.14), (.52, .32, .28), CABELO, .3, afina=1.3)
for s in (-1, 1): bloco('barba4', cabeca, (s * .52, -.22, .22), (.18, .5, .36), CABELO, .3)

# ---------- roupas ----------
def mangas(gr, mat, tam=(.34, .38, .44), z=-.15, longa=0):
    for s in (-1, 1):
        bloco(gr, bracos[s], (s * .03, 0, z), tam, mat, .3)
        if longa: bloco(gr, antes[s], (0, 0, -.08), (.31, .35, .28), mat, .25)
def cinto(gr, z=.06, tam=(.9, .62, .13), mat=BOTA): bloco(gr, busto, (0, 0, z), tam, mat, .2); bloco(gr, busto, (0, -.32, z), (.17, .07, .17), DETALHE, 0)
bloco('traje0', busto, (0, 0, .38), (.86, .56, .74), ROUPA, .25, afina=.9); bloco('traje0', busto, (0, 0, -.1), (.98, .66, .26), ROUPA, .25, afina=.88); cinto('traje0'); mangas('traje0', ROUPA)
bloco('traje0', busto, (0, -.02, -.24), (1.0, .69, .07), DETALHE, .2); bloco('traje0', busto, (0, -.22, .7), (.42, .2, .12), DETALHE, .2); bloco('traje0', busto, (0, -.28, .56), (.1, .06, .26), DETALHE, 0)
bloco('traje1', busto, (0, 0, .36), (.82, .54, .74), LINHO, .25, afina=.9); mangas('traje1', LINHO, longa=1); cinto('traje1', .04)
for s in (-1, 1): bloco('traje1', busto, (s * .29, -.02, .38), (.32, .64, .7), ROUPA, .2, afina=.96); bloco('traje1', busto, (s * .1, -.3, .7), (.2, .1, .14), LINHO, .2, (0, s * 24, 0))
bloco('traje1', busto, (0, .2, .38), (.88, .24, .7), ROUPA, .2); bloco('traje1', busto, (-.14, -.34, .42), (.07, .05, .07), DETALHE, 0); bloco('traje1', busto, (-.14, -.34, .24), (.07, .05, .07), DETALHE, 0)
bloco('traje2', busto, (0, 0, .4), (.8, .54, .7), ROUPA, .25, afina=.96); bloco('traje2', corpo, (0, 0, -.24), (1.2, 1.02, .66), ROUPA, .2, afina=.62, seg=3); bloco('traje2', corpo, (0, 0, -.54), (1.24, 1.06, .1), DETALHE, .3)
bloco('traje2', busto, (0, 0, .1), (.84, .58, .16), DETALHE, .25); bloco('traje2', busto, (0, -.23, .68), (.5, .18, .14), LINHO, .3); bloco('traje2', corpo, (0, -.4, -.2), (.34, .3, .56), LINHO, .2, (-14, 0, 0), afina=.7); mangas('traje2', ROUPA, (.42, .46, .32), -.06)

# ---------- armaduras ----------
def capa(gr, mat, larg=.98, comp=1.0): bloco(gr, tronco, (0, .38, .68 - comp / 2), (larg, .14, comp), mat, .3, (-10, 0, 0), afina=.8)
A = 'gibao_couro'  # couro batido, alça cruzada e abas; a manga ainda mostra a cor da roupa
mangas(A, ROUPA); bloco(A, busto, (0, -.01, .4), (.94, .64, .7), METAL, .22, afina=.92); cinto(A, .05, (.98, .7, .13)); bloco(A, busto, (.02, -.34, .44), (.13, .06, .72), BOTA, 0, (0, 34, 0))
for x in (-.34, 0, .34): bloco(A, busto, (x, -.03, -.14), (.3, .74, .3), METAL if x else METAL2, .2)
for s in (-1, 1): bloco(A, bracos[s], (s * .07, 0, .02), (.42, .5, .2), METAL2, .3, (0, s * 16, 0)); bloco(A, antes[s], (0, 0, -.07), (.33, .36, .24), METAL2, .25); bloco(A, antes[s], (0, 0, -.07), (.35, .38, .06), DETALHE, 0)
A = 'manto_seda'  # manto comprido, faixa na cintura, mangas largas e gola alta
bloco(A, busto, (0, 0, .4), (.88, .6, .74), METAL, .25, afina=.9); bloco(A, corpo, (0, 0, -.26), (1.12, .98, .7), METAL, .2, afina=.68, seg=3); bloco(A, corpo, (0, 0, -.58), (1.17, 1.03, .1), METAL2, .3)
bloco(A, busto, (0, 0, .09), (.92, .66, .2), METAL2, .25); bloco(A, busto, (.2, -.36, -.12), (.17, .08, .44), METAL2, .2, (-8, 0, 0)); bloco(A, busto, (0, .02, .76), (.7, .6, .2), METAL2, .3)
for s in (-1, 1): bloco(A, busto, (s * .11, -.3, .52), (.11, .08, .56), DETALHE, 0, (0, s * 20, 0)); bloco(A, bracos[s], (s * .04, 0, -.14), (.42, .48, .42), METAL, .3); bloco(A, antes[s], (0, .02, -.08), (.48, .54, .3), METAL, .25, afina=.72); bloco(A, antes[s], (0, .02, -.22), (.5, .56, .08), DETALHE, .2)
def placas(A, saia=METAL):
    bloco(A, busto, (0, -.02, .42), (.98, .68, .66), METAL, .24, afina=.94); cinto(A, .06, (.96, .7, .12))
    for s in (-1, 1): bloco(A, antes[s], (0, 0, -.1), (.36, .39, .3), METAL, .25); bloco(A, pernas[s], (0, -.05, -.44), (.44, .5, .42), METAL, .25); bloco(A, busto, (s * .27, -.05, -.13), (.46, .72, .3), saia, .2, (0, s * -8, 0))
A = 'cota_ferro'  # malha por baixo, peitoral, ombreiras redondas
placas(A, METAL2); mangas(A, METAL2, (.36, .4, .42)); bloco(A, busto, (0, -.36, .44), (.07, .06, .5), METAL2, 0); bloco(A, busto, (0, -.02, .77), (.62, .52, .12), METAL2, .2)
for s in (-1, 1): bola(A, bracos[s], (s * .1, 0, .0), .31, METAL, (.95, 1.02, .72)); bloco(A, bracos[s], (s * .14, 0, -.15), (.5, .54, .08), DETALHE, .2, (0, s * 12, 0)); bloco(A, pernas[s], (0, -.3, -.24), (.26, .1, .2), DETALHE, .2)
A = 'cota_lua'  # prata: ombreiras em duas camadas, lua no peito e capa curta
placas(A); mangas(A, METAL2, (.34, .38, .42)); capa(A, METAL2, .96, .92); bloco(A, busto, (0, -.02, .78), (.66, .56, .14), DETALHE, .25)
for k in range(5): a = g(-60 + 30 * k); bloco(A, busto, (.05 - math.cos(a) * .17, -.37, .45 + math.sin(a) * .19), (.1, .06, .13), DETALHE, 0, (0, math.degrees(a), 0))
for s in (-1, 1): bloco(A, bracos[s], (s * .16, 0, .1), (.54, .56, .2), METAL, .35, (0, s * -14, 0), afina=.8); bloco(A, bracos[s], (s * .16, 0, -.06), (.46, .54, .2), METAL2, .3, (0, s * 6, 0)); bloco(A, bracos[s], (s * .38, 0, .14), (.1, .58, .14), DETALHE, .2, (0, s * -14, 0))
A = 'cota_estelar'  # placas escuras com cristais acesos e capa longa
placas(A, METAL2); mangas(A, METAL2, (.36, .4, .42)); capa(A, METAL2, 1.08, 1.22); bloco(A, busto, (0, -.38, .5), (.25, .1, .25), DETALHE, 0, (0, 45, 0)); bloco(A, busto, (0, -.02, .78), (.68, .58, .14), METAL2, .25)
for s in (-1, 1):
    bloco(A, bracos[s], (s * .13, 0, .03), (.52, .58, .32), METAL, .3, (0, s * -6, 0)); bloco(A, bracos[s], (s * .14, 0, -.13), (.48, .54, .08), DETALHE, .2)
    for y, h, r in ((-.08, .44, 26), (.12, .34, 44)): ponta(A, bracos[s], (s * .2, y, .12), .13, h, DETALHE, (0, s * r, 0), 4)
    bloco(A, pernas[s], (0, -.31, -.3), (.18, .08, .2), DETALHE, 0, (0, 45, 0))

# ---------- armas e ferramentas ---------- (a lâmina aponta para -y da empunhadura)
def espada(nome, comp, larg, guarda_, *extra):
    bloco(nome, mao, (0, 0, 0), (.13, .36, .13), CABO, 0); bloco(nome, mao, (0, .2, 0), (.15, .1, .15), DETALHE, 0); bloco(nome, mao, (0, -.2, 0), (.16, .12, guarda_), DETALHE, .2)
    bloco(nome, mao, (0, -.25 - comp / 2, 0), (.1, comp, larg), LAMINA, 0); bloco(nome, mao, (0, -.25 - comp, 0), (.1, larg * .72, larg * .72), LAMINA, 0, (45, 0, 0))
    for pos, tam, rot in extra: bloco(nome, mao, pos, tam, LAMINA, 0, rot)
espada('espada_treino', .86, .2, .3); espada('espada_cobre', .92, .27, .4); espada('espada_ferro', 1.06, .22, .52)
espada('espada_lua', .9, .22, .4, ((0, -1.24, .07), (.09, .34, .2), (-22, 0, 0)), ((0, -1.44, .2), (.08, .24, .12), (-42, 0, 0)))
espada('espada_estelar', 1.16, .3, .6, ((0, -.62, .17), (.09, .22, .18), (38, 0, 0)), ((0, -.92, -.17), (.09, .22, .18), (-38, 0, 0)))
for n, z in (('machado', .5), ('picareta', .5), ('martelo', .3)): bloco(n, mao, (0, -z + .16, 0), (.12, z * 2, .12), CABO, 0)
bloco('machado', mao, (0, -.72, -.2), (.13, .3, .3), METAL, 0); bloco('machado', mao, (0, -.72, -.38), (.1, .52, .16), LAMINA, 0); bloco('machado', mao, (0, -.72, .12), (.14, .2, .14), METAL, 0)
for s in (-1, 1): bloco('picareta', mao, (0, -.76, s * .22), (.13, .19, .4), LAMINA, 0, (s * -14, 0, 0)); bloco('picareta', mao, (0, -.66, s * .48), (.1, .13, .24), LAMINA, 0, (s * -30, 0, 0))
bloco('picareta', mao, (0, -.78, 0), (.17, .22, .2), METAL, 0)
bloco('martelo', mao, (0, -.46, 0), (.24, .26, .5), LAMINA, .15)
bloco('vara', mao, (0, -.5, 0), (.1, 1.4, .1), CABO, 0); bloco('vara', mao, (0, -1.55, .03), (.07, .8, .07), CABO, 0, (-4, 0, 0)); bloco('vara', mao, (0, -.2, -.1), (.12, .18, .18), DETALHE, 0)
bloco('foice', mao, (0, -.1, 0), (.13, .5, .13), CABO, 0); bloco('foice', mao, (0, -.34, 0), (.16, .1, .16), DETALHE, 0)
for k in range(7): a = g(-70 + 32 * k); bloco('foice', mao, (0, -.72 + math.cos(a + g(90)) * -.36, .1 + math.sin(a + g(90)) * .36 - .1), (.09, .24, .17 - .012 * k), LAMINA, 0, (-math.degrees(a), 0, 0))
fio = junta('fio', mao, (0, -1.95, .06))
def arco(nome, de, ate, dentro=.95, fora=2.05, passos=14):
    """Rastro do golpe: meia-lua no plano em que o braço gira, fina no começo e larga perto da lâmina."""
    vs, fs = [], []
    for k in range(passos + 1):
        f = k / passos; a = g(de + (ate - de) * f); r0 = fora - (fora - dentro) * (f ** .7) * .8
        for r in (r0, fora): vs.append((0, -math.sin(a) * r, -math.cos(a) * r))
        if k: fs.append((2 * k - 2, 2 * k - 1, 2 * k + 1, 2 * k))
    m = D.meshes.new(nome); m.from_pydata(vs, [], fs); o = D.objects.new(nome, m); cena.collection.objects.link(o); guarda(o, tronco, (-.6, 0, .62), (0, 0, 0), RASTRO, nome)
arco('rastro1', 175, 62); arco('rastro2', 88, 42, 1.5)

# ---------- poses ----------
# Ângulos em graus. bd/be: braço direito (arma) e esquerdo para a frente; cd/ce: cotovelo; lam: para onde a lâmina aponta (0 à frente, 90 para cima); fora: quanto ela abre para o lado.
BASE = dict(giro=24, alto=0, dx=0, inc=0, torce=0, cab=0, bd=12, be=6, abre=9, cd=30, ce=14, lam=-30, fora=62, pd=0, pe=0, sd=0, se=0)
P = [
    ('parado', dict()), ('parado', dict(alto=-.02, abre=11)), ('parado', dict(alto=-.06, abre=13, cab=3)), ('parado', dict(alto=-.02, abre=11)),
    ('andar', dict(pd=34, pe=-34, bd=-24, be=34, torce=-7)), ('andar', dict(pd=12, pe=-14, sd=.03, se=.14, bd=-6, be=14, alto=.07)), ('andar', dict(pd=-16, pe=14, se=.05, bd=18, be=-10, alto=.03, torce=4)),
    ('andar', dict(pd=-34, pe=34, bd=40, be=-26, torce=7)), ('andar', dict(pd=-14, pe=12, sd=.14, se=.03, bd=22, be=-6, alto=.07)), ('andar', dict(pd=14, pe=-16, sd=.05, bd=-4, be=16, alto=.03, torce=-4)),
    ('golpe', dict(giro=44, alto=-.05, inc=-6, torce=-22, bd=95, cd=60, lam=128, fora=0, be=30, pd=-14, pe=14)),
    ('golpe', dict(giro=56, alto=.02, inc=-12, torce=-14, bd=165, cd=26, lam=158, fora=0, be=40, pd=-20, pe=20, dx=-.08)),
    ('golpe', dict(giro=62, alto=-.08, inc=16, torce=14, bd=72, cd=8, lam=12, fora=0, be=-30, pd=30, pe=-28, dx=.2, cab=-8, rastro=1)),
    ('golpe', dict(giro=60, alto=-.12, inc=20, torce=22, bd=30, cd=4, lam=-38, fora=0, be=-36, pd=32, pe=-30, dx=.24, cab=-10, rastro=2)),
    ('golpe', dict(giro=42, alto=-.05, inc=8, torce=8, bd=20, cd=20, lam=-40, fora=25, be=-10, pd=14, pe=-14, dx=.1)),
    ('dano', dict(giro=34, alto=-.04, inc=-20, torce=10, bd=-34, cd=40, be=-40, ce=30, abre=34, cab=-14, pd=22, pe=-8, dx=-.2)),
    ('dano', dict(giro=30, alto=-.1, inc=12, torce=4, bd=20, cd=50, be=34, ce=60, abre=14, cab=14, pd=12, pe=-14, dx=-.12)),
    ('bater', dict(giro=50, inc=-4, torce=-10, bd=110, cd=40, lam=110, fora=0, be=96, ce=50, pd=-12, pe=16)), ('bater', dict(giro=54, alto=.03, inc=-10, torce=-14, bd=150, cd=30, lam=140, fora=0, be=130, ce=40, pd=-16, pe=20)),
    ('bater', dict(giro=56, alto=-.1, inc=20, torce=12, bd=62, cd=10, lam=-6, fora=0, be=60, ce=20, pd=24, pe=-22, dx=.12, cab=-8)), ('bater', dict(giro=54, alto=-.07, inc=14, torce=8, bd=58, cd=16, lam=8, fora=0, be=56, ce=24, pd=20, pe=-18, dx=.08, cab=-6)),
    ('pescar', dict(giro=46, bd=54, cd=26, lam=34, fora=0, be=50, ce=36, pd=-8, pe=10)), ('pescar', dict(giro=46, alto=-.03, bd=57, cd=27, lam=38, fora=0, be=53, ce=37, pd=-8, pe=10)),
    ('oficio', dict(giro=44, inc=8, bd=112, cd=40, lam=96, fora=0, be=50, ce=30, cab=4)), ('oficio', dict(giro=44, alto=-.05, inc=16, bd=62, cd=16, lam=-8, fora=0, be=46, ce=30, cab=6)),
    ('coleta', dict(giro=44, alto=-.3, inc=34, bd=52, cd=16, be=44, ce=20, pd=44, pe=-34, dx=.06, cab=10, lam=4, fora=0)), ('coleta', dict(giro=44, alto=-.26, inc=26, bd=66, cd=40, be=40, ce=30, pd=44, pe=-34, dx=.06, cab=6, lam=26, fora=0)),
    ('queda', dict(giro=40, deita=1, abre=30, bd=20, be=-16, pd=12, pe=-14, cab=-6)),
]
nomes = [n for n, _ in P]; de = lambda *q: [k for k, n in enumerate(nomes) if n in q]
def posar(q, p):
    p = {**BASE, **p}; G = p['giro']; deita = p.get('deita')
    raiz.rotation_euler = (Matrix.Rotation(g(-84 if deita else 0), 3, 'Y') @ Matrix.Rotation(g(G), 3, 'Z')).to_euler(); raiz.location = (1.3 if deita else p['dx'], 0, .42 if deita else 0)
    corpo.location = (0, 0, .78 + p['alto']); tronco.rotation_euler = (g(p['inc']), 0, g(p['torce'])); cabeca.rotation_euler = (g(p['cab'] - p['inc'] * .6), 0, g(-p['torce'] - (G - 24) * .55))
    for s, b, c in ((-1, 'bd', 'cd'), (1, 'be', 'ce')):   # a rotação X negativa leva para a frente
        bracos[s].rotation_euler = (g(-p[b]), g(-s * p['abre']), 0); antes[s].rotation_euler = (g(-p[c]), 0, 0)
    mao.rotation_euler = (Matrix.Rotation(g(p['bd'] + p['cd']), 3, 'X') @ Matrix.Rotation(g(-p['fora']), 3, 'Z') @ Matrix.Rotation(g(-p['lam']), 3, 'X')).to_euler()   # desfaz o braço: a guarda não balança com o passo
    for s, a, z in ((-1, 'pd', 'sd'), (1, 'pe', 'se')): pernas[s].rotation_euler = (g(-p[a]), 0, 0); pernas[s].location = (s * .22, 0, -.02 - p['alto'] + p[z])
    for o in (raiz, corpo, tronco, cabeca, mao, *bracos.values(), *antes.values(), *pernas.values()): o.keyframe_insert('location', frame=q); o.keyframe_insert('rotation_euler', frame=q)
for k, (_, p) in enumerate(P): posar(k + 1, p)
cena.frame_start, cena.frame_end = 1, len(P)

# ---------- câmera, luz, materiais ----------
cam = D.objects.new('camera', D.cameras.new('camera')); cena.collection.objects.link(cam); cena.camera = cam
cam.data.type = 'ORTHO'; cam.data.ortho_scale = LADO / PX
frente = Vector((0, math.cos(ELEV), -math.sin(ELEV))); cima = Vector((0, math.sin(ELEV), math.cos(ELEV)))
cam.location = cima * ((LADO / 2 - SOLA) / PX) - frente * 10; cam.rotation_euler = Euler((math.pi / 2 - ELEV, 0, 0))
sol = D.objects.new('sol', D.lights.new('sol', 'SUN')); cena.collection.objects.link(sol); sol.data.energy = 3.0; sol.data.angle = .02
sol.rotation_euler = Vector((.5, .6, -1)).to_track_quat('-Z', 'Y').to_euler()
cena.world = cena.world or D.worlds.new('mundo'); cena.world.use_nodes = True
f = next(n for n in cena.world.node_tree.nodes if n.type == 'BACKGROUND'); f.inputs[0].default_value = (1, 1, 1, 1); f.inputs[1].default_value = .45
branco = D.materials.new('sombreado'); branco.use_nodes = True; nt = branco.node_tree; nt.nodes.clear()
a, b = nt.nodes.new('ShaderNodeBsdfDiffuse'), nt.nodes.new('ShaderNodeOutputMaterial'); a.inputs[0].default_value = (.8, .8, .8, 1); nt.links.new(a.outputs[0], b.inputs[0])
ids = []; conta = {}
for o, mat, gr in pecas:   # o número da peça recomeça em cada grupo: só precisa ser único dentro da camada
    k = conta[gr] = conta.get(gr, 0) + 1; assert k < 84, gr
    m = D.materials.new('id'); m.use_nodes = True; nt = m.node_tree; nt.nodes.clear()
    n = {t: nt.nodes.new('ShaderNode' + t) for t in ('CameraData', 'MapRange', 'CombineColor', 'Emission', 'OutputMaterial')}
    n['MapRange'].inputs[1].default_value = 7; n['MapRange'].inputs[2].default_value = 13
    n['CombineColor'].inputs[0].default_value = k * 3 / 255; n['CombineColor'].inputs[2].default_value = mat * 16 / 255
    nt.links.new(n['CameraData'].outputs['View Z Depth'], n['MapRange'].inputs[0]); nt.links.new(n['MapRange'].outputs[0], n['CombineColor'].inputs[1])
    nt.links.new(n['CombineColor'].outputs[0], n['Emission'].inputs[0]); nt.links.new(n['Emission'].outputs[0], n['OutputMaterial'].inputs[0]); ids.append(m); o.data.materials.append(branco)
r = cena.render; r.engine = 'CYCLES'; r.resolution_x = r.resolution_y = LADO * N; r.film_transparent = True; r.dither_intensity = 0
r.image_settings.file_format = 'PNG'; r.image_settings.color_mode = 'RGBA'; r.image_settings.compression = 0; r.threads_mode = 'FIXED'; r.threads = 3   # sem use_persistent_data: de vez em quando ele deixa uma peça sem material
cy = cena.cycles; cy.device = 'CPU'; cy.use_denoising = False; cy.use_adaptive_sampling = False; cy.filter_width = .01; cena.view_settings.view_transform = 'Raw'

# ---------- camadas ----------
todos = list(range(len(P))); luta = de('parado', 'andar', 'golpe', 'dano'); CAMADAS = []
for c, larg in (('h', 1), ('m', .87)):
    for gr in ('base', 'traje0', 'traje1', 'traje2', 'gibao_couro', 'manto_seda', 'cota_ferro', 'cota_lua', 'cota_estelar'): CAMADAS.append((f'{gr}-{c}', gr, larg, todos))
for gr in [f'cabelo{n}' for n in range(1, 13)] + [f'barba{n}' for n in range(1, 5)]: CAMADAS.append((gr, gr, 1, todos))
for gr in grupos:
    if gr.startswith('espada'): CAMADAS.append((gr, gr, 1, luta))
CAMADAS += [('machado', 'machado', 1, de('bater')), ('picareta', 'picareta', 1, de('bater')), ('vara', 'vara', 1, de('pescar')), ('martelo', 'martelo', 1, de('oficio')), ('foice', 'foice', 1, de('coleta')), ('rastro1', 'rastro1', 1, [12]), ('rastro2', 'rastro2', 1, [13])]
if parte == 0:
    fim = {}
    for q in de('pescar'):   # onde a linha sai da vara, em pixels do quadro
        cena.frame_set(q + 1); bpy.context.view_layer.update(); v = cam.matrix_world.inverted() @ fio.matrix_world.translation; fim[q] = [round(LADO / 2 + v.x * PX), round(LADO / 2 - v.y * PX)]
    olhos = [3 * (k + 1) for k, (o, m, gr) in enumerate([p for p in pecas if p[2] == 'base']) if m == OLHO]
    json.dump(dict(quadros=nomes, lado=LADO, sola=SOLA, materiais=MATERIAIS, olhos=olhos, vara=fim, camadas=[c[0] for c in CAMADAS]), open(f'{SAIDA}/dados.json', 'w'))
so = os.environ.get('SO')
for o, *_ in pecas: o.hide_render = True
for nome, gr, larg, qs in CAMADAS[parte::total]:
    if so and nome not in so.split(','): continue
    os.makedirs(f'{SAIDA}/{nome}', exist_ok=True); busto.scale = (larg, .5 + larg / 2, 1); meus = [(o, m) for (o, _, x), m in zip(pecas, ids) if x == gr]
    for o, _ in meus: o.hide_render = False
    for letra, am in (('s', 12), ('i', 1)):
        cy.samples = am
        for o, m in meus: o.data.materials[0] = m if letra == 'i' else branco
        for q in qs: cena.frame_set(q + 1); r.filepath = f'{SAIDA}/{nome}/{letra}{q:02}.png'; bpy.ops.render.render(write_still=True)
    for o, _ in meus: o.hide_render = True; o.data.materials[0] = branco
if parte == 0:   # o arquivo para abrir no Blender mostra um personagem completo
    busto.scale = (1, 1, 1)
    for o, _, gr in pecas: o.hide_viewport = o.hide_render = gr not in ('base', 'cabelo4', 'cota_ferro', 'espada_ferro')
    bpy.ops.wm.save_as_mainfile(filepath=f'{SAIDA}/pessoa.blend')
