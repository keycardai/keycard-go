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

// ZoneUserService contains methods and other services that help with interacting
// with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneUserService] method instead.
type ZoneUserService struct {
	Options []option.RequestOption
	// Manage role assignments for users in a zone.
	Roles ZoneUserRoleService
}

// NewZoneUserService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneUserService(opts ...option.RequestOption) (r ZoneUserService) {
	r = ZoneUserService{}
	r.Options = opts
	r.Roles = NewZoneUserRoleService(opts...)
	return
}

// Returns details of a specific user by user ID. Use `expand[]=role-assignments`
// for the user's structured role grants and `expand[]=groups` for the user's group
// memberships. Role grants are direct only by default, each tagged with `source`;
// use `role_source=all` to also include group-inherited. Use
// `expand[]=credentials` to include the user's authentication credentials without
// inlining providers, or `expand[]=credentials.provider` to also inline the full
// identity provider on each federation credential. Both credential expansions are
// deprecated: use `GET /zones/{zoneId}/users/{id}/credentials` instead.
func (r *ZoneUserService) Get(ctx context.Context, id string, params ZoneUserGetParams, opts ...option.RequestOption) (res *ZoneUserGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/users/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Update a user
func (r *ZoneUserService) Update(ctx context.Context, id string, params ZoneUserUpdateParams, opts ...option.RequestOption) (res *ZoneUserUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/users/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of users in the specified zone.
//
// Use cursor pagination via `after`/`before`. Sort: comma-separated field list;
// prefix with `-` for descending. Use `expand[]=total_count` to include the
// matching row count, `expand[]=session_count` to include per-user session counts,
// `expand[]=grant_count` to include per-user delegated-grant counts,
// `expand[]=role-assignments` to include each user's structured role grants
// (direct grants only by default, each tagged with `source`; use `role_source=all`
// to also include group-inherited), `expand[]=groups` to include each user's group
// memberships, `expand[]=credentials` to include each user's authentication
// credentials (each with its `provider_id`), and `expand[]=credentials.provider`
// to additionally inline the full identity provider on each federation credential.
// The `credentials` and `credentials.provider` expansions are deprecated: read a
// user's credentials from `GET /zones/{zoneId}/users/{id}/credentials`. Filter by
// exact email via `filter[email]` and by exact identifier via
// `filter[identifier]`; restrict to members of a group via `filter[groups]`
// (repeatable, OR'd across values); restrict to users granted a role via
// `filter[role]` (role identifier, repeatable up to 100, OR'd across values;
// matches direct grants by default — pass `role_source=group` or `role_source=all`
// for group-inherited grants, and `filter[role_scope]=unscoped|scoped` to restrict
// by grant scope); pass `filter[external]=false` for only users managed in Keycard
// or `filter[external]=true` for only users provisioned by an external directory
// (omit to list both); match exactly on the user's `subject` and `issuer` via
// `filter[subject]` and `filter[issuer]` (each repeatable and OR'd across values;
// AND'd with each other); search via `query[email]` / `query[subject]` / `query[]`
// (substring match, OR'd across repeated values). `query[]` matches against email
// and the user's `subject`. Pass `filter[id]` (repeatable, max 100) to restrict
// results to a known set of users — mutually exclusive with `after`/`before`
// (returns 400 if combined). When `filter[id]` is set, `limit` is ignored and the
// response contains every requested user that exists in the zone, in a single
// page. IDs not in the zone are silently omitted.
func (r *ZoneUserService) List(ctx context.Context, zoneID string, query ZoneUserListParams, opts ...option.RequestOption) (res *ZoneUserListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/users", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Delete a user
func (r *ZoneUserService) Delete(ctx context.Context, id string, body ZoneUserDeleteParams, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("zones/%s/users/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// An authenticated user entity
type User struct {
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
	Status UserStatus `json:"status" api:"required"`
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
	Credentials []UserCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []UserGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []UserRoleAssignment `json:"role_assignments"`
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
func (r User) RawJSON() string { return r.JSON.raw }
func (r *User) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the user. Disabled users cannot authenticate.
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

// UserCredentialUnion contains all possible properties and values from
// [UserCredentialUserCredentialFederation],
// [UserCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type UserCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [UserCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant [UserCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant [UserCredentialUserCredentialFederation].
	Provider Provider `json:"provider"`
	// This field is from variant [UserCredentialUserCredentialFederation].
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

func (u UserCredentialUnion) AsUserCredentialFederation() (v UserCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UserCredentialUnion) AsUserCredentialPassword() (v UserCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u UserCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *UserCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type UserCredentialUserCredentialFederation struct {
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
func (r UserCredentialUserCredentialFederation) RawJSON() string { return r.JSON.raw }
func (r *UserCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type UserCredentialUserCredentialPassword struct {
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
func (r UserCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *UserCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type UserGroup struct {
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
func (r UserGroup) RawJSON() string { return r.JSON.raw }
func (r *UserGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type UserRoleAssignment struct {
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
	Scope UserRoleAssignmentScope `json:"scope" api:"required"`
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
func (r UserRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *UserRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type UserRoleAssignmentScope struct {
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
func (r UserRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *UserRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An authenticated user entity
type ZoneUserGetResponse struct {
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
	Status ZoneUserGetResponseStatus `json:"status" api:"required"`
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
	Credentials []ZoneUserGetResponseCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []ZoneUserGetResponseGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []ZoneUserGetResponseRoleAssignment `json:"role_assignments"`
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
func (r ZoneUserGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the user. Disabled users cannot authenticate.
type ZoneUserGetResponseStatus string

const (
	ZoneUserGetResponseStatusActive   ZoneUserGetResponseStatus = "active"
	ZoneUserGetResponseStatusDisabled ZoneUserGetResponseStatus = "disabled"
)

// ZoneUserGetResponseCredentialUnion contains all possible properties and values
// from [ZoneUserGetResponseCredentialUserCredentialFederation],
// [ZoneUserGetResponseCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ZoneUserGetResponseCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant
	// [ZoneUserGetResponseCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant
	// [ZoneUserGetResponseCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant
	// [ZoneUserGetResponseCredentialUserCredentialFederation].
	Provider ZoneUserGetResponseCredentialUserCredentialFederationProvider `json:"provider"`
	// This field is from variant
	// [ZoneUserGetResponseCredentialUserCredentialFederation].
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

func (u ZoneUserGetResponseCredentialUnion) AsUserCredentialFederation() (v ZoneUserGetResponseCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ZoneUserGetResponseCredentialUnion) AsUserCredentialPassword() (v ZoneUserGetResponseCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ZoneUserGetResponseCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *ZoneUserGetResponseCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type ZoneUserGetResponseCredentialUserCredentialFederation struct {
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
	// The identity provider backing this credential. Populated only when the provider
	// expansion is requested (`expand[]=provider` on the user credentials list, or the
	// deprecated `expand[]=credentials.provider` on users) and the credential
	// references an existing provider.
	Provider ZoneUserGetResponseCredentialUserCredentialFederationProvider `json:"provider"`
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
func (r ZoneUserGetResponseCredentialUserCredentialFederation) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponseCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The identity provider backing this credential. Populated only when the provider
// expansion is requested (`expand[]=provider` on the user credentials list, or the
// deprecated `expand[]=credentials.provider` on users) and the credential
// references an existing provider.
type ZoneUserGetResponseCredentialUserCredentialFederationProvider struct {
	ID             string    `json:"id" api:"required"`
	CreatedAt      time.Time `json:"created_at" api:"required" format:"date-time"`
	Identifier     string    `json:"identifier" api:"required"`
	Name           string    `json:"name" api:"required"`
	OrganizationID string    `json:"organization_id" api:"required"`
	// Any of "platform", "customer".
	OwnerType       string    `json:"owner_type" api:"required"`
	Slug            string    `json:"slug" api:"required"`
	UpdatedAt       time.Time `json:"updated_at" api:"required" format:"date-time"`
	ZoneID          string    `json:"zone_id" api:"required"`
	ClientID        string    `json:"client_id" api:"nullable"`
	ClientSecretSet bool      `json:"client_secret_set"`
	Description     string    `json:"description" api:"nullable"`
	// Provider metadata
	Metadata ZoneUserGetResponseCredentialUserCredentialFederationProviderMetadata `json:"metadata" api:"nullable"`
	// Protocol-specific configuration
	Protocols ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocols `json:"protocols" api:"nullable"`
	// Any of "external", "keycard-vault", "keycard-sts".
	Type string `json:"type"`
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
func (r ZoneUserGetResponseCredentialUserCredentialFederationProvider) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProvider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider metadata
type ZoneUserGetResponseCredentialUserCredentialFederationProviderMetadata struct {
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
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderMetadata) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration
type ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocols struct {
	// OAuth 2.0 protocol configuration
	Oauth2 ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2 `json:"oauth2" api:"nullable"`
	// OpenID Connect protocol configuration
	Openid ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOpenid `json:"openid" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oauth2      respjson.Field
		Openid      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocols) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration
type ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2 struct {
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
	Jwks                 ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks `json:"jwks" api:"nullable"`
	JwksUri              string                                                                           `json:"jwks_uri" api:"nullable" format:"uri"`
	RegistrationEndpoint string                                                                           `json:"registration_endpoint" api:"nullable" format:"uri"`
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
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
type ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks struct {
	Keys []ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey `json:"keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Keys        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
type ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey struct {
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
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration
type ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOpenid struct {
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
func (r ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOpenid) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserGetResponseCredentialUserCredentialFederationProviderProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type ZoneUserGetResponseCredentialUserCredentialPassword struct {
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
func (r ZoneUserGetResponseCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponseCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type ZoneUserGetResponseGroup struct {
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
func (r ZoneUserGetResponseGroup) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponseGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type ZoneUserGetResponseRoleAssignment struct {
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
	Scope ZoneUserGetResponseRoleAssignmentScope `json:"scope" api:"required"`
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
func (r ZoneUserGetResponseRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponseRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type ZoneUserGetResponseRoleAssignmentScope struct {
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
func (r ZoneUserGetResponseRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserGetResponseRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An authenticated user entity
type ZoneUserUpdateResponse struct {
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
	Status ZoneUserUpdateResponseStatus `json:"status" api:"required"`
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
	Credentials []ZoneUserUpdateResponseCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []ZoneUserUpdateResponseGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []ZoneUserUpdateResponseRoleAssignment `json:"role_assignments"`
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
func (r ZoneUserUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the user. Disabled users cannot authenticate.
type ZoneUserUpdateResponseStatus string

const (
	ZoneUserUpdateResponseStatusActive   ZoneUserUpdateResponseStatus = "active"
	ZoneUserUpdateResponseStatusDisabled ZoneUserUpdateResponseStatus = "disabled"
)

// ZoneUserUpdateResponseCredentialUnion contains all possible properties and
// values from [ZoneUserUpdateResponseCredentialUserCredentialFederation],
// [ZoneUserUpdateResponseCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ZoneUserUpdateResponseCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant
	// [ZoneUserUpdateResponseCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant
	// [ZoneUserUpdateResponseCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant
	// [ZoneUserUpdateResponseCredentialUserCredentialFederation].
	Provider ZoneUserUpdateResponseCredentialUserCredentialFederationProvider `json:"provider"`
	// This field is from variant
	// [ZoneUserUpdateResponseCredentialUserCredentialFederation].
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

func (u ZoneUserUpdateResponseCredentialUnion) AsUserCredentialFederation() (v ZoneUserUpdateResponseCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ZoneUserUpdateResponseCredentialUnion) AsUserCredentialPassword() (v ZoneUserUpdateResponseCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ZoneUserUpdateResponseCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *ZoneUserUpdateResponseCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type ZoneUserUpdateResponseCredentialUserCredentialFederation struct {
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
	// The identity provider backing this credential. Populated only when the provider
	// expansion is requested (`expand[]=provider` on the user credentials list, or the
	// deprecated `expand[]=credentials.provider` on users) and the credential
	// references an existing provider.
	Provider ZoneUserUpdateResponseCredentialUserCredentialFederationProvider `json:"provider"`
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederation) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The identity provider backing this credential. Populated only when the provider
// expansion is requested (`expand[]=provider` on the user credentials list, or the
// deprecated `expand[]=credentials.provider` on users) and the credential
// references an existing provider.
type ZoneUserUpdateResponseCredentialUserCredentialFederationProvider struct {
	ID             string    `json:"id" api:"required"`
	CreatedAt      time.Time `json:"created_at" api:"required" format:"date-time"`
	Identifier     string    `json:"identifier" api:"required"`
	Name           string    `json:"name" api:"required"`
	OrganizationID string    `json:"organization_id" api:"required"`
	// Any of "platform", "customer".
	OwnerType       string    `json:"owner_type" api:"required"`
	Slug            string    `json:"slug" api:"required"`
	UpdatedAt       time.Time `json:"updated_at" api:"required" format:"date-time"`
	ZoneID          string    `json:"zone_id" api:"required"`
	ClientID        string    `json:"client_id" api:"nullable"`
	ClientSecretSet bool      `json:"client_secret_set"`
	Description     string    `json:"description" api:"nullable"`
	// Provider metadata
	Metadata ZoneUserUpdateResponseCredentialUserCredentialFederationProviderMetadata `json:"metadata" api:"nullable"`
	// Protocol-specific configuration
	Protocols ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocols `json:"protocols" api:"nullable"`
	// Any of "external", "keycard-vault", "keycard-sts".
	Type string `json:"type"`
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProvider) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProvider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider metadata
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderMetadata struct {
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderMetadata) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocols struct {
	// OAuth 2.0 protocol configuration
	Oauth2 ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2 `json:"oauth2" api:"nullable"`
	// OpenID Connect protocol configuration
	Openid ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOpenid `json:"openid" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oauth2      respjson.Field
		Openid      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocols) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2 struct {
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
	Jwks                 ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks `json:"jwks" api:"nullable"`
	JwksUri              string                                                                              `json:"jwks_uri" api:"nullable" format:"uri"`
	RegistrationEndpoint string                                                                              `json:"registration_endpoint" api:"nullable" format:"uri"`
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks struct {
	Keys []ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey `json:"keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Keys        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey struct {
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration
type ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOpenid struct {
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
func (r ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOpenid) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserUpdateResponseCredentialUserCredentialFederationProviderProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type ZoneUserUpdateResponseCredentialUserCredentialPassword struct {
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
func (r ZoneUserUpdateResponseCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponseCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type ZoneUserUpdateResponseGroup struct {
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
func (r ZoneUserUpdateResponseGroup) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponseGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type ZoneUserUpdateResponseRoleAssignment struct {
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
	Scope ZoneUserUpdateResponseRoleAssignmentScope `json:"scope" api:"required"`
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
func (r ZoneUserUpdateResponseRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponseRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type ZoneUserUpdateResponseRoleAssignmentScope struct {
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
func (r ZoneUserUpdateResponseRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserUpdateResponseRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneUserListResponse struct {
	Items []ZoneUserListResponseItem `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneUserListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An authenticated user entity
type ZoneUserListResponseItem struct {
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
	Credentials []ZoneUserListResponseItemCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []ZoneUserListResponseItemGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []ZoneUserListResponseItemRoleAssignment `json:"role_assignments"`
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
func (r ZoneUserListResponseItem) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ZoneUserListResponseItemCredentialUnion contains all possible properties and
// values from [ZoneUserListResponseItemCredentialUserCredentialFederation],
// [ZoneUserListResponseItemCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ZoneUserListResponseItemCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant
	// [ZoneUserListResponseItemCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant
	// [ZoneUserListResponseItemCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant
	// [ZoneUserListResponseItemCredentialUserCredentialFederation].
	Provider ZoneUserListResponseItemCredentialUserCredentialFederationProvider `json:"provider"`
	// This field is from variant
	// [ZoneUserListResponseItemCredentialUserCredentialFederation].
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

func (u ZoneUserListResponseItemCredentialUnion) AsUserCredentialFederation() (v ZoneUserListResponseItemCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ZoneUserListResponseItemCredentialUnion) AsUserCredentialPassword() (v ZoneUserListResponseItemCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ZoneUserListResponseItemCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *ZoneUserListResponseItemCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type ZoneUserListResponseItemCredentialUserCredentialFederation struct {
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
	// The identity provider backing this credential. Populated only when the provider
	// expansion is requested (`expand[]=provider` on the user credentials list, or the
	// deprecated `expand[]=credentials.provider` on users) and the credential
	// references an existing provider.
	Provider ZoneUserListResponseItemCredentialUserCredentialFederationProvider `json:"provider"`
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederation) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The identity provider backing this credential. Populated only when the provider
// expansion is requested (`expand[]=provider` on the user credentials list, or the
// deprecated `expand[]=credentials.provider` on users) and the credential
// references an existing provider.
type ZoneUserListResponseItemCredentialUserCredentialFederationProvider struct {
	ID             string    `json:"id" api:"required"`
	CreatedAt      time.Time `json:"created_at" api:"required" format:"date-time"`
	Identifier     string    `json:"identifier" api:"required"`
	Name           string    `json:"name" api:"required"`
	OrganizationID string    `json:"organization_id" api:"required"`
	// Any of "platform", "customer".
	OwnerType       string    `json:"owner_type" api:"required"`
	Slug            string    `json:"slug" api:"required"`
	UpdatedAt       time.Time `json:"updated_at" api:"required" format:"date-time"`
	ZoneID          string    `json:"zone_id" api:"required"`
	ClientID        string    `json:"client_id" api:"nullable"`
	ClientSecretSet bool      `json:"client_secret_set"`
	Description     string    `json:"description" api:"nullable"`
	// Provider metadata
	Metadata ZoneUserListResponseItemCredentialUserCredentialFederationProviderMetadata `json:"metadata" api:"nullable"`
	// Protocol-specific configuration
	Protocols ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocols `json:"protocols" api:"nullable"`
	// Any of "external", "keycard-vault", "keycard-sts".
	Type string `json:"type"`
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProvider) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProvider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider metadata
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderMetadata struct {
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderMetadata) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Protocol-specific configuration
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocols struct {
	// OAuth 2.0 protocol configuration
	Oauth2 ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2 `json:"oauth2" api:"nullable"`
	// OpenID Connect protocol configuration
	Openid ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOpenid `json:"openid" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Oauth2      respjson.Field
		Openid      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocols) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocols) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OAuth 2.0 protocol configuration
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2 struct {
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
	Jwks                 ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2Jwks `json:"jwks" api:"nullable"`
	JwksUri              string                                                                                `json:"jwks_uri" api:"nullable" format:"uri"`
	RegistrationEndpoint string                                                                                `json:"registration_endpoint" api:"nullable" format:"uri"`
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inline JSON Web Key Set (RFC 7517) used to verify the provider's tokens instead
// of fetching jwks_uri or discovery, for issuers Keycard can't reach, such as a
// local Kubernetes cluster. Mutually exclusive with jwks_uri. Keys stay trusted
// until removed, so add a rotated key before the issuer signs with it.
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2Jwks struct {
	Keys []ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey `json:"keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Keys        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2Jwks) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A public JSON Web Key (RFC 7517). Members beyond those listed, such as n and e,
// or crv, x and y, are kept as given. Private key material is rejected.
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey struct {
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOauth2JwksKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpenID Connect protocol configuration
type ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOpenid struct {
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
func (r ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOpenid) RawJSON() string {
	return r.JSON.raw
}
func (r *ZoneUserListResponseItemCredentialUserCredentialFederationProviderProtocolsOpenid) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type ZoneUserListResponseItemCredentialUserCredentialPassword struct {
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
func (r ZoneUserListResponseItemCredentialUserCredentialPassword) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponseItemCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type ZoneUserListResponseItemGroup struct {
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
func (r ZoneUserListResponseItemGroup) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponseItemGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type ZoneUserListResponseItemRoleAssignment struct {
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
	Scope ZoneUserListResponseItemRoleAssignmentScope `json:"scope" api:"required"`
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
func (r ZoneUserListResponseItemRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponseItemRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type ZoneUserListResponseItemRoleAssignmentScope struct {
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
func (r ZoneUserListResponseItemRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponseItemRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneUserListResponsePagination struct {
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
func (r ZoneUserListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneUserListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneUserGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Any of "role-assignments", "groups", "credentials", "credentials.provider".
	Expand []string `query:"expand,omitzero" json:"-"`
	// Any of "user", "group", "all".
	RoleSource ZoneUserGetParamsRoleSource `query:"role_source,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneUserGetParams]'s query parameters as `url.Values`.
func (r ZoneUserGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ZoneUserGetParamsRoleSource string

const (
	ZoneUserGetParamsRoleSourceUser  ZoneUserGetParamsRoleSource = "user"
	ZoneUserGetParamsRoleSourceGroup ZoneUserGetParamsRoleSource = "group"
	ZoneUserGetParamsRoleSourceAll   ZoneUserGetParamsRoleSource = "all"
)

type ZoneUserUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Zone-scoped user identifier
	Identifier param.Opt[string] `json:"identifier,omitzero" format:"safe-text"`
	// Status of the user. Set to `disabled` to prevent the user from authenticating
	// and revoke their active sessions, or `active` to re-enable.
	//
	// Any of "active", "disabled".
	Status ZoneUserUpdateParamsStatus `json:"status,omitzero"`
	paramObj
}

func (r ZoneUserUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneUserUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneUserUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the user. Set to `disabled` to prevent the user from authenticating
// and revoke their active sessions, or `active` to re-enable.
type ZoneUserUpdateParamsStatus string

const (
	ZoneUserUpdateParamsStatusActive   ZoneUserUpdateParamsStatus = "active"
	ZoneUserUpdateParamsStatusDisabled ZoneUserUpdateParamsStatus = "disabled"
)

type ZoneUserListParams struct {
	After          param.Opt[string] `query:"after,omitzero" json:"-"`
	Before         param.Opt[string] `query:"before,omitzero" json:"-"`
	FilterExternal param.Opt[bool]   `query:"filter[external],omitzero" json:"-"`
	Limit          param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Sort           param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Any of "total_count", "session_count", "grant_count", "role-assignments",
	// "groups", "credentials", "credentials.provider".
	Expand           []string `query:"expand,omitzero" json:"-"`
	FilterEmail      []string `query:"filter[email],omitzero" format:"email" json:"-"`
	FilterGroups     []string `query:"filter[groups],omitzero" json:"-"`
	FilterID         []string `query:"filter[id],omitzero" json:"-"`
	FilterIdentifier []string `query:"filter[identifier],omitzero" json:"-"`
	FilterIssuer     []string `query:"filter[issuer],omitzero" json:"-"`
	// Any of "unscoped", "scoped".
	FilterRoleScope ZoneUserListParamsFilterRoleScope `query:"filter[role_scope],omitzero" json:"-"`
	FilterRole      []string                          `query:"filter[role],omitzero" json:"-"`
	FilterRoleNe    []string                          `query:"filter[role][ne],omitzero" json:"-"`
	FilterSubject   []string                          `query:"filter[subject],omitzero" json:"-"`
	Query           []string                          `query:"query,omitzero" json:"-"`
	QueryEmail      []string                          `query:"query[email],omitzero" json:"-"`
	QuerySubject    []string                          `query:"query[subject],omitzero" json:"-"`
	// Any of "user", "group", "all".
	RoleSource ZoneUserListParamsRoleSource `query:"role_source,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneUserListParams]'s query parameters as `url.Values`.
func (r ZoneUserListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ZoneUserListParamsFilterRoleScope string

const (
	ZoneUserListParamsFilterRoleScopeUnscoped ZoneUserListParamsFilterRoleScope = "unscoped"
	ZoneUserListParamsFilterRoleScopeScoped   ZoneUserListParamsFilterRoleScope = "scoped"
)

type ZoneUserListParamsRoleSource string

const (
	ZoneUserListParamsRoleSourceUser  ZoneUserListParamsRoleSource = "user"
	ZoneUserListParamsRoleSourceGroup ZoneUserListParamsRoleSource = "group"
	ZoneUserListParamsRoleSourceAll   ZoneUserListParamsRoleSource = "all"
)

type ZoneUserDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}
