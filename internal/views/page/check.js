// The client check (ADR-039): what this client lets a view do, measured from
// inside a view, since the server sees none of what passes between a page and
// its host. check_views shows it when the person asks.
//
// What it does on its own only reads, its own fixtures and the person's own
// picture, and changes nothing. What opens something waits for a press. The
// report it makes goes out by every route it tests, and holds no credential,
// post or person, and not the server's address, because it gets pasted into
// issues.

const CONNECT_TIMEOUT_MS = 10000;
const RESULT_TIMEOUT_MS = 15000;
const CHECK_TIMEOUT_MS = 10000;
const SETTLE_MS = 1500;
const DETAIL_MOST = 300;
// The server keeps a report of at most 16 KiB, so the report holds the latest
// of what the host changed, and counts the rest.
const CHANGES_MOST = 20;
// A made-up address for the pictures of a view, which hold nothing of the
// person's.
const SAMPLE_ADDRESS = "https://chat.example.com/runbook";

// CHECK_META is where a result carries what the check looks for in _meta, as
// the server names it.
const CHECK_META = "mm-mcp/check";
const REPORT_TOOL = "view_check";

// UNLISTED is an address the page declares nowhere, and which never resolves:
// nothing leaves the machine even in a host that enforces no policy.
const UNLISTED = "https://mm-mcp-check.invalid";
const PING_PATH = "/api/v4/system/ping";
const PICTURE_PATH = "/static/images/favicon/favicon-default-32x32.png";

const bridge = createBridge({ name: "mm-mcp check", version: "1" });

const state = {
  capabilities: {},
  // Whether the host said at all what it can do.
  declared: false,
  context: {},
  hostInfo: null,
  protocol: "",
  // What came with the call this check belongs to, and how much of it.
  data: null,
  arrived: null,
  rows: new Map(),
  changes: [],
  earlierChanges: 0,
  violations: [],
  standalone: false,
  measuring: false,
  finished: false,
  avatar: "",
  copied: "",
  // Whether the person has opened what is there for a bug report.
  open: false,
  // Which thing the person has opened to read more of, if any.
  picked: "",
};

const AUTOMATIC = [
  { id: "host", label: () => t("check.row_host") },
  { id: "frame", label: () => t("check.row_frame") },
  { id: "page_age", label: () => t("check.row_page_age") },
  { id: "result", label: () => t("check.row_result") },
  { id: "read_page", label: () => t("check.row_read_page") },
  { id: "read_image", label: () => t("check.row_read_image") },
  { id: "read_text", label: () => t("check.row_read_text") },
  { id: "read_pdf", label: () => t("check.row_read_pdf") },
  { id: "read_template", label: () => t("check.row_read_template") },
  { id: "tool_call", label: () => t("check.row_tool_call") },
  { id: "data_image", label: () => t("check.row_data_image") },
  { id: "fetch_server", label: () => t("check.row_fetch_server") },
  { id: "image_server", label: () => t("check.row_image_server") },
  { id: "fetch_unlisted", label: () => t("check.row_fetch_unlisted") },
  { id: "image_unlisted", label: () => t("check.row_image_unlisted") },
  { id: "policy", label: () => t("check.row_policy") },
  { id: "model_context", label: () => t("check.row_model_context") },
  { id: "size", label: () => t("check.row_size") },
];

// Declared and never tried: mm-mcp never sends a message in the person's name,
// and a log message has no answer to measure.
const DECLARED_ONLY = [
  { id: "message", capability: "message", label: () => t("check.row_message") },
  { id: "logging", capability: "logging", label: () => t("check.row_logging") },
];

function otherScheme() {
  return SERVER.startsWith("https:") ? SERVER.replace(/^https:/, "http:") : SERVER.replace(/^http:/, "https:");
}

const PRESSES = [
  { id: "open_link", label: () => t("check.row_open_link"), press: () => pressLink("open_link", SERVER) },
  { id: "open_link_other", label: () => t("check.row_open_link_other"), press: () => pressLink("open_link_other", otherScheme()) },
  { id: "plain_link", label: () => t("check.row_plain_link"), anchor: true },
  { id: "window_open", label: () => t("check.row_window_open"), press: pressWindowOpen },
  { id: "clipboard", label: () => t("check.row_clipboard"), press: pressClipboard },
  { id: "display_fullscreen", label: () => t("check.row_display_fullscreen"), press: () => pressDisplay("display_fullscreen", "fullscreen") },
  { id: "display_inline", label: () => t("check.row_display_inline"), press: () => pressDisplay("display_inline", "inline"), only: () => state.context.displayMode === "fullscreen" },
];

// Status words, by what a row found.
function statusWord(status) {
  switch (status) {
    case "works": return t("check.status_works");
    case "fails": return t("check.status_fails");
    case "partly": return t("check.status_partly");
    case "reached": return t("check.status_reached");
    case "blocked": return t("check.status_blocked");
    case "no_answer": return t("check.status_no_answer");
    case "declared": return t("check.status_declared");
    case "not_declared": return t("check.status_not_declared");
    case "skipped": return t("check.status_skipped");
    case "asking": return t("check.status_asking");
    case "not_tried": return t("check.status_not_tried");
    default: return t("check.status_running");
  }
}

// scrub takes the server's address and the person's picture out of what is
// reported: a host's error may repeat what it was asked for.
function scrub(text) {
  const replace = (value, name) => { if (value) text = text.split(value).join(name); };
  replace(state.avatar, "<picture>");
  replace(SERVER, "<server>");
  replace(otherScheme(), "<server>");
  replace(RESOURCE_BASE, "<server>");
  try {
    const address = new URL(SERVER);
    replace(address.host, "<server>");
    // The name without its port too, where it stands as a name of its own and
    // not inside another word.
    const name = address.hostname.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    if (name) text = text.replace(new RegExp("(?<![\\w-])" + name + "(?![\\w-])", "g"), "<server>");
  } catch {
    // An address that does not parse is reported as it stands, scrubbed above.
  }
  return text;
}

function messageOf(error) {
  if (error && error.unanswered) return t("check.no_answer");
  return error && error.message ? String(error.message) : t("check.refused");
}

function setRow(id, status, detail) {
  state.rows.set(id, { status, detail: scrub(String(detail || "")).slice(0, DETAIL_MOST) });
  render();
}

function statusOf(id) {
  const row = state.rows.get(id);
  return row ? row.status : "";
}

function wait(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

document.addEventListener("securitypolicyviolation", (event) => {
  state.violations.push({ directive: event.effectiveDirective || event.violatedDirective, blocked: event.blockedURI });
});

let resultCame;
const resultArrives = new Promise((resolve) => { resultCame = resolve; });

bridge.on("ui/notifications/tool-result", (result) => {
  const given = result && typeof result === "object" ? result : {};
  const meta = given._meta && typeof given._meta === "object" ? given._meta[CHECK_META] : null;
  state.arrived = {
    content: Array.isArray(given.content) && given.content.length > 0,
    structuredContent: Boolean(given.structuredContent && typeof given.structuredContent === "object"),
    meta: Boolean(meta && meta.stamp),
  };
  state.data = state.arrived.structuredContent ? given.structuredContent : null;
  state.metaStamp = meta && typeof meta.stamp === "string" ? meta.stamp : "";
  state.avatar = state.data && typeof state.data.avatar_uri === "string" ? state.data.avatar_uri : "";
  resultCame();
});

bridge.on("ui/notifications/host-context-changed", (context) => {
  applyHostContext(context);
  if (context && (context.displayMode || context.containerDimensions)) {
    state.changes.push({ display_mode: context.displayMode || state.context.displayMode || "", container_dimensions: context.containerDimensions || null });
    if (state.changes.length > CHANGES_MOST) {
      state.changes.shift();
      state.earlierChanges += 1;
    }
    render();
    share();
  }
});

function applyHostContext(context) {
  if (!context || typeof context !== "object") return;
  state.context = Object.assign({}, state.context, context);
  const root = document.documentElement;
  if (context.theme === "light" || context.theme === "dark") root.dataset.theme = context.theme;
  const styles = context.styles || {};
  for (const [name, value] of Object.entries(styles.variables || {})) {
    if (name.startsWith("--") && typeof value === "string") root.style.setProperty(name, value);
  }
  if (styles.css && typeof styles.css.fonts === "string") {
    document.getElementById("host-fonts").textContent = styles.css.fonts;
  }
  if (typeof context.locale === "string") setLanguage(context.locale);
  if (typeof context.displayMode === "string") root.dataset.display = context.displayMode;
  render();
}

// What the checks that run on their own find.

function checkHost() {
  const info = state.hostInfo;
  const name = info ? [info.name, info.version].filter(Boolean).join(" ") : t("check.unnamed");
  setRow("host", "works", t("check.host_detail", { name, protocol: state.protocol || "?", modes: (state.context.availableDisplayModes || []).join(", ") || "?" }));
  for (const row of DECLARED_ONLY) {
    setRow(row.id, state.capabilities[row.capability] ? "declared" : "not_declared", "");
  }
}

function checkFrame() {
  const ancestors = location.ancestorOrigins ? [...location.ancestorOrigins].join(", ") : "";
  setRow("frame", "works", t("check.frame_detail", { origin: location.origin, ancestors: ancestors || "?" }));
}

async function checkResult() {
  await Promise.race([resultArrives, wait(RESULT_TIMEOUT_MS)]);
  const arrived = state.arrived;
  if (!arrived) {
    setRow("result", "fails", t("check.result_none"));
    setRow("page_age", "skipped", "");
    return;
  }
  const parts = [];
  if (arrived.content) parts.push("content");
  if (arrived.structuredContent) parts.push("structuredContent");
  if (arrived.meta) parts.push("_meta");
  const missing = ["content", "structuredContent", "_meta"].filter((part) => !parts.includes(part));
  setRow("result", missing.length === 0 ? "works" : "partly", missing.length === 0
    ? t("check.result_all")
    : t("check.result_missing", { missing: missing.join(", ") }));
  const given = state.data && typeof state.data.stamp === "string" ? state.data.stamp : state.metaStamp;
  if (!given) setRow("page_age", "skipped", "");
  else if (given === STAMP) setRow("page_age", "works", t("check.page_current"));
  else setRow("page_age", "fails", t("check.page_older"));
}

function decodedSize(content) {
  try {
    return atob(content.blob).length;
  } catch {
    return -1;
  }
}

// checkRead reads a resource through the host, and holds what comes to what
// matches says it should be. A read of bytes that comes without its blob is
// said so: Goose hands a view every resource as text, and drops the blob.
async function checkRead(id, uri, matches, bytes) {
  if (!uri) {
    setRow(id, "skipped", t("check.read_no_address"));
    return;
  }
  try {
    const answer = await bridge.readResource(uri, CHECK_TIMEOUT_MS);
    const content = answer && Array.isArray(answer.contents) ? answer.contents[0] : null;
    if (!content) {
      setRow(id, "fails", t("check.read_empty"));
    } else if (matches(content)) {
      setRow(id, "works", content.mimeType || "");
    } else if (bytes && typeof content.blob !== "string") {
      setRow(id, "fails", t("check.read_no_data", { type: content.mimeType || "?" }));
    } else {
      setRow(id, "fails", t("check.read_wrong", { type: content.mimeType || "?" }));
    }
  } catch (error) {
    setRow(id, "fails", messageOf(error));
  }
}

function fixtureMatches(fixture) {
  return (content) => {
    if (content.mimeType !== fixture.type) return false;
    return fixture.text ? content.text === fixture.text : decodedSize(content) === fixture.size;
  };
}

async function checkReads() {
  await checkRead("read_page", PAGE_URI, (content) => typeof content.text === "string" && content.text.startsWith("<!doctype html>"));
  await checkRead("read_image", FIXTURES.image.uri, fixtureMatches(FIXTURES.image), true);
  await checkRead("read_text", FIXTURES.text.uri, fixtureMatches(FIXTURES.text), false);
  await checkRead("read_pdf", FIXTURES.pdf.uri, fixtureMatches(FIXTURES.pdf), true);
  await checkRead("read_template", state.avatar, (content) => String(content.mimeType).startsWith("image/") && decodedSize(content) > 0, true);
}

async function checkToolCall() {
  try {
    const answer = await bridge.callTool(REPORT_TOOL, {}, CHECK_TIMEOUT_MS);
    if (!answer || answer.isError) {
      setRow("tool_call", "fails", textOf(answer) || t("check.tool_refused"));
      return;
    }
    const counted = answer.structuredContent || {};
    setRow("tool_call", "works", t("check.tool_reached", { reads: String(counted.fixture_reads ?? "?"), calls: String(counted.calls ?? "?") }));
  } catch (error) {
    setRow("tool_call", "fails", messageOf(error));
  }
}

function textOf(result) {
  const parts = result && Array.isArray(result.content) ? result.content : [];
  return parts.filter((part) => part && part.type === "text").map((part) => part.text).join("\n");
}

function loadImage(url) {
  return new Promise((resolve) => {
    const image = new Image();
    const timer = setTimeout(() => resolve(false), CHECK_TIMEOUT_MS);
    image.onload = () => { clearTimeout(timer); resolve(true); };
    image.onerror = () => { clearTimeout(timer); resolve(false); };
    image.src = url;
  });
}

async function checkDataImage() {
  setRow("data_image", (await loadImage(DOT)) ? "works" : "fails", "");
}

// reachOutcome says what stopped an attempt on an address, once any policy
// violation has had time to arrive.
async function reachOutcome(id, url) {
  await wait(50);
  const origin = new URL(url).origin;
  // By the address asked for, since a fetch and a picture from one server are
  // stopped by different directives. A browser may give the origin alone.
  const violation = state.violations.findLast((each) => each.blocked === url || each.blocked === origin);
  if (violation) setRow(id, "blocked", t("check.blocked_by", { directive: violation.directive }));
  else if (mixedContent(url)) setRow(id, "blocked", t("check.blocked_mixed"));
  else setRow(id, "no_answer", t("check.unreachable"));
}

// mixedContent is whether the browser stops what this page asks of url before
// any policy of the app's applies. An http address is mixed content to a page
// served over https, or to a page in a frame of one: the browser blocks a
// fetch of it, and asks for a picture at the https address in its place,
// which the app's policy may then stop. Chromium holds a request to the
// frame's own scheme and to the outermost page's. An address on the machine
// itself is exempt, since browsers count it as secure. A client such as Codex
// shows its views in an https page, so a Mattermost served over http gets
// nothing through there.
function mixedContent(url) {
  let address;
  try {
    address = new URL(url);
  } catch {
    return false;
  }
  if (address.protocol !== "http:" || onThisMachine(address.hostname)) return false;
  const ancestors = location.ancestorOrigins ? [...location.ancestorOrigins] : [];
  const outermost = String(ancestors[ancestors.length - 1] || "");
  return location.protocol === "https:" || outermost.startsWith("https:");
}

function onThisMachine(hostname) {
  return hostname === "localhost" || hostname.endsWith(".localhost") || /^127\./.test(hostname) || hostname === "[::1]";
}

async function checkFetch(id, url) {
  try {
    // no-cors: this asks whether the frame may reach the address, whatever the
    // address says of cross-origin reads, and sends no cookie.
    await fetch(url, { mode: "no-cors", credentials: "omit", cache: "no-store", signal: AbortSignal.timeout(CHECK_TIMEOUT_MS) });
    setRow(id, "reached", "");
  } catch {
    await reachOutcome(id, url);
  }
}

async function checkImage(id, url) {
  if (await loadImage(url)) setRow(id, "reached", "");
  else await reachOutcome(id, url);
}

async function checkNetwork() {
  await checkFetch("fetch_server", SERVER + PING_PATH);
  await checkImage("image_server", SERVER + PICTURE_PATH);
  await checkFetch("fetch_unlisted", UNLISTED + "/ping");
  await checkImage("image_unlisted", UNLISTED + "/picture.png");
}

// checkPolicy holds what the host says it approved to what got through.
function checkPolicy() {
  const sandbox = state.capabilities.sandbox;
  const csp = sandbox && typeof sandbox === "object" ? sandbox.csp : null;
  if (!csp || typeof csp !== "object") {
    setRow("policy", "not_declared", "");
    return;
  }
  // The browser stops the server's address before the policy is asked, so
  // nothing shows what the policy would let through.
  if (mixedContent(SERVER)) {
    setRow("policy", "skipped", t("check.policy_mixed"));
    return;
  }
  let origin = "";
  try {
    origin = new URL(SERVER).origin;
  } catch {
    origin = SERVER;
  }
  const lists = (domains) => Array.isArray(domains) && domains.some((domain) => String(domain).startsWith(origin));
  const stopped = (id) => statusOf(id) === "blocked";
  const betrayed = (lists(csp.connectDomains) && stopped("fetch_server")) || (lists(csp.resourceDomains) && stopped("image_server"));
  if (betrayed) setRow("policy", "partly", t("check.policy_betrayed"));
  else setRow("policy", "works", t("check.policy_holds"));
}

// checkSize has the view grow and shrink, as a long post or an opened image
// does, and sees whether the frame follows and whether a scrollbar stays. A host
// may hold a view to a height of its own, past which the view scrolls inside.
async function checkSize() {
  const root = document.documentElement;
  reportHeight();
  await wait(SETTLE_MS);
  // A host may run a view again out of sight, as when a conversation is
  // redrawn, and a frame out of sight says nothing of how one in sight behaves.
  if (document.visibilityState === "hidden") {
    setRow("size", "skipped", t("check.size_hidden"));
    return;
  }
  const before = window.innerHeight;
  if (before + 1 < document.getElementById("app").getBoundingClientRect().height) {
    root.dataset.held = "true";
    setRow("size", "partly", t("check.size_capped", { height: String(before) }));
    return;
  }
  root.dataset.measuring = "true";
  state.measuring = true;
  render();
  reportHeight();
  await wait(SETTLE_MS);
  const grown = window.innerHeight;
  // A view shorter than what its host holds it to meets that height only once
  // it has grown.
  const held = grown > before && grown + 1 < document.getElementById("app").getBoundingClientRect().height;
  state.measuring = false;
  render();
  reportHeight();
  await wait(SETTLE_MS);
  const after = window.innerHeight;
  const scrollbar = window.innerWidth - root.clientWidth;
  delete root.dataset.measuring;
  if (held) {
    // What a press opens may then lie under the fold, so the scrollbar shows.
    root.dataset.held = "true";
    setRow("size", "partly", t("check.size_capped", { height: String(grown) }));
    return;
  }
  const followed = grown > before;
  const detail = t("check.size_detail", { before: String(before), grown: String(grown), after: String(after), scrollbar: String(scrollbar) });
  if (!followed) setRow("size", "fails", detail);
  else if (scrollbar > 0) setRow("size", "partly", detail);
  else setRow("size", "works", detail);
  render();
}

// What the presses find.

async function pressLink(id, url) {
  setRow(id, "");
  try {
    const answer = await bridge.openLink(url);
    const scheme = url.split(":")[0];
    if (answer && answer.isError) setRow(id, "fails", t("check.link_refused", { scheme }));
    else setRow(id, "works", t("check.link_answered", { scheme }));
  } catch (error) {
    setRow(id, "fails", messageOf(error));
  }
  share();
}

// Whether a plain link or a window opened, only the person can say.
function askWhether(id, detail) {
  setRow(id, "asking", detail);
}

// A window opened with noopener answers nothing either way, so what it gives
// back says nothing.
function pressWindowOpen() {
  try {
    window.open(SERVER, "_blank", "noopener");
  } catch (error) {
    setRow("window_open", "fails", messageOf(error));
    share();
    return;
  }
  askWhether("window_open", "");
}

async function pressClipboard() {
  setRow("clipboard", "");
  try {
    await navigator.clipboard.writeText("mm-mcp client check");
    setRow("clipboard", "works", "");
  } catch (error) {
    setRow("clipboard", "fails", messageOf(error));
  }
  share();
}

async function pressDisplay(id, mode) {
  const from = state.context.displayMode || "?";
  setRow(id, "");
  try {
    const answer = await bridge.requestDisplayMode(mode, CHECK_TIMEOUT_MS);
    const given = answer && typeof answer.mode === "string" ? answer.mode : "?";
    await wait(SETTLE_MS);
    const now = state.context.displayMode || "?";
    const detail = t("check.display_detail", { from, mode, given, now });
    setRow(id, given === mode && now === mode ? "works" : "fails", detail);
  } catch (error) {
    setRow(id, "fails", messageOf(error));
  }
  share();
}

// What the report says, and where it goes.

// effects is what the findings mean for the views, in the report: the
// warnings, then what each tile found missing, as the person saw it.
function effects() {
  const out = warnings();
  const found = tilesFound();
  if (found.buttons === "missing") out.push(t("check.effect_tools"));
  if (found.pictures === "missing") out.push(t("check.effect_pictures"));
  if (found.pictures === "partly") out.push(t("check.effect_pictures_carried"));
  if (found.links === "missing") out.push(t("check.effect_links"));
  if (statusOf("model_context") === "fails") out.push(t("check.effect_model"));
  if (found.fullscreen === "missing") out.push(t("check.effect_fullscreen"));
  if (unsaid().length > 0) out.push(t("check.effect_unsaid"));
  return out;
}

// unsaid is what the host passed on without saying it does. A view goes by
// what a host says, so it does not use it (ADR-038).
function unsaid() {
  const out = [];
  if (!says("serverTools") && statusOf("tool_call") === "works") out.push("serverTools");
  if (!says("serverResources") && statusOf("read_image") === "works") out.push("serverResources");
  return out;
}

function reportText() {
  const checks = {};
  for (const [id, row] of state.rows) checks[id] = row.detail ? { status: row.status, detail: row.detail } : { status: row.status };
  const report = {
    check: "mm-mcp client check",
    mm_mcp: RELEASE,
    server_scheme: SERVER.startsWith("https:") ? "https" : "http",
    host_capabilities: state.capabilities,
    host_context_keys: Object.keys(state.context),
    available_display_modes: state.context.availableDisplayModes || null,
    container_dimensions: state.context.containerDimensions || null,
    platform: state.context.platform || null,
    views: tilesFound(),
    checks,
    display_changes: state.changes,
    earlier_display_changes: state.earlierChanges,
    // Everything the frame's policy stopped, the check's own tries among them:
    // anything else here is the page itself stopped from drawing.
    policy_violations: state.violations,
    effects: effects(),
    not_measured: [t("check.unmeasured_result"), t("check.unmeasured_word"), t("check.unmeasured_kept")],
  };
  return scrub(JSON.stringify(report, null, 1));
}

let sharing = false;
let shareAgain = false;

// share sends the report out by every route there is, again after each press.
// Each route's failure is its own: none of them stands in the way of another.
async function share() {
  if (sharing) {
    shareAgain = true;
    return;
  }
  sharing = true;
  const report = reportText();
  try {
    const answer = await bridge.updateModelContext(t("check.model_context", { report }));
    if (answer && answer.isError) throw new Error(t("check.tool_refused"));
    // The report that says this has yet to go.
    if (statusOf("model_context") !== "works") {
      setRow("model_context", "works", t("check.context_answered"));
      shareAgain = true;
    }
  } catch (error) {
    if (statusOf("model_context") !== "fails") setRow("model_context", "fails", messageOf(error));
  }
  if (statusOf("tool_call") === "works") {
    try {
      await bridge.callTool(REPORT_TOOL, { report: reportText() }, CHECK_TIMEOUT_MS);
    } catch {
      // The report is on the page, for the person to paste.
    }
  }
  sharing = false;
  if (shareAgain) {
    shareAgain = false;
    share();
  }
}

// selectReport copies the report where the host lets it, and leaves it selected
// to copy by hand where it does not.
async function selectReport(area) {
  state.open = true;
  try {
    await navigator.clipboard.writeText(area.value);
    state.copied = t("check.copied");
  } catch {
    state.copied = t("check.selected");
  }
  render();
  const again = document.querySelector(".check-report");
  again.focus();
  again.select();
}

// What a person notices in a view, each as a view finds it here: "trying"
// until it is known, then "works", "partly" or "missing". A view takes a host
// at its word where it says no (ADR-038), so what a host does not say it does
// is "missing" whatever a try of it found. What a host only says it does is
// "offered" until a press has tried it, since what a client declares does not
// say whether it works (ADR-039).

// says is whether the host said it does a thing.
function says(capability) {
  return Boolean(state.capabilities[capability]);
}

// tried is what a thing the check tries on its own is found to be.
function tried(said, id) {
  if (!state.rows.has("host")) return "trying";
  if (!said) return "missing";
  const status = statusOf(id);
  if (status === "") return "trying";
  return status === "fails" ? "missing" : "works";
}

function buttonsFound() {
  return tried(says("serverTools"), "tool_call");
}

function picturesFound() {
  const found = tried(says("serverResources"), "read_image");
  return found === "missing" && carried() ? "partly" : found;
}

// pressed is what a thing that waits for a press is found to be: missing where
// the host does not offer it or the press failed, and working once one worked.
function pressed(offered, id) {
  if (!state.rows.has("host")) return "trying";
  if (!offered) return "missing";
  // A press the host has yet to answer.
  if (state.rows.has(id) && statusOf(id) === "") return "trying";
  if (statusOf(id) === "fails") return "missing";
  return statusOf(id) === "works" ? "works" : "offered";
}

// A view tries a link where the host said nothing at all of what it does.
function linksOffered() {
  return !state.declared || says("openLinks");
}

function linksFound() {
  return pressed(linksOffered(), "open_link");
}

// A view asks for the full screen only where the host lists it.
function fullscreenOffered() {
  const modes = state.context.availableDisplayModes;
  return Array.isArray(modes) && modes.includes("fullscreen");
}

function fullscreenFound() {
  // The height is measured in the mode the view opened in, so the press waits
  // for it.
  if (fullscreenOffered() && !state.rows.has("size")) return "trying";
  return pressed(fullscreenOffered(), "display_fullscreen");
}

function carried() {
  return Boolean(state.data && state.data.carries_pictures);
}

// The tiles are what a person sees a view do or not do. Whether a view's word
// to the model arrives is not among them: a host takes it and may drop it, so
// no view can tell (ADR-040).
const FEATURES = [
  {
    id: "buttons",
    name: () => t("check.buttons"),
    found: buttonsFound,
    said: (found) => found === "missing" ? t("check.buttons_missing") : t("check.buttons_works"),
    sample: draftSample,
  },
  {
    id: "pictures",
    name: () => t("check.pictures"),
    found: picturesFound,
    said: (found) => {
      if (found === "works") return t("check.pictures_works");
      return found === "partly" ? t("check.pictures_carried") : t("check.pictures_missing");
    },
    sample: postSample,
  },
  {
    id: "links",
    name: () => t("check.links"),
    found: linksFound,
    offered: linksOffered,
    row: "open_link",
    said: (found) => {
      if (found === "missing") return linksOffered() ? t("check.links_refused") : t("check.links_missing");
      return found === "works" ? t("check.links_works") : t("check.links_offered");
    },
    sample: linkSample,
    attempt: () => pressLink("open_link", SERVER),
    again: () => tryButton(t("check.try_link"), () => pressLink("open_link", SERVER)),
  },
  {
    id: "fullscreen",
    name: () => t("check.fullscreen"),
    found: fullscreenFound,
    offered: fullscreenOffered,
    row: "display_fullscreen",
    said: (found) => {
      if (found === "missing") return fullscreenOffered() ? t("check.fullscreen_refused") : t("check.fullscreen_missing");
      return found === "works" ? t("check.fullscreen_works") : t("check.fullscreen_offered");
    },
    sample: screenSample,
    attempt: () => pressDisplay("display_fullscreen", "fullscreen"),
    again: () => state.context.displayMode === "fullscreen"
      ? tryButton(t("check.try_inline"), () => pressDisplay("display_inline", "inline"))
      : tryButton(t("check.try_fullscreen"), () => pressDisplay("display_fullscreen", "fullscreen")),
  },
];

// lacking is whether a thing found so is one the person goes without here.
function lacking(found) {
  return found === "missing" || found === "partly";
}

function tryButton(label, press) {
  return el("button", { type: "button", class: "action check-try", onclick: press }, label);
}

// The samples: what a view draws where a thing works, and what it draws
// instead where it does not. They are pictures of a view, so nothing in one
// can be pressed, and what they show is mm-mcp's own made-up example.

function pretend(label, primary) {
  return el("span", { class: primary ? "action primary" : "action" }, label);
}

function draftSample(works) {
  return [
    el("span", { class: "muted posted-label" }, t("proposal.label")),
    el("div", { class: "proposal-card" }, t("check.sample_draft")),
    works
      ? el("div", { class: "proposal-actions" }, pretend(t("proposal.post"), true), pretend(t("proposal.edit")), pretend(t("proposal.discard")))
      : [
        el("p", { class: "muted proposal-status" }, t("proposal.send_there")),
        el("span", { class: "link muted" }, t("proposal.open")),
      ],
  ];
}

// portrait is a drawn face, standing in for a person's picture.
function portrait() {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 0 32 32");
  svg.setAttribute("class", "check-portrait");
  const shape = (tag, attributes) => {
    const part = document.createElementNS(SVG_NS, tag);
    for (const [name, value] of Object.entries(attributes)) part.setAttribute(name, value);
    svg.append(part);
  };
  shape("rect", { width: "32", height: "32", fill: "#9fc3e6" });
  shape("circle", { cx: "16", cy: "13", r: "6", fill: "#f3d2b3" });
  shape("path", { d: "M4 32c1-8 6-11 12-11s11 3 12 11z", fill: "#2f6f5e" });
  shape("path", { d: "M10 12c0-5 3-7 6-7s6 2 6 7c-2-3-4-4-6-4s-4 1-6 4z", fill: "#4a3628" });
  return svg;
}

function postSample(works) {
  const name = t("check.sample_name");
  const initials = name.split(/\s+/).map((part) => part.slice(0, 1)).join("").slice(0, 2);
  return el("div", { class: "post" },
    el("div", { class: "post-side" },
      el("span", { class: "avatar", dataset: { hue: "4" } }, works ? portrait() : el("span", { class: "initials" }, initials))),
    el("div", { class: "post-body" }, el("strong", {}, name), el("div", {}, t("check.sample_post"))));
}

function linkSample(works) {
  return [
    el("div", {}, t("check.sample_link_before"), " ", el("span", { class: "link check-sample-link" }, t("check.sample_link")), works ? [" ", icon("open")] : null),
    works ? null : el("p", { class: "notice" }, t("link.copy", { url: SAMPLE_ADDRESS })),
  ];
}

function screenSample(works) {
  const shot = el("span", { class: "check-shot" }, icon("image"));
  return el("div", { class: "check-screen" }, works ? shot : el("span", { class: "check-pane" }, shot));
}

function example(caption, sample, here) {
  return el("figure", { class: "check-example", dataset: { here: here ? "true" : "false" } },
    el("figcaption", {}, caption),
    el("div", { class: "check-sample", inert: true }, sample));
}

function foundWord(found) {
  switch (found) {
    case "works": return t("check.status_works");
    case "missing": return t("check.status_missing");
    case "partly": return t("check.status_partly");
    case "offered": return t("check.status_offered");
    default: return t("check.status_running");
  }
}

function markOf(found) {
  if (found === "works") return icon("check");
  if (lacking(found)) return icon("alert-circle");
  return found === "offered" ? icon("open") : icon("dots");
}

// tileOf is a thing a person notices, small: what it is and whether it works
// here. A press opens what there is to say of it under the tiles, and another
// closes it, so the view stays small until asked. A press on a thing not tried
// yet tries it, so its tile says what was found and not what the host said.
// While a thing is being tried its tile takes no press, and keeps the focus a
// press on it left there.
function tileOf(feature) {
  const found = feature.found();
  const mark = markOf(found);
  const picked = state.picked === feature.id;
  return el("button", {
    type: "button",
    class: "check-tile",
    dataset: { feature: feature.id, found },
    "aria-expanded": picked ? "true" : "false",
    "aria-controls": "check-panel",
    "aria-disabled": found === "trying" ? "true" : null,
    onclick: () => {
      if (found === "trying") return;
      if (found === "offered" && feature.attempt) {
        state.picked = feature.id;
        render();
        feature.attempt();
        return;
      }
      state.picked = picked ? "" : feature.id;
      render();
    },
  },
  el("span", { class: "check-mark" }, mark),
  el("span", { class: "check-tile-name" }, feature.name()),
  el("span", { class: "check-found" }, foundWord(found)));
}

// panelOf is what there is to say of the thing the person opened: what it
// means, a picture of a view with it beside one without where it is missing,
// and a press to try it again once a press has tried it, whatever it found.
function panelOf(feature) {
  const found = feature.found();
  // Only a press the host has yet to answer has something to say while trying.
  if (found === "trying" && !state.rows.has(feature.row)) return null;
  const again = feature.again && (found === "works" || (found === "missing" && feature.offered()));
  return el("section", { class: "check-panel", id: "check-panel", "aria-label": feature.name(), dataset: { panel: feature.id, found } },
    el("p", { class: "check-said" }, feature.said(found)),
    lacking(found) && feature.sample ? el("div", { class: "check-compare", "aria-hidden": "true" },
      example(t("check.example_works"), feature.sample(true), false),
      example(t("check.example_here"), feature.sample(false), true)) : null,
    again ? el("div", { class: "check-attempt" }, feature.again()) : null);
}

// noData is whether the result came without what a view draws, or not at all.
function noData() {
  return state.rows.has("result") && !(state.arrived && state.arrived.structuredContent);
}

// What stands in the way of every view, said before the rest.
function warnings() {
  const out = [];
  if (statusOf("page_age") === "fails") out.push(t("check.effect_page"));
  if (noData()) out.push(t("check.effect_data"));
  return out;
}

// The headline says nothing is missing only once nothing waits for a press:
// what a host only says it does has not been found to work (ADR-040).
function headline() {
  if (!state.finished) return t("check.headline_trying");
  if (noData()) return t("check.headline_none");
  const found = FEATURES.map((feature) => feature.found());
  if (warnings().length > 0 || found.some(lacking)) return t("check.headline_some");
  return found.every((each) => each === "works") ? t("check.headline_all") : t("check.headline_untried");
}

// tilesFound is what the tiles say, for the report: what the person saw.
function tilesFound() {
  return Object.fromEntries(FEATURES.map((feature) => [feature.id, feature.found()]));
}

// The page: what was found, in a person's words, and under it, closed until
// asked for, every row and the report, for whoever looks into why.

function rowOf(item, control) {
  const row = state.rows.get(item.id);
  const status = row ? row.status : "";
  return el("div", { class: "check-row", dataset: { check: item.id } },
    el("span", { class: "check-label" }, item.label()),
    el("span", { class: "check-status", dataset: { status: status || "running" } }, control && !row ? statusWord("not_tried") : statusWord(status)),
    el("span", { class: "check-detail" }, control || null, status === "asking" ? whetherButtons(item.id) : null, row ? row.detail : ""));
}

function whetherButtons(id) {
  const answer = (opened) => () => {
    setRow(id, opened ? "works" : "fails", opened ? t("check.person_opened") : t("check.person_nothing"));
    share();
  };
  return [
    t("check.did_it_open"), " ",
    el("button", { type: "button", class: "check-press", onclick: answer(true) }, t("check.yes")),
    el("button", { type: "button", class: "check-press", onclick: answer(false) }, t("check.no")),
  ];
}

// plainLink is the one anchor anywhere in mm-mcp's views, here to see what a
// host's frame does with one.
function plainLink() {
  const anchor = document.createElement("a");
  anchor.href = SERVER;
  anchor.target = "_blank";
  anchor.rel = "noopener noreferrer";
  anchor.className = "check-press";
  anchor.textContent = t("check.press");
  anchor.addEventListener("click", () => askWhether("plain_link", ""));
  return anchor;
}

function controlOf(item) {
  if (item.anchor) return plainLink();
  const usable = !item.only || item.only();
  return el("button", { type: "button", class: "check-press", disabled: !usable, onclick: () => item.press(), title: usable ? null : t("check.fullscreen_first") }, t("check.press"));
}

function details() {
  const area = el("textarea", { class: "check-report", readonly: true, "aria-label": t("check.report") });
  area.value = reportText();
  return el("details", { class: "check-more", open: state.open, ontoggle: (event) => { state.open = event.currentTarget.open; } },
    el("summary", {}, t("check.more")),
    el("p", { class: "muted check-more-lead" }, t("check.more_lead")),
    el("h3", { class: "check-group" }, t("check.group_automatic")),
    AUTOMATIC.map((item) => rowOf(item)),
    el("h3", { class: "check-group" }, t("check.group_presses")),
    PRESSES.map((item) => rowOf(item, controlOf(item))),
    el("h3", { class: "check-group" }, t("check.group_declared")),
    DECLARED_ONLY.map((item) => rowOf(item)),
    el("h3", { class: "check-group" }, t("check.report")),
    area,
    el("button", { type: "button", class: "check-press check-copy", onclick: () => selectReport(area) }, t("check.copy")),
    state.copied ? el("span", { class: "muted", role: "status" }, " ", state.copied) : null);
}

function content() {
  if (state.standalone) return [el("p", { class: "notice", role: "status" }, t("check.standalone"))];
  const app = state.hostInfo ? [state.hostInfo.name, state.hostInfo.version].filter(Boolean).join(" ") : "";
  return [
    el("header", { class: "check-header" },
      el("h2", { class: "check-title" }, t("check.title")),
      app ? el("span", { class: "muted check-app" }, app) : null),
    el("p", { class: "check-headline", role: "status", dataset: { finished: state.finished ? "true" : "false" } }, headline()),
    warnings().map((line) => el("p", { class: "notice check-warning" }, line)),
    el("div", { class: "check-tiles" }, FEATURES.map(tileOf)),
    FEATURES.filter((feature) => feature.id === state.picked).map(panelOf),
    state.finished ? el("p", { class: "muted check-harmless" }, t("check.harmless"), " ", el("span", { class: "check-release" }, "mm-mcp " + RELEASE)) : null,
    details(),
    state.measuring ? el("div", { class: "check-spacer" }) : null,
  ].flat().filter(Boolean);
}

function render() {
  const app = document.getElementById("app");
  // A press that redraws the page keeps the person's place on what they pressed.
  const active = document.activeElement && document.activeElement.closest ? document.activeElement : null;
  const row = active ? active.closest("[data-check]") : null;
  const tile = active ? active.closest("[data-feature]") : null;
  const panel = active ? active.closest("[data-panel]") : null;
  // What is there for a bug report is drawn once and keeps its place by what it is.
  const kept = active ? [".check-more summary", ".check-report", ".check-copy"].find((selector) => active.matches(selector)) : "";
  const selection = kept === ".check-report" ? [active.selectionStart, active.selectionEnd] : null;
  app.replaceChildren(...content());
  let again = null;
  if (row) again = app.querySelector("[data-check=\"" + row.dataset.check + "\"] .check-press");
  else if (tile) again = app.querySelector("[data-feature=\"" + tile.dataset.feature + "\"]");
  // While a press is being answered its button is gone, and its tile holds the place.
  else if (panel) again = app.querySelector("[data-panel=\"" + panel.dataset.panel + "\"] .check-try") || app.querySelector("[data-feature=\"" + panel.dataset.panel + "\"]");
  else if (kept) again = app.querySelector(kept);
  if (again) again.focus({ preventScroll: true });
  if (again && selection) again.setSelectionRange(selection[0], selection[1]);
}

// The host sizes an inline view to what it reports.
function reportHeight() {
  if (document.documentElement.dataset.display === "fullscreen") return;
  const box = document.getElementById("app").getBoundingClientRect();
  bridge.reportSize(Math.ceil(document.documentElement.clientWidth), Math.ceil(box.height));
}

function watchSize() {
  let queued = false;
  new ResizeObserver(() => {
    if (!queued) {
      queued = true;
      requestAnimationFrame(() => {
        queued = false;
        reportHeight();
      });
    }
  }).observe(document.getElementById("app"));
}

async function start() {
  setLanguage(navigator.language);
  render();
  watchSize();
  try {
    const answer = await bridge.connect(CONNECT_TIMEOUT_MS);
    state.declared = Boolean(answer.hostCapabilities && typeof answer.hostCapabilities === "object");
    state.capabilities = state.declared ? answer.hostCapabilities : {};
    state.hostInfo = answer.hostInfo || null;
    state.protocol = typeof answer.protocolVersion === "string" ? answer.protocolVersion : "";
    applyHostContext(answer.hostContext);
  } catch {
    state.standalone = true;
    render();
    return;
  }
  checkHost();
  checkFrame();
  await checkResult();
  await checkReads();
  await checkToolCall();
  await checkDataImage();
  await checkNetwork();
  checkPolicy();
  await checkSize();
  await share();
  state.finished = true;
  render();
}

start();
