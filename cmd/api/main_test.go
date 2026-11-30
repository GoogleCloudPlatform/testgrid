/*
Copyright 2026 The TestGrid Authors.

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

package main

import (
	"flag"
	"slices"
	"testing"
)

func TestGatherOptionsAllowedScope(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	opt, err := gatherOptions(fs, []string{
		"--scope=gs://default",
		"--allowed-scope=gs://one",
		"--allowed-scope=gs://two",
	})
	if err != nil {
		t.Fatalf("gatherOptions() unexpected error: %v", err)
	}
	if opt.router.HomeBucket != "gs://default" {
		t.Errorf("opt.router.HomeBucket = %q, want %q", opt.router.HomeBucket, "gs://default")
	}
	want := []string{"gs://one", "gs://two"}
	if !slices.Equal(opt.router.AllowedScopes, want) {
		t.Errorf("opt.router.AllowedScopes = %v, want %v", opt.router.AllowedScopes, want)
	}
}

func TestGatherOptionsEmptyAllowedScopeFails(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	if _, err := gatherOptions(fs, []string{"--allowed-scope="}); err == nil {
		t.Fatal("gatherOptions(--allowed-scope=) expected error, got nil")
	}
}
