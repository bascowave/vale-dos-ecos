# Pinta a grade da Contadora e monta a folha de uma linha que o jogo usa.  Uso: python arte/cofre/montar.py
import json, subprocess
from pathlib import Path
from PIL import Image
AQUI = Path(__file__).parent; SAIDA = AQUI.parent.parent / 'web' / 'arte'; L = 128
js = "import('./contadora.mjs').then(m => process.stdout.write(JSON.stringify({ l: m.default.largura, a: m.default.altura, p: m.default.pixels() })))"
f = json.loads(subprocess.run(['node', '-e', js], cwd=AQUI, capture_output=True, check=True, text=True).stdout)
grade = Image.new('RGBA', (f['l'], f['a']))
for x, y, c in f['p']: grade.putpixel((x, y), tuple(int(c[i:i + 2], 16) for i in (1, 3, 5)) + (255,))
grade.save(AQUI / 'contadora.png', optimize=True)
q = [grade.crop((n % 6 * L, n // 6 * L, n % 6 * L + L, n // 6 * L + L)) for n in range(24)]
linha = Image.new('RGBA', (L * 24, L))
for n, im in enumerate(q): linha.paste(im, (n * L, 0))
linha.save(SAIDA / 'contadora_cinzas.png', optimize=True)
previa = Image.new('RGBA', (L * 4, L * 2), '#4a4152')
for k, n in enumerate([0, 5, 12, 14, 18, 19, 21, 23]): previa.alpha_composite(q[n], (k % 4 * L, k // 4 * L))
previa.resize((L * 12, L * 6), Image.NEAREST).save(AQUI / 'contadora-previa.png', optimize=True)
print('contadora_cinzas.png', linha.size)
