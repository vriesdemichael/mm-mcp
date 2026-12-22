---
search:
  boost: 0.3
---

# ADR-041: Every client mcp-client-tests drives runs the views, beside the gate

The views also run in mcp-client-tests (`vriesdemichael/mcp-client-tests`), a harness that runs an MCP server's views in five clients: VS Code, Codex (the ChatGPT desktop app), Claude Desktop, Claude Code's CLI and Goose. Each client runs in a container of its own with a scripted model, at the version the harness's release pins and checks, and needs no account: Claude Desktop runs in its gateway mode for third-party model providers, Codex with a custom model provider, and Claude Code's CLI with a model gateway's address, each a route its vendor documents. So three apps that no machine here could drive (ADR-037) are driven on every change, in the modes that need no account.

- **A consumer folder.** `tests/clients` tells the harness how to start mm-mcp and what a person does in each client: open the check (ADR-039), ask `diagnose`, show a thread and what is unread, open a channel in place, and confirm a reaction that mm-mcp asks about (ADR-033). The harness records what each client surface did, and compares it with the expected file accepted from an earlier run, in `tests/clients/expected`. A run fails on any difference. A difference is fixed, or accepted in the pull request that means it, which says why; a run is never accepted to make a failure go away.
- **A scene of its own.** `go run ./tools/clienttests prepare` seeds the team Acme, its people and its posts on the checkout's instance once, and on every later run puts back what a run changes, so that each run starts from the same state. A record compares values, so the scene keeps its names, unlike a live test's fixtures (ADR-008). mm-mcp runs in a container on the stack's network and reaches Mattermost as `http://mattermost:8065`, the same address in every checkout and in CI, so the links and addresses a run records are the same too.
- **A job per client, outside CI Complete.** The MCP Client Tests workflow runs each client in a job of its own, with a Mattermost of its own, on a pull request that changes the server, the views or the folder, on every push to next, and by hand. It does not gate a merge. Goose and VS Code stay in the Client Tests job (ADR-036), whose tests assert what mm-mcp promises, where the harness records what a client did. The workflow joins CI Complete once its runs here have passed without a retry.
- **The release is named in one place.** The workflow pins the harness's action by its commit, with the release beside it, and the image comes from that release's own `compose.yaml`, by its digest, for CI and for `task test:clienttests` alike. Dependabot proposes the next release, and it waits for a person (ADR-012): a release changes what a run records, so its differences are read and accepted with it.

## Not chosen

- **The harness in place of the Client Tests job**: The harness compares a run with what was accepted; it does not say what a view must do, such as drawing a page from one build in a conversation from another, which the client tests assert.
- **The harness in CI Complete from the start**: Until its runs here pass without a retry, it would block pull requests for reasons none of them caused.
- **A scene with fresh names on every run, as the live suite seeds**: The names would differ from what was accepted on every run.
- **mm-mcp reaching the stack through Docker's host gateway**: The stack publishes Mattermost on the loopback address only, which a container on a Linux host cannot reach that way; the stack's own network reaches it on any machine.
- **A copy of the harness in this repository**: It would fall behind the clients it drives, and the harness's own releases test each set of client versions they pin.
