package main

import (
	"encoding/json"
	"sort"
	"strconv"
)

// ---------------------------------------------------------------------------
// v1.1 — diff, flatten/unflatten, schema inference, JSONL
// ---------------------------------------------------------------------------

// diffEntry is one change between two documents at a given path.
type diffEntry struct {
	Path string
	Kind string // added | removed | changed | type
	Old  string
	New  string
}

func scalarStr(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(t, 'g', -1, 64)
	case json.Number:
		return t.String()
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func joinPath(base, key string) string {
	if base == "" {
		return key
	}
	return base + "." + key
}

// diffJSON walks two decoded documents and reports structural differences.
func diffJSON(a, b interface{}, path string, out *[]diffEntry) {
	ta, tb := typeName(a), typeName(b)
	if ta != tb {
		*out = append(*out, diffEntry{path, "type", ta, tb})
		return
	}
	switch na := a.(type) {
	case map[string]interface{}:
		nb := b.(map[string]interface{})
		keys := map[string]bool{}
		for k := range na {
			keys[k] = true
		}
		for k := range nb {
			keys[k] = true
		}
		var ks []string
		for k := range keys {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			va, oka := na[k]
			vb, okb := nb[k]
			p := joinPath(path, k)
			switch {
			case oka && !okb:
				*out = append(*out, diffEntry{p, "removed", scalarStr(va), ""})
			case !oka && okb:
				*out = append(*out, diffEntry{p, "added", "", scalarStr(vb)})
			default:
				diffJSON(va, vb, p, out)
			}
		}
	case []interface{}:
		nb := b.([]interface{})
		max := len(na)
		if len(nb) > max {
			max = len(nb)
		}
		for i := 0; i < max; i++ {
			p := joinPath(path, strconv.Itoa(i))
			switch {
			case i >= len(na):
				*out = append(*out, diffEntry{p, "added", "", scalarStr(nb[i])})
			case i >= len(nb):
				*out = append(*out, diffEntry{p, "removed", scalarStr(na[i]), ""})
			default:
				diffJSON(na[i], nb[i], p, out)
			}
		}
	default:
		if scalarStr(a) != scalarStr(b) {
			*out = append(*out, diffEntry{path, "changed", scalarStr(a), scalarStr(b)})
		}
	}
}
