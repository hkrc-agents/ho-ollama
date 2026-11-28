const assert=require('assert'),fs=require('fs'),vm=require('vm'),path=require('path');
const ts=require(process.env.TYPESCRIPT_JS || 'typescript');
function load(name,context){
 const source=fs.readFileSync(path.join(__dirname,'../hap/entry/src/main/ets/entryability/'+name+'.ets'),'utf8');
 const ctx={exports:{},UIAbility:class{},hilog:{error:()=>{},warn:()=>{}},...context};
 vm.runInNewContext(ts.transpileModule(source.replace(/^import .*;$/gm,''),{compilerOptions:{target:ts.ScriptTarget.ES2018,module:ts.ModuleKind.CommonJS}}).outputText,ctx);
 return new ctx.exports.default();
}
(async()=>{
 let passive=true,shows=0;const store={get:()=>passive,setOrCreate:()=>{}};
 const main=load('MainAbility',{AppStorage:store,BuildProfile:{DEBUG:false},fs:{openSync:()=>{throw Error('no fixture file')}},BackgroundNotice:{clear:async()=>{}},TrayService:{show:async()=>shows++}});
 main.stage={};main.initialized=true;
 main.onNewWant({});await main.operations;assert.strictEqual(shows,0,'lifecycle replay took focus');
 main.onNewWant({parameters:{action:'tray-show'}});await main.operations;assert.strictEqual(shows,1,'explicit Open suppressed');
 main.onNewWant({parameters:{action:'tray-show',hostLaunchId:'one'}});await main.operations;assert.strictEqual(shows,2);
 main.onNewWant({parameters:{action:'tray-show',hostLaunchId:'one'}});await main.operations;assert.strictEqual(shows,2,'previous explicit Want replay took focus');
 passive=false;main.onNewWant({});await main.operations;assert.strictEqual(shows,3,'ordinary initial open changed');
 const targets=[];const entry=load('EntryAbility',{TrayService:{installed:true,install:async()=>{}},contextConstant:{ProcessMode:{ATTACH_TO_STATUS_BAR_ITEM:1},StartupVisibility:{STARTUP_SHOW:1}}});
 entry.context={startAbility:async t=>targets.push(t),terminateSelf:async()=>{}};
 entry.want={};await entry.forward();assert.strictEqual(targets[0].parameters.action,'tray-show');
 entry.want={parameters:{action:'stop'}};await entry.forward();assert.strictEqual(targets[1].parameters.action,'stop');
 console.log('PASS: passive lifecycle replay cannot focus the window; explicit launcher/tray actions preserved');
})().catch(e=>{console.error(e);process.exitCode=1});
