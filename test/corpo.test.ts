import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { gunzipSync } from 'node:zlib';
import { CAMPOS } from '../src/aparencia.ts';
import { ITENS } from '../src/conteudo.ts';

const caminho = '../web/corpo.js', corpo = await import(caminho);
const dados = corpo.carregar(gunzipSync(readFileSync(new URL('../web/arte/pessoa.bin', import.meta.url))));
const visual = (m: Partial<Record<keyof typeof CAMPOS, number>>) => Object.keys(CAMPOS).map(k => m[k as keyof typeof CAMPOS] ?? 0);
const pintura = (a: number[], eq: object, q: number) => Buffer.from(corpo.montar(a, eq, q)).toString('base64');
const doTipo = (slot: string) => Object.entries(ITENS).filter(([, i]) => 'slot' in i && i.slot === slot).map(([k]) => k);

test('personagem: cada penteado, barba, roupa, armadura e espada tem desenho próprio em todos os movimentos', () => {
  for (let q = 0; q < dados.quadros.length; q++) for (const c of [0, 1]) {
    const conferir = (nome: string, l: string[]) => assert.equal(new Set(l).size, l.length, `${nome}, corpo ${c}, quadro ${q} (${dados.quadros[q]})`);
    conferir('cabelo', Array.from({ length: CAMPOS.cabelo }, (_, cabelo) => pintura(visual({ corpo: c, cabelo }), {}, q)));
    conferir('barba', Array.from({ length: CAMPOS.barba }, (_, barba) => pintura(visual({ corpo: c, barba }), {}, q)));
    conferir('roupa e armadura', [...Array.from({ length: CAMPOS.traje }, (_, traje) => pintura(visual({ corpo: c, traje }), {}, q)), ...doTipo('armadura').map(armadura => pintura(visual({ corpo: c }), { armadura }, q))]);
    if (['parado', 'andar', 'golpe', 'dano'].includes(dados.quadros[q])) conferir('espada', ['', ...doTipo('arma')].map(arma => pintura(visual({ corpo: c }), { arma }, q)));
  }
});

test('personagem: toda cor escolhida aparece no desenho', () => {
  for (const campo of ['pele', 'corCabelo', 'olhos', 'corRoupa', 'corCalca'] as const) {
    const l = Array.from({ length: CAMPOS[campo] }, (_, v) => pintura(visual({ cabelo: 1, [campo]: v }), {}, 0));
    assert.equal(new Set(l).size, l.length, campo);
  }
});
