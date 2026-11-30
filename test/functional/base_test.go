/*
Copyright 2023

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

package functional_test

import (
	. "github.com/onsi/gomega" //revive:disable:dot-imports
	"sigs.k8s.io/controller-runtime/pkg/client"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	horizonv1 "github.com/openstack-k8s-operators/horizon-operator/api/v1beta1"
	horizon "github.com/openstack-k8s-operators/horizon-operator/internal/horizon"
	condition "github.com/openstack-k8s-operators/lib-common/modules/common/condition"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func CreateHorizon(name types.NamespacedName, spec map[string]any) client.Object {

	raw := map[string]any{
		"apiVersion": "horizon.openstack.org/v1beta1",
		"kind":       "Horizon",
		"metadata": map[string]any{
			"name":      name.Name,
			"namespace": name.Namespace,
		},
		"spec": spec,
	}
	return th.CreateUnstructured(raw)
}

func GetDefaultHorizonSpec() map[string]any {
	return map[string]any{
		"secret":            SecretName,
		"memcachedInstance": "memcached",
	}
}

func GetTLSHorizonSpec() map[string]any {
	spec := GetDefaultHorizonSpec()
	spec["tls"] = map[string]any{
		"caBundleSecretName": CABundleSecretName,
		"secretName":         InternalCertSecretName,
	}
	return spec
}

// GetCABundleOnlyHorizonSpec returns a Horizon spec where only the CA bundle
// is provided and pod-level TLS is disabled (no secretName), as set by the
// openstack-operator when podLevel TLS is disabled.
func GetCABundleOnlyHorizonSpec() map[string]any {
	spec := GetDefaultHorizonSpec()
	spec["tls"] = map[string]any{
		"caBundleSecretName": CABundleSecretName,
	}
	return spec
}

func GetHorizon(name types.NamespacedName) *horizonv1.Horizon {
	instance := &horizonv1.Horizon{}
	Eventually(func(g Gomega) error {
		g.Expect(k8sClient.Get(ctx, name, instance)).Should(Succeed())
		return nil
	}, timeout, interval).Should(Succeed())
	return instance
}

func CreateHorizonSecret(namespace string, name string) *corev1.Secret {
	return th.CreateSecret(
		types.NamespacedName{Namespace: namespace, Name: name},
		map[string][]byte{},
	)
}

func HorizonConditionGetter(name types.NamespacedName) condition.Conditions {
	instance := GetHorizon(name)
	return instance.Status.Conditions
}

// GetSampleTopologySpec - A sample (and opinionated) Topology Spec used to
// test Horizon
// Note this is just an example that should not be used in production for
// multiple reasons:
// 1. It uses ScheduleAnyway as strategy, which is something we might
// want to avoid by default
// 2. Usually a topologySpreadConstraints is used to take care about
// multi AZ, which is not applicable in this context
func GetSampleTopologySpec(label string) (map[string]any, []corev1.TopologySpreadConstraint) {
	// Build the topology Spec
	topologySpec := map[string]any{
		"topologySpreadConstraints": []map[string]any{
			{
				"maxSkew":           1,
				"topologyKey":       corev1.LabelHostname,
				"whenUnsatisfiable": "ScheduleAnyway",
				"labelSelector": map[string]any{
					"matchLabels": map[string]any{
						"service":   horizon.ServiceName,
						"component": label,
					},
				},
			},
		},
	}
	// Build the topologyObj representation
	topologySpecObj := []corev1.TopologySpreadConstraint{
		{
			MaxSkew:           1,
			TopologyKey:       corev1.LabelHostname,
			WhenUnsatisfiable: corev1.ScheduleAnyway,
			LabelSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"service":   horizon.ServiceName,
					"component": label,
				},
			},
		},
	}
	return topologySpec, topologySpecObj
}

// GetExtraMounts - Utility function that simulates extraMounts pointing
// to a  secret
func GetExtraMounts(hemName string, hemPath string) []map[string]any {
	return []map[string]any{
		{
			"name":   hemName,
			"region": "az0",
			"extraVol": []map[string]any{
				{
					"extraVolType": hemName,
					"propagation": []string{
						"Horizon",
					},
					"volumes": []map[string]any{
						{
							"name": hemName,
							"secret": map[string]any{
								"secretName": hemName,
							},
						},
					},
					"mounts": []map[string]any{
						{
							"name":      hemName,
							"mountPath": hemPath,
							"readOnly":  true,
						},
					},
				},
			},
		},
	}
}
