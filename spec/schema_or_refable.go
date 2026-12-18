package spec

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Schema It's the Union type of schema, Refable and boolean schemas.
// Since OpenAPI 3.1 the Schema Object is a JSON Schema, so "$ref" MAY appear alongside other keywords,
// and a schema MAY be the boolean true or false.
type Schema struct {
	Refable
	schema

	// When not nil, this is a boolean schema: true accepts any instance, false accepts none.
	// All other fields are ignored.
	// Allowed for additionalProperties in OpenAPI 3.0 and anywhere a schema is allowed since OpenAPI 3.1.
	Boolean *bool
}

// MarshalJSON returns m as the JSON encoding of schema, Refable or boolean.
func (m Schema) MarshalJSON() ([]byte, error) {
	if m.Boolean != nil {
		return json.Marshal(*m.Boolean)
	}
	data, err := json.Marshal(m.schema)
	if err != nil || m.Ref == "" {
		return data, err
	}
	ref, err := json.Marshal(m.Components + m.Ref)
	if err != nil {
		return nil, err
	}
	buf := bytes.NewBuffer(make([]byte, 0, len(ref)+len(data)+10))
	buf.WriteString(`{"$ref":`)
	buf.Write(ref)
	if len(data) > len("{}") {
		// Keywords next to "$ref" are kept: they are significant since OpenAPI 3.1.
		buf.WriteByte(',')
		buf.Write(data[1:])
	} else {
		buf.WriteByte('}')
	}
	return buf.Bytes(), nil
}

// UnmarshalJSON sets schema, Refable or boolean to data.
func (m *Schema) UnmarshalJSON(data []byte) error {
	if m == nil {
		return errors.New("spec.Schema: UnmarshalJSON on nil pointer")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	*m = Schema{}
	if data[0] == 't' || data[0] == 'f' {
		var b bool
		err := json.Unmarshal(data, &b)
		if err != nil {
			return err
		}
		m.Boolean = &b
		return nil
	}

	// In a Schema Object "$ref" is a JSON Schema keyword, so "summary" and "description"
	// next to it are schema keywords rather than Reference Object overrides.
	ref := ref{}
	err := json.Unmarshal(data, &ref)
	if err != nil {
		return err
	}
	if ref.Ref != "" {
		m.setRef(ref.Ref)
	}
	return json.Unmarshal(data, &m.schema)
}
