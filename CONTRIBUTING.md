# Contributing

Thanks for considering a contribution.

This project validates its tools against a **real Mattermost** rather than
against mocks. The instance is Mattermost Team Edition in Docker, free and
unlicensed, so you can run the full suite locally with no account and no
secrets — the same suite that runs on your pull request.

## Prerequisites

| Tool | Why |
|---|---|
| **Go** | building and testing; go.mod pins the toolchain, and Go fetches it |
| **[Task](https://taskfile.dev)** | every workflow in this repo is a `task` target |
| **Docker** | runs the local Mattermost for the live suite |
| **git** | |

Recommended, not required: [lefthook](https://lefthook.dev) runs the unit tests
before each commit and the fast gates before each push, and
[uv](https://docs.astral.sh/uv/) builds the documentation site. Node is needed
only to validate an `.mcpb` bundle locally.

Install the Task CI runs, pinned as `GO_TASK_VERSION` in
`.github/tool-versions.env`:

```bash
go install github.com/go-task/task/v3/cmd/task@v3.48.0
```

```bash
lefthook install
```

## First run

```bash
git clone https://github.com/vriesdemichael/mm-mcp
cd mm-mcp
task test:unit
```

The unit suite needs no network and no Mattermost. If it passes, you have a
working environment. `task` lists every task.

## Running the live suite

This is the gate that matters, and the one most changes need.

```bash
task test:live
```

It starts this checkout's Mattermost first when it is not running. A fresh
instance is ready in about fifteen seconds once the image is pulled, and the
suite takes seconds. `task test:live STACK=esr` runs it against the Extended
Support Release, and `task test:live RELEASE=11.9.2` against any release.

Each checkout, every linked worktree included, has its own instances, so
parallel work never shares one; see [docker/README.md](docker/README.md).

## Making a change

**Branch from `next`.** Every change targets `next`; `main` moves only when a
maintainer promotes `next` onto it, and only `main` releases
([ADR-011](docs/site/adr/011-next-integrates-and-main-releases.md)). A pull
request opened against `main` is moved to `next` for you, and CI runs again
against `next`.

**Use [Conventional Commits](https://www.conventionalcommits.org/).** The commit
type decides the version of the release your change ships in:

| Type | From 1.0.0 | Before 1.0.0 |
|---|---|---|
| `feat` | minor | patch |
| `fix`, `perf`, `revert` | patch | patch |
| any type with `!`, or a `BREAKING CHANGE:` footer | major | minor |
| `ci`, `chore`, `docs`, `style`, `refactor`, `test`, `build` | **no release** | **no release** |

A breaking change is one that breaks a configuration that works today: a tool
renamed or removed, an argument renamed or made required, a result's shape
changed, an environment variable renamed.

**Close issues from the commit that fixes them.** Put a closing keyword in the
commit's body, one per issue: `Closes #5, closes #6`. GitHub acts on it when the
commit reaches `main`, so the issue closes when `next` is promoted, with the
release that promotion cuts if its commits call for one
([ADR-017](docs/site/adr/017-planning-in-github-issues.md)).

**Keep history linear.** Rebase onto `next`; never merge `next` into your branch.

```bash
task pr:rebase
```

**Every tool has a live test.** A tool no live test calls fails the unit suite
(`TestEveryToolIsCalledByALiveTest`). Call it with an
`mcp.CallToolParams{Name: "..."}` literal, so the check can read it, and assert
on what it returned.

**A tool that writes is gated, and checked when others see the change.**
Annotate it as not read-only. When what it changes is seen by others, have the
call state what it does to them as values mm-mcp reads, take its places by
address, and confirm each call with the person while the server is set to ask;
when it is the user's alone or gone in seconds, such as following a thread or
showing them typing, say why it does not ask
([ADR-021](docs/site/adr/021-read-only-by-default.md),
[ADR-033](docs/site/adr/033-the-client-decides-whether-a-write-runs.md)).

## Before opening a pull request

```bash
task quality:verify
task test:unit
task docs:validate
```

and the live tests that cover what you changed. `task quality:format` fixes
formatting.

### What the git hooks do

- **pre-commit** runs the unit suite.
- **pre-push** runs `task quality:verify` — formatting, line endings, the
  decision records, the vendored specifications, golangci-lint — builds the live
  suite without running it, and builds the docs.

The live suite and the coverage gate run in neither: they need Docker, and CI
runs them on every pull request. Run `task quality:coverage` when you want the
full gate locally; when patch coverage fails, add tests and re-run
`task quality:coverage:gates`, which re-checks the profiles already in `.tmp/`
in seconds. Do not bypass hooks with `--no-verify`.

### Line endings

`.gitattributes` pins every file to LF on every platform. If a tool writes CRLF
anyway, `task quality:line-endings:verify` fails; fix it with:

```bash
git add --renormalize .
```

## What CI checks

| Job | What it does |
|---|---|
| Release Flow | refuses every pull request into `main` and points it at `next` |
| Unit Tests | formatting, line endings, the decision records, the vendored specifications, golangci-lint, govulncheck, the unit suite with coverage and under the race detector, and that the live suite compiles |
| Unit Tests (windows-latest), Unit Tests (macos-latest) | the unit suite on Windows and macOS |
| View Tests | the MCP Apps view page in Playwright's Chromium, inside the official MCP Apps bridge (`task test:views`) |
| Client Tests | the views in Goose and VS Code at their pinned versions, with a scripted model, against the newest release (`task test:clients`) |
| Live Tests | starts Mattermost and runs the live suite, on the newest release and the Extended Support Release |
| Coverage Gates | global and patch coverage over the unit and live profiles merged |
| Codecov | publishes coverage history and the README badge |
| Docs Site | builds the documentation strictly |
| Release Artifacts | builds every platform's archive, SBOM and `.mcpb` bundle |
| CI Complete | passes only when every job above did; the one status branch protection requires |

A weekly workflow also runs the live suite against every Mattermost release
between the two ends, and a daily one runs the client tests on each client's
newest release: it proposes moving their pins when those pass, and opens an
issue when they fail. The MCP Client Tests workflow runs the views in the five
clients of mcp-client-tests on a pull request that changes the server, the
views or `tests/clients`; it is not part of CI Complete, so it never blocks a
merge. Live tests run on pull requests from forks; if they fail on yours, the
failure is real.

## How the views are tested

The MCP Apps views are tested at three levels
([ADR-037](docs/site/adr/037-the-views-are-tested-in-the-bridge-in-real-clients-and-by-hand.md)):

| Level | Where it runs | Locally |
|---|---|---|
| The page, in the official MCP Apps bridge | View Tests, every pull request | `task test:views` |
| Goose and VS Code, with a scripted model | Client Tests, every pull request; Client Drift, daily, on each client's newest release | `task test:clients` |
| VS Code, Codex, Claude Desktop, Claude Code and Goose, in containers with a scripted model, compared with accepted results | MCP Client Tests, beside CI Complete ([ADR-041](docs/site/adr/041-every-client-mcp-client-tests-drives-runs-the-views-beside-the-gate.md)) | `task test:clienttests CLIENT=vscode` |
| Apps signed in, and apps no machine can drive, such as Claude on the web | by hand, before a release that changes the views | the Client check issue form |

What a model does with the tools is not measured: that depends on the model,
and measuring it across models is for whoever deploys mm-mcp with theirs.

`task test:views` bundles the bridge with Node and runs the page in
Playwright's Chromium, which it installs.

The documentation's Views page runs the same page in the same bridge, played
recordings of what each view drew on a real Mattermost.
`task docs:record-views` makes them again from a scene it seeds on this
checkout's instance, with its people and places renamed, and a unit test
fails when a recording no longer decodes into what its tool answers.
`task docs:serve` and `task docs:validate` put the page and the bridge into the
site first, which needs Node. The README shows pictures of two views instead,
since GitHub runs no script: `task docs:view-pictures` takes them in GitHub's
light and dark colours, and a unit test fails when the page or a recording
changed since.

`task test:clients` installs Goose's desktop app and VS Code at the versions
`.github/tool-versions.env` pins, starts Mattermost, and runs the client tests
(ADR-036). Each client draws on your screen while it runs; on Linux without a
display the task uses Xvfb. A failed test leaves a screenshot and the logs in
`.tmp/clients-artifacts`.

To watch a client do what a test does, serve the scripted model with
`go run ./tools/scriptedmodel`, point the client's OpenAI-compatible provider
at `http://127.0.0.1:18080/v1` with the model `scripted-model`, add mm-mcp as
a server named `mattermost`, and send, for example,
`SCRIPT show {"kind":"thread","post_id":"<id>"}`.

`task test:clienttests` runs the views with
[mcp-client-tests](https://github.com/vriesdemichael/mcp-client-tests), at the
release the MCP Client Tests workflow names: each client in a container of its
own, downloaded from its vendor, with a scripted model and no account, against
a scene `go run ./tools/clienttests prepare` seeds on this checkout's
Mattermost. It needs Docker. A run fails on any difference from the expected
results in `tests/clients/expected`; `tests/clients/README.md` says how to read
a run and accept a change.

Apps signed in, and apps no machine can drive, Claude on the web among them,
are checked by hand before a release that changes the views, with the
[Client check](https://github.com/vriesdemichael/mm-mcp/issues/new?template=client-check.yml)
issue form: it asks what the client tests ask, with the app's MCP logs as the
record.

## Translating the views

The MCP Apps views show their own words from a catalog per language,
`internal/views/page/catalogs/<language tag>.json`; English, `en.json`, is the
first. Adding a language is adding one file: every word English has, with the
same `{placeholders}`, and for a word that counts, its plural forms as
[`Intl.PluralRules`](https://developer.mozilla.org/docs/Web/JavaScript/Reference/Global_Objects/Intl/PluralRules)
names them, `one` and `other` at least. A view picks the language of the AI
application it is shown in, and English where there is no catalog for it.
`go test ./internal/views/` checks the catalogs against English; what people
wrote in Mattermost is never translated.

## Where the deeper detail lives

- [`AGENTS.md`](AGENTS.md) — the mechanics and gotchas of working in this
  repository. Written for AI agents, but the content applies to anyone.
- [`docs/site/adr/`](docs/site/adr/index.md) — the decision records. If you want
  to know *why* something works the way it does, it is there.
- [`docker/README.md`](docker/README.md) — the local Mattermost instances.

## Reporting bugs

Open an issue and pick **Bug report**. Anything that is not a bug — a feature, a
question, an idea worth arguing about — goes in a blank issue. Discussions are
not enabled, so issues are the venue for design conversation too.

For security vulnerabilities, see [`SECURITY.md`](SECURITY.md) — please do not
open a public issue.

## Opening a pull request

The template asks for three things, and deliberately not for a checklist: CI
runs the gates and knows whether they passed. It asks for what no gate can work
out: what the change does, **why**, and whether it is a *decision* that needs a
record.

## Writing a decision record

A record states a rule as it holds now. It is `NNN-slug.md` in `docs/site/adr/`,
opens with the search front matter the others carry and `# ADR-NNN: Title`,
gives the rule first and then why it holds, in prose, and may end with a
`## Not chosen` list of `- **Alternative**: why not`.

- When the rule changes, change the record. How it came to change is in git.
- When a rule no longer holds, delete the record and every mention of its
  number; `TestEveryADRMentionHasARecord` fails on one left behind. A number is
  never used again.
- Say each thing once. A `Not chosen` entry gives a reason the body does not.
- Keep it short. Every sentence states a rule, a reason it holds, or what to do.
- After adding or deleting a record, run `task docs:adr-index`.

## Code of conduct

Participation is covered by the [Code of Conduct](CODE_OF_CONDUCT.md). In short:
argue about the code as much as you like, not about the person.
