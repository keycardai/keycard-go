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

// Immutable policy set manifest snapshots
//
// ZonePolicySetVersionService contains methods and other services that help with
// interacting with the keycard-api API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZonePolicySetVersionService] method instead.
type ZonePolicySetVersionService struct {
	Options []option.RequestOption
}

// NewZonePolicySetVersionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewZonePolicySetVersionService(opts ...option.RequestOption) (r ZonePolicySetVersionService) {
	r = ZonePolicySetVersionService{}
	r.Options = opts
	return
}

// Validates the manifest, computes SHA, and creates an immutable version snapshot.
func (r *ZonePolicySetVersionService) New(ctx context.Context, policySetID string, params ZonePolicySetVersionNewParams, opts ...option.RequestOption) (res *PolicySetVersion, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if policySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions", url.PathEscape(params.ZoneID), url.PathEscape(policySetID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get a specific policy set version
func (r *ZonePolicySetVersionService) Get(ctx context.Context, versionID string, params ZonePolicySetVersionGetParams, opts ...option.RequestOption) (res *PolicySetVersion, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if params.PolicySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	if versionID == "" {
		err = errors.New("missing required version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions/%s", url.PathEscape(params.ZoneID), url.PathEscape(params.PolicySetID), url.PathEscape(versionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Set `active: true` to bind this version as the active zone policy set. This
// requires `policy_set_bindings:activate` permission in addition to the route's
// `policy_set_versions:update` permission.
func (r *ZonePolicySetVersionService) Update(ctx context.Context, versionID string, params ZonePolicySetVersionUpdateParams, opts ...option.RequestOption) (res *PolicySetVersion, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if params.PolicySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	if versionID == "" {
		err = errors.New("missing required version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions/%s", url.PathEscape(params.ZoneID), url.PathEscape(params.PolicySetID), url.PathEscape(versionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// List versions of a policy set
func (r *ZonePolicySetVersionService) List(ctx context.Context, policySetID string, params ZonePolicySetVersionListParams, opts ...option.RequestOption) (res *ZonePolicySetVersionListResponse, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if policySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions", url.PathEscape(params.ZoneID), url.PathEscape(policySetID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Archive a policy set version
func (r *ZonePolicySetVersionService) Archive(ctx context.Context, versionID string, params ZonePolicySetVersionArchiveParams, opts ...option.RequestOption) (res *PolicySetVersion, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if params.PolicySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	if versionID == "" {
		err = errors.New("missing required version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions/%s", url.PathEscape(params.ZoneID), url.PathEscape(params.PolicySetID), url.PathEscape(versionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Returns the policy versions referenced by this policy set version's manifest as
// a paginated list.
func (r *ZonePolicySetVersionService) ListPolicies(ctx context.Context, versionID string, params ZonePolicySetVersionListPoliciesParams, opts ...option.RequestOption) (res *ZonePolicySetVersionListPoliciesResponse, err error) {
	if !param.IsOmitted(params.XAPIVersion) {
		opts = append(opts, option.WithHeader("X-API-Version", fmt.Sprintf("%v", params.XAPIVersion.Value)))
	}
	if !param.IsOmitted(params.XClientRequestID) {
		opts = append(opts, option.WithHeader("X-Client-Request-ID", fmt.Sprintf("%v", params.XClientRequestID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if params.PolicySetID == "" {
		err = errors.New("missing required policy_set_id parameter")
		return nil, err
	}
	if versionID == "" {
		err = errors.New("missing required version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/policy-sets/%s/versions/%s/policies", url.PathEscape(params.ZoneID), url.PathEscape(params.PolicySetID), url.PathEscape(versionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

type PolicySetVersion struct {
	ID        string            `json:"id" api:"required"`
	CreatedAt time.Time         `json:"created_at" api:"required" format:"date-time"`
	CreatedBy string            `json:"created_by" api:"required"`
	Manifest  PolicySetManifest `json:"manifest" api:"required"`
	// Hex-encoded SHA-256 of the canonicalized manifest
	ManifestSha string `json:"manifest_sha" api:"required"`
	// Who manages this policy set version:
	//
	// - `"platform"` — managed by the Keycard platform (system policy set versions).
	// - `"customer"` — managed by the tenant (custom policy set versions).
	//
	// Any of "platform", "customer".
	OwnerType   PolicySetVersionOwnerType `json:"owner_type" api:"required"`
	PolicySetID string                    `json:"policy_set_id" api:"required"`
	// Schema version pinned to this policy set version. Determines the Cedar schema
	// used for evaluation when activated.
	SchemaVersion string `json:"schema_version" api:"required"`
	Version       int64  `json:"version" api:"required"`
	// Whether this policy set version is currently bound with mode='active'. Always
	// populated in responses; clients must treat absence as unknown rather than
	// inferring 'not bound'.
	Active bool `json:"active"`
	// Timestamp when the version was archived. Non-null only for archived versions;
	// null or absent means not archived.
	ArchivedAt time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	// Identifier of the actor that archived the version. Null or absent means not
	// archived.
	ArchivedBy string `json:"archived_by" api:"nullable"`
	// The organization user behind a `created_by`, `updated_by` or `archived_by`
	// value. Returned only when `expand[]=user` is requested.
	ArchivedByUser PolicySetVersionArchivedByUser `json:"archived_by_user"`
	// Decoded content of an Attestation JWS payload. Describes the exact policy set
	// version composition at attestation time. This schema defines what consumers see
	// after base64url-decoding the Attestation.payload field.
	Attestation AttestationStatement `json:"attestation" api:"nullable"`
	// The organization user behind a `created_by`, `updated_by` or `archived_by`
	// value. Returned only when `expand[]=user` is requested.
	CreatedByUser PolicySetVersionCreatedByUser `json:"created_by_user"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		CreatedBy      respjson.Field
		Manifest       respjson.Field
		ManifestSha    respjson.Field
		OwnerType      respjson.Field
		PolicySetID    respjson.Field
		SchemaVersion  respjson.Field
		Version        respjson.Field
		Active         respjson.Field
		ArchivedAt     respjson.Field
		ArchivedBy     respjson.Field
		ArchivedByUser respjson.Field
		Attestation    respjson.Field
		CreatedByUser  respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicySetVersion) RawJSON() string { return r.JSON.raw }
func (r *PolicySetVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who manages this policy set version:
//
// - `"platform"` — managed by the Keycard platform (system policy set versions).
// - `"customer"` — managed by the tenant (custom policy set versions).
type PolicySetVersionOwnerType string

const (
	PolicySetVersionOwnerTypePlatform PolicySetVersionOwnerType = "platform"
	PolicySetVersionOwnerTypeCustomer PolicySetVersionOwnerType = "customer"
)

// The organization user behind a `created_by`, `updated_by` or `archived_by`
// value. Returned only when `expand[]=user` is requested.
type PolicySetVersionArchivedByUser struct {
	// Public ID of the user in the organization's platform zone. This is not the same
	// value as the `*_by` field it expands; use it to link to
	// `/zones/{zone_id}/users/{id}`.
	ID string `json:"id" api:"required"`
	// The user's email address, or null when not known.
	Email string `json:"email" api:"required"`
	// Public ID of the organization's platform zone the user belongs to.
	ZoneID string `json:"zone_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Email       respjson.Field
		ZoneID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicySetVersionArchivedByUser) RawJSON() string { return r.JSON.raw }
func (r *PolicySetVersionArchivedByUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The organization user behind a `created_by`, `updated_by` or `archived_by`
// value. Returned only when `expand[]=user` is requested.
type PolicySetVersionCreatedByUser struct {
	// Public ID of the user in the organization's platform zone. This is not the same
	// value as the `*_by` field it expands; use it to link to
	// `/zones/{zone_id}/users/{id}`.
	ID string `json:"id" api:"required"`
	// The user's email address, or null when not known.
	Email string `json:"email" api:"required"`
	// Public ID of the organization's platform zone the user belongs to.
	ZoneID string `json:"zone_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Email       respjson.Field
		ZoneID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicySetVersionCreatedByUser) RawJSON() string { return r.JSON.raw }
func (r *PolicySetVersionCreatedByUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZonePolicySetVersionListResponse struct {
	Items []PolicySetVersion `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZonePolicySetVersionListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZonePolicySetVersionListResponse) RawJSON() string { return r.JSON.raw }
func (r *ZonePolicySetVersionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZonePolicySetVersionListResponsePagination struct {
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
func (r ZonePolicySetVersionListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZonePolicySetVersionListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZonePolicySetVersionListPoliciesResponse struct {
	Items []PolicyVersion `json:"items" api:"required"`
	// Cursor-based pagination metadata returned alongside a list of results
	Pagination ZonePolicySetVersionListPoliciesResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ZonePolicySetVersionListPoliciesResponse) RawJSON() string { return r.JSON.raw }
func (r *ZonePolicySetVersionListPoliciesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursor-based pagination metadata returned alongside a list of results
type ZonePolicySetVersionListPoliciesResponsePagination struct {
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
func (r ZonePolicySetVersionListPoliciesResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *ZonePolicySetVersionListPoliciesResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZonePolicySetVersionNewParams struct {
	ZoneID   string                 `path:"zone_id" api:"required" json:"-"`
	Manifest PolicySetManifestParam `json:"manifest,omitzero" api:"required"`
	// Schema version to pin to this policy set version.
	SchemaVersion    string            `json:"schema_version" api:"required"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r ZonePolicySetVersionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ZonePolicySetVersionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZonePolicySetVersionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZonePolicySetVersionGetParams struct {
	ZoneID           string            `path:"zone_id" api:"required" json:"-"`
	PolicySetID      string            `path:"policy_set_id" api:"required" json:"-"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	// Opt-in to additional response fields on a single resource (`user`). Repeatable.
	Expand ZonePolicySetVersionGetParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZonePolicySetVersionGetParams]'s query parameters as
// `url.Values`.
func (r ZonePolicySetVersionGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZonePolicySetVersionGetParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZonePolicySetVersionGetsExpandPdpExpandSingleField)
	OfZonePolicySetVersionGetsExpandPdpExpandSingleField param.Opt[string] `query:",omitzero,inline"`
	OfZonePolicySetVersionGetsExpandArrayItemArray       []string          `query:",omitzero,inline"`
	paramUnion
}

// Opt-in response field requested via `expand[]` on single-resource reads. `user`
// behaves as described on `ExpandField`.
type ZonePolicySetVersionGetParamsExpandPdpExpandSingleField string

const (
	ZonePolicySetVersionGetParamsExpandPdpExpandSingleFieldUser ZonePolicySetVersionGetParamsExpandPdpExpandSingleField = "user"
)

type ZonePolicySetVersionUpdateParams struct {
	ZoneID      string `path:"zone_id" api:"required" json:"-"`
	PolicySetID string `path:"policy_set_id" api:"required" json:"-"`
	// Must be true. Binds this version as the active zone policy set.
	//
	// Any of true.
	Active           bool              `json:"active,omitzero" api:"required"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r ZonePolicySetVersionUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ZonePolicySetVersionUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ZonePolicySetVersionUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ZonePolicySetVersionListParams struct {
	ZoneID string `path:"zone_id" api:"required" json:"-"`
	// Cursor for forward pagination. Returned in `Pagination.after_cursor`. Mutually
	// exclusive with `before`.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination. Returned in `Pagination.before_cursor`. Mutually
	// exclusive with `after`.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Maximum number of items to return per page.
	Limit            param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	// Opt-in to additional response fields (`total_count`, `user`). Repeatable;
	// matches the `expand[]` convention used across the Keycard API.
	Expand ZonePolicySetVersionListParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Sort direction. Default is desc (newest first).
	//
	// Any of "asc", "desc".
	Order ZonePolicySetVersionListParamsOrder `query:"order,omitzero" json:"-"`
	// Field to sort by.
	//
	// Any of "created_at".
	Sort ZonePolicySetVersionListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZonePolicySetVersionListParams]'s query parameters as
// `url.Values`.
func (r ZonePolicySetVersionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZonePolicySetVersionListParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZonePolicySetVersionListsExpandPdpExpandField)
	OfZonePolicySetVersionListsExpandPdpExpandField param.Opt[string] `query:",omitzero,inline"`
	OfZonePolicySetVersionListsExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Opt-in response field requested via `expand[]` on list endpoints. `total_count`
// adds `pagination.total_count`; `user` adds a `*_user` object beside every
// `created_by`, `updated_by` and `archived_by` field that resolves to an
// organization user.
type ZonePolicySetVersionListParamsExpandPdpExpandField string

const (
	ZonePolicySetVersionListParamsExpandPdpExpandFieldTotalCount ZonePolicySetVersionListParamsExpandPdpExpandField = "total_count"
	ZonePolicySetVersionListParamsExpandPdpExpandFieldUser       ZonePolicySetVersionListParamsExpandPdpExpandField = "user"
)

// Sort direction. Default is desc (newest first).
type ZonePolicySetVersionListParamsOrder string

const (
	ZonePolicySetVersionListParamsOrderAsc  ZonePolicySetVersionListParamsOrder = "asc"
	ZonePolicySetVersionListParamsOrderDesc ZonePolicySetVersionListParamsOrder = "desc"
)

// Field to sort by.
type ZonePolicySetVersionListParamsSort string

const (
	ZonePolicySetVersionListParamsSortCreatedAt ZonePolicySetVersionListParamsSort = "created_at"
)

type ZonePolicySetVersionArchiveParams struct {
	ZoneID           string            `path:"zone_id" api:"required" json:"-"`
	PolicySetID      string            `path:"policy_set_id" api:"required" json:"-"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	paramObj
}

type ZonePolicySetVersionListPoliciesParams struct {
	ZoneID      string `path:"zone_id" api:"required" json:"-"`
	PolicySetID string `path:"policy_set_id" api:"required" json:"-"`
	// Cursor for forward pagination. Returned in `Pagination.after_cursor`. Mutually
	// exclusive with `before`.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Cursor for backward pagination. Returned in `Pagination.before_cursor`. Mutually
	// exclusive with `after`.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// Maximum number of items to return per page.
	Limit            param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	XAPIVersion      param.Opt[string] `header:"X-API-Version,omitzero" json:"-"`
	XClientRequestID param.Opt[string] `header:"X-Client-Request-ID,omitzero" format:"uuid" json:"-"`
	// Opt-in to additional response fields (`total_count`, `user`). Repeatable;
	// matches the `expand[]` convention used across the Keycard API.
	Expand ZonePolicySetVersionListPoliciesParamsExpandUnion `query:"expand[],omitzero" json:"-"`
	// Narrows which Cedar representation the response includes. When omitted, both
	// `cedar_json` and `cedar_raw` are populated. Pass `json` to receive only
	// `cedar_json`, or `cedar` to receive only `cedar_raw`. Callers that don't care
	// about payload size can skip this parameter.
	//
	// Any of "cedar", "json".
	Format ZonePolicySetVersionListPoliciesParamsFormat `query:"format,omitzero" json:"-"`
	// Sort direction. Default is desc (newest first).
	//
	// Any of "asc", "desc".
	Order ZonePolicySetVersionListPoliciesParamsOrder `query:"order,omitzero" json:"-"`
	// Field to sort by.
	//
	// Any of "created_at".
	Sort ZonePolicySetVersionListPoliciesParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ZonePolicySetVersionListPoliciesParams]'s query parameters
// as `url.Values`.
func (r ZonePolicySetVersionListPoliciesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ZonePolicySetVersionListPoliciesParamsExpandUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfZonePolicySetVersionListPoliciessExpandPdpExpandField)
	OfZonePolicySetVersionListPoliciessExpandPdpExpandField param.Opt[string] `query:",omitzero,inline"`
	OfZonePolicySetVersionListPoliciessExpandArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

// Opt-in response field requested via `expand[]` on list endpoints. `total_count`
// adds `pagination.total_count`; `user` adds a `*_user` object beside every
// `created_by`, `updated_by` and `archived_by` field that resolves to an
// organization user.
type ZonePolicySetVersionListPoliciesParamsExpandPdpExpandField string

const (
	ZonePolicySetVersionListPoliciesParamsExpandPdpExpandFieldTotalCount ZonePolicySetVersionListPoliciesParamsExpandPdpExpandField = "total_count"
	ZonePolicySetVersionListPoliciesParamsExpandPdpExpandFieldUser       ZonePolicySetVersionListPoliciesParamsExpandPdpExpandField = "user"
)

// Narrows which Cedar representation the response includes. When omitted, both
// `cedar_json` and `cedar_raw` are populated. Pass `json` to receive only
// `cedar_json`, or `cedar` to receive only `cedar_raw`. Callers that don't care
// about payload size can skip this parameter.
type ZonePolicySetVersionListPoliciesParamsFormat string

const (
	ZonePolicySetVersionListPoliciesParamsFormatCedar ZonePolicySetVersionListPoliciesParamsFormat = "cedar"
	ZonePolicySetVersionListPoliciesParamsFormatJson  ZonePolicySetVersionListPoliciesParamsFormat = "json"
)

// Sort direction. Default is desc (newest first).
type ZonePolicySetVersionListPoliciesParamsOrder string

const (
	ZonePolicySetVersionListPoliciesParamsOrderAsc  ZonePolicySetVersionListPoliciesParamsOrder = "asc"
	ZonePolicySetVersionListPoliciesParamsOrderDesc ZonePolicySetVersionListPoliciesParamsOrder = "desc"
)

// Field to sort by.
type ZonePolicySetVersionListPoliciesParamsSort string

const (
	ZonePolicySetVersionListPoliciesParamsSortCreatedAt ZonePolicySetVersionListPoliciesParamsSort = "created_at"
)
