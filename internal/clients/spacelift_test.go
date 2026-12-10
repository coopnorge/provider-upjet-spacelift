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

	const (
		testSecretName        = "creds"
		testCredentialsKey    = "credentials"
		testProviderConfig    = "default"
		testCrossplaneNS      = "crossplane-system"
		testTeamNS            = "team-a"
		testSpaceName         = "my-space"
		testSpaceliftEndpoint = "https://example.app.spacelift.io"
		testSpaceliftKeyID    = "test-id"
		testSpaceliftSecret   = "test-secret"
	)

	credsJSON := `{"api_key_endpoint":"` + testSpaceliftEndpoint + `","api_key_id":"` + testSpaceliftKeyID + `","api_key_secret":"` + testSpaceliftSecret + `"}`

	cases := map[string]struct {
		objects []runtime.Object
		mg      resource.Managed
	}{
		"ClusterScopedProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: testSecretName, Namespace: testCrossplaneNS},
					Data:       map[string][]byte{testCredentialsKey: []byte(credsJSON)},
				},
				&clusterv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: testProviderConfig},
					Spec: clusterv1beta1.ProviderConfigSpec{
						Credentials: clusterv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name:      testSecretName,
										Namespace: testCrossplaneNS,
									},
									Key: testCredentialsKey,
								},
							},
						},
					},
				},
			},
			mg: &clusterspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: testSpaceName, UID: "uid-1"},
				Spec: clusterspace.SpaceSpec{
					ResourceSpec: xpv1.ResourceSpec{
						ProviderConfigReference: &xpv1.Reference{Name: testProviderConfig},
					},
				},
			},
		},
		"NamespacedProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: testSecretName, Namespace: testTeamNS},
					Data:       map[string][]byte{testCredentialsKey: []byte(credsJSON)},
				},
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: testProviderConfig, Namespace: testTeamNS},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Credentials: namespacedv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name: testSecretName,
									},
									Key: testCredentialsKey,
								},
							},
						},
					},
				},
			},
			mg: &namespacedspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: testSpaceName, Namespace: testTeamNS, UID: "uid-2"},
				Spec: namespacedspace.SpaceSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv1.ProviderConfigReference{
							Name: testProviderConfig,
							Kind: namespacedv1beta1.ProviderConfigKind,
						},
					},
				},
			},
		},
		"NamespacedClusterProviderConfig": {
			objects: []runtime.Object{
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: testSecretName, Namespace: testCrossplaneNS},
					Data:       map[string][]byte{testCredentialsKey: []byte(credsJSON)},
				},
				&namespacedv1beta1.ClusterProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: testProviderConfig},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Credentials: namespacedv1beta1.ProviderCredentials{
							Source: xpv1.CredentialsSourceSecret,
							CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
								SecretRef: &xpv1.SecretKeySelector{
									SecretReference: xpv1.SecretReference{
										Name:      testSecretName,
										Namespace: testCrossplaneNS,
									},
									Key: testCredentialsKey,
								},
							},
						},
					},
				},
			},
			mg: &namespacedspace.Space{
				ObjectMeta: metav1.ObjectMeta{Name: testSpaceName, Namespace: testTeamNS, UID: "uid-3"},
				Spec: namespacedspace.SpaceSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv1.ProviderConfigReference{
							Name: testProviderConfig,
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
			if got := ps.Configuration[keyBaseURL]; got != testSpaceliftEndpoint {
				t.Errorf("expected %s=%q, got %v", keyBaseURL, testSpaceliftEndpoint, got)
			}
			if got := ps.Configuration[keyOwner]; got != testSpaceliftKeyID {
				t.Errorf("expected %s=%q, got %v", keyOwner, testSpaceliftKeyID, got)
			}
			if got := ps.Configuration[keyToken]; got != testSpaceliftSecret {
				t.Errorf("expected %s=%q, got %v", keyToken, testSpaceliftSecret, got)
			}
		})
	}
}
