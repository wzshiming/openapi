package spec

// Valid values for the type of a security scheme.
const (
	SecurityHTTP          = "http"
	SecurityAPIKey        = "apiKey"
	SecurityMutualTLS     = "mutualTLS" // OpenAPI 3.1+.
	SecurityOAuth2        = "oauth2"
	SecurityOpenIDConnect = "openIdConnect"
)

// BasicAuth creates a basic auth security scheme
func BasicAuth() *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityHTTP
	ss.Scheme = "basic"
	return ss
}

// BearerAuth creates a bearer auth security scheme
func BearerAuth(bearerFormat string) *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityHTTP
	ss.Scheme = "bearer"
	ss.BearerFormat = bearerFormat
	return ss
}

// APIKeyAuth creates an api key auth security scheme
func APIKeyAuth(fieldName, valueSource string) *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityAPIKey
	ss.Name = fieldName
	ss.In = valueSource
	return ss
}

// MutualTLSAuth creates a mutual TLS security scheme (OpenAPI 3.1+)
func MutualTLSAuth() *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityMutualTLS
	return ss
}

// OpenIDConnectAuth creates an OpenID Connect security scheme
func OpenIDConnectAuth(openIDConnectURL string) *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityOpenIDConnect
	ss.OpenIDConnectURL = openIDConnectURL
	return ss
}

func newOAuth2() *SecurityScheme {
	ss := &SecurityScheme{}
	ss.Type = SecurityOAuth2
	ss.Flows = &OAuthFlows{}
	return ss
}

func newOAuthFlow() *OAuthFlow {
	return &OAuthFlow{
		Scopes: map[string]string{},
	}
}

// OAuth2Implicit creates an implicit flow oauth2 security scheme
func OAuth2Implicit(authorizationURL string) *SecurityScheme {
	ss := newOAuth2()
	ss.Flows.Implicit = newOAuthFlow()
	ss.Flows.Implicit.AuthorizationURL = authorizationURL
	return ss
}

// OAuth2Password creates a password flow oauth2 security scheme
func OAuth2Password(tokenURL string) *SecurityScheme {
	ss := newOAuth2()
	ss.Flows.Password = newOAuthFlow()
	ss.Flows.Password.TokenURL = tokenURL
	return ss
}

// OAuth2AuthorizationCode creates an application flow oauth2 security scheme
func OAuth2AuthorizationCode(tokenURL string) *SecurityScheme {
	ss := newOAuth2()
	ss.Flows.AuthorizationCode = newOAuthFlow()
	ss.Flows.AuthorizationCode.TokenURL = tokenURL
	return ss
}

// OAuth2ClientCredentials creates an access token flow oauth2 security scheme
func OAuth2ClientCredentials(authorizationURL, tokenURL string) *SecurityScheme {
	ss := newOAuth2()
	ss.Flows.ClientCredentials = newOAuthFlow()
	ss.Flows.ClientCredentials.AuthorizationURL = authorizationURL
	ss.Flows.ClientCredentials.TokenURL = tokenURL
	return ss
}

// OAuth2DeviceAuthorization creates a device authorization flow oauth2 security scheme (OpenAPI 3.2+)
func OAuth2DeviceAuthorization(deviceAuthorizationURL, tokenURL string) *SecurityScheme {
	ss := newOAuth2()
	ss.Flows.DeviceAuthorization = newOAuthFlow()
	ss.Flows.DeviceAuthorization.DeviceAuthorizationURL = deviceAuthorizationURL
	ss.Flows.DeviceAuthorization.TokenURL = tokenURL
	return ss
}
