package lib

import (
	"context"
	"strings"
	"testing"

	"github.com/litmuschaos/litmus-go/pkg/clients"
	experimentTypes "github.com/litmuschaos/litmus-go/pkg/generic/pod-dns-chaos/types"
	"github.com/litmuschaos/litmus-go/pkg/types"
)

func TestValidateTargetHostNames(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"unset", "", true},
		{"one hostname", `["example.com"]`, true},
		{"multiple hostnames", `["example.com","service"]`, true},
		{"empty array", `[]`, true},
		{"plain hostname", `example.com`, false},
		{"string", `"example.com"`, false},
		{"null", `null`, false},
		{"null element", `[null]`, false},
		{"number element", `[1]`, false},
		{"object", `{}`, false},
		{"trailing data", `[] []`, false},
		{"incomplete array", `["example.com"`, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTargetHostNames(test.value)
			if (err == nil) != test.valid {
				t.Fatalf("validateTargetHostNames(%q) = %v, valid = %v", test.value, err, test.valid)
			}
		})
	}
}

func TestPrepareAndInjectChaosRejectsInvalidHostnamesBeforeTargetSelection(t *testing.T) {
	details := &experimentTypes.ExperimentDetails{ChaosType: "error", TargetHostNames: "example.com"}
	err := PrepareAndInjectChaos(context.Background(), details, clients.ClientSets{}, &types.ResultDetails{}, &types.EventDetails{}, &types.ChaosDetails{})
	if err == nil || !strings.Contains(err.Error(), "TARGET_HOSTNAMES must be a JSON array of strings") {
		t.Fatalf("expected hostname validation error, got %v", err)
	}
}
