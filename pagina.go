package main

// Página do ARA 239 — vinho/preto com âmbar, grade do dia e relógio de
// estúdio. Herói: placa NO AR com o programa atual e o relógio.

const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 239 · Rádio Comunitária</title>
<style>
:root{--fundo:#14060a;--vinho:#3d0a18;--vidro:rgba(255,214,150,.07);
--borda:rgba(255,190,90,.25);--texto:#fff6e8;--suave:#d8a97e;--ambar:#ffb347;--vermelho:#ff3b30}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(900px 520px at 15% -10%,#5c1024 0,transparent 60%),
linear-gradient(165deg,#1d0710,#0d0407);min-height:100vh;padding:28px}
.wrap{max-width:1080px;margin:auto}
nav{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:22px}
nav span{padding:7px 16px;border:1px solid var(--borda);border-radius:999px;
background:var(--vidro);font-size:14px;color:var(--suave)}
nav span.ativo{background:var(--ambar);color:#2a1200;font-weight:700}
h1{font-size:30px;margin:0 0 4px}.sub{color:var(--suave);margin:0 0 24px}
.grade{display:grid;grid-template-columns:1.25fr 1fr;gap:18px}
@media(max-width:840px){.grade{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:22px;
padding:24px;backdrop-filter:blur(8px)}
.noar{display:flex;align-items:center;gap:18px}
.placa{background:var(--vermelho);color:#fff;font-weight:900;letter-spacing:2px;
padding:14px 20px;border-radius:14px;font-size:20px;box-shadow:0 0 34px rgba(255,59,48,.55);
animation:pulsa 1.6s infinite}
@keyframes pulsa{50%{box-shadow:0 0 10px rgba(255,59,48,.25)}}
.relogio{font-size:64px;font-weight:800;font-variant-numeric:tabular-nums;color:var(--ambar);line-height:1}
.programa-atual{font-size:26px;font-weight:700;margin-top:16px}
.proximo{color:var(--suave);margin-top:4px}
h2{font-size:16px;letter-spacing:1px;text-transform:uppercase;color:var(--ambar);margin:0 0 14px}
.linha{display:grid;grid-template-columns:118px 1fr auto;gap:12px;align-items:center;
padding:11px 12px;border-radius:14px;font-size:15px}
.linha:nth-child(odd){background:rgba(255,255,255,.035)}
.linha .hora{font-variant-numeric:tabular-nums;color:var(--suave)}
.linha.atual{background:linear-gradient(90deg,rgba(255,59,48,.22),rgba(255,179,71,.12));
outline:1px solid rgba(255,59,48,.5)}
.linha small{display:block;color:var(--suave)}
.estado{font-size:12px;padding:4px 10px;border-radius:999px;border:1px solid var(--borda);color:var(--suave)}
.estado.atual{background:var(--vermelho);color:#fff;border:0;font-weight:800}
.recado{padding:10px 0;border-bottom:1px solid rgba(255,190,90,.14);font-size:15px;line-height:1.5}
.recado small{display:block;color:var(--suave)}
.recado .segurar{color:#ff8b80}
.pilulas{display:flex;gap:10px;flex-wrap:wrap;margin-top:16px}
.pilula{background:rgba(255,255,255,.06);border-radius:14px;padding:10px 14px}
.pilula b{display:block;font-size:21px;color:var(--ambar)}.pilula span{color:var(--suave);font-size:12px}
textarea{width:100%;min-height:110px;background:rgba(0,0,0,.3);color:var(--texto);
border:1px solid var(--borda);border-radius:14px;padding:12px;font:inherit}
button{background:var(--ambar);color:#2a1200;border:0;border-radius:999px;
padding:11px 22px;font-weight:800;cursor:pointer;margin-top:10px}
.nota{color:var(--suave);font-size:13px;line-height:1.6;margin-top:16px}
</style></head><body><div class="wrap">
<nav><span class="ativo">Estúdio</span><span>Grade do dia</span><span>Participação</span><span>127.0.0.1:2390 · local</span></nav>
<h1 id="emissora">…</h1><p class="sub">Programação, locução e participação local — sem sair da sua máquina.</p>
<div class="grade">
<section class="cartao">
<div class="noar"><div class="placa">● NO AR</div><div class="relogio" id="relogio">--:--</div></div>
<div class="programa-atual" id="no-ar"></div>
<div class="proximo" id="proximo"></div>
<div class="pilulas">
<div class="pilula"><b id="horas">–</b><span>horas de programação</span></div>
<div class="pilula"><b id="conflitos">–</b><span>conflitos na grade</span></div>
<div class="pilula"><b id="buracos">–</b><span>buracos na grade</span></div>
</div>
<p class="nota" id="locutores"></p>
<h2 style="margin-top:22px">Recados dos ouvintes (moderados)</h2>
<div id="recados"></div>
</section>
<section class="cartao"><h2>Grade de programação</h2><div id="grade"></div></section>
</div>
<section class="cartao" style="margin-top:18px"><h2>Analisar outra grade (JSON)</h2>
<textarea id="entrada" aria-label="JSON da grade"></textarea>
<button id="analisar">Analisar localmente</button>
<p class="nota" id="ressalva"></p></section>
</div>
<script>
const $=id=>document.getElementById(id);
function mostrar(r){
  $("emissora").textContent=r.emissora;
  $("relogio").textContent=r.agora;
  $("no-ar").textContent=r.no_ar;
  $("proximo").textContent="Próximo: "+r.proximo;
  $("horas").textContent=r.horas_no_ar.toFixed(1)+" h";
  $("conflitos").textContent=r.conflitos.length;
  $("buracos").textContent=r.buracos.length;
  $("locutores").textContent="Minutos por locutor: "+r.minutos_por_locutor.map(
    m=>m.locutor+" "+m.minutos).join(" · ")+
    (r.buracos.length?" · Buracos: "+r.buracos.join("; "):"");
  $("grade").innerHTML=r.grade.map(p=>
    '<div class="linha'+(p.estado==="no ar"?" atual":"")+'"><span class="hora">'+
    p.inicio+"–"+p.fim+"</span><div><b>"+p.nome+"</b><small>"+p.locutor+" · "+
    p.minutos+" min"+(p.participacao?" · participação":"")+"</small></div>"+
    '<span class="estado'+(p.estado==="no ar"?" atual":"")+'">'+p.estado+"</span></div>").join("");
  $("recados").innerHTML=r.recados.map(rec=>
    '<div class="recado"><b>'+rec.ouvinte+":</b> "+rec.texto+
    (rec.liberado?"<small>liberado para ler no ar</small>":
      '<small class="segurar">segurar: '+rec.alertas.join("; ")+"</small>")+"</div>").join("");
  $("ressalva").textContent=r.ressalva;
}
fetch("/api/demo").then(r=>r.json()).then(mostrar);
$("analisar").onclick=async()=>{
  try{const r=await fetch("/api/analisar",{method:"POST",
    headers:{"Content-Type":"application/json"},body:$("entrada").value});
    mostrar(await r.json());}catch(e){$("ressalva").textContent="JSON inválido: "+e;}
};
</script></body></html>
`
