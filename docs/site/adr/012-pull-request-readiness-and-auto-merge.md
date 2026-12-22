---
search:
  boost: 0.3
---

# ADR-012: Pull request readiness, and what may merge itself

A pull request is opened when it is complete and reviewable: no partial implementation, no TODO, FIXME or debugging left in, `task quality:verify`, `task test:unit` and `task docs:validate` passing, and the live tests that cover what it changes run against the local stack. CI runs the rest.

A pull request into next that changes anything a user or an MCP client meets waits for a maintainer to merge it: tools, their names, descriptions, arguments, annotations and results; views; configuration, environment variables and the command line; error messages; what the packages install; the docs pages, the README and the decision records. A pull request that mixes the two kinds is of this kind. Any other pull request into next, to tests, CI, the local stack or internal code with no visible effect, may merge itself by rebase auto-merge once `CI Complete` passes. Resolve its review comments before turning auto-merge on.

Dependabot's minor and patch updates merge themselves through .github/workflows/dependabot-automerge.yml once CI passes. A major update, an update proposed against a branch other than next, any update of a Mattermost image and any update of mcp-client-tests wait for a person: a Mattermost image names a release mm-mcp claims to support (ADR-025), and a green suite is the evidence that a release is adoptable, not the decision to adopt it; a release of mcp-client-tests changes what its runs record, and a person reads and accepts the differences with it (ADR-041).

The Client Drift workflow's pull request, which moves only the client tests' pins (ADR-036), merges itself too, by rebase auto-merge once `CI Complete` passes. Both workflows act with a GitHub App's token, not GITHUB_TOKEN. CI on a pull request that GITHUB_TOKEN opens or updates waits for a person to approve it, and GITHUB_TOKEN may not write a workflow file nobody has pushed, which a rebase merge does when an update to GitHub Actions lands on a next that another update has changed. The App's token runs CI as a person's push would, and for Dependabot's merges it may write workflows; the ruleset holds it to a pull request and `CI Complete` all the same.

A maintainer reviews what users see. Everything else lands on next, which releases nothing, and is looked at as a whole when next is promoted.

## Not chosen

- **Every pull request waits for a maintainer**: Dependency updates and test changes would queue behind a single person, and stale dependencies are their own risk.
- **Every pull request merges itself once green**: A tool's description is what a model reads to decide what to call; no gate judges whether it reads well.
- **GITHUB_TOKEN, with what it cannot merge left to a person**: An update to GitHub Actions that follows another into the same workflow file would wait for a person, which on a day with several is most of them, and every drift pull request would wait for a person to approve its CI.
- **A personal access token**: It acts as the maintainer, whom the ruleset lets bypass its rules, and it expires.
