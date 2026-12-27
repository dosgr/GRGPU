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
 const ram=eligible.reduce((t,p)=>t+(p.HW.Free||0),0),vram=eligible.reduce((t,p)=>t+(['webgpu','webgl2'].includes(p.Engine)?p.HW.VRAM:0),0)
 const dual=tr('Δηλωμένη RAM στην ανίχνευση','Free RAM at detection')+' '+mib(ram)+' · Σ VRAM '+mib(vram)+' '+tr('(ξεχωριστές συσκευές)','(separate devices)')
 $('swarm').innerHTML='<b>'+tr('Ιδιωτική ομάδα','Private swarm')+'</b> · '+dual+'<br>'+[...counts].map(([p,n])=>esc(short(p))+' '+n+' ('+Math.round(n*100/history.length)+'%)').join('　')+(rate?' · '+rate.toFixed(1)+' '+tr('τμήματα/s','tiles/s'):'')+(ttl?' · ETA ≈ '+ttl+'s':'')+(j.Recovered?' · ↻ '+j.Recovered:'')
 if(s.Self.HW.Displays?.length)$('self').insertAdjacentHTML('beforeend','<br>'+tr('Εικονική οθόνη','Virtual display')+' · '+esc(s.Self.HW.Displays.join(', ')))
 $('active').title=tr('Κλείσε τον κόμβο με Έξοδο','Use Quit to close the agent')
}
$('infra').onclick=async()=>{
 const net=await api('network')
 let genesis='<p id="genesisState">'+tr('Έλεγχος Genesis…','Checking Genesis…')+'</p>'
 try{
  const infra=await api('infra-status')
  const nodes=infra.nodes||[]
  const label=s=>({online:tr('Σε σύνδεση','Online'),offline:tr('Εκτός','Offline'),connecting:tr('Σύνδεση','Connecting'),reconnecting:tr('Επανασύνδεση','Reconnecting'),'active-relay':tr('Ενεργό Relay','Active Relay'),'standby-relay':tr('Εφεδρικό Relay','Standby Relay'),unreachable:tr('Μη προσβάσιμο','Unreachable'),incompatible:tr('Ασύμβατο','Incompatible')})[s]||tr('Εκτός','Offline')
  genesis='<div id="genesisState"><b>'+tr('Genesis υποδομή','Genesis infrastructure')+'</b><p>'+(infra.activeName?tr('Ενεργό relay: ','Active relay: ')+esc(infra.activeName):tr('Αυτόματη επιλογή των γνωστών κόμβων Genesis.','Automatic selection of the known Genesis nodes.'))+'</p>'+(nodes.length?nodes.map(n=>'<p>'+esc(n.name||'Infrastructure node')+' · '+label(n.state|| (n.online?'online':'unreachable'))+' · '+esc(n.protocol||'')+' · '+(n.latencyMs??'—')+' ms</p>').join(''):'<p>'+tr('Δεν υπάρχει γνωστός κόμβος Genesis.','No known Genesis node.')+'</p>')+'</div>'
 }catch(e){genesis='<p id="genesisState">'+esc(e.message)+'</p>'}
 dialog(tr('Κέντρο υποδομών','Infrastructure Center'),
 genesis+'<details><summary>'+tr('Παλαιότερες κάρτες Relay','Legacy relay cards')+'</summary><h3>Rendezvous · Relay · Bundle</h3><p>'+tr('Η καθημερινή σύνδεση γίνεται με ID και κωδικό. Η κάρτα μένει για προχωρημένη ή κοινοτική υποδομή. Οι ενδιάμεσοι βλέπουν διευθύνσεις και κίνηση. Καμία θύρα router δεν ανοίγει χωρίς τη συγκατάθεσή σου.','Everyday connection uses an ID and a code. The card stays available for advanced or community infrastructure. Intermediaries see addresses and traffic. No router port opens without your consent.')+'</p><div id="netlist"></div><div id="netdiag"></div><textarea rows="3" placeholder="grgpu://station/…" id="cards"></textarea><p>'+tr('Πρόσθεσε κάρτα, μία ανά γραμμή, έως τέσσερις. Η αποθήκευση κρατά τις υπάρχουσες κάρτες και προσθέτει τις νέες.','Add a card, one per line, up to four. Saving keeps existing cards and adds the new ones.')+'</p><button id="clearStations">'+tr('Αφαίρεση όλων','Remove all')+'</button><label><input type="checkbox" id="mapPort"> '+tr('Άνοιγμα θύρας στον router με UPnP ή NAT-PMP. Απενεργοποιημένο από προεπιλογή. Ζητά ρητή συγκατάθεση και δεν γίνεται σιωπηλά.','Open a router port with UPnP or NAT-PMP. Off by default. Requires explicit consent and never runs silently.')+'</label><details><summary>'+tr('Προσφορά ιδιωτικής υποδομής','Host private infrastructure')+'</summary><p>'+tr('Έναρξη από αυτό το παράθυρο, χωρίς PowerShell. Διάλεξε σταθερή θύρα ή άφησε 0. Το GRGPU βρίσκει τη δημόσια IP όταν το STUN απαντά και ελέγχει την τοπική ακρόαση. Ο έλεγχος από τον ίδιο υπολογιστή δεν αποδεικνύει ότι άλλο δίκτυο μπορεί να συνδεθεί.','Start from this window. Choose a fixed port or leave 0. GRGPU learns the public IP when STUN answers and checks the local listener. A same-computer check does not prove that another network can connect.')+'</p><select id="hostrole"><option>bundle</option><option>rendezvous</option><option>relay</option></select><label>'+tr('Σταθερή θύρα TCP','Fixed TCP port')+' <input id="hostPort" type="number" min="0" max="65535" value="0"></label><label>'+tr('Δημόσια IP, DNS ή host:θύρα','Public IP, DNS or host:port')+' <input id="advertise" placeholder="203.0.113.10:port"></label><p id="publicHint"></p><label><input type="checkbox" id="hostMap"> '+tr('Χαρτογράφηση θύρας Station','Map the Station port')+'</label><button id="offer">'+tr('Έναρξη υποδομής','Start hosting')+'</button><button class="stop" id="endoffer">'+tr('Διακοπή υποδομής','Stop hosting')+'</button><button id="copyCard" hidden>'+tr('Αντιγραφή συνδέσμου','Copy link')+'</button><textarea id="privateCard" hidden rows="4" readonly></textarea><p id="hostErr" role="alert"></p></details></details>',tr('Προσθήκη καρτών','Add cards'),async()=>{
 const Cards=$('cards').value.trim()
 if(!Cards)throw Error(tr('Κλείσε με ✕ ή επικόλλησε κάρτα','Close with ✕ or paste a card'))
 await api('stations',{Cards})
 })
 const paint=data=>{
 if(!$('netlist'))return
 $('netlist').textContent=(data.Stations||[]).map(x=>x.Role+' · '+x.Pin.slice(0,12)+' · '+x.Health).join(' / ')||tr('Χωρίς κάρτες · μόνο άμεση σύνδεση','No cards · direct only')
 if(data.Host)$('netlist').textContent+=' | '+data.Host.Role+' TCP '+data.Host.Port+' · '+data.Host.Bytes+' B · '+data.Host.Active+' '+tr('συνδέσεις','connections')
 const cand=(data.Candidates||data.Host?.Candidates||[]).join(', ')
 const host=data.Host||{}
 $('netdiag').textContent=tr('NAT','NAT')+' · '+(data.NAT||host.NAT||'—')+' · '+(host.NATConfidence||tr('εκτίμηση','estimate'))+' · '+tr('Πρόσβαση','Reach')+' · '+(host.Reach||tr('ανεπιβεβαίωτη','unconfirmed'))+' · '+tr('Δημόσια IP','Public IP')+' · '+(data.PublicIP||host.Mapped||tr('άγνωστη','unknown'))+' · '+tr('Διαδρομή','Route')+' · '+(data.Route||tr('άγνωστη','unknown'))+(cand?' · '+cand:'')+((data.Tried||[]).length?' · '+tr('Δοκιμές','Tried')+': '+(data.Tried||[]).slice(-4).join(' | '):'')
 if($('publicHint'))$('publicHint').textContent=tr('Ανιχνευμένη δημόσια IP','Detected public IP')+': '+(data.PublicIP||tr('δεν επιβεβαιώθηκε ακόμη','not confirmed yet'))
 if($('mapPort'))$('mapPort').checked=!!data.MapPort
 $('offer').disabled=!!data.Host;$('endoffer').disabled=!data.Host
 if(data.Card&&$('privateCard')){$('privateCard').hidden=false;$('privateCard').value=data.Card;if($('copyCard'))$('copyCard').hidden=false}
 }
 paint(net)
 const timer=setInterval(async()=>{if(!$('netlist'))return clearInterval(timer);try{paint(await api('network'))}catch{clearInterval(timer)}},2000)
 $('clearStations').onclick=async()=>{if(confirm(tr('Διαγραφή καρτών;','Clear all cards?'))){await api('stations',{Cards:'',Replace:true});$('modal').close()}}
 $('mapPort').onchange=async()=>{try{await api('map-port',{Enable:$('mapPort').checked});paint(await api('network'))}catch(e){$('mapPort').checked=false;$('modalErr').textContent=e.message}}
 $('offer').onclick=async()=>{try{$('hostErr').textContent='';const port=+$('hostPort').value;const card=await api('host-start',{Role:$('hostrole').value,Listen:port?':'+port:':0',Limit:32,Minutes:60,MiB:512,KiBs:2048,Advertise:$('advertise').value.trim(),MapPort:$('hostMap').checked});$('privateCard').hidden=false;$('privateCard').value=card;$('copyCard').hidden=false;paint(await api('network'))}catch(e){$('hostErr').textContent=e.message;$('modalErr').textContent=e.message}}
 $('copyCard').onclick=()=>navigator.clipboard.writeText($('privateCard').value)
 $('endoffer').onclick=async()=>{await api('host-stop');$('privateCard').hidden=true;$('privateCard').value='';$('copyCard').hidden=true;paint(await api('network'))}
}
$('why').onclick=async()=>{
 const net=await api('network'),list=net.Stations||[],ps=state.Peers||[],ready=ps.filter(p=>p.Mode==='on'&&p.Authorized)
 let guide=ps.length?ready.length?tr('Υπάρχει ενεργός πάροχος. Δοκίμασε μία μικρή εργασία.','An approved provider is available. Try a small job.'):tr('Η σύνδεση λειτουργεί. Ο πάροχος πρέπει να εγκρίνει το πλήρες ID και να πατήσει Έναρξη.','Connected. Ask the provider to grant your full ID and press Start.'):tr('Δεν έχει βρεθεί κόμβος. Δημιούργησε κωδικό στον υπολογιστή που έχει προσβάσιμη υποδομή και σύνδεσε τον άλλον με ID και κωδικό. Το GRGPU δοκιμάζει LAN, άμεση σύνδεση και μετά Relay.','No peer found. Create a code on the computer that has reachable infrastructure, then connect the other with ID and code. GRGPU tries LAN, a direct path, then Relay.')
 const paths=[]
 for(const p of ps.slice(0,4)){try{paths.push(esc(p.Route)+' · '+(await api('ping',{ID:p.ID}))/1000+' ms')}catch{paths.push(tr('Αποσυνδέθηκε','Disconnected'))}}
 dialog(tr('Γιατί δεν συνδέομαι;','Why can’t I connect?'),'<b>'+guide+'</b><p>DHT '+state.DHT+' · PEX '+state.PEX+' · mDNS '+(state.LAN?'ON':'OFF')+'</p><p>'+tr('Περιβάλλον','Environment')+' · '+esc(net.NAT||'—')+' · '+esc((net.Host&&net.Host.NATConfidence)||'')+' · '+tr('Πρόσβαση','Reach')+' · '+esc((net.Host&&net.Host.Reach)||tr('ανεπιβεβαίωτη','unconfirmed'))+' · '+tr('Διαδρομή','Route')+' · '+esc(net.Route||'—')+'</p><p>'+esc((net.Candidates||[]).join(' · '))+'</p><p>'+(net.Tried||[]).map(esc).join('<br>')+'</p><p>'+paths.join('<br>')+'</p><p>'+list.map(x=>esc(x.Role+' · '+x.Health)).join('<br>')+'</p><p>'+tr('Έλεγξε τη σωστή ώρα και το ID του παραλήπτη. Κάθε νέα πρόσκληση αντικαθιστά την προηγούμενη. Ο εκδότης πρέπει να μείνει ανοιχτός. Αν η κάρτα δείχνει ιδιωτική διεύθυνση, βάλε τη δημόσια IP ή τη θύρα προώθησης στο πεδίο διαφήμισης και δημιούργησε νέα κάρτα. Το STUN βρίσκει την εξωτερική IP, δεν ανοίγει θύρα. Η αποτυχία από μόνη της δεν αποδεικνύει CGNAT.','Check both clocks and the recipient ID. New invitations replace older ones. Keep the issuer running. If the card shows a private address, enter the public IP or forwarded port in the advertise field and issue a new card. STUN learns the external IP and does not open a port. Failure alone does not prove CGNAT.')+'</p>','OK',()=>{})
}
$('recover').onclick=()=>{
 const ids=[...new Set(state.History.filter(e=>e.Direction==='job'&&['failed','cancelled'].includes(e.State)).map(e=>e.Job))]
 if(!ids.length)return alertText(tr('Δεν υπάρχουν αποτυχημένες ή ακυρωμένες εργασίες.','No cancelled or failed jobs.'))
 dialog(tr('Ανάκτηση εργασίας','Recover job'),tr('Επανέλεγχος αποθηκευμένων τμημάτων, επανυπολογισμός υπολοίπων με το ίδιο προφίλ και νέα ταυτότητα εργασίας.','Recheck saved tiles, recompute missing tiles with original settings and a new job ID.')+'<select id="prior">'+ids.map(x=>'<option value="'+esc(x)+'">'+esc(short(x))+'</option>').join('')+'</select>',tr('Εκτέλεση','Run'),()=>api('recover',{ID:$('prior').value}))
}
