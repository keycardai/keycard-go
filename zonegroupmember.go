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
	shimjson "github.com/keycardai/keycard-go/internal/encoding/json"
	"github.com/keycardai/keycard-go/internal/requestconfig"
	"github.com/keycardai/keycard-go/option"
	"github.com/keycardai/keycard-go/packages/param"
	"github.com/keycardai/keycard-go/packages/respjson"
)

// ZoneGroupMemberService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneGroupMemberService] method instead.
type ZoneGroupMemberService struct {
	Options []option.RequestOption
}

// NewZoneGroupMemberService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneGroupMemberService(opts ...option.RequestOption) (r ZoneGroupMemberService) {
	r = ZoneGroupMemberService{}
	r.Options = opts
	return
}

// Returns a paginated list of the group's members. Use cursor pagination via
// `after`/`before`. Pass `expand[]=user` to embed each member's full user record
// and `expand[]=total_count` to include the matching row count. Pass `query[]`
// (repeatable, 1-255 chars) to search members by their user's email or `subject`
// (substring match, OR'd across repeated values). Pass `filter[id]` (repeatable,
// max 100) to restrict results to a known set of members by user ID — mutually
// exclusive with `after`/`before` (returns 400 if combined). When `filter[id]` is
// set, `limit` is ignored and the response contains every requested member that
// exists in the group, in a single page. IDs not in the group are silently
// omitted.
func (r *ZoneGroupMemberService) List(ctx context.Context, groupID string, params ZoneGroupMemberListParams, opts ...option.RequestOption) (res *ZoneGroupMemberListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if groupID == "" {
		err = errors.New("missing required groupId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/groups/%s/members", url.PathEscape(params.ZoneID), url.PathEscape(groupID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Adds a user to a group managed in Keycard. Membership of externally synced
// groups is not managed manually.
func (r *ZoneGroupMemberService) Add(ctx context.Context, groupID string, params ZoneGroupMemberAddParams, opts ...option.RequestOption) (res *GroupMember, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if groupID == "" {
		err = errors.New("missing required groupId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/groups/%s/members", url.PathEscape(params.ZoneID), url.PathEscape(groupID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Removes a user from a group managed in Keycard. Membership of externally synced
// groups is not managed manually. A member is identified by its user's ID.
func (r *ZoneGroupMemberService) Remove(ctx context.Context, userID string, body ZoneGroupMemberRemoveParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return err
	}
	if body.GroupID == "" {
		err = errors.New("missing required groupId parameter")
		return err
	}
	if userID == "" {
		err = errors.New("missing required userId parameter")
		return err
	}
	path := fmt.Sprintf("zones/%s/groups/%s/members/%s", url.PathEscape(body.ZoneID), url.PathEscape(body.GroupID), url.PathEscape(userID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A user's membership in a group
type GroupMember struct {
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// ID of the user
	UserID string `json:"user_id" api:"required"`
	// An authenticated user entity
	User GroupMemberUser `json:"user"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		UserID      respjson.Field
		User        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GroupMember) RawJSON() string { return r.JSON.raw }
func (r *GroupMember) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An authenticated user entity
type GroupMemberUser struct {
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
	Credentials []GroupMemberUserCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []GroupMemberUserGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []GroupMemberUserRoleAssignment `json:"role_assignments"`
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
func (r GroupMemberUser) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GroupMemberUserCredentialUnion contains all possible properties and values from
// [GroupMemberUserCredentialUserCredentialFederation],
// [GroupMemberUserCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type GroupMemberUserCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [GroupMemberUserCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant [GroupMemberUserCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant [GroupMemberUserCredentialUserCredentialFederation].
	Provider Provider `json:"provider"`
	// This field is from variant [GroupMemberUserCredentialUserCredentialFederation].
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

func (u GroupMemberUserCredentialUnion) AsUserCredentialFederation() (v GroupMemberUserCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u GroupMemberUserCredentialUnion) AsUserCredentialPassword() (v GroupMemberUserCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u GroupMemberUserCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *GroupMemberUserCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type GroupMemberUserCredentialUserCredentialFederation struct {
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
func (r GroupMemberUserCredentialUserCredentialFederation) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUserCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type GroupMemberUserCredentialUserCredentialPassword struct {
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
func (r GroupMemberUserCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUserCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type GroupMemberUserGroup struct {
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
func (r GroupMemberUserGroup) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUserGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type GroupMemberUserRoleAssignment struct {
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
	Scope GroupMemberUserRoleAssignmentScope `json:"scope" api:"required"`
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
func (r GroupMemberUserRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUserRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type GroupMemberUserRoleAssignmentScope struct {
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
func (r GroupMemberUserRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *GroupMemberUserRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Schema for adding a user to a group
//
// The property UserID is required.
type GroupMemberCreateParam struct {
	// ID of the user to add to the group
	UserID string `json:"user_id" api:"required"`
	paramObj
}

func (r GroupMemberCreateParam) MarshalJSON() (data []byte, err error) {
	type shadow GroupMemberCreateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GroupMemberCreateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneGroupMemberListResponse struct {
	Items []GroupMember `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneGroupMemberListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneGroupMemberListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneGroupMemberListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneGroupMemberListResponsePagination struct {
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
func (r ZoneGroupMemberListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneGroupMemberListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneGroupMemberListParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Maximum number of items to return
	Limit  param.Opt[int64]                     `query:"limit,omitzero" json:"-"`
	Expand ZoneGroupMemberListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Restrict results to the member with this user ID. Repeatable, max 100. Mutually
	// exclusive with after/before.
	FilterID ZoneGroupMemberListParamsFilterIDUnion `query:"filter[id],omitzero" json:"-"`
	// Search members by their user's email or `subject` (substring match)
	Query ZoneGroupMemberListParamsQueryUnion `query:"query[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneGroupMemberListParams]'s query parameters as
// `url.Values`.
func (r ZoneGroupMemberListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneGroupMemberListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneGroupMemberListsExpandString)
	OfZoneGroupMemberListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneGroupMemberListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneGroupMemberListParamsExpandString string

const (
	ZoneGroupMemberListParamsExpandStringTotalCount ZoneGroupMemberListParamsExpandString = "total_count"
	ZoneGroupMemberListParamsExpandStringUser       ZoneGroupMemberListParamsExpandString = "user"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneGroupMemberListParamsFilterIDUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneGroupMemberListParamsQueryUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneGroupMemberAddParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Schema for adding a user to a group
	GroupMemberCreate GroupMemberCreateParam
	paramObj
}

func (r ZoneGroupMemberAddParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.GroupMemberCreate)
}
func (r *ZoneGroupMemberAddParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneGroupMemberRemoveParams struct {
	ZoneID  string `path:"zoneId" api:"required" json:"-"`
	GroupID string `path:"groupId" api:"required" json:"-"`
	paramObj
}
