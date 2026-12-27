"""Grava uma folha de arte em .mjs como PNG e JSON e copia o PNG para web/arte.

Rode da raiz do projeto, com Node ou Bun no PATH e Pillow instalado:
    python arte/folha.py arte/cenario/ruinas.mjs
"""
import json, shutil, subprocess, sys
from pathlib import Path
from PIL import Image

CODIGO = "import(process.argv[1]).then(({default:f})=>console.log(JSON.stringify([f.largura,f.altura,f.pecas,f.pixels()])))"
raiz = Path(__file__).resolve().parent.parent
for arq in map(Path, sys.argv[1:]):
    exe = shutil.which('node') or shutil.which('bun')
    largura, altura, pecas, pixels = json.loads(subprocess.check_output([exe, '-e', CODIGO, arq.resolve().as_uri()]))
    im = Image.new('RGBA', (largura, altura))
    for x, y, cor in pixels:
        im.putpixel((x, y), tuple(int(cor[i:i + 2], 16) for i in (1, 3, 5)) + (255,))
    png = arq.with_suffix('.png')
    im.save(png, optimize=True)
    arq.with_suffix('.json').write_text(json.dumps(pecas, indent=1, ensure_ascii=False), encoding='utf-8', newline='\n')
    shutil.copyfile(png, raiz / 'web' / 'arte' / png.name)
    print(png, im.size)
