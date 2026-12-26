"""Gera os PNG do aplicativo instalado a partir de web/icone.svg (precisa de Pillow).

Uso, na raiz do repositório: python arte/icone/gerar.py
"""
import re
from pathlib import Path
from PIL import Image, ImageDraw

RAIZ = Path(__file__).resolve().parents[2]
svg = (RAIZ / "web/icone.svg").read_text(encoding="utf-8")
fundo = re.search(r'<rect[^>]*fill="(#\w+)"', svg)[1]
# O ícone só usa retângulos inteiros, escritos como "Mx yhLvAh-Lz".
blocos = [(cor, [tuple(map(int, r)) for r in re.findall(r"M(\d+) (\d+)h(\d+)v(\d+)", d)])
          for cor, d in re.findall(r'<path fill="(#\w+)" d="([^"]+)"', svg)]


def gerar(nome, lado, escala):
    """Escala inteira, para o pixel não borrar; o que sobra em volta é fundo."""
    im = Image.new("RGB", (lado, lado), fundo)
    g, m = ImageDraw.Draw(im), (lado - 16 * escala) // 2
    for cor, rets in blocos:
        for x, y, l, a in rets:
            g.rectangle([m + x * escala, m + y * escala, m + (x + l) * escala - 1, m + (y + a) * escala - 1], fill=cor)
    im.save(RAIZ / "web/arte" / nome, optimize=True)


gerar("icone-192.png", 192, 12)
gerar("icone-512.png", 512, 32)
gerar("icone-recorte-512.png", 512, 24)  # maskable: o desenho cabe no círculo central de 80%
gerar("icone-apple-180.png", 180, 11)
