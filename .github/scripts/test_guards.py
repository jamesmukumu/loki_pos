"""The release guard is also validated by the real protected PR status check."""
import py_compile
for path in (".github/scripts/migration_guard.py", ".github/scripts/release_guard.py"):
    py_compile.compile(path, doraise=True)
