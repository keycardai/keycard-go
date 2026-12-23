// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package keycard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/keycardai/keycard-go/internal/apijson"
	"github.com/keycardai/keycard-go/internal/apiquery"
	"github.com/keycardai/keycard-go/internal/requestconfig"
	"github.com/keycardai/keycard-go/option"
	"github.com/keycardai/keycard-go/packages/param"
	"github.com/keycardai/keycard-go/packages/respjson"
	"github.com/keycardai/keycard-go/shared/constant"
)

// ZoneResourceService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneResourceService] method instead.
type ZoneResourceService struct {
	Options []option.RequestOption
}

// NewZoneResourceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneResourceService(opts ...option.RequestOption) (r ZoneResourceService) {
	r = ZoneResourceService{}
	r.Options = opts
	return
}

// Creates a new Resource - a system that exposes protected information or
// functionality requiring authentication
func (r *ZoneResourceService) New(ctx context.Context, zoneID string, body ZoneResourceNewParams, opts ...option.RequestOption) (res *Resource, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/resources", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns details of a specific Resource by ID. Pass
// `expand[]=credential_provider` to include its credential provider.
func (r *ZoneResourceService) Get(ctx context.Context, id string, params ZoneResourceGetParams, opts ...option.RequestOption) (res *Resource, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/resources/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Updates a Resource's configuration and metadata
func (r *ZoneResourceService) Update(ctx context.Context, id string, params ZoneResourceUpdateParams, opts ...option.RequestOption) (res *Resource, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/resources/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of resources in the specified zone. Use cursor
// pagination via `after`/`before`, and `expand[]=total_count` to include the
// matching row count. Pass `expand[]=credential_provider` to include each
// resource's credential provider. Filter by exact identifier via
// `filter[identifier]`. Filter by trait via `filter[traits]` (repeated params are
// OR'd) or `filter[traits][all]` (contains-all). The scalar `identifier` query
// parameter is a backward-compatible alias for `filter[identifier]`: exact match
// on a single value, folded into the same exact-match identifier filter.
func (r *ZoneResourceService) List(ctx context.Context, zoneID string, query ZoneResourceListParams, opts ...option.RequestOption) (res *ZoneResourceListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/resources", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently deletes a Resource
func (r *ZoneResourceService) Delete(ctx context.Context, id string, body ZoneResourceDeleteParams, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("zones/%s/resources/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type ZoneResourceListResponse struct {
	Items []Resource `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneResourceListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneResourceListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneResourceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneResourceListResponsePagination struct {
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
func (r ZoneResourceListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneResourceListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneResourceNewParams struct {
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier string `json:"identifier" api:"required" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name string `json:"name" api:"required" format:"safe-text"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// ID of the application that provides this resource
	ApplicationID param.Opt[string] `json:"application_id,omitzero"`
	// Credential lifetime override in seconds. When set, overrides the default
	// credential lifetime for this resource.
	CredentialLifetimeSeconds param.Opt[int64] `json:"credential_lifetime_seconds,omitzero"`
	// ID of the credential provider to associate with the resource
	CredentialProviderID param.Opt[string] `json:"credential_provider_id,omitzero"`
	// When true, the resource identifier is treated as a URI prefix and protects all
	// URLs that share the identifier as a prefix. Defaults to false: resources only
	// match by exact identifier unless explicitly enabled.
	Prefix param.Opt[bool] `json:"prefix,omitzero"`
	// JWT header type for credentials minted by the zone issuer. Null uses the default
	// (at+jwt).
	//
	// Any of "at+jwt", "JWT".
	JwtTyp ZoneResourceNewParamsJwtTyp `json:"jwt_typ,omitzero"`
	// The expected type of client for this credential. Native clients must use
	// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
	// use https URLs and must not use localhost as the hostname.
	//
	// Any of "native", "web".
	ApplicationType ZoneResourceNewParamsApplicationType `json:"application_type,omitzero"`
	// How the resource's API takes a vault credential that cannot go out as `Bearer`
	// or `Basic`. `type` is `keycard-api-key` for an API key or `keycard-password` for
	// a username and password. Token exchange reads it only when the resource's
	// credential provider has type `keycard-vault`. Without it, the credential
	// provider or the vault secret's type decides the token type.
	CredentialPlacement ZoneResourceNewParamsCredentialPlacementUnion `json:"credential_placement,omitzero"`
	// Entity metadata
	Metadata MetadataParam `json:"metadata,omitzero"`
	// Scopes supported by the resource
	Scopes []string `json:"scopes,omitzero"`
	paramObj
}

func (r ZoneResourceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The expected type of client for this credential. Native clients must use
// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
// use https URLs and must not use localhost as the hostname.
type ZoneResourceNewParamsApplicationType string

const (
	ZoneResourceNewParamsApplicationTypeNative ZoneResourceNewParamsApplicationType = "native"
	ZoneResourceNewParamsApplicationTypeWeb    ZoneResourceNewParamsApplicationType = "web"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceNewParamsCredentialPlacementUnion struct {
	OfKeycardAPIKey   *ZoneResourceNewParamsCredentialPlacementKeycardAPIKey   `json:",omitzero,inline"`
	OfKeycardPassword *ZoneResourceNewParamsCredentialPlacementKeycardPassword `json:",omitzero,inline"`
	paramUnion
}

func (u ZoneResourceNewParamsCredentialPlacementUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfKeycardAPIKey, u.OfKeycardPassword)
}
func (u *ZoneResourceNewParamsCredentialPlacementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[ZoneResourceNewParamsCredentialPlacementUnion](
		"type",
		apijson.Discriminator[ZoneResourceNewParamsCredentialPlacementKeycardAPIKey]("keycard-api-key"),
		apijson.Discriminator[ZoneResourceNewParamsCredentialPlacementKeycardPassword]("keycard-password"),
	)
}

// How a client presents an API key. Token exchange returns it as `method` with the
// `Keycard-API-Key` token type, and leaves out `type`. A request with any other
// member fails with a 400.
//
// The properties In, Name, Type are required.
type ZoneResourceNewParamsCredentialPlacementKeycardAPIKey struct {
	// Where the client presents the key. `header`, `query` and `cookie` send it under
	// `name`. `scheme` sends `Authorization: <name> <key>`. `query` is a last resort,
	// because URLs end up in logs.
	//
	// Any of "header", "query", "cookie", "scheme".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header, query parameter, cookie or authentication scheme, as an
	// RFC 9110 `token` (§5.6.2): letters, digits and the symbols ! # $ % & ' \* + - .
	// ^ \_ | ~ and the backtick. Header names (RFC 9110 §5.1), authentication schemes
	// (§11.1) and cookie names (RFC 6265 §4.1.1) are tokens by definition. A query
	// parameter name has no grammar of its own (RFC 3986 §3.4), so IAM holds it to the
	// same set. Clients percent-encode it like any query parameter name. With
	// `in: header`, it cannot be a header the client or a proxy sets itself: a
	// forbidden request header of the Fetch standard, such as `Host`,
	// `Content-Length`, `Cookie` or `Origin`, or a name starting `Proxy-` or `Sec-`,
	// nor `Forwarded` or a name starting `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	// Only with `in: scheme`: the parameter that holds the key, sent as
	// `Authorization: <name> <scheme_parameter>=<key>`. An authentication parameter
	// name, so an RFC 9110 `token` (§11.2).
	SchemeParameter param.Opt[string] `json:"scheme_parameter,omitzero"`
	// Token exchange issues the key as `Keycard-API-Key`.
	//
	// This field can be elided, and will marshal its zero value as "keycard-api-key".
	Type constant.KeycardAPIKey `json:"type" default:"keycard-api-key"`
	paramObj
}

func (r ZoneResourceNewParamsCredentialPlacementKeycardAPIKey) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceNewParamsCredentialPlacementKeycardAPIKey
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceNewParamsCredentialPlacementKeycardAPIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceNewParamsCredentialPlacementKeycardAPIKey](
		"in", "header", "query", "cookie", "scheme",
	)
}

// How a client presents each value of a username and password, such as a client ID
// and secret. Token exchange returns it as `method` with the `Keycard-Password`
// token type, and leaves out `type`. The two values must not share an `in` and a
// `name`, ignoring case in `name`. A request with any other member fails with
// a 400.
//
// The properties Password, Type, Username are required.
type ZoneResourceNewParamsCredentialPlacementKeycardPassword struct {
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Password ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword `json:"password,omitzero" api:"required"`
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Username ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername `json:"username,omitzero" api:"required"`
	// Token exchange issues the username and password as `Keycard-Password`.
	//
	// This field can be elided, and will marshal its zero value as "keycard-password".
	Type constant.KeycardPassword `json:"type" default:"keycard-password"`
	paramObj
}

func (r ZoneResourceNewParamsCredentialPlacementKeycardPassword) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceNewParamsCredentialPlacementKeycardPassword
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceNewParamsCredentialPlacementKeycardPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
//
// The properties In, Name are required.
type ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceNewParamsCredentialPlacementKeycardPasswordPassword](
		"in", "header", "query",
	)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
//
// The properties In, Name are required.
type ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceNewParamsCredentialPlacementKeycardPasswordUsername](
		"in", "header", "query",
	)
}

// JWT header type for credentials minted by the zone issuer. Null uses the default
// (at+jwt).
type ZoneResourceNewParamsJwtTyp string

const (
	ZoneResourceNewParamsJwtTypAtJwt ZoneResourceNewParamsJwtTyp = "at+jwt"
	ZoneResourceNewParamsJwtTypJwt   ZoneResourceNewParamsJwtTyp = "JWT"
)

type ZoneResourceGetParams struct {
	ZoneID string                           `path:"zoneId" api:"required" json:"-"`
	Expand ZoneResourceGetParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneResourceGetParams]'s query parameters as `url.Values`.
func (r ZoneResourceGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceGetParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneResourceGetsExpandString)
	OfZoneResourceGetsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneResourceGetsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneResourceGetParamsExpandString string

const (
	ZoneResourceGetParamsExpandStringCredentialProvider ZoneResourceGetParamsExpandString = "credential_provider"
)

type ZoneResourceUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// ID of the application that provides this resource (set to null to unset)
	ApplicationID param.Opt[string] `json:"application_id,omitzero"`
	// Credential lifetime override in seconds. Set to null to clear the override and
	// use the default.
	CredentialLifetimeSeconds param.Opt[int64] `json:"credential_lifetime_seconds,omitzero"`
	// ID of the credential provider to associate with the resource (set to null to
	// unset)
	CredentialProviderID param.Opt[string] `json:"credential_provider_id,omitzero"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier param.Opt[string] `json:"identifier,omitzero" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name param.Opt[string] `json:"name,omitzero" format:"safe-text"`
	// When true, the resource identifier is treated as a URI prefix, protecting all
	// URLs that share the identifier as a prefix.
	Prefix param.Opt[bool] `json:"prefix,omitzero"`
	// How the resource's API takes a vault credential that cannot go out as `Bearer`
	// or `Basic`. `type` is `keycard-api-key` for an API key or `keycard-password` for
	// a username and password. Token exchange reads it only when the resource's
	// credential provider has type `keycard-vault`. Without it, the credential
	// provider or the vault secret's type decides the token type.
	CredentialPlacement ZoneResourceUpdateParamsCredentialPlacementUnion `json:"credential_placement,omitzero"`
	// JWT header type for credentials minted by the zone issuer. Null uses the default
	// (at+jwt).
	//
	// Any of "at+jwt", "JWT".
	JwtTyp ZoneResourceUpdateParamsJwtTyp `json:"jwt_typ,omitzero"`
	// Entity metadata (set to null or {} to remove metadata)
	Metadata MetadataUpdateParam `json:"metadata,omitzero"`
	// Scopes supported by the resource (set to null to unset)
	Scopes []string `json:"scopes,omitzero"`
	// The expected type of client for this credential. Native clients must use
	// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
	// use https URLs and must not use localhost as the hostname.
	//
	// Any of "native", "web".
	ApplicationType ZoneResourceUpdateParamsApplicationType `json:"application_type,omitzero"`
	paramObj
}

func (r ZoneResourceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The expected type of client for this credential. Native clients must use
// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
// use https URLs and must not use localhost as the hostname.
type ZoneResourceUpdateParamsApplicationType string

const (
	ZoneResourceUpdateParamsApplicationTypeNative ZoneResourceUpdateParamsApplicationType = "native"
	ZoneResourceUpdateParamsApplicationTypeWeb    ZoneResourceUpdateParamsApplicationType = "web"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceUpdateParamsCredentialPlacementUnion struct {
	OfKeycardAPIKey   *ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey   `json:",omitzero,inline"`
	OfKeycardPassword *ZoneResourceUpdateParamsCredentialPlacementKeycardPassword `json:",omitzero,inline"`
	paramUnion
}

func (u ZoneResourceUpdateParamsCredentialPlacementUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfKeycardAPIKey, u.OfKeycardPassword)
}
func (u *ZoneResourceUpdateParamsCredentialPlacementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[ZoneResourceUpdateParamsCredentialPlacementUnion](
		"type",
		apijson.Discriminator[ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey]("keycard-api-key"),
		apijson.Discriminator[ZoneResourceUpdateParamsCredentialPlacementKeycardPassword]("keycard-password"),
	)
}

// How a client presents an API key. Token exchange returns it as `method` with the
// `Keycard-API-Key` token type, and leaves out `type`. A request with any other
// member fails with a 400.
//
// The properties In, Name, Type are required.
type ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey struct {
	// Where the client presents the key. `header`, `query` and `cookie` send it under
	// `name`. `scheme` sends `Authorization: <name> <key>`. `query` is a last resort,
	// because URLs end up in logs.
	//
	// Any of "header", "query", "cookie", "scheme".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header, query parameter, cookie or authentication scheme, as an
	// RFC 9110 `token` (§5.6.2): letters, digits and the symbols ! # $ % & ' \* + - .
	// ^ \_ | ~ and the backtick. Header names (RFC 9110 §5.1), authentication schemes
	// (§11.1) and cookie names (RFC 6265 §4.1.1) are tokens by definition. A query
	// parameter name has no grammar of its own (RFC 3986 §3.4), so IAM holds it to the
	// same set. Clients percent-encode it like any query parameter name. With
	// `in: header`, it cannot be a header the client or a proxy sets itself: a
	// forbidden request header of the Fetch standard, such as `Host`,
	// `Content-Length`, `Cookie` or `Origin`, or a name starting `Proxy-` or `Sec-`,
	// nor `Forwarded` or a name starting `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	// Only with `in: scheme`: the parameter that holds the key, sent as
	// `Authorization: <name> <scheme_parameter>=<key>`. An authentication parameter
	// name, so an RFC 9110 `token` (§11.2).
	SchemeParameter param.Opt[string] `json:"scheme_parameter,omitzero"`
	// Token exchange issues the key as `Keycard-API-Key`.
	//
	// This field can be elided, and will marshal its zero value as "keycard-api-key".
	Type constant.KeycardAPIKey `json:"type" default:"keycard-api-key"`
	paramObj
}

func (r ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey](
		"in", "header", "query", "cookie", "scheme",
	)
}

// How a client presents each value of a username and password, such as a client ID
// and secret. Token exchange returns it as `method` with the `Keycard-Password`
// token type, and leaves out `type`. The two values must not share an `in` and a
// `name`, ignoring case in `name`. A request with any other member fails with
// a 400.
//
// The properties Password, Type, Username are required.
type ZoneResourceUpdateParamsCredentialPlacementKeycardPassword struct {
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Password ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword `json:"password,omitzero" api:"required"`
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Username ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername `json:"username,omitzero" api:"required"`
	// Token exchange issues the username and password as `Keycard-Password`.
	//
	// This field can be elided, and will marshal its zero value as "keycard-password".
	Type constant.KeycardPassword `json:"type" default:"keycard-password"`
	paramObj
}

func (r ZoneResourceUpdateParamsCredentialPlacementKeycardPassword) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceUpdateParamsCredentialPlacementKeycardPassword
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceUpdateParamsCredentialPlacementKeycardPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
//
// The properties In, Name are required.
type ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordPassword](
		"in", "header", "query",
	)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
//
// The properties In, Name are required.
type ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in,omitzero" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername) MarshalJSON() (data []byte, err error) {
	type shadow ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ZoneResourceUpdateParamsCredentialPlacementKeycardPasswordUsername](
		"in", "header", "query",
	)
}

// JWT header type for credentials minted by the zone issuer. Null uses the default
// (at+jwt).
type ZoneResourceUpdateParamsJwtTyp string

const (
	ZoneResourceUpdateParamsJwtTypAtJwt ZoneResourceUpdateParamsJwtTyp = "at+jwt"
	ZoneResourceUpdateParamsJwtTypJwt   ZoneResourceUpdateParamsJwtTyp = "JWT"
)

type ZoneResourceListParams struct {
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Filter resources by credential provider ID
	CredentialProviderID param.Opt[string] `query:"credentialProviderId,omitzero" json:"-"`
	// Backward-compatible alias for `filter[identifier]`: exact match on a single
	// resource identifier.
	Identifier param.Opt[string] `query:"identifier,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Slug  param.Opt[string] `query:"slug,omitzero" json:"-"`
	// Comma-separated sort fields. Prefix with - for descending. Allowed: created_at,
	// updated_at, name, identifier
	Sort   param.Opt[string]                 `query:"sort,omitzero" json:"-"`
	Expand ZoneResourceListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Resources that are not a dependency of this application. Repeatable (none of),
	// max 100.
	FilterDependencyOfApplicationIDNe ZoneResourceListParamsFilterDependencyOfApplicationIDNeUnion `query:"filter[dependency_of_application_id][ne],omitzero" json:"-"`
	// Restrict results to resources with this publicId. Repeatable, max 100. Mutually
	// exclusive with after/before.
	FilterID ZoneResourceListParamsFilterIDUnion `query:"filter[id],omitzero" json:"-"`
	// Filter by exact resource identifier
	FilterIdentifier ZoneResourceListParamsFilterIdentifierUnion `query:"filter[identifier],omitzero" json:"-"`
	// Filter by owner type: `platform` (Keycard-managed) or `customer` (org-created).
	//
	// Any of "platform", "customer".
	FilterOwnerType ZoneResourceListParamsFilterOwnerType `query:"filter[owner_type],omitzero" json:"-"`
	// Filter by exact resource slug
	FilterSlug ZoneResourceListParamsFilterSlugUnion `query:"filter[slug],omitzero" json:"-"`
	// Filter by trait. Repeated params are OR'd; each value is a single literal trait
	// (a comma is a literal character). Use `filter[traits][all]` for contains-all.
	FilterTraits ZoneResourceListParamsFilterTraitsUnion `query:"filter[traits],omitzero" json:"-"`
	// Search across name and identifier (substring match)
	Query ZoneResourceListParamsQueryUnion `query:"query[],omitzero" json:"-"`
	// Search by identifier (substring match)
	QueryIdentifier ZoneResourceListParamsQueryIdentifierUnion `query:"query[identifier],omitzero" json:"-"`
	// Search by name (substring match)
	QueryName ZoneResourceListParamsQueryNameUnion `query:"query[name],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneResourceListParams]'s query parameters as `url.Values`.
func (r ZoneResourceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneResourceListsExpandString)
	OfZoneResourceListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneResourceListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneResourceListParamsExpandString string

const (
	ZoneResourceListParamsExpandStringTotalCount         ZoneResourceListParamsExpandString = "total_count"
	ZoneResourceListParamsExpandStringCredentialProvider ZoneResourceListParamsExpandString = "credential_provider"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsFilterDependencyOfApplicationIDNeUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsFilterIDUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsFilterIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Filter by owner type: `platform` (Keycard-managed) or `customer` (org-created).
type ZoneResourceListParamsFilterOwnerType string

const (
	ZoneResourceListParamsFilterOwnerTypePlatform ZoneResourceListParamsFilterOwnerType = "platform"
	ZoneResourceListParamsFilterOwnerTypeCustomer ZoneResourceListParamsFilterOwnerType = "customer"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsFilterSlugUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsFilterTraitsUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsQueryUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsQueryIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneResourceListParamsQueryNameUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneResourceDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}
