# Gera a grade, a folha do jogo, a prévia e o GIF da Contadora de Cinzas via Codixel (Node).
# Uso: python arte/cofre/montar.py
import subprocess
from pathlib import Path

AQUI = Path(__file__).parent
subprocess.run(['node', str(AQUI / 'contadora.mjs')], cwd=AQUI, check=True)
