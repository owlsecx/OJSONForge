package main

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Help & Usage  (interactive menu [H])
// ---------------------------------------------------------------------------

type owlHelpItem struct{ key, text string }

func owlHelpWrap(s string, width int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := ""
		for _, w := range words {
			if cur != "" && len([]rune(cur))+1+len([]rune(w)) > width {
				out = append(out, cur)
				cur = w
			} else if cur == "" {
				cur = w
			} else {
				cur += " " + w
			}
		}
		out = append(out, cur)
	}
	return out
}

func owlHelpTitle(t string) {
	fmt.Println()
	fmt.Println("  " + col("▸ "+t, B+CY))
}

func owlHelpPara(lines []string) {
	for _, l := range lines {
		for _, w := range owlHelpWrap(l, 60) {
			fmt.Println("    " + col(w, W))
		}
	}
}

func owlHelpRows(items []owlHelpItem) {
	kw := 0
	for _, it := range items {
		if n := len([]rune(it.key)); n > kw {
			kw = n
		}
	}
	for _, it := range items {
		k := "[" + it.key + "]" + strings.Repeat(" ", kw-len([]rune(it.key)))
		for i, w := range owlHelpWrap(it.text, 56-kw) {
			if i == 0 {
				fmt.Println("    " + col(k, YLW+B) + "  " + col(w, W))
			} else {
				fmt.Println("    " + strings.Repeat(" ", kw+2) + "  " + col(w, W))
			}
		}
	}
}

func owlHelpRule() { fmt.Println(col(strings.Repeat("─", 66), CY)) }

func tuiHelp() {
	clear()
	banner()
	owlHelpRule()
	fmt.Println("  " + col("⬡  Help & Usage — "+APPNAME, B+CY))
	owlHelpRule()
	owlHelpTitle("WHAT IT DOES")
	owlHelpPara(owlHelpAbout)
	owlHelpTitle("HOW TO USE THE MENU")
	owlHelpPara(owlHelpFlow)
	owlHelpTitle("MENU OPTIONS")
	owlHelpRows(owlHelpMenu)
	owlHelpTitle("TIPS")
	owlHelpRows(owlHelpTips)
	fmt.Println()
	owlHelpRule()
	fmt.Println("  " + col("Next page: command-line flags & copy-paste examples", DIM))
	pause()
	clear()
	usage()
	fmt.Println()
	fmt.Println("  " + col("Tip: the same reference is printed by  "+APPNAME+" --help", DIM))
	pause()
}

var owlHelpAbout = []string{
	"OJSONForge is a JSON workbench. It pretty-prints with colourised keys, minifies, validates with an exact line/column error position, extracts any value by a dotted or bracket path, and profiles a document's structure (type tally, maximum depth and node count).",
	"Input can be a file path, an inline JSON string, or standard input on the command line — so it drops straight into shell pipelines.",
}

var owlHelpFlow = []string{
	"Type the number of an option and press Enter. Each option asks for a source: paste JSON inline, or type a file path. [H] opens this help, [0] or q quits.",
	"Pretty and Minify offer to write the result to a file. Query uses a path like users.0.name — both dot (.0.) and bracket ([0]) index syntax work.",
}

var owlHelpMenu = []owlHelpItem{
	{"1", "Pretty-print: parse and re-emit with 2-space indentation and colourised keys; optionally write to a file. HTML characters are left unescaped."},
	{"2", "Minify: compact to the smallest valid form and report the bytes saved."},
	{"3", "Validate: confirm the document parses; on failure, report the exact line, column and byte offset of the syntax error."},
	{"4", "Query by path: descend into objects by key and arrays by index (users.0.name or .items[2].id) and print the value found."},
	{"5", "Structure statistics: count values by type, measure maximum nesting depth and total node count, and list the top-level keys."},
	{"6", "Diff two docs: structural comparison of two documents reporting added / removed / changed / type-changed values with their path."},
	{"7", "Flatten: collapse a nested document into a single object of dotted keys (a.b.0 = …) — handy for grepping or spreadsheets."},
	{"8", "Unflatten: rebuild a nested document from a flat dotted-key object; numeric segments become array indices."},
	{"9", "Infer schema: print a compact type sketch of the document (objects keep keys, arrays show element type)."},
	{"10", "JSONL / ndjson: validate every line of a line-delimited JSON stream and profile the record types."},
}

var owlHelpTips = []owlHelpItem{
	{"*", "On the CLI every mode reads from a FILE argument, a pipe (cat x.json | OJSONForge --minify), or --in '…'."},
	{"*", "Object keys are emitted in sorted order by the Go encoder, so pretty-printing also canonicalises key order for diffing."},
	{"*", "Query path indexing is zero-based: the first array element is .0."},
	{"*", "--validate exits non-zero on invalid JSON, so it works as a pre-commit or pipeline gate."},
	{"*", "--diff old.json new.json exits 1 when the documents differ — drop it straight into CI to catch config drift."},
	{"*", "Flatten then unflatten is loss-less and re-sorts keys, giving you a stable canonical form for diffing."},
	{"*", "--schema is a quick way to document an unfamiliar API response or spot an unexpected type."},
}
