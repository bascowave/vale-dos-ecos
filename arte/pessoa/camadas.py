# Reduz os renders a pixels e junta tudo em um arquivo só, que web/personagem.js lê.  Uso: python camadas.py PASTA SAIDA.bin
# Formato (gzip): 4 bytes com o tamanho do JSON, o JSON e os quadros. Cada quadro recortado tem dois planos de l×a bytes: material × 4 + tom + 1 (0 = vazio) e profundidade.
import sys, json, gzip, struct, re
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path
import numpy as np
from PIL import Image
Image.MAX_IMAGE_PIXELS = 4_096 * 4_096
N = 8
RE_QUADRO = re.compile(r'i(\d+)')
CORTES, CORTES_PELE = np.array([.27, .50, .80]), np.array([.12, .40, .84])
SUBCAMADA_Z = {'costas': 40, 'frente': -40}
pasta = d = L = M = F = None
def configurar(pasta_dir):
    global pasta, d, L, M, F
    pasta = Path(pasta_dir)
    with open(pasta / 'dados.json', encoding='utf-8') as f: d = json.load(f)
    L = d['lado']; M = {n: k for k, n in enumerate(d['materiais'])}; F = len(M)
    return pasta, d, L, M
def spec_quadro_grande(spec, base_lado):
    if spec is None: return base_lado, None
    if isinstance(spec, dict):
        lq = int(spec['lado'])
        ox = int(spec['ox']) if spec.get('ox') is not None else (lq - base_lado) // 2
        oy = int(spec['oy']) if spec.get('oy') is not None else lq - base_lado
    elif isinstance(spec, (list, tuple)):
        lq = int(spec[0])
        ox = int(spec[1]) if len(spec) > 1 else (lq - base_lado) // 2
        oy = int(spec[2]) if len(spec) > 2 else lq - base_lado
    else:
        lq = int(spec); ox = (lq - base_lado) // 2; oy = lq - base_lado
    if lq <= base_lado: return base_lado, None
    return lq, (ox, oy)
def montar_caixa(caixa, offset, desloc=None):
    return [*caixa, offset, desloc[0], desloc[1]] if desloc is not None else [*caixa, offset]
def quadro(nome, q, pasta_dir=None, dados=None):
    _pasta = Path(pasta_dir).resolve() if pasta_dir is not None else pasta.resolve()
    alvo_cam = (_pasta / nome).resolve()
    if not alvo_cam.is_relative_to(_pasta):
        raise ValueError(f'Caminho de camada fora da pasta base: {nome!r}')
    _d = dados if dados is not None else d
    _L = _d['lado']
    _M = {n: k for k, n in enumerate(_d['materiais'])} if dados is not None else M
    LQ, desloc = spec_quadro_grande((_d.get('quadros_grandes') or {}).get(nome), _L)
    imgs = []
    for l in 'is':
        with Image.open(alvo_cam / f'{l}{q:02}.png') as im:
            esperado = (LQ * N, LQ * N)
            if im.size != esperado:
                raise ValueError(f'Tamanho inesperado em {nome}/{l}{q:02}.png: {im.size} != {esperado}')
            imgs.append(np.asarray(im.convert('RGBA')).reshape(LQ, N, LQ, N, 4).swapaxes(1, 2).reshape(LQ, LQ, N * N, 4).astype(int))
    i, s = imgs
    peca, prof, mat, cheio = i[..., 0], i[..., 1], np.rint(i[..., 2] / 16).astype(int), i[..., 3] > 127
    if not peca[cheio].all():
        raise ValueError(f'peça sem número em {nome} {q}: renderize de novo')
    luz = s[..., 0] / 255
    P, Z, T = np.zeros((LQ, LQ), int), np.zeros((LQ, LQ)), np.zeros((LQ, LQ), int); V = np.zeros((LQ, LQ), int); olho = {}
    for y, x in np.argwhere(cheio.any(2)):
        c = cheio[y, x]; m = mat[y, x]
        for k in _d['olhos'] if nome[:4] == 'base' else ():
            n = (c & (peca[y, x] == k)).sum()
            if n: olho.setdefault(k, []).append((n, x, y))
        fino = np.isin(m[c], (_M['LAMINA'], _M['CABO'])).mean() > .5
        if c.sum() < N * N * (.34 if fino else .5): continue
        u = c & (m != _M['OLHO']); u = u if u.any() else c; k = np.bincount(peca[y, x][u]).argmax(); u &= peca[y, x] == k; mm = m[u][0]
        P[y, x] = k; Z[y, x] = prof[y, x][u].mean(); V[y, x] = 1 + 4 * (_M['PELE'] if mm == _M['OLHO'] else mm); T[y, x] = (luz[y, x][u].mean() > (CORTES_PELE if mm in (_M['PELE'], _M['OLHO']) else CORTES)).sum()
        if mm == _M['OLHO']: T[y, x] = 2
    T0 = T.copy()   # borda: quem está atrás de outra peça escurece
    for y, x in np.argwhere(V > 0):
        for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            yy, xx = y + a, x + b
            if 0 <= yy < LQ and 0 <= xx < LQ and V[yy, xx] and P[yy, xx] != P[y, x] and Z[y, x] - Z[yy, xx] > 5: T[y, x] = min(T[y, x], 1 if (V[y, x] - 1) // 4 in (_M['PELE'], _M['LAMINA']) else 0)
    V = np.where(V > 0, V + T, 0); olhos = []
    for l in olho.values():
        t = sum(n for n, *_ in l)
        if t >= 22: olhos.append((sum(n * x for n, x, _ in l) / t, sum(n * y for n, _, y in l) / t, sum(n * Z[y, x] for n, x, y in l) / t))
    if olhos:
        y = round(sum(o[1] for o in olhos) / len(olhos) - .5); z = round(min(o[2] for o in olhos)); xs = sorted(round(o[0]) for o in olhos)
        if len(xs) == 2 and xs[1] - xs[0] < 3: xs[1] = xs[0] + 3
        if desloc is not None:
            y -= desloc[1]
            xs = [x - desloc[0] for x in xs]
        olhos = [y, z, *xs]
    dz = SUBCAMADA_Z.get((_d.get('subcamadas') or {}).get(nome), 0)
    if dz: Z = np.where(V > 0, np.clip(Z + dz, 0, 255), 0)
    ys, xs = np.nonzero(V)
    if not len(ys): return q, None, b'', olhos
    y0, y1, x0, x1 = ys.min(), ys.max() + 1, xs.min(), xs.max() + 1; r = (slice(y0, y1), slice(x0, x1))
    return q, [int(v) for v in (x0, y0, x1 - x0, y1 - y0)], V[r].astype('u1').tobytes() + np.rint(Z[r]).astype('u1').tobytes(), olhos
def camada(nome):
    alvo = (pasta / nome).resolve()
    if not alvo.is_relative_to(pasta.resolve()):
        raise ValueError(f'Caminho de camada fora da pasta base: {nome!r}')
    qs = []
    for a in sorted(alvo.glob('i*.png')):
        m = RE_QUADRO.fullmatch(a.stem)
        if m: qs.append(quadro(nome, int(m.group(1))))
    return nome, qs
if __name__ == '__main__':
    configurar(sys.argv[1])
    pasta_res = pasta.resolve()
    dados = bytearray(); saida = dict(quadros=d['quadros'], lado=L, sola=d['sola'], materiais=d['materiais'], vara=d['vara'], olhos={}, camadas={})
    subcamadas = d.get('subcamadas') or {}
    if subcamadas: saida['subcamadas'] = subcamadas
    quadros_grandes = d.get('quadros_grandes') or {}
    nomes_cam = []
    for c in d['camadas']:
        p = (pasta / c).resolve()
        if not p.is_relative_to(pasta_res):
            raise ValueError(f'Caminho de camada fora da pasta base: {c!r}')
        if p.is_dir(): nomes_cam.append(c)
    with ProcessPoolExecutor(6, initializer=configurar, initargs=(str(pasta),)) as ex:
        for nome, qs in ex.map(camada, nomes_cam):
            c = saida['camadas'][nome] = {}
            _, desloc = spec_quadro_grande(quadros_grandes.get(nome), L)
            for q, caixa, b, olhos in qs:
                if caixa: c[q] = montar_caixa(caixa, len(dados), desloc); dados.extend(b)
                if olhos: saida['olhos'].setdefault(nome, {})[q] = olhos
    j = json.dumps(saida, separators=(',', ':')).encode(); Path(sys.argv[2]).write_bytes(gzip.compress(struct.pack('<I', len(j)) + j + bytes(dados), 9, mtime=0))
    print(len(saida['camadas']), 'camadas', len(dados) // 1024, 'KB ->', Path(sys.argv[2]).stat().st_size // 1024, 'KB')
