package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// prettyBytes renders v with 2-space indent, no HTML escaping.
func prettyBytes(v interface{}) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return bytes.TrimRight(buf.Bytes(), "\n")
}

func colorPrintJSON(s string) {
	for _, ln := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		trimmed := strings.TrimSpace(ln)
		indent := ln[:len(ln)-len(strings.TrimLeft(ln, " "))]
		if i := strings.Index(trimmed, "\":"); i >= 0 && strings.HasPrefix(trimmed, "\"") {
			key := trimmed[:i+1]
			rest := trimmed[i+1:]
			fmt.Printf("  %s%s%s\n", indent, col(key, CY), col(rest, W))
		} else {
			fmt.Printf("  %s%s\n", indent, col(trimmed, W))
		}
	}
}

func offsetToLineCol(b []byte, off int) (int, int) {
	line, colm := 1, 1
	for i := 0; i < off && i < len(b); i++ {
		if b[i] == '\n' {
			line++
			colm = 1
		} else {
			colm++
		}
	}
	return line, colm
}

// validate parses raw JSON and returns (type, depth, nodes) or a positioned error.
func validate(raw []byte) (string, int, int, error) {
	var v interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&v); err != nil {
		if se, ok := err.(*json.SyntaxError); ok {
			line, colm := offsetToLineCol(raw, int(se.Offset))
			return "", 0, 0, fmt.Errorf("line %d col %d (byte %d): %s", line, colm, se.Offset, se.Error())
		}
		return "", 0, 0, err
	}
	return typeName(v), depth(v), countNodes(v), nil
}

func navigate(v interface{}, path string) (interface{}, error) {
	path = strings.TrimPrefix(strings.TrimSpace(path), ".")
	if path == "" {
		return v, nil
	}
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")
	parts := strings.Split(path, ".")
	cur := v
	for _, p := range parts {
		if p == "" {
			continue
		}
		switch node := cur.(type) {
		case map[string]interface{}:
			nv, ok := node[p]
			if !ok {
				return nil, fmt.Errorf("key %q not found", p)
			}
			cur = nv
		case []interface{}:
			idx, err := strconv.Atoi(p)
			if err != nil {
				return nil, fmt.Errorf("expected array index, got %q", p)
			}
			if idx < 0 || idx >= len(node) {
				return nil, fmt.Errorf("index %d out of range (len %d)", idx, len(node))
			}
			cur = node[idx]
		default:
			return nil, fmt.Errorf("cannot descend into %s at %q", typeName(cur), p)
		}
	}
	return cur, nil
}

func typeName(v interface{}) string {
	switch v.(type) {
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	case nil:
		return "null"
	}
	return "unknown"
}

func depth(v interface{}) int {
	switch node := v.(type) {
	case map[string]interface{}:
		m := 0
		for _, c := range node {
			if d := depth(c); d > m {
				m = d
			}
		}
		return m + 1
	case []interface{}:
		m := 0
		for _, c := range node {
			if d := depth(c); d > m {
				m = d
			}
		}
		return m + 1
	}
	return 1
}

func countNodes(v interface{}) int {
	switch node := v.(type) {
	case map[string]interface{}:
		n := 1
		for _, c := range node {
			n += countNodes(c)
		}
		return n
	case []interface{}:
		n := 1
		for _, c := range node {
			n += countNodes(c)
		}
		return n
	}
	return 1
}

func tallyTypes(v interface{}, tc map[string]int) {
	tc[typeName(v)]++
	switch node := v.(type) {
	case map[string]interface{}:
		for _, c := range node {
			tallyTypes(c, tc)
		}
	case []interface{}:
		for _, c := range node {
			tallyTypes(c, tc)
		}
	}
}
