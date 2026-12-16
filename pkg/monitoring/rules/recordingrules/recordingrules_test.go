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

package recordingrules

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/rhobs/operator-observability-toolkit/pkg/operatorrules"
)

func TestRecordingRules(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Recording Rules Suite")
}

var _ = Describe("Recording Rules", func() {
	var registry *operatorrules.Registry

	BeforeEach(func() {
		registry = operatorrules.NewRegistry()
	})

	It("should register all recording rules without error", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())

		rules := registry.ListRecordingRules()
		Expect(rules).ToNot(BeEmpty())
	})

	It("should include node recording rules", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("cluster:kubevirt_non_schedulable_nodes:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_nodes_allocatable:count"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_nodes_with_kvm:count"))
	})

	It("should include VM recording rules", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("namespace:kubevirt_vm:sum"))
	})

	It("should include the NetworkAttachmentDefinition recording rule", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("cluster:kubevirt_network_attachment_definition_info:sum"))
	})

	It("should include VMI recording rules", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("node:kubevirt_vmi_phase:sum"))
		Expect(ruleNames).To(HaveKey("vmi:kubevirt_vmi_memory_used_bytes:sum"))
	})

	It("should include deprecated recording rules", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("kubevirt_vmi_phase_count"))
		Expect(ruleNames).To(HaveKey("kubevirt_allocatable_nodes"))
	})

	It("should include virt component recording rules with namespace", func() {
		err := Register(registry, "test-namespace", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_api_up:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_api_pods_running:count"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_api_ready:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_controller_up:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_controller_leading:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_handler_up:sum"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_handler_pods_running:count"))
		Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_handler_ready:sum"))
	})

	It("should include the suspected orphaned PVC recording rule", func() {
		err := Register(registry, "kubevirt", nil)
		Expect(err).ToNot(HaveOccurred())
		rules := registry.ListRecordingRules()

		ruleNames := make(map[string]bool)
		for _, r := range rules {
			ruleNames[r.GetOpts().Name] = true
		}

		Expect(ruleNames).To(HaveKey("pvc:kubevirt_suspected_orphaned_storage_bytes:info"))
	})

	Context("allowlist filtering", func() {
		It("should register only allowlisted recording rules", func() {
			allowlist := map[string]bool{
				"cluster:kubevirt_virt_api_up:sum":           true,
				"cluster:kubevirt_non_schedulable_nodes:sum": true,
			}
			err := Register(registry, "kubevirt", allowlist)
			Expect(err).ToNot(HaveOccurred())

			rules := registry.ListRecordingRules()
			Expect(rules).To(HaveLen(2))

			ruleNames := make(map[string]bool)
			for _, r := range rules {
				ruleNames[r.GetOpts().Name] = true
			}

			Expect(ruleNames).To(HaveKey("cluster:kubevirt_virt_api_up:sum"))
			Expect(ruleNames).To(HaveKey("cluster:kubevirt_non_schedulable_nodes:sum"))
		})

		It("should register no recording rules when allowlist is empty map", func() {
			err := Register(registry, "kubevirt", map[string]bool{})
			Expect(err).ToNot(HaveOccurred())

			rules := registry.ListRecordingRules()
			Expect(rules).To(BeEmpty())
		})
	})
})
