package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1556 — Petition Builder</title>
<style>
*{box-sizing:border-box}:root{--acc:#f472b6;--acc2:#e879f9;--mut:#a8b6c4}
body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,color-mix(in srgb,var(--acc) 32%,transparent),transparent),radial-gradient(800px 520px at 112% 112%,color-mix(in srgb,var(--acc2) 26%,transparent),transparent),#0a0e14;color:#f2f6fa}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f0;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,var(--acc),var(--acc2));color:#10131a}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:var(--mut);max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1fr minmax(280px,400px);gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.scorebar{height:14px;border-radius:999px;background:rgba(255,255,255,.12);overflow:hidden;margin:14px 0 6px}
.scorebar i{display:block;height:100%;width:0;background:linear-gradient(90deg,var(--acc),var(--acc2));border-radius:999px;transition:width .6s}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:var(--mut);font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:center;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid var(--acc)}
.row.warn{border-color:#facc15}.row.bad{border-color:#ef4444}.row small{color:var(--mut)}
.bar{flex:1 1 120px;height:8px;border-radius:999px;background:rgba(255,255,255,.12);overflow:hidden}.bar i{display:block;height:100%;background:var(--acc)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#070b11;color:#eef6fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,var(--acc),var(--acc2));color:#10131a;cursor:pointer;margin-top:12px}
.note{color:var(--mut);font-size:14px;line-height:1.55;margin-top:18px}.warnbox{color:#fde68a}
.scroll{background:linear-gradient(180deg,#fff8ec,#f3e3c8);color:#3a2430;border-radius:8px 8px 28px 28px;padding:26px 28px;transform:rotate(-1.2deg);box-shadow:0 24px 50px rgba(0,0,0,.4)}.sig{height:26px;border-bottom:2px solid #d8b7c8;margin-bottom:8px;background:radial-gradient(60px 14px at 20% 60%,transparent 55%,#8a4a6b 56%,transparent 60%),radial-gradient(80px 16px at 65% 40%,transparent 55%,#8a4a6b 56%,transparent 60%)}.s2{width:88%}.s3{width:94%}.s4{width:76%}.scroll b{font-size:52px;display:block;margin-top:10px}.scroll span{text-transform:uppercase;letter-spacing:.1em;font-size:13px;color:#8a5a72}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1556</strong><span style="padding:8px 4px" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><div class="scroll"><div class="sig s1"></div><div class="sig s2"></div><div class="sig s3"></div><div class="sig s4"></div><b id="headline">–</b><span data-i18n="hero"></span></div>
<div class="scorebar"><i id="scorefill"></i></div>
<p><span data-i18n="score"></span>: <strong id="score">–</strong>/100</p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="k1"></span><b id="k1">–</b></div>
<div class="kpi"><span data-i18n="k2"></span><b id="k2">–</b></div>
<div class="kpi"><span data-i18n="k3"></span><b id="k3">–</b></div>
<div class="kpi"><span data-i18n="k4"></span><b id="k4">–</b></div></div>
<h2 data-i18n="list"></h2><div id="rows"></div><div id="warnings" class="note warnbox"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en": {"title": "Petition Builder", "subtitle": "Signature goal, channels and the day you cross the line — on one scroll.", "hero": "Signature scroll", "indicators": "Indicators", "k1": "Collected", "k2": "Goal", "k3": "Remaining", "k4": "Days to goal", "list": "Channels", "try": "Try your own data", "tryhint": "Paste JSON like the example and analyze locally — nothing leaves this machine.", "analyze": "Analyze", "score": "Score", "limits": "Planning aid only — this is not legal advice and does not replace a qualified lawyer, accountant or official body. Rules, deadlines and forms vary by place and change over time; confirm with official sources before acting.", "ok": "Analysis updated.", "err": "Invalid JSON or data — check the example shape.", "local": "Local & private · 127.0.0.1 only · no telemetry"}, "pt": {"title": "Construtor de Petição", "subtitle": "Meta de assinaturas, canais e o dia de cruzar a linha — num pergaminho só.", "hero": "Pergaminho de assinaturas", "indicators": "Indicadores", "k1": "Coletadas", "k2": "Meta", "k3": "Restantes", "k4": "Dias até a meta", "list": "Canais", "try": "Teste com seus dados", "tryhint": "Cole JSON como o exemplo e analise localmente — nada sai desta máquina.", "analyze": "Analisar", "score": "Nota", "limits": "Apenas ajuda de planejamento — isto não é aconselhamento jurídico e não substitui advogado, contador ou órgão oficial qualificado. Regras, prazos e formulários variam por local e mudam com o tempo; confirme em fontes oficiais antes de agir.", "ok": "Análise atualizada.", "err": "JSON ou dados inválidos — confira o formato do exemplo.", "local": "Local e privado · só 127.0.0.1 · sem telemetria"}, "es": {"title": "Constructor de Peticiones", "subtitle": "Meta de firmas, canales y el día de cruzar la línea, en un solo pergamino.", "hero": "Pergamino de firmas", "indicators": "Indicadores", "k1": "Recogidas", "k2": "Meta", "k3": "Restantes", "k4": "Días hasta la meta", "list": "Canales", "try": "Prueba con tus datos", "tryhint": "Pega JSON como el ejemplo y analiza localmente: nada sale de esta máquina.", "analyze": "Analizar", "score": "Nota", "limits": "Solo ayuda de planificación: esto no es asesoramiento legal y no sustituye a un abogado, contador u organismo oficial cualificado. Las reglas, plazos y formularios varían según el lugar y cambian con el tiempo; confirma en fuentes oficiales antes de actuar.", "ok": "Análisis actualizado.", "err": "JSON o datos no válidos: revisa el formato del ejemplo.", "local": "Local y privado · solo 127.0.0.1 · sin telemetría"}};
let lang=localStorage.getItem("ara1556-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data;
 document.getElementById("headline").textContent=d.headline;
 document.getElementById("score").textContent=d.score;
 document.getElementById("scorefill").style.width=Math.max(0,Math.min(100,d.score))+"%";
 ["k1","k2","k3","k4"].forEach((id,i)=>document.getElementById(id).textContent=d.kpi_values[i]);
 document.getElementById("rows").innerHTML=d.rows.map(r=>'<div class="row '+esc(r.status)+'"><strong>'+esc(r.title)+'</strong><small>'+esc(r.detail)+'</small><span class="bar"><i style="width:'+Math.max(0,Math.min(100,r.bar))+'%"></i></span></div>').join("");
 document.getElementById("warnings").innerHTML=d.warnings.map(w=>"⚠ "+esc(w)).join("<br>");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1556-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/track",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"goal": 5000, "days_left": 20, "channels": [{"name": "Street stalls", "signatures": 1240, "daily_rate": 85}, {"name": "Online form", "signatures": 2310, "daily_rate": 160}, {"name": "Campus", "signatures": 640, "daily_rate": 45}]},null,2);
apply();
</script></body></html>`
