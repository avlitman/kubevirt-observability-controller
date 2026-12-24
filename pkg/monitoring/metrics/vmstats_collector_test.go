/*
This file is part of the KubeVirt project

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

Copyright The KubeVirt Authors.
*/

package metrics

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/rhobs/operator-observability-toolkit/pkg/operatormetrics"
	appsv1 "k8s.io/api/apps/v1"
	k8sv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/cache"

	k6tv1 "kubevirt.io/api/core/v1"
	instancetypev1beta1 "kubevirt.io/api/instancetype/v1beta1"
)

const mediumInstancetype = "u1.medium"

var _ = Describe("VM Stats Collector", func() {
	Describe("CollectVMsInfo", func() {
		It("should collect VM info with annotations", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "test-vm", Namespace: "default"},
				Spec: k6tv1.VirtualMachineSpec{
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Annotations: map[string]string{
								"vm.kubevirt.io/os":       "linux",
								"vm.kubevirt.io/workload": "server",
								"vm.kubevirt.io/flavor":   "large",
							},
						},
					},
				},
				Status: k6tv1.VirtualMachineStatus{
					PrintableStatus: k6tv1.VirtualMachineStatusRunning,
				},
			}

			results := CollectVMsInfo([]*k6tv1.VirtualMachine{vm})
			Expect(results).To(HaveLen(1))
			Expect(results[0].Labels[2]).To(Equal(""))
			Expect(results[0].Labels[3]).To(Equal("linux"))
			Expect(results[0].Labels[4]).To(Equal("server"))
			Expect(results[0].Labels[5]).To(Equal("large"))
			Expect(results[0].Labels[9]).To(Equal("running"))
			Expect(results[0].Labels[10]).To(Equal("running"))
			Expect(results[0].Labels[11]).To(Equal("test-vm"))
		})
	})

	Describe("CollectResourceRequestsAndLimits", func() {
		It("should collect memory requests from domain resources", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{
							Domain: k6tv1.DomainSpec{
								Resources: k6tv1.ResourceRequirements{
									Requests: k8sv1.ResourceList{
										k8sv1.ResourceMemory: resource.MustParse("1Gi"),
									},
								},
							},
						},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})

			var memFound bool
			for _, r := range results {
				if r.Metric == vmResourceRequests &&
					r.Labels[2] == "memory" && r.Labels[4] == "domain" {
					memFound = true
					q := resource.MustParse("1Gi")
					Expect(r.Value).To(Equal(float64(q.Value())))
				}
			}
			Expect(memFound).To(BeTrue())
		})

		It("should default to 1 CPU when no CPU spec is set", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{
							Domain: k6tv1.DomainSpec{},
						},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})

			var defaultCPUFound bool
			for _, r := range results {
				if r.Metric == vmResourceRequests &&
					r.Labels[2] == "cpu" && r.Labels[4] == "default" {
					defaultCPUFound = true
					Expect(r.Value).To(Equal(1.0))
				}
			}
			Expect(defaultCPUFound).To(BeTrue())
		})

		It("should apply a cluster instance type before reporting resources", func() {
			store := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(store.Add(&instancetypev1beta1.VirtualMachineClusterInstancetype{
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU:    instancetypev1beta1.CPUInstancetype{Guest: 4},
					Memory: instancetypev1beta1.MemoryInstancetype{Guest: resource.MustParse("8Gi")},
				},
			})).To(Succeed())
			storesRef.Store(&Stores{ClusterInstancetype: store})
			DeferCleanup(func() { storesRef.Store(nil) })

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Instancetype: &k6tv1.InstancetypeMatcher{Name: mediumInstancetype},
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{Domain: k6tv1.DomainSpec{}},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})
			Expect(vm.Spec.Template.Spec.Domain.CPU).To(BeNil())
			Expect(vm.Spec.Template.Spec.Domain.Memory).To(BeNil())

			guestMemory := resource.MustParse("8Gi")
			var cpu, memory bool
			for _, r := range results {
				if r.Metric != vmResourceRequests {
					continue
				}
				if r.Labels[2] == "cpu" && r.Labels[4] == "guest_effective" {
					cpu = true
					Expect(r.Value).To(Equal(4.0))
				}
				if r.Labels[2] == "memory" && r.Labels[4] == "guest" {
					memory = true
					Expect(r.Value).To(Equal(float64(guestMemory.Value())))
				}
			}
			Expect(cpu).To(BeTrue())
			Expect(memory).To(BeTrue())
		})

		It("should use the instance type captured in the controller revision", func() {
			live := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(live.Add(&instancetypev1beta1.VirtualMachineClusterInstancetype{
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU:    instancetypev1beta1.CPUInstancetype{Guest: 1},
					Memory: instancetypev1beta1.MemoryInstancetype{Guest: resource.MustParse("1Gi")},
				},
			})).To(Succeed())

			captured := &instancetypev1beta1.VirtualMachineClusterInstancetype{
				TypeMeta: metav1.TypeMeta{
					APIVersion: instancetypev1beta1.SchemeGroupVersion.String(),
					Kind:       "VirtualMachineClusterInstancetype",
				},
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU:    instancetypev1beta1.CPUInstancetype{Guest: 4},
					Memory: instancetypev1beta1.MemoryInstancetype{Guest: resource.MustParse("8Gi")},
				},
			}
			raw, err := json.Marshal(captured)
			Expect(err).NotTo(HaveOccurred())

			revisions := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(revisions.Add(&appsv1.ControllerRevision{
				ObjectMeta: metav1.ObjectMeta{Name: "rev", Namespace: "ns1"},
				Data:       runtime.RawExtension{Raw: raw},
			})).To(Succeed())
			storesRef.Store(&Stores{ClusterInstancetype: live, ControllerRevision: revisions})
			DeferCleanup(func() { storesRef.Store(nil) })

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Instancetype: &k6tv1.InstancetypeMatcher{
						Name: mediumInstancetype, RevisionName: "rev",
					},
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{Domain: k6tv1.DomainSpec{}},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})
			var cpu bool
			for _, r := range results {
				if r.Metric == vmResourceRequests && r.Labels[2] == "cpu" && r.Labels[4] == "guest_effective" {
					cpu = true
					Expect(r.Value).To(Equal(4.0))
				}
			}
			Expect(cpu).To(BeTrue())
		})

		It("should copy hugepages from the instance type", func() {
			store := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(store.Add(&instancetypev1beta1.VirtualMachineClusterInstancetype{
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU: instancetypev1beta1.CPUInstancetype{Guest: 4},
					Memory: instancetypev1beta1.MemoryInstancetype{
						Guest:     resource.MustParse("8Gi"),
						Hugepages: &k6tv1.Hugepages{PageSize: "2Mi"},
					},
				},
			})).To(Succeed())
			storesRef.Store(&Stores{ClusterInstancetype: store})
			DeferCleanup(func() { storesRef.Store(nil) })

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Instancetype: &k6tv1.InstancetypeMatcher{Name: mediumInstancetype},
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{Domain: k6tv1.DomainSpec{}},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})
			page := resource.MustParse("2Mi")
			var found bool
			for _, r := range results {
				if r.Metric == vmResourceRequests && r.Labels[2] == "memory" && r.Labels[4] == "hugepages" {
					found = true
					Expect(r.Value).To(Equal(float64(page.Value())))
				}
			}
			Expect(found).To(BeTrue())
		})

		It("should not replace a missing revision with the live instance type", func() {
			live := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(live.Add(&instancetypev1beta1.VirtualMachineClusterInstancetype{
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU:    instancetypev1beta1.CPUInstancetype{Guest: 8},
					Memory: instancetypev1beta1.MemoryInstancetype{Guest: resource.MustParse("8Gi")},
				},
			})).To(Succeed())
			storesRef.Store(&Stores{
				ClusterInstancetype: live,
				ControllerRevision:  cache.NewStore(cache.MetaNamespaceKeyFunc),
			})
			DeferCleanup(func() { storesRef.Store(nil) })

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Instancetype: &k6tv1.InstancetypeMatcher{
						Name: mediumInstancetype, RevisionName: "missing",
					},
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{Domain: k6tv1.DomainSpec{}},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})
			for _, r := range results {
				if r.Metric == vmResourceRequests && r.Labels[2] == "cpu" && r.Labels[4] == "guest_effective" {
					Expect(r.Value).To(Equal(1.0))
				}
			}
		})

		It("should skip the apply when the preference revision is missing", func() {
			live := cache.NewStore(cache.MetaNamespaceKeyFunc)
			Expect(live.Add(&instancetypev1beta1.VirtualMachineClusterInstancetype{
				ObjectMeta: metav1.ObjectMeta{Name: mediumInstancetype},
				Spec: instancetypev1beta1.VirtualMachineInstancetypeSpec{
					CPU:    instancetypev1beta1.CPUInstancetype{Guest: 4},
					Memory: instancetypev1beta1.MemoryInstancetype{Guest: resource.MustParse("8Gi")},
				},
			})).To(Succeed())
			storesRef.Store(&Stores{
				ClusterInstancetype: live,
				ControllerRevision:  cache.NewStore(cache.MetaNamespaceKeyFunc),
			})
			DeferCleanup(func() { storesRef.Store(nil) })

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Instancetype: &k6tv1.InstancetypeMatcher{Name: mediumInstancetype},
					Preference:   &k6tv1.PreferenceMatcher{Name: "pref", RevisionName: "missing"},
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{Domain: k6tv1.DomainSpec{}},
					},
				},
			}

			results := CollectResourceRequestsAndLimits([]*k6tv1.VirtualMachine{vm})
			for _, r := range results {
				if r.Metric == vmResourceRequests && r.Labels[2] == "cpu" && r.Labels[4] == "guest_effective" {
					Expect(r.Value).To(Equal(1.0))
				}
			}
		})
	})

	Describe("CollectVmsVnicInfo", func() {
		It("should collect vNIC info with pod network", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Spec: k6tv1.VirtualMachineSpec{
					Template: &k6tv1.VirtualMachineInstanceTemplateSpec{
						Spec: k6tv1.VirtualMachineInstanceSpec{
							Domain: k6tv1.DomainSpec{
								Devices: k6tv1.Devices{
									Interfaces: []k6tv1.Interface{
										{
											Name: "default",
											InterfaceBindingMethod: k6tv1.InterfaceBindingMethod{
												Masquerade: &k6tv1.InterfaceMasquerade{},
											},
										},
									},
								},
							},
							Networks: []k6tv1.Network{
								{
									Name: "default",
									NetworkSource: k6tv1.NetworkSource{
										Pod: &k6tv1.PodNetwork{},
									},
								},
							},
						},
					},
				},
			}

			results := CollectVmsVnicInfo([]*k6tv1.VirtualMachine{vm})
			Expect(results).To(HaveLen(1))
			Expect(results[0].Labels[3]).To(Equal("core"))
			Expect(results[0].Labels[4]).To(Equal("pod networking"))
			Expect(results[0].Labels[5]).To(Equal("masquerade"))
		})
	})

	Describe("ReportVMLabels", func() {
		It("should report VM labels as const labels", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "vm1",
					Namespace: "ns1",
					Labels: map[string]string{
						"app": "test",
					},
				},
			}

			results := ReportVMLabels(vm)
			Expect(results).To(HaveLen(1))
			Expect(results[0].ConstLabels).To(HaveKeyWithValue("label_app", "test"))
		})

		It("should return nil for VM without labels", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
			}
			Expect(ReportVMLabels(vm)).To(BeNil())
		})

		It("should drop labels that are not on the allowlist", func() {
			DeferCleanup(resetVMLabelsConfig)
			updateVMLabelsConfig(&k8sv1.ConfigMap{Data: map[string]string{
				"allowlist": "app",
			}})

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "vm1",
					Namespace: "ns1",
					Labels: map[string]string{
						"app": "test",
						"env": "dev",
					},
				},
			}

			results := ReportVMLabels(vm)
			Expect(results).To(HaveLen(1))
			Expect(results[0].ConstLabels).To(HaveKeyWithValue("label_app", "test"))
			Expect(results[0].ConstLabels).NotTo(HaveKey("label_env"))
		})

		It("should drop ignored labels and skip the metric when nothing remains", func() {
			DeferCleanup(resetVMLabelsConfig)
			updateVMLabelsConfig(&k8sv1.ConfigMap{Data: map[string]string{
				"ignorelist": "app",
			}})

			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "vm1",
					Namespace: "ns1",
					Labels:    map[string]string{"app": "test"},
				},
			}
			Expect(ReportVMLabels(vm)).To(BeNil())
		})
	})

	Describe("ReportVMStats", func() {
		It("should report timestamp metrics for VMs", func() {
			vm := &k6tv1.VirtualMachine{
				ObjectMeta: metav1.ObjectMeta{Name: "vm1", Namespace: "ns1"},
				Status: k6tv1.VirtualMachineStatus{
					PrintableStatus: k6tv1.VirtualMachineStatusRunning,
				},
			}

			results := ReportVMStats([]*k6tv1.VirtualMachine{vm})

			var timestamps []operatormetrics.CollectorResult
			for _, r := range results {
				for _, tm := range timestampMetrics {
					if r.Metric == tm {
						timestamps = append(timestamps, r)
					}
				}
			}
			Expect(timestamps).To(HaveLen(5))
		})
	})
})
