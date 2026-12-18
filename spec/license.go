package spec

// License information for the exposed API.
type License struct {

	// REQUIRED.
	// The license name used for the API.
	Name string `json:"name"`

	// An SPDX license expression for the API.
	// The identifier field is mutually exclusive of the url field.
	// OpenAPI 3.1+.
	Identifier string `json:"identifier,omitempty"`

	// A URL to the license used for the API.
	// MUST be in the format of a URL.
	// The url field is mutually exclusive of the identifier field.
	URL string `json:"url,omitempty"`
}
