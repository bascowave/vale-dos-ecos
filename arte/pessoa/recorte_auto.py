"""Converte 1 sprite estático RGBA + âncoras por quadro em camadas iXX.png/sXX.png para camadas.py."""
from __future__ import annotations

import argparse
import json
import math
from pathlib import Path

import numpy as np
from PIL import Image

Image.MAX_IMAGE_PIXELS = 4_096 * 4_096

ESCALA_PADRAO = 8
LADO_PADRAO = 48
MAX_LADO = 512
MAX_ESCALA = 16
MATERIAIS = (
    'PELE', 'CABELO', 'ROUPA', 'CALCA', 'BOTA', 'METAL', 'DETALHE',
    'LAMINA', 'OLHO', 'RASTRO', 'RALO', 'METAL2', 'LINHO', 'CABO', 'FITA',
)
# Profundidade neutra (120) no iXX.png; o deslocamento de subcamada (+40/-40) é aplicado uma única vez em camadas.py.
SUBCAMADA_PROF = {
    'normal': 120,
    'costas': 120,
    'frente': 120,
}


def resolver_material(material) -> tuple[int, str]:
    """Aceita nome de material de MATERIAIS ou índice inteiro 0..14."""
    if isinstance(material, bool):
        raise ValueError(f'Material inválido: {material!r}')
    if isinstance(material, int) or (isinstance(material, str) and material.strip().isascii() and material.strip().isdigit()):
        idx = int(material)
        if 0 <= idx < len(MATERIAIS):
            return idx, MATERIAIS[idx]
        raise ValueError(f'Índice de material fora do intervalo 0..{len(MATERIAIS) - 1}: {idx}')
    nome = str(material).strip().upper()
    if nome not in MATERIAIS:
        raise ValueError(f'Material desconhecido: {material!r} (válidos: {", ".join(MATERIAIS)})')
    return MATERIAIS.index(nome), nome


def _como_rgba_array(obj) -> np.ndarray:
    if isinstance(obj, np.ndarray):
        arr = obj
        if arr.ndim != 3 or arr.shape[2] != 4:
            raise ValueError(f'Esperado array RGBA (H, W, 4), recebido {arr.shape}')
        if arr.dtype != np.uint8:
            if not np.issubdtype(arr.dtype, np.integer):
                raise ValueError(f'Array RGBA deve ter dtype inteiro uint8, recebido {arr.dtype}')
            arr = np.clip(arr, 0, 255).astype(np.uint8)
        return arr.copy()
    if isinstance(obj, Image.Image):
        return np.asarray(obj.convert('RGBA'), dtype=np.uint8).copy()
    with Image.open(obj) as im:
        return np.asarray(im.convert('RGBA'), dtype=np.uint8).copy()


def _validar_ancora(par) -> tuple[int, int]:
    if not isinstance(par, (list, tuple)) or len(par) != 2:
        raise ValueError(f'Âncora inválida (esperado par [dx, dy]): {par!r}')
    dx, dy = par
    if isinstance(dx, bool) or isinstance(dy, bool) or not isinstance(dx, (int, float)) or not isinstance(dy, (int, float)):
        raise ValueError(f'Coordenadas da âncora devem ser números: {par!r}')
    if not (math.isfinite(dx) and math.isfinite(dy)):
        raise ValueError(f'Coordenadas da âncora devem ser finitas: {par!r}')
    return int(round(dx)), int(round(dy))


def carregar_referencia(referencia, lado_padrao: int = LADO_PADRAO) -> tuple[int, dict[int, tuple[int, int]]]:
    """Lê âncoras nos formatos {lado, quadros}, {ancoras} ou lista [[dx, dy], ...]."""
    if isinstance(referencia, (str, Path)):
        with open(referencia, encoding='utf-8') as f:
            dados = json.load(f)
    else:
        dados = referencia

    lado = lado_padrao
    quadros: dict[int, tuple[int, int]] = {}
    if isinstance(dados, list):
        if not (1 <= int(lado) <= MAX_LADO):
            raise ValueError(f'lado fora do intervalo 1..{MAX_LADO}: {lado}')
        for idx, par in enumerate(dados):
            quadros[idx] = _validar_ancora(par)
        return int(lado), quadros

    if not isinstance(dados, dict):
        raise ValueError('Referência de âncoras deve ser dict ou list')

    if dados.get('lado') is not None:
        if isinstance(dados['lado'], bool):
            raise ValueError(f'lado inválido: {dados["lado"]!r}')
        lado = int(dados['lado'])
    if not (1 <= lado <= MAX_LADO):
        raise ValueError(f'lado fora do intervalo 1..{MAX_LADO}: {lado}')

    if 'quadros' in dados:
        fonte = dados['quadros']
    elif 'ancoras' in dados:
        fonte = dados['ancoras']
    else:
        raise ValueError('JSON de referência deve conter "quadros" ou "ancoras"')

    if isinstance(fonte, list):
        for idx, par in enumerate(fonte):
            quadros[idx] = _validar_ancora(par)
    elif isinstance(fonte, dict):
        for k, par in fonte.items():
            ks = str(k).strip()
            if not (ks.isascii() and ks.isdigit()):
                raise ValueError(f'Índice de quadro inválido: {k!r}')
            q = int(ks)
            quadros[q] = _validar_ancora(par)
    else:
        raise ValueError('Campo "quadros"/"ancoras" deve ser dict ou list')

    return lado, quadros


def aplicar_ancora(sprite, dx: int, dy: int, lado: int = LADO_PADRAO) -> Image.Image:
    """Posiciona o sprite RGBA em tela lado×lado deslocado por (dx, dy) com recorte nas bordas."""
    if not (1 <= int(lado) <= MAX_LADO):
        raise ValueError(f'lado fora do intervalo 1..{MAX_LADO}: {lado}')
    src = _como_rgba_array(sprite)
    h, w = src.shape[:2]
    canvas = np.zeros((lado, lado, 4), dtype=np.uint8)
    dx_i, dy_i = int(round(dx)), int(round(dy))

    x0_dst = max(0, dx_i)
    y0_dst = max(0, dy_i)
    x1_dst = min(lado, dx_i + w)
    y1_dst = min(lado, dy_i + h)
    if x1_dst > x0_dst and y1_dst > y0_dst:
        x0_src = x0_dst - dx_i
        y0_src = y0_dst - dy_i
        canvas[y0_dst:y1_dst, x0_dst:x1_dst] = src[
            y0_src:y0_src + (y1_dst - y0_dst),
            x0_src:x0_src + (x1_dst - x0_dst),
        ]
    return Image.fromarray(canvas, mode='RGBA')


def aplicar_mascara_recorte(imagem, mascara, limiar: int = 127) -> Image.Image:
    """Apaga pixels onde a máscara de recorte (ex.: braço na frente) tem alpha > limiar."""
    arr = _como_rgba_array(imagem)
    if mascara is None:
        return Image.fromarray(arr, mode='RGBA')

    h, w = arr.shape[:2]
    if isinstance(mascara, np.ndarray):
        masc_img = Image.fromarray(_como_rgba_array(mascara), mode='RGBA')
    elif isinstance(mascara, Image.Image):
        masc_img = mascara.convert('RGBA')
    else:
        with Image.open(mascara) as im:
            masc_img = im.convert('RGBA')

    if masc_img.size != (w, h):
        masc_img = masc_img.resize((w, h), Image.Resampling.NEAREST)
    masc_arr = np.asarray(masc_img, dtype=np.uint8)
    apagar = masc_arr[..., 3] > limiar
    arr[apagar] = 0
    return Image.fromarray(arr, mode='RGBA')


def _fatiar_por_y(imagem: Image.Image, fatiar_y: int) -> tuple[Image.Image, Image.Image]:
    """Separa em (costas: y < fatiar_y, frente: y >= fatiar_y)."""
    arr = np.asarray(imagem.convert('RGBA'), dtype=np.uint8)
    corte = max(0, min(arr.shape[0], int(fatiar_y)))
    costas = arr.copy()
    frente = arr.copy()
    costas[corte:] = 0
    frente[:corte] = 0
    return Image.fromarray(costas, mode='RGBA'), Image.fromarray(frente, mode='RGBA')


def _codificar_canais(
    imagem: Image.Image,
    subcamada: str,
    material,
    peca_id: int,
    escala: int,
) -> tuple[Image.Image, Image.Image]:
    if subcamada not in SUBCAMADA_PROF:
        raise ValueError(f'Subcamada inválida: {subcamada!r} (válidas: {", ".join(SUBCAMADA_PROF)})')
    if not (1 <= int(peca_id) <= 255):
        raise ValueError(f'peca_id deve estar entre 1 e 255: {peca_id}')
    if not (1 <= int(escala) <= MAX_ESCALA):
        raise ValueError(f'escala deve estar entre 1 e {MAX_ESCALA}: {escala}')

    mat_idx, _ = resolver_material(material)
    prof_z = SUBCAMADA_PROF[subcamada]
    arr = np.asarray(imagem.convert('RGBA'), dtype=np.uint8)
    h, w = arr.shape[:2]
    cheio = arr[..., 3] > 127

    id_arr = np.zeros((h, w, 4), dtype=np.uint8)
    id_arr[cheio, 0] = int(peca_id)
    id_arr[cheio, 1] = prof_z
    id_arr[cheio, 2] = mat_idx * 16
    id_arr[cheio, 3] = 255

    s_arr = np.zeros((h, w, 4), dtype=np.uint8)
    lum = np.rint(
        0.2126 * arr[..., 0].astype(np.float32)
        + 0.7152 * arr[..., 1].astype(np.float32)
        + 0.0722 * arr[..., 2].astype(np.float32)
    ).clip(0, 255).astype(np.uint8)
    s_arr[cheio, 0] = lum[cheio]
    s_arr[cheio, 1] = lum[cheio]
    s_arr[cheio, 2] = lum[cheio]
    s_arr[cheio, 3] = 255

    if escala > 1:
        id_arr = np.repeat(np.repeat(id_arr, escala, axis=0), escala, axis=1)
        s_arr = np.repeat(np.repeat(s_arr, escala, axis=0), escala, axis=1)

    return Image.fromarray(id_arr, mode='RGBA'), Image.fromarray(s_arr, mode='RGBA')


def gerar_quadro_camada(
    sprite,
    dx: int = 0,
    dy: int = 0,
    lado: int = LADO_PADRAO,
    escala: int = ESCALA_PADRAO,
    subcamada: str = 'normal',
    material='ROUPA',
    peca_id: int = 1,
    mascara=None,
) -> tuple[Image.Image, Image.Image]:
    """Gera par (imagem_i, imagem_s) em resolução (lado*escala)² compatível com camadas.py."""
    pos = aplicar_ancora(sprite, dx, dy, lado=lado)
    pos = aplicar_mascara_recorte(pos, mascara)
    return _codificar_canais(pos, subcamada=subcamada, material=material, peca_id=peca_id, escala=escala)


def _obter_mascara_quadro(mascara_recorte, q: int):
    if mascara_recorte is None:
        return None
    if isinstance(mascara_recorte, (str, Path)):
        caminho = Path(mascara_recorte)
        if caminho.is_dir():
            alvo = caminho / f'm{q:02}.png'
            return alvo if alvo.is_file() else None
        return caminho
    return mascara_recorte


def _gravar_par_e_meta(
    pasta: Path,
    quadros_imgs: dict[int, tuple[Image.Image, Image.Image]],
    subcamada: str,
    lado: int,
    escala: int,
    material_nome: str,
    peca_id: int,
    gravar_meta: bool,
    fatiar_y: int | None = None,
) -> None:
    pasta.mkdir(parents=True, exist_ok=True)
    for q, (im_i, im_s) in quadros_imgs.items():
        im_i.save(pasta / f'i{q:02}.png')
        im_s.save(pasta / f's{q:02}.png')
    if gravar_meta:
        meta = {
            'subcamada': subcamada,
            'lado': lado,
            'escala': escala,
            'material': material_nome,
            'peca_id': int(peca_id),
        }
        if fatiar_y is not None:
            meta['fatiar_y'] = int(fatiar_y)
        with open(pasta / 'meta.json', 'w', encoding='utf-8') as f:
            json.dump(meta, f, ensure_ascii=False, indent=2)


def processar_camada(
    sprite,
    referencia,
    saida,
    mascara_recorte=None,
    subcamada: str = 'normal',
    material='ROUPA',
    peca_id: int = 1,
    fatiar_y: int | None = None,
    escala: int = ESCALA_PADRAO,
    gravar_meta: bool = True,
) -> dict:
    """Processa todos os quadros da referência e grava iXX.png/sXX.png (e opcionalmente meta.json)."""
    mat_idx, mat_nome = resolver_material(material)
    lado, ancoras = carregar_referencia(referencia)
    sprite_img = Image.fromarray(_como_rgba_array(sprite), mode='RGBA')
    saida_path = Path(saida).resolve()

    masc_unica = None
    if mascara_recorte is not None and not (isinstance(mascara_recorte, (str, Path)) and Path(mascara_recorte).is_dir()):
        masc_unica = Image.fromarray(_como_rgba_array(mascara_recorte), mode='RGBA')

    qs = sorted(ancoras)
    if fatiar_y is None:
        imgs = {}
        for q in qs:
            dx, dy = ancoras[q]
            masc = masc_unica if masc_unica is not None else _obter_mascara_quadro(mascara_recorte, q)
            imgs[q] = gerar_quadro_camada(
                sprite_img,
                dx=dx,
                dy=dy,
                lado=lado,
                escala=escala,
                subcamada=subcamada,
                material=mat_idx,
                peca_id=peca_id,
                mascara=masc,
            )
        _gravar_par_e_meta(saida_path, imgs, subcamada, lado, escala, mat_nome, peca_id, gravar_meta)
        return {
            'lado': lado,
            'quadros': qs,
            'pastas': {saida_path.name: str(saida_path)},
            'subcamadas': {saida_path.name: subcamada},
        }

    pasta_costas = saida_path.parent / f'{saida_path.name}_costas'
    pasta_frente = saida_path.parent / f'{saida_path.name}_frente'
    imgs_costas = {}
    imgs_frente = {}
    for q in qs:
        dx, dy = ancoras[q]
        masc = masc_unica if masc_unica is not None else _obter_mascara_quadro(mascara_recorte, q)
        pos = aplicar_ancora(sprite_img, dx, dy, lado=lado)
        pos = aplicar_mascara_recorte(pos, masc)
        pos_costas, pos_frente = _fatiar_por_y(pos, fatiar_y)
        imgs_costas[q] = _codificar_canais(pos_costas, 'costas', mat_idx, peca_id, escala)
        imgs_frente[q] = _codificar_canais(pos_frente, 'frente', mat_idx, peca_id, escala)

    _gravar_par_e_meta(pasta_costas, imgs_costas, 'costas', lado, escala, mat_nome, peca_id, gravar_meta, fatiar_y=fatiar_y)
    _gravar_par_e_meta(pasta_frente, imgs_frente, 'frente', lado, escala, mat_nome, peca_id, gravar_meta, fatiar_y=fatiar_y)
    return {
        'lado': lado,
        'quadros': qs,
        'pastas': {
            pasta_costas.name: str(pasta_costas),
            pasta_frente.name: str(pasta_frente),
        },
        'subcamadas': {
            pasta_costas.name: 'costas',
            pasta_frente.name: 'frente',
        },
    }


def _criar_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        description='Converte sprite RGBA estático + âncoras JSON em camadas iXX.png/sXX.png para camadas.py.'
    )
    p.add_argument('--sprite', required=True, help='PNG RGBA estático da peça.')
    p.add_argument('--referencia', required=True, help='JSON com âncoras por quadro.')
    p.add_argument('--mascara-recorte', default=None, help='PNG único ou pasta com mXX.png (alpha > 127 apaga).')
    p.add_argument('--subcamada', choices=('normal', 'costas', 'frente'), default='normal', help='Profundidade lógica da camada.')
    p.add_argument('--material', default='ROUPA', help='Nome de material em MATERIAIS ou índice 0..14.')
    p.add_argument('--peca-id', type=int, default=1, help='ID da peça (1..255).')
    p.add_argument('--saida', required=True, help='Pasta de saída da camada.')
    p.add_argument('--fatiar-y', type=int, default=None, help='Divide em <saida>_costas (y < Y) e <saida>_frente (y >= Y).')
    p.add_argument('--sem-meta', action='store_true', help='Não gravar meta.json.')
    return p


def main(argv=None) -> int:
    args = _criar_parser().parse_args(argv)
    res = processar_camada(
        sprite=args.sprite,
        referencia=args.referencia,
        saida=args.saida,
        mascara_recorte=args.mascara_recorte,
        subcamada=args.subcamada,
        material=args.material,
        peca_id=args.peca_id,
        fatiar_y=args.fatiar_y,
        gravar_meta=not args.sem_meta,
    )
    print(f'{len(res["quadros"])} quadros -> {", ".join(res["pastas"].values())}')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
