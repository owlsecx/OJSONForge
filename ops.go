package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func doPretty() {
	raw, ok := getInput("source")
	if !ok {
		return
	}
	out, err := indentJSON(raw)
	if err != nil {
		errMsg("invalid JSON: " + err.Error())
		pause()
		return
	}
	clear()
	banner()
	header("Pretty-Printed JSON")
	colorPrintJSON(string(out))
	fmt.Println()
	maybeWrite(append(out, '\n'))
	pause()
}

func doMinify() {
	raw, ok := getInput("source")
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		errMsg("invalid JSON: " + err.Error())
		pause()
		return
	}
	clear()
	banner()
	header("Minify / Compact")
	saved := len(raw) - buf.Len()
	info(fmt.Sprintf("%d → %d bytes  (saved %d, %.1f%%)", len(raw), buf.Len(), saved, 100*float64(saved)/float64(max1(len(raw)))))
	fmt.Println()
	fmt.Println("  " + col(buf.String(), W))
	fmt.Println()
	maybeWrite(buf.Bytes())
	pause()
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func doValidate() {
	raw, ok := getInput("source")
	if !ok {
		return
	}
	clear()
	banner()
	header("Validate")
	t, d, n, err := validate(raw)
	if err != nil {
		errMsg("INVALID JSON")
		info("Syntax error at " + err.Error())
		pause()
		return
	}
	okMsg("Valid JSON.")
	info("Root type: " + t)
	info(fmt.Sprintf("Max depth: %d", d))
	info(fmt.Sprintf("Total nodes: %d", n))
	for _, k := range repeatedKeys(raw) {
		warnMsg("repeated key: " + k + " (most readers keep only the last value)")
	}
	pause()
}

func doQuery() {
	raw, ok := getInput("source")
	if !ok {
		return
	}
	v, err := decodeJSON(raw)
	if err != nil {
		errMsg("invalid JSON: " + err.Error())
		pause()
		return
	}
	path := prompt("path (e.g. users.0.name or .items[2].id)")
	res, err := navigate(v, path)
	clear()
	banner()
	header("Query by Path")
	if err != nil {
		errMsg(err.Error())
		pause()
		return
	}
	info("Path: " + path + "   →   " + typeName(res))
	fmt.Println()
	colorPrintJSON(string(prettyBytes(res)))
	pause()
}

func doStats() {
	raw, ok := getInput("source")
	if !ok {
		return
	}
	v, err := decodeJSON(raw)
	if err != nil {
		errMsg("invalid JSON: " + err.Error())
		pause()
		return
	}
	clear()
	banner()
	header("Structure Statistics")
	tc := map[string]int{}
	tallyTypes(v, tc)
	var keys []string
	for k := range tc {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := [][]string{}
	for _, k := range keys {
		rows = append(rows, []string{k, strconv.Itoa(tc[k])})
	}
	table([]string{"Type", "Count"}, rows)
	fmt.Println()
	info(fmt.Sprintf("Max depth: %d   Total nodes: %d", depth(v), countNodes(v)))
	if m, ok := v.(map[string]interface{}); ok {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		info("Top-level keys: " + strings.Join(ks, ", "))
	}
	if a, ok := v.([]interface{}); ok {
		info(fmt.Sprintf("Root is an array of %d element(s)", len(a)))
	}
	pause()
}

func doDiff() {
	a, _, ok := parseInput("document A source")
	if !ok {
		return
	}
	b, _, ok := parseInput("document B source")
	if !ok {
		return
	}
	clear()
	banner()
	header("Diff A → B")
	var diffs []diffEntry
	diffJSON(a, b, "", &diffs)
	if len(diffs) == 0 {
		okMsg("documents are structurally identical")
		pause()
		return
	}
	rows := [][]string{}
	for _, d := range diffs {
		v := d.New
		if d.Kind == "removed" {
			v = d.Old
		} else if d.Kind == "changed" || d.Kind == "type" {
			v = d.Old + " → " + d.New
		}
		rows = append(rows, []string{d.Kind, d.Path, v})
	}
	table([]string{"Change", "Path", "Value"}, rows)
	fmt.Println()
	info(fmt.Sprintf("%d difference(s)", len(diffs)))
	pause()
}

func doFlatten() {
	v, _, ok := parseInput("source")
	if !ok {
		return
	}
	clear()
	banner()
	header("Flatten → dotted keys")
	flat := map[string]interface{}{}
	flatten(v, "", flat)
	out := prettyBytes(flat)
	colorPrintJSON(string(out))
	fmt.Println()
	maybeWrite(append(out, '\n'))
	pause()
}

func doUnflatten() {
	v, _, ok := parseInput("flattened source (dotted-key object)")
	if !ok {
		return
	}
	m, isObj := v.(map[string]interface{})
	clear()
	banner()
	header("Unflatten → nested")
	if !isObj {
		errMsg("input must be a flat object of dotted keys")
		pause()
		return
	}
	out := prettyBytes(unflatten(m))
	colorPrintJSON(string(out))
	fmt.Println()
	maybeWrite(append(out, '\n'))
	pause()
}

func doSchema() {
	v, _, ok := parseInput("source")
	if !ok {
		return
	}
	clear()
	banner()
	header("Inferred Schema (type sketch)")
	out := prettyBytes(inferSchema(v))
	colorPrintJSON(string(out))
	fmt.Println()
	maybeWrite(append(out, '\n'))
	pause()
}

func doJSONL() {
	raw, ok := getInput("JSONL/ndjson source")
	if !ok {
		return
	}
	clear()
	banner()
	header("JSONL / ndjson")
	recs, badLine, err := parseJSONL(raw)
	if err != nil {
		errMsg("invalid at " + err.Error())
		pause()
		return
	}
	okMsg(fmt.Sprintf("%d valid record(s), 0 errors", len(recs)))
	_ = badLine
	tc := map[string]int{}
	for _, r := range recs {
		tc[typeName(r)]++
	}
	var keys []string
	for k := range tc {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := [][]string{}
	for _, k := range keys {
		rows = append(rows, []string{k, strconv.Itoa(tc[k])})
	}
	fmt.Println()
	table([]string{"Record type", "Count"}, rows)
	pause()
}
