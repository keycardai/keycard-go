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
)

// ZoneApplicationService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneApplicationService] method instead.
type ZoneApplicationService struct {
	Options      []option.RequestOption
	Dependencies ZoneApplicationDependencyService
	Roles        ZoneApplicationRoleService
}

// NewZoneApplicationService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneApplicationService(opts ...option.RequestOption) (r ZoneApplicationService) {
	r = ZoneApplicationService{}
	r.Options = opts
	r.Dependencies = NewZoneApplicationDependencyService(opts...)
	r.Roles = NewZoneApplicationRoleService(opts...)
	return
}

// Creates a new Application - a software system with an identity that can access
// Resources
func (r *ZoneApplicationService) New(ctx context.Context, zoneID string, body ZoneApplicationNewParams, opts ...option.RequestOption) (res *Application, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns details of a specific Application by ID
func (r *ZoneApplicationService) Get(ctx context.Context, id string, query ZoneApplicationGetParams, opts ...option.RequestOption) (res *Application, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s", url.PathEscape(query.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an Application's configuration and metadata
func (r *ZoneApplicationService) Update(ctx context.Context, id string, params ZoneApplicationUpdateParams, opts ...option.RequestOption) (res *Application, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of applications in the specified zone. Use cursor
// pagination via `after`/`before`. Sort: comma-separated field list; prefix with
// `-` for descending. Use `expand[]=total_count` to include the matching row
// count. Filter by exact slug via `filter[slug]` and by exact identifier via
// `filter[identifier]`. Search via `query[name]` / `query[identifier]` / `query[]`
// (substring match, OR'd across repeated values). `query[]` matches against name
// and identifier. Pass `filter[id]` (repeatable, max 100) to restrict results to a
// known set of applications — mutually exclusive with `after`/`before` (returns
// 400 if combined). When `filter[id]` is set, `limit` is ignored and the response
// contains every requested application that exists in the zone, in a single page.
// IDs not in the zone are silently omitted.
func (r *ZoneApplicationService) List(ctx context.Context, zoneID string, query ZoneApplicationListParams, opts ...option.RequestOption) (res *ZoneApplicationListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently deletes an application
func (r *ZoneApplicationService) Delete(ctx context.Context, id string, body ZoneApplicationDeleteParams, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("zones/%s/applications/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns a list of application credentials for a specific application
func (r *ZoneApplicationService) ListCredentials(ctx context.Context, id string, params ZoneApplicationListCredentialsParams, opts ...option.RequestOption) (res *ZoneApplicationListCredentialsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/application-credentials", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Returns a list of resources provided by an application
func (r *ZoneApplicationService) ListResources(ctx context.Context, id string, params ZoneApplicationListResourcesParams, opts ...option.RequestOption) (res *ZoneApplicationListResourcesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/applications/%s/resources", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// An Application is a software system with an associated identity that can access
// Resources. It may act on its own behalf (machine-to-machine) or on behalf of a
// user (delegated access).
type Application struct {
	// Unique identifier of the application
	ID string `json:"id" api:"required"`
	// Consent mode for the application. 'implicit' means consent is automatically
	// granted, 'required' means explicit user consent is needed.
	//
	// Any of "implicit", "required".
	Consent ApplicationConsent `json:"consent" api:"required"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Number of resource dependencies
	DependenciesCount int64 `json:"dependencies_count" api:"required"`
	// User specified identifier, unique within the zone
	Identifier string `json:"identifier" api:"required"`
	// Human-readable name
	Name string `json:"name" api:"required"`
	// Organization that owns this application
	OrganizationID string `json:"organization_id" api:"required"`
	// Who owns this application. Platform-owned applications cannot be modified via
	// API.
	//
	// Any of "platform", "customer".
	OwnerType ApplicationOwnerType `json:"owner_type" api:"required"`
	// URL-safe identifier, unique within the zone
	Slug string `json:"slug" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Zone this application belongs to
	ZoneID string `json:"zone_id" api:"required"`
	// Human-readable description
	Description string `json:"description" api:"nullable"`
	// Entity metadata
	Metadata Metadata `json:"metadata"`
	// Protocol-specific configuration
	Protocols ApplicationProtocols `json:"protocols" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Consent           respjson.Field
		CreatedAt         respjson.Field
		DependenciesCount respjson.Field
		Identifier        respjson.Field
		Name              respjson.Field
		OrganizationID    respjson.Field
		OwnerType         respjson.Field
		Slug              respjson.Field
		UpdatedAt         respjson.Field
		ZoneID            respjson.Field
		Description       respjson.Field
		Metadata          respjson.Field
		Protocols         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Application) RawJSON() string { return r.JSON.raw }
func (r *Application) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Consent mode for the application. 'implicit' means consent is automatically
// granted, 'required' means explicit user consent is needed.
type ApplicationConsent string

const (
	ApplicationConsentImplicit ApplicationConsent = "implicit"
	ApplicationConsentRequired ApplicationConsent = "required"
)

// Who owns this application. Platform-owned applications cannot be modified via
// API.
type ApplicationOwnerType string

const (
	ApplicationOwnerTypePlatform ApplicationOwnerType = "platform"
	ApplicationOwnerTypeCustomer ApplicationOwnerType = "customer"
)

// Protocol-specific configuration
type ApplicationProtocols struct {
	// OAuth 2.0 protocol configuration
	Oauth2 ApplicationProtocolsOauth2 `json:"oauth2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oauth2      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ApplicationProtocols) RawJSON() string { return r.JSON.raw }
func (r *ApplicationProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration
type ApplicationProtocolsOauth2 struct {
	// OAuth 2.0 post-logout redirect URIs for this application
	PostLogoutRedirectUris []string `json:"post_logout_redirect_uris" api:"nullable" format:"uri"`
	// OAuth 2.0 redirect URIs for this application
	RedirectUris []string `json:"redirect_uris" api:"nullable" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PostLogoutRedirectUris respjson.Field
		RedirectUris           respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ApplicationProtocolsOauth2) RawJSON() string { return r.JSON.raw }
func (r *ApplicationProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Entity metadata
type Metadata struct {
	// Documentation URL
	DocsURL string `json:"docs_url" format:"uri"`
	// Icon URL
	IconURL string `json:"icon_url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DocsURL     respjson.Field
		IconURL     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Metadata) RawJSON() string { return r.JSON.raw }
func (r *Metadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Metadata to a MetadataParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// MetadataParam.Overrides()
func (r Metadata) ToParam() MetadataParam {
	return param.Override[MetadataParam](json.RawMessage(r.RawJSON()))
}

// Entity metadata
type MetadataParam struct {
	// Documentation URL
	DocsURL param.Opt[string] `json:"docs_url,omitzero" format:"uri"`
	// Icon URL
	IconURL param.Opt[string] `json:"icon_url,omitzero" format:"uri"`
	paramObj
}

func (r MetadataParam) MarshalJSON() (data []byte, err error) {
	type shadow MetadataParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MetadataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Entity metadata (set to null or {} to remove metadata)
type MetadataUpdateParam struct {
	// Documentation URL (set to null to unset)
	DocsURL param.Opt[string] `json:"docs_url,omitzero" format:"uri"`
	// Icon URL (set to null to unset)
	IconURL param.Opt[string] `json:"icon_url,omitzero" format:"uri"`
	paramObj
}

func (r MetadataUpdateParam) MarshalJSON() (data []byte, err error) {
	type shadow MetadataUpdateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MetadataUpdateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationListResponse struct {
	Items []Application `json:"items" api:"required"`
	// Pagination information
	//
	// Deprecated: deprecated
	PageInfo PageInfoPagination `json:"page_info" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneApplicationListResponsePagination `json:"pagination" api:"required"`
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
func (r ZoneApplicationListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneApplicationListResponsePagination struct {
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
func (r ZoneApplicationListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationListCredentialsResponse struct {
	Items []CredentialUnion `json:"items" api:"required"`
	// Pagination information
	PageInfo PageInfoPagination `json:"page_info" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneApplicationListCredentialsResponsePagination `json:"pagination" api:"required"`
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
func (r ZoneApplicationListCredentialsResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListCredentialsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneApplicationListCredentialsResponsePagination struct {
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
func (r ZoneApplicationListCredentialsResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListCredentialsResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationListResourcesResponse struct {
	Items []Resource `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneApplicationListResourcesResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneApplicationListResourcesResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListResourcesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneApplicationListResourcesResponsePagination struct {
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
func (r ZoneApplicationListResourcesResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneApplicationListResourcesResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationNewParams struct {
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier string `json:"identifier" api:"required" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name string `json:"name" api:"required" format:"safe-text"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// Consent mode for the application. Defaults to 'required'.
	//
	// Any of "implicit", "required".
	Consent ZoneApplicationNewParamsConsent `json:"consent,omitzero"`
	// Dependencies of the application
	Dependencies []ZoneApplicationNewParamsDependency `json:"dependencies,omitzero"`
	// Entity metadata
	Metadata MetadataParam `json:"metadata,omitzero"`
	// Protocol-specific configuration for application creation
	Protocols ZoneApplicationNewParamsProtocols `json:"protocols,omitzero"`
	paramObj
}

func (r ZoneApplicationNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Consent mode for the application. Defaults to 'required'.
type ZoneApplicationNewParamsConsent string

const (
	ZoneApplicationNewParamsConsentImplicit ZoneApplicationNewParamsConsent = "implicit"
	ZoneApplicationNewParamsConsentRequired ZoneApplicationNewParamsConsent = "required"
)

// The property ID is required.
type ZoneApplicationNewParamsDependency struct {
	// Resource identifier
	ID   string            `json:"id" api:"required"`
	Type param.Opt[string] `json:"type,omitzero"`
	paramObj
}

func (r ZoneApplicationNewParamsDependency) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationNewParamsDependency
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationNewParamsDependency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration for application creation
type ZoneApplicationNewParamsProtocols struct {
	// OAuth 2.0 protocol configuration for application creation
	Oauth2 ZoneApplicationNewParamsProtocolsOauth2 `json:"oauth2,omitzero"`
	paramObj
}

func (r ZoneApplicationNewParamsProtocols) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationNewParamsProtocols
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationNewParamsProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration for application creation
type ZoneApplicationNewParamsProtocolsOauth2 struct {
	// OAuth 2.0 post-logout redirect URIs for this application
	PostLogoutRedirectUris []string `json:"post_logout_redirect_uris,omitzero" format:"uri"`
	// OAuth 2.0 redirect URIs for this application
	RedirectUris []string `json:"redirect_uris,omitzero" format:"uri"`
	paramObj
}

func (r ZoneApplicationNewParamsProtocolsOauth2) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationNewParamsProtocolsOauth2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationNewParamsProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneApplicationUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Human-readable description. Must not contain HTML tags (e.g. `<script>`,
	// `<div>`) or control characters.
	Description param.Opt[string] `json:"description,omitzero" format:"safe-text"`
	// User specified identifier, unique within the zone. Must not contain HTML tags
	// (e.g. `<script>`, `<div>`) or control characters.
	Identifier param.Opt[string] `json:"identifier,omitzero" format:"safe-text"`
	// Human-readable name. Must not contain HTML tags (e.g. `<script>`, `<div>`) or
	// control characters.
	Name param.Opt[string] `json:"name,omitzero" format:"safe-text"`
	// Entity metadata (set to null or {} to remove metadata)
	Metadata MetadataUpdateParam `json:"metadata,omitzero"`
	// Protocol-specific configuration for application update
	Protocols ZoneApplicationUpdateParamsProtocols `json:"protocols,omitzero"`
	// Consent mode for the application. 'implicit' means consent is automatically
	// granted, 'required' means explicit user consent is needed.
	//
	// Any of "implicit", "required".
	Consent ZoneApplicationUpdateParamsConsent `json:"consent,omitzero"`
	paramObj
}

func (r ZoneApplicationUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Consent mode for the application. 'implicit' means consent is automatically
// granted, 'required' means explicit user consent is needed.
type ZoneApplicationUpdateParamsConsent string

const (
	ZoneApplicationUpdateParamsConsentImplicit ZoneApplicationUpdateParamsConsent = "implicit"
	ZoneApplicationUpdateParamsConsentRequired ZoneApplicationUpdateParamsConsent = "required"
)

// Protocol-specific configuration for application update
type ZoneApplicationUpdateParamsProtocols struct {
	// OAuth 2.0 protocol configuration for application update
	Oauth2 ZoneApplicationUpdateParamsProtocolsOauth2 `json:"oauth2,omitzero"`
	paramObj
}

func (r ZoneApplicationUpdateParamsProtocols) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationUpdateParamsProtocols
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationUpdateParamsProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration for application update
type ZoneApplicationUpdateParamsProtocolsOauth2 struct {
	// OAuth 2.0 post-logout redirect URIs for this application (set to null or [] to
	// unset)
	PostLogoutRedirectUris []string `json:"post_logout_redirect_uris,omitzero" format:"uri"`
	// OAuth 2.0 redirect URIs for this application (set to null or [] to unset)
	RedirectUris []string `json:"redirect_uris,omitzero" format:"uri"`
	paramObj
}

func (r ZoneApplicationUpdateParamsProtocolsOauth2) MarshalJSON() (data []byte, err error) {
	type shadow ZoneApplicationUpdateParamsProtocolsOauth2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneApplicationUpdateParamsProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneApplicationListParams struct {
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before     param.Opt[string] `query:"before,omitzero" json:"-"`
	Identifier param.Opt[string] `query:"identifier,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Slug  param.Opt[string] `query:"slug,omitzero" json:"-"`
	// Comma-separated sort fields. Prefix with - for descending. Allowed: created_at,
	// name, identifier
	Sort   param.Opt[string]                    `query:"sort,omitzero" json:"-"`
	Expand ZoneApplicationListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Restrict results to applications with this publicId. Repeatable, max 100.
	// Mutually exclusive with after/before.
	FilterID ZoneApplicationListParamsFilterIDUnion `query:"filter[id],omitzero" json:"-"`
	// Filter by exact application identifier
	FilterIdentifier ZoneApplicationListParamsFilterIdentifierUnion `query:"filter[identifier],omitzero" json:"-"`
	// Filter by owner type: `platform` (Keycard-managed) or `customer` (org-created).
	//
	// Any of "platform", "customer".
	FilterOwnerType ZoneApplicationListParamsFilterOwnerType `query:"filter[owner_type],omitzero" json:"-"`
	// Exclude applications with this owner type, e.g.
	// `filter[owner_type][ne]=platform` returns only org-created applications.
	//
	// Any of "platform", "customer".
	FilterOwnerTypeNe ZoneApplicationListParamsFilterOwnerTypeNe `query:"filter[owner_type][ne],omitzero" json:"-"`
	// Filter by exact application slug
	FilterSlug ZoneApplicationListParamsFilterSlugUnion `query:"filter[slug],omitzero" json:"-"`
	// Search across name and identifier (substring match)
	Query ZoneApplicationListParamsQueryUnion `query:"query[],omitzero" json:"-"`
	// Search by identifier (substring match)
	QueryIdentifier ZoneApplicationListParamsQueryIdentifierUnion `query:"query[identifier],omitzero" json:"-"`
	// Search by name (substring match)
	QueryName ZoneApplicationListParamsQueryNameUnion `query:"query[name],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneApplicationListParams]'s query parameters as
// `url.Values`.
func (r ZoneApplicationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneApplicationListsExpandString)
	OfZoneApplicationListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneApplicationListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneApplicationListParamsExpandString string

const (
	ZoneApplicationListParamsExpandStringTotalCount ZoneApplicationListParamsExpandString = "total_count"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsFilterIDUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsFilterIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Filter by owner type: `platform` (Keycard-managed) or `customer` (org-created).
type ZoneApplicationListParamsFilterOwnerType string

const (
	ZoneApplicationListParamsFilterOwnerTypePlatform ZoneApplicationListParamsFilterOwnerType = "platform"
	ZoneApplicationListParamsFilterOwnerTypeCustomer ZoneApplicationListParamsFilterOwnerType = "customer"
)

// Exclude applications with this owner type, e.g.
// `filter[owner_type][ne]=platform` returns only org-created applications.
type ZoneApplicationListParamsFilterOwnerTypeNe string

const (
	ZoneApplicationListParamsFilterOwnerTypeNePlatform ZoneApplicationListParamsFilterOwnerTypeNe = "platform"
	ZoneApplicationListParamsFilterOwnerTypeNeCustomer ZoneApplicationListParamsFilterOwnerTypeNe = "customer"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsFilterSlugUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsQueryUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsQueryIdentifierUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListParamsQueryNameUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneApplicationDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneApplicationListCredentialsParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Maximum number of items to return
	Limit  param.Opt[int64]                                `query:"limit,omitzero" json:"-"`
	Expand ZoneApplicationListCredentialsParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneApplicationListCredentialsParams]'s query parameters as
// `url.Values`.
func (r ZoneApplicationListCredentialsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListCredentialsParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneApplicationListCredentialssExpandString)
	OfZoneApplicationListCredentialssExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneApplicationListCredentialssExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneApplicationListCredentialsParamsExpandString string

const (
	ZoneApplicationListCredentialsParamsExpandStringTotalCount ZoneApplicationListCredentialsParamsExpandString = "total_count"
)

type ZoneApplicationListResourcesParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit  param.Opt[int64]                              `query:"limit,omitzero" json:"-"`
	Expand ZoneApplicationListResourcesParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneApplicationListResourcesParams]'s query parameters as
// `url.Values`.
func (r ZoneApplicationListResourcesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneApplicationListResourcesParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneApplicationListResourcessExpandString)
	OfZoneApplicationListResourcessExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneApplicationListResourcessExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneApplicationListResourcesParamsExpandString string

const (
	ZoneApplicationListResourcesParamsExpandStringTotalCount         ZoneApplicationListResourcesParamsExpandString = "total_count"
	ZoneApplicationListResourcesParamsExpandStringCredentialProvider ZoneApplicationListResourcesParamsExpandString = "credential_provider"
)
