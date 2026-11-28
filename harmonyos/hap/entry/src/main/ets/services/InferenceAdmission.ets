import bridge from 'libollamabridge.so';
import { common } from '@kit.AbilityKit';
import { fileIo as fs } from '@kit.CoreFileKit';
import { hilog } from '@kit.PerformanceAnalysisKit';

// Private application-files protocol; public HTTP clients cannot supply paths.
export class InferenceAdmission {
  private static directory: string = '';
  private static timer: number = -1;
  private static polling: boolean = false;
  private static accepting: boolean = false;
  private static activate: () => Promise<void> = async (): Promise<void> => {};
  private static active: Set<string> = new Set<string>();
  static busy(): boolean { return InferenceAdmission.active.size > 0; }
  static setAccepting(value: boolean): void { InferenceAdmission.accepting = value; }
  static install(context: common.UIAbilityContext, activate: () => Promise<void>): void {
    InferenceAdmission.directory = context.filesDir + '/inference-admission';
    if (!fs.accessSync(InferenceAdmission.directory)) fs.mkdirSync(InferenceAdmission.directory);
    if (!fs.statSync(InferenceAdmission.directory).isDirectory()) throw new Error('Invalid inference admission directory');
    InferenceAdmission.activate = activate;
    if (InferenceAdmission.timer < 0) InferenceAdmission.timer = setInterval(() => {
      InferenceAdmission.poll().catch((error: Error) => hilog.warn(0, 'InferenceAdmission', '%{public}s', String(error)));
    }, 50);
  }
  private static live(name: string): number {
    try {
      const request = InferenceAdmission.directory + '/' + name;
      if (!fs.accessSync(request)) return 0;
      const identity = fs.readTextSync(request).trim().split(/\s+/);
      if (identity.length !== 2 || !/^[0-9]+$/.test(identity[0]) || !/^[0-9]+$/.test(identity[1])) return 0;
      return bridge.processIdentityState(Number(identity[0]), identity[1]);
    } catch (_) { return -1; }
  }
  private static remove(name: string): void {
    for (const suffix of ['', '.ack', '.ack.tmp']) {
      const path = InferenceAdmission.directory + '/' + (suffix === '' ? name : name.replace('.req', suffix));
      try { fs.unlinkSync(path); } catch (_) {}
    }
    InferenceAdmission.active.delete(name);
  }
  private static reply(name: string, value: string): void {
    const path = InferenceAdmission.directory + '/' + name.replace('.req', '.ack');
    const file = fs.openSync(path + '.tmp', fs.OpenMode.CREATE | fs.OpenMode.WRITE_ONLY | fs.OpenMode.TRUNC | fs.OpenMode.NOFOLLOW);
    try { fs.writeSync(file.fd, value); } finally { fs.closeSync(file); }
    fs.renameSync(path + '.tmp', path);
  }
  static async poll(): Promise<void> {
    if (InferenceAdmission.polling || InferenceAdmission.directory.length === 0) return;
    InferenceAdmission.polling = true;
    try {
      const all = fs.listFileSync(InferenceAdmission.directory);
      for (const name of all) {
        if (/^[0-9a-f]{32}\.ack(\.tmp)?$/.test(name) && !fs.accessSync(InferenceAdmission.directory + '/' + name.replace(/\.ack(\.tmp)?$/, '.req'))) {
          try { fs.unlinkSync(InferenceAdmission.directory + '/' + name); } catch (_) {}
        }
      }
      const names = all.filter((name: string) => /^[0-9a-f]{32}\.req$/.test(name)).sort();
      for (const old of InferenceAdmission.active) {
        if (!names.includes(old)) InferenceAdmission.remove(old);
      }
      const pending: string[] = [];
      for (const name of names.slice(0, 64)) {
        const live = InferenceAdmission.live(name);
        if (live === 0) { InferenceAdmission.remove(name); continue; }
        const ack = InferenceAdmission.directory + '/' + name.replace('.req', '.ack');
        if (fs.accessSync(ack)) {
          if (fs.readTextSync(ack) === 'ok\n') InferenceAdmission.active.add(name);
          continue;
        }
        if (live < 0) { InferenceAdmission.reply(name, 'deny\n'); continue; }
        InferenceAdmission.active.add(name);
        pending.push(name);
      }
      if (pending.length === 0) return;
      let granted = false;
      try {
        if (!InferenceAdmission.accepting) throw new Error('Inference services are stopping');
        await InferenceAdmission.activate();
        granted = InferenceAdmission.accepting;
      } catch (error) { hilog.warn(0, 'InferenceAdmission', 'Denied: %{public}s', String(error)); }
      for (const name of pending) {
        const live = InferenceAdmission.live(name);
        if (live === 0) { InferenceAdmission.remove(name); continue; }
        const permit = granted && live === 1;
        InferenceAdmission.reply(name, permit ? 'ok\n' : 'deny\n');
        if (!permit) InferenceAdmission.active.delete(name);
      }
      AppStorage.setOrCreate('inferenceAdmission', JSON.stringify({ active: InferenceAdmission.active.size, granted, time: Date.now() }));
    } finally { InferenceAdmission.polling = false; }
  }
}
