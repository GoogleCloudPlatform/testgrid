/*
Copyright 2022 The TestGrid Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	"errors"
	"testing"

	"github.com/GoogleCloudPlatform/testgrid/config/snapshot"
	configpb "github.com/GoogleCloudPlatform/testgrid/pb/config"
	"github.com/GoogleCloudPlatform/testgrid/util/gcs"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestGenerateNormalCache(t *testing.T) {
	tests := []struct {
		name     string
		cfg      *snapshot.Config
		expected *cachedConfig
	}{
		{
			name:     "Generate nothing for nil config",
			expected: &cachedConfig{},
		},
		{
			name: "Generate empty sets for empty config",
			cfg:  &snapshot.Config{},
			expected: &cachedConfig{
				NormalDashboardGroup: map[string]string{},
				NormalDashboard:      map[string]string{},
				NormalTestGroup:      map[string]string{},
				NormalDashboardTab:   map[string]map[string]string{},
			},
		},
		{
			name: "Generate normalized names for all things",
			cfg: &snapshot.Config{
				DashboardGroups: map[string]*configpb.DashboardGroup{
					"My Dashboard Group": {Name: "My Dashboard Group"},
				},
				Dashboards: map[string]*configpb.Dashboard{
					"Chessboard ♟️♙": {
						Name: "Chessboard ♟️♙",
						DashboardTab: []*configpb.DashboardTab{
							{Name: "Pawns ♟️"},
							{Name: "Knights ♞"},
						},
					},
				},
				Groups: map[string]*configpb.TestGroup{
					"Groups: 一緒にあるいくつかのこと": {Name: "Groups: 一緒にあるいくつかのこと"},
				},
			},
			expected: &cachedConfig{
				NormalDashboardGroup: map[string]string{
					"mydashboardgroup": "My Dashboard Group",
				},
				NormalDashboard: map[string]string{
					"chessboard": "Chessboard ♟️♙",
				},
				NormalTestGroup: map[string]string{
					"groups": "Groups: 一緒にあるいくつかのこと",
				},
				NormalDashboardTab: map[string]map[string]string{
					"chessboard": {
						"pawns":   "Pawns ♟️",
						"knights": "Knights ♞",
					},
				},
			},
		},
		{
			name: "Tolerate dashboards with the same normalized tab name",
			cfg: &snapshot.Config{
				Dashboards: map[string]*configpb.Dashboard{
					"Black Pieces": {
						Name: "Black Pieces",
						DashboardTab: []*configpb.DashboardTab{
							{Name: "Pawns ♟️"},
							{Name: "Knights ♞"},
						},
					},
					"White Pieces": {
						Name: "White Pieces",
						DashboardTab: []*configpb.DashboardTab{
							{Name: "Pawns ♙"},
							{Name: "Knights ♘"},
						},
					},
				},
			},
			expected: &cachedConfig{
				NormalDashboardGroup: map[string]string{},
				NormalTestGroup:      map[string]string{},
				NormalDashboard: map[string]string{
					"blackpieces": "Black Pieces",
					"whitepieces": "White Pieces",
				},
				NormalDashboardTab: map[string]map[string]string{
					"blackpieces": {
						"pawns":   "Pawns ♟️",
						"knights": "Knights ♞",
					},
					"whitepieces": {
						"pawns":   "Pawns ♙",
						"knights": "Knights ♘",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cache := cachedConfig{
				Config: tc.cfg,
			}
			cache.generateNormalCache()

			if diff := cmp.Diff(&cache, tc.expected, cmpopts.IgnoreFields(cachedConfig{}, "Config", "Mutex")); diff != "" {
				t.Errorf("Unexpected Diff: (-got, +want): %s", diff)
			}
		})
	}
}

func TestConfigPath(t *testing.T) {
	tests := []struct {
		name          string
		defaultBucket string
		allowedScopes []string
		scopeParam    string
		expected      *gcs.Path
		expectDefault bool
		wantErr       error
	}{
		{
			name:          "Defaults to default",
			defaultBucket: "gs://example",
			expected:      getPathOrDie(t, "gs://example/config"),
			expectDefault: true,
		},
		{
			name:          "Use config if specified",
			defaultBucket: "gs://wrong",
			allowedScopes: []string{"gs://example/path"},
			scopeParam:    "gs://example/path",
			expected:      getPathOrDie(t, "gs://example/path/config"),
		},
		{
			name:          "Do not require a default",
			allowedScopes: []string{"gs://example/path"},
			scopeParam:    "gs://example/path",
			expected:      getPathOrDie(t, "gs://example/path/config"),
		},
		{
			name:          "Allow scope matching defaultBucket explicitly",
			defaultBucket: "gs://example",
			scopeParam:    "gs://example",
			expected:      getPathOrDie(t, "gs://example/config"),
		},
		{
			name:          "Reject scope not in allowlist",
			defaultBucket: "gs://example",
			allowedScopes: []string{"gs://allowed"},
			scopeParam:    "file:///etc",
			wantErr:       errScopeNotAllowed,
		},
		{
			name:          "Reject arbitrary GCS bucket not in allowlist",
			defaultBucket: "gs://example",
			allowedScopes: []string{"gs://allowed"},
			scopeParam:    "gs://victim-bucket",
			wantErr:       errScopeNotAllowed,
		},
		{
			name:          "Reject prefix match of allowed scope",
			defaultBucket: "gs://example",
			allowedScopes: []string{"gs://allowed"},
			scopeParam:    "gs://allowed/subpath",
			wantErr:       errScopeNotAllowed,
		},
		{
			name:          "Reject path traversal from allowed scope",
			defaultBucket: "gs://example",
			allowedScopes: []string{"gs://allowed"},
			scopeParam:    "gs://allowed/../victim",
			wantErr:       errScopeNotAllowed,
		},
		{
			name:    "Return error if no way to find config",
			wantErr: errScopeNotProvided,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Server{
				DefaultBucket: test.defaultBucket,
				AllowedScopes: test.allowedScopes,
			}

			result, isDefault, err := s.configPath(test.scopeParam)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("configPath(%q) err = %v, want %v", test.scopeParam, err, test.wantErr)
			}

			if test.wantErr != nil && result != nil {
				t.Errorf("configPath(%q) = %v, want nil", test.scopeParam, result)
			}

			if test.expectDefault != isDefault {
				t.Errorf("Default Flag: Want %t, got %t", test.expectDefault, isDefault)
			}

			if test.expected != nil && result.String() != test.expected.String() {
				t.Errorf("Want %s, but got %s", test.expected.String(), result.String())
			}
		})
	}
}

func TestGetConfigRejectsDisallowedScope(t *testing.T) {
	s := Server{
		DefaultBucket: "gs://example",
		AllowedScopes: []string{"gs://allowed"},
	}
	tests := []struct {
		name  string
		scope string
	}{
		{name: "file_scheme", scope: "file:///etc"},
		{name: "unlisted_gcs_bucket", scope: "gs://victim-bucket"},
		{name: "prefix_subpath", scope: "gs://allowed/subpath"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := s.getConfig(t.Context(), nil, tc.scope)
			if !errors.Is(err, errScopeNotAllowed) {
				t.Errorf("getConfig(%q) err = %v, want %v", tc.scope, err, errScopeNotAllowed)
			}
			if cfg != nil {
				t.Errorf("getConfig(%q) = %v, want nil", tc.scope, cfg)
			}
		})
	}
}

func TestGetConfigMissingScope(t *testing.T) {
	var s Server
	cfg, err := s.getConfig(t.Context(), nil, "")
	if !errors.Is(err, errScopeNotProvided) {
		t.Errorf("getConfig(\"\") err = %v, want %v", err, errScopeNotProvided)
	}
	if cfg != nil {
		t.Errorf("getConfig(\"\") = %v, want nil", cfg)
	}
}
