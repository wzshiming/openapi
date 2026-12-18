package util

import (
	"bytes"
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
