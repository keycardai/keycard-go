// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package keycard_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/keycardai/keycard-go"
	"github.com/keycardai/keycard-go/internal/testutil"
	"github.com/keycardai/keycard-go/option"
)

func TestZoneResourceNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := keycard.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithClientID("My Client ID"),
		option.WithClientSecret("My Client Secret"),
	)
	_, err := client.Zones.Resources.New(
		context.TODO(),
		"zoneId",
		keycard.ZoneResourceNewParams{
			Identifier:                "x",
			Name:                      "x",
			ApplicationID:             keycard.String("application_id"),
			ApplicationType:           keycard.ZoneResourceNewParamsApplicationTypeNative,
			CredentialLifetimeSeconds: keycard.Int(60),
			CredentialPlacement: keycard.ZoneResourceNewParamsCredentialPlacementUnion{
				OfKeycardAPIKey: &keycard.ZoneResourceNewParamsCredentialPlacementKeycardAPIKey{
					In:              "header",
					Name:            "name",
					SchemeParameter: keycard.String("scheme_parameter"),
				},
			},
			CredentialProviderID: keycard.String("credential_provider_id"),
			Description:          keycard.String("description"),
			JwtTyp:               keycard.ZoneResourceNewParamsJwtTypAtJwt,
			Metadata: keycard.MetadataParam{
				DocsURL: keycard.String("https://example.com"),
				IconURL: keycard.String("https://example.com"),
			},
			Prefix: keycard.Bool(true),
			Scopes: []string{"x"},
		},
	)
	if err != nil {
		var apierr *keycard.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestZoneResourceGetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := keycard.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithClientID("My Client ID"),
		option.WithClientSecret("My Client Secret"),
	)
	_, err := client.Zones.Resources.Get(
		context.TODO(),
		"id",
		keycard.ZoneResourceGetParams{
			ZoneID: "zoneId",
			Expand: keycard.ZoneResourceGetParamsExpandUnion{
				OfZoneResourceGetsExpandString: keycard.String("credential_provider"),
			},
		},
	)
	if err != nil {
		var apierr *keycard.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestZoneResourceUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := keycard.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithClientID("My Client ID"),
		option.WithClientSecret("My Client Secret"),
	)
	_, err := client.Zones.Resources.Update(
		context.TODO(),
		"id",
		keycard.ZoneResourceUpdateParams{
			ZoneID:                    "zoneId",
			ApplicationID:             keycard.String("application_id"),
			ApplicationType:           keycard.ZoneResourceUpdateParamsApplicationTypeNative,
			CredentialLifetimeSeconds: keycard.Int(60),
			CredentialPlacement: keycard.ZoneResourceUpdateParamsCredentialPlacementUnion{
				OfKeycardAPIKey: &keycard.ZoneResourceUpdateParamsCredentialPlacementKeycardAPIKey{
					In:              "header",
					Name:            "name",
					SchemeParameter: keycard.String("scheme_parameter"),
				},
			},
			CredentialProviderID: keycard.String("credential_provider_id"),
			Description:          keycard.String("description"),
			Identifier:           keycard.String("x"),
			JwtTyp:               keycard.ZoneResourceUpdateParamsJwtTypAtJwt,
			Metadata: keycard.MetadataUpdateParam{
				DocsURL: keycard.String("https://example.com"),
				IconURL: keycard.String("https://example.com"),
			},
			Name:   keycard.String("x"),
			Prefix: keycard.Bool(true),
			Scopes: []string{"x"},
		},
	)
	if err != nil {
		var apierr *keycard.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestZoneResourceListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := keycard.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithClientID("My Client ID"),
		option.WithClientSecret("My Client Secret"),
	)
	_, err := client.Zones.Resources.List(
		context.TODO(),
		"zoneId",
		keycard.ZoneResourceListParams{
			After:                keycard.String("x"),
			Before:               keycard.String("x"),
			CredentialProviderID: keycard.String("credentialProviderId"),
			Expand: keycard.ZoneResourceListParamsExpandUnion{
				OfZoneResourceListsExpandString: keycard.String("total_count"),
			},
			FilterDependencyOfApplicationIDNe: keycard.ZoneResourceListParamsFilterDependencyOfApplicationIDNeUnion{
				OfString: keycard.String("string"),
			},
			FilterID: keycard.ZoneResourceListParamsFilterIDUnion{
				OfString: keycard.String("string"),
			},
			FilterIdentifier: keycard.ZoneResourceListParamsFilterIdentifierUnion{
				OfString: keycard.String("string"),
			},
			FilterOwnerType: keycard.ZoneResourceListParamsFilterOwnerTypePlatform,
			FilterSlug: keycard.ZoneResourceListParamsFilterSlugUnion{
				OfString: keycard.String("string"),
			},
			FilterTraits: keycard.ZoneResourceListParamsFilterTraitsUnion{
				OfString: keycard.String("string"),
			},
			Identifier: keycard.String("identifier"),
			Limit:      keycard.Int(1),
			Query: keycard.ZoneResourceListParamsQueryUnion{
				OfString: keycard.String("x"),
			},
			QueryIdentifier: keycard.ZoneResourceListParamsQueryIdentifierUnion{
				OfString: keycard.String("x"),
			},
			QueryName: keycard.ZoneResourceListParamsQueryNameUnion{
				OfString: keycard.String("x"),
			},
			Slug: keycard.String("slug"),
			Sort: keycard.String("-identifier,\t\r\r \tidentifier,\n\f\t\f\ncreated_at"),
		},
	)
	if err != nil {
		var apierr *keycard.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestZoneResourceDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := keycard.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithClientID("My Client ID"),
		option.WithClientSecret("My Client Secret"),
	)
	err := client.Zones.Resources.Delete(
		context.TODO(),
		"id",
		keycard.ZoneResourceDeleteParams{
			ZoneID: "zoneId",
		},
	)
	if err != nil {
		var apierr *keycard.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
