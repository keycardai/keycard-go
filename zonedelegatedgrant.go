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

// ZoneDelegatedGrantService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneDelegatedGrantService] method instead.
type ZoneDelegatedGrantService struct {
	Options []option.RequestOption
}

// NewZoneDelegatedGrantService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewZoneDelegatedGrantService(opts ...option.RequestOption) (r ZoneDelegatedGrantService) {
	r = ZoneDelegatedGrantService{}
	r.Options = opts
	return
}

// Returns details of a specific delegated grant by grant ID
func (r *ZoneDelegatedGrantService) Get(ctx context.Context, id string, query ZoneDelegatedGrantGetParams, opts ...option.RequestOption) (res *Grant, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/delegated-grants/%s", url.PathEscape(query.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Revokes an active delegated grant
func (r *ZoneDelegatedGrantService) Update(ctx context.Context, id string, params ZoneDelegatedGrantUpdateParams, opts ...option.RequestOption) (res *Grant, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/delegated-grants/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of delegated grants in the specified zone. Can be
// filtered by user, resource, or status. Use cursor pagination via
// `after`/`before`. Sort: comma-separated field list; prefix with `-` for
// descending. Use `expand[]=total_count` to include the matching row count.
func (r *ZoneDelegatedGrantService) List(ctx context.Context, zoneID string, query ZoneDelegatedGrantListParams, opts ...option.RequestOption) (res *ZoneDelegatedGrantListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/delegated-grants", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently revokes a delegated grant, removing the user's access to the
// protected resource
func (r *ZoneDelegatedGrantService) Delete(ctx context.Context, id string, body ZoneDelegatedGrantDeleteParams, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("zones/%s/delegated-grants/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// User authorization for a resource to be accessed on their behalf. The grant
// links the user, resource, and the provider that issued the grant.
type Grant struct {
	// Unique identifier of the delegated grant
	ID string `json:"id" api:"required"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Date when grant expires
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Organization that owns this grant
	OrganizationID string `json:"organization_id" api:"required"`
	// ID of the provider that issued this grant
	ProviderID string `json:"provider_id" api:"required"`
	// Indicates whether a refresh token is stored for this grant. Grants with refresh
	// tokens can be refreshed even after access token expiration.
	RefreshTokenSet bool `json:"refresh_token_set" api:"required"`
	// ID of resource receiving grant
	ResourceID string `json:"resource_id" api:"required"`
	// Granted OAuth scopes
	Scopes []string `json:"scopes" api:"required"`
	// Any of "active", "expired", "revoked".
	Status GrantStatus `json:"status" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Reference to the user granting permission
	UserID string `json:"user_id" api:"required"`
	// Zone this grant belongs to
	ZoneID string `json:"zone_id" api:"required"`
	// Whether the grant is currently active (deprecated - use status instead)
	//
	// Deprecated: deprecated
	Active bool `json:"active"`
	// A Provider is a system that supplies access to Resources and allows actors
	// (Users or Applications) to authenticate.
	//
	// Deprecated: deprecated
	Provider Provider `json:"provider"`
	// Timestamp when this grant's tokens were last refreshed. Omitted if grant was
	// never refreshed.
	RefreshedAt time.Time `json:"refreshed_at" format:"date-time"`
	// A Resource is a system that exposes protected information or functionality. It
	// requires authentication of the requesting actor, which may be a user or
	// application, before allowing access.
	//
	// Deprecated: deprecated
	Resource Resource `json:"resource"`
	// An authenticated user entity
	//
	// Deprecated: deprecated
	User GrantUser `json:"user"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		CreatedAt       respjson.Field
		ExpiresAt       respjson.Field
		OrganizationID  respjson.Field
		ProviderID      respjson.Field
		RefreshTokenSet respjson.Field
		ResourceID      respjson.Field
		Scopes          respjson.Field
		Status          respjson.Field
		UpdatedAt       respjson.Field
		UserID          respjson.Field
		ZoneID          respjson.Field
		Active          respjson.Field
		Provider        respjson.Field
		RefreshedAt     respjson.Field
		Resource        respjson.Field
		User            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Grant) RawJSON() string { return r.JSON.raw }
func (r *Grant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type GrantStatus string

const (
	GrantStatusActive  GrantStatus = "active"
	GrantStatusExpired GrantStatus = "expired"
	GrantStatusRevoked GrantStatus = "revoked"
)

// An authenticated user entity
//
// Deprecated: deprecated
type GrantUser struct {
	// Unique identifier of the user
	ID string `json:"id" api:"required"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Email address of the user
	Email string `json:"email" api:"required" format:"email"`
	// Whether the email address has been verified
	EmailVerified bool `json:"email_verified" api:"required"`
	// Whether the user is synced from an external directory over SCIM. When true the
	// user is directory-owned: `status` cannot be changed and the user cannot be
	// deleted through this API while the zone has `external_sync_enabled` set.
	External bool `json:"external" api:"required"`
	// Zone-scoped user identifier. Defaults to the user's Keycard ID. When the
	// provider has user_identifier_claim configured, the value is set from that claim
	// at user creation time.
	Identifier string `json:"identifier" api:"required"`
	// Organization that owns this user
	OrganizationID string `json:"organization_id" api:"required"`
	// Status of the user. Disabled users cannot authenticate.
	//
	// Any of "active", "disabled".
	Status string `json:"status" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Zone this user belongs to
	ZoneID string `json:"zone_id" api:"required"`
	// Date when the user was last authenticated
	AuthenticatedAt string `json:"authenticated_at"`
	// Deprecated: read a user's credentials from
	// `GET /zones/{zoneId}/users/{id}/credentials` instead. Authentication credentials
	// for this user. Returned by the list and single-user GET endpoints when
	// `expand[]=credentials` or `expand[]=credentials.provider` is set. The latter
	// also inlines the identity provider on federation credentials when available.
	//
	// Deprecated: deprecated
	Credentials []GrantUserCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []GrantUserGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []GrantUserRoleAssignment `json:"role_assignments"`
	// Session count for this user. Populated only when `expand[]=session_count` is set
	// on the listing endpoint.
	SessionCount int64 `json:"session_count"`
	// Subject identifier from the identity provider
	Subject string `json:"subject"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		CreatedAt       respjson.Field
		Email           respjson.Field
		EmailVerified   respjson.Field
		External        respjson.Field
		Identifier      respjson.Field
		OrganizationID  respjson.Field
		Status          respjson.Field
		UpdatedAt       respjson.Field
		ZoneID          respjson.Field
		AuthenticatedAt respjson.Field
		Credentials     respjson.Field
		GrantCount      respjson.Field
		Groups          respjson.Field
		Issuer          respjson.Field
		ProviderID      respjson.Field
		RoleAssignments respjson.Field
		SessionCount    respjson.Field
		Subject         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUser) RawJSON() string { return r.JSON.raw }
func (r *GrantUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GrantUserCredentialUnion contains all possible properties and values from
// [GrantUserCredentialUserCredentialFederation],
// [GrantUserCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type GrantUserCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [GrantUserCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant [GrantUserCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant [GrantUserCredentialUserCredentialFederation].
	Provider Provider `json:"provider"`
	// This field is from variant [GrantUserCredentialUserCredentialFederation].
	Subject string `json:"subject"`
	JSON    struct {
		CreatedAt  respjson.Field
		ProviderID respjson.Field
		Type       respjson.Field
		UpdatedAt  respjson.Field
		Issuer     respjson.Field
		Provider   respjson.Field
		Subject    respjson.Field
		raw        string
	} `json:"-"`
}

func (u GrantUserCredentialUnion) AsUserCredentialFederation() (v GrantUserCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u GrantUserCredentialUnion) AsUserCredentialPassword() (v GrantUserCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u GrantUserCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *GrantUserCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type GrantUserCredentialUserCredentialFederation struct {
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// ID of the identity provider backing this credential. `null` when the source
	// provider has been deleted.
	ProviderID string `json:"provider_id" api:"required"`
	// Any of "federation".
	Type string `json:"type" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Issuer identifier of the identity provider.
	Issuer string `json:"issuer"`
	// A Provider is a system that supplies access to Resources and allows actors
	// (Users or Applications) to authenticate.
	Provider Provider `json:"provider"`
	// Subject identifier from the identity provider.
	Subject string `json:"subject"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		ProviderID  respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		Issuer      respjson.Field
		Provider    respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUserCredentialUserCredentialFederation) RawJSON() string { return r.JSON.raw }
func (r *GrantUserCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type GrantUserCredentialUserCredentialPassword struct {
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Any of "password".
	Type string `json:"type" api:"required"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUserCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *GrantUserCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type GrantUserGroup struct {
	// Unique identifier of the group
	ID string `json:"id" api:"required"`
	// Whether the group is synced from an external directory. When true the group is
	// directory-owned and its membership is read-only; when false it is managed in
	// Keycard.
	External bool `json:"external" api:"required"`
	// Issuer of the external directory the group was synced from. `null` for groups
	// managed in Keycard. Read-only: set by external sync, never by the caller.
	ExternalIssuer string `json:"external_issuer" api:"required"`
	// Zone-unique slug that policy rules match on.
	Identifier string `json:"identifier" api:"required"`
	// Human-readable group name
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		External       respjson.Field
		ExternalIssuer respjson.Field
		Identifier     respjson.Field
		Name           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUserGroup) RawJSON() string { return r.JSON.raw }
func (r *GrantUserGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type GrantUserRoleAssignment struct {
	// ID of the assigned role
	RoleID string `json:"role_id" api:"required"`
	// Role identifier: a lowercase slug (letters and digits separated by single
	// hyphens or underscores), unique per owner type within a zone. Role identifiers
	// surface in policy evaluation, so the slug restriction keeps them unambiguous in
	// policy text.
	RoleIdentifier string `json:"role_identifier" api:"required"`
	// Owner type of the granted role. Disambiguates roles that share an identifier
	// across owner types.
	//
	// Any of "platform", "customer".
	RoleOwnerType string `json:"role_owner_type" api:"required"`
	// The resource this grant is scoped to, or null when the grant is unscoped
	// (applies to the owning zone itself).
	Scope GrantUserRoleAssignmentScope `json:"scope" api:"required"`
	// The principal that holds this grant: `user` when assigned directly to the user,
	// or `group` when inherited through group membership.
	//
	// Any of "user", "group".
	Source string `json:"source" api:"required"`
	// ID of the group this grant is inherited from. Present only when `source` is
	// `group`.
	GroupID string `json:"group_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RoleID         respjson.Field
		RoleIdentifier respjson.Field
		RoleOwnerType  respjson.Field
		Scope          respjson.Field
		Source         respjson.Field
		GroupID        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUserRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *GrantUserRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type GrantUserRoleAssignmentScope struct {
	// The ID of the scoped resource.
	ID string `json:"id" api:"required"`
	// The kind of resource this grant is scoped to (e.g. `zone`).
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GrantUserRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *GrantUserRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneDelegatedGrantListResponse struct {
	Items []Grant `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneDelegatedGrantListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneDelegatedGrantListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneDelegatedGrantListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneDelegatedGrantListResponsePagination struct {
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
func (r ZoneDelegatedGrantListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneDelegatedGrantListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneDelegatedGrantGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneDelegatedGrantUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Any of "revoked".
	Status ZoneDelegatedGrantUpdateParamsStatus `json:"status,omitzero" api:"required"`
	paramObj
}

func (r ZoneDelegatedGrantUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneDelegatedGrantUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneDelegatedGrantUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneDelegatedGrantUpdateParamsStatus string

const (
	ZoneDelegatedGrantUpdateParamsStatusRevoked ZoneDelegatedGrantUpdateParamsStatus = "revoked"
)

type ZoneDelegatedGrantListParams struct {
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by resource ID
	ResourceID param.Opt[string] `query:"resource_id,omitzero" json:"-"`
	// Comma-separated sort fields. Prefix with - for descending. Allowed: created_at,
	// status. Defaults to -created_at. status sorts active, expired, then revoked
	// (-status reverses this order). Use status,-created_at to group active grants
	// first with newest first within each status.
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by user ID
	UserID param.Opt[string] `query:"user_id,omitzero" json:"-"`
	// Any of "true".
	Active ZoneDelegatedGrantListParamsActive      `query:"active,omitzero" json:"-"`
	Expand ZoneDelegatedGrantListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Any of "active", "expired", "revoked".
	Status ZoneDelegatedGrantListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneDelegatedGrantListParams]'s query parameters as
// `url.Values`.
func (r ZoneDelegatedGrantListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ZoneDelegatedGrantListParamsActive string

const (
	ZoneDelegatedGrantListParamsActiveTrue ZoneDelegatedGrantListParamsActive = "true"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneDelegatedGrantListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneDelegatedGrantListsExpandString)
	OfZoneDelegatedGrantListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneDelegatedGrantListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneDelegatedGrantListParamsExpandString string

const (
	ZoneDelegatedGrantListParamsExpandStringTotalCount ZoneDelegatedGrantListParamsExpandString = "total_count"
)

type ZoneDelegatedGrantListParamsStatus string

const (
	ZoneDelegatedGrantListParamsStatusActive  ZoneDelegatedGrantListParamsStatus = "active"
	ZoneDelegatedGrantListParamsStatusExpired ZoneDelegatedGrantListParamsStatus = "expired"
	ZoneDelegatedGrantListParamsStatusRevoked ZoneDelegatedGrantListParamsStatus = "revoked"
)

type ZoneDelegatedGrantDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}
