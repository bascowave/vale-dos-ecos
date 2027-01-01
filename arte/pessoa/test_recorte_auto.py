"""Testes unitários sintéticos em memória para recorte_auto.py e extensões de camadas.py."""
from __future__ import annotations

import json
import sys
import tempfile
import unittest
from pathlib import Path

import numpy as np
from PIL import Image

DIR = Path(__file__).resolve().parent
if str(DIR) not in sys.path:
    sys.path.insert(0, str(DIR))

import camadas
import recorte_auto


class TestRecorteAuto(unittest.TestCase):
    def _sprite_retangulo(self, w: int, h: int, cor=(200, 100, 50, 255)) -> Image.Image:
        arr = np.zeros((h, w, 4), dtype=np.uint8)
        arr[:, :] = cor
        return Image.fromarray(arr, mode='RGBA')

    def test_aplicar_ancora_deslocamento_e_clipping(self):
        sprite = self._sprite_retangulo(6, 4, (220, 40, 40, 255))
        pos = np.asarray(recorte_auto.aplicar_ancora(sprite, 10, 12, lado=48))
        self.assertEqual(pos.shape, (48, 48, 4))
        self.assertTrue((pos[12:16, 10:16, 3] == 255).all())
        self.assertEqual(int((pos[..., 3] > 0).sum()), 24)

        clip = np.asarray(recorte_auto.aplicar_ancora(sprite, -2, -1, lado=48))
        self.assertTrue((clip[0:3, 0:4, 3] == 255).all())
        self.assertEqual(int((clip[..., 3] > 0).sum()), 12)

    def test_aplicar_mascara_recorte_apaga_sob_braco(self):
        img = self._sprite_retangulo(10, 10, (180, 180, 180, 255))
        masc = np.zeros((10, 10, 4), dtype=np.uint8)
        masc[2:5, 3:7, 3] = 255
        masc[0, 0, 3] = 127  # no limiar não deve apagar
        out = np.asarray(recorte_auto.aplicar_mascara_recorte(img, masc))
        self.assertTrue((out[2:5, 3:7, 3] == 0).all())
        self.assertEqual(out[0, 0, 3], 255)
        self.assertEqual(int((out[..., 3] > 0).sum()), 100 - 12)

    def test_subcamadas_costas_e_frente_profundidade(self):
        sprite = self._sprite_retangulo(4, 4, (160, 120, 80, 255))
        i_normal, s_normal = recorte_auto.gerar_quadro_camada(
            sprite, dx=10, dy=10, lado=48, subcamada='normal', material='ROUPA', peca_id=3
        )
        i_costas, _ = recorte_auto.gerar_quadro_camada(
            sprite, dx=10, dy=10, lado=48, subcamada='costas', material='ROUPA', peca_id=3
        )
        i_frente, _ = recorte_auto.gerar_quadro_camada(
            sprite, dx=10, dy=10, lado=48, subcamada='frente', material='ROUPA', peca_id=3
        )

        self.assertEqual(i_normal.size, (48 * 8, 48 * 8))
        self.assertEqual(s_normal.size, (48 * 8, 48 * 8))
        p = (10 * 8, 10 * 8)
        z_normal = i_normal.getpixel(p)[1]
        z_costas = i_costas.getpixel(p)[1]
        z_frente = i_frente.getpixel(p)[1]
        self.assertEqual(i_normal.getpixel(p)[0], 3)
        self.assertEqual(i_normal.getpixel(p)[2], recorte_auto.MATERIAIS.index('ROUPA') * 16)
        self.assertEqual(i_normal.getpixel(p)[3], 255)
        self.assertEqual((z_costas, z_normal, z_frente), (120, 120, 120))

        lum_esperada = round(0.2126 * 160 + 0.7152 * 120 + 0.0722 * 80)
        self.assertEqual(s_normal.getpixel(p), (lum_esperada, lum_esperada, lum_esperada, 255))

    def test_resolver_material_e_validacao(self):
        self.assertEqual(recorte_auto.resolver_material('metal'), (5, 'METAL'))
        self.assertEqual(recorte_auto.resolver_material('14'), (14, 'FITA'))
        self.assertEqual(recorte_auto.resolver_material(2), (2, 'ROUPA'))
        with self.assertRaises(ValueError):
            recorte_auto.resolver_material('INEXISTENTE')
        with self.assertRaises(ValueError):
            recorte_auto.gerar_quadro_camada(self._sprite_retangulo(2, 2), peca_id=0)

    def test_carregar_referencia_formatos(self):
        self.assertEqual(
            recorte_auto.carregar_referencia({'lado': 48, 'quadros': {'0': [1, 2], '3': [-1, 0]}}),
            (48, {0: (1, 2), 3: (-1, 0)}),
        )
        self.assertEqual(
            recorte_auto.carregar_referencia([[0, 0], [2, -3]]),
            (48, {0: (0, 0), 1: (2, -3)}),
        )
        self.assertEqual(
            recorte_auto.carregar_referencia({'lado': 64, 'ancoras': [[4, 5]]}),
            (64, {0: (4, 5)}),
        )

    def test_fatiar_y_duas_subcamadas(self):
        sprite = self._sprite_retangulo(8, 16, (200, 200, 200, 255))
        ref = {'lado': 48, 'quadros': {'0': [20, 16]}}
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp) / 'capa'
            res = recorte_auto.processar_camada(
                sprite, ref, base, material='ROUPA', peca_id=2, fatiar_y=24
            )
            self.assertEqual(res['subcamadas'], {'capa_costas': 'costas', 'capa_frente': 'frente'})

            i_costas = np.asarray(Image.open(Path(tmp) / 'capa_costas' / 'i00.png'))
            i_frente = np.asarray(Image.open(Path(tmp) / 'capa_frente' / 'i00.png'))
            meta_costas = json.loads((Path(tmp) / 'capa_costas' / 'meta.json').read_text(encoding='utf-8'))
            meta_frente = json.loads((Path(tmp) / 'capa_frente' / 'meta.json').read_text(encoding='utf-8'))
            self.assertEqual(meta_costas['subcamada'], 'costas')
            self.assertEqual(meta_frente['subcamada'], 'frente')

            corte_px = 24 * 8
            self.assertTrue((i_costas[corte_px:, :, 3] == 0).all())
            self.assertTrue((i_costas[16 * 8:corte_px, 20 * 8:28 * 8, 1] == 120).all())
            self.assertTrue((i_frente[:corte_px, :, 3] == 0).all())
            self.assertTrue((i_frente[corte_px:32 * 8, 20 * 8:28 * 8, 1] == 120).all())

    def test_compatibilidade_com_camadas_quadro_e_mascara_por_quadro(self):
        sprite = self._sprite_retangulo(6, 6, (250, 250, 250, 255))
        ref = {'lado': 48, 'quadros': {'0': [10, 12], '1': [14, 10]}}
        with tempfile.TemporaryDirectory() as tmp:
            pasta_raiz = Path(tmp)
            pasta_masc = pasta_raiz / 'masc'
            pasta_masc.mkdir()
            masc1 = np.zeros((48, 48, 4), dtype=np.uint8)
            masc1[10:16, 14:16, 3] = 255  # apaga 2 colunas à esquerda no quadro 1
            Image.fromarray(masc1, mode='RGBA').save(pasta_masc / 'm01.png')

            recorte_auto.processar_camada(
                sprite,
                ref,
                pasta_raiz / 'elmo',
                mascara_recorte=pasta_masc,
                subcamada='normal',
                material='METAL',
                peca_id=5,
            )
            dados = {
                'lado': 48,
                'materiais': list(recorte_auto.MATERIAIS),
                'olhos': [],
            }
            q0, caixa0, bytes0, olhos0 = camadas.quadro('elmo', 0, pasta_dir=pasta_raiz, dados=dados)
            self.assertEqual((q0, caixa0, olhos0), (0, [10, 12, 6, 6], []))
            self.assertEqual(len(bytes0), 2 * 6 * 6)
            mat_idx = recorte_auto.MATERIAIS.index('METAL')
            # lum ~250 -> 0.98 > 0.80 -> tom 3
            self.assertTrue(all(v == 1 + 4 * mat_idx + 3 for v in bytes0[:36]))
            self.assertTrue(all(z == 120 for z in bytes0[36:]))

            q1, caixa1, bytes1, _ = camadas.quadro('elmo', 1, pasta_dir=pasta_raiz, dados=dados)
            self.assertEqual((q1, caixa1), (1, [16, 10, 4, 6]))
            self.assertEqual(len(bytes1), 2 * 4 * 6)

    def test_camadas_subcamadas_e_quadros_grandes(self):
        self.assertEqual(camadas.spec_quadro_grande(None, 48), (48, None))
        self.assertEqual(camadas.spec_quadro_grande(48, 48), (48, None))
        self.assertEqual(camadas.spec_quadro_grande(96, 48), (96, (24, 48)))
        self.assertEqual(camadas.spec_quadro_grande({'lado': 96, 'ox': 10, 'oy': 20}, 48), (96, (10, 20)))
        self.assertEqual(camadas.montar_caixa([1, 2, 3, 4], 99), [1, 2, 3, 4, 99])
        self.assertEqual(camadas.montar_caixa([1, 2, 3, 4], 99, (24, 48)), [1, 2, 3, 4, 99, 24, 48])

        sprite = self._sprite_retangulo(4, 4, (200, 200, 200, 255))
        with tempfile.TemporaryDirectory() as tmp:
            pasta_raiz = Path(tmp)
            recorte_auto.processar_camada(
                sprite,
                {'lado': 96, 'quadros': {'0': [70, 80]}},
                pasta_raiz / 'asa',
                subcamada='normal',
                material='ROUPA',
                peca_id=1,
            )
            dados = {
                'lado': 48,
                'materiais': list(recorte_auto.MATERIAIS),
                'olhos': [],
                'subcamadas': {'asa': 'costas'},
                'quadros_grandes': {'asa': 96},
            }
            _, caixa, blob, _ = camadas.quadro('asa', 0, pasta_dir=pasta_raiz, dados=dados)
            self.assertEqual(caixa, [70, 80, 4, 4])
            # normal (120) + costas (+40) = 160
            self.assertTrue(all(z == 160 for z in blob[16:]))

            dados['subcamadas'] = {'asa': 'frente'}
            _, _, blob_f, _ = camadas.quadro('asa', 0, pasta_dir=pasta_raiz, dados=dados)
            # normal (120) + frente (-40) = 80
            self.assertTrue(all(z == 80 for z in blob_f[16:]))

    def test_validacao_seguranca_e_z_unico(self):
        with self.assertRaises(ValueError):
            recorte_auto.carregar_referencia({'lado': 48, 'quadros': {'-1': [0, 0]}})
        with self.assertRaises(ValueError):
            recorte_auto.carregar_referencia({'lado': 9999, 'quadros': {'0': [0, 0]}})
        with self.assertRaises(ValueError):
            recorte_auto.carregar_referencia({'lado': 48, 'quadros': {'0': [float('nan'), 0]}})
        with self.assertRaises(ValueError):
            recorte_auto.gerar_quadro_camada(self._sprite_retangulo(2, 2), escala=99)
        with self.assertRaises(ValueError):
            recorte_auto._como_rgba_array(np.zeros((2, 2, 4), dtype=np.float32))

        sprite = self._sprite_retangulo(4, 4, (200, 200, 200, 255))
        with tempfile.TemporaryDirectory() as tmp:
            pasta_raiz = Path(tmp)
            recorte_auto.processar_camada(
                sprite, {'lado': 48, 'quadros': {'0': [10, 10]}}, pasta_raiz / 'capa', subcamada='costas'
            )
            dados = {'lado': 48, 'materiais': list(recorte_auto.MATERIAIS), 'olhos': [], 'subcamadas': {'capa': 'costas'}}
            _, _, blob, _ = camadas.quadro('capa', 0, pasta_dir=pasta_raiz, dados=dados)
            # Z-shift único: 120 + 40 = 160 (nunca 200)
            self.assertTrue(all(z == 160 for z in blob[16:]))
            with self.assertRaises(ValueError):
                camadas.quadro('../fora', 0, pasta_dir=pasta_raiz, dados=dados)


if __name__ == '__main__':
    unittest.main()
