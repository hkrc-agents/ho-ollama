"""Preserve existing project hooks and pin the external HAP before signing."""
import importlib.util
from pathlib import Path
import tempfile
import unittest

path = Path(__file__).resolve().parents[1] / 'tools/stage_packaged_hap_signing.py'
spec = importlib.util.spec_from_file_location('external_signing', path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class SigningHook(unittest.TestCase):
    def test_external_artifact_is_hash_pinned_without_credentials(self):
        with tempfile.TemporaryDirectory() as root:
            p = Path(root);app = p/'app';(app/'entry').mkdir(parents=True)
            script = app/'entry/hvigorfile.ts'
            script.write_text("export { hapTasks } from '@ohos/hvigor-ohos-plugin';\n")
            hap = p/'packaged.hap';hap.write_bytes(b'fixture')
            digest = module.stage(app, hap)
            self.assertIn(digest, script.read_text())
            self.assertIn('beforeRun', script.read_text())
            self.assertNotIn('storePassword', script.read_text())
            with self.assertRaises(ValueError):
                module.stage(app, hap)

    def test_existing_custom_hook_is_preserved(self):
        with tempfile.TemporaryDirectory() as root:
            p = Path(root);(p/'entry').mkdir()
            script=p/'entry/hvigorfile.ts';script.write_text('custom hook')
            with self.assertRaises(ValueError):
                module.stage(p, p/'absent.hap')
            self.assertEqual(script.read_text(), 'custom hook')
