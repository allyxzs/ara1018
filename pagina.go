package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1018 — Urban Climate Guardian</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#fff4ec;
background:radial-gradient(900px 500px at 85% -10%,rgba(255,59,48,.35),transparent 60%),
radial-gradient(700px 420px at -10% 30%,rgba(255,176,32,.22),transparent 60%),#120b0d;min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:22px 16px 48px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:58px;height:58px;border-radius:16px;background:linear-gradient(145deg,#ff3b30,#ffb020);
display:grid;place-items:center;font-size:30px;box-shadow:0 10px 30px rgba(255,59,48,.4)}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:-.02em}
.sub{color:#ffb59d;margin:2px 0 0}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);
padding:5px;border-radius:999px;backdrop-filter:blur(10px)}
.langs button{border:0;cursor:pointer;padding:8px 16px;border-radius:999px;background:transparent;color:#ffd9cc;font-weight:700}
.langs button.on{background:linear-gradient(90deg,#ff3b30,#ffb020);color:#1a0d08}
.hero{margin-top:20px;display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr));gap:16px}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.13);border-radius:22px;
padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.overall{font-size:76px;font-weight:800;line-height:1;letter-spacing:-.04em}
.pill{display:inline-block;padding:6px 14px;border-radius:999px;font-weight:800;margin-top:10px}
.green{background:rgba(46,230,107,.18);color:#2ee66b}.amber{background:rgba(255,176,32,.18);color:#ffb020}
.red{background:rgba(255,59,48,.2);color:#ff6b61}
.matrix{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,210px),1fr));gap:14px;margin-top:16px}
.hazard h3{margin:8px 0 2px;font-size:19px}.score{font-size:44px;font-weight:800}
.light{display:flex;gap:7px}.light i{width:18px;height:18px;border-radius:50%;background:#3a272c;display:block}
.light i.g.on{background:#2ee66b;box-shadow:0 0 14px #2ee66b}.light i.a.on{background:#ffb020;box-shadow:0 0 14px #ffb020}
.light i.r.on{background:#ff3b30;box-shadow:0 0 14px #ff3b30}
.bar{height:10px;border-radius:99px;background:#2b1a1e;overflow:hidden;margin-top:10px}
.bar i{display:block;height:100%;border-radius:99px;transition:width .4s}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,180px),1fr));gap:14px}
label{font-size:13px;color:#ffb59d;font-weight:700;display:flex;flex-direction:column;gap:6px}
input,select{background:#1d1114;color:#fff4ec;border:1px solid rgba(255,255,255,.18);border-radius:12px;padding:11px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
.btn{border:0;cursor:pointer;border-radius:999px;padding:12px 22px;font-weight:800;font-size:15px;
background:linear-gradient(90deg,#ff3b30,#ffb020);color:#1a0d08}
.btn.ghost{background:rgba(255,255,255,.08);color:#ffd9cc;border:1px solid rgba(255,255,255,.2)}
ol.check{margin:8px 0 0;padding-left:22px;line-height:1.55}ol.check li{margin:8px 0}
.tag{font-size:11px;font-weight:800;text-transform:uppercase;letter-spacing:.06em;color:#ffb020}
.warn{border-left:4px solid #ff3b30;color:#ffd9cc}
h2{margin:0 0 6px;font-size:21px}.muted{color:#c9a89e}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="logo">🛡️</div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>

<section class="hero">
  <div class="card">
    <div class="tag" data-i18n="overallLabel"></div>
    <div class="overall" id="overall">–</div>
    <span class="pill amber" id="levelPill">–</span>
    <p class="muted" data-i18n="overallHint"></p>
  </div>
  <div class="card">
    <h2 data-i18n="scenarioTitle"></h2>
    <form id="form">
      <label><span data-i18n="heat"></span><input id="heat_c" type="number" step="0.1" value="38.5"></label>
      <label><span data-i18n="rain"></span><input id="rain_mm_24h" type="number" step="1" value="92"></label>
      <label><span data-i18n="wind"></span><input id="wind_kmh" type="number" step="1" value="68"></label>
      <label><span data-i18n="dry"></span><input id="dry_days" type="number" step="1" value="21"></label>
      <label><span data-i18n="vulnerable"></span><input id="vulnerable_pct" type="number" step="1" value="34"></label>
      <label><span data-i18n="drainage"></span>
        <select id="drainage"><option value="good" data-i18n="drainGood"></option>
        <option value="regular" data-i18n="drainRegular"></option>
        <option value="poor" selected data-i18n="drainPoor"></option></select></label>
    </form>
    <div class="actions">
      <button class="btn" id="assessBtn" data-i18n="assess"></button>
      <button class="btn ghost" id="demoBtn" data-i18n="demo"></button>
      <button class="btn ghost" id="calmBtn" data-i18n="calm"></button>
    </div>
    <p class="muted" id="status"></p>
  </div>
</section>

<h2 style="margin-top:26px" data-i18n="matrixTitle"></h2>
<section class="matrix" id="matrix"></section>

<section class="hero">
  <div class="card"><h2 data-i18n="checklistTitle"></h2><ol class="check" id="actions"></ol></div>
  <div class="card warn"><h2 data-i18n="warnTitle"></h2><p data-i18n="warnText"></p>
  <p class="muted" data-i18n="privacy"></p></div>
</section>
</div>
<script>
const I18N = {
en:{title:"ARA 1018 · Urban Climate Guardian",subtitle:"Civil-defense risk matrix for your neighbourhood — heat, flood, wind and drought.",
overallLabel:"Overall risk",overallHint:"60% of the worst hazard + 40% of the average. Green < 35 · Amber 35–64 · Red ≥ 65.",
scenarioTitle:"Urban scenario",heat:"Heat (°C)",rain:"Rain in 24 h (mm)",wind:"Wind (km/h)",dry:"Dry days",
vulnerable:"Vulnerable people (%)",drainage:"Drainage",drainGood:"Good",drainRegular:"Regular",drainPoor:"Poor",
assess:"Assess risk",demo:"Load demo",calm:"Calm day",matrixTitle:"Risk matrix",
checklistTitle:"Prevention checklist (priority order)",warnTitle:"Not an official alert",
warnText:"This is a local prevention estimate. In an emergency, contact civil defense, firefighters or official agencies and follow their guidance.",
privacy:"Local and private: everything runs on 127.0.0.1, no external network, no telemetry.",
green:"Green",amber:"Amber",red:"Red",loading:"Assessing…",error:"Could not assess: ",per100:"/ 100"},
pt:{title:"ARA 1018 · Guardião de Clima Urbano",subtitle:"Matriz de riscos de defesa civil do seu bairro — calor, enchente, vendaval e seca.",
overallLabel:"Risco geral",overallHint:"60% do pior perigo + 40% da média. Verde < 35 · Âmbar 35–64 · Vermelho ≥ 65.",
scenarioTitle:"Cenário urbano",heat:"Calor (°C)",rain:"Chuva em 24 h (mm)",wind:"Vento (km/h)",dry:"Dias secos",
vulnerable:"Pessoas vulneráveis (%)",drainage:"Drenagem",drainGood:"Boa",drainRegular:"Regular",drainPoor:"Ruim",
assess:"Avaliar risco",demo:"Carregar demo",calm:"Dia calmo",matrixTitle:"Matriz de riscos",
checklistTitle:"Checklist de prevenção (por prioridade)",warnTitle:"Não é alerta oficial",
warnText:"Isto é uma estimativa local de prevenção. Em emergência, procure a defesa civil, os bombeiros ou órgãos oficiais e siga as orientações deles.",
privacy:"Local e privado: tudo roda em 127.0.0.1, sem rede externa, sem telemetria.",
green:"Verde",amber:"Âmbar",red:"Vermelho",loading:"Avaliando…",error:"Não foi possível avaliar: ",per100:"/ 100"},
es:{title:"ARA 1018 · Guardián del Clima Urbano",subtitle:"Matriz de riesgos de defensa civil de su barrio — calor, inundación, vendaval y sequía.",
overallLabel:"Riesgo general",overallHint:"60% del peor peligro + 40% del promedio. Verde < 35 · Ámbar 35–64 · Rojo ≥ 65.",
scenarioTitle:"Escenario urbano",heat:"Calor (°C)",rain:"Lluvia en 24 h (mm)",wind:"Viento (km/h)",dry:"Días secos",
vulnerable:"Personas vulnerables (%)",drainage:"Drenaje",drainGood:"Bueno",drainRegular:"Regular",drainPoor:"Malo",
assess:"Evaluar riesgo",demo:"Cargar demo",calm:"Día tranquilo",matrixTitle:"Matriz de riesgos",
checklistTitle:"Lista de prevención (por prioridad)",warnTitle:"No es una alerta oficial",
warnText:"Esto es una estimación local de prevención. En una emergencia, contacte a defensa civil, bomberos u organismos oficiales y siga sus indicaciones.",
privacy:"Local y privado: todo funciona en 127.0.0.1, sin red externa, sin telemetría.",
green:"Verde",amber:"Ámbar",red:"Rojo",loading:"Evaluando…",error:"No se pudo evaluar: ",per100:"/ 100"}
};
let lang = localStorage.getItem("ara1018-lang") || "en";
if(!I18N[lang]) lang = "en";
const $ = id => document.getElementById(id);
const colors = {green:"#2ee66b",amber:"#ffb020",red:"#ff3b30"};
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = I18N[lang].title;
  document.querySelectorAll("[data-i18n]").forEach(el=>{ el.textContent = I18N[lang][el.dataset.i18n]; });
  document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on", b.dataset.lang===lang));
  localStorage.setItem("ara1018-lang", lang);
}
function scenario(){
  const n = id => parseFloat($(id).value) || 0;
  return {heat_c:n("heat_c"),rain_mm_24h:n("rain_mm_24h"),wind_kmh:n("wind_kmh"),
    dry_days:n("dry_days"),vulnerable_pct:n("vulnerable_pct"),drainage:$("drainage").value,lang:lang};
}
function render(a){
  $("overall").textContent = a.overall_score.toFixed(1);
  const pill = $("levelPill");
  pill.className = "pill " + a.level;
  pill.textContent = a.signal ? "" : I18N[lang][a.level] + " · " + a.overall_score.toFixed(1) + " " + I18N[lang].per100;
  $("matrix").innerHTML = a.hazards.map(h =>
    '<article class="card hazard"><div class="light">' +
    '<i class="g'+(h.level==="green"?" on":"")+'"></i><i class="a'+(h.level==="amber"?" on":"")+'"></i><i class="r'+(h.level==="red"?" on":"")+'"></i></div>' +
    "<h3>"+h.label+"</h3><div class='score' style='color:"+colors[h.level]+"'>"+h.score.toFixed(1)+"</div>" +
    "<span class='pill "+h.level+"'>"+I18N[lang][h.level]+"</span>" +
    "<div class='bar'><i style='width:"+h.score+"%;background:"+colors[h.level]+"'></i></div></article>").join("");
  $("actions").innerHTML = a.actions.map(x =>
    "<li><span class='tag'>"+x.hazard+"</span><br>"+x.text+"</li>").join("");
  $("status").textContent = a.note;
}
async function assess(){
  $("status").textContent = I18N[lang].loading;
  try{
    const r = await fetch("/api/assess",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(scenario())});
    const data = await r.json();
    if(!r.ok) throw new Error(data.error || r.status);
    render(data);
  }catch(e){ $("status").textContent = I18N[lang].error + e.message; }
}
document.querySelectorAll(".langs button").forEach(b=>b.addEventListener("click",()=>{lang=b.dataset.lang;applyLang();assess();}));
$("assessBtn").addEventListener("click",assess);
$("demoBtn").addEventListener("click",async()=>{
  const r = await fetch("/api/demo?lang="+lang); const a = await r.json();
  $("heat_c").value=a.scenario.heat_c;$("rain_mm_24h").value=a.scenario.rain_mm_24h;
  $("wind_kmh").value=a.scenario.wind_kmh;$("dry_days").value=a.scenario.dry_days;
  $("vulnerable_pct").value=a.scenario.vulnerable_pct;$("drainage").value=a.scenario.drainage;
  render(a);
});
$("calmBtn").addEventListener("click",()=>{
  $("heat_c").value=27;$("rain_mm_24h").value=4;$("wind_kmh").value=18;
  $("dry_days").value=3;$("vulnerable_pct").value=12;$("drainage").value="good";assess();
});
applyLang(); assess();
</script>
</body>
</html>
`
