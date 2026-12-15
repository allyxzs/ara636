package main

// Página-objeto: um telefone de disco preto de baquelite sobre a
// escrivaninha, com o fichário rotativo (rolodex) de contatos ao
// lado. Girar o disco registra a ligação; o resultado entra como
// fichas novas no fichário. Sem CDN, sem fonte externa — só CSS/JS
// embutidos, servidos de 127.0.0.1.

const textoDemoPagina = `Contato: Marina Duarte
Empresa: Padaria Trigo Real
Telefone: +55 11 98765-4321
Data: 2026-12-15
Canal: telefone
Consentimento: sim
[00:00] Você: Bom dia, Marina. Posso gravar a ligação para registrar no CRM?
[00:08] Marina: Bom dia! Pode sim, obrigada pelo retorno rápido. A proposta nova ficou ótima para a padaria.
[00:40] Marina: Só fiquei preocupada com o prazo de entrega do forno, porque o atraso da semana passada nos deixou sem pão no sábado.
[01:15] Você: Entendo. Eu confirmo a entrega até sexta e vou enviar o contrato revisado amanhã, com o desconto combinado.
[02:00] Marina: Perfeito. Por favor, me manda também o boleto da primeira parcela quando enviar o contrato.
[02:30] Você: Combinado. Vou agendar a visita de instalação para o dia 22 e te ligo em 2 dias para confirmar o horário.
[03:30] Marina: Excelente, estou satisfeita com o atendimento. Pode deixar que eu assino o contrato assim que chegar.`

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 636 · Ponte de Voz — telefone de baquelite</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif;
    background: #241a12 radial-gradient(ellipse at 50% 0%, #3a2a1a 0%, #241a12 70%);
    color:#e8dcc0; min-height:100vh; }
  header { text-align:center; padding:26px 16px 4px; }
  header h1 { margin:0; font-size:30px; letter-spacing:.5px; }
  header p { margin:6px 0 0; color:#b8a888; font-style:italic; }
  .escrivaninha { display:flex; gap:34px; justify-content:center; align-items:flex-start;
    flex-wrap:wrap; padding:26px 20px 40px; max-width:1180px; margin:0 auto; }

  /* ---- telefone de baquelite ---- */
  .telefone { width:340px; text-align:center; }
  .monofone { width:300px; height:64px; margin:0 auto -18px; position:relative; z-index:2;
    background:linear-gradient(#3d3d40,#141416 55%,#26262a);
    border-radius:34px 34px 20px 20px; box-shadow:0 10px 22px rgba(0,0,0,.65), inset 0 2px 3px #5a5a60; }
  .monofone::before,.monofone::after { content:""; position:absolute; top:14px; width:64px; height:56px;
    background:radial-gradient(circle at 50% 38%, #4a4a50, #101012 72%);
    border-radius:50%; box-shadow:inset 0 3px 8px #000, 0 4px 8px rgba(0,0,0,.5); }
  .monofone::before{left:2px} .monofone::after{right:2px}
  .base { background:linear-gradient(160deg,#333338,#101012 60%,#1d1d21);
    border-radius:26px 26px 18px 18px; padding:34px 22px 22px;
    box-shadow:0 22px 40px rgba(0,0,0,.7), inset 0 2px 3px #55555c; }
  .disco { width:218px; height:218px; margin:0 auto; border-radius:50%; position:relative;
    background:radial-gradient(circle, #2b2b30 0 34%, #17171a 35% 100%);
    border:3px solid #45454d; box-shadow:inset 0 4px 14px #000, 0 6px 16px rgba(0,0,0,.6);
    transition:transform 1.1s cubic-bezier(.2,.7,.3,1); cursor:pointer; }
  .disco .furo { position:absolute; width:38px; height:38px; border-radius:50%;
    background:radial-gradient(circle at 42% 38%, #0a0a0b, #000);
    border:2px solid #5c5c64; color:#e8dcc0; font-size:16px; line-height:34px; text-align:center;
    transform:translate(-50%,-50%); }
  .disco .centro { position:absolute; inset:38%; border-radius:50%;
    background:#e8dcc0; color:#241a12; display:flex; align-items:center; justify-content:center;
    text-align:center; font-size:12px; line-height:1.25; padding:6px;
    box-shadow:inset 0 0 0 3px #c9a227; }
  .batente { width:14px; height:52px; background:linear-gradient(#c9a227,#8a6d14);
    border-radius:6px; margin:-96px 18px 44px auto; transform:rotate(24deg);
    box-shadow:2px 3px 6px rgba(0,0,0,.6); position:relative; z-index:3; }
  .placa { margin-top:14px; color:#c9a227; letter-spacing:2px; font-size:13px; }
  .fio { color:#8a7a5c; font-size:22px; letter-spacing:6px; margin-top:6px; }

  /* ---- bloco de recados (transcrição) ---- */
  .recados { width:400px; background:#efe3c2; color:#33270f; border-radius:4px;
    padding:20px 22px; transform:rotate(-.6deg);
    box-shadow:0 18px 34px rgba(0,0,0,.55);
    background-image:repeating-linear-gradient(#efe3c2 0 27px, #d9c69a 27px 28px); }
  .recados h2 { margin:0 0 4px; font-size:19px; }
  .recados p { margin:0 0 10px; font-size:13.5px; color:#6b5726; }
  .recados textarea { width:100%; height:262px; border:1px solid #b8a06a; border-radius:3px;
    background:rgba(255,252,240,.75); font-family:"Courier New",monospace; font-size:12.5px;
    line-height:1.5; padding:10px; color:#33270f; resize:vertical; }
  .girar { margin-top:12px; width:100%; padding:12px; font-family:Georgia,serif; font-size:16px;
    background:#17171a; color:#e8dcc0; border:2px solid #c9a227; border-radius:24px; cursor:pointer; }
  .girar:hover { background:#26262c; }
  .erro { color:#7a2e22; font-weight:bold; min-height:20px; margin-top:8px; font-size:14px; }

  /* ---- fichário rotativo ---- */
  .fichario { width:330px; }
  .fichario h2 { text-align:center; margin:0 0 12px; font-size:19px; color:#e8dcc0; }
  .tambor { perspective:900px; }
  .ficha { background:#f4ecd4; color:#33270f; border-radius:6px; padding:14px 18px 12px;
    margin:0 auto 14px; width:310px; box-shadow:0 12px 24px rgba(0,0,0,.5);
    border-top:10px solid #7a2e22; transform:rotateX(4deg); }
  .ficha:nth-child(even){ border-top-color:#3e6b3a; transform:rotateX(-3deg) rotate(.5deg); }
  .ficha h3 { margin:0 0 6px; font-size:16px; }
  .ficha p, .ficha li { font-size:13.5px; line-height:1.45; }
  .ficha ul { margin:4px 0; padding-left:18px; }
  .ficha .selo { display:inline-block; border:2px solid #3e6b3a; color:#3e6b3a;
    border-radius:4px; padding:1px 8px; font-size:12px; transform:rotate(-3deg); font-weight:bold; }
  .ficha .selo.neg { border-color:#7a2e22; color:#7a2e22; }
  .eixo { text-align:center; color:#c9a227; font-size:20px; letter-spacing:10px; }
  footer { text-align:center; color:#8a7a5c; font-size:13px; padding:0 20px 34px; }
</style>
</head>
<body>
<header>
  <h1>ARA 636 · Ponte de Voz</h1>
  <p>Ligações transcritas e registradas no CRM — o disco gira, a ficha entra no fichário.</p>
</header>
<div class="escrivaninha">

  <section class="telefone" aria-label="Telefone de disco de baquelite">
    <div class="monofone"></div>
    <div class="base">
      <div class="disco" id="disco" title="Clique para girar o disco e registrar">
        <div class="centro">PONTE<br>DE VOZ<br>636</div>
      </div>
      <div class="batente"></div>
      <div class="placa">BAQUELITE · 127.0.0.1:6360</div>
      <div class="fio">∿∿∿∿∿∿</div>
    </div>
  </section>

  <section class="recados">
    <h2>Bloco de recados — a transcrição</h2>
    <p>Cole a transcrição local (com <em>Consentimento: sim</em>). Este agente
    não grava nem transcreve áudio: ele lê o que já existe na sua máquina.</p>
    <textarea id="transcricao" spellcheck="false">` + textoDemoPagina + `</textarea>
    <button class="girar" id="registrar">☎ Girar o disco e registrar no CRM</button>
    <div class="erro" id="erro"></div>
  </section>

  <section class="fichario">
    <h2>Fichário rotativo de contatos</h2>
    <div class="eixo">— ● —</div>
    <div class="tambor" id="fichas">
      <article class="ficha"><h3>Marina Duarte</h3>
      <p>Padaria Trigo Real · ficha de exemplo.<br>
      Gire o disco para gerar o registro da ligação ao lado.</p></article>
    </div>
  </section>
</div>
<footer>Tudo local e privado: nada sai de 127.0.0.1. Sentimento é contagem de léxico,
não leitura de mente. Segredos citados na conversa são mascarados na ficha.</footer>
<script>
const disco = document.getElementById('disco');
const digitos = '1234567890';
for (let i = 0; i < 10; i++) {
  const ang = (-210 + i * 28) * Math.PI / 180;
  const furo = document.createElement('div');
  furo.className = 'furo';
  furo.textContent = digitos[i];
  furo.style.left = (50 + 39 * Math.cos(ang)) + '%';
  furo.style.top = (50 + 39 * Math.sin(ang)) + '%';
  disco.appendChild(furo);
}
let giro = 0;
function esc(s){ const d=document.createElement('div'); d.textContent=s; return d.innerHTML; }
async function registrar() {
  giro += 300;
  disco.style.transform = 'rotate(' + giro + 'deg)';
  const erro = document.getElementById('erro');
  erro.textContent = '';
  try {
    const resp = await fetch('/api/registrar', {
      method: 'POST', headers: {'Content-Type':'application/json'},
      body: JSON.stringify({texto: document.getElementById('transcricao').value})
    });
    const dados = await resp.json();
    if (!resp.ok) { erro.textContent = dados.erro || 'não deu para registrar'; return; }
    const r = dados.registro;
    const lista = (itens, f) => itens.length
      ? '<ul>' + itens.map(f).join('') + '</ul>' : '<p>— nenhum —</p>';
    document.getElementById('fichas').innerHTML =
      '<article class="ficha"><h3>' + esc(r.contato.nome) +
      (r.contato.empresa ? ' · ' + esc(r.contato.empresa) : '') + '</h3>' +
      '<p>' + esc(r.data) + ' · tel. ' + esc(r.contato.telefone || '—') + '</p>' +
      '<span class="selo' + (r.sentimento.rotulo === 'negativo' ? ' neg' : '') + '">sentimento ' +
      esc(r.sentimento.rotulo) + ' (' + (r.sentimento.pontuacao >= 0 ? '+' : '') + r.sentimento.pontuacao + ')</span>' +
      '<p>' + esc(r.resumo) + '</p></article>' +
      '<article class="ficha"><h3>Compromissos</h3>' +
      lista(r.compromissos, c => '<li><strong>' + esc(c.quem) + ':</strong> ' + esc(c.o_que) +
        (c.prazo ? ' <em>[até ' + esc(c.prazo) + ']</em>' : '') + '</li>') + '</article>' +
      '<article class="ficha"><h3>Itens de ação</h3>' +
      lista(r.itens_de_acao, a => '<li><strong>' + esc(a.responsavel) + ':</strong> ' + esc(a.o_que) +
        (a.prazo ? ' <em>[até ' + esc(a.prazo) + ']</em>' : '') + '</li>') +
      '<p><strong>Follow-up:</strong> ' + esc(r.follow_up.data) + ' — ' + esc(r.follow_up.motivo) + '</p></article>';
  } catch (e) {
    erro.textContent = 'a linha caiu: ' + e.message;
  }
}
document.getElementById('registrar').addEventListener('click', registrar);
disco.addEventListener('click', registrar);
</script>
</body>
</html>
`
}
