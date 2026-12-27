// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
'use strict'
const $=id=>document.getElementById(id)
let token=location.hash.slice(1)||sessionStorage.token||''
if(token){sessionStorage.token=token;history.replaceState(null,'','/')}
let el=localStorage.lang?localStorage.lang==='el':navigator.language.startsWith('el'), state, tab='peers', onOK,last='',timer,online=true,init=false
const tr=(a,b)=>el?a:b,esc=x=>String(x??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';')
const mib=x=>x?(x/1024).toFixed(1)+' GiB':'—',short=s=>s?s.slice(-10):'—',degrees=h=>h.Temp?h.Temp.toFixed(1)+' °C':'—'
const mode=s=>({on:tr('Ενεργό','On'),paused:tr('Σε παύση','Paused'),off:tr('Κλειστό','Off')})[s]||'—'
let transitioning=false
async function api(path,body={}){
 const r=await fetch('/api/'+path,{method:'POST',headers:{'X-Genesis':token,'X-GRGPU-Dashboard':'1'},body:JSON.stringify(body)})
 if(!r.ok)throw Error((await r.text()).slice(0,160)||'Access denied')
 const value=await (path==='output'?r.blob():r.json())
 if(['join','meet','rotate'].includes(path)&&value.next){
  transitioning=true
  clearInterval(timer)
  alertText(tr('Αλλαγή ομάδας…','Switching group…'))
  for(let i=0;i<120;i++){
   await new Promise(resolve=>setTimeout(resolve,250))
   try{
    const next=await fetch('/api/status',{method:'POST',headers:{'X-Genesis':value.next},body:'{}'})
    if(next.ok){sessionStorage.token=value.next;location.reload();return value}
   }catch{}
  }
  throw Error(tr('Άνοιξε ξανά το Dashboard. Έλεγξε την ομάδα πριν κάνεις νέα σύνδεση.','Reopen the dashboard and check the group before pairing again.'))
 }
 return value
}
function alertText(s){$('alert').textContent=s;$('alert').hidden=!s}
async function refresh(){
 if(transitioning)return
 try{state=await api('status');if(!online)alertText('');online=true;draw()}
 catch(e){if(transitioning)return;online=false;alertText(tr('Ο κόμβος δεν αποκρίνεται. Άνοιξε ξανά το GRGPU από τον υπολογιστή.','Node unavailable. Reopen GRGPU from the desktop.'));$('con').textContent='Offline';$('status').textContent='—'}
}
async function action(op){try{await api(op);alertText('');await refresh()}catch(e){alertText(e.message)}}
function lang(){
 document.documentElement.lang=el?'el':'en';$('lang').textContent=el?'EN':'EL'
 document.querySelectorAll('[data-t]').forEach(x=>x.textContent=x.dataset.t.split('|')[el?0:1]);if(state)draw()
}
$('lang').onclick=()=>{el=!el;localStorage.lang=el?'el':'en';lang()}
document.documentElement.classList.toggle('dark',localStorage.dark==='yes')
$('theme').onclick=()=>localStorage.dark=document.documentElement.classList.toggle('dark')?'yes':'no'
$('duty').oninput=()=>$('pct').textContent=$('duty').value+'%'
document.querySelectorAll('[data-tab]').forEach(b=>b.onclick=()=>{tab=b.dataset.tab;draw()})
function draw(){
 const s=state,me=s.Self,h=me.HW,ps=s.Peers||[],on=ps.filter(p=>p.Mode==='on'&&p.Authorized),busy=on.filter(p=>p.Busy),t=s.Traffic,j=s.Job
 if(!init){for(let k of ['Engine','Duty','Watts','Temp','Wh'])$(k.toLowerCase()).value=s.Policy[k];$('credits').checked=s.Policy.Credits;$('duty').oninput();init=true}
 if(window.swarmView)swarmView(s);$('network').textContent='SWARM  /  '+s.Group
 $('con').textContent='● '+h.OS+'  ·  '+short(me.ID)
 const cards=[
 [tr('ΣΥΝΔΕΣΕΙΣ','CONNECTED'),ps.length,on.length+' '+tr('πάροχοι','providers')],
 [tr('ΘΕΣΕΙΣ GPU / CPU','GPU / CPU SLOTS'),on.filter(p=>['webgpu','webgl2'].includes(p.Engine)).length+' / '+on.filter(p=>p.Engine==='cpu').length,busy.length+' '+tr('απασχολημένες','busy')],
 [tr('RAM ΠΑΡΟΧΩΝ','PROVIDER RAM'),mib(on.reduce((a,p)=>a+p.HW.RAM,0)),tr('εγκατεστημένη','installed')],
 [tr('ΚΙΝΗΣΗ','TRAFFIC'),'↓ '+(t.RateIn/1024).toFixed(1),'↑ '+(t.RateOut/1024).toFixed(1)+' KiB/s'],
 ['TEST CREDITS',s.Plus-s.Minus,'+'+s.Plus+' / −'+s.Minus+' · '+tr('εκκρεμούν ','pending ')+s.PendingReceipts+' · '+tr('χωρίς αξία','no cash value')]]
 $('metrics').innerHTML=cards.map(([a,b,c])=>'<div><small>'+a+'</small><b>'+b+'</b><span>'+c+'</span></div>').join('')
 $('self').innerHTML='<b>'+tr('Το ID μου','My ID')+'</b><br><span title="'+esc(me.ID)+'">'+esc(me.ID)+'</span><br><b>'+esc(h.CPU||h.OS)+'</b><br>'+h.Threads+' threads · '+mib(h.RAM)+' RAM<br>'+esc(h.GPU||tr('Άγνωστη GPU','Unknown GPU'))+' · '+mib(h.VRAM)+' VRAM<br>'+degrees(h)+' · '+(h.Power?h.Power.toFixed(1)+' W GPU':'— W')
 $('status').textContent=mode(me.Mode)+' · '+me.Engine.toUpperCase()+' '+(me.Busy?tr('· Εκτέλεση','· Running'):'')+' '+reasonText(s.Reason);displayGPU(s)
 $('use').textContent=tr('Εκτίμηση','Estimate')+' '+s.UsedWh.toFixed(3)+' / '+s.Policy.Wh+' Wh · '+tr('εργασίες παρόχου','provider jobs')
 $('start').disabled=me.Mode!=='off';$('pause').disabled=me.Mode==='off';$('stop').disabled=me.Mode==='off'
 $('pause').textContent=me.Mode==='paused'?tr('Συνέχεια','Resume'):tr('Παύση','Pause')
 for(let f of $('settings').elements)f.disabled=me.Mode!=='off'
 $('create').disabled=!!j.ID
 $('job').hidden=!j.ID
 if(j.ID){$('bar').max=j.Total;$('bar').value=j.Done;$('progress').textContent=short(j.ID)+' · '+j.Done+'/'+j.Total+' · '+j.Retries+' '+tr('επαναλήψεις','retries');$('hold').textContent=s.Paused?tr('Συνέχεια','Resume'):tr('Παύση','Pause')}
 document.querySelectorAll('[data-tab]').forEach(b=>b.classList.toggle('selected',tab===b.dataset.tab))
 let cols,rows
 if(tab==='peers'){
 cols=['Peer',tr('Παροχή','Sharing'),tr('Μηχανή','Engine'),'GPU','VRAM','CPU','RAM','°C',tr('Κανάλι','Channel')]
 rows=ps.map(p=>[short(p.ID),(p.Authorized?'✓ ':'')+mode(p.Mode)+(p.Busy?' ●':''),p.Engine+' '+p.Duty+'%',p.HW.GPU||'—',mib(p.HW.VRAM),p.HW.CPU,mib(p.HW.RAM),degrees(p.HW),(p.Route==='relay'?'Relay':p.Route==='private'?'LAN / VPN':p.Route==='loopback'?'Loopback':'Direct')+' · '+(p.Transport==='/tls/1.0.0'?'TLS 1.3':p.Transport==='Relay'?'E2E':p.Transport)])
 }else{
 cols=[tr('Ώρα','Time'),tr('Ροή','Flow'),tr('Εργασία','Job'),'Peer',tr('Σειρά','Row'),tr('Κατάσταση','State'),'ms']
 rows=s.History.filter(e=>tab==='all'||e.Direction===tab).map(e=>[new Date(e.At).toLocaleTimeString(),{in:'↓',out:'↑',job:'◆',credit:'+'}[e.Direction],short(e.Job),short(e.Peer),e.Direction==='job'?'—':e.Y,el?({accepted:'αποδοχή',running:'εκτέλεση',credited:'πίστωση',queued:'σε αναμονή',sent:'στάλθηκε',verified:'επαληθεύτηκε',retry:'επανάληψη',complete:'ολοκληρώθηκε',failed:'αποτυχία',cancelled:'ακύρωση'})[e.State]:e.State,e.MS])
 }
 $('head').innerHTML='<tr>'+cols.map(c=>'<th>'+c+'</th>').join('')+'</tr>'
 const body=rows.map(row=>'<tr>'+row.map(c=>'<td title="'+esc(c)+'">'+esc(c)+'</td>').join('')+'</tr>').join('')
 if($('rows').innerHTML!==body)$('rows').innerHTML=body
 $('blank').innerHTML=rows.length?'':tab==='peers'?tr('<b>Σύνδεσε δεύτερο υπολογιστή</b>Δημιούργησε κωδικό και στείλε το ID σου μαζί με τον κωδικό. Ο άλλος υπολογιστής ανοίγει Σύνδεση.','<b>Connect another computer</b>Create a code and send your ID with the code. The other computer opens Connect.'):tr('Δεν υπάρχουν εγγραφές.','No activity yet.')
 $('foot').textContent='DHT '+s.DHT+' · PEX '+s.PEX+' · mDNS '+(s.LAN?'ON':'OFF')+' · Relay '+(s.Relay?'ON':'OFF')+' · '+tr('Μόνο ιδιωτική ομάδα','Private group only')
 const done=s.History.find(e=>e.State==='complete'&&(!e.Type||e.Type==='mandelbrot-i32-v1'))
 if(done&&last!==done.Job){last=done.Job;api('output',{ID:last}).then(b=>{const url=URL.createObjectURL(b);let prev=$('recent').querySelector('img');if(prev)URL.revokeObjectURL(prev.src);$('recent').innerHTML='<img alt="Mandelbrot" src="'+url+'"><div><b>Mandelbrot · '+short(done.Job)+'</b><p>'+done.MS+' ms</p></div><a download="'+done.Job+'.png" href="'+url+'"><button>↓ PNG</button></a>'}).catch(()=>{})}
}
function dialog(title,content,button,fn){
 $('modalTitle').textContent=title;$('inside').innerHTML=content;$('modalErr').textContent='';$('ok').textContent=button;onOK=fn;$('modal').showModal()
}
$('close').onclick=()=>$('modal').close()
$('ok').onclick=async()=>{try{$('ok').disabled=true;if(typeof onOK==='function')await onOK();$('modal').close();await refresh()}catch(e){$('modalErr').textContent=e.message}finally{$('ok').disabled=false}}
window.grgpuDialog=dialog
$('create').onclick=()=>dialog(tr('Νέα εργασία','New job'),'<h3>Mandelbrot</h3><label>'+tr('Τρόπος','Mode')+'<select id="compute"><option value="remote">'+tr('Απομακρυσμένη ομάδα','Remote swarm')+'</option><option value="local">'+tr('Μόνο τοπική CPU','Local CPU only')+'</option><option value="cpu">CPU swarm</option><option value="hybrid">'+tr('Τοπική CPU + ομάδα','Local CPU + swarm')+'</option><option value="webgpu">GPU — WebGPU</option><option value="webgl2">GPU — WebGL2</option></select></label><p>'+tr('Προαιρετική επιλογή παρόχων','Optional provider filter')+'</p>'+(state.Peers||[]).filter(p=>p.Authorized).map(p=>'<label>'+esc(short(p.ID))+' · '+esc(p.Engine)+'<input type="checkbox" class="selected-peer" value="'+esc(p.ID)+'"></label>').join('')+'<p>'+tr('Η εικόνα χωρίζεται σε τμήματα 32 γραμμών. Ο υπολογιστής σου επανυπολογίζει κάθε τμήμα για έλεγχο. Για απομακρυσμένη εργασία χρειάζεται εγκεκριμένος πάροχος.','32-row tiles. This computer recomputes each tile for verification. Remote jobs require an approved provider.')+'</p><label>Pixels<select id="size"><option>256</option><option selected>512</option><option>1024</option></select></label><label>'+tr('Επαναλήψεις','Iterations')+'<select id="iters"><option>128</option><option selected>256</option><option>512</option><option>1024</option></select></label><label>Test credits<input type="checkbox" id="charge"></label>',tr('Ανάθεση','Submit'),async()=>{await api('dispatch',{Mode:$('compute').value,Targets:[...document.querySelectorAll('.selected-peer:checked')].map(x=>x.value),Type:'mandelbrot-i32-v1',Size:+$('size').value,Iterations:+$('iters').value,Credits:$('charge').checked});tab='out'})
$('start').onclick=()=>{if(!$('settings').reportValidity())return
 const p={Duty:+$('duty').value,Temp:+$('temp').value,Wh:+$('wh').value,Watts:+$('watts').value,Engine:$('engine').value,Credits:$('credits').checked}
 dialog(tr('Άδεια διαμοιρασμού','Allow sharing'),'<p>'+tr('Επιτρέπεις στα εγκεκριμένα μέλη της ομάδας να εκτελούν εργασία στη συσκευή σου μέχρι να επιλέξεις Διακοπή ή να κλείσεις τον κόμβο. Το κλείσιμο του παραθύρου δεν τερματίζει την υπηρεσία.','Allow approved group members to run work here until Stop or Quit. Closing this window does not stop the node.')+'</p><p>'+tr('Όσο μοιράζεσαι ισχύ, το 1% της ισχύος που προσφέρεις πηγαίνει στην ανάπτυξη του GRGPU. Δεν είναι χρέωση και δεν αφορά όλο τον υπολογιστή. Σταματά όταν σταματήσεις τον διαμοιρασμό.','While you share, 1% of the compute you offer supports GRGPU development. It is not a fee and it does not use the whole computer. It stops when sharing stops.')+'</p><b>'+p.Engine+' · '+p.Duty+'% · '+p.Wh+' Wh · '+(p.Temp?p.Temp+' °C':tr('χωρίς θερμικό όριο','no thermal limit'))+'</b><p>'+tr('Εκτίμηση ενέργειας βάσει ισχύος που όρισες. Το όριο χρόνου δεν εγγυάται ποσοστό GPU.','Energy is estimated from your watt setting. Duty cycle does not guarantee GPU utilization.')+'</p>',tr('Επιτρέπω','Allow'),async()=>{if(['webgpu','webgl2'].includes(p.Engine))await gpuStart(p);else await api('start',p)})}
$('pause').onclick=async()=>{
 const resume=state.Self.Mode==='paused'
 try{
  if(resume&&state.Policy.Engine!=='cpu')await gpuStart(state.Policy,true)
  else await api(resume?'resume':'pause')
  if(!resume)disposeGPU()
  await refresh()
 }catch(e){alertText(e.message)}
}
$('stop').onclick=async()=>{await action('stop');disposeGPU()}
$('gpuExport').onclick=gpuExport
$('hold').onclick=()=>action(state.Paused?'resume-job':'pause-job')
$('cancel').onclick=()=>action('cancel')
$('quit').onclick=()=>dialog(tr('Τερματισμός κόμβου','Quit node'),'<p>'+tr('Διακοπή και των δύο ρόλων.','Stop both roles.')+'</p>',tr('Έξοδος','Quit'),async()=>{try{await api('quit')}catch(e){if(e instanceof TypeError)throw Error(tr('Η έξοδος δεν επιβεβαιώθηκε','Quit unconfirmed'));throw e}
 transitioning=true;clearInterval(timer);sessionStorage.removeItem('token');token=''
 alertText(tr('Έγινε αποδοχή εξόδου. Κλείσε την καρτέλα.','Quit accepted. Close this tab.'));setTimeout(()=>window.close(),450)})
$('test').onclick=async()=>{try{$('gpuReport').textContent='WebGPU…';$('gpuReport').textContent=await benchmark()}catch(e){$('gpuReport').textContent=e.message}}
lang()
if(!token){
 dialog('GRGPU ∞', '<p>'+tr('Επικόλλησε τον τοπικό σύνδεσμο από την εντολή grgpu link. Κράτησέ τον ιδιωτικό.','Paste your local URL from grgpu link. Keep it private.')+'</p><textarea id="code"></textarea>','OK',async()=>{const u=new URL($('code').value.trim());if(u.origin!==location.origin||!/^#[a-f0-9]{64}$/.test(u.hash))throw Error('Local session only');token=u.hash.slice(1);await api('status');sessionStorage.token=token})
}
refresh();timer=setInterval(refresh,1500)
if('serviceWorker' in navigator)navigator.serviceWorker.register('/sw.js').catch(()=>{})

$('gl').onclick=async()=>{try{$('gpuReport').textContent=await glBenchmark()}catch(e){$('gpuReport').textContent=e.message}}
