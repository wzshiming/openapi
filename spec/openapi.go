package spec

// Versions of the OpenAPI Specification this object model can read and write.
const (
	Version30 = "3.0.4"
	Version31 = "3.1.2"
	Version32 = "3.2.0"
)

// DialectOAS31 is the "OAS dialect schema id" used for Schema Objects when jsonSchemaDialect is not set (OpenAPI 3.1+).
const DialectOAS31 = "https://spec.openapis.org/oas/3.1/dialect/base"

// OpenAPI This is the root document object of the OpenAPI document.
// At least one of the components, paths or webhooks fields MUST be present (OpenAPI 3.1+).
type OpenAPI struct {

	// REQUIRED.
	// This string MUST be the semantic version number of the OpenAPI Specification version that the OpenAPI document uses.
	// The openapi field SHOULD be used by tooling specifications and clients to interpret the OpenAPI document.
	// This is not related to the API info.version string.
	OpenAPI string `json:"openapi,omitempty"`

	// The self-assigned URI of this document, which also serves as its base URI.
	// OpenAPI 3.2+.
	Self string `json:"$self,omitempty"`

	// REQUIRED.
	// Provides metadata about the API.
	// The metadata MAY be used by tooling as required.
	Info *Info `json:"info,omitempty"`

	// The default value for the $schema keyword within Schema Objects contained within this OAS document.
	// This MUST be in the form of a URI.
	// OpenAPI 3.1+.
	JSONSchemaDialect string `json:"jsonSchemaDialect,omitempty"`

	// An array of Server Objects, which provide connectivity information to a target server.
	// If the servers property is not provided, or is an empty array, the default value would be a Server Object with a url value of /.
	Servers []*Server `json:"servers,omitempty"`

	// The available paths and operations for the API.
	// REQUIRED in OpenAPI 3.0, optional since OpenAPI 3.1.
	Paths Paths `json:"paths,omitempty"`

	// The incoming webhooks that MAY be received as part of this API and that the API consumer MAY choose to implement.
	// The key name is a unique string to refer to each webhook,
	// while the (optionally referenced) Path Item Object describes a request that may be initiated by the API provider and the expected responses.
	// OpenAPI 3.1+.
	Webhooks map[string]*PathItem `json:"webhooks,omitempty"`

	// An element to hold various schemas for the specification.
	Components *Components `json:"components,omitempty"`

	// A declaration of which security mechanisms can be used across the API.
	// The list of values includes alternative security requirement objects that can be used.
	// Only one of the security requirement objects need to be satisfied to authorize a request.
	// Individual operations can override this definition.
	Security []map[string]SecurityRequirement `json:"security,omitempty"`

	// A list of tags used by the specification with additional metadata.
	// The order of the tags can be used to reflect on their order by the parsing tools.
	// Not all tags that are used by the Operation Object must be declared.
	// The tags that are not declared MAY be organized randomly or based on the tools' logic.
	// Each tag name in the list MUST be unique.
	Tags []*Tag `json:"tags,omitempty"`

	// Additional external documentation.
	ExternalDocs *ExternalDocumentation `json:"externalDocs,omitempty"`
}
