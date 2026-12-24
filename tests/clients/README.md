# MCP client tests

This folder runs mm-mcp's views in real AI clients (ADR-041). The harness that does it is [mcp-client-tests](https://github.com/vriesdemichael/mcp-client-tests), and this folder is its consumer folder: it tells the harness how to start mm-mcp and what a person does in each client. The harness runs each client in a container, with a scripted model in place of a real one and no account, and compares what the client did with the expected results in `expected/`.

The harness's pages for agents describe every file, field and check. Read them at the release that `.github/workflows/mcp-client-tests.yml` names, at `https://github.com/vriesdemichael/mcp-client-tests/tree/<release>/docs/agents`, because `main` may describe what that release lacks.

## The files

| File | What it holds |
|---|---|
| `clienttests.json` | The scenarios: what the person says in each conversation, the call the scripted model makes for it, and what each view must show. |
| `mcp.json` | How the harness starts mm-mcp: `mm-mcp serve`, reaching Mattermost at `http://mattermost:8065`, with writes allowed and every write that others see asked about in the client. |
| `compose.yaml` | The server's container: a Debian with mm-mcp's Linux build, on the network of this checkout's Mattermost. |
| `expected/` | What each client surface is expected to measure, one file each, accepted from a run. |
| `bin/`, `server.env`, `clienttests.env`, `.env`, `out/` | Written by `go run ./tools/clienttests prepare` and by a run, and never committed. |

`prepare` seeds the scene the scenarios open on this checkout's Mattermost: the team Acme, with Riley, whom mm-mcp acts as, and four others; a thread in Release planning about the 2.4 release, which mentions Riley; and Priya's question in Design, "Should the 2.4 banner still say beta?". Riley has read neither channel. The scene is made once, and every later `prepare` puts back what a run changed, so each run starts from the same state. `clienttests.env` gives the scenarios the addresses of the thread and the question, whose ids Mattermost chose.

`check_views` is the scenario that matters most: its page measures what the client lets a view do (ADR-039), and the harness reads its report into the rows "What the host lets a view do". `reaction` calls `add_reaction`, which asks the person first; the driver ticks the box and accepts.

Some errors are the right answer, and `expect_error` says which, so their rows read `works`. A scenario that shows a view expects "Nothing was shown" from a client that declares no views, and `reaction` expects "add_reaction did not run" once the question was closed or declined, as `claude -p` closes it.

Each message is written as a person would type it, and the model answers in a sentence, so the screenshot a run takes of each conversation reads as a person's. The words are how the scripted model finds the call, so two messages that do different things never share their words.

## Running a client

After a change to this folder, check it first. The check reads the folder as a run would and names each problem with the scenario and step it is in, in seconds. It needs Docker, and no `prepare`:

```sh
go run ./tools/clienttests check
```

A run needs Docker on an amd64 machine and internet access, to download each client from its vendor:

```sh
task test:clienttests CLIENT=vscode
```

Leave `CLIENT` out to run every client, one after another: `vscode`, `codex`, `claude-desktop`, `claude-code` and `goose`. The task starts this checkout's Mattermost first. Each run is left in `out/<client>/`, with its screenshots, the text each view drew and its logs, and the last lines of the output give the verdict.

A local run reaches the scene on another instance than CI does, whose posts have other ids, so a check whose value holds an id can differ from the expected files. Compare such a run by reading the differences, and accept only from a CI run.

## In CI

`.github/workflows/mcp-client-tests.yml` runs every client, each in a job of its own, on a pull request that changes the server, the views or this folder, on every push to `next`, and by hand. Each job uploads an artifact, `mcp-client-tests-<client>`, whose `report.html` shows each view as the client drew it beside its checks. The workflow is not part of CI Complete, so a failed client does not block a merge.

## Rows that do not work, and why

Each check in an expected file keeps the note the harness gave it, which says why the row reads as it does. The Action uploads the records of every client, passed or failed, so every client's file can be accepted from CI. These rows do not read `works`, and none of them is a fault in mm-mcp:

| Rows | Client | Why |
|---|---|---|
| `reaction.expect.emoji_name`, `not here` | Claude Desktop | Its gateway mode declares no form to ask mm-mcp's question in, so mm-mcp refuses `add_reaction` before anyone is asked, as it must without a yes. The scenario expects that refusal with `without_form_questions`, so `result_form` reads `works`, and there is no reaction to check. |
| `host.csp_listed` and `host.csp_listed_img`, `mixed content`; `host.policy`; and the link presses | Codex | The stack serves Mattermost over `http`. Codex shows a view in an `https` frame, which blocks the fetch as mixed content and asks for the picture at the `https` address, and the check says so. What the app approved then cannot be seen, so the policy is untested. Codex takes an `http` link and drops it, and still answers the view that it opened, as mcp-client-tests traced ([mcp-client-tests#167](https://github.com/vriesdemichael/mcp-client-tests/pull/167)). So the press that opens one `fails`, `does not ask, opens nothing`, and the press that cancels one is `not here`. |
| `host.resources_read`, `partly`, `2 of 5`; `host.sees.pictures`; `host.csp_listed`, `host.csp_listed_img` and `host.policy` | Goose | Goose hands a view every resource as `text`: it decodes a `blob` and drops it, so the image, the PDF and the avatar that the check page reads arrive without their bytes, and the note of `host.resources_read` names those three reads. It does so at 1.64.0 and on its main branch, in `flattenReadResourceResult` of `ui/desktop/src/acp/mcp-apps.ts`. Its frame's policy also stops the stack's address, which mm-mcp declares and VS Code lets through. So the views show no pictures there, and the check says so. |
| `host.size`, `partly` | VS Code | Its frame grows no taller than 675 px, and a taller view scrolls inside it. |

## Accepting a change

A difference is a change of behaviour. Fix it, or accept it when it is meant, and say in the pull request which checks changed and why. Never accept a run to make a failure go away.

To accept a CI run, download the client's artifact, put the client's folder at `out/<client>`, and write the expected files from it with the image the workflow uses:

```sh
go run ./tools/clienttests accept vscode
```

Commit the expected files in the pull request that changes the behaviour they describe.

## Upgrading the harness

Dependabot proposes a new release of the harness by moving the workflow's pinned commit and the release named in the comment beside it, and the auto-merge workflow leaves it for a person (ADR-012). The workflow and `tools/clienttests` take the image from that release. Read the release note, run every client, and accept each difference that the note explains, in the same pull request.
