// Roda antes de a entrada ser desenhada: quem já estava dentro não a vê piscar nem baixa as imagens dela.
// Quem decide de verdade é o servidor, pelo cookie; se a sessão acabou, jogo.js traz a entrada de volta.
try { if (localStorage.getItem('vale.dentro') === '1') document.body.classList.remove('fora'); } catch { /* sem armazenamento: a entrada aparece */ }
// Para quem chega, a imagem grande é pedida já; no HTML ela é lazy, para quem está dentro não baixá-la.
if (document.body.classList.contains('fora')) document.head.append(Object.assign(document.createElement('link'), { rel: 'preload', as: 'image', href: '/arte/entrada-vale.webp', fetchPriority: 'high' }));
