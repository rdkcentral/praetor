// SPDX-FileCopyrightText: 2025 Comcast Cable Communications Management, LLC
// SPDX-License-Identifier: Apache-2.0

package praetorsd

import (
	"testing"

	"github.com/hashicorp/consul/api"
)

func TestDefinitionsBuilderZeroValue(t *testing.T) {
	// The zero value should be ready to use as documented
	var builder DefinitionsBuilder

	reg := api.AgentServiceRegistration{
		ID:   "test-service",
		Name: "test-service",
		Port: 8080,
	}

	result := builder.DefineService(reg)

	if result != &builder {
		t.Error("DefineService should return the builder for chaining")
	}

	if err := builder.Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	defs, err := builder.Build()
	if err != nil {
		t.Fatalf("unexpected error from Build: %v", err)
	}

	if defs == nil {
		t.Fatal("Build should return a non-nil Definitions")
	}

	if defs.len() != 1 {
		t.Fatalf("expected 1 service definition, got %d", defs.len())
	}
}

func TestDefinitionsBuilderZeroValueMultipleServices(t *testing.T) {
	// Test that multiple services can be defined on a zero-value builder
	var builder DefinitionsBuilder

	for i := 1; i <= 3; i++ {
		reg := api.AgentServiceRegistration{
			ID:   "test-service-" + string(rune('0'+i)),
			Name: "test-service",
			Port: 8080 + i,
		}
		builder.DefineService(reg)
	}

	if err := builder.Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	defs, err := builder.Build()
	if err != nil {
		t.Fatalf("unexpected error from Build: %v", err)
	}

	if defs.len() != 3 {
		t.Fatalf("expected 3 service definitions, got %d", defs.len())
	}
}
