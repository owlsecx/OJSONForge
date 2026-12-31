package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
)

// ---------------------------------------------------------------------------
// Decoding without loss: numbers keep every digit, nothing may follow the value
// ---------------------------------------------------------------------------

// decodeJSON reads exactly one JSON value; numbers stay as they are written.
func decodeJSON(raw []byte) (interface{}, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		if se, ok := err.(*json.SyntaxError); ok {
			line, colm := offsetToLineCol(raw, int(se.Offset)-1)
			return nil, fmt.Errorf("line %d col %d (byte %d): %s", line, colm, se.Offset, se.Error())
		}
		if err == io.EOF {
			return nil, fmt.Errorf("the input is empty")
		}
		if err == io.ErrUnexpectedEOF {
			line, colm := offsetToLineCol(raw, len(raw))
			return nil, fmt.Errorf("line %d col %d: the input ends too early", line, colm)
		}
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		line, colm := offsetToLineCol(raw, int(dec.InputOffset()))
		return nil, fmt.Errorf("line %d col %d: something follows the JSON value", line, colm)
	}
	return v, nil
}

// indentJSON pretty-prints the text itself: order of the keys, digits of the
// numbers and repeated keys stay as they are.
func indentJSON(raw []byte) ([]byte, error) {
	if _, err := decodeJSON(raw); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(raw), "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// repeatedKeys lists the keys that stand more than once in the same object;
// most readers silently keep only the last value.
func repeatedKeys(raw []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out []string
	var walk func(path string) error
	walk = func(path string) error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return err
				}
				key, _ := k.(string)
				p := joinPath(path, key)
				if seen[key] {
					out = append(out, p)
				}
				seen[key] = true
				if err := walk(p); err != nil {
					return err
				}
			}
			_, err = dec.Token()
		case json.Delim('['):
			for i := 0; dec.More(); i++ {
				if err := walk(joinPath(path, strconv.Itoa(i))); err != nil {
					return err
				}
			}
			_, err = dec.Token()
		}
		return err
	}
	walk("")
	return out
}
