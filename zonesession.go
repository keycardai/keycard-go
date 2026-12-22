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

// ZoneSessionService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneSessionService] method instead.
type ZoneSessionService struct {
	Options []option.RequestOption
}

// NewZoneSessionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewZoneSessionService(opts ...option.RequestOption) (r ZoneSessionService) {
	r = ZoneSessionService{}
	r.Options = opts
	return
}

// Returns details of a specific session by session ID
func (r *ZoneSessionService) Get(ctx context.Context, id string, query ZoneSessionGetParams, opts ...option.RequestOption) (res *SessionUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/sessions/%s", url.PathEscape(query.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Revokes the target and its federated descendants if their stored status is
// active, even after effective expiry. Other stored-active descendants are revoked
// if live or marked expired if not.
func (r *ZoneSessionService) Update(ctx context.Context, id string, params ZoneSessionUpdateParams, opts ...option.RequestOption) (res *SessionUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/sessions/%s", url.PathEscape(params.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns sessions in the specified zone. By default, returns entry sessions (app
// user sessions with an initiator that are roots or direct children of a root user
// session). Use include_nested=true to include nested sessions. Can be filtered by
// session type, status, user, and background access.
func (r *ZoneSessionService) List(ctx context.Context, zoneID string, query ZoneSessionListParams, opts ...option.RequestOption) (res *ZoneSessionListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if zoneID == "" {
		err = errors.New("missing required zoneId parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/sessions", url.PathEscape(zoneID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Revokes the target and its federated descendants if their stored status is
// active, even after effective expiry. Other stored-active descendants are revoked
// if live or marked expired if not. Returns 204 even if the target was already
// revoked or marked expired.
func (r *ZoneSessionService) Delete(ctx context.Context, id string, body ZoneSessionDeleteParams, opts ...option.RequestOption) (err error) {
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
	path := fmt.Sprintf("zones/%s/sessions/%s", url.PathEscape(body.ZoneID), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// SessionUnion contains all possible properties and values from
// [SessionUserSessionType], [SessionApplicationSessionType].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SessionUnion struct {
	SessionType string `json:"session_type"`
	// This field is from variant [SessionUserSessionType].
	UserID string `json:"user_id"`
	ID     string `json:"id"`
	Active bool   `json:"active"`
	// This field is from variant [SessionUserSessionType].
	Application     Application `json:"application"`
	ApplicationID   string      `json:"application_id"`
	AuthenticatedAt time.Time   `json:"authenticated_at"`
	Background      bool        `json:"background"`
	CreatedAt       time.Time   `json:"created_at"`
	ExpiresAt       time.Time   `json:"expires_at"`
	Issuer          string      `json:"issuer"`
	// This field is a union of [SessionUserSessionTypeMetadata],
	// [SessionApplicationSessionTypeMetadata]
	Metadata       SessionUnionMetadata `json:"metadata"`
	OrganizationID string               `json:"organization_id"`
	// This field is from variant [SessionUserSessionType].
	ParentID    string    `json:"parent_id"`
	ProviderID  string    `json:"provider_id"`
	SessionData any       `json:"session_data"`
	Status      string    `json:"status"`
	Subject     string    `json:"subject"`
	UpdatedAt   time.Time `json:"updated_at"`
	// This field is from variant [SessionUserSessionType].
	User SessionUserSessionTypeUser `json:"user"`
	// This field is from variant [SessionUserSessionType].
	UserAgent UserAgent `json:"user_agent"`
	// This field is from variant [SessionUserSessionType].
	UserAgentID string `json:"user_agent_id"`
	ZoneID      string `json:"zone_id"`
	JSON        struct {
		SessionType     respjson.Field
		UserID          respjson.Field
		ID              respjson.Field
		Active          respjson.Field
		Application     respjson.Field
		ApplicationID   respjson.Field
		AuthenticatedAt respjson.Field
		Background      respjson.Field
		CreatedAt       respjson.Field
		ExpiresAt       respjson.Field
		Issuer          respjson.Field
		Metadata        respjson.Field
		OrganizationID  respjson.Field
		ParentID        respjson.Field
		ProviderID      respjson.Field
		SessionData     respjson.Field
		Status          respjson.Field
		Subject         respjson.Field
		UpdatedAt       respjson.Field
		User            respjson.Field
		UserAgent       respjson.Field
		UserAgentID     respjson.Field
		ZoneID          respjson.Field
		raw             string
	} `json:"-"`
}

func (u SessionUnion) AsUserSessionType() (v SessionUserSessionType) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SessionUnion) AsApplicationSessionType() (v SessionApplicationSessionType) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SessionUnion) RawJSON() string { return u.JSON.raw }

func (r *SessionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SessionUnionMetadata is an implicit subunion of [SessionUnion].
// SessionUnionMetadata provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [SessionUnion].
type SessionUnionMetadata struct {
	Name string `json:"name"`
	JSON struct {
		Name respjson.Field
		raw  string
	} `json:"-"`
}

func (r *SessionUnionMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// User session type-specific fields
type SessionUserSessionType struct {
	// Any of "user".
	SessionType string `json:"session_type" api:"required"`
	// User ID
	UserID string `json:"user_id" api:"required"`
	// Session ID
	ID string `json:"id"`
	// Whether the session is currently active (deprecated - use status instead)
	//
	// Deprecated: deprecated
	Active bool `json:"active"`
	// An Application is a software system with an associated identity that can access
	// Resources. It may act on its own behalf (machine-to-machine) or on behalf of a
	// user (delegated access).
	//
	// Deprecated: deprecated
	Application Application `json:"application"`
	// Application ID that initiated this session
	ApplicationID string `json:"application_id"`
	// Date when the session was authenticated
	AuthenticatedAt time.Time `json:"authenticated_at" format:"date-time"`
	// Whether the session has background access
	Background bool `json:"background"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Date when session expires
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// Issuer URL from IdP
	Issuer string `json:"issuer" format:"uri"`
	// Session metadata
	Metadata SessionUserSessionTypeMetadata `json:"metadata"`
	// Organization that owns this session
	OrganizationID string `json:"organization_id"`
	// Parent session ID for hierarchical sessions (user sessions only). When null,
	// this is a web session - a top-level session initiated directly by a user. When
	// set, this is a child session derived from the parent, used for token refresh or
	// delegation. Application sessions cannot have parents.
	ParentID string `json:"parent_id"`
	// Provider ID
	ProviderID string `json:"provider_id"`
	// Session claims data (ID token claims for users, application claims for
	// applications)
	SessionData map[string]any `json:"session_data"`
	// Any of "active", "expired", "revoked".
	Status string `json:"status"`
	// Subject claim from IdP
	Subject string `json:"subject"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// An authenticated user entity
	//
	// Deprecated: deprecated
	User SessionUserSessionTypeUser `json:"user"`
	// A User Agent represents a user agent (browser, desktop app, CLI tool) that can
	// initiate user sessions via OAuth 2.0 Dynamic Client Registration.
	//
	// Deprecated: deprecated
	UserAgent UserAgent `json:"user_agent"`
	// User agent ID (browser/client) that initiated this session
	UserAgentID string `json:"user_agent_id"`
	// Zone this session belongs to
	ZoneID string `json:"zone_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SessionType     respjson.Field
		UserID          respjson.Field
		ID              respjson.Field
		Active          respjson.Field
		Application     respjson.Field
		ApplicationID   respjson.Field
		AuthenticatedAt respjson.Field
		Background      respjson.Field
		CreatedAt       respjson.Field
		ExpiresAt       respjson.Field
		Issuer          respjson.Field
		Metadata        respjson.Field
		OrganizationID  respjson.Field
		ParentID        respjson.Field
		ProviderID      respjson.Field
		SessionData     respjson.Field
		Status          respjson.Field
		Subject         respjson.Field
		UpdatedAt       respjson.Field
		User            respjson.Field
		UserAgent       respjson.Field
		UserAgentID     respjson.Field
		ZoneID          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionUserSessionType) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Session metadata
type SessionUserSessionTypeMetadata struct {
	// Name of the initiating application or user agent
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionUserSessionTypeMetadata) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionTypeMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An authenticated user entity
//
// Deprecated: deprecated
type SessionUserSessionTypeUser struct {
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
	Credentials []SessionUserSessionTypeUserCredentialUnion `json:"credentials"`
	// Delegated-grant count for this user. Populated only when `expand[]=grant_count`
	// is set on the listing endpoint.
	GrantCount int64 `json:"grant_count"`
	// Groups this user belongs to within the zone. Populated only when
	// `expand[]=groups` is set on the listing endpoint.
	Groups []SessionUserSessionTypeUserGroup `json:"groups"`
	// Issuer identifier of the identity provider
	Issuer string `json:"issuer"`
	// Reference to the identity provider. This field is undefined when the source
	// identity provider is deleted but the user is not deleted.
	ProviderID string `json:"provider_id"`
	// Role grants for this user within the zone. Populated only when
	// `expand[]=role-assignments` is set on the listing endpoint.
	RoleAssignments []SessionUserSessionTypeUserRoleAssignment `json:"role_assignments"`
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
func (r SessionUserSessionTypeUser) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionTypeUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SessionUserSessionTypeUserCredentialUnion contains all possible properties and
// values from [SessionUserSessionTypeUserCredentialUserCredentialFederation],
// [SessionUserSessionTypeUserCredentialUserCredentialPassword].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SessionUserSessionTypeUserCredentialUnion struct {
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant
	// [SessionUserSessionTypeUserCredentialUserCredentialFederation].
	ProviderID string    `json:"provider_id"`
	Type       string    `json:"type"`
	UpdatedAt  time.Time `json:"updated_at"`
	// This field is from variant
	// [SessionUserSessionTypeUserCredentialUserCredentialFederation].
	Issuer string `json:"issuer"`
	// This field is from variant
	// [SessionUserSessionTypeUserCredentialUserCredentialFederation].
	Provider Provider `json:"provider"`
	// This field is from variant
	// [SessionUserSessionTypeUserCredentialUserCredentialFederation].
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

func (u SessionUserSessionTypeUserCredentialUnion) AsUserCredentialFederation() (v SessionUserSessionTypeUserCredentialUserCredentialFederation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SessionUserSessionTypeUserCredentialUnion) AsUserCredentialPassword() (v SessionUserSessionTypeUserCredentialUserCredentialPassword) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SessionUserSessionTypeUserCredentialUnion) RawJSON() string { return u.JSON.raw }

func (r *SessionUserSessionTypeUserCredentialUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Federation credential: the user authenticates through an identity provider.
type SessionUserSessionTypeUserCredentialUserCredentialFederation struct {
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
func (r SessionUserSessionTypeUserCredentialUserCredentialFederation) RawJSON() string {
	return r.JSON.raw
}
func (r *SessionUserSessionTypeUserCredentialUserCredentialFederation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Password credential: the user authenticates with email and password. The email
// lives on the user.
type SessionUserSessionTypeUserCredentialUserCredentialPassword struct {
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
func (r SessionUserSessionTypeUserCredentialUserCredentialPassword) RawJSON() string {
	return r.JSON.raw
}
func (r *SessionUserSessionTypeUserCredentialUserCredentialPassword) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A group a user belongs to within a zone.
type SessionUserSessionTypeUserGroup struct {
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
func (r SessionUserSessionTypeUserGroup) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionTypeUserGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A role granted to a user within a zone.
type SessionUserSessionTypeUserRoleAssignment struct {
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
	Scope SessionUserSessionTypeUserRoleAssignmentScope `json:"scope" api:"required"`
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
func (r SessionUserSessionTypeUserRoleAssignment) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionTypeUserRoleAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource this grant is scoped to, or null when the grant is unscoped
// (applies to the owning zone itself).
type SessionUserSessionTypeUserRoleAssignmentScope struct {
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
func (r SessionUserSessionTypeUserRoleAssignmentScope) RawJSON() string { return r.JSON.raw }
func (r *SessionUserSessionTypeUserRoleAssignmentScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Application session type-specific fields
type SessionApplicationSessionType struct {
	// Application ID that initiated this session
	ApplicationID string `json:"application_id" api:"required"`
	// Issuer URL from IdP
	Issuer string `json:"issuer" api:"required" format:"uri"`
	// Provider ID
	ProviderID string `json:"provider_id" api:"required"`
	// Any of "application".
	SessionType string `json:"session_type" api:"required"`
	// Subject claim from IdP
	Subject string `json:"subject" api:"required"`
	// Session ID
	ID string `json:"id"`
	// Whether the session is currently active (deprecated - use status instead)
	//
	// Deprecated: deprecated
	Active bool `json:"active"`
	// An Application is a software system with an associated identity that can access
	// Resources. It may act on its own behalf (machine-to-machine) or on behalf of a
	// user (delegated access).
	//
	// Deprecated: deprecated
	Application Application `json:"application"`
	// Date when the session was authenticated
	AuthenticatedAt time.Time `json:"authenticated_at" format:"date-time"`
	// Whether the session has background access
	Background bool `json:"background"`
	// Entity creation timestamp
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Date when session expires
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// Session metadata
	Metadata SessionApplicationSessionTypeMetadata `json:"metadata"`
	// Organization that owns this session
	OrganizationID string `json:"organization_id"`
	// Session claims data (ID token claims for users, application claims for
	// applications)
	SessionData map[string]any `json:"session_data"`
	// Any of "active", "expired", "revoked".
	Status string `json:"status"`
	// Entity update timestamp
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Zone this session belongs to
	ZoneID string `json:"zone_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApplicationID   respjson.Field
		Issuer          respjson.Field
		ProviderID      respjson.Field
		SessionType     respjson.Field
		Subject         respjson.Field
		ID              respjson.Field
		Active          respjson.Field
		Application     respjson.Field
		AuthenticatedAt respjson.Field
		Background      respjson.Field
		CreatedAt       respjson.Field
		ExpiresAt       respjson.Field
		Metadata        respjson.Field
		OrganizationID  respjson.Field
		SessionData     respjson.Field
		Status          respjson.Field
		UpdatedAt       respjson.Field
		ZoneID          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionApplicationSessionType) RawJSON() string { return r.JSON.raw }
func (r *SessionApplicationSessionType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Session metadata
type SessionApplicationSessionTypeMetadata struct {
	// Name of the initiating application or user agent
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionApplicationSessionTypeMetadata) RawJSON() string { return r.JSON.raw }
func (r *SessionApplicationSessionTypeMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneSessionListResponse struct {
	Items []SessionUnion `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZoneSessionListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZoneSessionListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZoneSessionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZoneSessionListResponsePagination struct {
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
func (r ZoneSessionListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZoneSessionListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneSessionGetParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}

type ZoneSessionUpdateParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	// Any of "revoked".
	Status ZoneSessionUpdateParamsStatus `json:"status,omitzero" api:"required"`
	paramObj
}

func (r ZoneSessionUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZoneSessionUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZoneSessionUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZoneSessionUpdateParamsStatus string

const (
	ZoneSessionUpdateParamsStatusRevoked ZoneSessionUpdateParamsStatus = "revoked"
)

type ZoneSessionListParams struct {
	// Cursor for forward pagination
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Filter by background access. Omit to list both.
	FilterBackground param.Opt[bool] `query:"filter[background],omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by user ID
	UserID param.Opt[string] `query:"user_id,omitzero" json:"-"`
	// Any of "true".
	Active ZoneSessionListParamsActive      `query:"active,omitzero" json:"-"`
	Expand ZoneSessionListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Include nested sessions. When false (default), only returns entry sessions
	// (direct children of root user sessions). When true, returns all sessions with an
	// initiator, including nested sessions.
	//
	// Any of "true".
	IncludeNested ZoneSessionListParamsIncludeNested `query:"include_nested,omitzero" json:"-"`
	// Any of "user", "application".
	SessionType ZoneSessionListParamsSessionType `query:"session_type,omitzero" json:"-"`
	// Any of "active", "expired", "revoked".
	Status ZoneSessionListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZoneSessionListParams]'s query parameters as `url.Values`.
func (r ZoneSessionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ZoneSessionListParamsActive string

const (
	ZoneSessionListParamsActiveTrue ZoneSessionListParamsActive = "true"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZoneSessionListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZoneSessionListsExpandString)
	OfZoneSessionListsExpandString         param.Opt[string] `query:",omitzero,inline"`
	OfZoneSessionListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

type ZoneSessionListParamsExpandString string

const (
	ZoneSessionListParamsExpandStringTotalCount ZoneSessionListParamsExpandString = "total_count"
)

// Include nested sessions. When false (default), only returns entry sessions
// (direct children of root user sessions). When true, returns all sessions with an
// initiator, including nested sessions.
type ZoneSessionListParamsIncludeNested string

const (
	ZoneSessionListParamsIncludeNestedTrue ZoneSessionListParamsIncludeNested = "true"
)

type ZoneSessionListParamsSessionType string

const (
	ZoneSessionListParamsSessionTypeUser        ZoneSessionListParamsSessionType = "user"
	ZoneSessionListParamsSessionTypeApplication ZoneSessionListParamsSessionType = "application"
)

type ZoneSessionListParamsStatus string

const (
	ZoneSessionListParamsStatusActive  ZoneSessionListParamsStatus = "active"
	ZoneSessionListParamsStatusExpired ZoneSessionListParamsStatus = "expired"
	ZoneSessionListParamsStatusRevoked ZoneSessionListParamsStatus = "revoked"
)

type ZoneSessionDeleteParams struct {
	ZoneID string `path:"zoneId" api:"required" json:"-"`
	paramObj
}
