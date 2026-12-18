package util

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/wzshiming/openapi/spec"
)

func TestMarshalYAML(t *testing.T) {
	api := &spec.OpenAPI{
		OpenAPI: spec.Version32,
		Info:    &spec.Info{Title: "T", Version: "1"},
	}
	out, err := Marshal(api, YAML)
	if err != nil {
		t.Fatal(err)
	}
	want := "openapi: 3.2.0\ninfo:\n  title: T\n  version: \"1\"\n"
	if string(out) != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestYAML2JSON(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		json string
	}{
		{"timestamp", "date: 2006-01-02\ntime: 2006-01-02T15:04:05+08:00\n", `{"date":"2006-01-02","time":"2006-01-02T15:04:05+08:00"}`},
		{"non-string keys", "200: OK\n1.5: x\n", `{"1.5":"x","200":"OK"}`},
		{"merge key", "a: &a {x: 1}\nb:\n  <<: *a\n  y: 2\n", `{"a":{"x":1},"b":{"x":1,"y":2}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := YAML2JSON([]byte(c.yaml))
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			err = json.Compact(&buf, out)
			if err != nil {
				t.Fatal(err)
			}
			if buf.String() != c.json {
				t.Fatalf("got %s, want %s", buf.String(), c.json)
			}
		})
	}
}

func TestJSON2YAML(t *testing.T) {
	in := `{"b":{"list":["x","1"],"text":"line 1\nline 2"},"a":"200"}`
	want := "b:\n  list:\n  - x\n  - \"1\"\n  text: |-\n    line 1\n    line 2\na: \"200\"\n"
	out, err := JSON2YAML([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestMerge(t *testing.T) {
	root := &spec.OpenAPI{}
	Merge(root, &spec.OpenAPI{})
	Merge(root, nil)

	op := &spec.Operation{Summary: "query"}
	added := &spec.OpenAPI{
		Paths: spec.Paths{"/a": {Query: op}},
		Webhooks: map[string]*spec.PathItem{
			"hook": {Post: op},
		},
		Components: &spec.Components{
			Schemas:   map[string]*spec.Schema{"S": spec.StringProperty()},
			PathItems: map[string]*spec.PathItem{"P": {}},
		},
	}
	Merge(root, added)
	if root.Paths["/a"].Query != op || root.Webhooks["hook"].Post != op || root.Components == nil {
		t.Fatalf("not merged: %+v", root)
	}

	root = &spec.OpenAPI{
		Paths:      spec.Paths{"/a": {AdditionalOperations: map[string]*spec.Operation{"COPY": op}}},
		Components: &spec.Components{},
	}
	other := &spec.Operation{}
	Merge(root, &spec.OpenAPI{
		Paths: spec.Paths{"/a": {
			Query:                other,
			AdditionalOperations: map[string]*spec.Operation{"COPY": other, "MOVE": other},
		}},
		Components: added.Components,
	})
	a := root.Paths["/a"]
	if a.Query != other || a.AdditionalOperations["COPY"] != op || a.AdditionalOperations["MOVE"] != other {
		t.Fatalf("operations not merged: %+v", a)
	}
	if root.Components.Schemas["S"] == nil || root.Components.PathItems["P"] == nil {
		t.Fatalf("components not merged: %+v", root.Components)
	}

	out, err := Marshal(root, JSON)
	if err != nil || !bytes.Contains(out, []byte(`"pathItems"`)) {
		t.Fatalf("%v %s", err, out)
	}
}
