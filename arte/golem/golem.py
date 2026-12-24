# Golem de pedra: modela, anima e renderiza. Uso: blender -b --factory-startup -P golem.py -- PASTA
# Cada quadro sai em duas imagens: "s" (sombreado) e "i" (peça, profundidade e material), que pixelar.py converte na folha do jogo.
# A ordem dos quadros em P é a mesma que web/animacao.js espera.
import bpy, sys, math, random
from mathutils import Matrix, Vector, Euler
SAIDA = sys.argv[sys.argv.index('--') + 1]
PX, LADO, N = 8, 40, 8            # pixels por unidade, lado do quadro, amostras por pixel
ELEV, GIRO = math.radians(22), math.radians(20)
random.seed(7)
C = bpy.context; D = bpy.data
for o in list(D.objects): D.objects.remove(o)
cena = C.scene

# ---------- peças ----------
raiz = D.objects.new('raiz', None); cena.collection.objects.link(raiz); raiz.rotation_euler = (0, 0, GIRO)
def junta(nome, pai, pos):
    o = D.objects.new(nome, None); cena.collection.objects.link(o); o.parent = pai; o.location = pos; return o
pecas = []
def pedra(nome, pai, pos, tam, mat=0, rot=(0, 0, 0), chanfro=0.13, torto=0.09):
    """Bloco de pedra lascado: cubo chanfrado com os cantos fora do lugar."""
    bpy.ops.mesh.primitive_cube_add(size=1); o = C.object; o.name = nome
    for v in o.data.vertices: v.co = Vector([c * t * (1 + random.uniform(-torto, torto)) for c, t in zip(v.co, tam)])
    if chanfro:
        m = o.modifiers.new('chanfro', 'BEVEL'); m.width = min(tam) * chanfro; m.segments = 1
    o.parent = pai; o.location = pos; o.rotation_euler = rot
    pecas.append((o, mat)); return o
PEDRA, LUZ, ESCURA = 0, 1, 2
quadril = junta('quadril', raiz, (0, 0, .82))
pedra('bacia', quadril, (0, 0, .05), (1.15, .8, .56), ESCURA)
tronco = junta('tronco', quadril, (0, 0, .2))
pedra('peito', tronco, (0, -.02, .68), (1.6, 1.0, 1.1), PEDRA, (0, .05, 0))
pedra('corcova', tronco, (.1, .3, 1.12), (1.05, .7, .5), PEDRA, (0, .12, .2))
pedra('nucleo', tronco, (0, -.56, .55), (.36, .12, .36), LUZ, (0, math.pi / 4, 0), 0, 0)
cabeca = junta('cabeca', tronco, (0, -.5, 1.2))
pedra('cranio', cabeca, (0, 0, .2), (.92, .7, .62))
for s in (-1, 1): pedra(f'olho{s}', cabeca, (s * .22, -.37, .14), (.25, .1, .16), LUZ, (0, 0, 0), 0, 0)
pernas, bracos, punhos = {}, {}, {}
for s in (-1, 1):
    pernas[s] = junta(f'perna{s}', raiz, (s * .42, 0, .75))
    pedra(f'pe{s}', pernas[s], (0, -.05, -.4), (.62, .74, .72), PEDRA, (0, 0, s * .1))
    bracos[s] = junta(f'braco{s}', tronco, (s * 1.0, -.05, .98))
    pedra(f'ombro{s}', bracos[s], (s * .08, 0, .05), (.74, .78, .7), PEDRA, (0, s * .22, 0))
    pedra(f'umero{s}', bracos[s], (s * .14, 0, -.42), (.46, .48, .56), ESCURA)
    punhos[s] = junta(f'punho{s}', bracos[s], (s * .16, 0, -.62))
    pedra(f'mao{s}', punhos[s], (0, -.04, -.42), (.8, .84, .88), PEDRA, (0, s * -.08, .1))
# ---------- poses: (quadro, dados) ----------
g = math.radians
def pose(q, *, baixa=0, frente=0, lado=0, cab=0, br=(0, 0), abre=(6, 6), dobra=(0, 0), pe=(0, 0), sobe=(0, 0), balanco=0):
    quadril.location = (balanco, 0, .82 - baixa); tronco.rotation_euler = (g(frente), g(lado), 0); cabeca.rotation_euler = (g(cab), 0, 0)
    for i, s in enumerate((-1, 1)):
        bracos[s].rotation_euler = (g(br[i]), g(-s * abre[i]), 0); punhos[s].rotation_euler = (g(dobra[i]), 0, 0)
        pernas[s].rotation_euler = (g(pe[i]), 0, 0); pernas[s].location = (s * .42, 0, .75 + sobe[i])
        for o in (bracos[s], punhos[s]): o.keyframe_insert('rotation_euler', frame=q)
        for c in ('rotation_euler', 'location'): pernas[s].keyframe_insert(c, frame=q)
    quadril.keyframe_insert('location', frame=q); tronco.keyframe_insert('rotation_euler', frame=q); cabeca.keyframe_insert('rotation_euler', frame=q)
# Rotação X negativa leva o braço para a frente (o golem olha para -Y).
P = [
    # parado: respira
    dict(), dict(baixa=.05, abre=(8, 8)), dict(baixa=.12, abre=(11, 11), cab=5), dict(baixa=.06, abre=(8, 8)),
    # andando: passo pesado, braço oposto à perna
    dict(pe=(-30, 26), br=(24, -30), lado=-3), dict(pe=(-12, 8), sobe=(0, .2), br=(8, -10), lado=-6, baixa=-.05, balanco=-.08), dict(pe=(10, -16), sobe=(0, .14), br=(-12, 12), lado=-3),
    dict(pe=(26, -30), br=(-30, 24), lado=3), dict(pe=(8, -12), sobe=(.2, 0), br=(-10, 8), lado=6, baixa=-.05, balanco=.08), dict(pe=(-16, 10), sobe=(.14, 0), br=(12, -12), lado=3),
    # batendo: recolhe, ergue, segura, desce, impacto, volta
    dict(baixa=.14, frente=10, br=(-40, -40), cab=6), dict(frente=-8, br=(-125, -125), abre=(0, 0), cab=-6), dict(baixa=-.05, frente=-14, br=(-168, -168), abre=(-6, -6), cab=-10),
    dict(baixa=.1, frente=18, br=(-95, -95), abre=(-4, -4)), dict(baixa=.3, frente=40, br=(-72, -72), abre=(-2, -2), cab=-22), dict(baixa=.26, frente=34, br=(-64, -64), abre=(2, 2), cab=-14),
]
for i, p in enumerate(P): pose(i + 1, **p)
cena.frame_start, cena.frame_end = 1, len(P)

# ---------- câmera, luz e materiais ----------
cam = D.objects.new('camera', D.cameras.new('camera')); cena.collection.objects.link(cam); cena.camera = cam
cam.data.type = 'ORTHO'; cam.data.ortho_scale = LADO / PX
frente = Vector((0, math.cos(ELEV), -math.sin(ELEV))); cima = Vector((0, math.sin(ELEV), math.cos(ELEV)))
alvo = cima * ((LADO / 2 - 9) / PX)     # a sola fica 9 pixels acima da borda de baixo
cam.location = alvo - frente * 10; cam.rotation_euler = Euler((math.pi / 2 - ELEV, 0, 0))
sol = D.objects.new('sol', D.lights.new('sol', 'SUN')); cena.collection.objects.link(sol); sol.data.energy = 3.2; sol.data.angle = .02
sol.rotation_euler = Vector((.55, .55, -1)).to_track_quat('-Z', 'Y').to_euler()   # luz de cima, pela esquerda
cena.world = cena.world or D.worlds.new('mundo'); cena.world.use_nodes = True
fundo = next(n for n in cena.world.node_tree.nodes if n.type == 'BACKGROUND'); fundo.inputs[0].default_value = (1, 1, 1, 1); fundo.inputs[1].default_value = .42
branco = D.materials.new('sombreado'); branco.use_nodes = True; nt = branco.node_tree; nt.nodes.clear()
a, b = nt.nodes.new('ShaderNodeBsdfDiffuse'), nt.nodes.new('ShaderNodeOutputMaterial'); a.inputs[0].default_value = (.8, .8, .8, 1); nt.links.new(a.outputs[0], b.inputs[0])
ids = []
for k, (o, mat) in enumerate(pecas):
    m = D.materials.new(f'id_{o.name}'); m.use_nodes = True; nt = m.node_tree; nt.nodes.clear()
    n = {t: nt.nodes.new(t) for t in ('ShaderNodeCameraData', 'ShaderNodeMapRange', 'ShaderNodeCombineColor', 'ShaderNodeEmission', 'ShaderNodeOutputMaterial')}
    mr = n['ShaderNodeMapRange']; mr.inputs[1].default_value = 7; mr.inputs[2].default_value = 13
    cc = n['ShaderNodeCombineColor']; cc.inputs[0].default_value = (k + 1) * 6 / 255; cc.inputs[2].default_value = mat * 100 / 255
    nt.links.new(n['ShaderNodeCameraData'].outputs['View Z Depth'], mr.inputs[0]); nt.links.new(mr.outputs[0], cc.inputs[1])
    nt.links.new(cc.outputs[0], n['ShaderNodeEmission'].inputs[0]); nt.links.new(n['ShaderNodeEmission'].outputs[0], n['ShaderNodeOutputMaterial'].inputs[0])
    ids.append(m); o.data.materials.append(branco)

r = cena.render; r.engine = 'CYCLES'; r.resolution_x = r.resolution_y = LADO * N; r.resolution_percentage = 100; r.film_transparent = True
r.image_settings.file_format = 'PNG'; r.image_settings.color_mode = 'RGBA'; r.threads_mode = 'FIXED'; r.threads = 6; r.dither_intensity = 0
cy = cena.cycles; cy.device = 'CPU'; cy.use_denoising = False; cy.use_adaptive_sampling = False; cena.view_settings.view_transform = 'Raw'
def passo(letra, amostras):
    cy.samples = amostras; cy.filter_width = .01
    for q in range(1, len(P) + 1):
        cena.frame_set(q); r.filepath = f'{SAIDA}/{letra}{q:02}.png'; bpy.ops.render.render(write_still=True)
passo('s', 16)
for (o, _), m in zip(pecas, ids): o.data.materials[0] = m
passo('i', 1)
for o, _ in pecas: o.data.materials[0] = branco
bpy.ops.wm.save_as_mainfile(filepath=f'{SAIDA}/golem.blend')
