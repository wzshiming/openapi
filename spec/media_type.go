package spec

// MediaType Each Media Type Object provides schema and examples for the media type identified by its key.
type MediaType struct {

	// Allows for a referenced definition of this media type, usually "#/components/mediaTypes/{name}".
	// When set, the other fields SHOULD be empty.
	// OpenAPI 3.2+.
	Ref string `json:"$ref,omitempty"`

	// The schema defining the content of the request, response, parameter, or header.
	Schema *Schema `json:"schema,omitempty"`

	// A schema describing each item within a sequential media type (such as text/event-stream or application/jsonl).
	// OpenAPI 3.2+.
	ItemSchema *Schema `json:"itemSchema,omitempty"`

	// Any Example of the media type.
	// The example object SHOULD be in the correct format as specified by the media type.
	// The example field is mutually exclusive of the examples field.
	// Furthermore, if referencing a schema which contains an example, the example value SHALL override the example provided by the schema.
	Example Any `json:"example,omitempty"`

	// Examples of the media type. Each example object SHOULD match the media type and specified schema if present.
	// The examples field is mutually exclusive of the example field. Furthermore, if referencing a schema which contains an example, the examples value SHALL override the example provided by the schema.
	Examples map[string]*Example `json:"examples,omitempty"`

	// A map between a property name and its encoding information.
	// The key, being the property name, MUST exist in the schema as a property.
	// The encoding field SHALL only apply when the media type is multipart or application/x-www-form-urlencoded.
	// It is mutually exclusive with prefixEncoding and itemEncoding.
	Encoding map[string]*Encoding `json:"encoding,omitempty"`

	// A positional array of encoding information, applied to the parts of an array-like multipart media type (such as multipart/mixed).
	// OpenAPI 3.2+.
	PrefixEncoding []*Encoding `json:"prefixEncoding,omitempty"`

	// A single encoding applied to all items of an array-like multipart media type that are not covered by prefixEncoding.
	// OpenAPI 3.2+.
	ItemEncoding *Encoding `json:"itemEncoding,omitempty"`
}
