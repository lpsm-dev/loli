# Contributing to Loli

Thank you for considering a contribution. Follow these guidelines so the change is easy to review.

## Practices

- Create a descriptive branch, for example `feature/new-search` or `fix/help-output`.
- Prefer small, atomic commits.
- Reuse an established solution when one already fits the problem.

## Setup

Use the Go version in [go.mod](go.mod), plus Git, Task and actionlint. From the clone root:

```sh
go mod download
go test ./...
task check
```

Run `go run ./cmd/loli search --help`. The help lists the `file` and `link` searches without calling trace.moe. In search tests, use synthetic responses and do not commit signed URLs or personal files.

## Task

Use `task --list` to see the available tasks. Local tests need no credentials. The [Taskfile](Taskfile.yaml) checks whitespace, validates the CI workflow and runs `gofmt`, `go vet`, build and tests. Independent checks run together. If formatting fails, review the listed files and run `gofmt -w` on them.

A successful `task check` exits with status zero. In the pull request, include the commands you ran and an example of the behavior before and after the change.

## Commit messages

Every commit must follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

```txt
<type>(optional scope): <description>

[optional body]
```

| Type | Meaning |
| --- | --- |
| **feat** | A new feature |
| **fix** | A bug fix. Use `fix` when updating a non-development dependency |
| **docs** | Documentation only |
| **style** | Changes that do not affect meaning, such as whitespace |
| **refactor** | A code change that neither fixes a bug nor adds a feature |
| **perf** | A performance improvement |
| **test** | Adding or correcting tests |
| **build** | Build system changes |
| **ci** | CI configuration and scripts |
| **chore** | Other changes that do not modify source or test files |
| **revert** | Reverts an earlier commit |

The scope is optional and names the area of the change, for example `feat(login): add route`.

Write the description in English, in the imperative mood, without a capital first letter and without a trailing period.

## Pull request process

1. Create a branch from `main`.
2. Make the change and commit it with the convention above.
3. Push the branch and open a pull request to `main`.
4. Describe what changed and how to review it.
5. Use a Conventional Commit title so a squash merge keeps the history consistent.

A maintainer reviews the change. At least one approval from someone other than the author is required.

## Reviewing

- Be respectful and constructive.
- Review logic, code quality and the project standards.
- Suggest a change instead of only naming the problem.
- Ask the author when something is unclear.

## Versioning

This project follows [SemVer](https://semver.org/):

1. **Major**: incompatible changes
2. **Minor**: compatible features
3. **Patch**: compatible bug fixes

[Semantic Release](https://semantic-release.gitbook.io/semantic-release/) computes the next version from the commits since the last release. A maintainer starts it by running the `SemanticRelease` workflow on `main`; a merge alone does not publish a release.
