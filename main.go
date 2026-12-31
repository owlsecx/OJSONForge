// ============================================================
//
//	OJSONForge — JSON Query / Transform / Validate / Pretty
//	Author  : khaled.s.haddad
//	Website : owlsec.org
//	Language: Go (stdlib only, CGO disabled, static build) — OWL suite
//
//	Pretty-print, minify, validate (with line/column error position),
//	query by dotted/bracket path, and profile the structure of any
//	JSON document — from a file, inline text, or standard input.
//
// ============================================================
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------------
// Core logic
// ---------------------------------------------------------------------------

// getInput returns raw JSON bytes from a file path or inline text.
func getInput(label string) ([]byte, bool) {
	in := strings.TrimSpace(prompt(label + " (file path OR inline JSON)"))
	if in == "" {
		return nil, false
	}
	if !strings.HasPrefix(in, "{") && !strings.HasPrefix(in, "[") {
		if b, err := os.ReadFile(in); err == nil {
			return b, true
		}
	}
	return []byte(in), true
}

// ---------------------------------------------------------------------------
// Interactive handlers
// ---------------------------------------------------------------------------

func maybeWrite(b []byte) {
	if out := strings.TrimSpace(prompt("write to file? (path or blank)")); out != "" {
		if err := os.WriteFile(out, b, 0644); err != nil {
			errMsg(err.Error())
		} else {
			okMsg("Wrote " + out)
		}
	}
}

func parseInput(label string) (interface{}, []byte, bool) {
	raw, ok := getInput(label)
	if !ok {
		return nil, nil, false
	}
	v, err := decodeJSON(raw)
	if err != nil {
		errMsg("invalid JSON: " + err.Error())
		pause()
		return nil, nil, false
	}
	return v, raw, true
}

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------

func usage() {
	banner()
	sec := func(t string) { fmt.Println("  " + col(t, CY+B)) }
	sec("USAGE")
	fmt.Println("    " + APPNAME + " [mode] [flags] [FILE]   (no mode → interactive TUI)")
	fmt.Println("    ... | " + APPNAME + " [mode]              (read JSON from stdin)")
	fmt.Println()
	sec("MODES")
	fmt.Println("    --pretty            indent/pretty-print the input")
	fmt.Println("    --minify            compact the input (strip whitespace)")
	fmt.Println("    --validate          report validity + root type/depth/nodes")
	fmt.Println("    --query PATH        extract a value by dotted/bracket path")
	fmt.Println("    --stats             print a structure profile")
	fmt.Println("    --diff FILE2        structural diff of input vs FILE2 (exit 1 if differ, 2 if unreadable)")
	fmt.Println("    --flatten           nested → dotted-key object")
	fmt.Println("    --unflatten         dotted-key object → nested")
	fmt.Println("    --schema            print an inferred type sketch")
	fmt.Println("    --jsonl             validate + profile line-delimited JSON")
	fmt.Println()
	sec("INPUT")
	fmt.Println("    FILE                path to a .json file (else stdin, else inline)")
	fmt.Println("    --in STR            inline JSON string")
	fmt.Println()
	sec("OUTPUT")
	fmt.Println("    --no-color          disable ANSI colour")
	fmt.Println()
	sec("GENERAL")
	fmt.Println("    --demo  --selftest  --version  -h/--help")
	fmt.Println()
	sec("EXAMPLES")
	fmt.Println("    " + APPNAME + " --pretty data.json")
	fmt.Println("    cat data.json | " + APPNAME + " --minify")
	fmt.Println("    " + APPNAME + " --query users.0.name data.json")
	fmt.Println("    " + APPNAME + " --validate --in '{\"a\":[1,2,3]}'")
	fmt.Println("    " + APPNAME + " --diff old.json new.json")
	fmt.Println("    " + APPNAME + " --flatten config.json")
	fmt.Println("    " + APPNAME + " --schema sample.json")
	fmt.Println("    cat events.ndjson | " + APPNAME + " --jsonl")
	fmt.Println()
	rule()
}

// cliInput resolves raw JSON from --in, a FILE arg, or stdin (in that order).
func cliInput(inFlag string, args []string) ([]byte, error) {
	if strings.TrimSpace(inFlag) != "" {
		return []byte(inFlag), nil
	}
	if len(args) > 0 {
		return os.ReadFile(args[0])
	}
	fi, _ := os.Stdin.Stat()
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		return io.ReadAll(os.Stdin)
	}
	return nil, fmt.Errorf("no input: give a FILE, pipe via stdin, or use --in")
}

func runCLI(mode, queryPath, inFlag string, args []string) int {
	raw, err := cliInput(inFlag, args)
	if err != nil {
		errMsg(err.Error())
		return 2
	}
	switch mode {
	case "pretty":
		out, err := indentJSON(raw)
		if err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		fmt.Println(string(out))
	case "minify":
		var buf bytes.Buffer
		if err := json.Compact(&buf, raw); err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		fmt.Println(buf.String())
	case "validate":
		t, d, n, err := validate(raw)
		if err != nil {
			errMsg("INVALID JSON at " + err.Error())
			return 1
		}
		fmt.Printf("valid  type=%s depth=%d nodes=%d\n", t, d, n)
		for _, k := range repeatedKeys(raw) {
			fmt.Println("repeated key: " + k + " (most readers keep only the last value)")
		}
	case "query":
		v, err := decodeJSON(raw)
		if err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		res, err := navigate(v, queryPath)
		if err != nil {
			errMsg(err.Error())
			return 1
		}
		fmt.Println(string(prettyBytes(res)))
	case "stats":
		v, err := decodeJSON(raw)
		if err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		tc := map[string]int{}
		tallyTypes(v, tc)
		var keys []string
		for k := range tc {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := []string{}
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%d", k, tc[k]))
		}
		fmt.Printf("type=%s depth=%d nodes=%d  [%s]\n", typeName(v), depth(v), countNodes(v), strings.Join(parts, " "))
	case "flatten":
		v, err := decodeJSON(raw)
		if err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		flat := map[string]interface{}{}
		flatten(v, "", flat)
		fmt.Println(string(prettyBytes(flat)))
	case "unflatten":
		doc, err := decodeJSON(raw)
		v, isObj := doc.(map[string]interface{})
		if err == nil && !isObj {
			err = fmt.Errorf("an object of dotted keys is needed, this is: %s", typeName(doc))
		}
		if err != nil {
			errMsg("invalid flat object: " + err.Error())
			return 1
		}
		fmt.Println(string(prettyBytes(unflatten(v))))
	case "schema":
		v, err := decodeJSON(raw)
		if err != nil {
			errMsg("invalid JSON: " + err.Error())
			return 1
		}
		fmt.Println(string(prettyBytes(inferSchema(v))))
	case "jsonl":
		recs, _, err := parseJSONL(raw)
		if err != nil {
			errMsg("invalid JSONL at " + err.Error())
			return 1
		}
		tc := map[string]int{}
		for _, r := range recs {
			tc[typeName(r)]++
		}
		var keys []string
		for k := range tc {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := []string{}
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%d", k, tc[k]))
		}
		fmt.Printf("valid  records=%d  [%s]\n", len(recs), strings.Join(parts, " "))
	}
	return 0
}

// cliDiff compares the primary input (--in/FILE/stdin) against a second file.
func cliDiff(inFlag string, args []string, second string) int {
	rawA, err := cliInput(inFlag, args)
	if err != nil {
		errMsg(err.Error())
		return 2
	}
	rawB, err := os.ReadFile(second)
	if err != nil {
		errMsg(err.Error())
		return 2
	}
	a, errA := decodeJSON(rawA)
	b, errB := decodeJSON(rawB)
	for i, e := range []error{errA, errB} {
		if e != nil {
			errMsg([]string{"first", "second"}[i] + " input: invalid JSON: " + e.Error())
			return 2
		}
	}
	var diffs []diffEntry
	diffJSON(a, b, "", &diffs)
	for _, d := range diffs {
		switch d.Kind {
		case "added":
			fmt.Printf("+ %s = %s\n", d.Path, d.New)
		case "removed":
			fmt.Printf("- %s = %s\n", d.Path, d.Old)
		default:
			fmt.Printf("~ %s: %s -> %s\n", d.Path, d.Old, d.New)
		}
	}
	if len(diffs) == 0 {
		fmt.Println("identical")
		return 0
	}
	return 1
}

func runDemo() {
	banner()
	header("Demo — a sample document through every mode")
	sample := `{"service":"owl","port":443,"tags":["net","json"],"opts":{"tls":true,"retries":3},"peers":[{"id":1},{"id":2}]}`
	info("Input:")
	fmt.Println("  " + col(sample, GY))
	fmt.Println()
	v, _ := decodeJSON([]byte(sample))
	okMsg("Pretty:")
	colorPrintJSON(string(prettyBytes(v)))
	fmt.Println()
	res, _ := navigate(v, "peers.1.id")
	okMsg("Query peers.1.id → " + fmt.Sprintf("%v", res))
	t, d, n, _ := validate([]byte(sample))
	okMsg(fmt.Sprintf("Validate → %s, depth %d, %d nodes", t, d, n))
	fmt.Println()
	info("Run --selftest to verify the query / depth / validation engines.")
}

func main() {
	var (
		fPretty = flag.Bool("pretty", false, "")
		fMin    = flag.Bool("minify", false, "")
		fVal    = flag.Bool("validate", false, "")
		fQuery  = flag.String("query", "", "")
		fStats  = flag.Bool("stats", false, "")
		fDiff   = flag.String("diff", "", "")
		fFlat   = flag.Bool("flatten", false, "")
		fUnflat = flag.Bool("unflatten", false, "")
		fSchema = flag.Bool("schema", false, "")
		fJSONL  = flag.Bool("jsonl", false, "")
		fIn     = flag.String("in", "", "")
		fNoCol  = flag.Bool("no-color", false, "")
		fDemo   = flag.Bool("demo", false, "")
		fSelf   = flag.Bool("selftest", false, "")
		fVer    = flag.Bool("version", false, "")
	)
	flag.Usage = usage
	flag.Parse()
	if *fNoCol {
		noColor = true
	}
	switch {
	case *fVer:
		fmt.Printf("%s %s  (OWL suite — %s / %s)\n", APPNAME, VERSION, AUTHOR, WEBSITE)
		return
	case *fSelf:
		os.Exit(runSelfTest())
	case *fDemo:
		runDemo()
		return
	case *fPretty:
		os.Exit(runCLI("pretty", "", *fIn, flag.Args()))
	case *fMin:
		os.Exit(runCLI("minify", "", *fIn, flag.Args()))
	case *fVal:
		os.Exit(runCLI("validate", "", *fIn, flag.Args()))
	case *fQuery != "":
		os.Exit(runCLI("query", *fQuery, *fIn, flag.Args()))
	case *fStats:
		os.Exit(runCLI("stats", "", *fIn, flag.Args()))
	case *fFlat:
		os.Exit(runCLI("flatten", "", *fIn, flag.Args()))
	case *fUnflat:
		os.Exit(runCLI("unflatten", "", *fIn, flag.Args()))
	case *fSchema:
		os.Exit(runCLI("schema", "", *fIn, flag.Args()))
	case *fJSONL:
		os.Exit(runCLI("jsonl", "", *fIn, flag.Args()))
	case *fDiff != "":
		os.Exit(cliDiff(*fIn, flag.Args(), *fDiff))
	default:
		interactive()
	}
}
