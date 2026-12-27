"""Run only from the trusted prod base, never from the PR's checkout."""
import json
import os
import re
import subprocess
import sys

def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()

def reject(message):
    raise SystemExit(message)

event = json.load(open(os.environ["GITHUB_EVENT_PATH"]))
pr = event["pull_request"]
repo = os.environ["GITHUB_REPOSITORY"]
head = pr["head"]["sha"]
base = pr["base"]["sha"]
if pr["head"]["repo"] is None or pr["head"]["repo"]["full_name"] != repo:
    reject("Releases must originate from this repository")
if not re.fullmatch(r"release/[A-Za-z0-9][A-Za-z0-9._/-]*", pr["head"]["ref"]):
    reject("Only dedicated release/* branches may target prod")
git("fetch", "--no-tags", "origin", "master", f"refs/pull/{pr['number']}/head")
if git("rev-parse", "FETCH_HEAD") == head:
    pass
if git("merge-base", base, head) != base:
    reject("Release branch must be based on the latest prod")
commits = git("rev-list", "--reverse", f"{base}..{head}").splitlines()
if not commits:
    reject("Empty release")
master = set(git("rev-list", "--first-parent", "origin/master").splitlines())
git("checkout", "--detach", base)
seen = set()
for commit in commits:
    if len(git("rev-list", "--parents", "-n", "1", commit).split()) != 2:
        reject("Release branches cannot contain merge commits")
    msg = git("show", "-s", "--format=%B", commit)
    matches = re.findall(r"^\(cherry picked from commit ([0-9a-f]{40})\)$", msg, re.M)
    if len(matches) != 1 or matches[0] not in master or matches[0] in seen:
        reject("Every release commit must be a distinct git cherry-pick -x from master")
    source = matches[0]
    seen.add(source)
    linked = json.loads(subprocess.check_output(
        ["gh", "api", f"repos/{repo}/commits/{source}/pulls"], text=True))
    if not any(p["merged_at"] and p["base"]["ref"] == "master" and p["merge_commit_sha"] == source for p in linked):
        reject(f"Source {source} is not a merged master pull request")
    subprocess.run(["git", "cherry-pick", "--no-commit", source], check=True)
    if git("write-tree") != git("rev-parse", f"{commit}^{{tree}}"):
        reject("Release commit contains changes beyond the original cherry-pick")
    git("reset", "--hard", commit)
if git("rev-parse", "HEAD") != head:
    reject("Release head changed")
print("Verified exact cherry-picks of merged master pull requests")
