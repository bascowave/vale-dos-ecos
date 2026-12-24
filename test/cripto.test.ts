import { test } from 'node:test';
import assert from 'node:assert/strict';
import * as nodeCrypto from 'node:crypto';
import { readFileSync } from 'node:fs';
import { Cofre, ErroCripto, Ocupado, argonVelho, cofreDoAmbiente, conferirArgon, gerarChaveB64, guardarSenha, naVez } from '../src/cripto.ts';

const c = nodeCrypto as any, hex = (s: string) => Buffer.from(s, 'hex'), txt = (s: string) => Buffer.from(s);
const chave = (n: number) => Buffer.alloc(32, n), AAD = txt('backup:vale-dos-ecos:2026-12-24T00-00-00Z'), recusa = (f: () => unknown) => assert.throws(f, ErroCripto);

test('senha: Argon2id guarda os parâmetros, confere e recusa hash torto', async () => {
  const h = await guardarSenha('ação secreta'); assert.match(h, /^\$argon2id\$v=19\$m=47104,t=2,p=1\$[^$]{22}\$[^$]{43}$/); assert.notEqual(h, await guardarSenha('ação secreta'), 'cada uma com o próprio sal');
  assert.ok(await conferirArgon('ação secreta', h)); assert.ok(await conferirArgon('ação secreta'.normalize('NFD'), h), 'acento digitado de outro jeito é a mesma senha');
  assert.ok(!await conferirArgon('Ação secreta', h)); assert.ok(!argonVelho(h)); assert.ok(argonVelho(h.replace('t=2', 't=1')));
  for (const ruim of [null, '', 'ab'.repeat(32), h.slice(0, -1), h.replace('argon2id', 'argon2i'), h.replace('m=47104', 'm=999999'), h.replace('t=2', 't=0')]) assert.equal(await conferirArgon('ação secreta', ruim), false, String(ruim));
});

test('senha: enxurrada espera a vez, passa de um limite e é recusada, e a fila volta ao normal', async () => {
  let juntos = 0, pico = 0; const f = () => naVez(async () => { pico = Math.max(pico, ++juntos); await new Promise(ok => setTimeout(ok, 5)); juntos--; });
  const r = await Promise.allSettled(Array.from({ length: 50 }, f)); assert.equal(pico, 2); assert.equal(r.filter(x => x.status === 'rejected' && x.reason instanceof Ocupado).length, 8);
  await assert.rejects(naVez(async () => { throw new Error('x'); })); await Promise.all([f(), f(), f()]); assert.equal(pico, 2);
});

test('envelope: ida e volta, preso ao contexto, e qualquer byte trocado é recusado', () => {
  const cofre = new Cofre({ v1: chave(1) }, 'v1'), t = cofre.cifrar(txt('dados do vale'), AAD); assert.match(t, /^v1\.v1\.[\w-]+\.[\w-]+$/); assert.equal(String(cofre.decifrar(t, AAD)), 'dados do vale'); assert.notEqual(t, cofre.cifrar(txt('dados do vale'), AAD));
  assert.equal(cofre.decifrar(cofre.cifrar(Buffer.alloc(0), AAD), AAD).length, 0);
  recusa(() => cofre.decifrar(t, txt('backup:outro'))); recusa(() => cofre.decifrar(t)); recusa(() => new Cofre({ v1: chave(2) }, 'v1').decifrar(t, AAD));
  const p = t.split('.'); for (const i of [2, 3]) { const b = Buffer.from(p[i], 'base64url'); for (const k of [0, 12, b.length - 1]) { const q = Buffer.from(b); q[k] ^= 1; recusa(() => cofre.decifrar(p.with(i, q.toString('base64url')).join('.'), AAD)); } }
  for (const ruim of ['', 'v1', p.slice(0, 3).join('.'), t + '.x', t + '=', t + '\n', 'v2.' + p.slice(1).join('.'), p.with(1, 'v9').join('.'), p.with(1, '__proto__').join('.'), p.with(2, '').join('.'), p.with(3, 'AA').join('.'), p.with(3, p[3].slice(0, 5) + '*').join('.'), p.with(2, p[3]).join('.')]) recusa(() => cofre.decifrar(ruim, AAD));
  try { cofre.decifrar('v1.v1.segredo!.x', AAD); assert.fail(); } catch (e) { assert.ok(!String(e).includes('segredo')); }
});

test('envelope: trocar a chave ativa mantém a leitura do antigo; configuração errada não segue', () => {
  const velho = new Cofre({ v1: chave(1) }, 'v1').cifrar(txt('x'), AAD), k1 = chave(1).toString('base64url'), k2 = gerarChaveB64(), ler = (K?: string, A?: string) => cofreDoAmbiente('BACKUP_ENCRYPTION', { BACKUP_ENCRYPTION_KEYS: K, BACKUP_ENCRYPTION_ACTIVE: A });
  const c2 = ler(`v1:${k1}, v2:${k2}=`, 'v2'); assert.equal(String(c2.decifrar(velho, AAD)), 'x'); assert.match(c2.cifrar(txt('y'), AAD), /^v1\.v2\./);
  for (const [K, A] of [[undefined, undefined], ['', 'v1'], [`v1:${k1}`, 'v2'], [`v1:${k1}`, undefined], [`v1:${k1.slice(4)}`, 'v1'], ['v1', 'v1'], ['v1:@@@', 'v1'], [`v1:${k1},v1:${k2}`, 'v1'], [`a b:${k1}`, 'a b']]) recusa(() => ler(K, A));
});

test('vetores oficiais: Argon2id (RFC 9106), HKDF-SHA256 (RFC 5869) e AES-256-GCM (caso 16 do GCM)', () => {
  assert.equal(c.argon2Sync('argon2id', { message: Buffer.alloc(32, 1), nonce: Buffer.alloc(16, 2), secret: Buffer.alloc(8, 3), associatedData: Buffer.alloc(12, 4), memory: 32, passes: 3, parallelism: 4, tagLength: 32 }).toString('hex'), '0d640df58d78766c08c037a34a8b53c9d01ef0452d75b65eb52520e96b01e659');
  assert.equal(Buffer.from(c.hkdfSync('sha256', Buffer.alloc(22, 0x0b), hex('000102030405060708090a0b0c'), hex('f0f1f2f3f4f5f6f7f8f9'), 42)).toString('hex'), '3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865');
  const g = c.createCipheriv('aes-256-gcm', hex('feffe9928665731c6d6a8f9467308308'.repeat(2)), hex('cafebabefacedbaddecaf888')); g.setAAD(hex('feedfacedeadbeeffeedfacedeadbeefabaddad2'));
  assert.equal(Buffer.concat([g.update(hex('d9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a721c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b39')), g.final()]).toString('hex'), '522dc1f099567d07f47f37a32a84427d643a8cdcbfe5c0c97598a2bd2555d1aa8cb08e48590dbb3da7b08b1056828838c5f61e6393ba7a0abcc9f662'); assert.equal(g.getAuthTag().toString('hex'), '76fc6ece0f4e1768cddf8853bb2d551b');
});

// O login não usa chave assimétrica. Isto só prova que a plataforma está pronta, para o dia em que houver uso (veja o ADR).
test('plataforma: ML-KEM-768 e ML-DSA-65 do Node batem com os vetores do NIST ACVP', () => {
  const v = JSON.parse(readFileSync(new URL('./vetores/acvp.json', import.meta.url), 'utf8')), semente = (s: string, t: string) => c.createPrivateKey({ key: hex(s), format: 'raw-seed', asymmetricKeyType: t }), publica = (k: any) => c.createPublicKey(k).export({ format: 'raw-public' }).toString('hex').toUpperCase();
  const der = (tag: number, b: Buffer) => Buffer.concat([Buffer.from([tag, 0x82, b.length >> 8, b.length & 255]), b]); // chave ML-KEM expandida, como nos vetores, em PKCS#8
  const expandida = (dk: string) => c.createPrivateKey({ key: der(0x30, Buffer.concat([hex('020100300b0609608648016503040402'), der(0x04, der(0x04, hex(dk)))])), format: 'der', type: 'pkcs8' });
  for (const t of v.mlkem768.keyGen) assert.equal(publica(semente(t.d + t.z, 'ml-kem-768')), t.ek, `keyGen ${t.tcId}`);
  for (const t of [...v.mlkem768.encaps, ...v.mlkem768.decaps]) assert.equal(c.decapsulate(expandida(t.dk), hex(t.c)).toString('hex').toUpperCase(), t.k, `decaps ${t.tcId}`);
  for (const t of v.mldsa65.keyGen) assert.equal(publica(semente(t.seed, 'ml-dsa-65')), t.pk, `keyGen ${t.tcId}`);
  for (const t of v.mldsa65.sigVer) assert.equal(c.verify(null, hex(t.message), { key: c.createPublicKey({ key: hex(t.pk), format: 'raw-public', asymmetricKeyType: 'ml-dsa-65' }), context: hex(t.context) }, hex(t.signature)), t.testPassed, `sigVer ${t.tcId}`);
  const kem = c.generateKeyPairSync('ml-kem-768'), e = c.encapsulate(kem.publicKey); assert.deepEqual([e.sharedKey.length, e.ciphertext.length], [32, 1088]); assert.ok(e.sharedKey.equals(c.decapsulate(kem.privateKey, e.ciphertext)));
});
