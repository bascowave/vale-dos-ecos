// Cifra uma cópia do banco para guardar fora do servidor, e abre de volta para conferir ou restaurar. Rode na sua máquina, nunca no servidor:
//   node scripts/copia-cifrada.ts chave                          sorteia uma chave
//   node scripts/copia-cifrada.ts fechar copia.db pasta          gera pasta/vale-<data>.cofre
//   node scripts/copia-cifrada.ts abrir vale-<data>.cofre novo.db
// As chaves vêm de BACKUP_ENCRYPTION_KEYS="v1:<chave>" e BACKUP_ENCRYPTION_ACTIVE="v1". Sem elas, a cópia não abre mais.
import { readFileSync, rmSync, writeFileSync } from 'node:fs';
import { basename, join, resolve } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { pathToFileURL } from 'node:url';
import { cofreDoAmbiente, gerarChaveB64 } from '../src/cripto.ts';

type Env = Record<string, string | undefined>;
/** A data faz parte do que é autenticado: uma cópia velha não passa por nova só trocando o nome. */
const lugar = (data: string) => Buffer.from(`backup:vale-dos-ecos:${data}`);
function conferir(arq: string) {
  const d = new DatabaseSync(arq, { readOnly: true }); try { const r = d.prepare('PRAGMA integrity_check').get() as { integrity_check: string }; if (r.integrity_check !== 'ok') throw new Error('O banco está danificado.'); return (d.prepare('SELECT COUNT(*) n FROM contas').get() as { n: number }).n; } finally { d.close(); }
}
export function fechar(arq: string, pasta: string, env: Env = process.env, agora = new Date()) {
  conferir(arq); const data = agora.toISOString().slice(0, 19).replaceAll(':', '-') + 'Z', saida = join(pasta, `vale-${data}.cofre`), cofre = cofreDoAmbiente('BACKUP_ENCRYPTION', env), claro = readFileSync(arq), t = cofre.cifrar(claro, lugar(data));
  if (!cofre.decifrar(t, lugar(data)).equals(claro)) throw new Error('A cópia não abriu igual.'); writeFileSync(saida, t, { flag: 'wx', mode: 0o600 }); return saida;
}
export function abrir(arq: string, destino: string, env: Env = process.env) {
  const data = /^vale-(\d{4}-\d\d-\d\dT\d\d-\d\d-\d\dZ)\.cofre$/.exec(basename(arq))?.[1]; if (!data) throw new Error('O nome precisa ser o original: vale-<data>.cofre.');
  writeFileSync(destino, cofreDoAmbiente('BACKUP_ENCRYPTION', env).decifrar(readFileSync(arq, 'utf8'), lugar(data)), { flag: 'wx', mode: 0o600 }); try { return conferir(destino); } catch (e) { rmSync(destino); throw e; }
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const [op, a, b] = process.argv.slice(2);
  try {
    if (op === 'chave') console.log(gerarChaveB64()); else if (op === 'fechar' && a && b) console.log(fechar(a, b)); else if (op === 'abrir' && a && b) console.log(`Aberto e íntegro: ${abrir(a, b)} conta(s).`);
    else { console.error('Uso: chave | fechar <banco> <pasta> | abrir <cópia> <destino>'); process.exitCode = 1; }
  } catch (e) { console.error((e as Error).message); process.exitCode = 1; }
}
