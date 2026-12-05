---
search:
  boost: 0.3
---

# ADR-038: A view does less where its client does less, and each loss has a fallback

MCP Apps is optional at every step. A client may render no views, or render them and pass on only part of what a view asks of its host. mm-mcp works in every such client, and nothing it does depends on a view: every tool's answer is whole as text and as structured output, and a view only shows it (ADR-022).

A client that declares no views on a request gets words. `show` says nothing was shown and fetches nothing, a proposed post waits as the person's draft in Mattermost and the answer links the place (ADR-035), and `check_views` says there is nothing to measure.

A client that renders views is not placed on a ladder. Each thing a view asks of its host is given or not on its own: Goose passes a view's calls on and hands back no pictures, and Claude Code draws a view and passes on neither. So each thing has a fallback of its own, and a view that loses one keeps the rest.

| What a view asks of its host | What the person gets from it | Without it |
|---|---|---|
| **Structured output**, the tool's result | The view itself | The view shows the result's text, or says there is nothing to show; the model answers in words |
| **Buttons**, calls to the tools only views call | Post, Edit, Discard and Replace mine on a draft, Mark read, more replies of a thread, a quoted post or a channel opened in place | The draft waits in Mattermost for the person to send, and what would open in place opens in Mattermost through a link |
| **Pictures**, reads of resources | Profile pictures, custom emoji, image previews, file previews | Initials, emoji names, and a file's card or an image's name where its preview would be |
| **Links**, opened by the host | A link opens in the person's browser | The view shows the address, to copy |
| **Full screen**, as a display mode | An opened image fills the frame | The image stays open in its post |
| **Word to the model**, an update of its context | The model is told what the person did in a view | The model learns it from Mattermost, the draft gone or the post in the channel |
| **Theme, fonts and language** | The view looks like the app around it | Colours of its own for light and dark, the system's font, the browser's language where the page has it and English otherwise |
| **A frame that follows its height** | The whole view, without scrolling | The view scrolls inside the frame |

Four rules hold for every row.

- **A host is taken at its word where it says no.** A capability it leaves out at the handshake is never tried: the view draws the fallback from the start, with no button that cannot work.
- **A host that says yes and then refuses gets the fallback when it refuses.** Where the person pressed for the thing itself, a button or a link, the view says in one sentence that this app does not do it here, and offers the way through Mattermost or the address to copy. Where it only comes with something else, a picture with a post or the full screen with an image the person opened, the fallback is drawn without a word: initials, or the image left open in its post. Goose's approval modes refuse every call a view makes, after declaring them, and Goose lists the full screen and does not give it.
- **A fallback changes nothing and asks nothing.** It never posts, never asks the person a question (ADR-033), and never tries again on its own what was refused: a link is asked for again only at the person's next press, and the full screen not again.
- **A fallback does not go by the client's name.** It follows what the host declares and answers. The one exception is measured and bounded: to Claude Code, a thread brings its pictures along (ADR-022).

A new thing a view asks of its host comes with its fallback, a row here, a browser test of the view without it, and, where a person would notice it gone, a tile in the check (ADR-040). `TestEveryTileOfTheClientCheckHasARecordedFallback` holds the tiles to this table.

The clients named here are examples, as measured when this was written. Which client gives what is kept in no record, since it changes with each client's release. The client tests hold it at the pinned versions (ADR-036), the Views page says it for people, and the check measures it in the client at hand (ADR-039).

The people who use mm-mcp do not choose their client for its MCP Apps support, and of the three clients measured, one gives a view all four things the check's tiles hold. A view that showed nothing wherever one thing was missing would show nothing in the other two.

## Not chosen

- **Requiring a client that passes everything on**: Of the three clients measured, one passes on all four things the check's tiles hold, and a person's client is rarely theirs to choose.
- **Named tiers, such as basic and full**: Clients do not fall on a ladder: one passes calls on and no pictures, another neither, so a tier would misstate both.
- **Deciding by the client's name and version**: A name says nothing of the next release, and a client mm-mcp has never seen would get no view at all.
- **Hiding a view where something is missing**: What the view still shows, a thread laid out as Mattermost lays it out, is most of why it is there.
- **Trying what the host said it does not do**: A button that fails on every press teaches the person not to press.
- **A fallback that reaches Mattermost another way, such as the view fetching pictures itself**: A view has no credential and declares no network (ADR-022), which is what makes it safe to draw other people's text.
