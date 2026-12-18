// Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package events_test

import (
	"testing"

	"github.com/spf13/pflag"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gardener/logging/v1/pkg/events"
)

func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name       string
		namespaces []string
		wantErr    bool
	}{
		{
			name:       "valid default namespaces",
			namespaces: []string{"kube-system", "default"},
			wantErr:    false,
		},
		{
			name:       "valid wildcard for all namespaces",
			namespaces: []string{"*"},
			wantErr:    false,
		},
		{
			name:       "invalid wildcard combined with namespace",
			namespaces: []string{"*", "kube-system"},
			wantErr:    true,
		},
		{
			name:       "invalid namespace name",
			namespaces: []string{"Invalid_Namespace"},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &events.Options{
				Namespaces: tt.namespaces,
			}
			errs := opts.Validate()
			if (len(errs) > 0) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", errs, tt.wantErr)
			}
		})
	}
}

func TestOptionsApplyTo(t *testing.T) {
	tests := []struct {
		name           string
		namespaces     []string
		wantNamespaces []string
	}{
		{
			name:           "wildcard mapped to NamespaceAll",
			namespaces:     []string{"*"},
			wantNamespaces: []string{metav1.NamespaceAll},
		},
		{
			name:           "specific namespaces preserved",
			namespaces:     []string{"kube-system", "default"},
			wantNamespaces: []string{"kube-system", "default"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &events.Options{
				Namespaces: tt.namespaces,
			}
			config := &events.EventWatcherConfig{}
			if err := opts.ApplyTo(config); err != nil {
				t.Fatalf("ApplyTo() error = %v", err)
			}
			if len(config.Namespaces) != len(tt.wantNamespaces) {
				t.Fatalf("got namespaces %v, want %v", config.Namespaces, tt.wantNamespaces)
			}
			for i := range config.Namespaces {
				if config.Namespaces[i] != tt.wantNamespaces[i] {
					t.Errorf("namespace[%d] = %q, want %q", i, config.Namespaces[i], tt.wantNamespaces[i])
				}
			}
		})
	}
}

func TestFlagDefaults(t *testing.T) {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)

	seedOpts := &events.SeedOptions{}
	seedOpts.AddFlags(fs)

	shootOpts := &events.ShootOptions{}
	shootOpts.AddFlags(fs)

	if len(seedOpts.Namespaces) != 1 || seedOpts.Namespaces[0] != "kube-system" {
		t.Errorf("expected seed default [kube-system], got %v", seedOpts.Namespaces)
	}

	if len(shootOpts.Namespaces) != 2 || shootOpts.Namespaces[0] != "kube-system" || shootOpts.Namespaces[1] != "default" {
		t.Errorf("expected shoot default [kube-system default], got %v", shootOpts.Namespaces)
	}
}
