package handler

// pageHTML 是可视化页面：左侧选课组装，右侧对照框架与大模型输出。
const pageHTML = `<!doctype html>
<html lang="zh"><head><meta charset="utf-8">
<title>方案组装 · vibe-coding</title>
<style>
body{font-family:system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;margin:0;height:100vh;display:flex;flex-direction:column}
header{padding:10px 16px;border-bottom:1px solid #ddd;display:flex;gap:12px;align-items:center;flex-wrap:wrap}
main{flex:1;display:flex;overflow:hidden}
#list{width:300px;overflow:auto;border-right:1px solid #eee}
#detail{flex:1;overflow:auto;padding:14px 18px}
.chapter{padding:6px 12px;background:#f5f5f5;font-weight:600;font-size:13px}
.lesson{padding:7px 12px;border-bottom:1px solid #f3f3f3;display:flex;gap:8px;align-items:center;cursor:pointer;font-size:14px}
.lesson:hover{background:#f7f7f7}
.lesson .no{color:#888;width:30px}
.lesson button{margin-left:auto;font-size:12px;padding:2px 8px}
button{cursor:pointer}
.cols{display:flex;gap:14px;flex-wrap:wrap}
.col{flex:1;min-width:320px}
h3{margin:10px 0 6px}
pre{white-space:pre-wrap;background:#fafafa;padding:10px;border-radius:6px;font-size:13px;margin:4px 0}
.meta{color:#888;font-size:12px}
.err{color:#b00;white-space:pre-wrap}
</style></head>
<body>
<header>
<b>方案组装 provider</b><span class="meta">课时框架 + 贯穿例子 → 大模型组合出正式文本</span>
<label>例子版本 <select id="ver"><option value="game">游戏版（当前）</option><option value="store">门店版（替换实例）</option></select></label>
<button id="planCh1">组装第一章</button><button id="planAll">组装全课程</button>
<span id="status" class="meta"></span>
</header>
<main>
<div id="list">加载中…</div>
<div id="detail"><p class="meta">左侧选一课，点「组装」看框架与结果的对照；或直接组装一章 / 全课程。</p></div>
</main>
<script>
let FR=null, V='game';
const $=s=>document.querySelector(s);
async function j(u){const r=await fetch(u);const d=await r.json();if(!r.ok)throw new Error(d.error||('HTTP '+r.status));return d}
function row(l){const d=document.createElement('div');d.className='lesson';
 d.innerHTML='<span class="no">'+l.no+'</span><span>'+l.title+'</span><button>组装</button>';
 d.querySelector('button').onclick=e=>{e.stopPropagation();compose(l.no)};
 d.onclick=()=>compose(l.no);return d}
function renderList(){$('#list').innerHTML='';
 for(const c of FR.chapters){const h=document.createElement('div');h.className='chapter';h.textContent=c.name;$('#list').appendChild(h);
  for(const l of c.lessons)$('#list').appendChild(row(l))}}
function block(title,items){let h='<h3>'+title+'</h3><pre>';items.forEach((t,i)=>h+=(i+1)+'. '+t+'\n');return h+'</pre>'}
async function compose(no){try{$('#status').textContent='组装 '+no+' …调用大模型';
 const r=await j('/compose/'+V+'/'+no);$('#status').textContent=no+' 完成'+(r.cached?'（缓存）':'');
 const l=FR.chapters.flatMap(c=>c.lessons).find(x=>x.no===no);
 $('#detail').innerHTML='<h2>'+r.no+' '+r.title+'</h2>'
  +'<p class="meta">课时ID '+r.lessonId+' · 例子版本 '+r.version+' · 条数核对 场景'+r.countCheck.scenes+' 验收'+r.countCheck.criteria+(r.usage&&r.usage.total_tokens?' · tokens '+r.usage.total_tokens:'')+'</p>'
  +'<div class="cols"><div class="col"><h3>框架层（输入）</h3><p class="meta">框架标题：'+l.title+'</p>'+block('场景骨架',l.scenes)+block('验收文案',l.criteria)+'</div>'
  +'<div class="col"><h3>组装结果（大模型输出）</h3>'+block('场景',r.scenes)+block('验收标准',r.criteria)+'</div></div>';
 }catch(e){$('#status').textContent='失败';$('#detail').innerHTML='<p class="err">'+e.message+'</p>'}}
async function plan(scope){try{$('#status').textContent='组装中，逐课调用大模型…';
 const r=await j('/plan/'+V+'?scope='+scope);
 $('#detail').innerHTML='<h2>'+r.version+' · '+(scope==='ch1'?'第一章':'全课程')+'方案</h2>'
  +'<p class="meta">课时数 '+r.count+' · 本次调用大模型 '+r.called+' 次（其余命中缓存）</p>'
  +r.lessons.map(x=>'<h3>'+x.no+' '+x.title+'</h3>'+block('场景',x.scenes)+block('验收标准',x.criteria)).join('');
 $('#status').textContent='完成';
 }catch(e){$('#status').textContent='失败';$('#detail').innerHTML='<p class="err">'+e.message+'</p>'}}
$('#ver').onchange=e=>{V=e.target.value;$('#status').textContent='已切到 '+V};
$('#planCh1').onclick=()=>plan('ch1');$('#planAll').onclick=()=>plan('all');
(async()=>{try{FR=await j('/framework');renderList();$('#status').textContent='就绪'}catch(e){$('#list').textContent='加载失败：'+e.message}})();
</script></body></html>`
