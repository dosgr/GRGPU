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
 gpuDevice=await a.requestDevice()
 gpuDevice.lost.then(()=>{gpuPipeline=null})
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
async function tile({Size:s,Y:y,Iterations:k}){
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
async function benchmark(){
 await enableGPU()
 const start=performance.now(),pixels=await tile({Size:256,Y:96,Iterations:256})
 const ms=performance.now()-start
 for(let j=0;j<pixels.length;j++){
 const cx=j%256*48-8192,cy=((j>>8)+96)*48-6144
 let x=0,y=0,k=0
 while(k<256&&x*x+y*y<=67108864){const tx=Math.trunc((x*x-y*y)/4096)+cx;y=Math.trunc(2*x*y/4096)+cy;x=tx;k++}
 if(pixels[j]!==k%251+1){gpuPipeline=null;throw Error('GPU mismatch '+j)}
 }
 return gpuName+' · 8192 px · '+ms.toFixed(2)+' ms · PASS'
}

// Compatibility test for systems without WebGPU. Offscreen WebGL2 only.
function glBenchmark(){
 const surface=document.createElement('canvas')
 surface.width=256;surface.height=32
 const gl=surface.getContext('webgl2',{alpha:false,antialias:false})
 if(!gl)throw Error('WebGL2 unavailable')
 const ext=gl.getExtension('WEBGL_debug_renderer_info')
 const name=ext?gl.getParameter(ext.UNMASKED_RENDERER_WEBGL):gl.getParameter(gl.RENDERER)
 const pr=gl.createProgram()
 function attach(stage,source){
  const shader=gl.createShader(stage);gl.shaderSource(shader,source);gl.compileShader(shader)
  if(!gl.getShaderParameter(shader,gl.COMPILE_STATUS))throw Error(gl.getShaderInfoLog(shader))
  gl.attachShader(pr,shader)
 }
 attach(gl.VERTEX_SHADER,`#version 300 es
 void main(){vec2 v=vec2(gl_VertexID==1?3.0:-1.0,gl_VertexID==2?3.0:-1.0);gl_Position=vec4(v,0,1);}`)
 attach(gl.FRAGMENT_SHADER,`#version 300 es
 precision highp float;precision highp int;
 out vec4 color;
 void main(){
 int cx=int(gl_FragCoord.x)*48-8192,cy=(int(gl_FragCoord.y)+96)*48-6144;
 int x=0,y=0,k=0;while(k<256&&x*x+y*y<=67108864){int tx=(x*x-y*y)/4096+cx;y=2*x*y/4096+cy;x=tx;k++;}
 color=vec4(float(k%251+1)/255.,0.,0.,1.);}`)
 gl.linkProgram(pr)
 if(!gl.getProgramParameter(pr,gl.LINK_STATUS))throw Error(gl.getProgramInfoLog(pr))
 gl.useProgram(pr);gl.disable(gl.DITHER)
 const b=new Uint8Array(8192*4),start=performance.now()
 gl.drawArrays(gl.TRIANGLES,0,3);gl.readPixels(0,0,256,32,gl.RGBA,gl.UNSIGNED_BYTE,b)
 const ms=performance.now()-start
 gl.getExtension('WEBGL_lose_context')?.loseContext()
 for(let j=0;j<8192;j++){
 let x=0,y=0,k=0
 while(k<256&&x*x+y*y<=67108864){let tx=Math.trunc((x*x-y*y)/4096)+j%256*48-8192;y=Math.trunc(2*x*y/4096)+((j>>8)+96)*48-6144;x=tx;k++}
 if(b[4*j]!==k%251+1)throw Error('WebGL2 mismatch '+j)
 }
 return 'WebGL2 · '+name+' · 8192 px · '+ms.toFixed(2)+' ms · PASS'
}
