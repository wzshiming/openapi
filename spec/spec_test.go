package spec_test

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wzshiming/openapi/spec"
	"github.com/wzshiming/openapi/util"
)

// TestTestdata parses every document in testdata and checks that encoding it again
// keeps every field of the source document and is stable across round trips.
func TestTestdata(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	for _, file := range files {
		file := file
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := ioutil.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var api spec.OpenAPI
			err = util.Unmarshal(src, &api)
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(api)
			if err != nil {
				t.Fatal(err)
			}

			srcJSON, err := util.YAML2JSON(src)
			if err != nil {
				t.Fatal(err)
			}
			var want, got interface{}
			mustUnmarshal(t, srcJSON, &want)
			mustUnmarshal(t, out, &got)
			for _, diff := range missing("", want, got) {
				t.Error(diff)
			}

			var again spec.OpenAPI
			mustUnmarshal(t, out, &again)
			out2, err := json.Marshal(again)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != string(out2) {
				t.Errorf("round trip is not stable:\n%s\n%s", out, out2)
			}
		})
	}
}

func mustUnmarshal(t *testing.T, data []byte, v interface{}) {
	t.Helper()
	err := json.Unmarshal(data, v)
	if err != nil {
		t.Fatalf("%v: %s", err, data)
	}
}

// missing reports every value of want that is not in got.
// got may have additional keys, and may omit false booleans and empty objects or arrays, which are defaults.
func missing(path string, want, got interface{}) []string {
	switch w := want.(type) {
	case map[string]interface{}:
		g, ok := got.(map[string]interface{})
		if !ok {
			if len(w) == 0 && got == nil {
				return nil
			}
			return []string{fmt.Sprintf("%s: want %v, got %v", path, want, got)}
		}
		var diffs []string
		for k, v := range w {
			gv, ok := g[k]
			if !ok {
				if isDefault(v) {
					continue
				}
				diffs = append(diffs, fmt.Sprintf("%s/%s: missing, want %v", path, k, v))
				continue
			}
			diffs = append(diffs, missing(path+"/"+k, v, gv)...)
		}
		return diffs
	case []interface{}:
		g, ok := got.([]interface{})
		if !ok || len(g) != len(w) {
			if len(w) == 0 && got == nil {
				return nil
			}
			return []string{fmt.Sprintf("%s: want %v, got %v", path, want, got)}
		}
		var diffs []string
		for i := range w {
			diffs = append(diffs, missing(fmt.Sprintf("%s/%d", path, i), w[i], g[i])...)
		}
		return diffs
	default:
		if !reflect.DeepEqual(want, got) {
			return []string{fmt.Sprintf("%s: want %#v, got %#v", path, want, got)}
		}
		return nil
	}
}

func isDefault(v interface{}) bool {
	switch v := v.(type) {
	case bool:
		return !v
	case map[string]interface{}:
		return len(v) == 0
	case []interface{}:
		return len(v) == 0
	}
	return false
}

func TestSchemaJSON(t *testing.T) {
	cases := []struct {
		name   string
		schema *spec.Schema
		json   string
	}{
		{"true", spec.TrueSchema(), `true`},
		{"false", spec.FalseSchema(), `false`},
		{"type", spec.StringProperty(), `{"type":"string"}`},
		{"types", spec.StringProperty().WithTypes(spec.TypeString, spec.TypeNull), `{"type":["string","null"]}`},
		{"nullable 3.0", func() *spec.Schema { s := spec.StringProperty(); s.Nullable = true; return s }(), `{"type":"string","nullable":true}`},
		{"exclusive 3.0", spec.Int32Property().WithMaximum(10, true).WithMinimum(1, false), `{"type":"integer","exclusiveMaximum":true,"maximum":10,"minimum":1,"format":"int32"}`},
		{"exclusive 3.1", spec.Int32Property().WithExclusiveMaximum(10).WithExclusiveMinimum(0), `{"type":"integer","exclusiveMaximum":10,"exclusiveMinimum":0,"format":"int32"}`},
		{"const", (&spec.Schema{}).WithConst(spec.NewAny(nil)), `{"const":null}`},
		{"ref", spec.RefSchemas("Pet"), `{"$ref":"#/components/schemas/Pet"}`},
		{"ref with siblings", spec.RefSchemas("Pet").WithDescription("A pet"), `{"$ref":"#/components/schemas/Pet","description":"A pet"}`},
		{"additionalProperties false", func() *spec.Schema { s := spec.MapProperty(spec.FalseSchema()); return s }(), `{"type":"object","additionalProperties":false}`},
		{"date", spec.DateProperty(), `{"type":"string","example":"2006-01-02","format":"date"}`},
		{"date-time", spec.DateTimeProperty(), `{"type":"string","example":"2006-01-02T15:04:05+08:00","format":"date-time"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := json.Marshal(c.schema)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.json {
				t.Fatalf("marshal:\n got %s\nwant %s", out, c.json)
			}
			var s spec.Schema
			mustUnmarshal(t, out, &s)
			again, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			if string(again) != c.json {
				t.Fatalf("round trip:\n got %s\nwant %s", again, c.json)
			}
		})
	}
}

func TestSchemaUnmarshal(t *testing.T) {
	var s spec.Schema
	mustUnmarshal(t, []byte(`{
		"$ref": "#/components/schemas/Pet",
		"description": "A pet",
		"type": ["object", "null"],
		"exclusiveMaximum": 5,
		"exclusiveMinimum": true,
		"additionalProperties": false,
		"items": true
	}`), &s)
	if s.Ref != "Pet" || s.Components != "#/components/schemas/" {
		t.Errorf("ref: %q %q", s.Components, s.Ref)
	}
	if s.Description != "A pet" || s.RefDescription != "" {
		t.Errorf("description %q, ref description %q", s.Description, s.RefDescription)
	}
	if s.Type != "" || !reflect.DeepEqual(s.Types, []string{"object", "null"}) {
		t.Errorf("type %q, types %v", s.Type, s.Types)
	}
	if s.ExclusiveMaximumValue == nil || *s.ExclusiveMaximumValue != 5 || s.ExclusiveMaximum {
		t.Errorf("exclusiveMaximum %v %v", s.ExclusiveMaximum, s.ExclusiveMaximumValue)
	}
	if !s.ExclusiveMinimum || s.ExclusiveMinimumValue != nil {
		t.Errorf("exclusiveMinimum %v %v", s.ExclusiveMinimum, s.ExclusiveMinimumValue)
	}
	if s.AdditionalProperties == nil || s.AdditionalProperties.Boolean == nil || *s.AdditionalProperties.Boolean {
		t.Errorf("additionalProperties %+v", s.AdditionalProperties)
	}
	if s.Items == nil || s.Items.Boolean == nil || !*s.Items.Boolean {
		t.Errorf("items %+v", s.Items)
	}
}

func TestReferenceObject(t *testing.T) {
	in := `{"$ref":"#/components/responses/NotFound","summary":"Not found","description":"The pet was not found"}`
	var r spec.Response
	mustUnmarshal(t, []byte(in), &r)
	if r.Ref != "NotFound" || r.RefSummary != "Not found" || r.RefDescription != "The pet was not found" {
		t.Fatalf("got %+v", r.Refable)
	}
	if r.Description != "" {
		t.Errorf("response description should be empty, got %q", r.Description)
	}
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Errorf("got %s, want %s", out, in)
	}

	var plain spec.Response
	mustUnmarshal(t, []byte(`{"description":"OK"}`), &plain)
	if plain.Ref != "" || plain.RefDescription != "" || plain.Description != "OK" {
		t.Errorf("got %+v", plain)
	}
}

func TestOAuth2Helpers(t *testing.T) {
	for name, ss := range map[string]*spec.SecurityScheme{
		"implicit":            spec.OAuth2Implicit("https://example.com/auth"),
		"password":            spec.OAuth2Password("https://example.com/token"),
		"authorizationCode":   spec.OAuth2AuthorizationCode("https://example.com/token"),
		"clientCredentials":   spec.OAuth2ClientCredentials("", "https://example.com/token"),
		"deviceAuthorization": spec.OAuth2DeviceAuthorization("https://example.com/device", "https://example.com/token"),
	} {
		out, err := json.Marshal(ss)
		if err != nil {
			t.Fatal(err)
		}
		var v struct {
			Flows map[string]map[string]interface{} `json:"flows"`
		}
		mustUnmarshal(t, out, &v)
		flow, ok := v.Flows[name]
		if !ok {
			t.Errorf("%s: missing flow in %s", name, out)
			continue
		}
		if _, ok := flow["scopes"]; !ok {
			t.Errorf("%s: missing scopes in %s", name, out)
		}
	}
}
