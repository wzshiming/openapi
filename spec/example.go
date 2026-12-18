package spec

// example An object grouping an internal or external example value with basic summary and description metadata.
type example struct {

	// Short description for the example.
	Summary string `json:"summary,omitempty"`

	// Long description for the example.
	// CommonMark syntax MAY be used for rich text representation.
	Description string `json:"description,omitempty"`

	// An example of the data structure that MUST be valid according to the relevant Schema Object.
	// If this field is present, value MUST be absent.
	// OpenAPI 3.2+.
	DataValue Any `json:"dataValue,omitempty"`

	// An example of the serialized form of the value, including encoding and escaping.
	// If this field is present, value and externalValue MUST be absent.
	// OpenAPI 3.2+.
	SerializedValue string `json:"serializedValue,omitempty"`

	// A URI that identifies the serialized example in a separate document.
	// This provides the capability to reference examples that cannot easily be included in JSON or YAML documents.
	// If this field is present, serializedValue and value MUST be absent.
	ExternalValue string `json:"externalValue,omitempty"`

	// Embedded literal example.
	// The value field and externalValue field are mutually exclusive.
	// To represent examples of media types that cannot naturally represented in JSON or YAML, use a string value to contain the example, escaping where necessary.
	// Deprecated for non-JSON serialization targets since OpenAPI 3.2: use dataValue and/or serializedValue instead.
	Value Any `json:"value,omitempty"`
}
