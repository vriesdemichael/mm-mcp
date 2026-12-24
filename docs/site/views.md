---
title: Views
description: What mm-mcp shows you in the chat, live, and why pressing Post is safe.
---

# Views

Some AI apps can show more than text: small, interactive panels inside the
chat, which MCP calls views. mm-mcp uses views to show you Mattermost as
Mattermost shows it. You see a thread you asked about, what you missed, and
every post your agent makes. A post your agent drafts for you waits there for
you to check, change and send yourself.

Everything below is live. Each view is the same one mm-mcp shows in your AI
app, playing back a recorded conversation from a test Mattermost. Press
anything: nothing is sent from this page, and **Start over** puts a view back
as it was.

!!! tip "Does my app show views, and what do I need?"

    VS Code shows them once `chat.mcp.apps.enabled` is on in its settings.
    Goose's desktop app shows them as it is. Claude Code shows them in the
    Claude desktop app, without their buttons. Ask your agent
    to run `diagnose` and it tells you whether yours does
    ([Installation](installation.md)). Ask it what views can do in your app,
    and it shows you [a check](#see-what-your-app-lets-a-view-do).

    Seeing a thread, or what you missed, works as soon as mm-mcp is set up.
    Drafting a post, and **Post**, **Edit**, **Discard** and **Mark read** in
    a view, need writes allowed, with `MM_MCP_ALLOW_WRITES=true`
    ([Configuration](configuration.md)).

    In an app that shows no views, everything still works: your agent answers
    in words, and a post it drafts waits in Mattermost for you
    ([more below](#if-your-app-shows-no-views)).

## Check and send a post your agent drafts

Ask your agent to draft something for you, and nothing is posted until you
say so. The draft waits in Mattermost's message box, as your own unsent
draft, and the view shows it exactly as it will look once posted.

<div class="mm-chat mm-chat--wide" markdown>
<div class="mm-chat__bar"><span class="mm-chat__dot"></span>Your agent, with mm-mcp</div>
<div class="mm-chat__body">
<div class="mm-msg mm-msg--you">Jordan asks whether the migration is done. Draft a reply for me to check.</div>
<div class="mm-tool">propose_post, a reply in ~release-planning</div>
<div class="mm-view" data-view="proposal" data-title="A drafted reply, as it will be posted"></div>
</div>
</div>

<p class="mm-try">Try it: press <strong>Edit</strong>, change a word, save,
then press <strong>Post</strong>.</p>

- **Post** sends it under your name, marked as written with AI, and clears
  the draft.
- **Edit** changes the draft. Once you have changed it, it is yours: your
  agent will not replace it.
- **Discard** deletes the draft.
- A link shows where it really goes, next to the words it is written as.

If you change the draft in Mattermost while the view is open, the view
notices, and leaves the draft to you there instead of sending the old text. If
your agent proposes again, your next press shows you the new text first.

### A message to the whole channel

Mattermost asks before a message with `@channel`, `@all` or `@here` notifies
more than five people. The view asks too, with the number of people it will
notify, counted as Mattermost counts them.

<div class="mm-view" data-view="confirm" data-title="A draft that notifies the whole channel"></div>

<p class="mm-try">Try it: press <strong>Post</strong>, then
<strong>Cancel</strong> or <strong>Post anyway</strong>.</p>

## When you already started a message there

Mattermost keeps one unsent draft in each channel and in each thread. If
yours is already there, your agent never writes over it:

- **You asked your agent to improve it:** the view shows the suggested
  changes, word by word, with **Apply** and **Keep mine**.
- **Otherwise:** the view shows your draft next to the suggestion, with
  **Replace mine** and **Keep mine**.

Nothing is changed until you press.

<div class="grid" markdown>
<div class="mm-view" data-view="revision" data-title="Suggested changes to your draft"></div>
<div class="mm-view" data-view="choice" data-title="Your draft next to a suggestion"></div>
</div>

## See a thread

Ask to see a thread and your agent shows it with
[`show`](tools.md#show). You get pictures, formatting, reactions, custom
emoji, images that open full size, in your app's fullscreen where it gives one and otherwise in their post, and the cards a webhook or bot posts,
such as an alert with its red or green bar, and the blocks an integration
posts on Mattermost 11.11 and later, with their columns and the sections you
unfold. A link to another post shows that post quoted below it, a long one cut
short with **Show more** for the rest: press the quote to read the post, in the
view where your app allows it and otherwise in Mattermost. A link to a web page shows the page's card. A picture a link or a
card leads to is named, and opens in your browser: the view itself reaches
nothing outside Mattermost. A post marked Important or
Urgent carries its label, and one that asks to be acknowledged says how many
did, with who when you point at it. A burn-on-read message you have not
opened stays concealed, as in Mattermost: **View message in Mattermost**
takes you there to open it. A call shows when it started and by whom, or
when it ended, how long it lasted and who was in it. A long thread loads more
as you ask.

<div class="mm-view" data-view="thread" data-title="A thread"></div>

<p class="mm-try">Try it: press <strong>2 more replies</strong>, or the chart
to see it full size.</p>

## See what you missed

Ask what you missed, and the view lists:

- your channels with unread messages, by team;
- the posts that mention you;
- the threads you follow that have new replies.

Open a channel right there to read it. Where your agent may post,
**Mark read** marks it read in Mattermost too.

<div class="mm-view" data-view="unreads" data-title="What you missed"></div>

<p class="mm-try">Try it: press <strong>Design</strong> to open it, then
<strong>Mark read</strong>.</p>

## See what your agent posted

When your agent posts for you with [`create_post`](tools.md#create_post),
[`dm`](tools.md#dm) or [`group_message`](tools.md#group_message), the post
shows in the chat as it was posted, and where. An agent that posts in many
places cannot do so out of your sight.

<div class="mm-view" data-view="posted" data-title="A post your agent made"></div>

## See what your app lets a view do

Apps differ in what they let a view do: one shows no profile pictures, another
no buttons. mm-mcp measures it in your own app, with a check your agent shows
you as a view.

### Why apps differ

Views are new. They come from [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview),
an addition to MCP that became official in January 2026. An app chooses whether
to support it, and how much of it. An app that shows views still decides, one
thing at a time, whether it passes a press in a view on to mm-mcp, hands the
view its pictures, opens its links, and gives it the full screen. Of the three
apps mm-mcp is tested in, VS Code does all four at 1.151, Goose hands a view no
pictures and does not give it the full screen, and Claude Code passes no press
on
([which apps show views](#which-apps-show-views)). What an app does changes
with its releases, and an app can say it does a thing and still refuse when a
view asks.

So mm-mcp never depends on a view. Every answer also comes as text, and a view
that lacks one thing keeps the rest and does something else in its place
([what it does instead](#what-it-tells-you)).

[Can I use MCP?](https://caniuse.dev) keeps a public table of what each app
supports of MCP, views included, one thing at a time and with the date each app
was checked. On 5 December 2026 it listed 25 apps. Of those, 16 showed views,
13 passed a view's presses on, 14 handed it pictures, 15 opened its links and
13 gave it the full screen. Look there to see what to expect from an app before
you choose it, or to compare apps. The four tiles of the check are these rows
of its table:

| Tile | Row on caniuse.dev |
|---|---|
| **Buttons** | `serverTools` |
| **Pictures** | `serverResources` |
| **Links** | `openLinks` |
| **Full screen** | `availableDisplayModes`, fullscreen |

The table says what was found in an app on the day it was checked. The check
says what your own app does today, at your version and with your settings, and
what that means for mm-mcp's views.

### When to ask for it

- **A view looks poorer than the ones on this page.** Initials where pictures
  should be, no **Post**, **Edit** or **Discard** under a draft, or an address
  to copy where a link should open.
- **Your app is new to you, or it updated.** What an app lets a view do changes
  from one release to the next.
- **You are about to report a problem with a view.** The check's report is what
  an issue needs first.

Where no view shows at all, the check has nothing to run in. Ask your agent to
run [`diagnose`](tools.md#diagnose) instead, which says whether your app shows
views ([If your app shows no views](#if-your-app-shows-no-views)).

### How to ask

Ask your agent in your own words:

> What can views do in this app?

> Why does this view have no buttons?

It runs [`check_views`](tools.md#check_views). You can also name the tool:
"run check_views". There is nothing to switch on first. The check works with
writes off, and it changes nothing in Mattermost.

The check shows in the chat and says what it finds as it goes. As it opens it
grows for a few seconds and shrinks back: that is one of its measurements.
What this page shows of the check are screenshots, not live views like the
ones above, because the check runs only inside an app.

![The check as it opens in an app that passes everything on: four tiles in a row. Buttons and Pictures say Works, Links and Full screen say Press to try. Under them, a line that opens the technical details and a report.](assets/views/pictures/check-press-to-try-light.png#only-light){ width="640" }
![The check as it opens in an app that passes everything on: four tiles in a row. Buttons and Pictures say Works, Links and Full screen say Press to try. Under them, a line that opens the technical details and a report.](assets/views/pictures/check-press-to-try-dark.png#only-dark){ width="640" }

### What it tells you

Each tile is one thing you would notice in a view, and says one of five things.

| The tile says | What it means |
|---|---|
| **Works** | The check tried it in your app, and it worked. |
| **Partly** | It works in some views and not in others. Press the tile to read which. |
| **Not here** | Your app does not do it. A view does something else instead: see the next table. |
| **Press to try** | Your app says it does it, which an app can say and still refuse. Press the tile and the check tries. **Links** opens your Mattermost in your browser. **Full screen** asks your app for the full screen, and shows a button that takes you back to the chat. |
| **Checking** | The check has not finished with it yet. |

Press any tile to read what it means for you, and press it again to close it.
For a thing that is not there, the tile opens to a view as it looks where the
thing works, beside one as it looks in your app:

![The check in an app that only draws a view: all four tiles say Not here. Buttons is opened, to a draft with Post, Edit and Discard where it works, beside the same draft waiting in Mattermost in this app.](assets/views/pictures/check-buttons-missing-light.png#only-light){ width="640" }
![The check in an app that only draws a view: all four tiles say Not here. Buttons is opened, to a draft with Post, Edit and Discard where it works, beside the same draft waiting in Mattermost in this app.](assets/views/pictures/check-buttons-missing-dark.png#only-dark){ width="640" }

Nothing stops working where a tile says "Not here". A view does this instead:

| | Where your app does it | Where it does not |
|---|---|---|
| **Buttons** | **Post**, **Edit** and **Discard** on a draft, **Mark read**, more of a thread, a channel opened in place | The draft waits in Mattermost for you to send, and a link opens the rest there |
| **Pictures** | Profile pictures, custom emoji, previews of images and files | Initials, emoji names, and a file's name |
| **Links** | A link opens in your browser | The view shows you the address, to copy |
| **Full screen** | An image you open fills the screen | The image opens inside the view |

Two things stop every view, and the check says them in a line above the tiles.

- **The view and what it draws are from two versions of mm-mcp.** A view is a
  page your app reads from mm-mcp, and what it draws is a tool's answer. After
  mm-mcp is updated, an app may show one from before the update and the other
  from after it. Ask for the check again, and if the line is still there,
  start a new conversation or restart your app. Where it happens differs by
  app:
    - **Goose at 1.61.1 and VS Code at 1.151** start mm-mcp anew for each
      conversation and keep it running while the conversation is open. So a
      new conversation gets the version installed then, and an open one keeps
      the version it started with. The line shows in one place: a conversation
      from before the update, opened again after the app was restarted. The
      app kept its answer and reads the page from the mm-mcp it starts now.
      Asking for the check again there is enough.
    - **Claude Code, as of 2.1.309,** keeps the page for a session, so a
      session from before the update draws new answers in the old page. A new
      session gets the current page.
- **Your app hands a view nothing to draw.** A view draws what a tool
  answered. An app that shows the view and does not pass that answer on leaves
  it with plain text, or with nothing, and your agent answers in words.

### What to do when something is not here

"Not here" says something about your app. It is not a mistake in how you set
mm-mcp up, and no setting of mm-mcp turns it on.

- **Carry on.** Every view still shows, and does what the table above says
  instead.
- **Look at your app's settings.** Some apps hold a thing back in one mode and
  not in another: Goose blocks every button in a view in its "approve" and
  "smart approve" modes. [Which apps show views](#which-apps-show-views) says
  what is known of each app.
- **Update your app, and ask for the check again.** Apps add to what they let
  a view do with their releases.
- **Ask the makers of your app for it.** It is theirs to add.

Open an issue with mm-mcp when the check and a view disagree: a tile says
"Works" and a view still lacks the thing, or a view looks broken, not poorer.
What the check found in an app this page does not list is welcome too.

### Report what you found

Under the tiles, **Technical details, and a report for an issue** opens
everything the check tried, one by one, and a report. Press **Copy the report**
and paste it into [an issue](https://github.com/vriesdemichael/mm-mcp/issues/new/choose).
The report holds no credential, post or person, and not your server's address.

It does name your app, its version, and the address of the frame your app draws
views in. In a desktop app that address is one inside the app itself. In an app
you use in a browser it is that app's site, so read the report before you post
it if that site's name should stay private.

Where your app lets it, your agent reads the report too, so you can ask it what
the check found.

## If your app shows no views

Every app still works. A post your agent drafts waits in Mattermost's message
box in every Mattermost app you use, and your agent's answer links to
the place where it waits. Send it, change it or clear it there.

<div class="mm-box" role="img" aria-label="A sketch of the message box in Mattermost, in ~release-planning, with the drafted reply waiting in it, under Sam's post it replies to.">
<div class="mm-box__head">~release-planning</div>
<div class="mm-box__post"><strong>Sam Okafor</strong> The 2.4 release moves to Thursday. Anything blocking, say so here.</div>
<div class="mm-box__input">Thanks @jordan, the migration finished at 09:40. The steps are in [the runbook](https://docs.example.com/runbook-2.4).<span class="mm-box__send">Send</span></div>
<div class="mm-box__note">Draft</div>
</div>

## Which apps show views

| App | Views | Good to know |
|---|---|---|
| VS Code | Yes, with `chat.mcp.apps.enabled` on | At 1.151 it does all the check tries: buttons, pictures, links and full screen. VS Code asks you before your agent drafts a post, as it does before each thing your agent does, reading included. Your own press in a view is not asked about again. |
| Claude Code, in the Claude desktop app | Yes, without buttons | Threads and what you missed show, and on an `https` server a link opens after a confirmation. An image you open fills a pane of its own, and the button beside a view opens the whole view there. As of Claude Code 2.1.309 it passes nothing from a view on to mm-mcp, so a thread brings its pictures along, up to 1 MiB, and only an image's preview opens large. In the other views people show as initials, and a draft waits in Mattermost for you to send, with no Post, Edit or Discard. In a terminal, Claude Code shows text. |
| Codex, the desktop app | Yes | At 26.1204 it does all the check tries: buttons, pictures, links and full screen. It opens an `https` link without asking you, in a browser beside the conversation. An `http` link it takes and then drops, so the check says that the link opens, and nothing does. mcp-client-tests traced that signed out, on Linux. So a view shows you the address of an `http` link it opened, to copy. |
| Goose, the desktop app | Yes | Goose hands a view no pictures, so people show as initials. At 1.61 it says it gives a view the full screen and does not, so an image you open stays inside the view. In its "approve" and "smart approve" modes, Goose blocks every button in a view. The view then says so and offers to open Mattermost instead. |
| Claude desktop, Claude on the web | Not confirmed | These apps cannot be tested by machine. A check by hand is recorded on [mm-mcp#37](https://github.com/vriesdemichael/mm-mcp/issues/37). |
| An app without views | No | Your agent answers in words, and drafts wait in Mattermost. |

VS Code and Goose are tested with every change to mm-mcp, because a machine can drive them. Codex runs too, on every change to what a view shows, signed out and with a model of its own, without holding the change back ([ADR-041](adr/041-every-client-mcp-client-tests-drives-runs-the-views-beside-the-gate.md)).

For an app that is not in this table, [Can I use MCP?](https://caniuse.dev)
says what it supports of views, and [the check](#see-what-your-app-lets-a-view-do)
measures what yours lets one do ([why apps differ](#why-apps-differ)).

## Questions people ask

**Can my agent press Post for me?**
: No. The buttons in a view go through a tool that only the view can use:
  your AI app keeps it away from the agent. Your app is trusted to do that,
  and to press only when you click. mm-mcp cannot tell a click from a script,
  so where that trust is not there, an administrator can take Post out of the
  view with `MM_MCP_POST_FROM_VIEWS=false`
  ([Configuration](configuration.md)). The draft then waits in Mattermost for
  you to send.

**Will people see that AI wrote my post?**
: A post you send with **Post** in the view is marked as written with AI, as
  every post mm-mcp makes is; Mattermost shows that next to it. A draft you
  send from Mattermost yourself is not marked: it is yours. An administrator
  can turn the mark off with `MM_MCP_MARK_AI_GENERATED=false`.

**Can it send something different from what I see?**
: No. Post sends the text the view shows, and only while your draft still
  holds exactly that, as the view put it there. If you typed in the draft, or
  attached a file to it, in Mattermost, the view leaves it to you to send from
  there; if your agent proposed again, the view shows you the new text instead
  of sending. The preview hides nothing: a link shows where it leads, a link
  definition Mattermost does not show is shown, and a character you cannot
  see, or one that turns the text's direction, is flagged, even when it is
  written as its number. Here, the
  name `invoice_fdp.exe` is made to read as `invoice_exe.pdf`:

<div class="mm-view" data-view="preview" data-no-presses data-title="A draft whose text hides an executable"></div>

**Does my agent know what I did?**
: Your app may pass it on: the view tells it, in a fixed sentence, whether you
  posted, changed or discarded the draft. Not every app passes that on, so
  your agent can also check Mattermost: the draft gone, or the post in the
  channel.

**Does the view send my data anywhere?**
: No. The view reaches no network. What it shows comes from mm-mcp through
  your app, pictures included, and mm-mcp talks to nothing but your Mattermost
  ([Security](security.md)). The one page that tries the network is the
  [check of your app](#see-what-your-app-lets-a-view-do), which you ask for: it
  tries your own Mattermost, not logged in, to see whether your app lets it.

??? info "For the technically curious: what happens when you press Post"

    ```mermaid
    sequenceDiagram
        actor You
        participant App as Your AI app
        participant Model as The AI model
        participant mm as mm-mcp
        participant MM as Mattermost
        Model->>mm: propose_post, the message
        mm->>MM: save it as your draft, marked as mm-mcp's proposal
        mm-->>App: the draft
        App->>You: the view: the post as it will be posted
        You->>App: Post
        App->>mm: view_change, post, the text the view shows
        mm->>MM: does the draft still hold that text, and nothing else?
        mm->>MM: post it, marked as written with AI, and delete the draft
        mm-->>App: posted
    ```

    Technically, a view is an [MCP Apps](https://github.com/modelcontextprotocol/ext-apps)
    view: a page that ships inside mm-mcp, which your app runs in a sandbox
    without network access. Its buttons call `view_change`, a tool marked for
    views alone, which mm-mcp offers only to an app that says it shows views,
    and only once writes are allowed. The decisions behind this are in
    [ADR-022](adr/022-mcp-apps-views-on-show-and-on-every-post.md) and
    [ADR-035](adr/035-a-proposed-post-waits-as-the-persons-draft.md).
