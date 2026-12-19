"""Expose operation metadata for Go clients that supply their own HTTP transport."""

import json
import re
from pathlib import Path

import yaml


def main() -> None:
    spec = yaml.safe_load(Path("openapi.yaml").read_text())
    lines = [
        "// Code generated from openapi.yaml by scripts/go_operations.py. DO NOT EDIT.",
        "package uuyp",
        "",
        "// Operation describes a route for callers using their own HTTP transport.",
        "type Operation struct { Method, Path string; Write bool }",
        "",
    ]
    for path, methods in spec["paths"].items():
        for method, operation in methods.items():
            if method not in {"get", "post", "put", "delete", "patch", "head", "options", "trace"}:
                continue
            name = operation["operationId"]
            if not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]*", name):
                raise ValueError(f"Invalid Go operation name: {name}")
            write = operation.get("x-side-effect", False)
            if write != any(tag.endswith("Write") for tag in operation["tags"]):
                raise ValueError(f"Inconsistent write metadata for {name}")
            lines.extend(
                [
                    f"func Op{name[0].upper()}{name[1:]}() Operation {{",
                    f'return Operation{{Method: "{method.upper()}", Path: {json.dumps(path)}, '
                    f"Write: {json.dumps(write)}}}",
                    "}",
                    "",
                ]
            )
    Path("generated/go/operations.go").write_text("\n".join(lines))


if __name__ == "__main__":
    main()
