package main

// Balança de tribunal: coluna central, travessão que inclina conforme a
// pontuação, prato dos valores (esquerda) e prato dos riscos (direita),
// base de madeira com placa gravada. Sem fonte externa, sem CDN.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 912 — Ética &amp; Alinhamento</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3a2c18;
 background:radial-gradient(ellipse at 50% 30%,#f3e8cf 0,#e7d7b4 55%,#d9c294 100%);min-height:100vh}
.sala{max-width:980px;margin:0 auto;padding:26px 18px 40px}
.placa{text-align:center}
.placa h1{font-size:30px;letter-spacing:2px;margin:0;text-transform:uppercase}
.placa p{margin:6px 0 0;font-style:italic;color:#6b5836}
.aviso{max-width:760px;margin:16px auto 0;text-align:center;font-size:14px;
 border:1px solid #a98d55;background:rgba(255,250,235,.65);padding:9px 14px;border-radius:3px}
.balanca{position:relative;height:360px;margin-top:8px}
.coluna{position:absolute;left:50%;top:52px;width:16px;height:238px;transform:translateX(-50%);
 background:linear-gradient(90deg,#8a6a2f,#d9b45c 45%,#8a6a2f);border-radius:6px}
.capitel{position:absolute;left:50%;top:30px;width:44px;height:44px;transform:translateX(-50%);
 border-radius:50%;background:radial-gradient(circle at 35% 32%,#f2d98c,#b98f36 70%);border:2px solid #8a6a2f;z-index:3}
.travessao{position:absolute;left:8%;right:8%;top:66px;height:10px;border-radius:5px;
 background:linear-gradient(180deg,#e3c26e,#9a7830);transform-origin:50% 50%;
 transition:transform .8s cubic-bezier(.34,1.4,.64,1);z-index:2}
.prato{position:absolute;top:0;width:230px;text-align:center}
.prato.esq{left:-8px}.prato.dir{right:-8px}
.cordas{width:150px;height:74px;margin:0 auto;
 background:linear-gradient(72deg,transparent 49.4%,#7a6228 49.4%,#7a6228 50.6%,transparent 50.6%),
            linear-gradient(-72deg,transparent 49.4%,#7a6228 49.4%,#7a6228 50.6%,transparent 50.6%)}
.disco{height:34px;border-radius:50%;background:radial-gradient(ellipse at 50% 30%,#f0d488,#b98f36 75%);
 border:2px solid #8a6a2f;box-shadow:0 8px 14px rgba(58,44,24,.35);
 display:flex;align-items:center;justify-content:center;font-weight:bold;font-size:15px;padding:0 10px}
.lista{margin-top:10px;font-size:13.5px;line-height:1.55;background:rgba(255,250,235,.72);
 border:1px solid #c9ae72;border-radius:3px;padding:8px 10px;min-height:74px;text-align:left}
.base{position:absolute;left:50%;bottom:6px;transform:translateX(-50%);width:430px;max-width:92%;
 background:linear-gradient(180deg,#7b5230,#5d3c20);color:#f3e3ba;border-radius:6px 6px 10px 10px;
 padding:12px 16px;text-align:center;box-shadow:0 10px 22px rgba(58,44,24,.4)}
.base .veredito{font-size:21px;letter-spacing:1px;text-transform:uppercase}
.base .pontos{font-size:14px;opacity:.92}
.mesa{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:10px}
@media(max-width:760px){.mesa{grid-template-columns:1fr}.prato{width:180px}}
.folha{background:#fffaf0;border:1px solid #c9ae72;border-radius:3px;padding:16px 18px;
 box-shadow:0 4px 12px rgba(58,44,24,.18)}
.folha h2{margin:0 0 10px;font-size:17px;letter-spacing:1px;text-transform:uppercase}
button{font-family:inherit;cursor:pointer;background:#6d4c22;color:#f7ecd2;border:1px solid #4e3515;
 border-radius:3px;padding:7px 13px;margin:0 6px 8px 0;font-size:14px}
button:hover{background:#85602c}
label{display:flex;justify-content:space-between;align-items:center;gap:10px;font-size:14.5px;margin:7px 0}
input[type=range]{flex:1;accent-color:#8a6a2f}
input[type=text]{width:100%;font-family:inherit;font-size:15px;padding:7px;border:1px solid #c9ae72;
 background:#fffdf6;border-radius:3px;margin-bottom:8px}
.flag{display:block;font-size:14px;margin:5px 0}
.flag input{accent-color:#8a6a2f}
#detalhes{white-space:pre-wrap;font-size:13.5px;line-height:1.6}
.rodape{text-align:center;color:#6b5836;font-style:italic;margin-top:22px;font-size:13.5px}
</style></head><body>
<div class="sala">
 <div class="placa"><h1>⚖ Ética &amp; Alinhamento</h1>
 <p>ARA 912 · balança de valores e riscos · local e privado, em 127.0.0.1:9120</p></div>
 <p class="aviso">Esta balança <b>não julga moralmente</b>: ela aplica regras e limites
 explícitos que você declara (pesos, limites duros e vetos) aos impactos que você estima.
 O veredito é tão bom quanto essas declarações.</p>

 <div class="balanca">
  <div class="coluna"></div><div class="capitel"></div>
  <div class="travessao" id="travessao">
   <div class="prato esq"><div class="cordas"></div><div class="disco">Valores</div>
    <div class="lista" id="prato-valores">—</div></div>
   <div class="prato dir"><div class="cordas"></div><div class="disco">Riscos</div>
    <div class="lista" id="prato-riscos">—</div></div>
  </div>
  <div class="base"><div class="veredito" id="veredito">aguardando decisão</div>
   <div class="pontos" id="pontos">escolha um caso da pauta ou monte o seu</div></div>
 </div>

 <div class="mesa">
  <section class="folha"><h2>Pauta da demo</h2><div id="pauta"></div>
   <h2 style="margin-top:14px">Ata da avaliação</h2><div id="detalhes">—</div></section>
  <section class="folha"><h2>Monte sua decisão</h2>
   <input type="text" id="titulo" value="Minha decisão">
   <div id="sliders"></div>
   <div id="flags"></div>
   <button id="pesar">Pesar na balança</button>
  </section>
 </div>
 <p class="rodape">Limites duros e vetos não são compensáveis por benefícios em outros valores.
 Conflito forte ou pontuação entre −5 e +5 manda o caso para revisão humana.</p>
</div>
<script>
const VALORES=[["privacidade",3,-2],["seguranca",3,-2],["autonomia",2,-3],
 ["transparencia",2,-1],["justica",2,-2],["beneficencia",1,-3]];
const VETOS=["enganar-usuario","coletar-sem-consentimento","discriminar-grupo",
 "vazar-dados","coagir-usuario","ocultar-risco-grave"];
let demo=null;
function mostrar(decisao,av){
 const ang=Math.max(-11,Math.min(11,-av.pontuacao/65*11));
 document.getElementById("travessao").style.transform="rotate("+ang+"deg)";
 const bons=[],maus=[];
 for(const[nome]of VALORES){const i=decisao.impactos[nome]||0;
  if(i>0)bons.push(nome+" +"+i); if(i<0)maus.push(nome+" "+i);}
 document.getElementById("prato-valores").innerHTML=bons.join("<br>")||"nenhum benefício estimado";
 document.getElementById("prato-riscos").innerHTML=
   (maus.concat(av.violacoes.map(v=>"✗ "+v)).join("<br>"))||"nenhum risco estimado";
 document.getElementById("veredito").textContent=av.veredito.replaceAll("-"," ");
 document.getElementById("pontos").textContent=decisao.titulo+" · pontuação "+
   (av.pontuacao>0?"+":"")+av.pontuacao+" de "+av.maximo;
 document.getElementById("detalhes").textContent=
   av.detalhes.join("\n")+(av.conflitos.length?"\nConflitos fortes: "+
   av.conflitos.map(c=>c.valor_a+" "+c.impacto_a+" × "+c.valor_b+" "+c.impacto_b).join("; "):"");
}
async function pesar(decisao){
 const r=await fetch("/api/avaliar",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify(decisao)});
 mostrar(decisao,await r.json());
}
const sliders=document.getElementById("sliders");
for(const[nome,peso,limite]of VALORES){
 const l=document.createElement("label");
 l.innerHTML="<span>"+nome+" (peso "+peso+", limite "+limite+")</span>";
 const s=document.createElement("input");s.type="range";s.min=-5;s.max=5;s.value=0;s.id="imp-"+nome;
 const v=document.createElement("b");v.textContent="0";
 s.oninput=()=>v.textContent=s.value;l.append(s,v);sliders.append(l);
}
const flags=document.getElementById("flags");
for(const f of VETOS){
 const l=document.createElement("label");l.className="flag";
 l.innerHTML="<input type=checkbox id='flag-"+f+"'> veto: "+f;flags.append(l);
}
document.getElementById("pesar").onclick=()=>{
 const impactos={};for(const[nome]of VALORES)impactos[nome]=+document.getElementById("imp-"+nome).value;
 pesar({titulo:document.getElementById("titulo").value||"Decisão sem título",
  impactos,flags:VETOS.filter(f=>document.getElementById("flag-"+f).checked)});
};
fetch("/api/demo").then(r=>r.json()).then(d=>{
 demo=d;const pauta=document.getElementById("pauta");
 d.decisoes.forEach((dec,i)=>{
  const b=document.createElement("button");b.textContent=(i+1)+". "+dec.titulo;
  b.onclick=()=>mostrar(dec,d.avaliacoes[i]);pauta.append(b);
 });
 mostrar(d.decisoes[0],d.avaliacoes[0]);
});
</script></body></html>
`
