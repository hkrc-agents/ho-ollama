const assert=require('assert'),fs=require('fs'),vm=require('vm'),path=require('path');
const ts=require(process.env.TYPESCRIPT_JS || 'typescript');
const source=fs.readFileSync(path.join(__dirname,'../hap/entry/src/main/ets/services/InferenceAdmission.ets'),'utf8');
function load(activate) {
 const files=new Map(),dirs=new Set(),states=[];
 const io={accessSync:p=>files.has(p)||dirs.has(p),mkdirSync:p=>dirs.add(p),statSync:()=>({isDirectory:()=>true}),
 listFileSync:p=>[...files.keys()].filter(k=>k.startsWith(p+'/')).map(k=>k.slice(p.length+1)),
 readTextSync:p=>{if(!files.has(p))throw Error('ENOENT');return files.get(p);},
 unlinkSync:p=>files.delete(p),openSync:p=>({fd:p}),writeSync:(p,v)=>files.set(p,v),closeSync:()=>{},
 renameSync:(a,b)=>{files.set(b,files.get(a));files.delete(a);},OpenMode:{}};
 const ctx={exports:{},bridge:{processIdentityState:(pid,ticks)=>{
  const text=files.get('/proc/'+pid+'/stat');if(text===undefined)return 0;
  if(!text.includes(')'))return -1;
  return text.slice(text.lastIndexOf(')')+1).trim().split(/\s+/)[19]===ticks?1:0;
 }},fs:io,setInterval:()=>1,AppStorage:{setOrCreate:(_,s)=>states.push(JSON.parse(s))},hilog:{warn:()=>{}}};
 vm.runInNewContext(ts.transpileModule(source.replace(/^import .*;$/gm,''),{compilerOptions:
 {target:ts.ScriptTarget.ES2018,module:ts.ModuleKind.CommonJS}}).outputText,ctx);
 const broker=ctx.exports.InferenceAdmission;
 broker.install({filesDir:'/owned'},activate);broker.setAccepting(true);
 const add=n=>{const name=n.toString(16).padStart(32,'0');files.set('/owned/inference-admission/'+name+'.req','7 99\n');return '/owned/inference-admission/'+name;};
 files.set('/proc/7/stat','7 (worker) S '+'0 '.repeat(18)+'99');
 return {broker,files,states,add};
}
(async()=>{
 let unblock,calls=0;const x=load(async()=>{calls++;await new Promise(r=>unblock=r);});
 const a=x.add(1),b=x.add(2);const pending=x.broker.poll();await new Promise(setImmediate);
 assert(x.broker.busy());assert.strictEqual(calls,1);
 await x.broker.poll();assert.strictEqual(calls,1,'poll reentered during activation');
 unblock();await pending;assert.strictEqual(x.files.get(a+'.ack'),'ok\n');assert.strictEqual(x.files.get(b+'.ack'),'ok\n');
 x.files.delete(a+'.req');await x.broker.poll();assert(x.broker.busy(),'released with second stream active');
 x.files.delete(b+'.req');await x.broker.poll();assert(!x.broker.busy());
 assert(!x.files.has(a+'.ack'));assert(!x.files.has(b+'.ack'));
 const denied=load(async()=>{throw Error('policy denied');});const d=denied.add(1);await denied.broker.poll();
 assert.strictEqual(denied.files.get(d+'.ack'),'deny\n');assert(!denied.broker.busy());
 let stoppedCalls=0;const stopped=load(async()=>{stoppedCalls++;});const st=stopped.add(1);stopped.broker.setAccepting(false);await stopped.broker.poll();
 assert.strictEqual(stoppedCalls,0);assert.strictEqual(stopped.files.get(st+'.ack'),'deny\n');
 let cancelled;const c=load(async()=>c.files.delete(cancelled+'.req'));cancelled=c.add(1);await c.broker.poll();
 assert(!c.files.has(cancelled+'.ack'));assert(!c.broker.busy());
 const dead=load(async()=>{throw Error('must not activate dead owner');});const deadName=dead.add(1);dead.files.delete('/proc/7/stat');await dead.broker.poll();
 assert(!dead.files.has(deadName+'.req'));assert(!dead.broker.busy());
 const unknown=load(async()=>{throw Error('unverified owner');});const u=unknown.add(1);unknown.files.set('/proc/7/stat','');await unknown.broker.poll();
 assert.strictEqual(unknown.files.get(u+'.ack'),'deny\n');assert(unknown.files.has(u+'.req'));
 console.log('PASS: coalescing, stream leases, cancellation, denial, stop and dead-process recovery');
})().catch(e=>{console.error(e);process.exitCode=1});
