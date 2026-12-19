"""Cost per submitted story, from the Claude Code transcripts of this machine and the git history of the projects they touched.

Usage: python3 measure.py <start> <end> [--step <days>] [--out <dir>] [--rows <file.csv.gz>]
Dates are local, <end> excluded. Without --step the period is one window. Writes <dir>/windows.csv and <dir>/agents.csv,
and with --rows one line per billed message (the raw data, kept outside any repository: it names the projects).
"""
import argparse, collections, csv, datetime, glob, gzip, json, os, re, subprocess

PRICE = {  # USD per million tokens: input, cache write 5 min, cache write 1 h, cache read, output (Haiku: prompts under 100k)
    "claude-fable-5-2": (8, 10, 16, 0.20, 40), "claude-opus-5-5": (4, 5, 8, 0.20, 20),
    "claude-sonnet-5-5": (2, 2.5, 4, 0.10, 10), "claude-haiku-5-5": (0.10, 0.125, 0.20, 0.01, 0.50)}
PLUGINS = ("rbc:", "rb-compound:")
BARE = {"boss", "storyman", "bsman", "designman", "tddman", "codebot", "codeman", "checkbot", "checker", "reviewbot", "docman",
        "donebot", "doneman", "epicman", "fixman", "bulkman", "wkbot", "wkman", "archiman"}
SUBMITTED = re.compile(r"^\+(status:\s*'?SUBMITTED|.*\*\*(Statut|Status)\s*:?\*\*.*\b(SUBMITTED|LANDED)\b)")
BEFORE = re.compile(r"^-(?:status:\s*'?([A-Za-z-]+)|.*\*\*(?:Statut|Status)\s*:?\*\*\s*:?\s*([A-Za-z-]+))")
FAIL = re.compile(r"(?im)^\s*[-*]?\s*(conformity|quality|security|performance)\s*:\s*fail\b")


def compound(agent):
    """The Compound agent name, or None for the main session and any other agent."""
    for p in PLUGINS:
        if agent.startswith(p):
            return agent[len(p):]
    return agent if agent in BARE else None


def read_transcripts(t0, t1, tz):
    rows, review = {}, {}  # message id -> row (a message is logged once per content block); reviewbot agentId -> (first ts, verdict)
    files = glob.glob(os.path.expanduser("~/.claude/projects/*/*.jsonl")) + \
        glob.glob(os.path.expanduser("~/.claude/projects/*/*/subagents/agent-*.jsonl"))
    for f in files:
        if os.path.getmtime(f) < t0:
            continue
        for line in open(f, encoding="utf-8", errors="ignore"):
            if '"assistant"' not in line:
                continue
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get("type") != "assistant":
                continue
            ts = datetime.datetime.fromisoformat(d["timestamp"].replace("Z", "+00:00")).timestamp()
            if not t0 <= ts < t1:
                continue
            m = d.get("message") or {}
            sub = d.get("isSidechain") or d.get("agentId")
            agent = d.get("attributionAgent") or ("subagent" if sub else "main")
            if compound(agent) == "reviewbot":
                first, verdict = review.get(d.get("agentId"), (ts, ""))
                for b in m.get("content") or []:
                    if isinstance(b, dict) and b.get("type") == "text":
                        verdict = b.get("text", "")
                    if isinstance(b, dict) and b.get("type") == "tool_use" and b.get("name") == "SubagentHandback":
                        verdict = str((b.get("input") or {}).get("message", ""))  # the Review is handed back, not printed
                review[d.get("agentId")] = (min(first, ts), verdict)
            u = m.get("usage") or {}
            if not u or m.get("model") not in PRICE:
                continue
            cc = u.get("cache_creation") or {}
            rows[m.get("id") or d.get("requestId")] = {
                "ts": ts, "session": d.get("sessionId"), "cwd": d.get("cwd") or "", "agentId": d.get("agentId") or "",
                "agent": agent, "model": m.get("model"), "in": u.get("input_tokens", 0),
                "w5": cc.get("ephemeral_5m_input_tokens", u.get("cache_creation_input_tokens", 0)),
                "w1": cc.get("ephemeral_1h_input_tokens", 0), "read": u.get("cache_read_input_tokens", 0),
                "out": u.get("output_tokens", 0)}
    return list(rows.values()), review


def cost(r):
    pi, p5, p1, pr, po = PRICE[r["model"]]
    return (r["in"] * pi + r["w5"] * p5 + r["w1"] * p1 + r["read"] * pr + r["out"] * po) / 1e6


def read_git(cwds, start, end):
    """First submit date per story, fix entries opened and stories reopened, per repository, over every branch."""
    repos = {}
    for cwd in cwds:
        if os.path.isdir(cwd):
            p = subprocess.run(["git", "-C", cwd, "rev-parse", "--path-format=absolute", "--git-common-dir"],
                               capture_output=True, text=True)
            if p.returncode == 0:
                repos[p.stdout.strip()] = cwd
    stories, fixes, reopened = {}, {}, {}
    for common in repos:
        log = subprocess.run(["git", "--git-dir", common, "log", "--all", "--since", start, "--until", end,
                              "--date=iso-strict", "--format=@@%H %ad", "-p", "--unified=0", "--",
                              ":(top,glob)**/*.story.md", ":(top,glob)**/*.fix.md"],
                             capture_output=True, text=True, errors="ignore").stdout
        date = path = before = None
        for line in log.splitlines():
            if line.startswith("@@") and not line.startswith("@@ "):
                date = line.split()[1]
                continue
            if line.startswith("+++ b/"):
                path, before = line[6:], None
                continue
            if not path:
                continue
            m = BEFORE.match(line)
            if m:
                before = (m.group(1) or m.group(2) or "").upper()
            key = (common, os.path.basename(path))
            if path.endswith(".story.md") and SUBMITTED.match(line) and before \
                    and not before.startswith(("SUBMITTED", "LANDED", "DONE")):  # a status moving to SUBMITTED, not a migration
                stories[key] = min(date, stories.get(key, date))
            if path.endswith(".story.md") and re.match(r"^\+.*\b(réouverte|reopened)\s*:", line):
                reopened[key] = min(date, reopened.get(key, date))
            if path.endswith(".fix.md") and re.match(r"^\+## FIX-", line):
                k = (common, line[4:].split()[0])
                fixes[k] = min(date, fixes.get(k, date))
    return stories, fixes, reopened, repos


def main():
    a = argparse.ArgumentParser()
    a.add_argument("start"); a.add_argument("end")
    a.add_argument("--step", type=int); a.add_argument("--out", default="."); a.add_argument("--rows")
    o = a.parse_args()
    tz = datetime.datetime.now().astimezone().tzinfo
    day = lambda s: datetime.datetime.fromisoformat(s).replace(tzinfo=tz)
    d0, d1 = day(o.start), day(o.end)
    bounds, d = [], d0
    while d < d1:
        n = min(d + datetime.timedelta(days=o.step), d1) if o.step else d1
        bounds.append((d, n)); d = n

    rows, review = read_transcripts(d0.timestamp(), d1.timestamp(), tz)
    sessions = {r["session"] for r in rows if compound(r["agent"])}
    rows = [r for r in rows if r["session"] in sessions]  # sessions that launched at least one Compound agent
    stories, fixes, reopened, repos = read_git({r["cwd"] for r in rows}, o.start, o.end)
    when = lambda iso: datetime.datetime.fromisoformat(iso).timestamp()

    os.makedirs(o.out, exist_ok=True)
    cols = ["start", "end", "sessions", "costUSD", "storiesSubmitted", "costPerStoryUSD", "compoundAgentsUSD", "mainUSD",
            "otherAgentsUSD", "opusShare", "outputTokensPerStory", "cacheWriteTokensPerStory", "cacheReadTokensPerStory",
            "agentRuns", "reviewbotRuns", "reviewsRefused", "fixEntriesOpened", "storiesReopened"]
    with open(f"{o.out}/windows.csv", "w", newline="") as w, open(f"{o.out}/agents.csv", "w", newline="") as g:
        out = csv.DictWriter(w, fieldnames=cols); out.writeheader()
        per_agent = csv.writer(g); per_agent.writerow(["start", "end", "agent", "runs", "costUSD"])
        for s, e in bounds:
            ws = [r for r in rows if s.timestamp() <= r["ts"] < e.timestamp()]
            n = sum(1 for v in stories.values() if s.timestamp() <= when(v) < e.timestamp())
            total = sum(cost(r) for r in ws)
            agents = collections.Counter(); runs = collections.defaultdict(set)
            for r in ws:
                name = compound(r["agent"]) or ("main" if r["agent"] == "main" else "other")
                agents[name] += cost(r); runs[name].add(r["agentId"])
            rv = [v for v in review.values() if s.timestamp() <= v[0] < e.timestamp() and v[1]]
            per = lambda x: round(x / n) if n else ""
            out.writerow({
                "start": s.date(), "end": e.date(), "sessions": len({r["session"] for r in ws}), "costUSD": round(total, 2),
                "storiesSubmitted": n, "costPerStoryUSD": round(total / n, 2) if n else "",
                "compoundAgentsUSD": round(sum(v for k, v in agents.items() if k not in ("main", "other")), 2),
                "mainUSD": round(agents["main"], 2), "otherAgentsUSD": round(agents["other"], 2),
                "opusShare": round(sum(cost(r) for r in ws if r["model"] == "claude-opus-5-5") / total, 3) if total else "",
                "outputTokensPerStory": per(sum(r["out"] for r in ws)),
                "cacheWriteTokensPerStory": per(sum(r["w5"] + r["w1"] for r in ws)),
                "cacheReadTokensPerStory": per(sum(r["read"] for r in ws)),
                "agentRuns": sum(len(v) for k, v in runs.items() if k not in ("main", "other")),
                "reviewbotRuns": len(rv), "reviewsRefused": sum(1 for v in rv if FAIL.search(v[1])),
                "fixEntriesOpened": sum(1 for v in fixes.values() if s.timestamp() <= when(v) < e.timestamp()),
                "storiesReopened": sum(1 for v in reopened.values() if s.timestamp() <= when(v) < e.timestamp())})
            for k, v in agents.most_common():
                per_agent.writerow([s.date(), e.date(), k, len(runs[k]) if k not in ("main", "other") else "", round(v, 2)])
    if o.rows:
        with gzip.open(o.rows, "wt", newline="") as z:
            fields = ["ts", "session", "cwd", "agentId", "agent", "model", "in", "w5", "w1", "read", "out"]
            out = csv.DictWriter(z, fieldnames=fields); out.writeheader()
            for r in sorted(rows, key=lambda r: r["ts"]):
                out.writerow({**r, "ts": datetime.datetime.fromtimestamp(r["ts"], tz).isoformat(timespec="seconds")})
    print(open(f"{o.out}/windows.csv").read())


if __name__ == "__main__":
    main()
