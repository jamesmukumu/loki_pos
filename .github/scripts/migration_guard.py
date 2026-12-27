"""Conservative forward-only migration policy; existing migrations are immutable."""
import re
import subprocess
import sys
from pathlib import Path

base = sys.argv[1]
registry = "database/migrations/migrations.go"
def git(*args):
    return subprocess.check_output(["git", *args], text=True)
def fail(message):
    raise SystemExit(message)
def entries(text):
    return re.findall(r'Name:\s*"([^"]+)"\s*,\s*Run:\s*(\w+)', text)

old = entries(git("show", f"{base}:{registry}"))
new = entries(Path(registry).read_text())
if len(set(name for name, _ in new)) != len(new):
    fail("Duplicate migration names")
if new[:len(old)] != old:
    fail("Existing migration registrations are immutable; append a forward migration")
for line in git("diff", "--name-status", "--no-renames", base, "HEAD", "--", "database/migrations", "database/schema").splitlines():
    status, path = line.split("\t", 1)
    if path == registry:
        continue
    if status != "A" or not path.startswith("database/migrations/") or not path.endswith(".go"):
        fail(f"Existing migration/schema change is forbidden: {path}")
    source = Path(path).read_text()
    # Refuse destructive/ambiguous schema alterations and arbitrary SQL or data writes.
    if re.search(r'\b(?:Drop\w*|Rename\w*|Truncate\w*|Delete\w*|Change|Raw|Exec\w*|Statement|Update\w*|Unsafe\w*)\s*\(', source, re.I):
        fail(f"Potentially destructive or ambiguous migration: {path}")
    if re.search(r'"(?:DROP|TRUNCATE|DELETE|ALTER)\b', source, re.I):
        fail(f"Raw destructive SQL: {path}")
    name = Path(path).stem
    if name not in {n for n, _ in new[len(old):]}:
        fail(f"New migration is not registered: {path}")
for name, _ in new[len(old):]:
    if old and name <= max(n for n, _ in old):
        fail(f"New migration must be chronologically later: {name}")
    if not Path(f"database/migrations/{name}.go").is_file():
        fail(f"Missing registered migration file: {name}")
print("Forward-only migration policy passed")
