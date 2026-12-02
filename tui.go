package main

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Interactive menu
// ---------------------------------------------------------------------------

func menu(title string, items [][2]string) string {
	clear()
	banner()
	fmt.Println("  " + col("⬡  "+title, B+CY))
	fmt.Println()
	for i, it := range items {
		fmt.Println("  " + col(pad(fmt.Sprintf("[%d]", i+1), 4), CY+B) + "  " +
			col(pad(it[0], 24), W) + col("─ "+it[1], DIM))
	}
	fmt.Println()
	fmt.Println("  " + col(pad("[H]", 4), YLW+B) + "  " + col(pad("Help & Usage", 24), W) + col("─ How to use, every option, CLI flags & examples", DIM))
	fmt.Println("  " + col(pad("[0]", 4), R+B) + "  " + col(pad("Exit", 24), W) + col("─ Quit "+APPNAME, DIM))
	fmt.Println()
	rule()
	return prompt("Select option")
}

func interactive() {
	for {
		c := menu("Main Menu", [][2]string{
			{"Pretty-print", "indent + colourise"},
			{"Minify / compact", "strip whitespace"},
			{"Validate", "with line/column error position"},
			{"Query by path", "a.b.0.c or .items[2].id"},
			{"Structure stats", "type tally, depth, node count"},
			{"Diff two docs", "structural added/removed/changed"},
			{"Flatten", "nested → dotted keys"},
			{"Unflatten", "dotted keys → nested"},
			{"Infer schema", "type sketch of the document"},
			{"JSONL / ndjson", "validate + profile line-delimited JSON"},
		})
		switch strings.ToLower(c) {
		case "1":
			doPretty()
		case "2":
			doMinify()
		case "3":
			doValidate()
		case "4":
			doQuery()
		case "5":
			doStats()
		case "6":
			doDiff()
		case "7":
			doFlatten()
		case "8":
			doUnflatten()
		case "9":
			doSchema()
		case "10":
			doJSONL()
		case "h", "help", "?":
			tuiHelp()
		case "0", "00", "q", "exit", "":
			clear()
			okMsg("Goodbye — owlsec.org")
			return
		default:
			warnMsg("unknown selection")
			pause()
		}
	}
}
