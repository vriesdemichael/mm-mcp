// Test only (ADR-036): operates a client's window over CDP for the client
// tests, one command a run, and prints what it found as JSON on stdout:
//
//   node driver.mjs <command> '<json arguments>'
//
// Every command takes the client ("goose" or "vscode") and the debugging port
// it was started with. The Go tests start the client, seed Mattermost and
// decide what each answer means; this only types, clicks and reads. Every wait
// is on a condition, with a deadline, never a fixed time.
import { chromium } from "playwright-core";

const [command, raw] = process.argv.slice(2);
const args = JSON.parse(raw || "{}");
const deadline = Date.now() + (args.timeout ?? 90_000);
let browser;

// until polls check until it answers something truthy, or fails at the
// deadline saying what it waited for.
async function until(what, check, every = 250) {
  let last;
  while (Date.now() < deadline) {
    try {
      const found = await check();
      if (found) return found;
    } catch (error) {
      last = error;
    }
    await new Promise((resolve) => setTimeout(resolve, every));
  }
  throw new Error(`timed out waiting for ${what}${last ? `: ${last.message}` : ""}`);
}

// mainPage is the client's window: Goose's only page, VS Code's workbench.
async function mainPage(browser) {
  return until("the client's window", () => {
    const pages = browser.contexts().flatMap((context) => context.pages());
    if (args.client === "vscode") return pages.find((page) => page.url().startsWith("vscode-file"));
    return pages.find((page) => !page.url().startsWith("devtools"));
  });
}

// frameText is a frame's visible text, with that of the frames inside it from
// its own origin, or "" when it cannot be read. VS Code draws a view in such a
// frame inside its webview's, which Playwright does not list.
async function frameText(frame) {
  try {
    return await frame.evaluate(() => {
      const texts = [];
      const walk = (doc) => {
        if (!doc) return;
        texts.push(doc.body ? doc.body.innerText : "");
        for (const inner of doc.querySelectorAll("iframe")) {
          try {
            walk(inner.contentDocument);
          } catch {
            // Another origin's frame, which Playwright lists itself.
          }
        }
      };
      walk(document);
      return texts.join("\n");
    });
  } catch {
    return "";
  }
}

// clickButton clicks the first button whose text matches name, in the frame or
// a frame inside it from its own origin, as a person's click would land.
async function clickButton(frame, name) {
  const clicked = await frame.evaluate((pattern) => {
    const wanted = new RegExp(pattern, "i");
    const find = (doc) => {
      if (!doc) return null;
      const button = [...doc.querySelectorAll("button")].find((b) => wanted.test(b.innerText));
      if (button) return button;
      for (const inner of doc.querySelectorAll("iframe")) {
        try {
          const found = find(inner.contentDocument);
          if (found) return found;
        } catch {
          // Another origin's frame.
        }
      }
      return null;
    };
    const button = find(document);
    if (!button) return false;
    button.click();
    return true;
  }, name);
  if (!clicked) throw new Error(`no button matches ${name}`);
}

// viewFrame is the frame below the window whose text holds text, holds also
// where that is given, and does not hold without where that is. Not finding
// it, it says which frames it saw.
async function viewFrame(page, text, without, also) {
  const wanted = `a view that shows ${JSON.stringify(text)}${also ? ` and ${JSON.stringify(also)}` : ""}${without ? ` and not ${JSON.stringify(without)}` : ""}`;
  try {
    return await until(wanted, async () => {
      for (const frame of page.frames()) {
        if (frame === page.mainFrame()) continue;
        const shown = await frameText(frame);
        if (shown.includes(text) && (!also || shown.includes(also)) && !(without && shown.includes(without))) return frame;
      }
      return null;
    });
  } catch (error) {
    const seen = [];
    for (const frame of page.frames()) {
      if (frame !== page.mainFrame()) seen.push(`${frame.url().slice(0, 80)}: ${JSON.stringify((await frameText(frame)).slice(0, 120))}`);
    }
    const session = await browser.newBrowserCDPSession();
    const { targetInfos } = await session.send("Target.getTargets");
    const targets = targetInfos.map((t) => `${t.type} ${t.url.slice(0, 70)} attached=${t.attached}`);
    throw new Error(`${error.message}; the frames: ${seen.join(" | ") || "none"}; the targets: ${targets.join(" | ")}`);
  }
}

// chatText is the conversation's text, without what views show.
async function chatText(page) {
  return page.evaluate(() => document.body.innerText);
}

function count(text, word) {
  return text.split(word).length - 1;
}

const clients = {
  goose: {
    async ready(page) {
      await until("Goose's chat input", async () => chatInput(page).isVisible());
    },
    // answered tells, before a message is sent, whether the model has since
    // answered it: with one Done more than the chat shows now, or one after
    // the message sent.
    async answered(page) {
      const shown = await chatText(page);
      const before = count(shown, "Done.");
      const tail = args.message.slice(-24);
      const after = (text) => {
        const at = text.lastIndexOf(tail);
        return at >= 0 && text.indexOf("Done.", at) > at;
      };
      const answeredBefore = after(shown);
      return async () => {
        const text = await chatText(page);
        return count(text, "Done.") > before || (!answeredBefore && after(text));
      };
    },
    async type(page, message) {
      const input = chatInput(page);
      await input.fill(message);
      await input.press("Enter");
    },
    async newChat(page) {
      await page.getByRole("button", { name: "New Chat" }).first().click();
    },
    async restartServer() {
      throw new Error("Goose offers no restart of one extension: start a new conversation");
    },
    // The sidebar lists the conversations, the newest on top.
    async reopen(page, title) {
      await page.getByText(title, { exact: true }).last().click();
    },
  },
  vscode: {
    async ready(page) {
      await until("VS Code's workbench", async () => page.locator(".monaco-workbench").isVisible());
      // Past the welcome, when it shows, without signing in.
      await until("the welcome to be gone", async () => {
        const overlay = page.locator(".onboarding-a-overlay.visible");
        if (!(await overlay.count())) return true;
        const choice = overlay.getByText(/Continue without Signing In|Skip|Continue|Next|Done|Get Started|Close/).last();
        if (await choice.count()) await choice.click();
        else await page.keyboard.press("Escape");
        return false;
      }, 1000);
      await runCommand(page, "Chat: Open Chat");
      await until("the chat's input", async () => page.locator(".interactive-input-editor").first().isVisible());
      // A model an extension offers is listed once the models have been
      // managed, without signing in: open that, and close it again.
      await runCommand(page, "Chat: Manage Language Models");
      const modal = page.locator(".monaco-modal-editor-block");
      await until("the language models", async () => modal.isVisible());
      await until("the language models to close", async () => {
        if (!(await modal.count())) return true;
        await page.keyboard.press("Escape");
        return false;
      }, 500);
      await pickModel(page);
      await startServer(page);
    },
    // answered tells, before a message is sent, whether the model has since
    // answered it. VS Code keeps only the turns in sight in the page, and
    // drops one scrolled out of sight with its Done, so a count of them can
    // stand still as an answer comes: at 1.151 a turn with a view is taller
    // than a 1440 by 900 window holds two of. It numbers each row of the
    // chat, a message and an answer each a row of its own: the answer is a
    // row numbered past the last one before the message, that holds Done.
    async answered(page) {
      const rows = () => page.evaluate(() => [...document.querySelectorAll(".interactive-list .monaco-list-row")]
        .map((row) => ({ index: Number(row.getAttribute("data-index")), text: row.innerText })));
      const last = Math.max(-1, ...(await rows()).map((row) => row.index));
      return async () => (await rows()).some((row) => row.index > last && row.text.includes("Done."));
    },
    // type replaces whatever the input holds with message, inserted whole, so
    // the editor closes no bracket or quote of its own.
    async type(page, message) {
      await page.keyboard.press("Escape");
      const editor = page.locator(".interactive-input-editor").first();
      await editor.click();
      await page.keyboard.press("Control+A");
      await page.keyboard.press("Delete");
      await page.keyboard.insertText(message);
      await page.keyboard.press("Enter");
    },
    async newChat(page) {
      await page.locator('a.action-label[aria-label^="New Chat"]').first().click();
    },
    // A running server is offered Stop Server alone. VS Code's agent host
    // starts a stopped one again by itself, within seconds; where it has not,
    // this starts it.
    async restartServer(page) {
      await (await serverAction(page, /Stop Server/)).click();
      await page.keyboard.press("Escape");
      await new Promise((resolve) => setTimeout(resolve, 2000));
      await startServer(page);
    },
    async reopen(page, title) {
      await runCommand(page, "Chat Agent Sessions: Show Agent Sessions Sidebar");
      const session = page.getByText(title, { exact: true }).first();
      await until(`the conversation ${title} among the sessions`, async () => session.isVisible());
      await session.click();
    },
  },
};

// chatInput is the input of the conversation Goose shows. Goose keeps the
// input of a conversation it left in the page, out of sight.
function chatInput(page) {
  return page.locator('[data-testid="chat-input"]:visible').last();
}

// serverAction opens the server's actions from the list of servers, and
// answers with the one named, once it shows.
async function serverAction(page, name) {
  await runCommand(page, "MCP: List Servers");
  const server = page.locator(".quick-input-widget .monaco-list-row", { hasText: args.server }).first();
  await until(`the ${args.server} server in the list`, async () => server.isVisible());
  await server.click();
  const action = page.locator(".quick-input-widget .monaco-list-row", { hasText: name }).first();
  await until(`the server's ${name} action`, async () => action.isVisible());
  return action;
}

// runCommand runs a VS Code command through the command palette.
// A command an extension contributes is listed only once the extension host
// has started, so the query is typed again until the command shows. While
// no command matches, the palette offers to ask the chat what was typed, in a
// row that holds the command's name too: that row is not the command.
async function runCommand(page, name) {
  const input = page.locator(".quick-input-widget input");
  const row = page.locator(".quick-input-widget .monaco-list-row", { hasText: name }).filter({ hasNotText: "Ask in Chat" }).first();
  await until(`the command ${name}`, async () => {
    if (await row.isVisible()) return true;
    if (!(await input.isVisible())) {
      await page.keyboard.press("Escape");
      await page.keyboard.press("Control+Shift+P");
      return false;
    }
    await input.fill(">");
    await input.fill(">" + name);
    return false;
  }, 1000);
  await row.click();
}

// pickModel makes the scripted model the chat's model. The picker's label
// names the model it holds: "Models, Scripted model".
async function pickModel(page) {
  await until("the scripted model, picked", async () => {
    if (await page.locator('[aria-label^="Models, Scripted model"]').count()) return true;
    await page.keyboard.press("Escape");
    const picker = page.locator('[aria-label^="Models, "]').first();
    if (await picker.isVisible()) {
      await picker.click();
      const row = page.locator(".quick-input-widget .monaco-list-row, .context-view .monaco-list-row, .context-view .action-item").filter({ hasText: /Scripted model/ }).first();
      if (await row.isVisible()) await row.click();
    }
    return false;
  }, 1000);
}

// startServer leaves the server running. Since 1.148 VS Code's agent host
// starts the servers of a chat itself, whatever chat.mcp.autostart says, and
// offers a running one Stop Server alone: that is a server started, as much
// as one this starts.
async function startServer(page) {
  await runCommand(page, "MCP: List Servers");
  const server = page.locator(".quick-input-widget .monaco-list-row", { hasText: args.server }).first();
  await until(`the ${args.server} server in the list`, async () => server.isVisible());
  await server.click();
  const action = (name) => page.locator(".quick-input-widget .monaco-list-row", { hasText: name }).first();
  const start = action(/Start Server|Restart Server/);
  const running = action(/Stop Server/);
  const found = await until("the server's Start or Stop action", async () => {
    if (await start.isVisible()) return "start";
    return (await running.isVisible()) && "running";
  });
  if (found === "start") await start.click();
  await page.keyboard.press("Escape");
}

const commands = {
  // ready waits until the person could type a message to the scripted model.
  async ready(page) {
    await clients[args.client].ready(page);
    return {};
  },

  // send types a message, and waits for the model's answer to the tool's
  // result, the scripted model's Done, as the client tells it apart from the
  // answers before it.
  async send(page) {
    const answered = await clients[args.client].answered(page);
    await clients[args.client].type(page, args.message);
    if (args.approve) {
      // Goose and VS Code ask with Allow Once, VS Code before 1.146 with
      // Allow in this Session. VS Code's is a link drawn as a button.
      const allow = page.locator("button, a.monaco-button").filter({ hasText: /Allow Once|Allow in this Session/i }).last();
      try {
        await until("the client's approval of the call", async () => allow.isVisible());
      } catch (error) {
        const seen = await page.evaluate(() => [...document.querySelectorAll("button, [role=button], a.monaco-button")]
          .filter((e) => e.getBoundingClientRect().height > 0)
          .map((e) => `${e.tagName}:${(e.getAttribute("aria-label") || e.innerText || "").trim().slice(0, 60)}`)
          .filter((label) => label.length > 4));
        throw new Error(`${error.message}; the buttons: ${seen.join(" | ")}`);
      }
      await allow.click();
    }
    await until("the model's Done after the tool answered", answered);
    return {};
  },

  // newchat leaves the conversation that is open and starts another.
  async newchat(page) {
    await clients[args.client].newChat(page);
    return {};
  },

  // restartserver stops the mm-mcp the open conversation uses, and starts it
  // again.
  async restartserver(page) {
    await clients[args.client].restartServer(page);
    return {};
  },

  // reopen shows the earlier conversation of that title again.
  async reopen(page) {
    await clients[args.client].reopen(page, args.title);
    return {};
  },

  // view waits for a view that shows text, also where that is given, and not
  // without where that is, and answers with all it shows.
  async view(page) {
    const frame = await viewFrame(page, args.text, args.without, args.also);
    return { text: await frameText(frame) };
  },

  // press presses a button in the view that shows text, and waits until the
  // view shows until.
  async press(page) {
    const frame = await viewFrame(page, args.text);
    await clickButton(frame, args.button);
    await until(`the view to show ${JSON.stringify(args.until)}`, async () => (await frameText(frame)).includes(args.until));
    return { text: await frameText(frame) };
  },

  // views answers with the text of every frame below the window.
  async views(page) {
    const texts = [];
    for (const frame of page.frames()) {
      if (frame !== page.mainFrame()) texts.push(await frameText(frame));
    }
    return { texts };
  },

  async screenshot(page) {
    await page.screenshot({ path: args.path, fullPage: true });
    return {};
  },
};

if (!commands[command] || !clients[args.client]) {
  console.error(`usage: driver.mjs ${Object.keys(commands).join("|")} '{"client":"goose|vscode","port":…}'`);
  process.exit(2);
}
browser = await chromium.connectOverCDP(`http://127.0.0.1:${args.port}`);
try {
  console.log(JSON.stringify(await commands[command](await mainPage(browser))));
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
} finally {
  // Disconnects only: the client was started by the test, which ends it.
  await browser.close();
}
