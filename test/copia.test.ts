import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { abrir, fechar } from '../scripts/copia-cifrada.ts';
import { Banco } from '../src/banco.ts';
import { ErroCripto, gerarChaveB64 } from '../src/cripto.ts';

test('cópia cifrada: volta igual, a conta entra no banco restaurado e o que foi mexido não abre', async () => {
  const pasta = mkdtempSync(join(tmpdir(), 'vale-')), em = (n: string) => join(pasta, n), k1 = gerarChaveB64(), env = { BACKUP_ENCRYPTION_KEYS: `v1:${k1}`, BACKUP_ENCRYPTION_ACTIVE: 'v1' }; try {
    const b = new Banco(em('vale.db')), id = b.criarConta('Ana', 'senha-de-teste')!; b.salvar({ id, nome: 'Ana', ouro: 77 } as any); (b as any).db.exec(`VACUUM INTO '${em('copia.db').replaceAll('\\', '/')}'`); b.fechar();
    const c = fechar(em('copia.db'), pasta, env, new Date('2026-12-24T10:00:00Z')); assert.match(c, /vale-2026-12-24T10-00-00Z\.cofre$/); const cru = Buffer.from(readFileSync(c, 'utf8').trim().split('.')[3], 'base64url'); assert.ok(cru.length > 1000); assert.ok(readFileSync(em('copia.db')).includes('SQLite format 3')); assert.ok(!cru.includes('SQLite format 3') && !cru.includes('CREATE TABLE'), 'nada legível');
    const giro = { BACKUP_ENCRYPTION_KEYS: `v1:${k1},v2:${gerarChaveB64()}`, BACKUP_ENCRYPTION_ACTIVE: 'v2' }; assert.equal(abrir(c, em('volta.db'), giro), 1); const r = new Banco(em('volta.db')); assert.equal(await r.conferirSenha('Ana', 'senha-de-teste'), id); assert.equal((r.carregar(id) as any).ouro, 77); r.fechar();
    assert.throws(() => abrir(c, em('volta.db'), env), /EEXIST/, 'não escreve por cima'); assert.throws(() => abrir(c, em('x.db'), { ...env, BACKUP_ENCRYPTION_KEYS: `v1:${gerarChaveB64()}` }), ErroCripto); assert.throws(() => abrir(c, em('x.db'), {}), ErroCripto);
    const outra = em('vale-2026-12-25T10-00-00Z.cofre'); renameSync(c, outra); assert.throws(() => abrir(outra, em('x.db'), env), ErroCripto, 'data trocada'); writeFileSync(em('ruim.db'), 'nada'); assert.throws(() => fechar(em('ruim.db'), pasta, env)); assert.throws(() => new DatabaseSync(em('x.db'), { readOnly: true }));
  } finally { rmSync(pasta, { recursive: true, force: true }); }
});
