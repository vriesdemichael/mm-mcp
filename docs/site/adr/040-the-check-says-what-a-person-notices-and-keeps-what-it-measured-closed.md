---
search:
  boost: 0.3
---

# ADR-040: The check says what a person notices, small, and keeps what it measured closed

The client check (ADR-039) is read by three kinds of reader, and it is laid out for the first. A person who asked why a view shows no buttons wants to know what their app does and what that costs them. A person filing an issue, and whoever reads it, want every measurement. A model wants the report. So the check opens with what a person notices, and keeps the rest closed until asked for.

- **A tile for each thing a person sees a view do or not do.** Buttons, pictures, links and full screen, named as the Views page names them. Each is a row of the table of fallbacks (ADR-038), and a tile says one of five things: working, partly, not here, press to try, or still checking. It says so with a mark and a word, never with colour alone. A tile says what a view does in this app, so a thing the host does not say it does is not here, whatever the check's own try of it found (ADR-038).
- **No tile for what a person cannot see or the check cannot verify.** Whether a view's word reaches the model is not a tile: a host takes it and may drop it, so a tile would say it works where it does not. That, the frame's policy and the parts of a result are rows of the measurements.
- **What stops every view is said above the tiles.** A page and an answer from two builds of mm-mcp, and a result that brings no structured output or never comes, are warnings in a sentence, since no tile is true while they hold. The line above them says nothing is missing only once every tile was found working: while one waits for a press, it says nothing was found missing so far.
- **The check is small until pressed.** It opens as one line and a row of tiles, and grows once for a few seconds while it measures whether its frame follows (ADR-039). A press on a tile opens what it means under the tiles, and a second press closes it. It opens in place, since an inline frame is as tall as its content and a popover would be cut off, and since full screen is among the things measured and so cannot be what the check relies on.
- **What is missing is shown, not only said.** A tile that is not working opens to two pictures of a view: one where the thing works, one as it is in this app, such as a draft with Post, Edit and Discard beside the same draft waiting in Mattermost. The pictures are drawn with the views' own styles and words, hold a made-up example and nothing of the person's, not their server's address either, and cannot be pressed or read as a view by a screen reader, which reads the sentence instead.
- **The check needs nothing of what it measures.** It is needed most where a host gives a view nothing, so its page draws with what a view always has: its own script and styles. Its marks and the face in its pictures are drawn shapes, never an image read or fetched, its tiles and what they open are the page's own, calling no tool, and nothing it shows waits on a link, a mode or the clipboard. Under the strictest policy a client gives a view, the only things stopped are the check's own tries of the network, which its report lists.
- **A press on a tile that is not tried yet tries it.** A link and full screen are things a host only says it does until one is opened or asked for (ADR-039), so the press that would open the tile opens the person's Mattermost, or asks for the full screen, and the tile then says what was found. While the host answers, the tile takes no second press. Once tried, the tile opens like the others, with a button to try again, whether the host took the press or refused it: a person may have turned down the app's own question, and one refusal does not say the app never does it.
- **Every measurement and the report stay closed.** One line under the tiles opens them: each thing tried and what it found, the presses only a developer needs, and the report to copy. The report says what the tiles said, so whoever reads an issue sees what the person saw.
- **A picture of the check is enough to start on.** It names the app and its version as the host gave them, and mm-mcp's release.

A new tile is a thing a person notices gone, with a row in ADR-038, a sentence for each thing it can say, and the two pictures. The words are in the page's catalog, as every word of a view is.

The check first listed some thirty rows, which is what an issue needs and what nobody else reads; a person who asked why a view had no buttons got "Call a tool: Does not work". Then it drew a card for each thing, which filled the chat for a question most people ask once.

## Not chosen

- **Every measurement open, as a table**: It answers the developer and loses everyone else, who are the ones asking.
- **A card for each thing, open from the start**: With several things missing it was taller than the conversation around it.
- **The details in a popover or a dialog**: An inline frame is sized to its content, so what overlays it is cut off, in a way that differs by client.
- **The details in full screen**: Full screen is one of the things a client may not give, so the check would lose its details exactly where they matter.
- **A tile that says working from what the host declared**: A client's declaration is what the check exists to doubt (ADR-039); until a press, the tile says press to try.
- **A tile that says working because a try got through where the host declared nothing**: A view does not try what a host leaves out (ADR-038), so the tile would promise buttons no view draws there.
- **A tile for whether the model is told what the person did**: No view can tell whether its word arrived, and in a client measured to drop it the tile said it worked.
- **A score, such as four of five**: The things are not alike: no pictures is a blemish, and no structured output leaves no view at all.
- **The person's own posts and people in the pictures**: The check draws nothing from Mattermost (ADR-039), and a picture of a view is easier to trust as a picture when it is plainly an example.
