# Supported build paths

The maintained HarmonyOS source targets CPU execution. Native CLI/server/static libraries can be cross-compiled for x86_64 or arm64; each target needs its matching SDK and libraries.
The application Go toolchain uses Linux/amd64 runtime with OHOS C bindings and the harmonyos build tag; it is not a native GOOS port. The documented Go APP/HAP integration is x86_64.
The ArkTS/NAPI SDK example supports explicit x86_64 and arm64 source/library inputs.

Host regressions, compilation, device startup, model numerical correctness and retail signing are separate checks. Do not infer ARM64 model numerical or retail/lifecycle qualification from a successful build.
Use the build and test commands in ../HARMONYOS.md. Keep generated results in an external output directory.

An explicit experimental ARM64 Go application route is available through
`--experimental-arm64-go` (runtime), `--experimental-arm64` (APP/packaging).
The x86_64 default and ARM64 native-only guard remain unchanged. A signed
isolation HAP has booted the freshly rebuilt ARM64 Go APP/core and matched
native services on HPR-W72; binary hashes were verified in the actual HNP
namespace. This does not qualify the com.pico.ollama provisioning profile or
all application features. Power-policy inference qualification is separate.
