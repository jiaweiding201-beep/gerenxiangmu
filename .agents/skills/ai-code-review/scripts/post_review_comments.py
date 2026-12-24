#!/usr/bin/env python3
"""
将主 Agent 终审生成的 review-comments.json 发布到 GitHub PR 或 GitLab MR 代码行下方。

特点：
1. 默认支持 --dry-run 本地预览（不发送任何网络请求）；
2. 零第三方依赖，仅使用 Python 标准库 urllib；
3. 自动标注严重度（P0/P1/P2/P3）、规则编号与模块 Owner 提醒；
4. 若某条评论的行号不在 API 接受的 diff 范围内，可降级汇入总评避免整批失败；
5. 严格 Human-in-the-Loop：绝不发送 APPROVE 事件（GitHub 仅使用 event="COMMENT"）。
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any

SEVERITY_BADGE = {
    "P0": "🔴 [P0 阻断]",
    "P1": "🟠 [P1 严重]",
    "P2": "🟡 [P2 一般]",
    "P3": "🔵 [P3 建议]",
}


def format_inline_body(item: dict[str, Any]) -> str:
    sev = item.get("severity", "P2")
    badge = SEVERITY_BADGE.get(sev, f"[{sev}]")
    rule = item.get("rule_id") or "-"
    owner = item.get("owner_role") or "@tech-lead"
    title = item.get("title") or "AI Review Suggestion"
    body = item.get("body") or ""
    suggestion = item.get("suggestion") or ""

    lines = [
        f"**{badge} {title}**",
        "",
        f"- **裁决**：`{item.get('verdict', 'ACCEPTED')}` | **维度**：{item.get('dimension', '-')}",
        f"- **关联规则/债务**：`{rule}` | **建议复核 Owner**：{owner}",
        "",
        body,
    ]
    if suggestion:
        lines.extend(["", f"**建议方向**：{suggestion}"])
    lines.extend(["", "<sub>由 ai-code-review 主 Agent 复核生成；最终合并须由模块 Owner 与负责人人工 Approve。</sub>"])
    return "\n".join(lines)


def format_summary(data: dict[str, Any], comments: list[dict[str, Any]]) -> str:
    counts = {"P0": 0, "P1": 0, "P2": 0, "P3": 0}
    for c in comments:
        s = c.get("severity", "P3")
        counts[s] = counts.get(s, 0) + 1
    header = (
        f"## AI Code Review 终审摘要（`{data.get('run_id', '-')}`）\n\n"
        f"- **综合评分**：`{data.get('score', '-')} / 100`\n"
        f"- **结论**：`{data.get('verdict', '-')}`\n"
        f"- **分布**：P0={counts['P0']} | P1={counts['P1']} | P2={counts['P2']} | P3={counts['P3']}\n\n"
        f"{data.get('summary', '')}\n\n"
        "> ⚠️ **Human-in-the-Loop**：本机器人仅发表审查评论，不会自动 Approve 或 Merge。请对应 CODEOWNERS 人工复核。"
    )
    return header


def http_json(method: str, url: str, headers: dict[str, str], payload: dict[str, Any]) -> tuple[int, str]:
    body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            return resp.status, resp.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read().decode("utf-8", errors="replace")


def post_github(data: dict[str, Any], comments: list[dict[str, Any]], dry_run: bool) -> int:
    repo = os.environ.get("GITHUB_REPOSITORY", "")
    pr = os.environ.get("PR_NUMBER", "")
    token = os.environ.get("GITHUB_TOKEN", "")
    commit_id = os.environ.get("GITHUB_SHA", "")

    summary = format_summary(data, comments)
    gh_comments = []
    for item in comments:
        if not item.get("file") or not item.get("line"):
            continue
        gh_comments.append(
            {
                "path": item["file"].replace("\\", "/"),
                "line": int(item["line"]),
                "side": item.get("side", "RIGHT"),
                "body": format_inline_body(item),
            }
        )

    payload: dict[str, Any] = {
        "body": summary,
        "event": "COMMENT",  # 严格 HITL：禁止使用 APPROVE
        "comments": gh_comments,
    }
    if commit_id:
        payload["commit_id"] = commit_id

    if dry_run:
        print("=== [DRY-RUN] GitHub Pull Request Review Payload ===")
        print(json.dumps(payload, ensure_ascii=False, indent=2))
        return 0

    if not (repo and pr and token):
        print("ERROR: 缺少环境变量 GITHUB_REPOSITORY / PR_NUMBER / GITHUB_TOKEN", file=sys.stderr)
        return 2

    url = f"https://api.github.com/repos/{repo}/pulls/{pr}/reviews"
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {token}",
        "Content-Type": "application/json",
        "X-GitHub-Api-Version": "2022-11-28",
    }
    status, text = http_json("POST", url, headers, payload)
    if 200 <= status < 300:
        print(f"OK: 已发布 {len(gh_comments)} 条行级评论到 {repo}#{pr}")
        return 0

    # 若某些行号不在 diff hunk 内导致 422，降级为单条总结评论，防止信息丢失
    if status == 422:
        fallback_lines = [summary, "", "### 降级汇总的评论（原行号不在本次 diff 范围内）"]
        for c in gh_comments:
            fallback_lines.extend(["", f"#### `{c['path']}:{c['line']}`", c["body"]])
        fb_status, fb_text = http_json(
            "POST",
            url,
            headers,
            {"body": "\n".join(fallback_lines), "event": "COMMENT"},
        )
        if 200 <= fb_status < 300:
            print(f"WARN->OK: 行级发布返回 422，已降级发布汇总 Review 到 {repo}#{pr}")
            return 0
        print(f"ERROR: 降级发布失败 HTTP {fb_status}: {fb_text}", file=sys.stderr)
        return 1

    print(f"ERROR: 发布 GitHub Review 失败 HTTP {status}: {text}", file=sys.stderr)
    return 1


def post_gitlab(data: dict[str, Any], comments: list[dict[str, Any]], dry_run: bool) -> int:
    api_url = os.environ.get("CI_API_V4_URL", "https://gitlab.com/api/v4").rstrip("/")
    project_id = urllib.parse.quote(os.environ.get("CI_PROJECT_ID", ""), safe="")
    mr_iid = os.environ.get("CI_MERGE_REQUEST_IID", "")
    token = os.environ.get("GITLAB_TOKEN", "")
    base_sha = os.environ.get("CI_MERGE_REQUEST_DIFF_BASE_SHA", "")
    head_sha = os.environ.get("CI_COMMIT_SHA", "")
    start_sha = os.environ.get("CI_MERGE_REQUEST_TARGET_BRANCH_SHA", base_sha)

    summary = format_summary(data, comments)
    if dry_run:
        preview = {
            "summary_note": {"body": summary},
            "discussions": [
                {
                    "body": format_inline_body(item),
                    "position": {
                        "position_type": "text",
                        "new_path": item.get("file", "").replace("\\", "/"),
                        "new_line": int(item.get("line", 1)),
                        "base_sha": base_sha or "<BASE_SHA>",
                        "start_sha": start_sha or "<START_SHA>",
                        "head_sha": head_sha or "<HEAD_SHA>",
                    },
                }
                for item in comments
                if item.get("file") and item.get("line")
            ],
        }
        print("=== [DRY-RUN] GitLab MR Discussions Payload ===")
        print(json.dumps(preview, ensure_ascii=False, indent=2))
        return 0

    if not (project_id and mr_iid and token):
        print("ERROR: 缺少环境变量 CI_PROJECT_ID / CI_MERGE_REQUEST_IID / GITLAB_TOKEN", file=sys.stderr)
        return 2

    headers = {"PRIVATE-TOKEN": token, "Content-Type": "application/json"}
    note_url = f"{api_url}/projects/{project_id}/merge_requests/{mr_iid}/notes"
    disc_url = f"{api_url}/projects/{project_id}/merge_requests/{mr_iid}/discussions"

    status, text = http_json("POST", note_url, headers, {"body": summary})
    if not (200 <= status < 300):
        print(f"ERROR: 发布 GitLab 摘要失败 HTTP {status}: {text}", file=sys.stderr)
        return 1

    posted = 0
    for item in comments:
        if not item.get("file") or not item.get("line"):
            continue
        body = format_inline_body(item)
        if base_sha and head_sha and start_sha:
            payload = {
                "body": body,
                "position": {
                    "position_type": "text",
                    "base_sha": base_sha,
                    "start_sha": start_sha,
                    "head_sha": head_sha,
                    "new_path": item["file"].replace("\\", "/"),
                    "old_path": item["file"].replace("\\", "/"),
                    "new_line": int(item["line"]),
                },
            }
            s, _ = http_json("POST", disc_url, headers, payload)
            if 200 <= s < 300:
                posted += 1
                continue
        # 行位置不可用时降级为普通评论，避免丢信息
        s2, _ = http_json("POST", note_url, headers, {"body": f"**`{item['file']}:{item['line']}`**\n\n{body}"})
        if 200 <= s2 < 300:
            posted += 1

    print(f"OK: 已发布摘要及 {posted} 条评审评论到 GitLab MR !{mr_iid}")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Publish AI CR review-comments.json to GitHub PR or GitLab MR")
    parser.add_argument("--platform", choices=["github", "gitlab"], required=True)
    parser.add_argument("--input", required=True, help="Path to review-comments.json")
    parser.add_argument("--dry-run", action="store_true", help="Print payload without sending network requests")
    args = parser.parse_args()

    path = Path(args.input)
    if not path.exists():
        print(f"ERROR: 找不到输入文件: {path}", file=sys.stderr)
        return 2

    data = json.loads(path.read_text(encoding="utf-8-sig"))
    comments = [
        c for c in data.get("comments", []) if c.get("verdict", "ACCEPTED") in ("ACCEPTED", "DOWNGRADED")
    ]

    if args.platform == "github":
        return post_github(data, comments, args.dry_run)
    return post_gitlab(data, comments, args.dry_run)


if __name__ == "__main__":
    raise SystemExit(main())
