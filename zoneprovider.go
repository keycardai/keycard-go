// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package keycard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/keycardai/keycard-go/internal/apijson"
	"github.com/keycardai/keycard-go/internal/apiquery"
	"github.com/keycardai/keycard-go/internal/requestconfig"
	"github.com/keycardai/keycard-go/option"
	"github.com/keycardai/keycard-go/packages/param"
	"github.com/keycardai/keycard-go/packages/respjson"
)

// ZoneProviderService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneProviderService] method instead.
type ZoneProviderService struct {
	Options []option.RequestOption
}

// NewZoneProviderService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneProviderService(opts ...option.RequestOption) (r ZoneProviderService) {
	r = ZoneProviderService{}
	r.Options = opts
	return
}

// Creates a new Provider - a system that supplies access to Resources and allows
// actors to authenticate
func (r *ZoneProviderService) New(ctx context.Context, zoneID string, body ZoneProviderNewParams, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/providers", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns details of a specific Provider by ID
func (r *ZoneProviderService) Get(ctx context.Context, id string, query ZoneProviderGetParams, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/providers/%s", url.PathEscape(query.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates a Provider's configuration and metadata
func (r *ZoneProviderService) Update(ctx context.Context, id string, params ZoneProviderUpdateParams, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/providers/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of providers in the specified zone. Use cursor
// pagination via `after`/`before`. Sort: comma-separated field list; prefix with
// `-` for descending. Use `expand[]=total_count` to include the matching row
// count. Filter by exact slug via `filter[slug]`, exact identifier via
// `filter[identifier]` and provider type via `filter[type]`. Search via
// `query[name]` / `query[identifier]` / `query[]` (substring match, OR'd across
// repeated values). `query[]` matches against name and identifier. Pass
// `filter[id]` (repeatable, max 100) to restrict results to a known set of
// provider IDs — mutually exclusive with `after`/`before` (returns 400 if
// combined). When `filter[id]` is set, `limit` is ignored and the response
// contains every requested provider that exists in the zone, in a single page.
// Unknown or malformed IDs are silently omitted.
func (r *ZoneProviderService) List(ctx context.Context, zoneID string, query ZoneProviderListParams, opts ...option.RequestOption) (res *ZoneProviderListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/providers", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently deletes a provider
func (r *ZoneProviderService) Delete(ctx context.Context, id string, body ZoneProviderDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("zones/%s/providers/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Runs on-demand OIDC connection checks (issuer reachability, metadata retrieval,
// endpoint consistency, authorization endpoint reachability, and a demonstration
// client_credentials exchange) against the provider and returns a per-check
// result. Results are not persisted.
func (r *ZoneProviderService) Validate(ctx context.Context, id string, body ZoneProviderValidateParams, opts ...option.RequestOption) (res *ValidationResult, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/providers/%s/validate", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// A Provider is a system that supplies access to Resources and allows actors
// (Users or Applications) to authenticate.
type Provider struct {
	// Unique identifier of the provider
	ID string `json:"id" api:"required"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// User specified identifier, unique within the zone
	Identifier string `json:"identifier" api:"required"`
	// Human-readable name
	Name string `json:"name" api:"required"`
	// Organization that owns this provider
	OrganizationID string `json:"organization_id" api:"required"`
	// Who owns this provider. Platform-owned providers cannot be modified via API.
	//
	// Any of "platform", "customer".
	OwnerType ProviderOwnerType `json:"owner_type" api:"required"`
	// URL-safe identifier, unique within the zone
	Slug string `json:"slug" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Zone this provider belongs to
	ZoneID string `json:"zone_id" api:"required"`
	// OAuth 2.0 client identifier
	ClientID string `json:"client_id" api:"nullable"`
	// Indicates whether a client secret is configured
	ClientSecretSet bool `json:"client_secret_set"`
	// Human-readable description
	Description string `json:"description" api:"nullable"`
	// Provider metadata
	Metadata ProviderMetadata `json:"metadata" api:"nullable"`
	// Protocol-specific configuration
	Protocols ProviderProtocols `json:"protocols" api:"nullable"`
	// Any of "external", "keycard-vault", "keycard-sts".
	Type ProviderType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		CreatedAt       respjson.Field
		Identifier      respjson.Field
		Name            respjson.Field
		OrganizationID  respjson.Field
		OwnerType       respjson.Field
		Slug            respjson.Field
		UpdatedAt       respjson.Field
		ZoneID          respjson.Field
		ClientID        respjson.Field
		ClientSecretSet respjson.Field
		Description     respjson.Field
		Metadata        respjson.Field
		Protocols       respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Provider) RawJSON() string { return r.JSON.raw }
func (r *Provider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who owns this provider. Platform-owned providers cannot be modified via API.
type ProviderOwnerType string

const (
	ProviderOwnerTypePlatform ProviderOwnerType = "platform"
	ProviderOwnerTypeCustomer ProviderOwnerType = "customer"
)

// Provider metadata
type ProviderMetadata struct {
	// Icon URL
	IconURL string `json:"icon_url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IconURL     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderMetadata) RawJSON() string { return r.JSON.raw }
func (r *ProviderMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration
type ProviderProtocols struct {
	// OAuth 2.0 protocol configuration
	Oauth2 ProviderProtocolsOauth2 `json:"oauth2" api:"nullable"`
	// OpenID Connect protocol configuration
	Openid ProviderProtocolsOpenid `json:"openid" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oauth2      respjson.Field
		Openid      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderProtocols) RawJSON() string { return r.JSON.raw }
func (r *ProviderProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration
type ProviderProtocolsOauth2 struct {
	// OIDC issuer URL used for discovery and token validation.
	Issuer                string `json:"issuer" api:"required" format:"uri"`
	AuthorizationEndpoint string `json:"authorization_endpoint" api:"nullable" format:"uri"`
	// Custom query parameters appended to authorization redirect URLs. Use for
	// non-standard providers (e.g. Google prompt=consent, access_type=offline).
	AuthorizationParameters map[string]string `json:"authorization_parameters" api:"nullable"`
	// Whether to include the resource parameter in authorization requests.
	AuthorizationResourceEnabled bool `json:"authorization_resource_enabled" api:"nullable"`
	// The resource parameter value to include in authorization requests. Defaults to
	// "resource" when authorization_resource_enabled is true.
	AuthorizationResourceParameter string   `json:"authorization_resource_parameter" api:"nullable"`
	CodeChallengeMethodsSupported  []string `json:"code_challenge_methods_supported" api:"nullable"`
	// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
	// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
	// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
	// until removed, so add a rotated key before the issuer signs with it.
	Jwks                 ProviderProtocolsOauth2Jwks `json:"jwks" api:"nullable"`
	JwksUri              string                      `json:"jwks_uri" api:"nullable" format:"uri"`
	RegistrationEndpoint string                      `json:"registration_endpoint" api:"nullable" format:"uri"`
	// The query parameter name for scopes in authorization requests. Defaults to
	// "scope". Slack v2 uses "user_scope".
	ScopeParameter string `json:"scope_parameter" api:"nullable"`
	// The separator character for scope values. Defaults to " " (space). Slack v2 uses
	// ",".
	ScopeSeparator  string   `json:"scope_separator" api:"nullable"`
	ScopesSupported []string `json:"scopes_supported" api:"nullable"`
	TokenEndpoint   string   `json:"token_endpoint" api:"nullable" format:"uri"`
	// Client authentication methods supported by the token endpoint.
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	// Dot-separated path to the access token in the token response body. Defaults to
	// "access_token". Slack v2 uses "authed_user.access_token".
	TokenResponseAccessTokenPointer string `json:"token_response_access_token_pointer" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Issuer                            respjson.Field
		AuthorizationEndpoint             respjson.Field
		AuthorizationParameters           respjson.Field
		AuthorizationResourceEnabled      respjson.Field
		AuthorizationResourceParameter    respjson.Field
		CodeChallengeMethodsSupported     respjson.Field
		Jwks                              respjson.Field
		JwksUri                           respjson.Field
		RegistrationEndpoint              respjson.Field
		ScopeParameter                    respjson.Field
		ScopeSeparator                    respjson.Field
		ScopesSupported                   respjson.Field
		TokenEndpoint                     respjson.Field
		TokenEndpointAuthMethodsSupported respjson.Field
		TokenResponseAccessTokenPointer   respjson.Field
		ExtraFields                       map[string]respjson.Field
		raw                               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderProtocolsOauth2) RawJSON() string { return r.JSON.raw }
func (r *ProviderProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
type ProviderProtocolsOauth2Jwks struct {
	Keys []ProviderProtocolsOauth2JwksKey `json:"keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Keys        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderProtocolsOauth2Jwks) RawJSON() string { return r.JSON.raw }
func (r *ProviderProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
type ProviderProtocolsOauth2JwksKey struct {
	// Key ID, unique within the set.
	Kid string `json:"kid" api:"required"`
	// Key type: "RSA", or "EC" on P-256, P-384 or P-521.
	Kty string `json:"kty" api:"required"`
	// Algorithm the key verifies: RS256 for RSA, ES256, ES384 or ES512 for EC on the
	// matching curve.
	Alg string `json:"alg"`
	// Public key use. Must be "sig" when set.
	Use         string         `json:"use"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kid         respjson.Field
		Kty         respjson.Field
		Alg         respjson.Field
		Use         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderProtocolsOauth2JwksKey) RawJSON() string { return r.JSON.raw }
func (r *ProviderProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration
type ProviderProtocolsOpenid struct {
	// Additional OIDC scopes to request from this provider during authentication (e.g.
	// "groups"). Merged with the default scopes (openid, profile, email).
	Scopes []string `json:"scopes" api:"nullable"`
	// When true, logging out of the zone propagates the logout to this provider's
	// end_session_endpoint (RP-initiated logout). Defaults to false.
	SingleLogoutEnabled bool `json:"single_logout_enabled" api:"nullable"`
	// Name of a top-level string claim in this provider's ID Token to use as the user
	// identifier on user creation. When not set, the user's Keycard ID is used.
	UserIdentifierClaim string `json:"user_identifier_claim" api:"nullable"`
	UserinfoEndpoint    string `json:"userinfo_endpoint" api:"nullable" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Scopes              respjson.Field
		SingleLogoutEnabled respjson.Field
		UserIdentifierClaim respjson.Field
		UserinfoEndpoint    respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderProtocolsOpenid) RawJSON() string { return r.JSON.raw }
func (r *ProviderProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProviderType string

const (
	ProviderTypeExternal     ProviderType = "external"
	ProviderTypeKeycardVault ProviderType = "keycard-vault"
	ProviderTypeKeycardSts   ProviderType = "keycard-sts"
)

// Result of running the provider OIDC connection checks on demand. Not persisted.
type ValidationResult struct {
	// Per-check results, in execution order
	Checks []ValidationResultCheck `json:"checks" api:"required"`
	// Provider that was validated
	ProviderID string `json:"provider_id" api:"required"`
	// Overall outcome. `fail` when any individual check failed; skipped checks do not
	// fail the run.
	//
	// Any of "pass", "fail".
	Status ValidationResultStatus `json:"status" api:"required"`
	// When the validation run completed
	ValidatedAt time.Time `json:"validated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Checks      respjson.Field
		ProviderID  respjson.Field
		Status      respjson.Field
		ValidatedAt respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ValidationResult) RawJSON() string { return r.JSON.raw }
func (r *ValidationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Result of a single provider validation check
type ValidationResultCheck struct {
	// Identifier of an individual provider validation check
	//
	// Any of "issuer_reachability", "metadata_retrieval", "endpoint_consistency",
	// "authorization_endpoint_reachability", "credential_exchange".
	Check string `json:"check" api:"required"`
	// Outcome of a single check. `pass`/`fail` mean the check ran.
	// `skipped_with_reason` means it could not run because a prerequisite is missing
	// on our side (e.g. no credential stored). `not_applicable` means the check does
	// not apply to this provider class (e.g. a login-flow-only provider that does not
	// advertise the `client_credentials` grant) — render as a neutral state, distinct
	// from a failure. Neither `skipped_with_reason` nor `not_applicable` fails the
	// overall run.
	//
	// Any of "pass", "fail", "skipped_with_reason", "not_applicable".
	Status string `json:"status" api:"required"`
	// Human-readable explanation, present on `fail`, `skipped_with_reason`, and
	// `not_applicable`.
	Detail string `json:"detail"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Check       respjson.Field
		Status      respjson.Field
		Detail      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ValidationResultCheck) RawJSON() string { return r.JSON.raw }
func (r *ValidationResultCheck) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Overall outcome. `fail` when any individual check failed; skipped checks do not
// fail the run.
type ValidationResultStatus string

const (
	ValidationResultStatusPass ValidationResultStatus = "pass"
	ValidationResultStatusFail ValidationResultStatus = "fail"
)

type ZoneProviderListResponse struct {
	Items []Provider `json:"items" api:"required"`
	// Pagination information
	//
	// Deprecated: deprecated
	PageInfo PageInfoPagination `json:"page_info" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneProviderListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		PageInfo    respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneProviderListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneProviderListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneProviderListResponsePagination struct {
	// An opaque cursor used for paginating through a list of results
	AfterCursor string `json:"after_cursor" api:"required"`
	// An opaque cursor used for paginating through a list of results
	BeforeCursor string `json:"before_cursor" api:"required"`
	// Total number of items across all pages. Only present when the request includes
	// ?expand[]=total_count.
	TotalCount int64 `json:"total_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AfterCursor  respjson.Field
		BeforeCursor respjson.Field
		TotalCount   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneProviderListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneProviderListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneProviderNewParams struct {
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier string `json:"identifier" api:"required" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name string `json:"name" api:"required" format:"safe-text"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// OAuth 2.0 client identifier
	ClientID param.Opt[string] `json:"client_id,omitzero"`
	// OAuth 2.0 client secret (will be encrypted and stored securely)
	ClientSecret param.Opt[string] `json:"client_secret,omitzero"`
	// Provider metadata
	Metadata ZoneProviderNewParamsMetadata `json:"metadata,omitzero"`
	// Protocol-specific configuration for provider creation
	Protocols ZoneProviderNewParamsProtocols `json:"protocols,omitzero"`
	paramObj
}

func (r ZoneProviderNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider metadata
type ZoneProviderNewParamsMetadata struct {
	// Icon URL
	IconURL param.Opt[string] `json:"icon_url,omitzero" format:"uri"`
	paramObj
}

func (r ZoneProviderNewParamsMetadata) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsMetadata
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParamsMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration for provider creation
type ZoneProviderNewParamsProtocols struct {
	// OAuth 2.0 protocol configuration for provider creation
	Oauth2 ZoneProviderNewParamsProtocolsOauth2 `json:"oauth2,omitzero"`
	// OpenID Connect protocol configuration for provider creation
	Openid ZoneProviderNewParamsProtocolsOpenid `json:"openid,omitzero"`
	paramObj
}

func (r ZoneProviderNewParamsProtocols) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsProtocols
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParamsProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration for provider creation
type ZoneProviderNewParamsProtocolsOauth2 struct {
	AuthorizationEndpoint param.Opt[string] `json:"authorization_endpoint,omitzero" format:"uri"`
	// Whether to include the resource parameter in authorization requests.
	AuthorizationResourceEnabled param.Opt[bool] `json:"authorization_resource_enabled,omitzero"`
	// The resource parameter value to include in authorization requests. Defaults to
	// "resource" when authorization_resource_enabled is true.
	AuthorizationResourceParameter param.Opt[string] `json:"authorization_resource_parameter,omitzero"`
	// OIDC issuer URL for discovery and token validation. When omitted, the provider
	// identifier is used as the issuer. New clients should always set this explicitly.
	Issuer               param.Opt[string] `json:"issuer,omitzero" format:"uri"`
	JwksUri              param.Opt[string] `json:"jwks_uri,omitzero" format:"uri"`
	RegistrationEndpoint param.Opt[string] `json:"registration_endpoint,omitzero" format:"uri"`
	// The query parameter name for scopes in authorization requests. Defaults to
	// "scope". Slack v2 uses "user_scope".
	ScopeParameter param.Opt[string] `json:"scope_parameter,omitzero"`
	// The separator character for scope values. Defaults to " " (space). Slack v2 uses
	// ",".
	ScopeSeparator param.Opt[string] `json:"scope_separator,omitzero"`
	TokenEndpoint  param.Opt[string] `json:"token_endpoint,omitzero" format:"uri"`
	// Dot-separated path to the access token in the token response body. Defaults to
	// "access_token". Slack v2 uses "authed_user.access_token".
	TokenResponseAccessTokenPointer param.Opt[string] `json:"token_response_access_token_pointer,omitzero"`
	// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
	// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
	// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
	// until removed, so add a rotated key before the issuer signs with it.
	Jwks ZoneProviderNewParamsProtocolsOauth2Jwks `json:"jwks,omitzero"`
	// Custom query parameters appended to authorization redirect URLs. Use for
	// non-standard providers (e.g. Google prompt=consent, access_type=offline).
	AuthorizationParameters       map[string]string `json:"authorization_parameters,omitzero"`
	CodeChallengeMethodsSupported []string          `json:"code_challenge_methods_supported,omitzero"`
	ScopesSupported               []string          `json:"scopes_supported,omitzero"`
	// Client authentication methods supported by the token endpoint.
	//
	// Any of "none", "client_secret_post", "client_secret_basic", "client_secret_jwt",
	// "private_key_jwt", "tls_client_auth", "self_signed_tls_client_auth".
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported,omitzero"`
	paramObj
}

func (r ZoneProviderNewParamsProtocolsOauth2) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsProtocolsOauth2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParamsProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
//
// The property Keys is required.
type ZoneProviderNewParamsProtocolsOauth2Jwks struct {
	Keys []ZoneProviderNewParamsProtocolsOauth2JwksKey `json:"keys,omitzero" api:"required"`
	paramObj
}

func (r ZoneProviderNewParamsProtocolsOauth2Jwks) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsProtocolsOauth2Jwks
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParamsProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
//
// The properties Kid, Kty are required.
type ZoneProviderNewParamsProtocolsOauth2JwksKey struct {
	// Key ID, unique within the set.
	Kid string `json:"kid" api:"required"`
	// Key type: "RSA", or "EC" on P-256, P-384 or P-521.
	Kty string `json:"kty" api:"required"`
	// Algorithm the key verifies: RS256 for RSA, ES256, ES384 or ES512 for EC on the
	// matching curve.
	Alg param.Opt[string] `json:"alg,omitzero"`
	// Public key use. Must be "sig" when set.
	Use         param.Opt[string] `json:"use,omitzero"`
	ExtraFields map[string]any    `json:"-"`
	paramObj
}

func (r ZoneProviderNewParamsProtocolsOauth2JwksKey) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsProtocolsOauth2JwksKey
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ZoneProviderNewParamsProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration for provider creation
type ZoneProviderNewParamsProtocolsOpenid struct {
	// When true, logging out of the zone propagates the logout to this provider's
	// end_session_endpoint (RP-initiated logout). Defaults to false.
	SingleLogoutEnabled param.Opt[bool] `json:"single_logout_enabled,omitzero"`
	// Name of a top-level string claim in this provider's ID Token to use as the user
	// identifier on user creation. When not set, the user's Keycard ID is used.
	UserIdentifierClaim param.Opt[string] `json:"user_identifier_claim,omitzero"`
	UserinfoEndpoint    param.Opt[string] `json:"userinfo_endpoint,omitzero" format:"uri"`
	// Additional OIDC scopes to request from this provider during authentication (e.g.
	// "groups"). Merged with the default scopes (openid, profile, email).
	Scopes []string `json:"scopes,omitzero"`
	paramObj
}

func (r ZoneProviderNewParamsProtocolsOpenid) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderNewParamsProtocolsOpenid
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderNewParamsProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneProviderGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneProviderUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// OAuth 2.0 client identifier. Set to null to remove.
	ClientID param.Opt[string] `json:"client_id,omitzero"`
	// OAuth 2.0 client secret (will be encrypted and stored securely). Set to null to
	// remove.
	ClientSecret param.Opt[string] `json:"client_secret,omitzero"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier param.Opt[string] `json:"identifier,omitzero" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name param.Opt[string] `json:"name,omitzero" format:"safe-text"`
	// Provider metadata. Set to null to remove all metadata.
	Metadata ZoneProviderUpdateParamsMetadata `json:"metadata,omitzero"`
	// Protocol-specific configuration. Set to null to remove all protocols.
	Protocols ZoneProviderUpdateParamsProtocols `json:"protocols,omitzero"`
	paramObj
}

func (r ZoneProviderUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider metadata. Set to null to remove all metadata.
type ZoneProviderUpdateParamsMetadata struct {
	// Icon URL (set to null to unset)
	IconURL param.Opt[string] `json:"icon_url,omitzero" format:"uri"`
	paramObj
}

func (r ZoneProviderUpdateParamsMetadata) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsMetadata
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParamsMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration. Set to null to remove all protocols.
type ZoneProviderUpdateParamsProtocols struct {
	// OAuth 2.0 protocol configuration. Set to null to remove all OAuth2 config.
	Oauth2 ZoneProviderUpdateParamsProtocolsOauth2 `json:"oauth2,omitzero"`
	// OpenID Connect protocol configuration. Set to null to remove all OpenID config.
	Openid ZoneProviderUpdateParamsProtocolsOpenid `json:"openid,omitzero"`
	paramObj
}

func (r ZoneProviderUpdateParamsProtocols) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsProtocols
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParamsProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration. Set to null to remove all OAuth2 config.
type ZoneProviderUpdateParamsProtocolsOauth2 struct {
	AuthorizationEndpoint param.Opt[string] `json:"authorization_endpoint,omitzero" format:"uri"`
	// Whether to include the resource parameter in authorization requests. Set to null
	// to unset.
	AuthorizationResourceEnabled param.Opt[bool] `json:"authorization_resource_enabled,omitzero"`
	// The resource parameter value to include in authorization requests. Defaults to
	// "resource" when authorization_resource_enabled is true. Set to null to unset.
	AuthorizationResourceParameter param.Opt[string] `json:"authorization_resource_parameter,omitzero"`
	JwksUri                        param.Opt[string] `json:"jwks_uri,omitzero" format:"uri"`
	RegistrationEndpoint           param.Opt[string] `json:"registration_endpoint,omitzero" format:"uri"`
	// The query parameter name for scopes in authorization requests. Defaults to
	// "scope". Set to null to unset.
	ScopeParameter param.Opt[string] `json:"scope_parameter,omitzero"`
	// The separator character for scope values. Defaults to " " (space). Set to null
	// to unset.
	ScopeSeparator param.Opt[string] `json:"scope_separator,omitzero"`
	TokenEndpoint  param.Opt[string] `json:"token_endpoint,omitzero" format:"uri"`
	// Dot-separated path to the access token in the token response body. Defaults to
	// "access_token". Set to null to unset.
	TokenResponseAccessTokenPointer param.Opt[string] `json:"token_response_access_token_pointer,omitzero"`
	// OIDC issuer URL for discovery and token validation. Cannot be set to null.
	Issuer param.Opt[string] `json:"issuer,omitzero" format:"uri"`
	// Custom query parameters appended to authorization redirect URLs. Set to null to
	// unset.
	AuthorizationParameters       map[string]string `json:"authorization_parameters,omitzero"`
	CodeChallengeMethodsSupported []string          `json:"code_challenge_methods_supported,omitzero"`
	// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
	// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
	// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
	// until removed, so add a rotated key before the issuer signs with it.
	Jwks            ZoneProviderUpdateParamsProtocolsOauth2Jwks `json:"jwks,omitzero"`
	ScopesSupported []string                                    `json:"scopes_supported,omitzero"`
	// Client authentication methods supported by the token endpoint.
	//
	// Any of "none", "client_secret_post", "client_secret_basic", "client_secret_jwt",
	// "private_key_jwt", "tls_client_auth", "self_signed_tls_client_auth".
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported,omitzero"`
	paramObj
}

func (r ZoneProviderUpdateParamsProtocolsOauth2) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsProtocolsOauth2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParamsProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
//
// The property Keys is required.
type ZoneProviderUpdateParamsProtocolsOauth2Jwks struct {
	Keys []ZoneProviderUpdateParamsProtocolsOauth2JwksKey `json:"keys,omitzero" api:"required"`
	paramObj
}

func (r ZoneProviderUpdateParamsProtocolsOauth2Jwks) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsProtocolsOauth2Jwks
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParamsProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
//
// The properties Kid, Kty are required.
type ZoneProviderUpdateParamsProtocolsOauth2JwksKey struct {
	// Key ID, unique within the set.
	Kid string `json:"kid" api:"required"`
	// Key type: "RSA", or "EC" on P-256, P-384 or P-521.
	Kty string `json:"kty" api:"required"`
	// Algorithm the key verifies: RS256 for RSA, ES256, ES384 or ES512 for EC on the
	// matching curve.
	Alg param.Opt[string] `json:"alg,omitzero"`
	// Public key use. Must be "sig" when set.
	Use         param.Opt[string] `json:"use,omitzero"`
	ExtraFields map[string]any    `json:"-"`
	paramObj
}

func (r ZoneProviderUpdateParamsProtocolsOauth2JwksKey) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsProtocolsOauth2JwksKey
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ZoneProviderUpdateParamsProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration. Set to null to remove all OpenID config.
type ZoneProviderUpdateParamsProtocolsOpenid struct {
	// When true, logging out of the zone propagates the logout to this provider's
	// end_session_endpoint (RP-initiated logout). Defaults to false.
	SingleLogoutEnabled param.Opt[bool] `json:"single_logout_enabled,omitzero"`
	// Name of a top-level string claim in this provider's ID Token to use as the user
	// identifier on user creation. Set to null to revert to default. Changing this
	// value does not affect existing users.
	UserIdentifierClaim param.Opt[string] `json:"user_identifier_claim,omitzero"`
	UserinfoEndpoint    param.Opt[string] `json:"userinfo_endpoint,omitzero" format:"uri"`
	// Additional OIDC scopes to request from this provider during authentication (e.g.
	// "groups"). Merged with the default scopes (openid, profile, email). Set to null
	// to clear.
	Scopes []string `json:"scopes,omitzero"`
	paramObj
}

func (r ZoneProviderUpdateParamsProtocolsOpenid) MarshalJSON() (data []byte, err error) {
	type shadow ZoneProviderUpdateParamsProtocolsOpenid
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneProviderUpdateParamsProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneProviderListParams struct {
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before     param.Opt[string] `query:"before,omitzero" json:"-"`
	Cursor     param.Opt[string] `query:"cursor,omitzero" json:"-"`
	Identifier param.Opt[string] `query:"identifier,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Slug  param.Opt[string] `query:"slug,omitzero" json:"-"`
	// Comma-separated sort fields. Prefix with - for descending. Allowed: created_at,
	// name, identifier
	Sort   param.Opt[string]                 `query:"sort,omitzero" json:"-"`
	Expand ZoneProviderListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Restrict results to providers with this ID. Repeatable, max 100. Mutually
	// exclusive with after/before.
	FilterID ZoneProviderListParamsFilterIDUnion `query:"filter[id],omitzero" json:"-"`
	// Filter by exact provider identifier
	FilterIdentifier ZoneProviderListParamsFilterIdentifierUnion `query:"filter[identifier],omitzero" json:"-"`
	// Filter by exact provider slug
	FilterSlug ZoneProviderListParamsFilterSlugUnion `query:"filter[slug],omitzero" json:"-"`
	// Filter by provider type
	FilterType ZoneProviderListParamsFilterTypeUnion `query:"filter[type],omitzero" json:"-"`
	// Search across name and identifier (substring match)
	Query ZoneProviderListParamsQueryUnion `query:"query[],omitzero" json:"-"`
	// Search by identifier (substring match)
	QueryIdentifier ZoneProviderListParamsQueryIdentifierUnion `query:"query[identifier],omitzero" json:"-"`
	// Search by name (substring match)
	QueryName ZoneProviderListParamsQueryNameUnion `query:"query[name],omitzero" json:"-"`
	// Any of "external", "keycard-vault", "keycard-sts".
	Type ZoneProviderListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneProviderListParams]'s query parameters as `url.Values`.
func (r ZoneProviderListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneProviderListsExpandString)
	OfZoneProviderListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneProviderListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneProviderListParamsExpandString string

const (
	ZoneProviderListParamsExpandStringTotalCount ZoneProviderListParamsExpandString = "total_count"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsFilterIDUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsFilterIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsFilterSlugUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsFilterTypeUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneProviderListsFilterTypeString)
	OfZoneProviderListsFilterTypeString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneProviderListsFilterTypeArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Filter by provider type
type ZoneProviderListParamsFilterTypeString string

const (
	ZoneProviderListParamsFilterTypeStringExternal     ZoneProviderListParamsFilterTypeString = "external"
	ZoneProviderListParamsFilterTypeStringKeycardVault ZoneProviderListParamsFilterTypeString = "keycard-vault"
	ZoneProviderListParamsFilterTypeStringKeycardSts   ZoneProviderListParamsFilterTypeString = "keycard-sts"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsQueryUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsQueryIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneProviderListParamsQueryNameUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneProviderListParamsType string

const (
	ZoneProviderListParamsTypeExternal     ZoneProviderListParamsType = "external"
	ZoneProviderListParamsTypeKeycardVault ZoneProviderListParamsType = "keycard-vault"
	ZoneProviderListParamsTypeKeycardSts   ZoneProviderListParamsType = "keycard-sts"
)

type ZoneProviderDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneProviderValidateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}
