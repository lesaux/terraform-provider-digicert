package digicert

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
    "github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
)

func setupEmptyState() tfsdk.State {
	attrTypes := map[string]tftypes.Type{
		"profile_id":      tftypes.String,
		"request_id":      tftypes.String,
		"csr":             tftypes.String,
		"common_name":     tftypes.String,
		"dns_names":       tftypes.String,
		"tags":            tftypes.String,
		"serial_number":   tftypes.String,
		"delivery_format": tftypes.String,
		"certificate":     tftypes.String,
	}

    // Initialize with all nulls
    attrValues := map[string]tftypes.Value{
		"profile_id":      tftypes.NewValue(tftypes.String, nil),
		"request_id":      tftypes.NewValue(tftypes.String, nil),
		"csr":             tftypes.NewValue(tftypes.String, nil),
		"common_name":     tftypes.NewValue(tftypes.String, nil),
		"dns_names":       tftypes.NewValue(tftypes.String, nil),
		"tags":            tftypes.NewValue(tftypes.String, nil),
		"serial_number":   tftypes.NewValue(tftypes.String, nil),
		"delivery_format": tftypes.NewValue(tftypes.String, nil),
		"certificate":     tftypes.NewValue(tftypes.String, nil),
    }

	stateData := tftypes.NewValue(
		tftypes.Object{AttributeTypes: attrTypes},
		attrValues,
	)

	return tfsdk.State{
		Schema: generateSchema(),
		Raw:    stateData,
	}
}

func TestCertificateResourceImportState(t *testing.T) {
	tests := []struct {
		name            string
		id              string
		expectError     bool
		expectedSerial  string
		expectedProfile string
		expectedCN      string
	}{
		{
			name:            "Valid ID with 2 parts",
			id:              "12345,profile-123",
			expectError:     false,
			expectedSerial:  "12345",
			expectedProfile: "profile-123",
			expectedCN:      "",
		},
		{
			name:            "Valid ID with 3 parts",
			id:              "12345,profile-123,example.com",
			expectError:     false,
			expectedSerial:  "12345",
			expectedProfile: "profile-123",
			expectedCN:      "example.com",
		},
		{
			name:        "Invalid ID - too few parts",
			id:          "12345",
			expectError: true,
		},
		{
			name:        "Invalid ID - too many parts",
			id:          "12345,profile-123,example.com,extra",
			expectError: true,
		},
		{
			name:        "Invalid ID - empty serial",
			id:          ",profile-123",
			expectError: true,
		},
		{
			name:        "Invalid ID - empty profile",
			id:          "12345,",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			certResource := &CertificateResource{}
			ctx := context.Background()

			req := resource.ImportStateRequest{
				ID: tt.id,
			}

            // Init state with schema and empty values to allow setting attributes
			resp := resource.ImportStateResponse{
				State: setupEmptyState(),
			}

			certResource.ImportState(ctx, req, &resp)

			if tt.expectError {
				assert.True(t, resp.Diagnostics.HasError())
				return
			}

			assert.False(t, resp.Diagnostics.HasError())

			var serialNumber, profileID, commonName string

			resp.State.GetAttribute(ctx, path.Root("serial_number"), &serialNumber)
			assert.Equal(t, tt.expectedSerial, serialNumber)

			resp.State.GetAttribute(ctx, path.Root("profile_id"), &profileID)
			assert.Equal(t, tt.expectedProfile, profileID)

			if tt.expectedCN != "" {
				resp.State.GetAttribute(ctx, path.Root("common_name"), &commonName)
				assert.Equal(t, tt.expectedCN, commonName)
			}
		})
	}
}
