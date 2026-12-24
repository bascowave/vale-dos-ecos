// Quem pode entrar e por onde: cookie da sessão, origem dos pedidos e limite de tentativas.
import type { IncomingMessage } from 'node:http';

const LOOPBACK = new Set(['localhost', '127.0.0.1', '[::1]']), DEZ_MIN = 600_000;

/** Contador por chave numa janela de tempo. */
export class Limitador {
  private readonly contas = new Map<string, { n: number; em: number }>();
  private readonly janela: number; private readonly agora: () => number;
  constructor(janela = DEZ_MIN, agora: () => number = Date.now) { this.janela = janela; this.agora = agora; setInterval(() => this.limpar(), 60_000).unref(); }
  limpar() { for (const [k, v] of this.contas) if (this.agora() - v.em >= this.janela) this.contas.delete(k); }
  /** Conta mais uma e diz se passou do limite. */
  excedeu(chave: string, limite: number) {
    let t = this.contas.get(chave); if (!t || this.agora() - t.em >= this.janela) this.contas.set(chave, t = { n: 0, em: this.agora() }); return ++t.n > limite;
  }
  esquecer(chave: string) { this.contas.delete(chave); }
}

/** Quem tem IPv6 costuma ter um bloco /64 inteiro: contar por endereço não limitaria nada. */
export function redeDoIp(ip: string): string {
  const v4 = /^(?:::ffff:)?(\d+\.\d+\.\d+\.\d+)$/i.exec(ip)?.[1]; if (v4 || !ip.includes(':')) return v4 ?? ip;
  const [a, b] = ip.toLowerCase().split('%')[0].split('::'), ini = a ? a.split(':') : [], fim = b ? b.split(':') : [];
  return [...ini, ...(b === undefined ? [] : Array(Math.max(0, 8 - ini.length - fim.length)).fill('0')), ...fim].slice(0, 4).map(g => g.replace(/^0+(?=.)/, '')).join(':') + '::/64';
}
export function ipDe(req: IncomingMessage, atrasDeProxy: boolean) {
  return redeDoIp((atrasDeProxy && String(req.headers['x-forwarded-for'] ?? '').split(',').at(-1)?.trim()) || req.socket.remoteAddress || '?');
}

const hostDe = (req: IncomingMessage) => { try { return new URL('http://' + req.headers.host).hostname; } catch { return ''; } };

/** O cookie da sessão. Fora da própria máquina ele só existe em https, e o prefixo __Host- impede que outro subdomínio o troque. */
export class Cookies {
  private readonly porta: number; private readonly httpNaRede: boolean;
  constructor(porta: number, httpNaRede = false) { this.porta = porta; this.httpNaRede = httpNaRede; }
  private aberto(req: IncomingMessage) { return this.httpNaRede || LOOPBACK.has(hostDe(req)); }
  // Em localhost os cookies valem para todas as portas: sem a porta no nome, dois servidores na mesma máquina trocariam de sessão.
  private nome(req: IncomingMessage) { return this.aberto(req) ? `vale_${this.porta}` : '__Host-vale'; }
  ler(req: IncomingMessage): string | null {
    const nome = this.nome(req) + '=', achados = (req.headers.cookie ?? '').split(';').map(c => c.trim()).filter(c => c.startsWith(nome));
    return achados.length === 1 ? /^[\w-]{43}$/.exec(achados[0].slice(nome.length))?.[0] ?? null : null;
  }
  escrever(req: IncomingMessage, token: string, segundos: number) { return `${this.nome(req)}=${token}; Path=/; Max-Age=${segundos}; HttpOnly; SameSite=Strict${this.aberto(req) ? '' : '; Secure'}`; }
  apagar(req: IncomingMessage) { return this.escrever(req, '', 0); }

  /** De onde veio o pedido: 'nenhuma' é um programa sem navegador, que não carrega cookie de ninguém. */
  origem(req: IncomingMessage, publica: string | null): 'propria' | 'nenhuma' | 'sem_https' | 'outra' {
    const o = req.headers.origin; if (o === undefined) return req.headers['sec-fetch-site'] ? 'outra' : 'nenhuma';
    if (publica && o === publica) return 'propria';
    let u: URL; try { u = new URL(o); } catch { return 'outra'; }
    if (u.host !== req.headers.host || !/^https?:$/.test(u.protocol)) return 'outra';
    return u.protocol === 'https:' || this.aberto(req) ? 'propria' : 'sem_https';
  }
}

// As que qualquer lista de senhas vazadas tenta primeiro, entre as de 8 letras ou mais.
const COMUNS = new Set('12345678 123456789 1234567890 0123456789 87654321 987654321 11111111 00000000 12341234 11223344 123123123 1q2w3e4r 1q2w3e4r5t 1qaz2wsx qwertyui qwertyuiop qwerty123 asdfghjk asdfghjkl zxcvbnm1 password password1 password123 passw0rd iloveyou princess football baseball sunshine superman starwars trustno1 whatever letmein1 welcome1 admin123 abcd1234 abc12345 abcdefgh senha123 senha1234 senha12345 minhasenha mudar123 brasil123 flamengo corinthians palmeiras saopaulo valedosecos'.split(' '));
/** Por que esta senha não serve para uma conta nova, ou null. Quem já tem conta não passa por aqui. */
export function senhaRuim(senha: string, nome: string): string | null {
  if ([...senha].length < 8) return 'A senha precisa ter pelo menos 8 caracteres.';
  const s = senha.toLowerCase(), n = nome.toLowerCase(), resto = s.replaceAll(n, '');
  if (COMUNS.has(s) || new Set(s).size < 3) return 'Essa senha é das primeiras que alguém tentaria. Escolha outra; uma frase curta funciona bem.';
  return s.includes(n) && /^\W*\d{0,4}\W*$/.test(resto) ? 'A senha não pode ser o próprio nome. Escolha outra; uma frase curta funciona bem.' : null;
}
