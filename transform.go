package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// flatten turns a nested document into dotted-key → scalar pairs.
func flatten(v interface{}, path string, out map[string]interface{}) {
	switch node := v.(type) {
	case map[string]interface{}:
		if len(node) == 0 {
			out[path] = map[string]interface{}{}
			return
		}
		for k, c := range node {
			flatten(c, joinPath(path, k), out)
		}
	case []interface{}:
		if len(node) == 0 {
			out[path] = []interface{}{}
			return
		}
		for i, c := range node {
			flatten(c, joinPath(path, strconv.Itoa(i)), out)
		}
	default:
		out[path] = v
	}
}

// unflatten rebuilds a nested document from dotted-key pairs. Numeric segments
// become array indices.
func unflatten(flat map[string]interface{}) interface{} {
	var root interface{}
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		root = setPath(root, strings.Split(k, "."), flat[k])
	}
	if root == nil {
		root = map[string]interface{}{}
	}
	return root
}

func isIndex(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0
}

func setPath(cur interface{}, segs []string, val interface{}) interface{} {
	if len(segs) == 0 {
		return val
	}
	seg := segs[0]
	m, isMap := cur.(map[string]interface{})
	arr, isArr := cur.([]interface{})
	if idx, ok := isIndex(seg); ok && !isMap && idx <= len(arr)+100000 {
		for len(arr) <= idx {
			arr = append(arr, nil)
		}
		arr[idx] = setPath(arr[idx], segs[1:], val)
		return arr
	}
	if m == nil {
		m = map[string]interface{}{}
	}
	if isArr { // numbers so far, now a name: it was an object
		for i, c := range arr {
			if c != nil {
				m[strconv.Itoa(i)] = c
			}
		}
	}
	m[seg] = setPath(m[seg], segs[1:], val)
	return m
}

// inferSchema produces a compact type sketch of a document.
func inferSchema(v interface{}) interface{} {
	switch node := v.(type) {
	case map[string]interface{}:
		out := map[string]interface{}{}
		for k, c := range node {
			out[k] = inferSchema(c)
		}
		return out
	case []interface{}:
		if len(node) == 0 {
			return []interface{}{"any"}
		}
		// merge element schemas; if homogeneous, one entry, else list distinct.
		seen := map[string]interface{}{}
		var order []string
		for _, c := range node {
			sc := inferSchema(c)
			b, _ := json.Marshal(sc)
			if _, ok := seen[string(b)]; !ok {
				seen[string(b)] = sc
				order = append(order, string(b))
			}
		}
		if len(order) == 1 {
			return []interface{}{seen[order[0]]}
		}
		var arr []interface{}
		for _, k := range order {
			arr = append(arr, seen[k])
		}
		return arr
	default:
		return typeName(v)
	}
}

// parseJSONL decodes newline-delimited JSON; returns records and the first error.
func parseJSONL(raw []byte) ([]interface{}, int, error) {
	var recs []interface{}
	lineNo := 0
	for _, ln := range strings.Split(string(raw), "\n") {
		s := strings.TrimSpace(ln)
		lineNo++
		if s == "" {
			continue
		}
		v, err := decodeJSON([]byte(s))
		if err != nil {
			return recs, lineNo, fmt.Errorf("line %d: %s", lineNo, strings.TrimPrefix(regexp.MustCompile(`^line 1 (col \d+)(?: \(byte \d+\))?`).ReplaceAllString(err.Error(), "$1"), "line 1: "))
		}
		recs = append(recs, v)
	}
	return recs, 0, nil
}
