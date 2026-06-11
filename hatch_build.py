"""Hatchling build hook that compiles the Go binary and bundles it into the wheel.

The wheel's Python payload is just a stub package; the useful artifact is the
``wagtail-cli`` Go binary. This hook, run during ``initialize`` (before the wheel is
assembled):

1. Compiles the Go binary for the target platform.
2. Registers it as a *shared script*, so installers place it in the environment's
   ``bin``/``Scripts`` directory and it lands on ``PATH``.
3. Marks the wheel platform-specific (``pure_python = False`` and an explicit
   ``py3-none-<platform>`` tag), so the wheel filename carries the right platform tag
   and won't be installed on an incompatible platform.

By default it builds for the host platform. Set the standard Go ``GOOS`` / ``GOARCH``
environment variables to cross-compile (used later by CI).
"""

import os
import platform
import shutil
import subprocess
import tempfile

from hatchling.builders.hooks.plugin.interface import BuildHookInterface

# The on-PATH command name. Distinct from Wagtail core's own ``wagtail`` script.
BINARY_NAME = "wagtail-cli"


class GoBuildHook(BuildHookInterface):
    PLUGIN_NAME = "custom"

    def initialize(self, version: str, build_data: dict) -> None:
        if self.target_name != "wheel":
            return

        goos, goarch = _target_go_platform()
        out_dir = tempfile.mkdtemp(prefix="wagtail-cli-build-")
        binary_path = os.path.join(out_dir, _binary_filename(goos))

        self._build_binary(binary_path, goos, goarch)

        # Place the binary on PATH at install time. shared_scripts maps an absolute
        # source path to the script name installed under bin/ (Scripts/ on Windows).
        build_data["shared_scripts"] = {binary_path: BINARY_NAME}

        # The wheel contains a platform-specific binary, so it is not pure Python.
        # The binary has no Python ABI dependency, though, so the tag is
        # py3-none-<platform>: installable on any Python 3.x for that OS/arch. We set
        # the tag explicitly rather than using infer_tag, which would wrongly pin the
        # building interpreter's CPython ABI (e.g. cp313-cp313).
        build_data["pure_python"] = False
        build_data["tag"] = f"py3-none-{_platform_tag(goos, goarch)}"

    def _build_binary(self, binary_path: str, goos: str, goarch: str) -> None:
        go = shutil.which("go")
        if go is None:
            raise RuntimeError(
                "the Go toolchain is required to build wagtail-cli "
                "but `go` was not found on PATH"
            )

        version_path = "github.com/wagtail/wagtail-cli/internal/version.Version"
        ldflags = f"-s -w -X {version_path}={self.metadata.version}"
        env = dict(os.environ)
        env["GOOS"] = goos
        env["GOARCH"] = goarch
        env["CGO_ENABLED"] = "0"  # static binary; no libc dependency

        self.app.display_info(f"Building {BINARY_NAME} for {goos}/{goarch}")
        subprocess.run(
            [go, "build", "-trimpath", "-ldflags", ldflags, "-o", binary_path, "."],
            cwd=self.root,
            env=env,
            check=True,
        )


def _target_go_platform() -> tuple[str, str]:
    """Resolve the (GOOS, GOARCH) to build for.

    Honors the standard Go ``GOOS``/``GOARCH`` env vars for cross-compilation, falling
    back to the host platform.
    """
    goos = os.environ.get("GOOS") or _host_goos()
    goarch = os.environ.get("GOARCH") or _host_goarch()
    return goos, goarch


def _host_goos() -> str:
    mapping = {"darwin": "darwin", "linux": "linux", "windows": "windows"}
    system = platform.system().lower()
    try:
        return mapping[system]
    except KeyError:
        raise RuntimeError(f"unsupported host OS for build: {system!r}") from None


def _host_goarch() -> str:
    machine = platform.machine().lower()
    mapping = {
        "x86_64": "amd64",
        "amd64": "amd64",
        "arm64": "arm64",
        "aarch64": "arm64",
    }
    try:
        return mapping[machine]
    except KeyError:
        raise RuntimeError(
            f"unsupported host architecture for build: {machine!r}"
        ) from None


def _binary_filename(goos: str) -> str:
    return BINARY_NAME + (".exe" if goos == "windows" else "")


# Minimum macOS version our binary targets, encoded into the wheel's platform tag.
# Pinned (rather than taken from the host) so wheels built on newer macOS still install
# on older systems.
MACOS_MIN = "11_0"


def _platform_tag(goos: str, goarch: str) -> str:
    """Return the PEP 425 platform tag for a (GOOS, GOARCH) target.

    Linux uses manylinux tags so the wheel is broadly installable; macOS pins a minimum
    version floor; Windows maps to win_amd64/win_arm64.
    """
    if goos == "darwin":
        arch = "arm64" if goarch == "arm64" else "x86_64"
        return f"macosx_{MACOS_MIN}_{arch}"
    if goos == "linux":
        arch = "aarch64" if goarch == "arm64" else "x86_64"
        # glibc 2.17 is a safe, widely-compatible floor. manylinux_2_17 is the modern
        # PEP 600 spelling of the legacy manylinux2014 tag (they are equivalent).
        return f"manylinux_2_17_{arch}"
    if goos == "windows":
        return "win_arm64" if goarch == "arm64" else "win_amd64"
    raise RuntimeError(f"unsupported target OS for platform tag: {goos!r}")
