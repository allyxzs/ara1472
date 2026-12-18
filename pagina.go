package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1472 — Variable Star Observer</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:ui-rounded,system-ui,sans-serif;color:#fef3c7;background:
 radial-gradient(900px 480px at 12% -10%,rgba(253,230,138,.20),transparent),
 radial-gradient(760px 520px at 112% 112%,rgba(180,83,9,.28),transparent),#100c06}
.wrap{max-width:1160px;margin:auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,251,235,.07);border:1px solid rgba(253,230,138,.30);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fde68a,#f59e0b);color:#451a03}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;letter-spacing:-.02em}
.sub{color:#e7c98a;max-width:760px;line-height:1.55;margin:0}
/* the hero: a dark ruled observing notebook with spiral holes + margin */
.notebook{position:relative;margin-top:24px;border-radius:10px 28px 28px 10px;padding:26px 26px 22px 84px;
 background:repeating-linear-gradient(180deg,transparent 0 29px,rgba(253,230,138,.13) 29px 30px),
 linear-gradient(160deg,rgba(255,251,235,.10),rgba(255,251,235,.03)),#171106;
 border:1px solid rgba(253,230,138,.35);box-shadow:0 30px 70px rgba(0,0,0,.55)}
.notebook:before{content:"";position:absolute;top:0;bottom:0;left:58px;width:2px;background:rgba(248,113,113,.55)}
.holes{position:absolute;left:18px;top:24px;bottom:24px;display:flex;flex-direction:column;justify-content:space-between}
.holes i{width:20px;height:20px;border-radius:50%;background:#0a0703;border:2px solid rgba(253,230,138,.45);box-shadow:inset 0 2px 6px #000}
.nb-head{display:flex;flex-wrap:wrap;gap:12px;align-items:baseline;justify-content:space-between}
.star{font-family:ui-monospace,monospace;font-size:clamp(17px,2.6vw,24px);font-weight:700;color:#fff7dd;overflow-wrap:anywhere}
.toggle{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(0,0,0,.35);border:1px solid rgba(253,230,138,.35);border-radius:999px;padding:5px}
.toggle button{border:0;border-radius:999px;padding:7px 15px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.toggle button.on{background:#fde68a;color:#451a03}
svg.curve{width:100%;height:auto;display:block;margin-top:8px}
.axis{font-family:ui-monospace,monospace;font-size:12px;fill:#e7c98a}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(255,251,235,.07);border:1px solid rgba(253,230,138,.25);border-radius:20px;padding:16px;backdrop-filter:blur(12px);min-width:0}
.kpi b{font-size:clamp(24px,3.4vw,34px);display:block;color:#fff7dd;overflow-wrap:anywhere}
.kpi span{color:#e7c98a;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.card{margin-top:20px;background:rgba(255,251,235,.06);border:1px solid rgba(253,230,138,.25);border-radius:26px;padding:22px;backdrop-filter:blur(14px)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(253,230,138,.35);background:#0d0903;color:#fef3c7;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fde68a,#f59e0b);color:#451a03;cursor:pointer;margin-top:12px}
.note{color:#d9b877;font-size:14px;line-height:1.55;margin-top:16px}
@media(max-width:640px){.notebook{padding:20px 14px 18px 62px}.notebook:before{left:44px}.holes{left:12px}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">✦ ARA 1472</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<section class="notebook" aria-label="Light curve notebook">
<div class="holes"><i></i><i></i><i></i><i></i><i></i><i></i></div>
<div class="nb-head"><div class="star" id="star">–</div>
<div class="toggle"><button id="mode-time" class="on" data-i18n="bytime"></button><button id="mode-phase" data-i18n="byphase"></button></div></div>
<svg class="curve" id="curve" viewBox="0 0 880 380" role="img" aria-label="Light curve"></svg>
<p class="note" data-i18n="axisnote" style="margin:4px 0 0"></p>
</section>

<div class="kpis">
<div class="kpi"><span data-i18n="amplitude"></span><b id="k-amp">–</b></div>
<div class="kpi"><span data-i18n="meanmag"></span><b id="k-mean">–</b></div>
<div class="kpi"><span data-i18n="period"></span><b id="k-period">–</b></div>
<div class="kpi"><span data-i18n="observations"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="classification"></span><b id="k-class" style="font-size:clamp(18px,2.6vw,24px)">–</b></div>
</div>

<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Variable Star Observer",subtitle:"A light-curve observing notebook: log Julian dates and magnitudes, get amplitude, mean brightness, a phase-folded curve and a Lomb–Scargle period estimate — local and private.",bytime:"By time (JD)",byphase:"By phase",axisnote:"Magnitude axis is inverted: brighter is up, as in a real observing log.",amplitude:"Amplitude (mag)",meanmag:"Mean magnitude",period:"Period (days)",observations:"Observations",classification:"Variability",try:"Log your observations",tryhint:"Paste JSON like the example ({\"star\":\"…\",\"period_days\":4.2,\"observations\":[{\"jd\":2461000.5,\"magnitude\":8.4}]}) — period_days is optional.",analyze:"Analyze log",limits:"Honest limits: a local notebook for observations you provide. The period estimate is a simplified Lomb–Scargle grid search and can alias; confirm against catalogues (e.g. VSX) before publishing.",stable:"stable",low_amplitude:"low amplitude",moderate_amplitude:"moderate amplitude",high_amplitude:"high amplitude",known:"known",estimated:"estimated",none:"—",ok:"Log updated.",err:"Invalid JSON or observations."},
pt:{title:"Observador de Estrelas Variáveis",subtitle:"Caderno de observação de curvas de luz: registre datas julianas e magnitudes e receba amplitude, brilho médio, curva dobrada em fase e estimativa de período Lomb–Scargle — local e privado.",bytime:"Por tempo (JD)",byphase:"Por fase",axisnote:"O eixo de magnitude é invertido: mais brilhante fica em cima, como num registro real de observação.",amplitude:"Amplitude (mag)",meanmag:"Magnitude média",period:"Período (dias)",observations:"Observações",classification:"Variabilidade",try:"Registre suas observações",tryhint:"Cole JSON como o exemplo ({\"star\":\"…\",\"period_days\":4.2,\"observations\":[{\"jd\":2461000.5,\"magnitude\":8.4}]}) — period_days é opcional.",analyze:"Analisar registro",limits:"Limites honestos: caderno local para as observações que você fornece. A estimativa de período é uma busca em grade Lomb–Scargle simplificada e pode sofrer alias; confirme em catálogos (ex.: VSX) antes de publicar.",stable:"estável",low_amplitude:"amplitude baixa",moderate_amplitude:"amplitude moderada",high_amplitude:"amplitude alta",known:"conhecido",estimated:"estimado",none:"—",ok:"Registro atualizado.",err:"JSON ou observações inválidas."},
es:{title:"Observador de Estrellas Variables",subtitle:"Cuaderno de observación de curvas de luz: registra fechas julianas y magnitudes y obtén amplitud, brillo medio, curva plegada en fase y una estimación de período Lomb–Scargle — local y privado.",bytime:"Por tiempo (JD)",byphase:"Por fase",axisnote:"El eje de magnitud está invertido: más brillante queda arriba, como en un registro real de observación.",amplitude:"Amplitud (mag)",meanmag:"Magnitud media",period:"Período (días)",observations:"Observaciones",classification:"Variabilidad",try:"Registra tus observaciones",tryhint:"Pega JSON como el ejemplo ({\"star\":\"…\",\"period_days\":4.2,\"observations\":[{\"jd\":2461000.5,\"magnitude\":8.4}]}) — period_days es opcional.",analyze:"Analizar registro",limits:"Límites honestos: cuaderno local para las observaciones que aportas. La estimación de período es una búsqueda en rejilla Lomb–Scargle simplificada y puede tener alias; confírmala en catálogos (p. ej. VSX) antes de publicar.",stable:"estable",low_amplitude:"amplitud baja",moderate_amplitude:"amplitud moderada",high_amplitude:"amplitud alta",known:"conocido",estimated:"estimado",none:"—",ok:"Registro actualizado.",err:"JSON u observaciones no válidos."}};
let lang=localStorage.getItem("ara1472-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, mode="time";
function draw(){
 const svg=document.getElementById("curve"); if(!data){svg.innerHTML="";return;}
 const d=data, W=880,H=380,x0=70,x1=845,y0=30,y1=325,pad=0.15;
 const lo=d.brightest_magnitude-pad, hi=d.faintest_magnitude+pad;
 const py=m=>y0+(m-lo)/(hi-lo)*(y1-y0);
 let pts, xlab0, xlab1;
 if(mode==="phase"&&d.folded.length){
   pts=d.folded.map(f=>[x0+f.phase*(x1-x0),py(f.magnitude)]);
   xlab0="φ 0.0"; xlab1="φ 1.0";
 }else{
   const span=(d.last_jd-d.first_jd)||1;
   pts=d.observations.map(o=>[x0+(o.jd-d.first_jd)/span*(x1-x0),py(o.magnitude)]);
   xlab0="JD "+d.first_jd.toFixed(1); xlab1="JD "+d.last_jd.toFixed(1);
 }
 let s="";
 for(let i=0;i<=4;i++){const m=lo+(hi-lo)*i/4,y=py(m);
   s+='<line x1="'+x0+'" y1="'+y+'" x2="'+x1+'" y2="'+y+'" stroke="#fde68a" stroke-opacity="0.22" stroke-dasharray="4 5"/>'
     +'<text class="axis" x="'+(x0-8)+'" y="'+(y+4)+'" text-anchor="end">'+m.toFixed(2)+'</text>';}
 s+='<line x1="'+x0+'" y1="'+py(d.mean_magnitude)+'" x2="'+x1+'" y2="'+py(d.mean_magnitude)+'" stroke="#f59e0b" stroke-opacity="0.75" stroke-dasharray="8 4"/>';
 s+='<polyline fill="none" stroke="#fde68a" stroke-width="2.5" stroke-opacity="0.85" points="'+pts.map(p=>p[0].toFixed(1)+","+p[1].toFixed(1)).join(" ")+'"/>';
 pts.forEach(p=>{s+='<circle cx="'+p[0].toFixed(1)+'" cy="'+p[1].toFixed(1)+'" r="4" fill="#fff7dd" stroke="#b45309" stroke-width="1.4"/>';});
 s+='<text class="axis" x="'+x0+'" y="360">'+xlab0+'</text><text class="axis" x="'+x1+'" y="360" text-anchor="end">'+xlab1+'</text>';
 svg.innerHTML=s;
}
function render(){const d=data,t=I18N[lang]; if(!d)return;
 document.getElementById("star").textContent="✦ "+d.star;
 document.getElementById("k-amp").textContent=d.amplitude_mag.toFixed(3);
 document.getElementById("k-mean").textContent=d.mean_magnitude.toFixed(3);
 document.getElementById("k-period").textContent=d.period_used_days?d.period_used_days.toFixed(3)+" ("+t[d.period_source]+")":t.none;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-class").textContent=t[d.classification]||d.classification;
 document.getElementById("mode-time").classList.toggle("on",mode==="time");
 document.getElementById("mode-phase").classList.toggle("on",mode==="phase");
 draw();}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1472-lang",lang);apply();});
document.getElementById("mode-time").onclick=()=>{mode="time";render();};
document.getElementById("mode-phase").onclick=()=>{mode="phase";render();};
document.getElementById("run").onclick=async()=>{try{
 const r=await fetch("/api/observe",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render();
 document.getElementById("msg").textContent=I18N[lang].ok;
}catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({star:"Demo Cepheid D-1472 (fictional)",period_days:4.2,observations:[{jd:2461000.5,magnitude:8.40},{jd:2461001.55,magnitude:8.78},{jd:2461002.60,magnitude:8.85},{jd:2461003.65,magnitude:8.41},{jd:2461004.70,magnitude:7.96}]},null,2);
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>`
