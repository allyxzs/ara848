// UI-objeto do ARA 848: mesa de restaurador — foto antiga sob a lupa,
// pincéis e frascos ao lado, ficha de conservação em papel pautado e
// controle deslizante de antes/depois sobre a própria foto.
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 848 · Restauração de Fotos — mesa do restaurador</title>
<style>
*{box-sizing:border-box}body{margin:0;color:#3a2a1a;
font-family:Georgia,"Times New Roman",serif;padding:22px;
background:repeating-linear-gradient(90deg,#6a4a2e 0 90px,#63452a 90px 180px)}
.mesa{max-width:1040px;margin:0 auto}
.placa{display:flex;justify-content:space-between;align-items:baseline;color:#f2e3c2}
.placa h1{margin:0;font-size:27px}.placa span{font-style:italic;color:#d8c8a8;font-size:14px}
.bancada{display:grid;grid-template-columns:1.55fr 1fr;gap:22px;margin-top:18px}
.foto-moldura{background:#efe6d0;padding:16px 16px 44px;border-radius:3px;position:relative;
box-shadow:0 16px 34px #0009;transform:rotate(-.6deg)}
.foto-moldura .legenda{position:absolute;left:0;right:0;bottom:10px;text-align:center;
font-style:italic;color:#6a5638}
.palco{position:relative;overflow:hidden;border:1px solid #c9b896;background:#241a12}
.palco svg{display:block;width:100%;height:auto}
.lupa{position:absolute;width:150px;height:150px;border-radius:50%;pointer-events:none;
border:7px solid #8a6a3a;box-shadow:0 10px 22px #000a,inset 0 0 30px #fff3;
background:radial-gradient(circle at 35% 30%,#ffffff38,transparent 55%)}
.lupa::after{content:"";position:absolute;right:-44px;bottom:-34px;width:58px;height:13px;
background:linear-gradient(180deg,#a8763e,#6a4a2e);border-radius:7px;transform:rotate(42deg)}
.deslize{margin-top:14px;display:flex;gap:12px;align-items:center;color:#f2e3c2}
.deslize input{flex:1;accent-color:#ffd27a}
.ficha{background:repeating-linear-gradient(#f7efda 0 27px,#e3d5b4 27px 28px);
border-radius:3px;padding:18px 20px;box-shadow:0 14px 30px #0008;transform:rotate(.5deg);
font-size:15px;line-height:28px}
.ficha h2{margin:0 0 6px;font-size:19px;color:#5a3d22}
.ficha .nota{font-size:30px;color:#7a4a1e;font-weight:bold}
.ficha ol{margin:6px 0;padding-left:22px}
.ficha li{margin-bottom:2px}
.ferramentas{display:flex;gap:16px;align-items:flex-end;margin-top:18px;color:#f2e3c2}
.pincel{width:9px;height:92px;border-radius:5px;position:relative;
background:linear-gradient(180deg,#c9a86a,#8a6a3a)}
.pincel::before{content:"";position:absolute;top:-22px;left:-3px;border:7px solid transparent;
border-bottom:18px solid #4a3421}
.frasco{width:38px;height:56px;border-radius:6px 6px 9px 9px;position:relative;
background:linear-gradient(180deg,#d8e4e0aa,#9ab8ae88);border:2px solid #e8f0ec66}
.frasco::before{content:"";position:absolute;top:-13px;left:9px;width:16px;height:12px;
background:#3a2a1a;border-radius:3px}
.frasco span{position:absolute;left:3px;right:3px;top:16px;background:#f7efda;color:#5a3d22;
font-size:9px;text-align:center;padding:2px 0;font-family:sans-serif}
button{background:#f2e3c2;color:#5a3d22;border:2px solid #8a6a3a;border-radius:8px;
padding:10px 18px;font:inherit;font-weight:bold;cursor:pointer;box-shadow:0 4px 0 #4a3421}
button:active{transform:translateY(3px);box-shadow:0 1px 0 #4a3421}
.rodape{margin-top:14px;color:#d8c8a8;font-style:italic;font-size:14px}
@media(max-width:820px){.bancada{grid-template-columns:1fr}}
</style></head><body>
<div class="mesa">
 <div class="placa"><h1>Mesa do Restaurador · ARA 848</h1>
 <span>127.0.0.1:8480 · o original nunca é tocado</span></div>
 <div class="bancada">
  <div>
   <div class="foto-moldura">
    <div class="palco" id="palco">revelando…<div class="lupa" id="lupa"></div></div>
    <div class="legenda" id="legenda">família no quintal, 1962</div>
   </div>
   <div class="deslize"><span>antes</span>
    <input id="corte" type="range" min="0" max="100" value="50"><span>depois</span></div>
   <div class="ferramentas">
    <div class="pincel"></div><div class="pincel" style="height:74px"></div>
    <div class="frasco"><span>água dest.</span></div>
    <div class="frasco"><span>álcool 70</span></div>
    <button id="reanalisar">REFAZER A FICHA</button>
   </div>
  </div>
  <div class="ficha" id="ficha">preenchendo a ficha de conservação…</div>
 </div>
 <div class="rodape">Passe o mouse sobre a foto: a lupa segue. O plano completo também
 sai pela CLI: <code>ara848 restaurar exemplo/foto-demo.json --svg antes-depois.svg</code></div>
</div>
<script>
const $=id=>document.getElementById(id);
async function carregar(){
  const d=await (await fetch("/api/demo")).json();
  $("palco").innerHTML=d.antes_depois_svg+'<div class="lupa" id="lupa"></div>';
  aplicarCorte();
  const a=d.analise;
  $("ficha").innerHTML="<h2>Ficha de conservação</h2>"+
   "<b>"+d.foto.titulo+"</b> ("+d.foto.ano+") · "+d.foto.largura_cm+"×"+d.foto.altura_cm+" cm<br>"+
   "danos: "+d.foto.danos.length+" · área afetada "+a.area_afetada_pct+"% · gravidade média "+a.gravidade_media+"<br>"+
   "recuperabilidade <span class='nota'>"+a.recuperabilidade+"/100</span><br><i>"+a.veredito+"</i><br>"+
   "tempo estimado: <b>"+Math.round(a.tempo_total_min)+" min</b><ol>"+
   a.plano.map(e=>"<li>"+e.nome+" ("+Math.round(e.minutos)+" min)</li>").join("")+"</ol>"+
   a.avisos.map(x=>"⚠ "+x).join("<br>");
}
function aplicarCorte(){
  const svg=document.querySelector("#palco svg"); if(!svg)return;
  const v=+$("corte").value; // 0=antes inteiro, 100=depois inteiro
  svg.setAttribute("viewBox",(336*v/100)+" 0 320 268");
}
$("corte").addEventListener("input",aplicarCorte);
$("reanalisar").addEventListener("click",carregar);
document.addEventListener("mousemove",e=>{
  const palco=$("palco"),lupa=$("lupa"); if(!lupa)return;
  const r=palco.getBoundingClientRect();
  lupa.style.left=(e.clientX-r.left-75)+"px";
  lupa.style.top=(e.clientY-r.top-75)+"px";
});
carregar();
</script></body></html>
`
