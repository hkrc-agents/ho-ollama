import { backgroundProcessManager } from '@kit.BackgroundTasksKit';
import process from '@ohos.process';
import { hilog } from '@kit.PerformanceAnalysisKit';

interface PowerPolicyResult {
  pid: number;
  requested: number;
  effectivePowerSave: boolean;
}

// Target this PID. Validate descendant scheduling on the deployed runtime.
export class ProcessPowerPolicy {
  private static pending: Promise<void> = Promise.resolve();
  static request(): Promise<void> { return ProcessPowerPolicy.change(true); }
  static async require(): Promise<void> {
    await ProcessPowerPolicy.request();
    const status = AppStorage.get<string>('processPowerPolicy') || '';
    if (!status.startsWith('{')) throw new Error(status || 'Power policy was not verified');
    const result = JSON.parse(status) as PowerPolicyResult;
    if (result.pid !== process.pid || result.requested !== 1 || result.effectivePowerSave !== false) {
      throw new Error('Cannot confirm non-Nap inference');
    }
  }
  static release(): Promise<void> { return ProcessPowerPolicy.change(false); }
  private static change(active: boolean): Promise<void> {
    const operation = ProcessPowerPolicy.pending.then(async (): Promise<void> => {
      try {
        await backgroundProcessManager.setPowerSaveMode(process.pid, active ?
          backgroundProcessManager.PowerSaveMode.EFFICIENCY_MODE :
          backgroundProcessManager.PowerSaveMode.DEFAULT_MODE);
        const saving = await backgroundProcessManager.isPowerSaveMode(process.pid);
        const status = JSON.stringify({ pid: process.pid, requested: active ? 1 : 2,
          effectivePowerSave: saving, scope: 'host-process' });
        AppStorage.setOrCreate('processPowerPolicy', status);
        if (active && saving) {
          hilog.warn(0, 'ProcessPower', 'Still power-saving: %{public}s', status);
        } else {
          hilog.info(0, 'ProcessPower', '%{public}s', status);
        }
      } catch (error) {
        const status = 'Power policy unavailable: ' + String(error);
        AppStorage.setOrCreate('processPowerPolicy', status);
        hilog.warn(0, 'ProcessPower', '%{public}s', status);
      }
    });
    ProcessPowerPolicy.pending = operation;
    return operation;
  }
}
