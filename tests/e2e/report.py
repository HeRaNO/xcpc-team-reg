"""Render a per-check Chinese Markdown matrix. No network or third-party packages."""

from collections import Counter, defaultdict
from pathlib import Path
import json
import sys


def cell(value):
    return value.replace("|", r"\|").replace("\n", " ")


def render(rows):
    groups = defaultdict(list)
    for row in rows:
        target = row["Target"]
        if target in ("GET /unknown", "POST /getContestInfo", "GET /login", "OPTIONS /login"):
            title = "路由和跨域预检"
        elif target.startswith(("GET ", "POST ")):
            title = target
        elif target in ("export", "gen-account", "send-account-email", "InitConfig"):
            title = target
        elif row["ID"].startswith("CACHE"):
            title = "Redis"
        else:
            title = "数据访问和一致性"
        groups[title].append(row)
    counts = Counter(r["ID"] for r in rows)
    if any(n != 1 for n in counts.values()):
        raise ValueError("duplicate check ID")
    passed = sum(r["Pass"] for r in rows)
    lines = [
        "# XCPC 报名系统逐项测试记录",
        "",
        f"共 {len(rows)} 项，{passed} 项通过，{len(rows) - passed} 项失败。每行对应一个实际执行的检查编号。"
        "同一请求可以同时验证响应和存储状态。单元测试及进程级竞态告警单独统计。",
        "",
        "HTTP 接口默认检查 HTTP 200 和 JSON 格式。表中 0 代表业务成功，"
        "1000、1001、1002、1003 分别代表内部错误、登录状态错误、输入或业务错误、报名时间错误。"
        "故障注入场景若按预期拒绝操作则记为通过。命令行的 0 表示进程退出成功。"
        "“符合”表示场景中列出的条件全部成立。缺陷编号可在缺陷报告中检索。",
        "",
    ]
    for title, items in groups.items():
        passed = sum(r["Pass"] for r in items)
        lines.extend([
            f"## {title}　{passed}/{len(items)} 通过", "",
            "| 编号 | 目标 | 场景或断言 | 预期 | 实际 | 结果 | 缺陷 |",
            "|---|---|---|---|---|---|---|",
        ])
        for row in items:
            fields = [row[k] for k in ("ID", "Target", "Scenario", "Expected", "Actual")]
            fields += ["通过" if row["Pass"] else "**失败**", row["Bug"] or "—"]
            lines.append("| " + " | ".join(map(cell, fields)) + " |")
        lines.append("")
    return "\n".join(lines)


if __name__ == "__main__":
    result_dir = Path(sys.argv[1] if len(sys.argv) > 1 else "builds/qa")
    checks = json.loads((result_dir / "checks.json").read_text(encoding="utf-8"))
    (result_dir / "TEST_CASES.md").write_text(render(checks), encoding="utf-8")
