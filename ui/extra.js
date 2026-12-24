// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
const duration='<select id="duration"><option value="900">15 min</option><option value="3600">1 h</option><option value="7200">2 h</option><option value="86400">24 h</option></select>'
$('panic').onclick=$('stop').onclick
$('more').onclick=()=>{$('advanced').hidden=!$('advanced').hidden;document.body.classList.toggle('expanded',!$('advanced').hidden);$('more').setAttribute('aria-expanded',String(!$('advanced').hidden))}
$('about').onclick=()=>dialog('GRGPU ∞ · Genesis P2P',$('signature').innerHTML,'OK',()=>{})
$('my').onclick=()=>dialog('My GRGPU ID','<textarea readonly>'+esc(state.Self.ID)+'</textarea>',tr('Αντιγραφή','Copy'),()=>navigator.clipboard.writeText(state.Self.ID))
$('rotate').onclick=()=>dialog(tr('Νέα ομάδα','New group'),tr('Αποχώρηση και επανεκκίνηση. Οι άλλοι μένουν στην παλιά ομάδα.','Leave and restart. Others remain in the old group.'),'OK',()=>api('rotate'))
$('retract').onclick=()=>action('retract')
setInterval(()=>{if(state)$('active').textContent=(state.Owner?short(state.Owner)+' · Mandelbrot · '+Math.max(0,Date.now()-state.Since)+' ms':tr('Καμία ενεργή παροχή','No active tile'))+(state.Expiry?tr(' · Πρόσκληση έως ',' · Invitation until ')+new Date(state.Expiry*1000).toLocaleTimeString():'')},1000)
$('invite').onclick=()=>dialog(tr('Πρόσκληση μίας χρήσης','One-time invite'),tr('Μόνο για έμπιστους χρήστες. Δίνει διαρκή συμμετοχή στην ομάδα. Η παροχή απαιτεί ξεχωριστή άδεια. Αντικαθιστά τυχόν προηγούμενη πρόσκληση.','Trusted people only. Grants lasting membership. Compute needs separate approval. Replaces any earlier invitation.')+'<p>'+duration+'</p>'+tr('Δέσμευση σε ID (συνιστάται)','Restrict to ID (recommended)')+'<textarea id="target"></textarea>',tr('Δημιουργία','Create'),async()=>{
 const {Link}=await api('invite',{ID:$('target').value.trim(),Seconds:+$('duration').value})
 let img=''
 try{const q=qrcode(0,'M');q.addData(Link);q.make();img='<img width="300" src="'+q.createDataURL(4)+'">'}catch{}
 setTimeout(()=>dialog(tr('Κράτησέ το ιδιωτικό','Keep private'),img+'<textarea id="ticket" readonly>'+esc(Link)+'</textarea>',tr('Αντιγραφή','Copy'),()=>navigator.clipboard.writeText(Link)),20)
})
$('join').onclick=()=>dialog(tr('Σύνδεση και χρήση','Connect & Compute'),tr('Επικόλλησε πρόσκληση έμπιστου κόμβου. Η αλλαγή ομάδας διακόπτει τις εργασίες και επανεκκινεί τον κόμβο. Ή δώσε διεύθυνση /ip4/ της ίδιας ομάδας.','Paste a trusted invitation. Switching groups ends jobs and restarts the node. Or enter a same-group /ip4/ address.')+'<textarea id="link" rows="5"></textarea><p id="steps"></p>',tr('Σύνδεση','Connect'),()=>{const Link=$('link').value.trim();$('steps').textContent=tr('Έλεγχος πρόσκλησης → άμεση σύνδεση → διαθέσιμα Relay. Περίμενε έως 30 s.','Checking ticket → direct connection → configured relays. Allow up to 30 s.');return Link.startsWith('/')?api('connect',{Address:Link}):api('join',{Link})})
$('acl').onclick=()=>{
 const ids=[...new Set([...(state.Peers||[]).map(p=>p.ID),...Object.keys(state.Rules)])]
 dialog(tr('Άδειες κόμβων','Peer permissions'),tr('Έλεγξε το πλήρες ID πριν την έγκριση. Απαιτείται και Έναρξη. Οι άδειες παραμένουν μετά τη Διακοπή.','Verify the full ID before approval. Start is also required. Grants survive Stop.')+'<p><select id="pick">'+ids.map(x=>'<option value="'+esc(x)+'">'+short(x)+'</option>').join('')+'<option value="">+ ID</option></select></p><textarea id="peerid"></textarea><p id="rule"></p><select id="op"><option value="grant">'+tr('Έγκριση','Grant')+'</option><option value="revoke">'+tr('Ανάκληση','Revoke')+'</option><option value="block">'+tr('Αποκλεισμός','Block')+'</option></select><select id="scope"><option>cpu</option><option>webgpu</option><option value="both">CPU + WebGPU</option></select>'+duration.replace('</select>','<option value="0">'+tr('Μόνιμα','Permanent')+'</option></select>'),tr('Εφαρμογή','Apply'),()=>api($('op').value,{ID:$('peerid').value.trim(),Seconds:+$('duration').value,Engine:$('scope').value}))
 $('pick').onchange=()=>{const x=$('peerid').value=$('pick').value,r=state.Rules[x];$('rule').textContent=!r?'—':r.Block?tr('Αποκλεισμός','Blocked'):r.Engine+' · '+(r.Until?new Date(r.Until*1000).toLocaleString():'∞')}
 $('pick').onchange()
}
const delay=ms=>new Promise(r=>setTimeout(r,ms))
let abort=false,busy=false
$('modal').onclose=()=>{abort=true;$('inside').replaceChildren();onOK=null}
const checks='Discovery Infrastructure Hardware CPU RAM VRAM Backend WebGPU WebGL2 P2P LAN Internet NAT Relay Direct Swarm Verification Heap Stability Temperature Power'.split(' ')
async function check(k,s){
 const h=s.Self.HW,ps=s.Peers||[],pass=x=>['PASS',x],warn=x=>['WARNING',x],na=['NOT SUPPORTED','—'],skip=['NOT TESTED','requires route evidence or eligible peer']
 if(k==='Discovery')return [s.Hits||s.PEX?'PASS':'NOT TESTED','DHT '+s.DHT+' · PEX '+s.PEX+' · mDNS '+(s.LAN?'on':'off')]
 if(k==='Infrastructure'){const a=await api('network'),list=a.Stations||[];return !list.length?['NOT TESTED','No station / Χωρίς υποδομή']:list.some(x=>x.Health.startsWith('Online'))?pass(list.map(x=>x.Role+' '+x.Health).join(' · ')):warn('No verified route / Χωρίς επιβεβαιωμένη διαδρομή')}
 if(k==='Hardware')return h.CPU?pass(h.Threads+' threads'):na
 if(k==='CPU'){
  let count=0
  for(let n=2;n<=200000;n++){
   let p=true
   for(let j=2;j*j<=n;j++)if(n%j===0){p=false;break}
   if(p)count++
  }
  return [count===17984?'PASS':'FAIL',count+' primes ≤200000 · browser JS']
 }
 if(k==='RAM'||k==='VRAM')return h[k]?pass(h[k]+' MiB'):na
 if(k==='Backend')return navigator.gpu?warn('WebGPU API only · GPU unconfirmed'):pass('CPU only')
 if(k==='WebGL2'||k==='WebGPU'){
  if(s.Self.Engine==='webgpu'&&s.Self.Mode==='on')return ['SKIPPED','busy']
  const result=k==='WebGL2'?glBenchmark():await benchmark()
  return warn((/swiftshader|llvmpipe|fallback|software|lavapipe|warp/i.test(result)?'software':'physical adapter unconfirmed')+' · pixel check PASS '+(result.match(/\d+\.\d+ ms/)?.[0]||''))
 }
 if(k==='Heap')return pass((await api('memory'))+' B Go heap')
 if(k==='Temperature')return h.Temp?pass(h.Temp+' °C'):na
 if(k==='Power')return h.Power?pass(h.Power+' W sample'):na
 if(k==='Stability'){for(let i=0;i<10&&!abort;i++){await api('status');await delay(300)}return abort?['SKIPPED','stop']:pass('10 local probes')}
 if(k==='NAT')return skip
 if(['P2P','LAN','Internet','Relay'].includes(k)){
  const p=ps.find(x=>k==='P2P'||x.Route===({LAN:'private',Internet:'external',Relay:'relay'})[k])
  if(!p)return skip
  const d=p.Route+' · '+(await api('ping',{ID:p.ID}))/1000+' ms'
  return ['Internet','LAN'].includes(k)?warn(d+' · topology unconfirmed'):pass(d)
 }
 const ready=ps.filter(p=>p.Mode==='on'&&p.Authorized)
 if(s.Job.ID||ready.length<(k==='Swarm'?2:1)||k==='Direct'&&ready.some(p=>p.Route==='relay'))return skip
 const id=await api('submit',{Type:'mandelbrot-i32-v1',Size:256,Iterations:128,Credits:false})
 for(let i=0;i<120&&!abort;i++){
  await delay(120)
  const a=await api('status'),events=a.History.filter(e=>e.Job===id)
  if(a.Job.ID!==id){
   const tiles=events.filter(e=>e.State==='verified'),providers=new Set(tiles.map(e=>e.Peer))
   if(!events.some(e=>e.State==='complete')||tiles.length!==8)return ['FAIL','incomplete']
   const desc='8 verified / '+providers.size+' providers'
   return k==='Swarm'&&providers.size<2?warn(desc):pass(desc)
  }
 }
 if((await api('status')).Job.ID===id)await api('cancel')
 return [abort?'SKIPPED':'FAIL','interrupted']
}
function reports(kind,title,body){
 if(busy)return false
 dialog(title,body+'<p>'+tr('Έλεγξε ή αφαίρεσε στοιχεία πριν κοινοποιήσεις. Δημόσια ανάρτηση μόνο με λογαριασμό GitHub και δική σου τελική έγκριση.','Review or redact before sharing. A public issue needs a GitHub account and your final approval.')+'</p><textarea id="review" rows="10">{}</textarea><button id="copyReport">'+tr('Αντιγραφή','Copy')+'</button><select id="format">'+['json','csv','txt','md','html'].map(x=>'<option>'+x+'</option>').join('')+'</select><button id="export">'+tr('Εξαγωγή','Export')+'</button><button id="send">'+tr('Φόρμα GitHub','Submit to GitHub')+'</button><button id="bug">'+tr('Σφάλμα','Bug')+'</button><button id="feature">'+tr('Πρόταση','Feature')+'</button><p id="note"></p>',tr('Κλείσιμο','Close'),()=>{})
 $('copyReport').onclick=()=>navigator.clipboard.writeText($('review').value)
 $('export').onclick=()=>{
  const f=$('format').value,v=$('review').value
  let out=v
  if(['json','csv'].includes(f)){
   try{const data=JSON.parse(v)
    if(f==='csv')out='field,value\r\n'+Object.entries(data).map(row=>row.map(x=>'"'+("'"+JSON.stringify(x)).replaceAll('"','""')+'"').join(',')).join('\r\n')
   }catch{return $('note').textContent=tr('Μη έγκυρο JSON','Invalid JSON')}
  }
  if(f==='html')out='<!doctype html><meta charset="utf-8"><title>GRGPU</title><h1>GRGPU ∞</h1><pre style="white-space:pre-wrap">'+esc(v)+'</pre>'
  if(f==='md')out='# GRGPU ∞\n\n    '+v.replaceAll('\n','\n    ')
  const a=document.createElement('a');a.download='GRGPU-'+kind+'.'+f;a.href=URL.createObjectURL(new Blob([out],{type:'text/plain'}));a.click();setTimeout(()=>URL.revokeObjectURL(a.href),3000)
 }
 for(const id of ['send','bug','feature'])$(id).onclick=()=>{
  if(!confirm(tr('Άνοιγμα GitHub; Αντίγραψε ή επισύναψε την ελεγμένη αναφορά. Καμία αυτόματη αποστολή.','Open GitHub? Paste or attach your reviewed report. No automatic upload.')))return
  window.open('https://github.com/dosgr/GRGPU/issues/new?template='+(id==='send'?kind:id)+'.md','_blank','noopener,noreferrer')
 }
 return true
}
$('lab').onclick=()=>{
 if(!reports('report','GRGPU ∞ — Test Center','<p>'+tr('Οι πλήρεις δοκιμές εκτελούν μικρές εργασίες σε εγκεκριμένους παρόχους. LAN, Internet και NAT απαιτούν δεύτερη συσκευή και επιβεβαίωση διαδρομής.','Full tests run small renders on approved providers. LAN, Internet and NAT need another device and route confirmation.')+'</p><button id="quick">'+tr('Γρήγορη δοκιμή','Quick Test')+'</button><button id="alltests" class="primary">'+tr('Εκτέλεση όλων','Run All Tests')+'</button><select id="single">'+checks.map(x=>'<option>'+x+'</option>').join('')+'</select><button id="one">'+tr('Ειδική δοκιμή','Advanced Test')+'</button><button id="interrupt" class="stop">'+tr('Διακοπή','Stop')+'</button><p id="progressTest"></p>'))return
 async function run(list){
  if(busy)return
  busy=true;abort=false
  const start=performance.now(),h=state.Self.HW
  const model=x=>x&&x.length<120&&!/(@|[\\/]|\d+\.\d+\.\d+\.|[0-9a-f]{12}|uuid|serial|token|key=)/i.test(x)?x:'unknown'
  const data={version:state.Version,suite:'Genesis-1',OS:h.OS,CPU:model(h.CPU),GPU:model(h.GPU),RAM_MiB:h.RAM,VRAM_MiB:h.VRAM,results:{}}
  try{
   for(const k of list){
    if(!$('review'))break
    $('progressTest').textContent=k+'…'
    const t=performance.now()
    let x
    try{x=abort?['SKIPPED','stop']:await check(k,await api('status'))}
    catch(e){x=/unavailable|No compatible/.test(e.message)?['NOT SUPPORTED','backend unavailable']:['FAIL','test error']}
    data.results[k]={status:x[0],value:x[1],ms:Math.round(performance.now()-t)}
    data.duration_ms=Math.round(performance.now()-start)
    if($('review'))$('review').value=JSON.stringify(data,null,2)
   }
  }finally{busy=false;if($('progressTest'))$('progressTest').textContent=Object.entries(data.results).map(([k,v])=>k+' '+v.status).join(' · ')}
 }
 $('quick').onclick=()=>run(['Infrastructure','Hardware','CPU','RAM','VRAM','Backend','P2P','Heap','Temperature'])
 $('alltests').onclick=()=>run(checks)
 $('one').onclick=()=>run([$('single').value])
 $('interrupt').onclick=()=>{abort=true}
}
$('rate').onclick=()=>{
 const labels=tr('Εγκατάσταση|Χρήση|Περιβάλλον|Ταχύτητα|Σταθερότητα|Συμβατότητα|Σύνδεση P2P|Άμεση παροχή|Οδηγίες|Συνολικά|Τι σου άρεσε;|Προβλήματα;|Βελτιώσεις;|Νέες λειτουργίες;|Θα το πρότεινες;|Παροχή σε άλλους;|Παροχή σε φίλους;|Προσωπική, επαγγελματική ή επιστημονική χρήση;','Installation|Ease of use|Interface|Performance|Stability|Compatibility|P2P|Direct sharing|Docs|Overall|What did you like?|Problems?|Improvements?|Features?|Recommend it?|Share with others?|Share with friends?|Personal, professional or scientific use?').split('|')
 if(reports('feedback',tr('Αξιολόγηση','Feedback'),labels.map((x,i)=>'<label>'+x+(i<10?'<select class="answer"><option></option>'+[1,2,3,4,5].map(x=>'<option>'+x+'</option>').join('')+'</select>':'<input class="answer" maxlength="300">')+'</label>').join('')))document.querySelectorAll('.answer').forEach(x=>x.oninput=()=>$('review').value=JSON.stringify(Object.fromEntries([...document.querySelectorAll('.answer')].map((x,i)=>[labels[i],x.value]).filter(x=>x[1])),null,2))
}
