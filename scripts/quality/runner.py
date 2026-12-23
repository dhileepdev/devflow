import json
import os
import shutil
import subprocess
import time

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
from pathlib import Path

from coverage import (
    go_coverage,
    python_coverage,
    rego_coverage,
)

from dashboard import render_dashboard


ROOT = Path(__file__).resolve().parents[2]
REPORT = ROOT / "reports" / "quality"


@dataclass
class Result:
    name: str
    status: str
    required: bool
    duration: float = 0
    exit_code: int | None = None
    coverage: float | None = None
    log: str | None = None
    reason: str = ""


def execute(
    name: str,
    command: list[str],
    log_path: Path,
    required: bool = True,
    timeout: int = 300,
) -> Result:

    log_path.parent.mkdir(
        parents=True,
        exist_ok=True,
    )

    relative_log = str(
        log_path.relative_to(REPORT)
    )

    if shutil.which(command[0]) is None:
        return Result(
            name=name,
            status="ERROR",
            required=required,
            reason="Required executable unavailable",
        )

    start = time.monotonic()

    try:
        with log_path.open("w", encoding="utf-8") as log:
            completed = subprocess.run(
                command,
                cwd=ROOT,
                stdout=log,
                stderr=subprocess.STDOUT,
                timeout=timeout,
                check=False,
            )

        return Result(
            name=name,
            status=(
                "PASS"
                if completed.returncode == 0
                else "FAIL"
            ),
            required=required,
            duration=round(
                time.monotonic() - start, 2
            ),
            exit_code=completed.returncode,
            log=relative_log,
        )

    except subprocess.TimeoutExpired:
        return Result(
            name=name,
            status="ERROR",
            required=required,
            duration=round(
                time.monotonic() - start, 2
            ),
            log=relative_log,
            reason="Execution timeout",
        )

    except OSError:
        return Result(
            name=name,
            status="ERROR",
            required=required,
            duration=round(
                time.monotonic() - start, 2
            ),
            reason="Unable to execute check",
        )


def unavailable(
    name: str,
    required: bool,
    reason: str,
) -> Result:
    return Result(
        name=name,
        status="NOT_CONFIGURED",
        required=required,
        reason=reason,
    )


def overall_status(results: list[Result]) -> str:
    if any(
        item.required and item.status == "FAIL"
        for item in results
    ):
        return "FAIL"

    if any(
        item.required and item.status != "PASS"
        for item in results
    ):
        return "ERROR"

    return "PASS"


def git_value(*args: str) -> str:
    try:
        result = subprocess.run(
            ["git", *args],
            cwd=ROOT,
            capture_output=True,
            text=True,
            timeout=5,
            check=True,
        )

        return result.stdout.strip()

    except (
        OSError,
        subprocess.SubprocessError,
    ):
        return "unknown"


def main() -> int:
    REPORT.mkdir(
        parents=True,
        exist_ok=True,
    )

    os.chmod(REPORT, 0o700)

    for directory in (
        "go",
        "rego",
        "python",
        "shell",
        "integration",
    ):
        (REPORT / directory).mkdir(
            exist_ok=True
        )

    results: list[Result] = []

    results.append(
        execute(
            "Go dependency integrity",
            ["go", "mod", "verify"],
            REPORT / "go" / "dependencies.log",
        )
    )

    results.append(
        execute(
            "Go static analysis",
            ["go", "vet", "./..."],
            REPORT / "go" / "vet.log",
        )
    )

    profile = REPORT / "go" / "coverage.out"
    summary = REPORT / "go" / "coverage.txt"
    html = REPORT / "go" / "coverage.html"

    # Prevent stale reports from appearing current.
    for path in (profile, summary, html):
        path.unlink(missing_ok=True)

    go_tests = execute(
        "Go unit tests",
        [
            "go", "test",
            "-count=1",
            "-covermode=atomic",
            "-coverpkg=./...",
            f"-coverprofile={profile}",
            "./...",
        ],
        REPORT / "go" / "tests.log",
        timeout=600,
    )

    results.append(go_tests)

    if go_tests.status == "PASS" and profile.is_file():
        coverage_result = execute(
            "Go coverage summary",
            [
                "go", "tool", "cover",
                f"-func={profile}",
            ],
            summary,
        )

        results.append(coverage_result)

        if coverage_result.status == "PASS":
            go_tests.coverage = go_coverage(summary)

        results.append(
            execute(
                "Go HTML coverage",
                [
                    "go", "tool", "cover",
                    f"-html={profile}",
                    f"-o={html}",
                ],
                REPORT / "go" / "html.log",
            )
        )

    results.append(
        execute(
            "Go race detection",
            ["go", "test", "-race", "-count=1", "./..."],
            REPORT / "go" / "race.log",
            timeout=600,
        )
    )

    policy_dir = ROOT / "policies" / "shipguard"

    rego_report = (
        REPORT / "rego" / "coverage.json"
    )

    rego_report.unlink(missing_ok=True)

    if policy_dir.is_dir():
        results.append(
            execute(
                "Rego policy validation",
                [
                    "opa", "check", "--strict",
                    str(policy_dir),
                ],
                REPORT / "rego" / "check.log",
            )
        )

        rego = execute(
            "Rego policy tests",
            [
                "opa", "test",
                "--coverage",
                "--format=json",
                str(policy_dir),
            ],
            rego_report,
        )

        if rego.status == "PASS":
            rego.coverage = rego_coverage(
                rego_report
            )

        results.append(rego)

    else:
        results.append(
            unavailable(
                "Rego policy tests",
                True,
                "ShipGuard policy directory missing",
            )
        )

    python_tests = (
        ROOT / "adapters" / "devdoctor" / "tests"
    )

    python_xml = (
        REPORT / "python" / "coverage.xml"
    )

    python_xml.unlink(missing_ok=True)

    if python_tests.is_dir():
        python_result = execute(
            "Python adapter tests",
            [
                "python3", "-m", "pytest",
                str(python_tests),
                "--cov=adapters/devdoctor",
                f"--cov-report=xml:{python_xml}",
            ],
            REPORT / "python" / "tests.log",
        )

        if python_result.status == "PASS":
            python_result.coverage = python_coverage(
                python_xml
            )

        results.append(python_result)

    else:
        results.append(
            unavailable(
                "Python adapter tests",
                False,
                "Independent adapter tests not configured",
            )
        )

    scripts = [
        (
            "Shell regression tests",
            "scripts/tests/conflict-markers-test.sh",
            "shell/conflict-markers.log",
        ),
        (
            "Policy reporting integration",
            "scripts/ci/verify-policy-reporting.sh",
            "integration/reporting.log",
        ),
        (
            "Validation pipeline integration",
            "scripts/ci/verify-pipeline.sh",
            "integration/pipeline.log",
        ),
    ]

    for name, script, log in scripts:
        if (ROOT / script).is_file():
            results.append(
                execute(
                    name,
                    ["bash", script],
                    REPORT / log,
                )
            )
        else:
            results.append(
                unavailable(
                    name,
                    True,
                    "Required verification script missing",
                )
            )

    status = overall_status(results)

    report = {
        "schemaVersion": 1,
        "generatedAt": datetime.now(
            timezone.utc
        ).isoformat(),
        "commit": git_value("rev-parse", "HEAD"),
        "branch": git_value(
            "branch", "--show-current"
        ),
        "workingTree": (
            "unknown"
            if git_value("status", "--porcelain") == "unknown"
            else "dirty"
            if git_value("status", "--porcelain")
            else "clean"
        ),
        "status": status,
        "checks": [
            asdict(item)
            for item in results
        ],
    }

    (REPORT / "summary.json").write_text(
        json.dumps(report, indent=2) + "\n",
        encoding="utf-8",
    )

    render_dashboard(
        report,
        REPORT / "index.html",
    )

    print(f"Quality status: {status}")
    print(f"Dashboard: {REPORT / 'index.html'}")

    return {
        "PASS": 0,
        "FAIL": 1,
        "ERROR": 2,
    }[status]


if __name__ == "__main__":
    raise SystemExit(main())
