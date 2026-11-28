"""Keep ARM64 Go qualification opt-in without changing existing build routes."""
import importlib.util
from pathlib import Path
import unittest

path = Path(__file__).resolve().parents[1] / 'tools/build_runtime.py'
spec = importlib.util.spec_from_file_location('runtime_architecture', path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class ArchitectureSelection(unittest.TestCase):
    def test_existing_default_and_native_only(self):
        self.assertEqual(module.native_target('x86_64', False)['triple'], 'x86_64-linux-ohos')
        self.assertEqual(module.native_target('arm64', True)['cmake_abi'], 'arm64-v8a')

    def test_arm64_go_requires_explicit_candidate_flag(self):
        with self.assertRaises(ValueError):
            module.native_target('arm64', False)
        self.assertEqual(module.native_target('arm64', False, True)['triple'], 'aarch64-linux-ohos')

    def test_unknown_architecture_is_rejected_even_with_override(self):
        with self.assertRaises(ValueError):
            module.native_target('other', False, True)
