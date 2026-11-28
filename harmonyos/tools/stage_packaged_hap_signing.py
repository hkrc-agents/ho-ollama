"""Use a generated project's existing DevEco signing config for a verified HAP.

The hook runs after packaging and immediately before the official signing task.
It never reads or exports signing keys or passwords. Use only an isolated project.
"""
import argparse
import hashlib
import json
from pathlib import Path


def stage(app, hap):
    app, hap = app.resolve(), hap.resolve()
    maintained = Path(__file__).resolve().parents[1] / 'hap'
    if app == maintained or maintained in app.parents:
        raise ValueError('Use an isolated generated HAP project')
    script = app / 'entry/hvigorfile.ts'
    original = script.read_text()
    if original.strip() != "export { hapTasks } from '@ohos/hvigor-ohos-plugin';":
        raise ValueError('Unexpected existing build hook; preserve it')
    digest = hashlib.sha256(hap.read_bytes()).hexdigest()
    # Relative paths also work when the isolated project is built from Windows.
    import os
    relative = os.path.relpath(hap, script.parent).replace('\\', '/')
    script.write_text("""import { hapTasks } from '@ohos/hvigor-ohos-plugin';
import { hvigor } from '@ohos/hvigor';
import * as fs from 'fs';
import * as path from 'path';
import * as crypto from 'crypto';
hvigor.nodesEvaluated(() => {
  const node = hvigor.getRootNode().getSubNodeByName('entry');
  const task = node?.getTaskByName('default@SignHap');
  if (!task) throw new Error('Expected official signing task');
  task.beforeRun(() => {
    const source = path.resolve(__dirname, SOURCE);
    if (crypto.createHash('sha256').update(fs.readFileSync(source)).digest('hex') !== DIGEST)
      throw new Error('Packaged HAP hash changed');
    fs.copyFileSync(source, path.resolve(__dirname, 'build/default/outputs/default/entry-default-unsigned.hap'));
  });
});
export { hapTasks };
""".replace('SOURCE', json.dumps(relative)).replace('DIGEST', json.dumps(digest)))
    return digest


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--app', type=Path, required=True)
    p.add_argument('--hap', type=Path, required=True)
    a = p.parse_args()
    print('Staged packaged-HAP signing hook, SHA256:', stage(a.app, a.hap))
