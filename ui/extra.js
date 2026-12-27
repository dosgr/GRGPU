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
$('invite').onclick=()=>dialog(tr('Προσωρινός κωδικός','Temporary code'),tr('Μόνο για έμπιστους χρήστες. Το GRGPU επιλέγει αυτόματα Genesis. Δεν απαιτείται τοπική Station. Ο κωδικός μεταφέρει ό,τι χρειάζεται ο άλλος υπολογιστής. Η παροχή μένει κλειστή μέχρι να την εγκρίνεις.','Trusted people only. GRGPU selects Genesis automatically. No local Station is required. The code carries what the other computer needs. Sharing stays off until you approve it.')+'<p>'+duration+'</p><label><input type="checkbox" id="autoHost"> '+tr('Άνοιγμα ιδιωτικής υποδομής αν δεν υπάρχει προσβάσιμο Relay','Start private infrastructure if no reachable Relay exists')+'</label><label>'+tr('Σταθερή θύρα, 0 για αυτόματη','Fixed port, 0 for automatic')+' <input id="codePort" type="number" min="0" max="65535" value="0"></label><label><input type="checkbox" id="codeMap"> '+tr('Χαρτογράφηση θύρας μόνο με αυτή τη συγκατάθεση','Map the port only with this consent')+'</label><p>'+tr('Προαιρετική δέσμευση στον παραλήπτη','Optional recipient ID')+'</p><textarea id="target"></textarea>',tr('Δημιουργία','Create'),async()=>{
 const made=await api('code',{ID:$('target').value.trim(),Seconds:+$('duration').value,Host:$('autoHost').checked,Port:+$('codePort').value,MapPort:$('codeMap').checked})
 const share=(made.Short?tr('Σύντομος κωδικός','Short code')+': '+made.Short+'\n':'')+made.Code
 setTimeout(()=>dialog(tr('Στείλε ID και κωδικό','Send ID and code'),'<p><b>ID</b></p><textarea readonly>'+esc(made.ID)+'</textarea><p><b>'+tr('Κωδικός','Code')+'</b></p>'+(made.Short?'<p style="font-size:28px;letter-spacing:2px">'+esc(made.Short)+'</p>':'<p>'+tr('Ο σύντομος κωδικός εμφανίζεται όταν υπάρχει Station με υπηρεσία εύρεσης. Για πρώτη σύνδεση αντέγραψε τον πλήρη κωδικό.','A short code appears when a Station with discovery is available. For a first connection copy the full code.')+'</p>')+'<textarea id="ticket" readonly rows="5">'+esc(made.Code)+'</textarea><p>'+tr('Κράτησε τον κωδικό ιδιωτικό. Μεταφέρει το μυστικό σύζευξης και, αν υπάρχει, την κάρτα υποδομής.','Keep the code private. It carries the pairing secret and, when present, the infrastructure card.')+(made.Hosted?' '+tr('Η ιδιωτική υποδομή ξεκίνησε σε αυτόν τον υπολογιστή.','Private infrastructure started on this computer.'):'')+'</p>',tr('Αντιγραφή','Copy'),()=>navigator.clipboard.writeText('ID '+made.ID+'\n'+share)),20)
})
$('join').onclick=()=>dialog(tr('Σύνδεση','Connect'),tr('Βάλε το ID και τον κωδικό του άλλου υπολογιστή. Ο πλήρης κωδικός αρκεί για την πρώτη σύνδεση. Ο σύντομος κωδικός δουλεύει όταν και οι δύο φτάνουν την ίδια υποδομή. Η παροχή μένει κλειστή.','Enter the other computer ID and code. The full code is enough for a first connection. The short code works when both computers can reach the same infrastructure. Sharing stays off.')+'<p>ID</p><textarea id="peer"></textarea><p>'+tr('Κωδικός','Code')+'</p><textarea id="link" rows="4"></textarea><p id="steps"></p>',tr('Σύνδεση','Connect'),()=>{
 const Code=$('link').value.trim(), ID=$('peer').value.trim()
 $('steps').textContent=tr('Έλεγχος → LAN ή άμεση σύνδεση → Relay. Περίμενε έως 30 s.','Checking → LAN or direct path → Relay. Allow up to 30 s.')
 if(Code.startsWith('/'))return api('connect',{Address:Code})
 if(Code.startsWith('grgpu://invite/')&&!ID)return api('join',{Link:Code})
 return api('meet',{ID,Code})
})
$('acl').onclick=()=>{
 const ids=[...new Set([...(state.Peers||[]).map(p=>p.ID),...Object.keys(state.Rules)])]
 dialog(tr('Άδειες κόμβων','Peer permissions'),tr('Έλεγξε το πλήρες ID πριν την έγκριση. Απαιτείται και Έναρξη. Οι άδειες παραμένουν μετά τη Διακοπή.','Verify the full ID before approval. Start is also required. Grants survive Stop.')+'<p><select id="pick">'+ids.map(x=>'<option value="'+esc(x)+'">'+short(x)+'</option>').join('')+'<option value="">+ ID</option></select></p><textarea id="peerid"></textarea><p id="rule"></p><select id="op"><option value="grant">'+tr('Έγκριση','Grant')+'</option><option value="revoke">'+tr('Ανάκληση','Revoke')+'</option><option value="block">'+tr('Αποκλεισμός','Block')+'</option></select><select id="scope"><option>cpu</option><option>webgpu</option><option>webgl2</option><option value="all">CPU + WebGPU + WebGL2</option><option value="both">CPU + WebGPU</option></select>'+duration.replace('</select>','<option value="0">'+tr('Μόνιμα','Permanent')+'</option></select>'),tr('Εφαρμογή','Apply'),()=>api($('op').value,{ID:$('peerid').value.trim(),Seconds:+$('duration').value,Engine:$('scope').value}))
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
 if(k==='Infrastructure'){const infra=await api('infra-status'),nodes=infra.nodes||[],online=nodes.filter(n=>n.online);if(online.length)return pass(online.map(n=>(n.name||n.address)+' '+(n.state||'online')).join(' · '));if(nodes.length)return warn('Genesis known but not reachable / Γνωστό Genesis χωρίς σύνδεση');const a=await api('network'),list=a.Stations||[];return !list.length?['NOT TESTED','No Genesis and no station / Χωρίς Genesis και χωρίς Station']:list.some(x=>x.Health.startsWith('Online'))?pass(list.map(x=>x.Role+' '+(x.Health.startsWith('Online')?'Online':'Offline')).join(' · ')):warn('No verified route / Χωρίς επιβεβαιωμένη διαδρομή')}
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
  if(s.Self.Engine!=='cpu'&&s.Self.Mode==='on')return ['SKIPPED','busy']
  const result=k==='WebGL2'?await glBenchmark():await benchmark()
  return warn((/swiftshader|llvmpipe|fallback|software|lavapipe|warp/i.test(result)?'software':'physical GPU unconfirmed')+' · '+(result.match(/\d+\.\d+ ms/)?.[0]||'pixel check')+' · name is not proof of a physical adapter')
 }
 if(k==='Heap')return pass((await api('memory'))+' B Go heap')
 if(k==='Temperature')return h.Temp?pass(h.Temp+' °C'):na
 if(k==='Power')return h.Power?pass(h.Power+' W sample'):na
 if(k==='Stability'){for(let i=0;i<10&&!abort;i++){await api('status');await delay(300)}return abort?['SKIPPED','stop']:pass('10 local probes')}
 if(k==='NAT')return skip
 if(['P2P','LAN','Internet','Relay'].includes(k)){
  const p=ps.find(x=>k==='P2P'||x.Route===({LAN:'private',Internet:'external',Relay:'relay'})[k]||(k==='Relay'&&(x.Route==='relay'||x.Transport==='Relay')))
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
