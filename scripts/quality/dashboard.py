from html import escape
from pathlib import Path


def render_dashboard(
    report: dict,
    destination: Path,
) -> None:

    checks = report["checks"]

    counts = {
        status: sum(
            item["status"] == status
            for item in checks
        )
        for status in (
            "PASS",
            "FAIL",
            "ERROR",
            "SKIPPED",
            "NOT_CONFIGURED",
        )
    }

    cards = []

    for status, count in counts.items():
        cards.append(
            f"""
            <div class="metric">
                <span>{escape(status)}</span>
                <strong>{count}</strong>
            </div>
            """
        )

    rows = []

    for item in checks:
        coverage = item.get("coverage")

        coverage_text = (
            "Not measured"
            if coverage is None
            else f"{coverage:.2f}%"
        )

        status = escape(item["status"])
        name = escape(item["name"])

        log = item.get("log")

        log_link = (
            f'<a href="{escape(log, quote=True)}">'
            "View log</a>"
            if log
            else "—"
        )

        rows.append(
            f"""
            <tr>
                <td>{name}</td>
                <td class="{status}">{status}</td>
                <td>
                    {"Yes" if item["required"] else "No"}
                </td>
                <td>{coverage_text}</td>
                <td>{item["duration"]:.2f}s</td>
                <td>{log_link}</td>
                <td>
                    {escape(item.get("reason", ""))}
                </td>
            </tr>
            """
        )

    go_report = (
        destination.parent
        / "go"
        / "coverage.html"
    )

    go_link = (
        '<a href="go/coverage.html">'
        "Go annotated source coverage</a>"
        if go_report.is_file()
        else "Go source coverage unavailable"
    )

    document = f"""
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport"
      content="width=device-width, initial-scale=1">
<title>DevFlow Quality Dashboard</title>

<style>
* {{ box-sizing: border-box; }}

body {{
    margin: 0;
    padding: 32px;
    font-family: system-ui, sans-serif;
    background: #f5f7fa;
    color: #263445;
}}

main {{
    max-width: 1280px;
    margin: auto;
}}

h1 {{ margin-bottom: 8px; }}

.metadata {{
    color: #64748b;
    line-height: 1.7;
}}

.metrics {{
    display: grid;
    grid-template-columns:
        repeat(auto-fit, minmax(140px, 1fr));
    gap: 12px;
    margin: 24px 0;
}}

.metric {{
    background: white;
    border: 1px solid #dbe2ea;
    border-radius: 10px;
    padding: 18px;
}}

.metric span {{
    display: block;
    font-size: 12px;
    color: #64748b;
}}

.metric strong {{
    display: block;
    font-size: 30px;
    margin-top: 8px;
}}

.table-wrap {{
    overflow-x: auto;
    background: white;
    border-radius: 10px;
    border: 1px solid #dbe2ea;
}}

table {{
    width: 100%;
    border-collapse: collapse;
    font-size: 14px;
}}

th, td {{
    text-align: left;
    padding: 14px;
    border-bottom: 1px solid #e5e7eb;
}}

th {{ background: #f8fafc; }}

.PASS {{ color: #047857; }}
.FAIL {{ color: #b91c1c; }}
.ERROR {{ color: #b45309; }}
.NOT_CONFIGURED {{ color: #64748b; }}
.SKIPPED {{ color: #64748b; }}

a {{ color: #2563eb; }}

footer {{
    margin-top: 24px;
    color: #64748b;
    font-size: 13px;
}}
</style>
</head>

<body>
<main>

<h1>DevFlow Quality Dashboard</h1>

<div class="metadata">
    Overall gate:
    <strong class="{escape(report["status"])}">
        {escape(report["status"])}
    </strong>
    <br>
    Branch: {escape(report["branch"])}
    <br>
    Commit: {escape(report["commit"])}
    <br>
    Working tree: {escape(report["workingTree"])}
    <br>
    Generated: {escape(report["generatedAt"])}
</div>

<section class="metrics">
    {"".join(cards)}
</section>

<h2>Quality checks</h2>

<div class="table-wrap">
<table>
<thead>
<tr>
    <th>Check</th>
    <th>Status</th>
    <th>Required</th>
    <th>Coverage</th>
    <th>Duration</th>
    <th>Report</th>
    <th>Details</th>
</tr>
</thead>

<tbody>
    {"".join(rows)}
</tbody>
</table>
</div>

<h2>Detailed reports</h2>

<p>{go_link}</p>
<p><a href="summary.json">Machine-readable summary</a></p>

<footer>
    Coverage measurements use different language-specific
    instrumentation methods and must not be averaged.
    A passing quality gate is not a production release approval.
</footer>

</main>
</body>
</html>
"""

    destination.write_text(
        document,
        encoding="utf-8",
    )
