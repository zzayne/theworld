// Exercise the embedded viewer and the attributes it actually rendered.
const assert = require("node:assert/strict");
const html = require("node:fs").readFileSync(0, "utf8");
const nodes = {};
const listeners = {};
const document = {
  documentElement: {},
  getElementById(id) {
    return (nodes[id] ??= {
      focus() { document.activeElement = this; },
      setAttribute() {},
      showModal() { this.open = true; },
      close() { this.open = false; },
      getBoundingClientRect() { return { top: 0 }; },
      querySelector(s) { return s === ".target" && this.innerHTML.includes(" target") ? this : null; },
    });
  },
  querySelectorAll() { return []; },
  addEventListener(name, handler) { listeners[name] = handler; },
};
document.getElementById("theworld-data").textContent =
  html.split('id="theworld-data" type="application/json">')[1].split("</script>")[0];
const icon = html.match(/<link rel="icon"[^>]+href="(data:image\/svg\+xml;base64,[^"]+)"/)[1];
assert.equal(html.split(icon).length, 2, "embed the icon only once");
document.getElementById("favicon").href = icon;
document.getElementById("stand-name").textContent = html.match(/<small id="stand-name"[^>]*>([^<]+)</)[1];
const source = html.split("<script>")[1].split("</script>")[0];
let copied;
const navigator = { clipboard: { writeText(text) { copied = text; } } };
const viewport = { matches: false, addEventListener() {} };
const window = { addEventListener() {}, matchMedia() { return viewport; }, scrollTo() {} };
const timers = [];
function setTimeout(fn, delay) { timers.push({ fn, delay }); }
require("node:vm").runInNewContext(source, { document, window, URL, navigator, setTimeout });

assert.equal(nodes["brand-icon"].src, icon);
assert.equal(nodes["stand-name"].textContent, "ザ・ワールド");
nodes.brand.onclick();
nodes.brand.onclick();
assert.equal(nodes["stand-name"].textContent, "時よ止まれ！");
assert.equal(timers.length, 1);
assert.equal(timers[0].delay, 9000);
timers[0].fn();
assert.equal(nodes["stand-name"].textContent, "ザ・ワールド");

function click(container, cls, index) {
  const buttons = nodes[container].innerHTML.matchAll(new RegExp(`<button [^>]*class="${cls}"[^>]*>`, "g"));
  const button = [...buttons][index][0];
  const dataset = {};
  for (const [, name, value] of button.matchAll(/data-([\w-]+)="([^"]*)"/g)) {
    dataset[name.replace(/-([a-z])/g, (_, c) => c.toUpperCase())] = value;
  }
  const target = { dataset, closest: (s) => s.slice(6, -1) in dataset ? target : null };
  nodes[container].onclick({ target });
}

assert.match(nodes.main.innerHTML, /<div class="flow-step"><strong class="flow-name">Plain/);
assert.match(nodes.main.innerHTML, /View test/);
nodes.copy.onclick();
assert.match(copied, /Broken \(Stop 2\)/);
assert.match(copied, /core.go · B/);
assert.match(copied, /Keep URLs.*Stop 1/);
assert.match(copied, /Trade-off · One lookup/);
assert.match(copied, /Forest.*Stop 2/);
assert.match(copied, /Before · Ocean/);
assert.match(nodes.main.innerHTML, /Links &lt;exist&gt;/);
click("main", "story-link", 0);
assert.equal(nodes["drawer-title"].textContent, "First");
assert.match(html, /<dialog [^>]*id="drawer"[^>]*closedby="any"/);
// Exercise the fallback used by browsers without native dialog light dismissal.
const drawer = nodes.drawer;
drawer.getBoundingClientRect = () => ({ left: 360, top: 0 });
function pressAndClick(start, end, target = drawer) {
  drawer.onpointerdown({ target, clientX: start });
  drawer.onclick({ target: drawer, clientX: end });
}
pressAndClick(500, 500); // Blank space inside the drawer.
pressAndClick(500, 100, nodes["drawer-diff"]); // Drag text out of the panel.
pressAndClick(100, 500);
assert.equal(drawer.open, true);
pressAndClick(100, 100);
assert.equal(drawer.open, false);
click("main", "story-link", 0);
assert.equal(drawer.open, true);
nodes.close.onclick();
assert.equal(drawer.open, false);
click("main", "story-link", 1);
assert.equal(nodes["drawer-title"].textContent, "Second");
assert.match(nodes["drawer-diff"].innerHTML, /add target">\+fixed/);
click("main", "flow-step issue", 0);
assert.equal(nodes["drawer-title"].textContent, "Second");
assert.match(nodes["drawer-symbols"].innerHTML, /<details class="fold"><summary>Changed symbols · 6/);
assert.equal(nodes["drawer-hint"].hidden, true);
assert.match(nodes["drawer-diff"].innerHTML, /del target">-wrong/);
assert.doesNotMatch(nodes["drawer-diff"].innerHTML, /add target/);
click("main", "flow-step fix", 0);
assert.equal(nodes["drawer-title"].textContent, "First");
assert.match(nodes["drawer-diff"].innerHTML, /add target">\+local/);
click("main", "flow-step", 0);
assert.match(nodes["drawer-diff"].innerHTML, /add target">\+fixed/);
assert.doesNotMatch(nodes["drawer-diff"].innerHTML, /target">\+Better/);
assert.doesNotMatch(nodes["drawer-diff"].innerHTML, /target">\+B\(\)/);
for (const [container, cls] of [["main", "stop"], ["themes", "toc-stop"]]) {
  click(container, cls, 1);
  assert.equal(nodes["drawer-title"].textContent, "Second");
  assert.equal(nodes["drawer-summary"].textContent, "Inspect B");
  assert.match(nodes["drawer-progress"].innerHTML, /Stop 2 \/ 5/);
  assert.match(nodes["drawer-diff"].innerHTML, /local/);
  nodes.prev.onclick();
  assert.equal(nodes["drawer-title"].textContent, "First");
}
click("main", "stop", 2);
assert.match(nodes["diff-head"].innerHTML, /File outside this range/);
assert.doesNotMatch(nodes["diff-head"].innerHTML, /\+0/);
click("main", "index-row", 0);
assert.match(nodes["diff-head"].innerHTML, /\+2/);
assert.match(nodes["drawer-diff"].innerHTML, /global/);
assert.doesNotMatch(nodes["drawer-diff"].innerHTML, / target/);
assert.match(nodes["drawer-progress"].innerHTML, /File 1 \/ 2/);
listeners.keydown({ key: "ArrowRight", preventDefault() {} });
assert.equal(nodes["drawer-title"].textContent, "other.go");
assert.equal(nodes.next.disabled, true);
nodes.lang.onclick();
assert.match(nodes["drawer-progress"].innerHTML, /文件 2 \/ 2/);
assert.match(nodes.main.innerHTML, /看测试/);
assert.match(nodes.main.innerHTML, /输入与输出对照/);
assert.match(nodes.main.innerHTML, /方案取舍/);

// Competing edits cannot safely be resolved by taking the first match.
click("main", "stop", 3);
assert.match(nodes["drawer-hint"].textContent, /未能在差异中唯一定位/);
assert.doesNotMatch(nodes["drawer-diff"].innerHTML, / target/);
click("main", "stop", 4);
assert.match(nodes["drawer-diff"].innerHTML, /add target">\+Better\(\)/);
assert.equal(nodes["drawer-hint"].hidden, true);

// The same stop ID is local to each theme. Search from a collapsed sidebar.
const data = JSON.parse(nodes["theworld-data"].textContent);
data.themes.push({
  title: "Another theme",
  tour_stops: [{ id: "second", title: "Other stop", file: "other.go", symbol: "AnotherSymbol" }],
  causal_flow: { after: [{ label: "Other step", stop_id: "second" }] },
});
nodes["theworld-data"].textContent = JSON.stringify(data);
nodes.drawer.open = false;
viewport.matches = true;
require("node:vm").runInNewContext(source, { document, window, URL });
assert.equal(nodes.sidebar.hidden, true);
listeners.keydown({ key: "/", target: {}, preventDefault() {} });
assert.equal(document.activeElement, nodes.q);
assert.equal(nodes.sidebar.hidden, false);
nodes.q.value = "AnotherSymbol";
nodes.q.oninput();
assert.match(nodes.themes.innerHTML, /Another theme/);
assert.doesNotMatch(nodes.themes.innerHTML, /Example/);
listeners.keydown({ key: "Escape" });
assert.equal(nodes.sidebar.hidden, true);
click("main", "flow-step", 0);
assert.equal(nodes["drawer-title"].textContent, "Other stop");
assert.doesNotMatch(nodes.main.innerHTML, /class="examples"|class="decision"/);
nodes.q.value = "One lookup";
nodes.q.oninput();
assert.match(nodes.main.innerHTML, /Keep URLs/);
nodes.q.value = "Ocean";
nodes.q.oninput();
assert.doesNotMatch(nodes.themes.innerHTML, /Another theme/);
