"""Keep ARM64 Go qualification opt-in without changing existing build routes."""
import importlib.util
from pathlib import Path
import unittest

path = Path(__file__).resolve().parents[1] / 'tools/build_runtime.py'
spec = importlib.util.spec_from_file_location('runtime_architecture', path)
assert spec is not None and spec.loader is not None
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class ArchitectureSelection(unittest.TestCase):
    def test_kleidiai_defaults_to_arm64_bf16_only(self):
        self.assertEqual(module.cpu_library_flags('arm64'), [
            '-DGGML_BLAS=OFF', '-DGGML_CPU_KLEIDIAI=ON', '-DGGML_OHOS_KLEIDIAI_BF16_ONLY=ON'])
        for args in [('x86_64',), ('arm64', True)]:
            self.assertEqual(module.cpu_library_flags(*args), [
                '-DGGML_BLAS=OFF', '-DGGML_CPU_KLEIDIAI=OFF', '-DGGML_OHOS_KLEIDIAI_BF16_ONLY=OFF'])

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


class CpuPolicyProvenance(unittest.TestCase):
    def test_adapter_and_prepared_changes_invalidate_identity(self):
        import tempfile
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            port, runner = root / 'port', root / 'runner'
            files = {port: ['harmonyos/cpu-policy.patch', 'harmonyos/tools/prepare_cpu_policy.py', 'ggml/src/ggml-cpu/harmony-policy.h'], runner: ['ggml/src/ggml-cpu/harmony-policy.h', 'ggml/src/ggml-cpu/ggml-cpu.c', 'ggml/src/ggml-cpu/repack.cpp', 'src/llama-context.cpp']}
            for folder, names in files.items():
                for file in names:
                    target = folder / file
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_text('fixture')
            before = module.cpu_policy_inputs(runner, port)
            (port / 'harmonyos/cpu-policy.patch').write_text('changed adapter')
            self.assertNotEqual(before, module.cpu_policy_inputs(runner, port))
            before = module.cpu_policy_inputs(runner, port)
            (runner / 'src/llama-context.cpp').write_text('changed prepared source')
            self.assertNotEqual(before, module.cpu_policy_inputs(runner, port))
