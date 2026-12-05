---
search:
  boost: 0.3
---

# ADR-039: What a client lets a view do is measured from inside a view, when the person asks

What a client lets a view do is measured, not read from what it declares. Nearly all of it passes between the page and its host, where the server sees nothing, and a declaration does not say whether the thing works: a client has declared links and refused an `http` address, and another has declared tool calls and refused every one. `check_views`, which the model calls when the person asks what their app can do or why a view lacks something, shows a check that tries each thing from inside a view. `diagnose` cannot: it runs in the server.

The check is a tool of its own with a page of its own, `ui://mm-mcp/check`, because a host binds a page to a tool and because its network checks need a page that declares domains. That page is the one exception to a view declaring none (ADR-022): it declares the server's own address, so that a fetch and an image show whether the client honours what it says it approved, and it asks for clipboard writes, to copy its report. It draws nothing from Mattermost.

- **What it tries on its own changes nothing in Mattermost.** It reads its own fixtures, a picture, a text file and a PDF, and the person's own profile picture, of which it reports only whether it arrived. It calls `view_check`, a tool only views call, which changes nothing. It tries to reach the server's address and one that never resolves. It grows once and shrinks back, to see whether its frame follows, and hands its report to the host for the model. A host runs a view's code again when a conversation is reopened (ADR-022), so all of this runs again then, which is why none of it writes or opens anything.
- **What opens something waits for a press.** A link, a window, the clipboard and a display mode are tried only when the person presses, since a view acts only on a click (ADR-022).
- **What a host only says it does is offered, not working.** A capability the host declares and the check has not tried is reported as offered. It is working once a press worked, and missing once one failed, whatever was declared. A capability the host leaves undeclared is reported as missing, even where the check's own try of it got through: a view takes the host at its word and never tries it (ADR-038). The report then says the host passed on what it did not declare.
- **What only a person can see, it asks.** Whether a plain link or a window opened, the page asks the person, yes or no.
- **What cannot be measured is named.** Whether a client hands `_meta` or `structuredContent` to its model, whether it passes on a view's word to the model after taking it, and where it keeps a result on disk cannot be seen from a view or a server. The report lists what it did not measure, and those stay measurements by hand (ADR-037).

The report leaves by every route there is, since the check cannot rely on the routes it tests: on the page, to copy; through `ui/update-model-context`, for a model that reads it; and through `view_check` to the server, where `diagnose` gives it to the model with what has reached the server of a view's reads and calls. It holds what the host declared, what each check found, everything the frame's policy stopped, what the person saw on the page (ADR-040), and what that means for the views (ADR-038).

The report gets pasted into issues, which decides what it holds of the person and their setup.

- **It holds no credential, post or person, and not the server's address.** The page takes the address, the server's name with and without its port, and the person's picture out of whatever a host's error repeats.
- **It names the app**, as the host named itself and by the origin of the frame the view sits in, since which app it was is the first thing an issue needs.
- **It stays small.** The server keeps one report, at most 16 KiB, in memory, until it stops. So the report keeps the latest twenty of the host's changes of mode and size, and counts the rest.

The check says when its page and its answer are from two builds of mm-mcp. The page carries a stamp of what this build's pages were made from, and compares it with the one the call's result carries. Either may be the older. A client may keep a page for a session and draw later answers in it after mm-mcp was updated, and a client may keep an answer and draw it again, in the page of the mm-mcp it starts then, when the conversation is reopened. A stamp says that the two differ, not which is the older, so the check names both causes and has the person ask for the check again. The client tests update mm-mcp under each client and hold where the two differ (ADR-036).

A person whose view shows no buttons cannot tell mm-mcp's fault from their client's, and neither can whoever reads their issue. A measurement taken in their client, at their version, on their machine, answers it, where a table of clients kept by hand is out of date with each client's release.

## Not chosen

- **Reading what the client declares, in `diagnose`**: A declaration is what a client says, and the check exists because clients say more than they do.
- **The check as a kind of `show`**: A host binds a page to a tool, and `show`'s page promises to reach no network.
- **The check trying `ui/message`**: It enters the conversation as the person's own words, and mm-mcp never sends it, so the check reports only whether it is declared.
- **The report alone in `diagnose`**: A client that passes on no call from a view would leave it nowhere.
- **The server's address in the report**: The report is pasted into public issues, and an address names an organisation.
- **Running the check on every view, unasked**: It reaches the network and reads fixtures, which a view that draws a thread promises not to do.
- **A table of clients and versions in the documentation, in place of a check**: It is out of date with each client's release, and says nothing of a client nobody tried.
- **A public table, such as caniuse.dev, in place of a check**: It says what a client did on the day it was checked there, not what this person's client does at their version and with their settings, and not what that means for mm-mcp's views. The Views page links it, for choosing and comparing clients.
