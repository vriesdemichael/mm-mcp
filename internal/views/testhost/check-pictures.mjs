// Never shipped with mm-mcp: pictures of the client check (ADR-040) in each
// state it can be in. Each state below is the check in a host that answers as
// the state says, in GitHub's light and dark colours; its frame is
// photographed once the check has finished and the presses named were made.
// It runs once the check's page and the host are in docs/site/assets/views.
//
// `task docs:check-pictures` takes every state, to look at: the pictures go
// under .tmp with a sheet of them all and a list of what each shows, and
// nothing of it is committed.
//
// `task docs:view-pictures` runs it with --docs, for the states the Views
// page shows: those go beside the README's pictures, with a stamp of the page
// they were made from, which lets a unit test say when they are out of date.
//
//   node check-pictures.mjs <checkout> [where the pictures go]
//   node check-pictures.mjs <checkout> --docs

import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { chromium } from "playwright-core";
import { THEMES } from "./themes.mjs";

const root = process.argv[2];
if (!root) {
  console.error("usage: node check-pictures.mjs <checkout> [where the pictures go]");
  process.exit(2);
}
const assets = join(root, "docs", "site", "assets", "views");
const docs = process.argv[3] === "--docs";
const out = docs ? join(assets, "pictures") : resolve(process.argv[3] || join(root, ".tmp", "check-pictures"));
// The states the Views page shows, and what their files are called there.
const DOCUMENTED = ["press-to-try", "buttons-missing"];
const fileOf = (state, theme) => (docs ? "check-" : "") + state.name + "-" + theme + ".png";
const WIDTH = 640;

const host = readFileSync(join(assets, "host.js"), "utf8");
const check = JSON.parse(readFileSync(join(assets, "check.json"), "utf8"));

// What a host answers.
const result = (stamp, carries) => ({
  content: [{ type: "text", text: "Shown to the person" }],
  structuredContent: { stamp, avatar_uri: "", carries_pictures: Boolean(carries) },
  _meta: { "mm-mcp/check": { stamp } },
});
const counted = { view_check: [{ content: [], structuredContent: { fixture_reads: 3, calls: 1 } }] };
const pageAlone = { [check.page_uri]: check.resources[check.page_uri] };
// A host that passes everything on, and one that only draws a view.
const everything = { result: result(check.stamp), resources: check.resources, tools: counted };
const little = { result: result(check.stamp), resources: pageAlone, tools: {}, without: ["serverTools", "openLinks"], modes: ["inline"] };

const tile = (name) => "[data-feature='" + name + "']";
const found = (name, what) => "d.querySelector(\"" + tile(name) + "\").dataset.found === '" + what + "'";
const press = (selector, until) => ({ press: selector, until });

// Every state: its file's name, what it shows, the host, and the presses.
const ALL_STATES = [
  { name: "press-to-try", shows: "A host that passes everything on, before any press: buttons and pictures work, links and full screen wait to be tried.", host: everything },
  { name: "nothing-missing", shows: "The same host once a press tried each: all four work.", host: Object.assign({ grantDisplayModes: true }, everything), steps: [
    press(tile("links"), found("links", "works")),
    press(tile("fullscreen"), found("fullscreen", "works")),
    press("[data-panel='fullscreen'] .check-try", "d.documentElement.dataset.display === 'inline'"),
    press(tile("fullscreen"), "!d.querySelector('.check-panel')"),
  ] },
  { name: "missing", shows: "A host that only draws a view: nothing else is here.", host: little },
  { name: "buttons-missing", shows: "Buttons, opened where a view's calls are not passed on: a draft with its buttons beside the same draft waiting in Mattermost.", host: little, steps: [press(tile("buttons"))] },
  { name: "pictures-missing", shows: "Pictures, opened where a view's reads are not passed on: a face beside initials.", host: little, steps: [press(tile("pictures"))] },
  { name: "pictures-partly", shows: "Pictures, opened where a thread brings its own along.", host: Object.assign({}, everything, { result: result(check.stamp, true), resources: pageAlone }), steps: [press(tile("pictures"))] },
  { name: "links-missing", shows: "Links, opened where the host opens none: a link beside the address to copy.", host: little, steps: [press(tile("links"))] },
  { name: "full-screen-missing", shows: "Full screen, opened where the host lists none: an image filling the screen beside one inside the view.", host: little, steps: [press(tile("fullscreen"))] },
  { name: "buttons-work", shows: "Buttons, opened where they work.", host: everything, steps: [press(tile("buttons"))] },
  { name: "pictures-work", shows: "Pictures, opened where they work.", host: everything, steps: [press(tile("pictures"))] },
  { name: "links-work", shows: "Links after a press the host took, with the button to try again.", host: everything, steps: [press(tile("links"), found("links", "works"))] },
  { name: "links-refused", shows: "Links after a press the host refused, though it said it opens them.", host: Object.assign({ refuseLinks: true }, everything), steps: [press(tile("links"), found("links", "missing"))] },
  { name: "full-screen-refused", shows: "Full screen after a press the host answered with another mode, though it listed it.", host: everything, steps: [press(tile("fullscreen"), found("fullscreen", "missing"))] },
  { name: "older-page", shows: "The warning where the app keeps an older page than the server's.", host: Object.assign({}, everything, { result: result("a-newer-build") }) },
  { name: "plain-text", shows: "The warning where no structured output reaches a view.", host: Object.assign({}, everything, { result: { content: [{ type: "text", text: "Shown to the person" }] } }) },
  { name: "checking", shows: "While it is still checking: a call the host has not answered yet.", host: Object.assign({}, everything, { tools: { view_check: [{ hold: true }] } }), early: 2500 },
  { name: "details", shows: "The technical details opened: every measurement, the presses and the report.", host: little, steps: [press(".check-more summary", "d.querySelector('.check-more').open")] },
  { name: "narrow", shows: "In a narrow frame, 320 pixels, with buttons opened.", host: little, width: 320, steps: [press(tile("buttons"))] },
  { name: "outside-a-host", shows: "Opened outside an app that shows views.", alone: true },
];

const STATES = docs ? ALL_STATES.filter((state) => DOCUMENTED.includes(state.name)) : ALL_STATES;
if (docs && STATES.length !== DOCUMENTED.length) throw new Error("a state the documentation shows is not among the states");

const shell = (colours) => "<!doctype html><html><head><meta charset='utf-8'></head><body style='margin:0;padding:20px;background:" + colours.page + "'></body></html>";

mkdirSync(out, { recursive: true });
const browser = await chromium.launch();
try {
  for (const [theme, colours] of Object.entries(THEMES)) {
    const context = await browser.newContext({ viewport: { width: WIDTH + 40, height: 900 }, deviceScaleFactor: 2 });
    const tab = await context.newPage();
    await tab.setContent(shell(colours));
    await tab.addScriptTag({ content: host });
    // Every state at once, each in a frame of its own.
    await tab.evaluate(({ states, page, theme, variables, width }) => {
      for (const state of states) {
        const box = document.createElement("div");
        box.id = state.name;
        box.style.cssText = "margin-bottom:24px;width:" + (state.width || width) + "px";
        document.body.append(box);
        if (state.alone) {
          const frame = document.createElement("iframe");
          frame.style.cssText = "display:block;width:100%;height:60px;border:0";
          frame.srcdoc = page;
          box.append(frame);
          continue;
        }
        window.mmHost.mount(page, Object.assign({ container: box, theme, themes: { [theme]: variables } }, state.host));
      }
    }, { states: STATES, page: check.page, theme, variables: colours.variables, width: WIDTH });
    const inFrame = (name, expression) => "(() => { const d = document.querySelector('#" + name + " iframe').contentDocument; return Boolean(d && (" + expression + ")); })()";
    // A state that is passing is photographed first, before it has passed.
    for (const state of [...STATES].sort((a, b) => Boolean(b.early) - Boolean(a.early))) {
      if (state.early) {
        await tab.waitForFunction(inFrame(state.name, "d.querySelector('.check-tile')"), null, { timeout: 30000 });
        await tab.waitForTimeout(state.early);
      } else if (state.alone) {
        await tab.waitForFunction(inFrame(state.name, "d.querySelector('.notice')"), null, { timeout: 60000 });
      } else {
        await tab.waitForFunction(inFrame(state.name, "d.querySelector(\".check-headline[data-finished='true']\")"), null, { timeout: 90000 });
        for (const step of state.steps || []) {
          await tab.evaluate(([name, selector]) => document.querySelector("#" + name + " iframe").contentDocument.querySelector(selector).click(), [state.name, step.press]);
          if (step.until) await tab.waitForFunction(inFrame(state.name, step.until), null, { timeout: 30000 });
          // The host sizes the frame to what the view reports next.
          await tab.waitForTimeout(600);
        }
      }
      await tab.locator("#" + state.name + " iframe").screenshot({ path: join(out, fileOf(state, theme)) });
    }
    await context.close();
    if (docs) continue;

    // The sheet: every state, named, to take in at a glance.
    const sheet = await browser.newPage({ viewport: { width: 1400, height: 900 } });
    // A page of its own beside the pictures, since a page with no address
    // loads no file.
    const sheetPage = join(out, "sheet-" + theme + ".html");
    writeFileSync(sheetPage, "<!doctype html><html><head><meta charset='utf-8'><style>body{margin:0;padding:16px;background:" + colours.page +
      ";color:" + colours.variables["--color-text-primary"] + ";font:13px system-ui,sans-serif;columns:3;column-gap:16px}" +
      "figure{margin:0 0 16px;break-inside:avoid}figcaption{font-weight:600;margin-bottom:4px}img{max-width:100%;border:1px solid " +
      colours.variables["--color-border-tertiary"] + ";border-radius:8px}</style></head><body>" +
      STATES.map((state) => "<figure><figcaption>" + state.name + "</figcaption><img alt='' style='width:" + Math.round(100 * (state.width || WIDTH) / WIDTH) + "%' src='" + state.name + "-" + theme + ".png'></figure>").join("") +
      "</body></html>\n");
    await sheet.goto(pathToFileURL(sheetPage).href);
    await sheet.waitForFunction(() => [...document.images].every((img) => img.complete));
    await sheet.screenshot({ path: join(out, "sheet-" + theme + ".png"), fullPage: true });
    await sheet.close();
  }
} finally {
  await browser.close();
}

if (docs) {
  // The stamp: what the pictures were made from.
  const sha256 = (data) => createHash("sha256").update(data).digest("hex");
  const stamp = ["check " + sha256(check.page)].concat(STATES.flatMap((state) => Object.keys(THEMES).map((theme) => "picture " + fileOf(state, theme))));
  writeFileSync(join(out, "check-stamp.txt"), stamp.join("\n") + "\n");
} else {
  // What each picture shows, for whoever writes its caption.
  writeFileSync(join(out, "states.json"), JSON.stringify(STATES.map((state) => ({ name: state.name, shows: state.shows })), null, 2) + "\n");
}
console.log(STATES.length + " states of the check, in light and dark, in " + out);
