# Reduz os renders a pixels e junta tudo em um arquivo só, que web/personagem.js lê.  Uso: python camadas.py PASTA SAIDA.bin
# Formato (gzip): 4 bytes com o tamanho do JSON, o JSON e os quadros. Cada quadro recortado tem dois planos de l×a bytes: material × 4 + tom + 1 (0 = vazio) e profundidade.
import sys, json, gzip, struct
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path
import numpy as np
from PIL import Image
N = 8; pasta = Path(sys.argv[1]); d = json.load(open(pasta / 'dados.json')); L = d['lado']; M = {n: k for k, n in enumerate(d['materiais'])}; F = len(M)
CORTES, CORTES_PELE = np.array([.27, .50, .80]), np.array([.12, .40, .84])
def quadro(nome, q):
    i, s = (np.asarray(Image.open(pasta / nome / f'{l}{q:02}.png').convert('RGBA')).reshape(L, N, L, N, 4).swapaxes(1, 2).reshape(L, L, N * N, 4).astype(int) for l in 'is')
    peca, prof, mat, cheio = i[..., 0], i[..., 1], np.rint(i[..., 2] / 16).astype(int), i[..., 3] > 127; assert peca[cheio].all(), f'peça sem número em {nome} {q}: renderize de novo'; luz = s[..., 0] / 255
    P, Z, T = np.zeros((L, L), int), np.zeros((L, L)), np.zeros((L, L), int); V = np.zeros((L, L), int); olho = {}
    for y, x in np.argwhere(cheio.any(2)):
        c = cheio[y, x]; m = mat[y, x]
        for k in d['olhos'] if nome[:4] == 'base' else ():
            n = (c & (peca[y, x] == k)).sum()
            if n: olho.setdefault(k, []).append((n, x, y))
        fino = np.isin(m[c], (M['LAMINA'], M['CABO'])).mean() > .5
        if c.sum() < N * N * (.34 if fino else .5): continue
        u = c & (m != M['OLHO']); u = u if u.any() else c; k = np.bincount(peca[y, x][u]).argmax(); u &= peca[y, x] == k; mm = m[u][0]
        P[y, x] = k; Z[y, x] = prof[y, x][u].mean(); V[y, x] = 1 + 4 * (M['PELE'] if mm == M['OLHO'] else mm); T[y, x] = (luz[y, x][u].mean() > (CORTES_PELE if mm in (M['PELE'], M['OLHO']) else CORTES)).sum()
        if mm == M['OLHO']: T[y, x] = 2
    T0 = T.copy()   # borda: quem está atrás de outra peça escurece
    for y, x in np.argwhere(V > 0):
        for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            yy, xx = y + a, x + b
            if 0 <= yy < L and 0 <= xx < L and V[yy, xx] and P[yy, xx] != P[y, x] and Z[y, x] - Z[yy, xx] > 5: T[y, x] = min(T[y, x], 1 if (V[y, x] - 1) // 4 in (M['PELE'], M['LAMINA']) else 0)
    V = np.where(V > 0, V + T, 0); olhos = []
    for l in olho.values():
        t = sum(n for n, *_ in l)
        if t >= 22: olhos.append((sum(n * x for n, x, _ in l) / t, sum(n * y for n, _, y in l) / t, sum(n * Z[y, x] for n, x, y in l) / t))
    if olhos:
        y = round(sum(o[1] for o in olhos) / len(olhos) - .5); z = round(min(o[2] for o in olhos)); xs = sorted(round(o[0]) for o in olhos)
        if len(xs) == 2 and xs[1] - xs[0] < 3: xs[1] = xs[0] + 3
        olhos = [y, z, *xs]
    ys, xs = np.nonzero(V)
    if not len(ys): return q, None, b'', olhos
    y0, y1, x0, x1 = ys.min(), ys.max() + 1, xs.min(), xs.max() + 1; r = (slice(y0, y1), slice(x0, x1))
    return q, [int(v) for v in (x0, y0, x1 - x0, y1 - y0)], V[r].astype('u1').tobytes() + np.rint(Z[r]).astype('u1').tobytes(), olhos
def camada(nome): return nome, [quadro(nome, int(a.stem[1:])) for a in sorted((pasta / nome).glob('i*.png'))]
if __name__ == '__main__':
    dados = b''; saida = dict(quadros=d['quadros'], lado=L, sola=d['sola'], materiais=d['materiais'], vara=d['vara'], olhos={}, camadas={})
    with ProcessPoolExecutor(6) as ex:
        for nome, qs in ex.map(camada, [c for c in d['camadas'] if (pasta / c).is_dir()]):
            c = saida['camadas'][nome] = {}
            for q, caixa, b, olhos in qs:
                if caixa: c[q] = [*caixa, len(dados)]; dados += b
                if olhos: saida['olhos'].setdefault(nome, {})[q] = olhos
    j = json.dumps(saida, separators=(',', ':')).encode(); Path(sys.argv[2]).write_bytes(gzip.compress(struct.pack('<I', len(j)) + j + dados, 9, mtime=0))
    print(len(saida['camadas']), 'camadas', len(dados) // 1024, 'KB ->', Path(sys.argv[2]).stat().st_size // 1024, 'KB')
