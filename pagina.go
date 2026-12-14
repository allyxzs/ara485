package main

// PaginaHTML: parede de escaninhos de triagem de correio — madeira,
// etiquetas manuscritas, envelopes e carimbo. Offline, sem CDN.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 485 · ArrumaDownloads — triagem</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 26px 18px 40px; color: #f3e2c2;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(0deg, #5a3d24 0 44px, #4a3018 44px 47px, #63452a 47px 92px, #4a3018 92px 95px);
  }
  .placa {
    max-width: 880px; margin: 0 auto 8px; text-align: center;
    background: linear-gradient(180deg, #d9b23a, #b58f1d);
    color: #3a2a10; border: 3px solid #8a6d14; border-radius: 8px;
    padding: 12px 16px 10px; box-shadow: 0 4px 10px rgba(0,0,0,.45), inset 0 1px 0 #ffe9a8;
  }
  .placa h1 { margin: 0; font-size: 30px; letter-spacing: .04em; }
  .placa p { margin: 3px 0 0; font-style: italic; font-size: 15px; }
  .parafuso { display:inline-block; width:9px; height:9px; border-radius:50%;
    background: radial-gradient(circle at 35% 35%, #fff2c0, #8a6d14); vertical-align: middle; margin: 0 10px; }
  .balcao {
    max-width: 880px; margin: 14px auto; background: #f6ead2; color: #4a3018;
    border-radius: 4px; padding: 14px 18px; box-shadow: 0 6px 14px rgba(0,0,0,.4);
    transform: rotate(-.3deg);
  }
  .balcao label { font-size: 14px; }
  .balcao input {
    font-family: "Courier New", monospace; font-size: 14px; padding: 6px 8px;
    border: none; border-bottom: 2px dotted #8a6136; background: transparent; color: #4a3018;
  }
  #pasta { width: 300px; max-width: 90%; }
  .num { width: 64px; }
  button {
    font-family: Georgia, serif; font-weight: bold; cursor: pointer;
    background: #b3392e; color: #fff6e8; border: 2px solid #7e241c; border-radius: 4px;
    padding: 8px 16px; font-size: 15px; box-shadow: 0 3px 0 #7e241c;
  }
  button:active { transform: translateY(2px); box-shadow: 0 1px 0 #7e241c; }
  .aviso { font-size: 13px; font-style: italic; margin: 8px 0 0; }
  .parede {
    max-width: 880px; margin: 18px auto 0; display: grid;
    grid-template-columns: repeat(auto-fit, minmax(196px, 1fr)); gap: 0;
    border: 10px solid #7a5327; outline: 3px solid #4a3018;
    box-shadow: 0 10px 24px rgba(0,0,0,.55);
  }
  .escaninho {
    background: linear-gradient(180deg, #241708, #33200d 78%, #1c1105);
    border: 5px solid #8a6136; min-height: 168px; padding: 10px 10px 12px;
    box-shadow: inset 0 14px 18px rgba(0,0,0,.75), inset 0 -6px 8px rgba(0,0,0,.6);
    position: relative;
  }
  .etiqueta {
    display: inline-block; background: #fbf3dd; color: #4a3018;
    font-family: "Segoe Script", "Bradley Hand", "Comic Sans MS", cursive;
    font-size: 18px; padding: 1px 12px 3px; transform: rotate(-2deg);
    box-shadow: 0 2px 4px rgba(0,0,0,.5); margin-bottom: 10px;
  }
  .escaninho:nth-child(even) .etiqueta { transform: rotate(1.6deg); }
  .envelope {
    background: #f6ead2; color: #5a3d24; font-size: 12.5px;
    font-family: "Courier New", monospace; padding: 7px 8px 6px; margin: 0 0 7px;
    position: relative; box-shadow: 0 2px 5px rgba(0,0,0,.55);
    overflow-wrap: anywhere;
  }
  .envelope::before {
    content: ""; position: absolute; left: 0; right: 0; top: 0; height: 12px;
    background: linear-gradient(180deg, #e8d5ae, #f6ead2);
    clip-path: polygon(0 0, 100% 0, 50% 100%);
  }
  .envelope .destino { display: block; margin-top: 8px; color: #8a5a1e; font-size: 11.5px; }
  .vazio { color: #a98a5f; font-style: italic; font-size: 13px; }
  .rodape { max-width: 880px; margin: 16px auto 0; position: relative; min-height: 64px; }
  #resumo { font-size: 15px; text-shadow: 0 1px 2px #000; max-width: 640px; }
  .carimbo {
    position: absolute; right: 6px; top: -6px; transform: rotate(-8deg);
    border: 3px solid #b3392e; color: #ff8d80; padding: 6px 14px;
    font-weight: bold; letter-spacing: .12em; font-size: 17px; border-radius: 3px;
    background: rgba(179,57,46,.12); text-shadow: none;
  }
  #erro { color: #ffb3ab; font-style: italic; }
</style>
</head>
<body>
  <div class="placa">
    <h1><span class="parafuso"></span>ARA 485 · ArrumaDownloads<span class="parafuso"></span></h1>
    <p>cada download no seu escaninho, sem apagar nada</p>
  </div>

  <div class="balcao">
    <label>pasta a triar <input id="pasta" placeholder="/home/voce/Downloads"></label>
    <label>antigo &gt; <input id="idade" class="num" type="number" value="90" min="0"> dias</label>
    <label>grande ≥ <input id="grande" class="num" type="number" value="500" min="1"> MB</label>
    <button id="triar" type="button">Carimbar plano (dry-run)</button>
    <p class="aviso">A parede só planeja: nada é movido aqui. Aplicar é no terminal,
      com manifesto + <code>--confirmar</code> — e desfazer volta tudo.</p>
    <p id="erro"></p>
  </div>

  <div class="parede" id="parede"></div>

  <div class="rodape">
    <p id="resumo">carregando a triagem de demonstração…</p>
    <div class="carimbo">TRIADO · DRY-RUN</div>
  </div>

<script>
"use strict";
var CATS = ["Documentos","Imagens","Vídeo","Áudio","Pacotes","Programas","Código","Outros"];
function esc(s){return String(s).replace(/[&<>"']/g,function(c){
  return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];});}
function tamanho(n){
  if(n>=1e9)return (n/1e9).toFixed(2).replace(".",",")+" GB";
  if(n>=1e6)return (n/1e6).toFixed(1).replace(".",",")+" MB";
  if(n>=1e3)return (n/1e3).toFixed(1).replace(".",",")+" KB";
  return n+" B";
}
function desenhar(plano){
  var parede=document.getElementById("parede"); parede.innerHTML="";
  CATS.forEach(function(cat){
    var itens=plano.itens.filter(function(i){return i.acao==="mover"&&i.categoria===cat;});
    var div=document.createElement("div"); div.className="escaninho";
    var html='<span class="etiqueta">'+esc(cat)+" · "+itens.length+"</span>";
    if(!itens.length) html+='<p class="vazio">escaninho vazio</p>';
    itens.forEach(function(i){
      html+='<div class="envelope">'+esc(i.de)+
        '<span class="destino">→ '+esc(i.para)+" · "+tamanho(i.tamanho)+"</span></div>";
    });
    div.innerHTML=html; parede.appendChild(div);
  });
  var r=plano.resumo;
  var extras=plano.itens.filter(function(i){return i.acao!=="mover";})
    .map(function(i){return i.de+" ("+i.acao+")";}).join(", ");
  document.getElementById("resumo").textContent=
    plano.raiz+" — "+r.total+" soltos · "+r.mover+" a mover ("+tamanho(r.bytesMover)+") · "+
    r.manter+" manter · "+r.ignorar+" ignorar · "+r.colisoes+" colisão renomeada"+
    (extras?". Fora dos escaninhos: "+extras+".":".");
}
function carregarDemo(){
  fetch("/api/demo").then(function(r){return r.json();}).then(desenhar)
    .catch(function(e){document.getElementById("erro").textContent="erro: "+e;});
}
document.getElementById("triar").addEventListener("click",function(){
  var erro=document.getElementById("erro"); erro.textContent="";
  fetch("/api/scan",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({
      pasta:document.getElementById("pasta").value,
      idadeDias:Number(document.getElementById("idade").value),
      grandeMB:Number(document.getElementById("grande").value)})})
    .then(function(r){return r.json().then(function(j){return {ok:r.ok,j:j};});})
    .then(function(x){
      if(!x.ok){erro.textContent="não deu: "+(x.j.erro||"erro");return;}
      desenhar(x.j);
    })
    .catch(function(e){erro.textContent="erro: "+e;});
});
carregarDemo();
</script>
</body>
</html>
`
