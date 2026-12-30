"""Save GitHub traffic and release download counts as CSV files.

GitHub keeps traffic data for 14 days only. Running this daily and committing
the output keeps the full history.

Usage: traffic.py <owner/repo> <output-dir>
Env: TRAFFIC_TOKEN (needs Administration: read on the repo), GITHUB_TOKEN.
"""

import csv
import datetime
import json
import os
import sys
import urllib.request

API = "https://api.github.com"


def get(path, token):
    req = urllib.request.Request(
        API + path,
        headers={
            "Accept": "application/vnd.github+json",
            "Authorization": "Bearer " + token,
            "X-GitHub-Api-Version": "2022-11-28",
            "User-Agent": "mutavance-traffic",
        },
    )
    with urllib.request.urlopen(req) as resp:
        return json.load(resp)


def read_rows(path):
    if not os.path.exists(path):
        return []
    with open(path, newline="", encoding="utf-8") as f:
        return list(csv.DictReader(f))


def write_rows(path, fields, rows):
    with open(path, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=fields, lineterminator="\n")
        w.writeheader()
        w.writerows(rows)


def merge_daily(path, items):
    """Merge per-day counts by date. Newer data wins, since today's count grows."""
    fields = ["date", "count", "uniques"]
    rows = {r["date"]: r for r in read_rows(path)}
    for it in items:
        day = it["timestamp"][:10]
        rows[day] = {"date": day, "count": it["count"], "uniques": it["uniques"]}
    write_rows(path, fields, [rows[k] for k in sorted(rows)])


def replace_snapshot(path, fields, today, new_rows):
    """Keep one snapshot per day: drop today's old rows, add the new ones."""
    rows = [r for r in read_rows(path) if r["date"] != today]
    rows += [dict(r, date=today) for r in new_rows]
    rows.sort(key=lambda r: r["date"])
    write_rows(path, fields, rows)


def main():
    repo, out = sys.argv[1], sys.argv[2]
    traffic_token = os.environ["TRAFFIC_TOKEN"]
    token = os.environ.get("GITHUB_TOKEN") or traffic_token
    os.makedirs(out, exist_ok=True)
    today = datetime.datetime.now(datetime.timezone.utc).date().isoformat()

    views = get(f"/repos/{repo}/traffic/views?per=day", traffic_token)
    merge_daily(os.path.join(out, "views.csv"), views["views"])

    clones = get(f"/repos/{repo}/traffic/clones?per=day", traffic_token)
    merge_daily(os.path.join(out, "clones.csv"), clones["clones"])

    refs = get(f"/repos/{repo}/traffic/popular/referrers", traffic_token)
    replace_snapshot(
        os.path.join(out, "referrers.csv"),
        ["date", "referrer", "count", "uniques"],
        today,
        [{"referrer": r["referrer"], "count": r["count"], "uniques": r["uniques"]} for r in refs],
    )

    paths = get(f"/repos/{repo}/traffic/popular/paths", traffic_token)
    replace_snapshot(
        os.path.join(out, "paths.csv"),
        ["date", "path", "count", "uniques"],
        today,
        [{"path": p["path"], "count": p["count"], "uniques": p["uniques"]} for p in paths],
    )

    downloads = []
    for rel in get(f"/repos/{repo}/releases?per_page=100", token):
        for a in rel["assets"]:
            downloads.append({"tag": rel["tag_name"], "asset": a["name"], "downloads": a["download_count"]})
    replace_snapshot(
        os.path.join(out, "downloads.csv"),
        ["date", "tag", "asset", "downloads"],
        today,
        downloads,
    )

    stats = get(f"/repos/{repo}", token)
    replace_snapshot(
        os.path.join(out, "repo.csv"),
        ["date", "stars", "forks", "watchers"],
        today,
        [{"stars": stats["stargazers_count"], "forks": stats["forks_count"], "watchers": stats["subscribers_count"]}],
    )


if __name__ == "__main__":
    main()
