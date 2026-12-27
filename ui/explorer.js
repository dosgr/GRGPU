// SPDX-License-Identifier: AGPL-3.0-only
(function(){
 const tr=(a,b)=> (document.documentElement.lang==='el'||(!localStorage.lang && navigator.language.startsWith('el')))?a:b
 const box=document.getElementById('explorer')
 if(!box) return
 const esc=s=>String(s??'').replace(/[&<>"']/g,ch=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[ch]))
 async function load(){
  try{
   const data=await call('network-explorer')
   const n=data.network||{}
   const clients=data.clients||[]
   box.innerHTML=`<h2>GRGPU ∞ Network Explorer</h2>
    <p>${tr('Μερική εικόνα από τους Genesis που απαντούν. Δεν είναι πλήρης παγκόσμια καταμέτρηση.','Partial view from Genesis nodes that answered. This is not a complete global census.')}</p>
    <div class="a6dash">
     <div><span>${tr('Κατάσταση δικτύου','Network status')}</span><b>${n.connected?tr('Συνδεδεμένο','Connected'):tr('Εκτός','Offline')}</b></div>
     <div><span>${tr('Υποδομή','Infrastructure')}</span><b>${n.active||'—'}</b></div>
     <div><span>${tr('Δημόσιοι clients','Public clients')}</span><b>${n.publicClients||0}</b></div>
     <div><span>Genesis</span><b>${n.genesisOnline||0}</b></div>
     <div><span>CPU / GPU / NPU</span><b>${n.cpuThreads} · ${n.gpus} · ${n.npu}</b></div>
    </div>
    <p>${data.privacy||''}</p>
    <div class="buttons"><input id="explorerSearch" placeholder="${tr('Αναζήτηση','Search')}"><select id="explorerSort"><option value="nick">${tr('Ψευδώνυμο','Nickname')}</option><option value="state">${tr('Κατάσταση','State')}</option></select></div>
    <div id="explorerList"></div>
    <details><summary>${tr('Η δημόσια παρουσία μου','My public presence')}</summary>
     <p>${tr('Η δημόσια εμφάνιση θέλει συγκατάθεση. Δεν δίνει άδεια χρήσης των πόρων.','Public presence needs consent. It does not authorize use of this computer.')}</p>
     <label>${tr('Ορατότητα','Visibility')} <select id="vis"><option>private</option><option>public</option><option>friends</option></select></label>
     <label>${tr('Ψευδώνυμο','Nickname')} <input id="nick"></label>
     <label><input type="checkbox" id="showId"> ${tr('Δημόσιο ID','Public ID')}</label>
     <label><input type="checkbox" id="showHw"> ${tr('Hardware','Hardware')}</label>
     <button id="saveVis">${tr('Αποθήκευση','Save')}</button>
    </details>`
   const settings=data.settings||{}
   const vis=document.getElementById('vis'); if(vis) vis.value=settings.visibility||'private'
   const nick=document.getElementById('nick'); if(nick) nick.value=settings.nick||''
   document.getElementById('saveVis').onclick=async()=>{
    await call('presence-set',{visibility:vis.value,nick:nick.value,showIdentity:document.getElementById('showId').checked,showHardware:document.getElementById('showHw').checked,acceptCollab:true,friends:settings.friends||[],blocked:settings.blocked||[]})
    await load()
   }
   const paint=()=>{
    const q=(document.getElementById('explorerSearch').value||'').toLowerCase()
    const sort=document.getElementById('explorerSort').value
    const rows=clients.filter(c=>!q||`${c.nick||''} ${c.id||''} ${c.role||''}`.toLowerCase().includes(q)).sort((a,b)=>String(a[sort]||'').localeCompare(String(b[sort]||'')))
    document.getElementById('explorerList').innerHTML=rows.length?rows.map(c=>`<p><b>${esc(c.nick||c.id)}</b> · ${esc(c.state||'Unknown')} · ${esc(c.role||'')} · ${esc(c.version||'')}<br>${esc(c.cpu||'Unknown')} · ${esc(c.gpu||'Unknown')} · RAM ${esc(c.ram||'Unknown')}<br><button data-to="${esc(c.device)}" data-kind="connect">Connect</button> <button data-to="${esc(c.device)}" data-kind="request">Request Computing Power</button> <button data-to="${esc(c.device)}" data-kind="offer">Offer Computing Power</button> <button data-to="${esc(c.device)}" data-kind="block">Block Node</button></p>`).join(''):`<p>${tr('Δεν υπάρχουν δημόσιοι clients σε αυτή τη μερική προβολή.','No public clients in this partial view.')}</p>`
    box.querySelectorAll('button[data-to]').forEach(btn=>btn.onclick=async()=>{
     if(btn.dataset.kind==='block'){
      const blocked=[...(settings.blocked||[]),btn.dataset.to]
      await call('presence-set',{...settings,blocked})
      await load()
      return
     }
     const res=await call('connect-public',{to:btn.dataset.to,kind:btn.dataset.kind})
     alert(res.note||'sent')
    })
   }
   document.getElementById('explorerSearch').oninput=paint
   document.getElementById('explorerSort').onchange=paint
   paint()
  }catch(e){ box.textContent=e.message }
 }
 document.getElementById('openExplorer')?.addEventListener('click',()=>{box.hidden=false;load()})
 load()
})()
