---
search:
  boost: 0.3
---

# ADR-015: Governance tests are verified by breaking them

A governance test asserts an invariant over everything of one kind the repository holds, rather than a behaviour of one function, so that one added later is held to it without anyone remembering to. Each lives in a file whose name ends in governance_test.go, beside what it guards, and runs with the unit suite. Three rules govern them. Break a guard before trusting it. Prefer making a contradiction unrepresentable over testing for it: when two declarations answer the same question, derive one from the other. And keep the set listed here, which `TestTheGovernanceRecordListsExactlyTheGovernanceTests` holds in both directions. The set:

- `TestEveryToolDeclaresItsHintsAndTitle`: every MCP tool sends a title, a title in its annotations and all four hints, each true or false, as tools/list crosses the wire.
- `TestNoToolIsOpenWorld`: no MCP tool is annotated open-world.
- `TestAReadOnlyServerListsOnlyReadOnlyTools`: without writes allowed, no tool that writes is offered.
- `TestAllowingWritesAddsExactlyTheToolsThatWrite`: allowing writes adds exactly the tools not annotated read-only.
- `TestEveryListPagesByCursor`: every tool that answers with a list takes limit and cursor and answers with next_cursor, unless its input bounds it.
- `TestEveryToolThatWritesAsksFirstWhenOptedIn`: on a server set to ask, every tool that changes what others see refuses a client that cannot be asked, before it reaches Mattermost.
- `TestAServerThatDoesNotAskLeavesTheCallToTheClient`: a server that does not ask, the default, lets each call through and says in no description or instruction that the person is asked; one set to ask says so of each tool that does; and only forcing a human in the loop marks those tools for Claude Code to ask on every call (ADR-033).
- `TestAToolThatDoesNotAskChangesNothingOfOthers`: a tool that changes Mattermost without asking says why, and is not destructive.
- `TestEveryWriteOthersSeeTakesItsPlacesByAddress`: a tool that changes what others see takes each channel, post and team by address alone, and says so in its input schema; no other tool does (ADR-030).
- `TestOnlyALocalServerOffersTheToolsThatWriteItsFiles`: a tool that writes this machine's files is offered by a local server only, whether writes are allowed or not.
- `TestEveryToolIsCalledByALiveTest`: every MCP tool is called by name in tests/live.
- `TestTheToolsPageDocumentsEveryToolAndOnlyThose`: the tools page documents exactly the tools the server has.
- `TestTheConfigurationPageAsksForEveryToolThatWouldAsk`: the Claude Code ask rules the configuration page gives name exactly the tools that change what others see (ADR-033).
- `TestTheToolsPageLinksAndMarksEveryTool`: every tool on the tools page has a chip that links to its entry, both say whether it is checked, yours alone or reaches the disk, and the counts at the top add up.
- `TestEveryToolDeclaresTheOperationsItCalls`: every tool declares the operations it calls, each in the newest specification and served by the newest router.
- `TestAReadOnlyToolCallsOnlyOperationsThatRead`: a tool annotated read-only calls only operations that read: GET, HEAD, or a search or lookup that takes a POST.
- `TestALocalToolOnlyReadsMattermost`: a tool that writes this machine's files calls only operations that read.
- `TestNoToolRevealsOrBurnsAPost`: no tool or resource calls RevealPost or BurnPost, each of which ends a burn-on-read post for a person who never saw it.
- `TestEveryParameterOfACalledOperationIsAccountedFor`: every parameter and body field of a called operation is set, fixed or omitted with a reason.
- `TestEveryToolArgumentSetsAParameterItCalls`: every argument a tool takes sets a parameter it declares, shapes the answer, or is checked against a count mm-mcp makes, saying how, and every declared argument is taken.
- `TestEveryDifferenceBetweenSupportedReleasesIsHandled`: an operation that differs on the oldest supported release is handled, said so, and listed on the releases page.
- `TestTheConfirmationThresholdIsEachSupportedReleasesWebApps`: the member count above which mm-mcp takes Mattermost to ask before a message alerts a channel is the web app's own, at each supported release's tag (ADR-026).
- `TestEveryStatementOfTheConfirmationThresholdIsTheNumber`: every place that writes that member count out, the `notifies` argument's description, the refusal, the tools page and ADR-031, states mm-mcp's own number.
- `TestOnlyAToolWhoseEveryCallThePersonSeesCarriesAView`: only a tool whose every call the person should see carries an MCP Apps view (ADR-022).
- `TestAViewDrawsItsDataToolsOutputUnchanged`: every tool a view draws from answers exactly as the data tools it reads with, in each shape it answers in.
- `TestEveryToolOnlyViewsCallIsForViewsAlone`: a tool marked for views alone is offered only to a client that renders views, and refuses one that does not, before Mattermost is reached.
- `TestThePageBuildsNoHTMLFromStrings`: the view page's scripts build elements, never HTML from a string, and set no picture they have not checked.
- `TestThePageNeverSpeaksForThePerson`: the view page sends no message in the person's name.
- `TestThePageIsOneSelfContainedDocument`: the view page is one document with one script, names no other host and loads nothing.
- `TestThePageDeclaresEachNameOnce`: no two of the view page's scripts, which share one scope, declare the same name.
- `TestTheClientCheckBuildsNoHTMLAndNeverSpeaksForThePerson`: the client check's scripts build no HTML from a string and send no message in the person's name.
- `TestTheClientCheckIsOneDocumentThatReachesOnlyTheServer`: the client check is one document that names no host but the server's and one that never resolves.
- `TestTheClientCheckDeclaresEachNameOnce`: no two of the client check's scripts, which share one scope, declare the same name.
- `TestEveryTileOfTheClientCheckHasARecordedFallback`: every tile the client check draws is a thing ADR-038's table gives a fallback, under the name the tile shows.
- `TestEveryWordThePageShowsIsInEnglishAndEveryEnglishWordIsShown`: the view page's words and the English catalog agree.
- `TestEveryCatalogHasTheEnglishWords`: every catalog of the view page has exactly English's words, with their placeholders and plural forms.
- `TestTheRepositorysRecordsLoad`: every decision record parses, and no two share a number.
- `TestTheRecordIndexIsCurrent`: the record index is what the records generate.
- `TestEveryADRMentionHasARecord`: nothing in the repository names a record that does not exist.
- `TestNoRecordNamesAMattermostVersion`: no record restates which Mattermost releases are supported.
- `TestTheGovernanceRecordListsExactlyTheGovernanceTests`: this list and the governance tests agree.
- `TestEveryActionIsPinnedToACommit`: every workflow action is pinned to a release's commit, with the release named beside it.
- `TestEveryToolVersionIsPinnedInOnePlace`: no workflow or task states a tool's version; each reads it from .github/tool-versions.env, and CONTRIBUTING.md installs the Task CI runs (ADR-002).
- `TestEveryVariableTheSourceNamesIsListed`: every environment variable the shipped code names is in config.EnvironmentVariables, which the seal empties.
- `TestTheConfigurationPageNamesEveryVariableAndOnlyThose`: the configuration page documents exactly the variables mm-mcp reads.
- `TestTheBundleSetsEveryVariableAPersonConfigures`: the .mcpb manifest sets every variable mm-mcp reads but the test-only network block, and server.json's are written from it (ADR-023).
- `TestEveryTestPackageIsSealed`: every package under cmd/ and internal/ with tests seals its process.
- `TestTheOldestSupportedReleaseIsTheESRStacks`: the release older than which mm-mcp warns at start is the one the ESR stack runs.
- `TestNoFileHidesACharacter`: no file of the repository holds a character the eye cannot see or that turns the text's direction; a page or a test that needs one writes it as an escape.
- `TestEveryTestTheSecurityPageNamesExists`: every test the security page names for a mitigation exists.
- `TestEveryLinkToTheSiteNamesAPageItPublishes`: every address on the published site that the repository writes out is the site's root, llms.txt, or a page of the newest release, and llms.txt links by whole addresses.

Break a governance test before adding it, and before trusting one you did not write: record what breaks it, and that you saw it fail. Add it to the list above in the same change. A guard that scans the tree also fails when it finds too little to scan, so a scan that has stopped matching cannot report perfect compliance. Do not write a test that compares a value to something derived from it.

A guard that has stopped guarding still runs, still passes and still occupies the slot. A tautological one reads correctly, because its only fault is that both sides come from the same place, and that is invisible until the sabotage is run.

## Not chosen

- **Keep the list in AGENTS.md**: Nothing verifies AGENTS.md. A list is worth having only if something checks it.
- **Trust review to catch a tautological guard**: It reads exactly like a real one; only running the sabotage tells them apart.
