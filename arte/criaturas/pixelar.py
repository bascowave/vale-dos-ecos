# Pinta os renders em pixel art e monta uma folha por criatura.  Uso: python pixelar.py PASTA SAIDA [nome,nome...]
# Imprime a entrada de cada folha para FOLHAS, em web/animacao.js.
import sys, json
from collections import Counter
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path
import numpy as np
from PIL import Image
N = 8; TINTA = (0x2a, 0x1b, 0x33); CORTES = np.array([.27, .50, .80]); VIZ = ((1, 0), (-1, 0), (0, 1), (0, -1))
hx = lambda h: tuple(int(h[i:i + 2], 16) for i in (1, 3, 5))
mis = lambda a, b, f: tuple(round(x * (1 - f) + y * f) for x, y in zip(a, b))
def rampa(c): return [mis(c, TINTA, .55), mis(c, (0x4a, 0x25, 0x4a), .3), c, mis(c, (255, 246, 220), .32)]
def quadro(pasta, q, d):
    L = d['lado']; i, s = (np.asarray(Image.open(pasta / f'{l}{q:02}.png').convert('RGBA')).reshape(L, N, L, N, 4).swapaxes(1, 2).reshape(L, L, N * N, 4).astype(int) for l in 'is')
    peca, prof, mat, cheio = i[..., 0], i[..., 1], np.rint(i[..., 2] / 10).astype(int), i[..., 3] > 127; assert peca[cheio].all(), f'peça sem número: {pasta} {q}'; cores = d['cores']; G = {}; olho = {}
    for y, x in np.argwhere(cheio.any(2)):
        c = cheio[y, x]; ms = mat[y, x]
        for k in np.unique(peca[y, x][c]):
            if str(k) in d['olhos']: olho.setdefault(str(k), []).append(((c & (peca[y, x] == k)).sum(), x, y))
        fino = np.mean([cores[m][0] == '~' for m in ms[c]]) > .5
        if c.sum() < N * N * (.34 if fino else .5): continue
        u = c & np.array([cores[m][0] != '@' for m in ms]); vago = not u.any(); u = c if vago else u; k = np.bincount(peca[y, x][u]).argmax(); u = u & (peca[y, x] == k)
        G[x, y] = [k, prof[y, x][u].mean(), None if vago else cores[ms[u][0]], (s[y, x][u][:, 0].mean() / 255 > CORTES).sum()]
    for c, v in G.items():
        if v[2] is None: v[2] = next((G[c[0] + a, c[1] + b][2] for a, b in VIZ if G.get((c[0] + a, c[1] + b), [0, 0, None])[2]), '#2a1b33')
    for c in [c for c in G if G[c][2][0] not in '~*' and sum((c[0] + a, c[1] + b) in G for a, b in VIZ) < 2]: del G[c]
    o = Image.new('RGBA', (L, L))
    for (x, y), (p, z, cor, t) in G.items():
        if cor[0] == '*': o.putpixel((x, y), hx(cor[1:]) + (255,)); continue
        for a, b in VIZ:
            v = G.get((x + a, y + b))
            if v and v[0] != p and v[2][0] != '*' and z - v[1] > 4.5: t = min(t, 1 if cor[0] == '~' else 0)
        o.putpixel((x, y), rampa(hx(cor.lstrip('~')))[t] + (255,))
    for y in range(L):
        for x in range(L):
            if (x, y) not in G and any((x + a, y + b) in G for a, b in VIZ): o.putpixel((x, y), TINTA + (255,))
    cs = []
    for k, l in olho.items():
        t = sum(n for n, *_ in l)
        if t >= 14: cor, tam = d['olhos'][k][1:].split(':'); cs.append((sum(n * x for n, x, _ in l) / t, sum(n * y for n, _, y in l) / t, hx(cor), *map(int, tam.split('x'))))
    if cs:
        cs.sort(); y0 = round(sum(c[1] for c in cs) / len(cs) - (cs[0][4] - 1) / 2); xs = [round(c[0] - (c[3] - 1) / 2) for c in cs]
        if len(xs) == 2: xs[1] = max(xs[1], xs[0] + cs[0][3] + 1)
        for x, c in zip(xs, cs):
            for a in range(c[3]):
                for b in range(c[4]):
                    if (x + a, y0 + b) in G: o.putpixel((x + a, y0 + b), c[2] + (255,))
    return o
def folha(nome):
    pasta = Path(sys.argv[1]) / nome; d = json.load(open(pasta / 'dados.json')); L = d['lado']; f = Image.new('RGBA', (L * 17, L)); corta = []
    for q in range(17):
        im = quadro(pasta, q, d); x0, y0, x1, y1 = im.getbbox(); f.paste(im, (q * L, 0))
        if x0 == 0 or y0 == 0 or x1 == L or y1 == L: corta.append(q)
        if q == 0: caixa = (x0, y0, x1, y1)
    f.quantize(255, dither=0).save(Path(sys.argv[2]) / f'{nome}.png', optimize=True) if len(f.getcolors(9999)) < 255 else f.save(Path(sys.argv[2]) / f'{nome}.png', optimize=True)
    return f"  {nome}: {{ lado: {L}, sola: {d['sola']}, acima: {max(0, L - d['sola'] - caixa[1] - 16)}, sombra: {round((caixa[2] - caixa[0]) * .4)} }},", f'{nome}: passa da borda em {corta}' if corta else ''
if __name__ == '__main__':
    nomes = sys.argv[3].split(',') if len(sys.argv) > 3 else sorted(p.parent.name for p in Path(sys.argv[1]).glob('*/dados.json'))
    with ProcessPoolExecutor(6) as ex: r = list(ex.map(folha, nomes))
    print('\n'.join(a for a, _ in r)); print('\n'.join(b for _, b in r if b))
