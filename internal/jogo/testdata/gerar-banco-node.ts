// Gera os bancos node-*.sqlite deste diretório com o servidor Node/TypeScript, para provar que o Go lê o que ele gravou.
// O código Node saiu do repositório na migração. Para refazer, extraia a versão antiga (com o npm ci dela) e rode com Node 24.15+:
//   git archive dd0a442 | tar -x -C /tmp/node      (main antes da migração; 262ff08 é a versão sem Argon2id, eventos e conquistas)
//   node gerar-banco-node.ts /tmp/node node-dd0a442.sqlite
// Só há contas inventadas: a senha de todas é "senha-de-teste".
import { pathToFileURL } from 'node:url';
import { resolve } from 'node:path';
const [,, raiz, saida] = process.argv, de = (p: string) => pathToFileURL(resolve(raiz, 'src', p)).href;
const { Banco } = await import(de('banco.ts')), { Mundo, TICK } = await import(de('mundo.ts')), { esquemaPlano } = await import(de('plano.ts')), { criarSorteio } = await import(de('mapa.ts'));
const banco = new Banco(saida), mundo = new Mundo(banco, { agora: 1_800_000_000_000, sorte: criarSorteio(7), conquistas: 'contar' });
const plano = (passos: unknown[], extra: object = {}) => esquemaPlano.parse({ nome: 'Rotina', passos, repetir: 0, ...extra });
const avancar = (s: number) => { for (let k = 0; k < s * 20; k++) { mundo.tick(mundo.agora + TICK); mundo.efeitos = []; } };
const certo = (r: { ok: boolean; erro?: string }) => { if (!r.ok) throw new Error(r.erro); };
const [ana, bia, caio] = ['Ana', 'Bia', 'Caio'].map(n => mundo.entrar(banco.criarConta(n, 'senha-de-teste')!)!);
ana.d.ouro = 4321; Object.assign(ana.d.cofre, { madeira_pinho: 250, osso: 7 }); ana.d.equipado.arma = 'espada_cobre'; ana.d.desgaste = { espada_cobre: 42.5 }; ana.d.alforjes = 2; ana.d.frase = 'Olá, "vale"!';
ana.d.grimorio.Lenha = plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 20 }, { acao: 'depositar' }]);
certo(mundo.mercado.encomendar(ana, 'osso', 10, 5));
certo(mundo.iniciarPlano(ana, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 200 }], { guarda: { acima_do_nivel: 5 } }), 'agente'));
certo(mundo.iniciarPlano(bia, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 200 }]), 'humano'));
bia.d.vida = 31.7; avancar(180);
certo(mundo.iniciarPlano(ana, plano([{ acao: 'esperar', segundos: 600 }], { repetir: 1 }), 'humano', true)); avancar(2);
const chefe = mundo.chefes?.[0]; if (chefe) { chefe.danos.set(bia.d.id, chefe.vida); mundo.abater(chefe); if (Number.isInteger(chefe.renasceEm)) throw new Error('o caso do chefe pede horário com fração'); }
caio.d.ouro = 99; mundo.salvarTudo(); banco.db?.exec('VACUUM'); banco.fechar();
console.log(saida, 'agora', mundo.agora, 'falhas', mundo.falhas);
