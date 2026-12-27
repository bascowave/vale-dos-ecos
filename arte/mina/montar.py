# Gera a folha da Lanterneira de Gelo via Codixel (Node v24) e valida todas as invariantes.
# Uso: /home/gabedsam01/.local/bin/uv run --with pillow python3 arte/mina/montar.py
import hashlib
import subprocess
import sys
from pathlib import Path
from PIL import Image

AQUI = Path(__file__).resolve().parent
RAIZ = AQUI.parent.parent
SAIDA = RAIZ / 'web' / 'arte' / 'lanterneira_gelo.png'
GRADE = AQUI / 'lanterneira.png'
PREVIA = AQUI / 'lanterneira-previa.png'
GIF = AQUI / 'lanterneira.gif'

L = 128
N = 24
TINTA = (0x2a, 0x1b, 0x33, 255)
FORBIDDEN_HEX = {
    '#000000': (0x00, 0x00, 0x00),
    '#ffffff': (0xff, 0xff, 0xff),
    '#1c2747': (0x1c, 0x27, 0x47),
    '#7fe0c0': (0x7f, 0xe0, 0xc0),
    '#7fe3c4': (0x7f, 0xe3, 0xc4),
}


def rel_lum(rgb):
    def ch(v):
        v /= 255.0
        return v / 12.92 if v <= 0.03928 else ((v + 0.055) / 1.055) ** 2.4
    return 0.2126 * ch(rgb[0]) + 0.7152 * ch(rgb[1]) + 0.0722 * ch(rgb[2])


def validar(path: Path):
    im = Image.open(path).convert('RGBA')
    assert im.size == (L * N, L), f'Dimensão inesperada: {im.size}'
    px = im.load()

    cores = set()
    partial_alpha = 0
    forbidden_hits = {k: 0 for k in FORBIDDEN_HEX}
    darker_than_outline = set()
    lum_tinta = rel_lum(TINTA[:3])

    for y in range(im.height):
        for x in range(im.width):
            r, g, b, a = px[x, y]
            if 0 < a < 255:
                partial_alpha += 1
            if a == 255:
                rgb = (r, g, b)
                cores.add(rgb)
                for k, v in FORBIDDEN_HEX.items():
                    if rgb == v:
                        forbidden_hits[k] += 1
                if rgb != TINTA[:3] and rel_lum(rgb) < lum_tinta:
                    darker_than_outline.add(f'#{r:02x}{g:02x}{b:02x}')

    edge_clips = []
    outline_bad = []
    hashes = {}
    exact_dups = []
    heights = []
    solas = []
    interior_total = 0
    speckle4 = 0
    speckle8 = 0

    for i in range(N):
        f = im.crop((i * L, 0, (i + 1) * L, L))
        fp = f.load()
        bb = f.getbbox()
        assert bb is not None, f'Quadro {i} vazio!'
        if bb[0] == 0 or bb[1] == 0 or bb[2] == L or bb[3] == L:
            edge_clips.append((i, bb))
        h = bb[3] - bb[1]
        sola = L - bb[3]
        heights.append(h)
        solas.append(sola)

        # Verificar contorno externo 4-vizinhos = 100% TINTA + medir speckle_4/speckle_8
        for y in range(L):
            for x in range(L):
                if fp[x, y][3] == 255:
                    is_ext = (
                        x == 0 or x == L - 1 or y == 0 or y == L - 1
                        or fp[x - 1, y][3] == 0 or fp[x + 1, y][3] == 0
                        or fp[x, y - 1][3] == 0 or fp[x, y + 1][3] == 0
                    )
                    if is_ext:
                        if fp[x, y] != TINTA:
                            outline_bad.append((i, x, y, fp[x, y]))
                    else:
                        c = fp[x, y]
                        interior_total += 1
                        n4 = (fp[x - 1, y], fp[x + 1, y], fp[x, y - 1], fp[x, y + 1])
                        if c not in n4:
                            speckle4 += 1
                            n8 = (
                                fp[x - 1, y - 1], fp[x + 1, y - 1],
                                fp[x - 1, y + 1], fp[x + 1, y + 1],
                            )
                            if c not in n8:
                                speckle8 += 1

        dig = hashlib.sha256(f.tobytes()).hexdigest()
        if dig in hashes:
            exact_dups.append((hashes[dig], i))
        else:
            hashes[dig] = i

    sp4_pct = 100.0 * speckle4 / max(1, interior_total)
    sp8_pct = 100.0 * speckle8 / max(1, interior_total)
    print(f'=== VALIDACAO {path.name} ===')
    print(f'size={im.size} cores={len(cores)} partial_alpha={partial_alpha}')
    print(f'speckle_4={sp4_pct:.2f}% ({speckle4}/{interior_total}) speckle_8={sp8_pct:.2f}% ({speckle8}/{interior_total})')
    print(f'forbidden={forbidden_hits}')
    print(f'darker_than_outline={sorted(darker_than_outline)}')
    print(f'edge_clips={edge_clips} exact_dups={exact_dups} outline_bad={len(outline_bad)}')
    print(f'h_q0={heights[0]} (idle={heights[:4]}) min_h={min(heights)} max_h={max(heights)}')
    print(f'solas_unique={sorted(set(solas))} solas={solas}')

    if (
        partial_alpha > 0
        or any(v > 0 for v in forbidden_hits.values())
        or darker_than_outline
        or edge_clips
        or exact_dups
        or outline_bad
        or any(s != 24 for s in solas)
        or not (82 <= heights[0] <= 88)
        or sp4_pct >= 1.5
        or len(cores) > 28
    ):
        print('FALHA NAS INVARIANTES!', file=sys.stderr)
        if outline_bad:
            print('Exemplos outline_bad:', outline_bad[:10], file=sys.stderr)
        sys.exit(1)
    print('TODAS AS INVARIANTES OK!')


def main():
    cmd = [
        'node', str(AQUI / 'lanterneira.mjs'),
        '--sheet', str(SAIDA),
        '--grid', str(GRADE),
        '--previa', str(PREVIA),
        '--gif', str(GIF),
    ]
    if '--brain' in sys.argv:
        idx = sys.argv.index('--brain')
        if idx + 1 < len(sys.argv):
            cmd.extend(['--brain', sys.argv[idx + 1]])
    subprocess.run(cmd, check=True)
    validar(SAIDA)


if __name__ == '__main__':
    main()
