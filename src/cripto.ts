// Toda a criptografia do servidor passa por aqui, só com primitivas do node:crypto. As escolhas estão em docs/ADR-001-LOGIN-E-CRIPTOGRAFIA.md.
import { argon2, argon2Sync, createCipheriv, createDecipheriv, createHash, hkdfSync, randomBytes, scrypt, scryptSync, timingSafeEqual } from 'node:crypto';
import { promisify } from 'node:util';

if (typeof argon2 !== 'function') throw new Error('Este Node não tem Argon2id. Use a versão 24.7 ou mais nova.'); // sem plano B mais fraco

// ===== tokens: aleatórios, e no banco só o resumo =========================
export const novoToken = (prefixo = '', bytes = 32) => prefixo + randomBytes(bytes).toString('base64url');
export const resumo = (s: string) => createHash('sha256').update(s).digest('hex');
/** Desafio do PKCE S256 (RFC 7636). */
export const desafioPkce = (prova: string) => createHash('sha256').update(prova).digest('base64url');
export function iguais(a: string | Buffer, b: string | Buffer) { const x = Buffer.from(a as string), y = Buffer.from(b as string); return x.length === y.length && timingSafeEqual(x, y); }

// ===== senhas =============================================================
/** Acima do mínimo da OWASP (46 MiB e 1 volta, ou 19 MiB e 2 voltas). Uma via só, para não disputar os núcleos com o laço do jogo. */
export const ARGON = { memory: 47_104, passes: 2, parallelism: 1, tagLength: 32 } as const;
const argonFora = promisify(argon2), scryptFora = promisify(scrypt) as (senha: string, sal: string, n: number) => Promise<Buffer>;
const b64 = (b: Buffer) => b.toString('base64').replace(/=+$/, '');
const pedido = (senha: string, nonce: Buffer, p: { memory: number; passes: number; parallelism: number; tagLength: number } = ARGON) => ({ ...p, nonce, message: Buffer.from(senha.normalize('NFC')) });
const escrever = (sal: Buffer, h: Buffer) => `$argon2id$v=19$m=${ARGON.memory},t=${ARGON.passes},p=${ARGON.parallelism}$${b64(sal)}$${b64(h)}`;
/** Os limites impedem que uma linha estragada no banco peça memória sem fim. */
function lerArgon(texto: string) {
  const m = /^\$argon2id\$v=19\$m=(\d{1,6}),t=(\d{1,2}),p=(\d)\$([A-Za-z0-9+/]{22})\$([A-Za-z0-9+/]{43})$/.exec(texto); if (!m) return null;
  const p = { memory: +m[1], passes: +m[2], parallelism: +m[3], tagLength: 32 }; if (p.memory < 8 * p.parallelism || p.memory > 262_144 || !p.passes || p.passes > 10 || !p.parallelism) return null;
  return { p, sal: Buffer.from(m[4], 'base64'), hash: Buffer.from(m[5], 'base64') };
}

export class Ocupado extends Error {}
const AO_MESMO_TEMPO = 2, MAX_ESPERANDO = 40; // a fila de threads do Node tem 4 e também lê arquivos; cada conta usa 46 MiB
let rodando = 0; const esperando: (() => void)[] = [];
/** Cada tentativa ocupa uma vaga. Uma enxurrada de logins espera ou é recusada, em vez de tomar a memória e a CPU do jogo. */
export async function naVez<R>(f: () => Promise<R>): Promise<R> {
  if (rodando < AO_MESMO_TEMPO) rodando++;
  else { if (esperando.length >= MAX_ESPERANDO) throw new Ocupado(); await new Promise<void>(ok => esperando.push(ok)); } // quem sai passa a própria vaga
  try { return await f(); } finally { const prox = esperando.shift(); if (prox) prox(); else rodando--; }
}

export async function guardarSenha(senha: string) { const sal = randomBytes(16); return escrever(sal, await argonFora('argon2id', pedido(senha, sal))); }
export function guardarSenhaJa(senha: string) { const sal = randomBytes(16); return escrever(sal, argon2Sync('argon2id', pedido(senha, sal))); }
/** Sem hash guardado, faz a mesma conta e devolve false: a demora não conta se o nome existe. */
export async function conferirArgon(senha: string, guardado: string | null): Promise<boolean> {
  const g = guardado ? lerArgon(guardado) : null, h = await argonFora('argon2id', pedido(senha, g?.sal ?? Buffer.alloc(16), g?.p)); return !!g && timingSafeEqual(h, g.hash);
}
/** O hash foi feito com parâmetros antigos? */
export const argonVelho = (guardado: string) => !guardado.startsWith(`$argon2id$v=19$m=${ARGON.memory},t=${ARGON.passes},p=${ARGON.parallelism}$`);

// O formato de antes: scrypt com os parâmetros padrão do Node e o sal em texto. Só para conferir contas antigas e permitir voltar de versão.
export const scryptAntigo = async (senha: string, sal: string) => (await scryptFora(senha, sal, 32)).toString('hex');
export const scryptAntigoJa = (senha: string, sal: string) => scryptSync(senha, sal, 32).toString('hex');
export const novoSal = () => randomBytes(16).toString('hex');

// ===== envelope AES-256-GCM (cópias do banco) ==============================
/** Token, chave ou configuração inválidos. Nunca leva o conteúdo recebido na mensagem. */
export class ErroCripto extends Error { override name = 'ErroCripto'; }
// Estes textos fazem parte do formato: depois que houver cópias gravadas, não podem mudar.
const VERSAO = 'v1', INFO_KEK = 'vale-dos-ecos/kek/', CHAVE = 32, NONCE = 12, TAG = 16;
const vazio = Buffer.alloc(0), junta = (prefixo: string, aad: Uint8Array) => Buffer.concat([Buffer.from(prefixo), aad]);
/** O Buffer do Node aceita base64 torto; aqui só passa o que volta idêntico. */
function deB64url(s: string): Buffer { const b = Buffer.from(s, 'base64url'); if (!s || b.toString('base64url') !== s) throw new ErroCripto('Envelope malformado.'); return b; }
function fechar(chave: Uint8Array, dados: Uint8Array, aad: Uint8Array) { const nonce = randomBytes(NONCE), c = createCipheriv('aes-256-gcm', chave, nonce, { authTagLength: TAG }); c.setAAD(aad); return Buffer.concat([nonce, c.update(dados), c.final(), c.getAuthTag()]); }
function abrir(chave: Uint8Array, blob: Buffer, aad: Uint8Array) {
  const d = createDecipheriv('aes-256-gcm', chave, blob.subarray(0, NONCE), { authTagLength: TAG }); d.setAAD(aad); d.setAuthTag(blob.subarray(-TAG));
  const claro = d.update(blob.subarray(NONCE, -TAG)); d.final(); return claro; // final() lança se a tag não conferir, antes de devolver qualquer coisa
}

export const gerarChaveB64 = () => randomBytes(CHAVE).toString('base64url');

/** Envelope com chaves versionadas: `v1.<kid>.<nonce+DEK cifrada>.<nonce+dados>`. O `aad` amarra o conteúdo ao lugar dele. */
export class Cofre {
  private readonly chaves: Map<string, Buffer>;
  private readonly ativa: string;
  constructor(chaves: Record<string, Uint8Array>, ativa: string) {
    this.chaves = new Map(Object.entries(chaves).map(([k, v]) => [k, Buffer.from(v)])); this.ativa = ativa;
    if (!this.chaves.has(ativa)) throw new ErroCripto('Chave ativa ausente.');
    for (const [k, v] of this.chaves) if (!/^[A-Za-z0-9_-]{1,32}$/.test(k) || v.length !== CHAVE) throw new ErroCripto('Cada chave precisa de um nome simples e 32 bytes.');
  }
  private kek(kid: string) { return new Uint8Array(hkdfSync('sha256', this.chaves.get(kid)!, vazio, INFO_KEK + kid, CHAVE)); }
  cifrar(dados: Uint8Array, aad: Uint8Array = vazio): string {
    const dek = randomBytes(CHAVE); return [VERSAO, this.ativa, fechar(this.kek(this.ativa), dek, junta('dek:', aad)).toString('base64url'), fechar(dek, dados, junta('dados:', aad)).toString('base64url')].join('.');
  }
  decifrar(token: string, aad: Uint8Array = vazio): Buffer {
    const p = token.split('.'); if (p.length !== 4) throw new ErroCripto('Envelope malformado.');
    if (p[0] !== VERSAO || !this.chaves.has(p[1])) throw new ErroCripto('Envelope desconhecido.');
    const dek = deB64url(p[2]), dados = deB64url(p[3]); if (dek.length !== NONCE + CHAVE + TAG || dados.length < NONCE + TAG) throw new ErroCripto('Envelope malformado.');
    try { return abrir(abrir(this.kek(p[1]), dek, junta('dek:', aad)), dados, junta('dados:', aad)); } catch { throw new ErroCripto('Envelope inválido ou adulterado.'); }
  }
}

/** Lê `NOME_KEYS="v1:<base64url>,v2:<base64url>"` e `NOME_ACTIVE="v2"`. Faltou algo, não segue. */
export function cofreDoAmbiente(nome: string, env: Record<string, string | undefined> = process.env): Cofre {
  const chaves: Record<string, Buffer> = Object.create(null);
  for (const item of (env[`${nome}_KEYS`] ?? '').split(',').map(s => s.trim()).filter(Boolean)) {
    const [kid, chave, ...resto] = item.split(':'); if (!kid || !chave || resto.length || chaves[kid]) throw new ErroCripto(`${nome}_KEYS: use nome:chave, separados por vírgula e sem repetir nome.`);
    try { chaves[kid] = deB64url(chave.replace(/=+$/, '')); } catch { throw new ErroCripto(`${nome}_KEYS: há uma chave que não é base64url.`); }
  }
  return new Cofre(chaves, env[`${nome}_ACTIVE`] ?? '');
}
