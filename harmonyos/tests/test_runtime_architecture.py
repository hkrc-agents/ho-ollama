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
            files = {port: ['harmonyos/cpu-policy.patch', 'harmonyos/q5-i8mm.patch', 'ggml/src/ggml-cpu/harmony-q5.h', 'harmonyos/tools/prepare_cpu_policy.py', 'ggml/src/ggml-cpu/harmony-policy.h'], runner: ['ggml/src/ggml-cpu/harmony-q5.h', 'ggml/src/ggml-cpu/harmony-policy.h', 'ggml/src/ggml-cpu/ggml-cpu.c', 'ggml/src/ggml-cpu/repack.cpp', 'src/llama-context.cpp']}
            for folder, names in files.items():
                for file in names:
                    target = folder / file
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_text('fixture')
            before = module.cpu_policy_inputs(runner, port)
            (port / 'harmonyos/cpu-policy.patch').write_text('changed adapter')
            self.assertNotEqual(before, module.cpu_policy_inputs(runner, port))
            before = module.cpu_policy_inputs(runner, port)
            (runner / 'ggml/src/ggml-cpu/harmony-q5.h').write_text('changed prepared kernel')
            self.assertNotEqual(before, module.cpu_policy_inputs(runner, port))


class CpuIsaPreparation(unittest.TestCase):
    def test_arm64_adapter_is_copied_into_pinned_runner(self):
        import tempfile
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            port, runner = root / 'port', root / 'runner'
            cpu = Path('ggml/src/ggml-cpu')
            isa = cpu / 'arch/arm/ohos/setup.cmake'
            (port / isa).parent.mkdir(parents=True)
            (port / isa).write_text('adapter')
            (runner / cpu).mkdir(parents=True)
            cmake = runner / cpu / 'CMakeLists.txt'
            cmake.write_text('    target_sources(${GGML_CPU_NAME} PRIVATE ${GGML_CPU_SOURCES})\n')
            (runner / 'ggml/src/CMakeLists.txt').write_text(
                'add_library(ggml-base\n  ggml.c)\nconfigure_file(ggml-version.h.in ggml-version.h)\n')
            identity = module.prepare_cpu_isa(runner, port)
            self.assertIn('include(ggml-cpu/arch/arm/ohos/setup.cmake)', cmake.read_text())
            self.assertEqual((runner / isa).read_text(), 'adapter')
            self.assertIn(str(isa), identity)
