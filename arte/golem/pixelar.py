# Converte os renders em pixel art: uma peça e um tom por pixel, sem borrão. Uso: python pixelar.py PASTA ../../web/arte/golem.png
import sys, glob
from collections import Counter
from PIL import Image
PASTA, SAIDA = sys.argv[1:3]; N = 8
hexa = lambda h: tuple(int(h[i:i + 2], 16) for i in (1, 3, 5)) + (255,)
TINTA = hexa('#2a1b33')
RAMPA = {0: ['#4d4760', '#6a6479', '#8f8a9c', '#b5b0bd'], 2: ['#40394f', '#554e66', '#6a6479', '#8f8a9c'], 1: ['#7fe0e8'] * 4}
RAMPA = {k: [hexa(c) for c in v] for k, v in RAMPA.items()}
CORTES = (.30, .50, .74)
def quadro(i, s, k):
    L = i.width // N; I, S = i.load(), s.load(); G = {}; brilho, vago = [], []
    for y in range(L):
        for x in range(L):
            am = [(I[x * N + a, y * N + b], S[x * N + a, y * N + b]) for a in range(N) for b in range(N)]; am = [q for q in am if q[0][3] > 127]
            if len(am) < N * N * .5: continue
            brilho += [(q[0][0], x, y) for q in am if round(q[0][2] / 100) == 1]
            am = [q for q in am if round(q[0][2] / 100) != 1]
            if not am: vago.append((x, y)); continue
            peca = Counter(q[0][0] for q in am).most_common(1)[0][0]
            am = [q for q in am if q[0][0] == peca]
            G[x, y] = [peca, sum(q[0][1] for q in am) / len(am), round(am[0][0][2] / 100), sum(q[1][0] for q in am) / len(am) / 255]
    for x, y in vago: G[x, y] = next((G[v] for v in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)) if v in G), [0, 0, 2, 0])
    for c in [c for c in G if sum((c[0] + a, c[1] + b) in G for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1))) < 2]: del G[c]   # pontas de um pixel
    o = Image.new('RGBA', (L, L))
    for (x, y), (p, z, m, l) in G.items():
        t = sum(l > c for c in CORTES)
        if m != 1:   # onde uma peça passa na frente de outra, a de trás escurece
            for d in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                v = G.get((x + d[0], y + d[1]))
                if v and v[0] != p and v[2] != 1 and z - v[1] > 5: t = 0
        o.putpixel((x, y), RAMPA[m][t])
    for y in range(L):
        for x in range(L):
            if (x, y) not in G and any((x + a, y + b) in G for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1))): o.putpixel((x, y), TINTA)
    # Olhos e núcleo têm forma fixa, no centro do que o 3D mostra: assim não piscam de um quadro para o outro.
    centro = {}
    for peca in {b[0] for b in brilho}:
        l = [(x, y) for q, x, y in brilho if q == peca]
        if len(l) >= 25: centro[peca] = (sum(a for a, _ in l) / len(l), sum(b for _, b in l) / len(l))
    nucleo = centro.pop(NUCLEO, None); alto = round(sum(c[1] for c in centro.values()) / max(1, len(centro)) - .5)
    if nucleo and nucleo[1] - alto > 4:
        for a, b in ((0, -1), (-1, 0), (0, 0), (1, 0), (0, 1)): o.putpixel((round(nucleo[0]) + a, round(nucleo[1]) + b), hexa('#d8fbff') if a == b == 0 else RAMPA[1][0])
    xs = sorted(round(c[0] - .5) for c in centro.values())
    if len(xs) == 2: xs[1] = max(xs[1], xs[0] + 3)
    for x in xs:
        for a in (0, 1):
            for b in (0, 1): o.putpixel((x + a, alto + b), RAMPA[1][0])
    # Lascas do impacto, desenhadas à mão: três momentos.
    for x, y, t in LASCAS.get(k, []):
        for a in range(-1, t + 1):
            for b in range(-1, t + 1):
                if (a in (-1, t)) + (b in (-1, t)) < 2: o.putpixel((x + a, y + b), TINTA if a in (-1, t) or b in (-1, t) else RAMPA[0][2 if b == 0 else 1])
    return o
NUCLEO = 24   # número da peça em golem.py, vezes 6
LASCAS = {14: [(3, 29, 3), (35, 27, 2), (20, 35, 2)], 15: [(1, 23, 3), (36, 21, 2), (31, 35, 3), (12, 36, 2)]}
qs = [quadro(Image.open(f).convert('RGBA'), Image.open(f.replace('\\', '/').replace('/i', '/s')).convert('RGBA'), k) for k, f in enumerate(sorted(glob.glob(PASTA + '/i[0-9]*.png')))]
f = Image.new('RGBA', (qs[0].width * len(qs), qs[0].height))
for k, q in enumerate(qs): f.paste(q, (k * q.width, 0))
f.save(SAIDA); print(len(qs), f.size)
