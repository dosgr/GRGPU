'use strict';
(function(){
 const tr=(a,b)=> (document.documentElement.lang==='el'||(!localStorage.lang && navigator.language.startsWith('el')))?a:b
 let notice=''
 function setNotice(text){
  notice=text
  const st=document.getElementById('a6status')
  if(st) st.textContent=text
 }
 function token(){
  return sessionStorage.token||''
 }
 async function call(path, body={}){
  const r=await fetch('/api/'+path,{method:'POST',headers:{'X-Genesis':token()},body:JSON.stringify(body)})
  if(!r.ok) throw Error(await r.text())
  return r.json()
 }
 window.call=call
 function show(title, html, button, fn){
  if(window.grgpuDialog) window.grgpuDialog(title, html, button, fn|| (async()=>{}))
  else alert(title)
 }
 function fail(e){
  const box=document.getElementById('a6status')
  if(box) box.textContent=e.message||String(e)
  else alert(e.message||String(e))
 }
 async function refresh(){
  try{
   const s=await call('alpha6')
   const box=document.getElementById('a6dash')
   if(!box) return
   const id=s.confirmed?tr('Έτοιμη','Ready'):(s.identity?tr('Προσωρινή','Temporary'):tr('Δεν υπάρχει','Missing'))
   const link=s.mesh?tr('Υποδομή συνδεδεμένη','Infrastructure connected'):(s.meshState==='reconnecting'?tr('Επανασύνδεση','Reconnecting'):s.meshState==='connecting'?tr('Σύνδεση','Connecting'):tr('Αυτόματη επιλογή','Automatic selection'))
   try{
    const infra=await call('infra-status')
    const boxi=document.getElementById('a6infra')
    if(boxi){
     const nodes=infra.nodes||[]
     const label=s=>({online:tr('Σε σύνδεση','Online'),offline:tr('Εκτός','Offline'),connecting:tr('Σύνδεση','Connecting'),reconnecting:tr('Επανασύνδεση','Reconnecting'),'active-relay':tr('Ενεργό Relay','Active Relay'),'standby-relay':tr('Εφεδρικό Relay','Standby Relay'),unreachable:tr('Μη προσβάσιμο','Unreachable'),incompatible:tr('Ασύμβατο','Incompatible')})[s]||tr('Εκτός','Offline')
     boxi.innerHTML=nodes.length?nodes.map(n=>`<div><span>${n.name||'Infrastructure node'}</span><b>${label(n.state|| (n.online?'online':'offline'))}</b><span>${n.class||''} · ${n.latencyMs} ms · ${n.protocol||''} · peers ${n.peers||0}</span></div>`).join(''):`<div><span>${tr('Υποδομή','Infrastructure')}</span><b>${tr('Καμία διεύθυνση','No address set')}</b></div>`
    }
   }catch(e){}
   const m=s.meter||{}
   const c=s.contribution||{}
   box.innerHTML=`<div><span>${tr('Ταυτότητα','Identity')}</span><b>${id}</b></div>
    <div><span>${tr('Πειραματικά credits','Experimental credits')}</span><b>${s.credits}</b></div>
    <div><span>${tr('Επαληθευμένα chunks','Verified chunks')}</span><b>${m.verifiedChunks||0}</b></div>
    <div><span>${tr('Κατάσταση δικτύου','Network Status')}</span><b>${link}</b></div>
    <div><span>${tr('Συνδεδεμένη υποδομή','Connected Infrastructure')}</span><b>${s.mesh?esc(s.relay):link}</b></div>
    <div><span>${tr('Οι πόροι μου','My Resources')}</span><b>${s.sharing==='on'?tr('Παροχή ενεργή','Sharing on'):s.sharing==='paused'?tr('Παύση','Paused'):tr('Τοπικοί','Local')}</b></div>
    <div><span>${tr('Οι συνεισφορές μου','My Contributions')}</span><b>${c.developmentUnits||0}</b></div>
    <div><span>${tr('Ιδιωτική ομάδα · δοκιμαστικά credits','Private group · test credits')}</span><b>+${s.testPlus} / −${s.testMinus}</b></div>
    <div><span>${tr('Ενεργές αναθέσεις','Active requests')}</span><b>${s.activeJob?1:0}</b></div>
    <div><span>${tr('Συνεισφορά 1%','1% contribution')}</span><b>${tr('Υποχρεωτική όταν μοιράζεσαι','Mandatory while sharing')}</b><span>${tr('Μονάδες ανάπτυξης','Development units')}: ${c.developmentUnits||0}</span></div>`
   const st=document.getElementById('a6status')
   if(st) st.textContent=notice||tr('Τα credits είναι πειραματικά. Το 1% αφορά μόνο την ισχύ που προσφέρεις και δεν απενεργοποιείται.','Credits are experimental. The 1% applies only to compute you offer and cannot be turned off.')
  }catch(e){}
 }
 const id=document.getElementById('a6id')
 if(id) id.onclick=async()=>{
  try{
   const st=await call('identity-status')
   if(st.root && st.confirmed){
    show(tr('Ταυτότητα','Identity'), '<p>'+tr('Η ταυτότητα υπάρχει. Το Recovery QR δεν αλλάζει με το υπόλοιπο.','Identity exists. The Recovery QR does not change with the balance.')+'</p>', 'OK')
    return
   }
   show(tr('Recovery QR','Recovery QR'), '<p>'+tr('Το Recovery QR είναι το μοναδικό μέσο ανάκτησης. Όποιος το έχει ελέγχει την ταυτότητα. Αν χαθεί μαζί με το ριζικό κλειδί, κανείς δεν μπορεί να την επαναφέρει.','The Recovery QR is the only recovery method. Anyone who has it controls the identity. If it and the root key are lost, nobody can restore it.')+'</p>', tr('Συνέχεια','Continue'), async()=>{
    if(!st.root) await call('identity-create')
    const qr=await call('identity-qr')
    const img='data:image/png;base64,'+qr.png
    setTimeout(()=>show(tr('Αποθήκευσε το Recovery QR','Save the Recovery QR'), '<p>'+tr('Αποθήκευσε την εικόνα πριν συνεχίσεις.','Save the image before you continue.')+'</p><p><img alt="Recovery QR" src="'+img+'"></p><p><a download="grgpu-recovery-qr.png" href="'+img+'"><button type="button">'+tr('Αποθήκευση Recovery QR ως PNG','Save Recovery QR as PNG')+'</button></a></p>', tr('Το αποθήκευσα','I saved it'), async()=>{
     await call('identity-confirm')
     await refresh()
    }), 20)
   })
  }catch(e){ fail(e) }
 }
 function decodeQRFile(file){
  return new Promise((resolve,reject)=>{
   if(!file) return reject(Error(tr('Διάλεξε εικόνα PNG.','Choose a PNG image.')))
   const url=URL.createObjectURL(file)
   const img=new Image()
   img.onload=()=>{
    const canvas=document.createElement('canvas')
    canvas.width=img.naturalWidth; canvas.height=img.naturalHeight
    const ctx=canvas.getContext('2d')
    ctx.drawImage(img,0,0)
    const pixels=ctx.getImageData(0,0,canvas.width,canvas.height)
    URL.revokeObjectURL(url)
    const code=window.jsQR&&jsQR(pixels.data,pixels.width,pixels.height)
    if(!code||!code.data) return reject(Error(tr('Δεν διαβάστηκε QR από την εικόνα.','No QR was read from the image.')))
    resolve(code.data.trim())
   }
   img.onerror=()=>{ URL.revokeObjectURL(url); reject(Error(tr('Η εικόνα δεν ανοίγει.','The image could not be opened.'))) }
   img.src=url
  })
 }
 function bindQRImport(kind){
  const file=document.getElementById('qrFile')
  const drop=document.getElementById('qrDrop')
  const box=document.getElementById(kind==='recovery'?'recoveryPaste':'pairPaste')
  const take=async f=>{
   try{
    const text=await decodeQRFile(f)
    if(kind==='recovery'&&!text.startsWith('grgpu-recovery-v1.')) throw Error(tr('Αυτό δεν είναι Recovery QR.','This is not a Recovery QR.'))
    if(kind==='pair'&&!text.startsWith('grgpu-test-pair-v1.')) throw Error(tr('Αυτό δεν είναι Developer Pairing QR.','This is not a Developer Pairing QR.'))
    if(box) box.value=text
   }catch(e){ const err=document.getElementById('modalErr'); if(err) err.textContent=e.message }
  }
  if(file) file.onchange=()=>take(file.files[0])
  if(drop){
   drop.ondragover=e=>{ e.preventDefault() }
   drop.ondrop=e=>{ e.preventDefault(); take(e.dataTransfer.files[0]) }
  }
 }
 const rec=document.getElementById('a6recover')
 if(rec) rec.onclick=()=>{
  show(tr('Ανάκτηση','Recover'), '<p>'+tr('Επικόλλησε το περιεχόμενο του Recovery QR, διάλεξε PNG ή σύρε την εικόνα εδώ.','Paste the Recovery QR content, choose a PNG, or drop the image here.')+'</p><textarea id="recoveryPaste" rows="4"></textarea><p><input id="qrFile" type="file" accept="image/png,image/*"></p><p id="qrDrop">'+tr('Άφησε εδώ το PNG του Recovery QR.','Drop the Recovery QR PNG here.')+'</p>', tr('Ανάκτηση','Recover'), async()=>{
   const payload=document.getElementById('recoveryPaste').value.trim()
   if(!payload.startsWith('grgpu-recovery-v1.')) throw Error(tr('Αυτό δεν είναι Recovery QR.','This is not a Recovery QR.'))
   const got=await call('identity-recover',{recovery:payload})
   document.getElementById('recoveryPaste').value=''
   await refresh()
   if(!got.root) throw Error('recover failed')
   setNotice(tr('Η ταυτότητα ανακτήθηκε. Το Recovery QR δεν εμφανίζεται ξανά.','Identity recovered. The Recovery QR is not shown again.'))
  })
  setTimeout(()=>bindQRImport('recovery'),0)
 }
 const jobs=[
  ['mandelbrot-i32-v1','Mandelbrot','ready'],
  ['montecarlo-v1','Monte Carlo','ready'],
  ['image-resize-v1',tr('Αλλαγή μεγέθους εικόνας','Image resize'),'ready'],
  ['image-convert-v1',tr('Μετατροπή εικόνας','Image conversion'),'ready'],
  ['image-compress-v1',tr('Συμπίεση εικόνας','Image compression'),'experimental'],
  ['batch-image-v1',tr('Μαζική επεξεργασία εικόνων','Batch image processing'),'ready'],
  ['audio-convert-v1',tr('Επεξεργασία ήχου','Audio processing'),'experimental'],
  ['matrix-i32-v1',tr('Πράξεις πινάκων','Matrix operations'),'ready'],
  ['video','Video','planned'],
  ['rendering','Rendering','planned'],
  ['distributed-ai','Distributed AI','planned']
 ]
 // Keep only local field-test evidence. Never include API credentials, group keys, addresses or payloads.
 const transitions=[]
 let previous=''
 async function observe(){
  try{
   const s=state,m=await call('alpha6');if(!s)return setTimeout(observe,1500)
   const event={relay:m.mesh?m.relay:'',self:s.Self.ID,sharing:s.Self.Mode,reason:s.Reason,
    peers:(s.Peers||[]).map(p=>({id:p.ID,route:p.Route,permission:p.Authorized,mode:p.Mode,engine:p.Engine,busy:p.Busy})),
    job:s.Job.ID,done:s.Job.Done,total:s.Job.Total,plus:s.Plus,minus:s.Minus,pending:s.PendingReceipts}
   const key=JSON.stringify(event)
   if(key!==previous){transitions.push({at:Date.now(),...event});previous=key}
  }catch{if(previous!=='offline'){transitions.push({at:Date.now(),offline:true});previous='offline'}}
  if(transitions.length>500)transitions.shift()
  setTimeout(observe,1500)
 }
 observe()
 document.getElementById('fieldReport').onclick=async()=>{
  try{
   const availability=await call('providers'),s=await call('status'),m=await call('alpha6')
   const history=(s.History||[]).map(({Job,Peer,State,Direction,Y,Digest,At,MS,Attempt,Engine,Route,Relay})=>({Job,Peer,State,Direction,Y,Digest,At,MS,Attempt,Engine,Route,Relay}))
   const evidence={version:s.Version,at:Date.now(),self:s.Self.ID,platform:s.Self.HW.OS,relay:m.mesh?m.relay:'',availability,transitions,history,plus:s.Plus,minus:s.Minus,pending:s.PendingReceipts}
   const link=document.createElement('a')
   link.href=URL.createObjectURL(new Blob([JSON.stringify(evidence,null,2)],{type:'application/json'}))
   link.download='GRGPU-6d-'+s.Self.ID.slice(-8)+'-'+Date.now()+'.json'
   link.click()
   setTimeout(()=>URL.revokeObjectURL(link.href),3000)
  }catch(e){fail(e)}
 }
 const job=document.getElementById('a6job')
 if(job) job.onclick=async()=>{
  try{
   const options=jobs.map(([id,label,state])=>'<option value="'+id+'" '+(state==='planned'?'disabled':'')+'>'+label+(state==='ready'?'':' · '+state)+'</option>').join('')
   const providerHTML='<option value="">'+tr('Επίλεξε προορισμό','Choose destination')+'</option><option value="local">'+tr('Τοπική εκτέλεση','Local execution')+'</option>'
   const hint=tr('Αναζήτηση ιδιωτικών παρόχων…','Checking private providers…')
   const requestId=crypto.randomUUID().replaceAll('-','')
   show(tr('Νέα εργασία','New job'), '<label>'+tr('Εργασία','Workload')+'<select id="jobPick">'+options+'</select></label><label>'+tr('Εκτέλεση','Run on')+'<select id="jobWhere">'+providerHTML+'</select></label><label>'+tr('Αρχείο, αν η εργασία το χρειάζεται','File, if the job needs one')+'<input id="jobFile" type="file"></label><p>'+tr('Οι διαθέσιμες εργασίες είναι υλοποιημένες. Οι Planned δεν εκτελούνται.','Available jobs are implemented. Planned jobs do not run.')+'</p><label><input id="remoteCredits" type="checkbox">'+tr('Δοκιμαστικά credits για απομακρυσμένη εργασία','Test credits for remote work')+'</label><p id="jobNote">'+hint+'</p>', tr('Εκτέλεση','Run'), async()=>{
    const type=document.getElementById('jobPick').value
    const body={type,samples:2000,seed:7,chunk:0,chunks:1,width:256,height:128,quality:80}
    const file=document.getElementById('jobFile').files[0]
    const asBytes=async f=>{
     const buf=new Uint8Array(await f.arrayBuffer())
     let s=''
     for(const b of buf) s+=String.fromCharCode(b)
     return btoa(s)
    }
    if(type.startsWith('image')||type.startsWith('audio')){
     if(!file) throw Error(tr('Διάλεξε αρχείο.','Choose a file.'))
     body.input=await asBytes(file)
    }else if(type.startsWith('batch')){
     if(!file) throw Error(tr('Διάλεξε αρχείο.','Choose a file.'))
     const one=await asBytes(file)
     body.input=btoa(JSON.stringify([one,one]))
    }else if(type.startsWith('matrix')){
     body.input=btoa(JSON.stringify({n:2,a:[1,2,3,4],b:[5,6,7,8]}))
    }
    const where=document.getElementById('jobWhere').value
    if(!where)throw Error(tr('Επίλεξε προορισμό','Choose destination'))
    const local=where==='local'
    const res=local?await call('job-submit',body):await call('job-remote',{to:where,job:body,credits:document.getElementById('remoteCredits').checked,requestId})
    if(!res.verified||!res.jobId||res.provider!==where)throw Error('Missing execution evidence')
    if(!local){
     const result=Uint8Array.from(atob(res.output),c=>c.charCodeAt(0))
     const hash=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',result)),b=>b.toString(16).padStart(2,'0')).join('')
     if(hash!==res.digest)throw Error('Result digest mismatch')
    }
    setNotice(tr('Επαληθευμένη εργασία ','Verified job ')+type+' · '+res.jobId+' · '+where)
    await refresh()
   })
   const select=document.getElementById('jobWhere'),note=document.getElementById('jobNote')
   const reasons={permission:tr('Χρειάζεται άδεια CPU από τον πάροχο για το δικό σου Peer ID','Provider must grant CPU to your Peer ID'),
    inactive:tr('Η παροχή δεν έχει ξεκινήσει ή είναι σε παύση','Sharing off or paused'),busy:tr('Απασχολημένος','Busy'),
    engine:tr('Ενεργοποίησε CPU στον πάροχο','Select CPU on provider'),unconfirmed:tr('Αναμονή απάντησης','Waiting for capability reply'),
    reconnecting:tr('Επανασύνδεση ιδιωτικού peer','Reconnecting private peer'),ready:tr('Διαθέσιμος','Ready')}
   let fingerprint=null
   async function update(){
    if(!select.isConnected)return
    try{
     const data=await call('providers')
     if(!select.isConnected)return
     const key=JSON.stringify(data.providers)
     if(key!==fingerprint){
      const chosen=select.value
      while(select.options.length>2)select.remove(2)
      for(const p of data.providers)select.add(new Option('CPU · '+p.route+' · '+p.id,p.id))
      select.value=[...select.options].some(o=>o.value===chosen)?chosen:''
      fingerprint=key
     }
     note.textContent=data.peers.length?data.peers.map(p=>p.id+' · '+(p.route||'')+' · '+reasons[p.state]).join(' | '):
       tr('Δεν έχει βρεθεί ιδιωτικός peer. Έλεγξε το pairing.','No private peer yet. Check pairing.')
    }catch(e){
     while(select.options.length>2)select.remove(2)
     fingerprint=null
     note.textContent=String(e)
    }
    if(select.isConnected)setTimeout(update,1500)
   }
   await update()
  }catch(e){ fail(e) }
 }
 const help=document.getElementById('a6help')
 if(help) help.onclick=()=>{ location.href='/help.html' }
 const adv=document.getElementById('a6genesis')
 if(adv) adv.onclick=async()=>{
  let saved=[]
  try{ saved=((await call('infra-advanced')).nodes||[]).map(n=>n.address).filter(Boolean) }catch(e){}
  show(tr('Κόμβοι υποδομής','Infrastructure nodes'), '<p>'+tr('Εναλλακτική χειροκίνητη διεύθυνση. Η απλή χρήση βρίσκει τους κόμβους αυτόματα όταν είναι διαθέσιμοι.','Alternative manual address. Ordinary use finds nodes automatically when they are available.')+'</p><input id="infraAddr" value="'+(saved.join(', ')||'')+'">', 'OK', async()=>{
   const line=document.getElementById('infraAddr').value
   await call('genesis-set',{peers:line.split(',').map(s=>s.trim()).filter(Boolean)})
   await refresh()
  })
 }
 const pair=document.getElementById('a6pair')
 if(pair) pair.onclick=async()=>{
  try{
   const made=await call('test-pair-create')
   const img='data:image/png;base64,'+made.png
   show(tr('Developer pairing QR','Developer pairing QR'), '<p>'+tr('Αυτό το QR δεν είναι Recovery QR. Λήγει και μπορεί να ανακληθεί.','This QR is not a Recovery QR. It expires and can be revoked.')+'</p><p><img alt="Developer pairing QR" src="'+img+'"></p><textarea readonly>'+made.payload+'</textarea>', 'OK')
  }catch(e){ fail(e) }
 }
 const accept=document.getElementById('a6accept')
 if(accept) accept.onclick=()=>{
  show(tr('Αποδοχή Developer Pairing','Accept Developer Pairing'), '<p>'+tr('Επικόλλησε το Developer Pairing, διάλεξε το PNG ή σύρε την εικόνα. Αυτό δεν είναι Recovery QR.','Paste the Developer Pairing payload, choose the PNG, or drop the image. This is not a Recovery QR.')+'</p><textarea id="pairPaste" rows="4"></textarea><p><input id="qrFile" type="file" accept="image/png,image/*"></p><p id="qrDrop">'+tr('Άφησε εδώ το PNG του Developer Pairing.','Drop the Developer Pairing PNG here.')+'</p>', tr('Αποδοχή','Accept'), async()=>{
   const payload=document.getElementById('pairPaste').value.trim()
   if(!payload.startsWith('grgpu-test-pair-v1.')) throw Error(tr('Αυτό δεν είναι Developer Pairing.','This is not a Developer Pairing payload.'))
   const got=await call('test-pair-accept',{payload})
   document.getElementById('pairPaste').value=''
   if(!got.token) throw Error(tr('Η αποδοχή απέτυχε.','Accept failed.'))
   setNotice(tr('Το Developer Pairing έγινε δεκτό. Το token δεν εμφανίζεται.','Developer Pairing accepted. The token is not displayed.'))
  })
  setTimeout(()=>bindQRImport('pair'),0)
 }
 const stop=document.getElementById('a6stoptest')
 if(stop) stop.onclick=async()=>{
  if(!confirm(tr('Θα ανακληθούν οι τοπικές εξουσιοδοτήσεις δοκιμών. Αν υπάρχει διεύθυνση Genesis, θα σταλεί διακοπή στους Test Nodes που απαντούν. Συνέχεια;','Local test authorizations will be revoked. If a Genesis address is set, a stop will be sent to Test Nodes that answer. Continue?'))) return
  try{
   const got=await call('test-stop')
   await refresh()
   const remote=(got.remoteNotified||[]).length
   const failed=(got.remoteFailed||[]).length
   const text=tr('Οι δοκιμές σταμάτησαν. Οι τοπικές εξουσιοδοτήσεις ανακλήθηκαν: ','Tests stopped. Local authorizations revoked: ')+(got.localGrantsStopped||0)+'. '+tr('Απομακρυσμένες εξουσιοδοτήσεις που επιβεβαίωσαν τη διακοπή: ','Remote authorizations that confirmed the stop: ')+remote+'. '+tr('Απομακρυσμένες εξουσιοδοτήσεις χωρίς επιβεβαίωση: ','Remote authorizations without confirmation: ')+failed+'.'+(got.genesisConfigured===false?tr(' Δεν έχει οριστεί διεύθυνση Genesis, οπότε δεν στάλθηκε απομακρυσμένη διακοπή.',' No Genesis address is set, so no remote stop was sent.'):'')
   setNotice(text)
   show(tr('Διακοπή δοκιμών','Stop tests'), '<p>'+text+'</p><p>'+tr('Αν ένας απομακρυσμένος κόμβος δεν απάντησε, η εξουσιοδότησή του μένει μέχρι να λάβει τη διακοπή ή να λήξει.','If a remote node did not answer, its authorization remains until it receives the stop or the grant expires.')+'</p>', 'OK')
  }catch(e){ fail(e) }
 }
 setInterval(refresh, 4000); refresh()
})()
