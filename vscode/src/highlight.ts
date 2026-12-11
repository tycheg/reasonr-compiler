// Highlighting of ```rr blocks in the Markdown preview. The preview knows
// only highlight.js languages, so the extension tokenizes a block with its own
// TextMate grammar and gives each token the highlight.js class of its scope:
// the preview's theme colors them as it colors any other language.
import * as fs from "fs";
import * as path from "path";
import * as oniguruma from "vscode-oniguruma";
import * as vsctm from "vscode-textmate";

// The fence languages of ReasonR: ```rr, ```rr continue, ```reasonr.
const languages = new Set(["rr", "reasonr"]);

// classes maps a scope prefix to its highlight.js class; the first match of
// the innermost scope wins.
const classes: [string, string][] = [
  ["comment", "hljs-comment"],
  ["punctuation.section.interpolation", "hljs-subst"],
  ["constant.character.escape", "hljs-subst"],
  ["string", "hljs-string"],
  ["meta.decorator", "hljs-meta"],
  ["punctuation.definition.decorator", "hljs-meta"],
  ["entity.name.function.decorator", "hljs-meta"],
  ["constant.numeric", "hljs-number"],
  ["constant.language", "hljs-literal"],
  ["keyword.operator", "hljs-operator"],
  ["keyword", "hljs-keyword"],
  ["storage", "hljs-keyword"],
  ["support.type", "hljs-type"],
  ["entity.name.type", "hljs-type"],
  ["entity.name.tag", "hljs-name"],
  ["entity.name.function", "hljs-title"],
  ["support.function", "hljs-built_in"],
  ["variable.language", "hljs-variable"],
  ["variable.parameter", "hljs-params"],
  ["variable.other.property", "hljs-attr"],
];

let grammar: vsctm.IGrammar | null = null;

// load reads the grammar and the regular expression engine once; the
// highlighting is synchronous, so it waits for this before the preview asks.
export async function load(root: string): Promise<void> {
  const wasm = fs.readFileSync(path.join(root, "node_modules", "vscode-oniguruma", "release", "onig.wasm"));
  await oniguruma.loadWASM(wasm.buffer.slice(wasm.byteOffset, wasm.byteOffset + wasm.byteLength));
  const file = path.join(root, "syntaxes", "reasonr.tmLanguage.json");
  const registry = new vsctm.Registry({
    onigLib: Promise.resolve({
      createOnigScanner: (sources: string[]) => new oniguruma.OnigScanner(sources),
      createOnigString: (s: string) => new oniguruma.OnigString(s),
    }),
    loadGrammar: async () => vsctm.parseRawGrammar(fs.readFileSync(file, "utf8"), file),
  });
  grammar = await registry.loadGrammar("source.reasonr");
}

// classOf returns the highlight.js class of a token's scopes, or "".
export function classOf(scopes: string[]): string {
  for (let i = scopes.length - 1; i >= 0; i--) {
    for (const [prefix, cls] of classes) {
      if (scopes[i] === prefix || scopes[i].startsWith(prefix + ".")) {
        return cls;
      }
    }
  }
  return "";
}

function escape(s: string): string {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}

// highlight returns the HTML of a block of ReasonR, or "" when the grammar is
// not loaded yet.
export function highlight(code: string): string {
  if (!grammar) {
    return "";
  }
  let state = vsctm.INITIAL;
  return code
    .split("\n")
    .map((line) => {
      const r = grammar!.tokenizeLine(line, state);
      state = r.ruleStack;
      return r.tokens
        .map((t) => {
          const text = escape(line.slice(t.startIndex, t.endIndex));
          const cls = classOf(t.scopes);
          return cls ? `<span class="${cls}">${text}</span>` : text;
        })
        .join("");
    })
    .join("\n");
}

// MarkdownIt is the part of markdown-it the plugin uses.
interface MarkdownIt {
  options: { highlight?: (code: string, lang: string, attrs: string) => string };
}

// extendMarkdownIt makes the preview's highlighter color ReasonR blocks and
// pass every other language on.
export function extendMarkdownIt(md: MarkdownIt): MarkdownIt {
  const next = md.options.highlight;
  md.options.highlight = (code, lang, attrs) => {
    if (languages.has((lang || "").toLowerCase())) {
      const html = highlight(code);
      if (html) {
        return `<div>${html}</div>`;
      }
    }
    return next ? next(code, lang, attrs) : "";
  };
  return md;
}
