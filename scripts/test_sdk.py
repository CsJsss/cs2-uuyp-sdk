"""Verify that Go sources match a clean generation from the contract."""

import os
import shutil
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]


def main() -> None:
    with TemporaryDirectory(prefix="uuyp-sdk-") as tmp:
        work = Path(tmp)
        for name in ("Makefile", "go.mod", "openapi.yaml"):
            shutil.copyfile(ROOT / name, work / name)
        (work / "scripts").mkdir()
        shutil.copyfile(ROOT / "scripts/go_operations.py", work / "scripts/go_operations.py")
        env = {**os.environ, "GOWORK": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off"}
        subprocess.run(
            ["make", "GEN=openapi-generator-cli", "PYTHON=python", "go"],
            cwd=work,
            env=env,
            check=True,
        )
        expected = {p.name: p.read_bytes() for p in (work / "generated/go").glob("*.go")}
        actual = {p.name: p.read_bytes() for p in (ROOT / "generated/go").glob("*.go")}
        if actual != expected:
            raise SystemExit("Go SDK out of date. Run make go and commit generated/go/*.go.")


if __name__ == "__main__":
    main()
