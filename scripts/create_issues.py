#!/usr/bin/env python3
"""Create labels, milestones and issues on GitHub from issues/backlog.md.

Uses only the GitHub REST API through the GitHub CLI (`gh api`), logged in:

    python3 scripts/create_issues.py --repo OWNER/NAME            # create everything
    python3 scripts/create_issues.py --repo OWNER/NAME --dry-run  # print what would be created

Safe to re-run: labels are updated in place, milestones are reused, and issues
whose exact title already exists (open or closed) are skipped.
"""

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path

BACKLOG = Path(__file__).resolve().parent.parent / "issues" / "backlog.md"

LABEL_COLORS = {
    "infra": "6e7781",
    "data": "1f6feb",
    "eval": "8250df",
    "baseline": "bf8700",
    "go": "00add8",
    "retrieval": "2da44e",
    "models": "d1242f",
    "serving": "fb8500",
    "docs": "57606a",
    "epic": "000000",
    "phase-1": "c2e0c6",
    "phase-2": "bfdadc",
    "phase-3": "fef2c0",
    "phase-4": "f9d0c4",
    "phase-5": "d4c5f9",
}


def api(method, path, payload=None, ok_codes=()):
    """Call the REST API; returns parsed JSON, or None for an accepted error code."""
    cmd = ["gh", "api", "-X", method, path, "-H", "Accept: application/vnd.github+json"]
    if payload is not None:
        cmd += ["--input", "-"]
    res = subprocess.run(
        cmd, input=json.dumps(payload) if payload is not None else None, capture_output=True, text=True, check=False
    )
    if res.returncode != 0:
        if any(f"HTTP {c}" in res.stderr or f'"status":"{c}"' in res.stdout for c in ok_codes):
            return None
        sys.exit(f"{method} {path} failed:\n{res.stderr}{res.stdout}")
    return json.loads(res.stdout) if res.stdout.strip() else {}


def paginate(path):
    items, page = [], 1
    while True:
        sep = "&" if "?" in path else "?"
        batch = api("GET", f"{path}{sep}per_page=100&page={page}")
        items += batch
        if len(batch) < 100:
            return items
        page += 1


def parse_backlog(text):
    text = re.sub(r"<!--.*?-->", "", text, flags=re.DOTALL)
    issues = []
    for block in re.split(r"^## ", text, flags=re.MULTILINE)[1:]:
        lines = block.strip().splitlines()
        title, meta, body = lines[0].strip(), {}, []
        for line in lines[1:]:
            m = re.match(r"^(labels|milestone):\s*(.+)$", line)
            if m and not body:
                meta[m.group(1)] = m.group(2).strip()
            else:
                body.append(line)
        issues.append(
            {
                "title": title,
                "labels": [x.strip() for x in meta.get("labels", "").split(",") if x.strip()],
                "milestone": meta.get("milestone"),
                "body": "\n".join(body).strip(),
            }
        )
    return issues


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True, help="OWNER/NAME")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()
    repo = args.repo

    issues = parse_backlog(BACKLOG.read_text(encoding="utf-8"))
    labels = sorted({lb for i in issues for lb in i["labels"]})
    milestones = list(dict.fromkeys(i["milestone"] for i in issues if i["milestone"]))

    if args.dry_run:
        print(f"{len(labels)} labels: {', '.join(labels)}")
        print(f"{len(milestones)} milestones: {' | '.join(milestones)}")
        for i in issues:
            print(f"- [{i['milestone']}] {i['title']}  ({', '.join(i['labels'])})")
        return

    print(f"Target repo: {repo}")

    for name in labels:
        color = LABEL_COLORS.get(name, "ededed")
        if api("POST", f"repos/{repo}/labels", {"name": name, "color": color}, ok_codes=(422,)) is None:
            api("PATCH", f"repos/{repo}/labels/{name}", {"color": color})
    print(f"✓ {len(labels)} labels")

    ms_numbers = {m["title"]: m["number"] for m in paginate(f"repos/{repo}/milestones?state=all")}
    for title in milestones:
        if title not in ms_numbers:
            ms_numbers[title] = api("POST", f"repos/{repo}/milestones", {"title": title})["number"]
    print(f"✓ {len(milestones)} milestones")

    existing = {i["title"] for i in paginate(f"repos/{repo}/issues?state=all") if "pull_request" not in i}
    created = 0
    for i in issues:
        if i["title"] in existing:
            print(f"  skip (exists): {i['title']}")
            continue
        payload = {"title": i["title"], "body": i["body"], "labels": i["labels"]}
        if i["milestone"]:
            payload["milestone"] = ms_numbers[i["milestone"]]
        issue = api("POST", f"repos/{repo}/issues", payload)
        print(f"  + #{issue['number']} {i['title']}")
        created += 1
    print(f"✓ {created} issues created")


if __name__ == "__main__":
    main()
