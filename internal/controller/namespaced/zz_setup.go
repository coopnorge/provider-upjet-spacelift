// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	attachment "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/context/attachment"
	context "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/context/context"
	environmentvariable "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/environmentvariable/environmentvariable"
	gcpserviceaccount "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/gcpserviceaccount/gcpserviceaccount"
	module "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/module/module"
	mountedfile "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/mountedfile/mountedfile"
	providerconfig "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/providerconfig"
	space "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/space/space"
	dependency "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/stack/dependency"
	dependencyreference "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/stack/dependencyreference"
	stack "github.com/coopnorge/provider-upjet-spacelift/internal/controller/namespaced/stack/stack"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		attachment.Setup,
		context.Setup,
		environmentvariable.Setup,
		gcpserviceaccount.Setup,
		module.Setup,
		mountedfile.Setup,
		providerconfig.Setup,
		space.Setup,
		dependency.Setup,
		dependencyreference.Setup,
		stack.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		attachment.SetupGated,
		context.SetupGated,
		environmentvariable.SetupGated,
		gcpserviceaccount.SetupGated,
		module.SetupGated,
		mountedfile.SetupGated,
		providerconfig.SetupGated,
		space.SetupGated,
		dependency.SetupGated,
		dependencyreference.SetupGated,
		stack.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		attachment.SetupWebhookWithManager,
		context.SetupWebhookWithManager,
		environmentvariable.SetupWebhookWithManager,
		gcpserviceaccount.SetupWebhookWithManager,
		module.SetupWebhookWithManager,
		mountedfile.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		space.SetupWebhookWithManager,
		dependency.SetupWebhookWithManager,
		dependencyreference.SetupWebhookWithManager,
		stack.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
