const assert=require('assert'),fs=require('fs'),vm=require('vm'),path=require('path');
const ts=require(process.env.TYPESCRIPT_JS || 'typescript');
const source=fs.readFileSync(path.join(__dirname,'../hap/entry/src/main/ets/services/BackgroundNotice.ets'),'utf8');
function load(enabled) {
 const calls=[];
 const ctx={exports:{},notificationManager:{isNotificationEnabled:async()=>enabled,
 requestEnableNotification:()=>{throw Error('must never request permission during lifecycle');},
 publish:async()=>calls.push('publish'),cancel:async()=>calls.push('cancel'),
 SlotType:{SERVICE_INFORMATION:1},ContentType:{NOTIFICATION_CONTENT_BASIC_TEXT:1}},
 wantAgent:{OperationType:{START_ABILITY:1},WantAgentFlags:{UPDATE_PRESENT_FLAG:1},getWantAgent:async()=>({})},
 hilog:{warn:()=>{},info:()=>{}}};
 vm.runInNewContext(ts.transpileModule(source.replace(/^import .*;$/gm,''),{compilerOptions:
 {target:ts.ScriptTarget.ES2018,module:ts.ModuleKind.CommonJS}}).outputText,ctx);
 return {notice:ctx.exports.BackgroundNotice,calls};
}
(async()=>{
 const disabled=load(false);await disabled.notice.publish({});await disabled.notice.clear();
 assert.deepStrictEqual(disabled.calls,[]);
 const enabled=load(true);await enabled.notice.publish({abilityInfo:{bundleName:'owned'}});await enabled.notice.clear();await enabled.notice.clear();
 assert.deepStrictEqual(enabled.calls,['publish','cancel']);
 assert(!source.includes('requestEnableNotification'));
 const main=fs.readFileSync(path.join(__dirname,'../hap/entry/src/main/ets/entryability/MainAbility.ets'),'utf8');
 assert(!main.includes('BackgroundNotice.prepare('));
 console.log('PASS: lifecycle never prompts for notification authorization; optional publish and clear');
})().catch(e=>{console.error(e);process.exitCode=1});
