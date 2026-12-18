package spec_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wzshiming/openapi/spec"
)

func mustUnmarshal(t *testing.T, data []byte, v interface{}) {
	t.Helper()
	err := json.Unmarshal(data, v)
	if err != nil {
		t.Fatalf("%v: %s", err, data)
	}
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
