// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
let provider=null, starting=false
const gpuTrace=[]
function trace(code,engine,adapter){
 gpuTrace.push({At:new Date().toISOString(),Code:code,Engine:engine,Adapter:adapter,Visibility:document.visibilityState,Focus:document.hasFocus()})
 if(gpuTrace.length>24)gpuTrace.shift()
}
function reasonText(code){
 const reasons={
 'manual':['Παύση από τον χρήστη','User pause'],
 'heartbeat-timeout':['Χάθηκε η επικοινωνία με τον worker. Άνοιξε ξανά το παράθυρο και πάτησε Συνέχεια.','Worker heartbeat lost. Reopen the window and resume.'],
 'thermal':['Υψηλή θερμοκρασία ή απουσία μέτρησης','Too hot or no temperature reading'],
 'energy':['Εξαντλήθηκε το ενεργειακό όριο','Energy limit reached'],
 'device-lost':['Απώλεια συσκευής WebGPU','WebGPU device lost'],
 'context-lost':['Απώλεια περιβάλλοντος WebGL2','WebGL2 context lost'],
 'local-api':['Αποτυχία τοπικής επικοινωνίας','Local agent unavailable'],
 'worker-crash':['Διακοπή worker','Worker crashed'],
 'device-error':['Σφάλμα συσκευής','Device error'],
 'tile-error':['Αποτυχία υπολογισμού τμήματος','Tile failed'],
 'readback':['Αποτυχία ανάγνωσης','Readback failed'],
 'unsupported':['Μη διαθέσιμος προσαρμογέας ή API','Adapter or API unavailable'],
 'worker-timeout':['Έληξε η προθεσμία εκκίνησης','Worker startup timed out'],
 'mismatch':['Ασυμφωνία δοκιμής','Test mismatch'],
 'shader':['Αποτυχία μεταγλώττισης','Shader compilation failed']
 }
 return reasons[code]?tr(...reasons[code])+' · '+code:code||''
}
function disposeGPU(){
 if(provider)provider.worker.terminate()
 provider=null
}
function probeWorker(engine){
 return new Promise((resolve,reject)=>{
  const worker=new Worker('/worker.js')
  const item={worker,engine}
  const timer=setTimeout(()=>failed('worker-timeout'),15000)
  function failed(code){
   clearTimeout(timer)
   item.failed=true
   worker.terminate()
   if(code!=='inactive')trace(code,engine,item.adapter)
   if(provider===item){
    provider=null
    if(code!=='inactive'){
     $('gpuReport').textContent=reasonText(code)
     if(item.lease)api('gpu-error',{Lease:item.lease,Code:code}).catch(()=>{})
    }
    refresh()
   }
   reject(Error(reasonText(code)))
  }
  worker.onerror=()=>failed('worker-crash')
  worker.onmessage=({data})=>{
   clearTimeout(timer)
   if(data.error)return failed(data.error)
   item.adapter=data.adapter
   item.report=data.report
   trace('probe',engine,data.adapter)
   resolve(item)
  }
  worker.postMessage({engine})
 })
}
async function benchmark(engine='webgpu'){
 const item=await probeWorker(engine)
 item.worker.terminate()
 return item.report
}
const glBenchmark=()=>benchmark('webgl2')
async function gpuStart(policy,resume=false){
 if(starting)throw Error('Busy')
 starting=true
 const engine=policy.Engine, revision=state.Revision
 let item
 try{
  item=await probeWorker(engine)
  $('gpuReport').textContent=item.report
  const unverified=item.adapter!=='hardware-reported'&&item.adapter!=='name-reported'
  const note=tr('Η φυσική GPU δεν επιβεβαιώνεται από το όνομα που ανέφερε ο browser. Ο έλεγχος pixel δεν αποδεικνύει φυσικό adapter.','A physical GPU is not confirmed by the name reported by the browser. A pixel check does not prove a physical adapter.')
  if(!confirm(item.report+'\n'+note+(unverified?'\n'+tr('Λογισμικό ή μη επιβεβαιωμένη επιτάχυνση. Επιτρέπεις ρητά δοκιμαστική παροχή για αυτή τη συνεδρία;','Software or unconfirmed acceleration. Explicitly allow test sharing for this session?'):'')))throw Error(tr('Ακυρώθηκε','Cancelled'))
  const lease=crypto.randomUUID().replaceAll('-','')
  if(item.failed)throw Error('worker-crash')
  await api('gpu-open',{Lease:lease,Engine:engine,Policy:policy,Revision:revision,Resume:resume,Adapter:item.adapter,AllowUnverified:unverified})
  if(item.failed){await api('gpu-error',{Lease:lease,Code:'worker-crash'});throw Error('worker-crash')}
  disposeGPU()
  provider=item
  item.revision=revision+1;item.lease=lease
  item.worker.postMessage({lease,auth:token})
  trace('started',engine,item.adapter)
 }catch(e){item?.worker.terminate();throw e}
 finally{starting=false}
}
function displayGPU(s){
 const g=s.GPUState
 if(!g)return
 if(g.Engine==='cpu'||s.Self.Mode!=='on'){
  if(provider&&!starting&&s.Revision>=provider.revision)disposeGPU()
 }

 $('gpuState').textContent=g.Engine==='cpu'?'':g.Engine+' · '+g.Worker+' · '+g.Adapter+' · '+g.Job+' · '+g.HeartbeatMS+' ms'
}
function gpuExport(){
 const data={Version:state.Version,At:new Date().toISOString(),State:state.GPUState,Events:state.GPUEvents,Browser:gpuTrace,Visibility:document.visibilityState,Focus:document.hasFocus()}
 const a=document.createElement('a')
 a.href=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'}))
 a.download='GRGPU-GPU.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000)
}
document.addEventListener('visibilitychange',()=>trace('visibility',provider?.engine,provider?.adapter))
for(const event of ['focus','blur','pagehide','pageshow'])addEventListener(event,()=>trace(event,provider?.engine,provider?.adapter))
