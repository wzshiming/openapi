package spec

import (
	"bytes"
	"encoding/json"
)

// schema The Schema Object allows the definition of input and output data types.
// These types can be objects, but also primitives and arrays.
// In OpenAPI 3.1+ this object is a superset of the JSON Schema Specification Draft 2020-12.
// In OpenAPI 3.0 it was an extended subset of the JSON Schema Specification Wright Draft 00.
// For more information about the properties, see JSON Schema Core and JSON Schema Validation.
// Unless stated otherwise, the property definitions follow the JSON Schema.
type schema struct {

	// Allows sending a null value for the defined schema.
	// Default value is false.
	// OpenAPI 3.0 only: since OpenAPI 3.1 add "null" to Types instead.
	Nullable bool `json:"nullable,omitempty"`

	// Adds support for polymorphism.
	// The discriminator is an object name that is used to differentiate between other schemas which may satisfy the payload description.
	// See Composition and Inheritance for more details.
	Discriminator *Discriminator `json:"discriminator,omitempty"`

	// Relevant only for Schema "properties" definitions.
	// Declares the property as "read only".
	// This means that it MAY be sent as part of a response but SHOULD NOT be sent as part of the request.
	// If the property is marked as readOnly being true and is in the required list, the required will take effect on the response only.
	// A property MUST NOT be marked as both readOnly and writeOnly being true.
	// Default value is false.
	ReadOnly bool `json:"readOnly,omitempty"`

	// Relevant only for Schema "properties" definitions.
	// Declares the property as "write only".
	// Therefore, it MAY be sent as part of a request but SHOULD NOT be sent as part of the response.
	// If the property is marked as writeOnly being true and is in the required list, the required will take effect on the request only.
	// A property MUST NOT be marked as both readOnly and writeOnly being true.
	// Default value is false.
	WriteOnly bool `json:"writeOnly,omitempty"`

	// This MAY be used only on properties schemas.
	// It has no effect on root schemas.
	// Adds additional metadata to describe the XML representation of this property.
	XML *XML `json:"xml,omitempty"`

	// Additional external documentation for this schema.
	ExternalDocs *ExternalDocumentation `json:"externalDocs,omitempty"`

	// Any	A free-form property to include an example of an instance for this schema.
	// To represent examples that cannot be naturally represented in JSON or YAML, a string value can be used to contain the example with escaping where necessary.
	// Deprecated since OpenAPI 3.1: use Examples instead.
	Example Any `json:"example,omitempty"`

	// Specifies that a schema is deprecated and SHOULD be transitioned out of usage.
	// Default value is false.
	Deprecated bool `json:"deprecated,omitempty"`

	// The following properties are JSON Schema Core keywords (OpenAPI 3.1+).

	// The "$schema" keyword: the dialect (meta-schema URI) of this schema.
	Dialect string `json:"$schema,omitempty"`

	// The "$id" keyword: the canonical URI of this schema resource.
	ID string `json:"$id,omitempty"`

	// The "$anchor" keyword: a plain-name fragment identifier for this schema.
	Anchor string `json:"$anchor,omitempty"`

	// The "$dynamicRef" keyword: a dynamic reference to a schema with a matching $dynamicAnchor.
	DynamicRef string `json:"$dynamicRef,omitempty"`

	// The "$dynamicAnchor" keyword: a dynamic anchor for this schema.
	DynamicAnchor string `json:"$dynamicAnchor,omitempty"`

	// The "$vocabulary" keyword, only used in meta-schemas.
	Vocabulary map[string]bool `json:"$vocabulary,omitempty"`

	// The "$comment" keyword: comments for maintainers of the schema.
	Comment string `json:"$comment,omitempty"`

	// The "$defs" keyword: re-usable schemas local to this schema.
	Defs map[string]*Schema `json:"$defs,omitempty"`

	// The following properties are taken directly from the JSON Schema definition and follow the same specifications:

	Title string `json:"title,omitempty"`

	// Numbers
	MultipleOf *float64 `json:"multipleOf,omitempty"`
	Maximum    *float64 `json:"maximum,omitempty"`

	// OpenAPI 3.0: when true, Maximum is exclusive.
	// Serialized as "exclusiveMaximum": true unless ExclusiveMaximumValue is set.
	ExclusiveMaximum bool `json:"-"`

	// OpenAPI 3.1+: the exclusive maximum value.
	// Serialized as "exclusiveMaximum": <number>, and takes precedence over ExclusiveMaximum.
	ExclusiveMaximumValue *float64 `json:"-"`

	Minimum *float64 `json:"minimum,omitempty"`

	// OpenAPI 3.0: when true, Minimum is exclusive.
	// Serialized as "exclusiveMinimum": true unless ExclusiveMinimumValue is set.
	ExclusiveMinimum bool `json:"-"`

	// OpenAPI 3.1+: the exclusive minimum value.
	// Serialized as "exclusiveMinimum": <number>, and takes precedence over ExclusiveMinimum.
	ExclusiveMinimumValue *float64 `json:"-"`

	// Strings
	MaxLength *int64 `json:"maxLength,omitempty"`
	MinLength *int64 `json:"minLength,omitempty"`
	Pattern   string `json:"pattern,omitempty"`

	// Arrays
	MaxItems    *int64 `json:"maxItems,omitempty"`
	MinItems    *int64 `json:"minItems,omitempty"`
	UniqueItems bool   `json:"uniqueItems,omitempty"`
	MaxContains *int64 `json:"maxContains,omitempty"` // OpenAPI 3.1+.
	MinContains *int64 `json:"minContains,omitempty"` // OpenAPI 3.1+.

	// Objects
	MaxProperties     *int64              `json:"maxProperties,omitempty"`
	MinProperties     *int64              `json:"minProperties,omitempty"`
	Required          []string            `json:"required,omitempty"`
	DependentRequired map[string][]string `json:"dependentRequired,omitempty"` // OpenAPI 3.1+.

	// All
	Enum  []Any `json:"enum,omitempty"`
	Const Any   `json:"const,omitempty"` // OpenAPI 3.1+.

	// The type of the instance.
	// Serialized as "type": <string> unless Types is set.
	Type string `json:"-"`

	// OpenAPI 3.1+: a list of types, e.g. ["string", "null"].
	// Serialized as "type": [<string>...], and takes precedence over Type.
	Types []string `json:"-"`

	// Inline or referenced schemas; since OpenAPI 3.1 these may be any JSON Schema.
	AllOf []*Schema `json:"allOf,omitempty"`
	OneOf []*Schema `json:"oneOf,omitempty"`
	AnyOf []*Schema `json:"anyOf,omitempty"`
	Not   *Schema   `json:"not,omitempty"`

	// Conditional subschemas (OpenAPI 3.1+).
	If               *Schema            `json:"if,omitempty"`
	Then             *Schema            `json:"then,omitempty"`
	Else             *Schema            `json:"else,omitempty"`
	DependentSchemas map[string]*Schema `json:"dependentSchemas,omitempty"`

	// Validates the leading items of an array by position (OpenAPI 3.1+).
	PrefixItems []*Schema `json:"prefixItems,omitempty"`

	// Value MUST be an object and not an array.
	// In OpenAPI 3.0 items MUST be present if the type is array.
	// Since OpenAPI 3.1 it applies to the items not covered by PrefixItems.
	Items *Schema `json:"items,omitempty"`

	// At least one array item must be valid against this schema (OpenAPI 3.1+).
	Contains *Schema `json:"contains,omitempty"`

	// Property definitions.
	Properties map[string]*Schema `json:"properties,omitempty"`

	// Property definitions matched by regular expression (OpenAPI 3.1+).
	PatternProperties map[string]*Schema `json:"patternProperties,omitempty"`

	// Value can be boolean or object (see Schema.Boolean).
	AdditionalProperties *Schema `json:"additionalProperties,omitempty"`

	// Schema that all property names must be valid against (OpenAPI 3.1+).
	PropertyNames *Schema `json:"propertyNames,omitempty"`

	// Applies to array items / object properties not evaluated by other keywords (OpenAPI 3.1+).
	UnevaluatedItems      *Schema `json:"unevaluatedItems,omitempty"`
	UnevaluatedProperties *Schema `json:"unevaluatedProperties,omitempty"`

	// CommonMark syntax MAY be used for rich text representation.
	Description string `json:"description,omitempty"`

	// See Data Type Formats for further details.
	// While relying on JSON Schema's defined formats, the OAS offers a few additional predefined formats.
	Format string `json:"format,omitempty"`

	// The default value represents what would be assumed by the consumer of the input as the value of the schema if one is not provided.
	// Unlike JSON Schema, the value MUST conform to the defined type for the Schema Object defined at the same level.
	// For example, if type is string, then default can be "foo" but cannot be 1.
	Default Any `json:"default,omitempty"`

	// Example instances for this schema (OpenAPI 3.1+).
	Examples []Any `json:"examples,omitempty"`

	// Describes the encoding and media type of string content (OpenAPI 3.1+).
	ContentEncoding  string  `json:"contentEncoding,omitempty"`
	ContentMediaType string  `json:"contentMediaType,omitempty"`
	ContentSchema    *Schema `json:"contentSchema,omitempty"`
}

// schemaAlias has the fields of schema but none of its methods.
type schemaAlias schema

// MarshalJSON returns m as the JSON encoding of m.
// "type", "exclusiveMaximum" and "exclusiveMinimum" are written in the
// OpenAPI 3.0 or 3.1+ form depending on which fields are set.
func (m schema) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type             interface{} `json:"type,omitempty"`
		ExclusiveMaximum interface{} `json:"exclusiveMaximum,omitempty"`
		ExclusiveMinimum interface{} `json:"exclusiveMinimum,omitempty"`
		schemaAlias
	}{
		Type:             marshalType(m.Type, m.Types),
		ExclusiveMaximum: marshalExclusive(m.ExclusiveMaximum, m.ExclusiveMaximumValue),
		ExclusiveMinimum: marshalExclusive(m.ExclusiveMinimum, m.ExclusiveMinimumValue),
		schemaAlias:      schemaAlias(m),
	})
}

// UnmarshalJSON sets *m to a copy of data.
// It accepts both the OpenAPI 3.0 and 3.1+ forms of "type", "exclusiveMaximum" and "exclusiveMinimum".
func (m *schema) UnmarshalJSON(data []byte) error {
	var v struct {
		Type             json.RawMessage `json:"type"`
		ExclusiveMaximum json.RawMessage `json:"exclusiveMaximum"`
		ExclusiveMinimum json.RawMessage `json:"exclusiveMinimum"`
		schemaAlias
	}
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}
	*m = schema(v.schemaAlias)
	err = unmarshalType(v.Type, &m.Type, &m.Types)
	if err != nil {
		return err
	}
	err = unmarshalExclusive(v.ExclusiveMaximum, &m.ExclusiveMaximum, &m.ExclusiveMaximumValue)
	if err != nil {
		return err
	}
	return unmarshalExclusive(v.ExclusiveMinimum, &m.ExclusiveMinimum, &m.ExclusiveMinimumValue)
}

func marshalType(typ string, types []string) interface{} {
	if len(types) != 0 {
		return types
	}
	if typ != "" {
		return typ
	}
	return nil
}

func unmarshalType(data json.RawMessage, typ *string, types *[]string) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	if data[0] == '[' {
		return json.Unmarshal(data, types)
	}
	return json.Unmarshal(data, typ)
}

func marshalExclusive(exclusive bool, value *float64) interface{} {
	if value != nil {
		return *value
	}
	if exclusive {
		return true
	}
	return nil
}

func unmarshalExclusive(data json.RawMessage, exclusive *bool, value **float64) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	if data[0] == 't' || data[0] == 'f' {
		return json.Unmarshal(data, exclusive)
	}
	return json.Unmarshal(data, value)
}
