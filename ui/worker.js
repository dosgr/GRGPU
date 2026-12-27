// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
// Static integer kernel. Network input never supplies source code.
let gpuDevice,gpuPipeline,gpuName
async function enableGPU(){
 if(!navigator.gpu)throw Error('WebGPU unavailable')
 const a=await navigator.gpu.requestAdapter()
 if(!a)throw Error('No compatible adapter')
 const info=a.info||{}
 gpuName=[info.vendor,info.architecture,info.description,info.isFallbackAdapter?'fallback':''].filter(Boolean).join(' ')||'WebGPU · unknown adapter'
 if(info.isFallbackAdapter)gpuName+=' fallback'
 gpuDevice=await a.requestDevice()
 gpuDevice.lost.then(()=>fail('device-lost'))
 gpuDevice.onuncapturederror=()=>fail('device-error')
 const module=gpuDevice.createShaderModule({code:`
 struct Params { size:i32, top:i32, iterations:i32, pad:i32 }
 @group(0) @binding(0) var<uniform> p:Params;
 @group(0) @binding(1) var<storage,read_write> pixels:array<u32>;
 @compute @workgroup_size(64)
 fn main(@builtin(global_invocation_id) id:vec3<u32>){
 let j=i32(id.x);
 if(j>=p.size*32){return;}
 let cx=(j%p.size)*12288/p.size-8192;
 let cy=(j/p.size+p.top)*12288/p.size-6144;
 var x=0i;var y=0i;var k=0i;
 while(k<p.iterations && x*x+y*y<=67108864){
 let tx=(x*x-y*y)/4096+cx;
 y=2*x*y/4096+cy;x=tx;k++;
 }
 pixels[id.x]=u32(k%251+1);
 }`})
 gpuPipeline=await gpuDevice.createComputePipelineAsync({layout:'auto',compute:{module,entryPoint:'main'}})
}
async function wgTile({Size:s,Y:y,Iterations:k}){
 if(!gpuPipeline||s<128||s>1024||s%32||y<0||y>=s||k<32||k>1024)throw Error('WebGPU manifest')
 const d=gpuDevice, u=GPUBufferUsage,n=s*32*4
 const arg=d.createBuffer({size:16,usage:u.UNIFORM|u.COPY_DST}),dst=d.createBuffer({size:n,usage:u.STORAGE|u.COPY_SRC}),read=d.createBuffer({size:n,usage:u.MAP_READ|u.COPY_DST})
 try{
 d.queue.writeBuffer(arg,0,new Int32Array([s,y,k,0]))
 const bind=d.createBindGroup({layout:gpuPipeline.getBindGroupLayout(0),entries:[{binding:0,resource:{buffer:arg}},{binding:1,resource:{buffer:dst}}]})
 const e=d.createCommandEncoder(),pass=e.beginComputePass()
 pass.setPipeline(gpuPipeline);pass.setBindGroup(0,bind);pass.dispatchWorkgroups(s/2);pass.end()
 e.copyBufferToBuffer(dst,0,read,0,n);d.queue.submit([e.finish()])
 await read.mapAsync(GPUMapMode.READ)
 return Uint8Array.from(new Uint32Array(read.getMappedRange()))
 }finally{arg.destroy();dst.destroy();read.destroy()}
}

// Separate worker per activation. The benchmark and remote jobs use the same context.
let gl,program,engine,auth,lease,dead=false,started=false
function enableGL(){
 const surface=new OffscreenCanvas(1024,32)
 gl=surface.getContext('webgl2',{alpha:false,antialias:false,depth:false,stencil:false})
 if(!gl)throw Error('unsupported')
 surface.addEventListener('webglcontextlost',()=>fail('context-lost'))
 const ext=gl.getExtension('WEBGL_debug_renderer_info')
 gpuName=ext?gl.getParameter(ext.UNMASKED_RENDERER_WEBGL):gl.getParameter(gl.RENDERER)
 program=gl.createProgram()
 function attach(stage,source){
  const shader=gl.createShader(stage)
  gl.shaderSource(shader,source);gl.compileShader(shader)
  if(!gl.getShaderParameter(shader,gl.COMPILE_STATUS))throw Error('shader')
  gl.attachShader(program,shader);gl.deleteShader(shader)
 }
 attach(gl.VERTEX_SHADER,`#version 300 es
 void main(){vec2 v=vec2(gl_VertexID==1?3.0:-1.0,gl_VertexID==2?3.0:-1.0);gl_Position=vec4(v,0,1);}`)
 attach(gl.FRAGMENT_SHADER,`#version 300 es
 precision highp float;precision highp int;
 uniform ivec3 params;
 out vec4 color;
 void main(){
 int cx=int(gl_FragCoord.x)*12288/params.x-8192;
 int cy=(int(gl_FragCoord.y)+params.y)*12288/params.x-6144;
 int x=0,y=0,k=0;
 while(k<params.z&&x*x+y*y<=67108864){
  int tx=(x*x-y*y)/4096+cx;
  y=2*x*y/4096+cy;x=tx;k++;
 }
 color=vec4(float(k%251+1)/255.,0.,0.,1.);}`)
 gl.linkProgram(program)
 if(!gl.getProgramParameter(program,gl.LINK_STATUS))throw Error('shader')
 gl.useProgram(program);gl.disable(gl.DITHER)
}
async function compute(w){
 const {Size:s,Y:y,Iterations:k}=w
 if(![s,y,k].every(Number.isInteger)||s<128||s>1024||s%32||y<0||y>=s||y%32||k<32||k>1024)throw Error('manifest')
 if(engine==='webgpu')return wgTile(w)
 if(gl.isContextLost())throw Error('context-lost')
 gl.viewport(0,0,s,32)
 gl.uniform3i(gl.getUniformLocation(program,'params'),s,y,k)
 const b=new Uint8Array(s*32*4)
 gl.drawArrays(gl.TRIANGLES,0,3)
 gl.readPixels(0,0,s,32,gl.RGBA,gl.UNSIGNED_BYTE,b)
 if(gl.isContextLost())throw Error('context-lost')
 if(gl.getError()!==gl.NO_ERROR)throw Error('readback')
 return b.filter((_,i)=>!(i%4))
}
async function probe(){
 if(engine==='webgpu')await enableGPU()
 else enableGL()
 const start=performance.now(),pixels=await compute({Size:256,Y:96,Iterations:256})
 const ms=performance.now()-start
 for(let j=0;j<pixels.length;j++){
  const cx=j%256*48-8192,cy=((j>>8)+96)*48-6144
  let x=0,y=0,k=0
  while(k<256&&x*x+y*y<=67108864){const tx=Math.trunc((x*x-y*y)/4096)+cx;y=Math.trunc(2*x*y/4096)+cy;x=tx;k++}
  if(pixels[j]!==k%251+1)throw Error('mismatch')
 }
 const adapter=/swiftshader|llvmpipe|softpipe|software|lavapipe|warp|basic (display|render)|fallback|microsoft remote/i.test(gpuName)?'software':
 /nvidia|geforce|radeon|amd|intel|apple|adreno|mali/i.test(gpuName)?'name-reported':'unconfirmed'
 const physical='physical GPU unconfirmed'
 postMessage({adapter,report:engine+' · '+gpuName+' · '+adapter+' · '+physical+' · 8192 px · '+ms.toFixed(2)+' ms · pixel check PASS'})
}
async function call(op,body={}){
 const r=await fetch('/api/gpu'+op,{method:'POST',headers:{'X-Genesis':auth},body:JSON.stringify({Lease:lease,...body}),signal:AbortSignal.timeout(3000)})
 if(!r.ok)throw Error(r.status===400?'inactive':'local-api')
 return r.json()
}
async function fail(code){
 if(dead)return
 dead=true
 if(started&&code!=='inactive')try{await call('-error',{Code:code})}catch{}
 postMessage({error:code})
 close()
}
async function run(){
 while(!dead){
  let t
  try{t=await call('')}catch(e){
   // Retry one lost poll. Never replay a command or extend the server watchdog.
   if(e.message==='inactive')return fail('inactive')
   try{t=await call('')}catch{return fail('local-api')}
  }
  if(!t)continue
  let b
  try{b=await compute(t.Work)}catch(e){return fail(['readback','context-lost'].includes(e.message)?e.message:'tile-error')}
  if(dead)return
  try{await call('-result',{ID:t.ID,Pixels:btoa(String.fromCharCode(...b))})}
  catch(e){return fail(e.message==='inactive'?'inactive':'local-api')}
 }
}
onmessage=async({data:d})=>{
 if(!engine){
  engine=d.engine
  try{await probe()}catch(e){fail(['shader','mismatch'].includes(e.message)?e.message:'unsupported')}
 }else if(!started&&d.lease){
  auth=d.auth;lease=d.lease;started=true
  run()
 }
}
