# Local checks

Install Task, Lefthook, Gitleaks and Python 3 alongside the project tools.

Review existing Git hooks and preserve personal scripts before running
`task hooks` once per checkout. Run `lefthook validate` to check the configuration.

Run `task staged` before committing. It rejects overlapping staged and
unstaged changes and checks the index for whitespace errors and secrets.
Lefthook checks Conventional Commit subjects locally and validates outgoing
commits against the destination refs before running `task check`. Fetch
missing history if the push range cannot be established.

Before handing off changes, run `task gate:changed` at the repository root.
It checks the branch diff from the merge base with `origin/main` and runs
the project checks. Use `task gate:changed -- --base REF` for another base.
Pull requests use the shared workflow to validate commit subjects, scan
for secrets and run the checks against the pull request base.
