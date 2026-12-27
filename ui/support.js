// SPDX-License-Identifier: AGPL-3.0-only
(function(){
 const tr=(a,b)=> (document.documentElement.lang==='el'||(!localStorage.lang && navigator.language.startsWith('el')))?a:b
 const root=document.getElementById('supportRoot')
 if(!root) return
 const words={
  bitcoinKind:['Κρυπτονόμισμα','Cryptocurrency'],
  once:['Εφάπαξ υποστήριξη','One-time support'],
  monthly:['Μηνιαία συνδρομή','Monthly subscription'],
  monthlyNote:['Η χρέωση επαναλαμβάνεται κάθε μήνα μέσω Facebook.','This charge repeats every month through Facebook.'],
  copyAddress:['Αντιγραφή διεύθυνσης','Copy address'],
  copiedAddress:['Η διεύθυνση αντιγράφηκε.','Address copied.'],
  copyManual:['Αντιγράψτε την επιλεγμένη διεύθυνση.','Copy the selected address.'],
  revolutAction:['Μετάβαση στο Revolut','Continue to Revolut'],
  facebookAction:['Εγγραφή στο Facebook','Subscribe on Facebook']
 }
 const word=k=>words[k][document.documentElement.lang==='el'?0:1]
 async function render(){
  const cfg=await call('support-config')
  const cards=[]
  if(cfg.bitcoin&&cfg.bitcoin.enabled) cards.push(card('bitcoin','Bitcoin (BTC)',word('bitcoinKind'),cfg.bitcoin))
  if(cfg.revolut&&cfg.revolut.enabled) cards.push(card('revolut','Revolut',word('once'),cfg.revolut))
  if(cfg.facebook&&cfg.facebook.enabled) cards.push(card('facebook',tr('Συνδρομή Facebook','Facebook Subscription'),word('monthly'),cfg.facebook))
  root.innerHTML=`<details id="supportDonate"><summary>${tr('Υποστήριξη GRGPU ∞','Support GRGPU ∞')}</summary>
   <p>${tr('99% Κοινότητα. 1% Ανάπτυξη. 100% Ανοικτού κώδικα.','99% Community. 1% Development. 100% Open Source.')}</p>
   <div class="buttons">
    <button id="donateCompute">${tr('Δωρεά υπολογιστικής ισχύος','Donate Computing Power')}</button>
    <button id="supportDev">${tr('Υποστήριξη ανάπτυξης','Support Development')}</button>
    <a href="https://github.com/dosgr/GRGPU" target="_blank" rel="noreferrer">${tr('GitHub / Συνεισφορά στο GRGPU','GitHub / Contribute to GRGPU')}</a>
   </div>
   <details><summary>${tr('Εθελοντική δωρεά ισχύος','Voluntary compute donation')}</summary>
    <p>${tr('Η δωρεά είναι προαιρετική και σταματά όποτε το θελήσεις. Δεν είναι η υποχρεωτική συνεισφορά 1%.','Donation is optional and can be stopped at any time. It is not the mandatory 1% contribution.')}</p>
    <button id="donStart">${tr('Έναρξη','Start')}</button><button id="donPause">${tr('Παύση','Pause')}</button><button id="donStop" class="stop">${tr('Διακοπή','Stop')}</button>
    <p id="donState"></p>
   </details>
   <details class="support-options" id="financialSupport"><summary>${tr('Επιλογές προαιρετικής υποστήριξης','Optional Support Options')}</summary>
    <div class="payment-options">${cards.join('')}</div>
    <p class="support-note">${tr('Η υποστήριξη είναι απολύτως προαιρετική. Η εφαρμογή παραμένει ελεύθερη, δωρεάν και ανοικτού κώδικα για όλους. Η υποστήριξή σας δεν επηρεάζει τη λειτουργία ή τα αποτελέσματα της εφαρμογής.','Support is entirely optional. The application remains free and open-source for everyone. Your support does not affect the application\'s functionality or results.')}</p>
   </details>
   <details id="sponsorsBlock"><summary>${tr('Χορηγοί & Υποστηρικτές','Sponsors & Supporters')}</summary>
    <p>${tr('Δεν υπάρχουν ακόμη εγκεκριμένοι χορηγοί του GRGPU για δημόσια αναφορά.','No GRGPU sponsors have been approved for public listing yet.')}</p>
   </details>
   <details><summary>${tr('Εταιρική συμμετοχή','Corporate Participation')}</summary>
    <p>${tr('Εταιρείες, πανεπιστήμια και οργανισμοί μπορούν αργότερα να συμμετέχουν με συγκατάθεση. Δεν αποκτούν προνόμια στο πρωτόκολλο.','Companies, universities, and organizations may participate later with consent. They receive no protocol privileges.')}</p>
   </details>
   <p>GRGPU ∞ — Global Resources GPU<br>The BitTorrent of Computing Power.<br>The People's Supercomputer.<br>Computing Power Without Borders.<br>Born in Greece. Powered by the World.<br>Your GPU. Your Power. Your Freedom.<br>Install. Connect. Share. Compute. Earn.</p>
   <p>Original Concept, Design & Development: Lykourgos Kekempanos — Λυκ — Lyk.Gr — dOs.Gr<br>Created with the assistance of GPT.<br>Copyleft 2026–2027. AGPL v3 / CC BY-SA 4.0</p>
  </details>`
  root.querySelectorAll('[data-copy]').forEach(btn=>btn.onclick=async()=>{
   const address=btn.dataset.copy
   const status=btn.parentElement.querySelector('[role=status]')
   try{ await navigator.clipboard.writeText(address); status.textContent=word('copiedAddress') }
   catch(e){ status.textContent=word('copyManual') }
  })
  const state=async()=>{ const s=await call('donate-status'); const el=document.getElementById('donState'); if(el) el.textContent=s.state+' · '+s.units }
  document.getElementById('donStart').onclick=async()=>{ await call('donate-start',{confirm:true,minutes:60,duty:20}); await state() }
  document.getElementById('donPause').onclick=async()=>{ await call('donate-pause'); await state() }
  document.getElementById('donStop').onclick=async()=>{ await call('donate-stop'); await state() }
  document.getElementById('donateCompute').onclick=()=>document.getElementById('financialSupport').open=false
  state()
 }
 function card(key,name,kind,opt){
  const action=key==='bitcoin'?`<code>${opt.address}</code><button type="button" data-copy="${opt.address}">${word('copyAddress')}</button><p role="status"></p>`:`<a class="support-action" href="${opt.url}" target="_blank" rel="noopener noreferrer">${key==='revolut'?word('revolutAction'):word('facebookAction')}</a>`
  const note=key==='facebook'?`<p>${word('monthlyNote')}</p>`:''
  return `<article class="payment-method" data-method="${key}"><h3><img alt="" width="28" height="28" src="${opt.logo}"><span>${name}</span></h3><p>${kind}</p><img class="support-qr" alt="QR · ${name}" width="128" height="128" src="${opt.qr}">${note}${action}</article>`
 }
 render().catch(e=>{ root.textContent=e.message })
 document.getElementById('lang')?.addEventListener('click',()=>setTimeout(()=>render().catch(()=>{}),0))
})()
