// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT · see AUTHORS.md
function swarmView(s){
 const ps=s.Peers||[],j=s.Job,done=s.History.find(x=>x.Direction==='job'),id=j.ID||done?.Job
 const history=s.History.filter(x=>x.Job===id&&x.State==='verified')
 const counts=new Map()
 for(const e of history)counts.set(e.Peer,(counts.get(e.Peer)||0)+1)
 const elapsed=j.ID?Date.now()-j.Began:done?.MS,progress=j.Done||history.length
 const rate=progress&&elapsed>0?progress*1000/elapsed:0
 const ttl=j.ID&&progress>4&&rate&&elapsed>1500&&!s.Paused?Math.ceil((j.Total-progress)/rate):0
 const eligible=ps.filter(p=>p.Mode==='on'&&p.Authorized)
 const ram=eligible.reduce((t,p)=>t+(p.HW.Free||0),0),vram=eligible.reduce((t,p)=>t+(p.Engine==='webgpu'?p.HW.VRAM:0),0)
 const dual=tr('Δηλωμένη RAM στην ανίχνευση','Free RAM at detection')+' '+mib(ram)+' · Σ VRAM '+mib(vram)+' '+tr('(ξεχωριστές συσκευές)','(separate devices)')
 $('swarm').innerHTML='<b>'+tr('Ιδιωτική ομάδα','Private swarm')+'</b> · '+dual+'<br>'+[...counts].map(([p,n])=>esc(short(p))+' '+n+' ('+Math.round(n*100/history.length)+'%)').join('　')+(rate?' · '+rate.toFixed(1)+' '+tr('τμήματα/s','tiles/s'):'')+(ttl?' · ETA ≈ '+ttl+'s':'')+(j.Recovered?' · ↻ '+j.Recovered:'')
 if(s.Self.HW.Displays?.length)$('self').insertAdjacentHTML('beforeend','<br>'+tr('Εικονική οθόνη','Virtual display')+' · '+esc(s.Self.HW.Displays.join(', ')))
 $('active').title=tr('Κλείσε τον κόμβο με Έξοδο','Use Quit to close the agent')
}
$('infra').onclick=async()=>{
 const net=await api('network')
 dialog(tr('Κέντρο υποδομών','Infrastructure Center'),
 '<h3>Rendezvous · Relay · Bundle</h3><p>'+tr('Για σύνδεση μέσω Internet επικόλλησε την ίδια ιδιωτική κάρτα στα δύο μηχανήματα πριν από την πρόσκληση. Επιβεβαίωσε το κλειδί μέσω έμπιστου καναλιού. Οι ενδιάμεσοι βλέπουν διευθύνσεις και κίνηση.','For Internet access import the same private card on both computers before inviting. Verify the key over a trusted channel. Intermediaries see addresses and traffic.')+'</p><div id="netlist"></div><textarea rows="3" placeholder="grgpu://station/…" id="cards"></textarea><p>'+tr('Μία ανά γραμμή, έως τέσσερις. Η αποθήκευση αντικαθιστά όλες τις προηγούμενες κάρτες και διακόπτει τις παλιές διαδρομές.','One per line, up to four. Saving replaces all previous cards and disconnects old routes.')+'</p><button id="clearStations">'+tr('Αφαίρεση όλων','Remove all')+'</button><details><summary>'+tr('Προσφορά ιδιωτικής υποδομής','Host private infrastructure')+'</summary><p>'+tr('Ανοίγει προσωρινή θύρα TCP σε όλες τις διεπαφές. Μόνο έμπιστοι χρήστες. 32 συνδέσεις, 512 MiB ανά εκκίνηση, 2 MiB/s ανά κατεύθυνση κάθε ζεύγους, 60 λεπτά ανά ζεύγος. Δεν αλλάζει ο router.','Listens on an ephemeral TCP port on all interfaces. Trusted users only. 32 connections, 512 MiB per run, 2 MiB/s per direction per pair, 60 minutes per pair. Router unchanged.')+'</p><select id="hostrole"><option>bundle</option><option>rendezvous</option><option>relay</option></select><button id="offer">'+tr('Έναρξη υποδομής','Start hosting')+'</button><button class="stop" id="endoffer">'+tr('Διακοπή υποδομής','Stop hosting')+'</button><textarea id="privateCard" hidden rows="4" readonly></textarea></details>',tr('Αποθήκευση καρτών','Save cards'),async()=>{
 const Cards=$('cards').value.trim()
 if(!Cards)throw Error(tr('Κλείσε με ✕ ή επικόλλησε κάρτα','Close with ✕ or paste a card'))
 await api('stations',{Cards})
 })
 const paint=data=>{
 if(!$('netlist'))return
 $('netlist').textContent=(data.Stations||[]).map(x=>x.Role+' · '+x.Pin.slice(0,12)+' · '+x.Health).join(' / ')||tr('Χωρίς κάρτες · μόνο άμεση σύνδεση','No cards · direct only')
 if(data.Host)$('netlist').textContent+=' | '+data.Host.Role+' TCP '+data.Host.Port+' · '+data.Host.Bytes+' B · '+data.Host.Active+' '+tr('συνδέσεις','connections')
 $('offer').disabled=!!data.Host;$('endoffer').disabled=!data.Host
 }
 paint(net)
 const timer=setInterval(async()=>{if(!$('netlist'))return clearInterval(timer);try{paint(await api('network'))}catch{clearInterval(timer)}},2000)
 $('clearStations').onclick=async()=>{if(confirm(tr('Διαγραφή καρτών;','Clear all cards?'))){await api('stations',{Cards:''});$('modal').close()}}
 $('offer').onclick=async()=>{try{const card=await api('host-start',{Role:$('hostrole').value,Limit:32,Minutes:60,MiB:512,KiBs:2048});$('privateCard').hidden=false;$('privateCard').value=card;paint(await api('network'))}catch(e){$('modalErr').textContent=e.message}}
 $('endoffer').onclick=async()=>{await api('host-stop');$('privateCard').hidden=true;$('privateCard').value='';paint(await api('network'))}
}
$('why').onclick=async()=>{
 const net=await api('network'),list=net.Stations||[],ps=state.Peers||[],ready=ps.filter(p=>p.Mode==='on'&&p.Authorized)
 let guide=ps.length?ready.length?tr('Υπάρχει ενεργός πάροχος. Δοκίμασε μία μικρή εργασία.','An approved provider is available. Try a small job.'):tr('Η σύνδεση λειτουργεί. Ο πάροχος πρέπει να εγκρίνει το πλήρες ID και να πατήσει Έναρξη.','Connected. Ask the provider to grant your full ID and press Start.'):tr('Δεν έχει βρεθεί κόμβος. Σε διαφορετικά δίκτυα βάλε την ίδια κάρτα Bundle και στους δύο πριν δημιουργήσεις νέα πρόσκληση. Το Rendezvous μόνο του δεν προωθεί εργασίες.','No peer found. Across networks add the same Bundle card on both sides before issuing a fresh invite. Rendezvous alone cannot relay jobs.')
 const paths=[]
 for(const p of ps.slice(0,4)){try{paths.push(esc(p.Route)+' · '+(await api('ping',{ID:p.ID}))/1000+' ms')}catch{paths.push(tr('Αποσυνδέθηκε','Disconnected'))}}
 dialog(tr('Γιατί δεν συνδέομαι;','Why can’t I connect?'),'<b>'+guide+'</b><p>DHT '+state.DHT+' · PEX '+state.PEX+' · mDNS '+(state.LAN?'ON':'OFF')+'</p><p>'+paths.join('<br>')+'</p><p>'+list.map(x=>esc(x.Role+' · '+x.Health)).join('<br>')+'</p><p>'+tr('Έλεγξε τη σωστή ώρα και το ID του παραλήπτη. Κάθε νέα πρόσκληση αντικαθιστά την προηγούμενη. Ο εκδότης πρέπει να μείνει ανοιχτός. Έλεγξε αν ο τρίτος υπολογιστής δέχεται συνδέσεις στη θύρα TCP που δείχνει. Το NAT δεν προσδιορίζεται μόνο από την αποτυχία.','Check both clocks and the recipient ID. New invitations replace older ones. Keep the issuer running. Check that the third computer accepts connections on its displayed TCP port. Failure alone does not identify NAT.')+'</p>','OK',()=>{})
}
$('recover').onclick=()=>{
 const ids=[...new Set(state.History.filter(e=>e.Direction==='job'&&['failed','cancelled'].includes(e.State)).map(e=>e.Job))]
 if(!ids.length)return alertText(tr('Δεν υπάρχουν αποτυχημένες ή ακυρωμένες εργασίες.','No cancelled or failed jobs.'))
 dialog(tr('Ανάκτηση εργασίας','Recover job'),tr('Επανέλεγχος αποθηκευμένων τμημάτων, επανυπολογισμός υπολοίπων με το ίδιο προφίλ και νέα ταυτότητα εργασίας.','Recheck saved tiles, recompute missing tiles with original settings and a new job ID.')+'<select id="prior">'+ids.map(x=>'<option value="'+esc(x)+'">'+esc(short(x))+'</option>').join('')+'</select>',tr('Εκτέλεση','Run'),()=>api('recover',{ID:$('prior').value}))
}
