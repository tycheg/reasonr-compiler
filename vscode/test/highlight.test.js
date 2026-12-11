// A check of the Markdown preview's highlighting: a ```rr block gets the
// highlight.js classes of its tokens, other languages go to the preview's
// own highlighter.
"use strict";
const path = require("path");
const assert = require("assert");
const highlight = require("../out/highlight");

async function main() {
  await highlight.load(path.join(__dirname, ".."));
  const md = { options: { highlight: (code, lang) => `other:${lang}` } };
  highlight.extendMarkdownIt(md);

  const html = md.options.highlight(
    ['## A visit', "aggregate Appointment", '  @title("Book {at}")', "  command(patient) Book(at timestamp)", "    booked(at: at)   # an event"].join("\n"),
    "rr",
    "",
  );
  for (const want of [
    '<span class="hljs-comment">## A visit</span>',
    '<span class="hljs-keyword">aggregate</span>',
    '<span class="hljs-meta">title</span>',
    '<span class="hljs-keyword">command</span>',
    '<span class="hljs-title">Book</span>',
    '<span class="hljs-type">timestamp</span>',
    '<span class="hljs-comment"># an event</span>',
  ]) {
    assert.ok(html.includes(want), `no ${want} in ${html}`);
  }
  assert.ok(!html.includes("<span class=\"hljs-keyword\">@"), "an annotation has the keywords' color");
  assert.strictEqual(md.options.highlight("x", "go", ""), "other:go");
  const escaped = md.options.highlight('let s = "<a>"', "reasonr", "");
  assert.ok(escaped.includes("&lt;") && !escaped.includes("<a>"), `text is not escaped: ${escaped}`);
  console.log("highlight: ok");
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
