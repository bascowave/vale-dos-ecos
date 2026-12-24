import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { Banco } from '../src/banco.ts';

test('banco: grava sem esperar o disco, mede o tempo e guarda ao fechar', () => {
  const pasta = mkdtempSync(join(tmpdir(), 'vale-')), arq = join(pasta, 'vale.db');
  try {
    let b = new Banco(arq);
    const pragma = (n: string) => Object.values((b as any).db.prepare(`PRAGMA ${n}`).get())[0];
    assert.equal(pragma('journal_mode'), 'wal'); assert.equal(pragma('synchronous'), 1, '1 = NORMAL');
    const id = b.criarConta('Ana', 'senha-de-teste')!, antes = b.msGravando;
    b.transacao(() => b.salvar({ id, nome: 'Ana' } as any));
    assert.ok(b.msGravando > antes);
    const medido = b.msGravando; assert.throws(() => b.transacao(() => { b.salvar({ id, nome: 'Outra' } as any); throw new Error('desfaz'); }));
    assert.ok(b.msGravando > medido, 'mede também quando falha');
    b.fechar();
    b = new Banco(arq); assert.equal(b.carregar(id)!.nome, 'Ana'); b.fechar();
  } finally { rmSync(pasta, { recursive: true, force: true }); }
});
