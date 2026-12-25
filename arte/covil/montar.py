# Monta as folhas de uma linha que o jogo usa, a partir das grades pintadas no Pixelorama.  Uso: python arte/covil/montar.py
from pathlib import Path
from PIL import Image
AQUI = Path(__file__).parent; SAIDA = AQUI.parent.parent / 'web' / 'arte'
def linha(grade, lado, quadros, nome):
    im = Image.open(AQUI / grade).convert('RGBA'); por = im.width // lado; f = Image.new('RGBA', (lado * len(quadros), lado))
    for k, n in enumerate(quadros): f.paste(im.crop((n % por * lado, n // por * lado, n % por * lado + lado, n // por * lado + lado)), (k * lado, 0))
    f.save(SAIDA / nome, optimize=True); print(nome, f.size)
linha('escora.png', 128, range(24), 'escora_viva.png')
linha('pecas.png', 48, range(0, 4), 'covil_casulo.png')
linha('pecas.png', 48, range(4, 8), 'covil_raiz.png')
