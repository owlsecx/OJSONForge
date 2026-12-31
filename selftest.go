package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Self-test — checks the parsing / navigation / profiling engine.
// ---------------------------------------------------------------------------

func runSelfTest() int {
	banner()
	header("Self-Test — JSON engine")
	pass, fail := 0, 0
	check := func(name string, cond bool) {
		if cond {
			pass++
			fmt.Println("  " + col("[✔] ", GRN) + col(name, W))
		} else {
			fail++
			fmt.Println("  " + col("[✘] ", R) + col(name, W))
		}
	}

	doc := `{"a":1,"b":[10,20,30],"c":{"d":"x","e":[{"f":true}]},"g":null}`
	var v interface{}
	errU := json.Unmarshal([]byte(doc), &v)
	check("parse sample document", errU == nil)

	// typeName.
	check("typeName object", typeName(v) == "object")
	check("typeName array", typeName([]interface{}{}) == "array")
	check("typeName number", typeName(float64(3)) == "number")
	check("typeName string", typeName("s") == "string")
	check("typeName bool", typeName(true) == "bool")
	check("typeName null", typeName(nil) == "null")

	// navigate.
	r1, e1 := navigate(v, "b.1")
	check("navigate b.1 = 20", e1 == nil && r1 == float64(20))
	r2, e2 := navigate(v, "c.e[0].f")
	check("navigate c.e[0].f = true (bracket syntax)", e2 == nil && r2 == true)
	r3, e3 := navigate(v, ".a")
	check("navigate leading-dot .a = 1", e3 == nil && r3 == float64(1))
	_, e4 := navigate(v, "b.9")
	check("navigate out-of-range errors", e4 != nil)
	_, e5 := navigate(v, "nope")
	check("navigate missing key errors", e5 != nil)
	_, e6 := navigate(v, "a.x")
	check("navigate into scalar errors", e6 != nil)
	rroot, eroot := navigate(v, "")
	check("navigate empty path = root", eroot == nil && typeName(rroot) == "object")

	// depth / countNodes.
	check("depth of sample = 5", depth(v) == 5)
	check("depth of scalar = 1", depth(float64(1)) == 1)
	check("countNodes includes containers + leaves", countNodes([]interface{}{float64(1), float64(2)}) == 3)

	// validate + error positioning.
	_, _, _, ev := validate([]byte(`{"a":1}`))
	check("validate accepts good JSON", ev == nil)
	_, _, _, eb := validate([]byte("{\n  \"a\": ,\n}"))
	check("validate rejects bad JSON with position", eb != nil && strings.Contains(eb.Error(), "line 2"))

	// offsetToLineCol.
	l, c := offsetToLineCol([]byte("ab\ncd"), 4)
	check("offsetToLineCol maps byte 4 → line 2 col 2", l == 2 && c == 2)

	// tallyTypes.
	tc := map[string]int{}
	tallyTypes(v, tc)
	check("tallyTypes counts 3 numbers (1,10,20,30 incl a)", tc["number"] == 4)
	check("tallyTypes counts 1 null", tc["null"] == 1)
	check("tallyTypes counts 1 bool", tc["bool"] == 1)

	// prettyBytes + Compact round-trip.
	pb := prettyBytes(v)
	var buf bytes.Buffer
	json.Compact(&buf, pb)
	var back interface{}
	json.Unmarshal(buf.Bytes(), &back)
	check("pretty→compact round-trips to equal depth", depth(back) == depth(v))
	check("prettyBytes has no HTML escaping", !bytes.Contains(prettyBytes(map[string]interface{}{"u": "a<b>&c"}), []byte("\\u003c")))

	// v1.1: diff.
	var da, db interface{}
	json.Unmarshal([]byte(`{"a":1,"b":2,"c":[1,2]}`), &da)
	json.Unmarshal([]byte(`{"a":1,"b":3,"c":[1,2,9],"d":true}`), &db)
	var diffs []diffEntry
	diffJSON(da, db, "", &diffs)
	kinds := map[string]int{}
	for _, d := range diffs {
		kinds[d.Kind]++
	}
	check("diff detects a changed scalar (b)", kinds["changed"] >= 1)
	check("diff detects an added key (d)", kinds["added"] >= 1)
	check("diff detects an added array element (c.2)", func() bool {
		for _, d := range diffs {
			if d.Path == "c.2" && d.Kind == "added" {
				return true
			}
		}
		return false
	}())
	var same interface{}
	json.Unmarshal([]byte(`{"a":1}`), &same)
	var none []diffEntry
	diffJSON(same, same, "", &none)
	check("diff of identical docs is empty", len(none) == 0)

	// v1.1: flatten / unflatten round-trip.
	var nested interface{}
	json.Unmarshal([]byte(`{"a":{"b":[10,20]},"c":"x"}`), &nested)
	flat := map[string]interface{}{}
	flatten(nested, "", flat)
	check("flatten yields dotted keys", flat["a.b.0"] == float64(10) && flat["c"] == "x")
	rebuilt := unflatten(flat)
	rb1 := prettyBytes(rebuilt)
	rb2 := prettyBytes(nested)
	check("unflatten(flatten(x)) == x", string(rb1) == string(rb2))

	// v1.1: schema inference.
	var doc2 interface{}
	json.Unmarshal([]byte(`{"id":1,"tags":["a","b"],"ok":true}`), &doc2)
	sc := inferSchema(doc2).(map[string]interface{})
	check("schema maps number field", sc["id"] == "number")
	check("schema maps homogeneous array", fmt.Sprintf("%v", sc["tags"]) == "[string]")

	// v1.1: JSONL.
	recs, bad, errJL := parseJSONL([]byte("{\"a\":1}\n{\"b\":2}\n\n{\"c\":3}\n"))
	check("parseJSONL reads 3 records skipping blanks", errJL == nil && len(recs) == 3 && bad == 0)
	_, badLine, errBad := parseJSONL([]byte("{\"a\":1}\n{bad}\n"))
	check("parseJSONL reports the bad line number", errBad != nil && badLine == 2)

	fmt.Println()
	if fail == 0 {
		okMsg(fmt.Sprintf("all %d self-tests passed", pass))
		return 0
	}
	errMsg(fmt.Sprintf("%d passed, %d FAILED", pass, fail))
	return 1
}
