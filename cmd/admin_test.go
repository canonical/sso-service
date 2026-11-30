// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"context"
	"reflect"
	"slices"
	"testing"

	tenantv0 "github.com/canonical/identity-platform-api/v0/tenant"
	"github.com/spf13/cobra"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func TestParseBindings(t *testing.T) {
	tests := []struct {
		name    string
		values  []string
		want    []*tenantv0.SSOBinding
		wantErr bool
	}{
		{name: "active unless said otherwise", values: []string{"a", "b:active", "c:inactive"}, want: []*tenantv0.SSOBinding{
			{ConnectionId: "a", Active: true}, {ConnectionId: "b", Active: true}, {ConnectionId: "c", Active: false},
		}},
		{name: "none removes every binding", want: []*tenantv0.SSOBinding{}},
		{name: "unknown state", values: []string{"a:off"}, wantErr: true},
		{name: "no connection", values: []string{":inactive"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseBindings(tt.values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseBindings() error = %v, wantErr %v", err, tt.wantErr)
			}
			equal := func(a, b *tenantv0.SSOBinding) bool { return proto.Equal(a, b) }
			if !tt.wantErr && !slices.EqualFunc(got, tt.want, equal) {
				t.Errorf("parseBindings() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseEnforcement(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    tenantv0.Enforcement
		wantErr bool
	}{
		{name: "optional", value: "optional", want: tenantv0.Enforcement_ENFORCEMENT_OPTIONAL},
		{name: "required, in any case", value: "REQUIRED", want: tenantv0.Enforcement_ENFORCEMENT_REQUIRED},
		{name: "anything else", value: "off", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEnforcement(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseEnforcement() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("parseEnforcement() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClientSecret(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "the flag", args: []string{"--client-secret", "flag"}, want: "flag"},
		{name: "an empty flag", args: []string{"--client-secret", ""}},
		{name: "the environment when the flag is not set", want: "environment"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			previous := connectionClientSecret
			t.Cleanup(func() { connectionClientSecret = previous })
			t.Setenv(clientSecretEnv, "environment")

			cmd := &cobra.Command{}
			cmd.Flags().StringVar(&connectionClientSecret, "client-secret", "", "")
			if err := cmd.ParseFlags(tt.args); err != nil {
				t.Fatalf("ParseFlags() error = %v", err)
			}
			if got := clientSecret(cmd); got != tt.want {
				t.Errorf("clientSecret() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConnectionUpdate(t *testing.T) {
	tests := []struct {
		name          string
		label, secret string
		want          []string
	}{
		{name: "label only", label: "Okta", want: []string{"label"}},
		{name: "secret only", secret: "s3cret", want: []string{"client_secret"}},
		{name: "both", label: "Okta", secret: "s3cret", want: []string{"label", "client_secret"}},
		{name: "nothing given"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update, mask := connectionUpdate(tt.label, tt.secret)
			if !reflect.DeepEqual(mask.GetPaths(), tt.want) {
				t.Errorf("mask = %v, want %v", mask.GetPaths(), tt.want)
			}
			if update.GetLabel() != tt.label || update.GetClientSecret() != tt.secret {
				t.Errorf("update = %v", update)
			}
		})
	}
}

func TestAuthenticatedContext(t *testing.T) {
	tests := []struct {
		name, token string
		want        []string
	}{
		{name: "a bare token", token: "abc", want: []string{"Bearer abc"}},
		{name: "the scheme in any case", token: "bearer abc", want: []string{"Bearer abc"}},
		{name: "whitespace around it", token: " Bearer\tabc\n", want: []string{"Bearer abc"}},
		{name: "no token", token: " "},
		{name: "the scheme alone", token: "Bearer "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			previous := authToken
			t.Cleanup(func() { authToken = previous })
			authToken = tt.token

			md, _ := metadata.FromOutgoingContext(authenticatedContext(context.Background()))
			if got := md.Get("authorization"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("authorization = %q, want %q", got, tt.want)
			}
		})
	}
}
