// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package keycard

import (
	"context"
	"encoding/json"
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
	"github.com/keycardai/keycard-go/shared/constant"
)

// ZoneApplicationDependencyService contains methods and other services that help
// with interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneApplicationDependencyService] method instead.
type ZoneApplicationDependencyService struct {
	Options []option.RequestOption
}

// NewZoneApplicationDependencyService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewZoneApplicationDependencyService(opts ...option.RequestOption) (r ZoneApplicationDependencyService) {
	r = ZoneApplicationDependencyService{}
	r.Options = opts
	return
}

// Retrieves a specific resource dependency of an application
func (r *ZoneApplicationDependencyService) Get(ctx context.Context, dependencyID string, query ZoneApplicationDependencyGetParams, opts ...option.RequestOption) (res *Resource, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if dependencyID == "" {
		err = errors.New("missing required dependencyId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/dependencies/%s", url.PathEscape(query.ZoneID), url.PathEscape(query.ID), url.PathEscape(dependencyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns resource dependencies for an application
func (r *ZoneApplicationDependencyService) List(ctx context.Context, id string, params ZoneApplicationDependencyListParams, opts ...option.RequestOption) (res *ZoneApplicationDependencyListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/dependencies", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Adds a resource dependency to an application
func (r *ZoneApplicationDependencyService) Add(ctx context.Context, dependencyID string, params ZoneApplicationDependencyAddParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return err
	}
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if dependencyID == "" {
		err = errors.New("missing required dependencyId parameter")
		return err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/dependencies/%s", url.PathEscape(params.ZoneID), url.PathEscape(params.ID), url.PathEscape(dependencyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, nil, opts...)
	return err
}

// Removes a resource dependency from an application
func (r *ZoneApplicationDependencyService) Remove(ctx context.Context, dependencyID string, body ZoneApplicationDependencyRemoveParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return err
	}
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if dependencyID == "" {
		err = errors.New("missing required dependencyId parameter")
		return err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/dependencies/%s", url.PathEscape(body.ZoneID), url.PathEscape(body.ID), url.PathEscape(dependencyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A Resource is a system that exposes protected information or functionality. It
// requires authentication of the requesting actor, which may be a user or
// application, before allowing access.
type Resource struct {
	// Unique identifier of the resource
	ID string `json:"id" api:"required"`
	// The expected type of client for this credential. Native clients must use
	// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
	// use https URLs and must not use localhost as the hostname.
	//
	// Any of "native", "web".
	ApplicationType ResourceApplicationType `json:"application_type" api:"required"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// How the resource's API takes a vault credential that cannot go out as `Bearer`
	// or `Basic`. `type` is `keycard-api-key` for an API key or `keycard-password` for
	// a username and password. Token exchange reads it only when the resource's
	// credential provider has type `keycard-vault`. Without it, the credential
	// provider or the vault secret's type decides the token type.
	CredentialPlacement ResourceCredentialPlacementUnion `json:"credential_placement" api:"required"`
	// User specified identifier, unique within the zone
	Identifier string `json:"identifier" api:"required"`
	// JWT header type for credentials minted by the zone issuer. Null uses the default
	// (at+jwt).
	//
	// Any of "at+jwt", "JWT".
	JwtTyp ResourceJwtTyp `json:"jwt_typ" api:"required"`
	// Human-readable name
	Name string `json:"name" api:"required"`
	// Organization that owns this resource
	OrganizationID string `json:"organization_id" api:"required"`
	// Who owns this resource. Platform-owned resources cannot be modified via API.
	//
	// Any of "platform", "customer".
	OwnerType ResourceOwnerType `json:"owner_type" api:"required"`
	// When true, the resource identifier is treated as a URI prefix, protecting all
	// URLs that share the identifier as a prefix at path/query/fragment boundaries.
	// Protocol and hostname must match exactly. When multiple prefix resources satisfy
	// an identifier query, the resource with the longest prefix is matched.
	Prefix bool `json:"prefix" api:"required"`
	// URL-safe identifier, unique within the zone
	Slug string `json:"slug" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Zone this resource belongs to
	ZoneID string `json:"zone_id" api:"required"`
	// An Application is a software system with an associated identity that can access
	// Resources. It may act on its own behalf (machine-to-machine) or on behalf of a
	// user (delegated access).
	//
	// Deprecated: deprecated
	Application Application `json:"application"`
	// ID of the application that provides this resource
	ApplicationID string `json:"application_id"`
	// Credential lifetime override in seconds. When set, overrides the default
	// credential lifetime for this resource. When absent, the default from the
	// provider or zone is used.
	CredentialLifetimeSeconds int64 `json:"credential_lifetime_seconds" api:"nullable"`
	// A Provider is a system that supplies access to Resources and allows actors
	// (Users or Applications) to authenticate.
	CredentialProvider Provider `json:"credential_provider"`
	// ID of the credential provider for this resource
	CredentialProviderID string `json:"credential_provider_id"`
	// Human-readable description
	Description string `json:"description" api:"nullable"`
	// Entity metadata
	Metadata Metadata `json:"metadata"`
	// Scopes supported by the resource
	Scopes []string `json:"scopes" api:"nullable"`
	// List of resource IDs that, when accessed, make this dependency available. Only
	// present when this resource is returned as a dependency.
	WhenAccessing []string `json:"when_accessing"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		ApplicationType           respjson.Field
		CreatedAt                 respjson.Field
		CredentialPlacement       respjson.Field
		Identifier                respjson.Field
		JwtTyp                    respjson.Field
		Name                      respjson.Field
		OrganizationID            respjson.Field
		OwnerType                 respjson.Field
		Prefix                    respjson.Field
		Slug                      respjson.Field
		UpdatedAt                 respjson.Field
		ZoneID                    respjson.Field
		Application               respjson.Field
		ApplicationID             respjson.Field
		CredentialLifetimeSeconds respjson.Field
		CredentialProvider        respjson.Field
		CredentialProviderID      respjson.Field
		Description               respjson.Field
		Metadata                  respjson.Field
		Scopes                    respjson.Field
		WhenAccessing             respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Resource) RawJSON() string { return r.JSON.raw }
func (r *Resource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The expected type of client for this credential. Native clients must use
// localhost URLs for redirect_uris or URIs with custom schemes. Web clients must
// use https URLs and must not use localhost as the hostname.
type ResourceApplicationType string

const (
	ResourceApplicationTypeNative ResourceApplicationType = "native"
	ResourceApplicationTypeWeb    ResourceApplicationType = "web"
)

// ResourceCredentialPlacementUnion contains all possible properties and values
// from [ResourceCredentialPlacementKeycardAPIKey],
// [ResourceCredentialPlacementKeycardPassword].
//
// Use the [ResourceCredentialPlacementUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ResourceCredentialPlacementUnion struct {
	// This field is from variant [ResourceCredentialPlacementKeycardAPIKey].
	In string `json:"in"`
	// This field is from variant [ResourceCredentialPlacementKeycardAPIKey].
	Name string `json:"name"`
	// Any of "keycard-api-key", "keycard-password".
	Type string `json:"type"`
	// This field is from variant [ResourceCredentialPlacementKeycardAPIKey].
	SchemeParameter string `json:"scheme_parameter"`
	// This field is from variant [ResourceCredentialPlacementKeycardPassword].
	Password ResourceCredentialPlacementKeycardPasswordPassword `json:"password"`
	// This field is from variant [ResourceCredentialPlacementKeycardPassword].
	Username ResourceCredentialPlacementKeycardPasswordUsername `json:"username"`
	JSON     struct {
		In              respjson.Field
		Name            respjson.Field
		Type            respjson.Field
		SchemeParameter respjson.Field
		Password        respjson.Field
		Username        respjson.Field
		raw             string
	} `json:"-"`
}

// anyResourceCredentialPlacement is implemented by each variant of
// [ResourceCredentialPlacementUnion] to add type safety for the return type of
// [ResourceCredentialPlacementUnion.AsAny]
type anyResourceCredentialPlacement interface {
	implResourceCredentialPlacementUnion()
}

func (ResourceCredentialPlacementKeycardAPIKey) implResourceCredentialPlacementUnion()   {}
func (ResourceCredentialPlacementKeycardPassword) implResourceCredentialPlacementUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := ResourceCredentialPlacementUnion.AsAny().(type) {
//	case keycard.ResourceCredentialPlacementKeycardAPIKey:
//	case keycard.ResourceCredentialPlacementKeycardPassword:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ResourceCredentialPlacementUnion) AsAny() anyResourceCredentialPlacement {
	switch u.Type {
	case "keycard-api-key":
		return u.AsKeycardAPIKey()
	case "keycard-password":
		return u.AsKeycardPassword()
	}
	return nil
}

func (u ResourceCredentialPlacementUnion) AsKeycardAPIKey() (v ResourceCredentialPlacementKeycardAPIKey) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ResourceCredentialPlacementUnion) AsKeycardPassword() (v ResourceCredentialPlacementKeycardPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ResourceCredentialPlacementUnion) RawJSON() string { return u.JSON.raw }

func (r *ResourceCredentialPlacementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How a client presents an API key. Token exchange returns it as `method` with the
// `Keycard-API-Key` token type, and leaves out `type`. A request with any other
// member fails with a 400.
type ResourceCredentialPlacementKeycardAPIKey struct {
	// Where the client presents the key. `header`, `query` and `cookie` send it under
	// `name`. `scheme` sends `Authorization: <name> <key>`. `query` is a last resort,
	// because URLs end up in logs.
	//
	// Any of "header", "query", "cookie", "scheme".
	In string `json:"in" api:"required"`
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
	// Token exchange issues the key as `Keycard-API-Key`.
	Type constant.KeycardAPIKey `json:"type" default:"keycard-api-key"`
	// Only with `in: scheme`: the parameter that holds the key, sent as
	// `Authorization: <name> <scheme_parameter>=<key>`. An authentication parameter
	// name, so an RFC 9110 `token` (§11.2).
	SchemeParameter string `json:"scheme_parameter"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		In              respjson.Field
		Name            respjson.Field
		Type            respjson.Field
		SchemeParameter respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResourceCredentialPlacementKeycardAPIKey) RawJSON() string { return r.JSON.raw }
func (r *ResourceCredentialPlacementKeycardAPIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How a client presents each value of a username and password, such as a client ID
// and secret. Token exchange returns it as `method` with the `Keycard-Password`
// token type, and leaves out `type`. The two values must not share an `in` and a
// `name`, ignoring case in `name`. A request with any other member fails with
// a 400.
type ResourceCredentialPlacementKeycardPassword struct {
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Password ResourceCredentialPlacementKeycardPasswordPassword `json:"password" api:"required"`
	// Token exchange issues the username and password as `Keycard-Password`.
	Type constant.KeycardPassword `json:"type" default:"keycard-password"`
	// Where a client presents one value of a username and password. A request with any
	// other member fails with a 400.
	Username ResourceCredentialPlacementKeycardPasswordUsername `json:"username" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Password    respjson.Field
		Type        respjson.Field
		Username    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResourceCredentialPlacementKeycardPassword) RawJSON() string { return r.JSON.raw }
func (r *ResourceCredentialPlacementKeycardPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
type ResourceCredentialPlacementKeycardPasswordPassword struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		In          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResourceCredentialPlacementKeycardPasswordPassword) RawJSON() string { return r.JSON.raw }
func (r *ResourceCredentialPlacementKeycardPasswordPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where a client presents one value of a username and password. A request with any
// other member fails with a 400.
type ResourceCredentialPlacementKeycardPasswordUsername struct {
	// Where the client presents the value.
	//
	// Any of "header", "query".
	In string `json:"in" api:"required"`
	// The name of the header or query parameter, as an RFC 9110 `token` (§5.6.2).
	// Header names are tokens by definition (§5.1). A query parameter name has no
	// grammar of its own (RFC 3986 §3.4), so IAM holds it to the same set. Clients
	// percent-encode it like any query parameter name. With `in: header`, it cannot be
	// a header the client or a proxy sets itself: a forbidden request header of the
	// Fetch standard, such as `Host`, `Content-Length`, `Cookie` or `Origin`, or a
	// name starting `Proxy-` or `Sec-`, nor `Forwarded` or a name starting
	// `X-Forwarded-`. Names match in any case.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		In          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResourceCredentialPlacementKeycardPasswordUsername) RawJSON() string { return r.JSON.raw }
func (r *ResourceCredentialPlacementKeycardPasswordUsername) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// JWT header type for credentials minted by the zone issuer. Null uses the default
// (at+jwt).
type ResourceJwtTyp string

const (
	ResourceJwtTypAtJwt ResourceJwtTyp = "at+jwt"
	ResourceJwtTypJwt   ResourceJwtTyp = "JWT"
)

// Who owns this resource. Platform-owned resources cannot be modified via API.
type ResourceOwnerType string

const (
	ResourceOwnerTypePlatform ResourceOwnerType = "platform"
	ResourceOwnerTypeCustomer ResourceOwnerType = "customer"
)

type ZoneApplicationDependencyListResponse struct {
	Items []Resource `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneApplicationDependencyListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneApplicationDependencyListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationDependencyListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneApplicationDependencyListResponsePagination struct {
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
func (r ZoneApplicationDependencyListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationDependencyListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationDependencyGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	ID     string `path:"id" api:"required" json:"-"`
	paramObj
}

type ZoneApplicationDependencyListParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit         param.Opt[int64]                               `query:"limit,omitzero" json:"-"`
	WhenAccessing param.Opt[string]                              `query:"when_accessing,omitzero" json:"-"`
	Expand        ZoneApplicationDependencyListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneApplicationDependencyListParams]'s query parameters as
// `url.Values`.
func (r ZoneApplicationDependencyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationDependencyListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneApplicationDependencyListsExpandString)
	OfZoneApplicationDependencyListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneApplicationDependencyListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneApplicationDependencyListParamsExpandString string

const (
	ZoneApplicationDependencyListParamsExpandStringTotalCount         ZoneApplicationDependencyListParamsExpandString = "total_count"
	ZoneApplicationDependencyListParamsExpandStringCredentialProvider ZoneApplicationDependencyListParamsExpandString = "credential_provider"
)

type ZoneApplicationDependencyAddParams struct {
	ZoneID        string   `path:"zoneId" api:"required" json:"-"`
	ID            string   `path:"id" api:"required" json:"-"`
	WhenAccessing []string `query:"when_accessing,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneApplicationDependencyAddParams]'s query parameters as
// `url.Values`.
func (r ZoneApplicationDependencyAddParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ZoneApplicationDependencyRemoveParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	ID     string `path:"id" api:"required" json:"-"`
	paramObj
}
