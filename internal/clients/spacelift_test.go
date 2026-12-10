/*
Copyright 2021 Upbound Inc.
*/

package clients

import (
	"context"
	"testing"

	xpv1 "github.com/crossplane/crossplane-runtime/v2/apis/common/v1"
	xpv2 "github.com/crossplane/crossplane-runtime/v2/apis/common/v2"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/coopnorge/provider-upjet-spacelift/apis"
	clusterspace "github.com/coopnorge/provider-upjet-spacelift/apis/cluster/space/v1alpha1"
	clusterv1beta1 "github.com/coopnorge/provider-upjet-spacelift/apis/cluster/v1beta1"
	namespacedspace "github.com/coopnorge/provider-upjet-spacelift/apis/namespaced/space/v1alpha1"
	namespacedv1beta1 "github.com/coopnorge/provider-upjet-spacelift/apis/namespaced/v1beta1"
)

func TestTerraformSetupBuilder(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("corev1.AddToScheme: %v", err)
	}
	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatalf("apis.AddToScheme: %v", err)
	}

	credsJSON := `{"api_key_endpoint":"https://example.app.spacelift.io","api_key_id":"test-id","api_key_secret":"test-secret"}`

	cases := map[string]struct {
		objects []runtime.Object
		mg      resource.Managed
	}{
		"ClusterScopedProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "crossplane-system"},
					Data:       map[string][]byte{"credentials": []byte(credsJSON)},
				},
				&clusterv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec: clusterv1beta1.ProviderConfigSpec{
						Credentials: clusterv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name:      "creds",
										Namespace: "crossplane-system",
									},
									Key: "credentials",
								},
							},
						},
					},
				},
			},
			mg: &clusterspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: "my-space", UID: "uid-1"},
				Spec: clusterspace.SpaceSpec{
					ResourceSpec: xpv1.ResourceSpec{
						ProviderConfigReference: &xpv1.Reference{Name: "default"},
					},
				},
			},
		},
		"NamespacedProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "team-a"},
					Data:       map[string][]byte{"credentials": []byte(credsJSON)},
				},
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: "team-a"},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Credentials: namespacedv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name: "creds",
									},
									Key: "credentials",
								},
							},
						},
					},
				},
			},
			mg: &namespacedspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: "my-space", Namespace: "team-a", UID: "uid-2"},
				Spec: namespacedspace.SpaceSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv1.ProviderConfigReference{
							Name: "default",
							Kind: namespacedv1beta1.ProviderConfigKind,
						},
					},
				},
			},
		},
		"NamespacedClusterProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "crossplane-system"},
					Data:       map[string][]byte{"credentials": []byte(credsJSON)},
				},
				&namespacedv1beta1.ClusterProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Credentials: namespacedv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name:      "creds",
										Namespace: "crossplane-system",
									},
									Key: "credentials",
								},
							},
						},
					},
				},
			},
			mg: &namespacedspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: "my-space", Namespace: "team-a", UID: "uid-3"},
				Spec: namespacedspace.SpaceSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv1.ProviderConfigReference{
							Name: "default",
							Kind: namespacedv1beta1.ClusterProviderConfigKind,
						},
					},
				},
			},
		},
	}

	setupFn := TerraformSetupBuilder("1.5.7", "spacelift-io/spacelift", "1.53.5")

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(tc.objects...).Build()
			ps, err := setupFn(context.Background(), c, tc.mg)
			if err != nil {
				t.Fatalf("setupFn returned error: %v", err)
			}
			if got := ps.Configuration[keyBaseURL]; got != "https://example.app.spacelift.io" {
				t.Errorf("expected %s=%q, got %v", keyBaseURL, "https://example.app.spacelift.io", got)
			}
			if got := ps.Configuration[keyOwner]; got != "test-id" {
				t.Errorf("expected %s=%q, got %v", keyOwner, "test-id", got)
			}
			if got := ps.Configuration[keyToken]; got != "test-secret" {
				t.Errorf("expected %s=%q, got %v", keyToken, "test-secret", got)
			}
		})
	}
}
