/*
Copyright 2021 Upbound Inc.
*/

package config

import (
	"slices"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

func TestStackLateInitializerIgnoresGithubActionDeploy(t *testing.T) {
	providers := map[string]*ujconfig.Provider{
		"cluster":    GetProvider(),
		"namespaced": GetProviderNamespaced(),
	}

	for name, p := range providers {
		t.Run(name, func(t *testing.T) {
			r, ok := p.Resources["spacelift_stack"]
			if !ok {
				t.Fatal("spacelift_stack resource not found in provider")
			}
			if !slices.Contains(r.LateInitializer.IgnoredFields, "github_action_deploy") {
				t.Errorf("expected github_action_deploy in LateInitializer.IgnoredFields, got %v", r.LateInitializer.IgnoredFields)
			}
		})
	}
}
