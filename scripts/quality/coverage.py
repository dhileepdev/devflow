import json
import re
import xml.etree.ElementTree as ET
from pathlib import Path


def go_coverage(path: Path) -> float | None:
    if not path.is_file():
        return None

    content = path.read_text(encoding="utf-8")

    match = re.search(
        r"^total:\s+\(statements\)\s+"
        r"(\d+(?:\.\d+)?)%",
        content,
        re.MULTILINE,
    )

    if not match:
        return None

    value = float(match.group(1))

    return value if 0 <= value <= 100 else None


def rego_coverage(path: Path) -> float | None:
    if not path.is_file():
        return None

    try:
        data = json.loads(
            path.read_text(encoding="utf-8")
        )

        value = data.get("coverage")

        if isinstance(value, bool):
            return None

        if isinstance(value, (int, float)):
            if 0 <= value <= 100:
                return float(value)

    except (ValueError, OSError, AttributeError):
        return None

    return None


def python_coverage(path: Path) -> float | None:
    if not path.is_file():
        return None

    try:
        root = ET.parse(path).getroot()

        value = float(root.attrib["line-rate"]) * 100

        return value if 0 <= value <= 100 else None

    except (ET.ParseError, KeyError, ValueError, OSError):
        return None
