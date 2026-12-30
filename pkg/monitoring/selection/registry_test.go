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

// Integration tests for the group registry: these need the definition
// packages, which groups itself cannot import.
package selection_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/groups"
	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/selection"
)

func TestSelection(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Selection Suite")
}

const testNamespace = "kubevirt"

func indexes() selection.Indexes {
	idx, err := selection.BuildIndexes(testNamespace)
	Expect(err).ToNot(HaveOccurred())
	return idx
}

func metricIndex() map[string]groups.Name        { return indexes().Metrics }
func recordingRuleIndex() map[string]groups.Name { return indexes().RecordingRules }
func alertIndex() map[string]groups.Name         { return indexes().Alerts }

func selected(index map[string]groups.Name, raw string, defaulting groups.Defaulting) []string {
	got, _, err := groups.Resolve(index, raw, defaulting)
	Expect(err).ToNot(HaveOccurred())

	out := make([]string, 0, len(got))
	for name, on := range got {
		if on {
			out = append(out, name)
		}
	}
	return out
}

var _ = Describe("Group registry", func() {
	// Indexing fails on any item with a missing or unregistered group, so these
	// three cover the completeness requirement: an untagged definition could
	// never be selected by any flag value.
	It("places every metric in a known group", func() {
		Expect(metricIndex()).ToNot(BeEmpty())
	})

	It("places every recording rule in a known group", func() {
		Expect(recordingRuleIndex()).ToNot(BeEmpty())
	})

	It("selects HCO feature-gate aggregation with the inventory group", func() {
		index := recordingRuleIndex()
		Expect(selected(index, "inventory", groups.RuleDefaults)).To(ContainElement("cluster:kubevirt_hco_feature_gate_enabled:max"))
		Expect(selected(index, "-inventory", groups.RuleDefaults)).ToNot(ContainElement("cluster:kubevirt_hco_feature_gate_enabled:max"))
	})

	It("places every alert in a known group", func() {
		Expect(alertIndex()).ToNot(BeEmpty())
	})

	It("has no group that is empty", func() {
		used := map[groups.Name]bool{}
		for _, idx := range []map[string]groups.Name{metricIndex(), recordingRuleIndex(), alertIndex()} {
			for _, g := range idx {
				used[g] = true
			}
		}

		for _, g := range groups.All {
			Expect(used).To(HaveKey(g.Name),
				"group %q has no metrics, recording rules, or alerts", g.Name)
		}
	})

	// A collision would make a flag entry ambiguous, and Resolve prefers the
	// group, so an item would silently become unselectable by name.
	It("has no group name that collides with an item name", func() {
		for _, idx := range []map[string]groups.Name{metricIndex(), recordingRuleIndex(), alertIndex()} {
			for item := range idx {
				_, isGroup := groups.Lookup(groups.Name(item))
				Expect(isGroup).To(BeFalse(), "%q is both a group and an item name", item)
			}
		}
	})
})

// These lists are the contract behind "zero config duplicates nothing". Adding
// a Default: true group changes them, which is the moment to re-check that
// KubeVirt does not publish the same series.
var _ = Describe("Default selection", func() {
	It("exposes exactly the metrics KubeVirt does not publish", func() {
		Expect(selected(metricIndex(), "", groups.GroupDefaults)).To(ConsistOf(
			// guest-drivers
			"kubevirt_vmi_guest_device_driver_build_number",
			"kubevirt_guest_device_driver_minimum_build_number",
			"kubevirt_guest_device_driver_config_invalid",
			// guest-agent
			"kubevirt_vmi_guest_agent_connected",
			"kubevirt_vmi_guest_hostname",
			"kubevirt_vmi_guest_timezone",
			"kubevirt_vmi_guest_user_count",
			// guest-os
			"kubevirt_vmi_guest_os_info",
			// vmi-interfaces
			"kubevirt_vmi_guest_interface_info",
			// inventory
			"kubevirt_vmclone_info",
			"kubevirt_vmclone_create_date_timestamp_seconds",
			"kubevirt_vmexport_info",
			"kubevirt_vmexport_ttl_expiration_timestamp_seconds",
			"kubevirt_vmpool_info",
			"kubevirt_vmpool_desired_replicas",
			"kubevirt_vmpool_replicas",
			"kubevirt_vmpool_ready_replicas",
			"kubevirt_vmpool_paused",
			"kubevirt_vmpool_replica_failure",
			"kubevirt_vmrestore_info",
			"kubevirt_vmsnapshot_info",
			"kubevirt_vmsnapshot_create_date_timestamp_seconds",
			"kubevirt_vmi_migration_info",
			"kubevirt_network_attachment_definition_info",
			// guest-filesystem
			"kubevirt_vmi_filesystem_capacity_bytes",
			"kubevirt_vmi_filesystem_used_bytes",
			// vm-status
			"kubevirt_vm_create_date_timestamp_seconds",
			"kubevirt_vm_disk_allocated_size_bytes",
			"kubevirt_vm_error_status_last_transition_timestamp_seconds",
			"kubevirt_vm_info",
			"kubevirt_vm_labels",
			"kubevirt_vm_migrating_status_last_transition_timestamp_seconds",
			"kubevirt_vm_non_running_status_last_transition_timestamp_seconds",
			"kubevirt_vm_resource_limits",
			"kubevirt_vm_resource_requests",
			"kubevirt_vm_running_status_last_transition_timestamp_seconds",
			"kubevirt_vm_starting_status_last_transition_timestamp_seconds",
			"kubevirt_vm_vnic_info",
			"kubevirt_vm_restart_required",
			// vmi-status
			"kubevirt_vmi_info",
			"kubevirt_vmi_launcher_memory_overhead_bytes",
			"kubevirt_vmi_non_evictable",
			"kubevirt_vmi_status_addresses",
			"kubevirt_vmi_vnic_info",
			// vmi-migration
			"kubevirt_vmi_migration_end_time_seconds",
			"kubevirt_vmi_migration_failed",
			"kubevirt_vmi_migration_start_time_seconds",
			"kubevirt_vmi_migration_succeeded",
			"kubevirt_vmi_migrations_in_pending_phase",
			"kubevirt_vmi_migrations_in_running_phase",
			"kubevirt_vmi_migrations_in_scheduling_phase",
			"kubevirt_vmi_migrations_in_unset_phase",
			// vmi-cpu
			"kubevirt_vmi_cpu_system_usage_seconds_total",
			"kubevirt_vmi_cpu_usage_seconds_total",
			"kubevirt_vmi_cpu_user_usage_seconds_total",
			"kubevirt_vmi_guest_load_15m",
			"kubevirt_vmi_guest_load_1m",
			"kubevirt_vmi_guest_load_5m",
			// vmi-memory
			"kubevirt_vmi_memory_actual_balloon_bytes",
			"kubevirt_vmi_memory_available_bytes",
			"kubevirt_vmi_memory_cached_bytes",
			"kubevirt_vmi_memory_domain_bytes",
			"kubevirt_vmi_memory_pgmajfault_total",
			"kubevirt_vmi_memory_pgminfault_total",
			"kubevirt_vmi_memory_resident_bytes",
			"kubevirt_vmi_memory_swap_in_traffic_bytes",
			"kubevirt_vmi_memory_swap_out_traffic_bytes",
			"kubevirt_vmi_memory_unused_bytes",
			"kubevirt_vmi_memory_usable_bytes",
			// vmi-network
			"kubevirt_vmi_network_receive_bytes_total",
			"kubevirt_vmi_network_receive_errors_total",
			"kubevirt_vmi_network_receive_packets_dropped_total",
			"kubevirt_vmi_network_receive_packets_total",
			"kubevirt_vmi_network_transmit_bytes_total",
			"kubevirt_vmi_network_transmit_errors_total",
			"kubevirt_vmi_network_transmit_packets_dropped_total",
			"kubevirt_vmi_network_transmit_packets_total",
			// vmi-storage
			"kubevirt_vmi_storage_flush_requests_total",
			"kubevirt_vmi_storage_flush_times_seconds_total",
			"kubevirt_vmi_storage_iops_read_total",
			"kubevirt_vmi_storage_iops_write_total",
			"kubevirt_vmi_storage_read_times_seconds_total",
			"kubevirt_vmi_storage_read_traffic_bytes_total",
			"kubevirt_vmi_storage_write_times_seconds_total",
			"kubevirt_vmi_storage_write_traffic_bytes_total",
			// vmi-vcpu
			"kubevirt_vmi_vcpu_delay_seconds_total",
			"kubevirt_vmi_vcpu_seconds_total",
			"kubevirt_vmi_vcpu_wait_seconds_total",
			// vmi-dirty-rate
			"kubevirt_vmi_dirty_rate_bytes_per_second",
		))
	})

	It("exposes exactly the recording rules KubeVirt does not publish", func() {
		Expect(selected(recordingRuleIndex(), "", groups.RuleDefaults)).To(ConsistOf(
			"vmi:kubevirt_vmi_guest_device_driver_build_number:max",
			"cluster:kubevirt_network_attachment_definition_info:sum",
			"cluster:kubevirt_hco_feature_gate_enabled:max",
		))
	})

	It("exposes exactly the alerts KubeVirt does not publish", func() {
		Expect(selected(alertIndex(), "", groups.RuleDefaults)).To(ConsistOf(
			"OutdatedGuestDeviceDrivers",
			"KubeVirtVMIOrdinalPodInterfaceName",
			"VirtualMachineSnapshotFailed",
			"KubeVirtBlockIOLatencyHigh",
		))
	})
})

// ForFlags is what main() calls. These cover the wiring between the three
// flags and the definitions, which was unreachable while it lived in cmd.
var _ = Describe("ForFlags", func() {
	It("resolves the default selection across all three types", func() {
		sel, err := selection.ForFlags(testNamespace, "", "", "", groups.RuleDefaults)
		Expect(err).ToNot(HaveOccurred())

		Expect(sel.Metrics).To(HaveLen(89))
		Expect(sel.RecordingRules).To(HaveLen(3))
		Expect(sel.Alerts).To(HaveLen(4))
		Expect(sel.Empty).To(BeEmpty())

		for _, g := range []groups.Name{
			groups.GuestDrivers, groups.GuestAgent, groups.GuestOS, groups.GuestFilesystem,
			groups.Inventory, groups.VMIInterfaces,
			groups.VMStatus, groups.VMIStatus, groups.VMIMigration,
			groups.VMICPU, groups.VMIMemory, groups.VMINetwork, groups.VMIStorage,
			groups.VMIVCPU, groups.VMIDirtyRate,
		} {
			Expect(sel.EnabledGroups).To(HaveKeyWithValue(g, true))
		}
		Expect(sel.EnabledGroups).ToNot(HaveKey(groups.VirtAPI))
	})

	It("applies each flag to its own artifact type", func() {
		sel, err := selection.ForFlags(testNamespace, "all", "none", "virt-api", groups.GroupDefaults)
		Expect(err).ToNot(HaveOccurred())

		Expect(len(sel.Metrics)).To(BeNumerically(">", 23))
		Expect(sel.RecordingRules).To(BeEmpty())
		Expect(sel.Alerts).To(HaveLen(4))
	})

	It("names the flag that rejected an entry", func() {
		_, err := selection.ForFlags(testNamespace, "", "", "no-such-group", groups.GroupDefaults)
		Expect(err).To(MatchError(ContainSubstring(selection.AlertsFlag)))
		Expect(err).To(MatchError(ContainSubstring("no-such-group")))
	})

	// vmi-network has metrics but no alerts, and the three flags share one
	// vocabulary, so this is legal and has to be reported rather than looking
	// like an empty selection.
	It("reports a group with no items of the flag's type", func() {
		sel, err := selection.ForFlags(testNamespace, "", "", "vmi-network", groups.GroupDefaults)
		Expect(err).ToNot(HaveOccurred())
		Expect(sel.Alerts).To(BeEmpty())
		Expect(sel.Empty).To(HaveKeyWithValue(selection.AlertsFlag, ConsistOf("vmi-network")))
	})
})

// With the VMStatsCollector feature gate on, virt-operator does not publish
// prometheus-kubevirt-rules at all, so the groups that exist to avoid
// duplicating it would otherwise be published by nobody.
var _ = Describe("ForFlags with EveryGroup rule defaulting", func() {
	It("defaults the rules to every group", func() {
		sel, err := selection.ForFlags(testNamespace, "", "", "", groups.EveryGroup)
		Expect(err).ToNot(HaveOccurred())

		Expect(sel.RecordingRules).To(HaveLen(len(recordingRuleIndex())))
		Expect(sel.Alerts).To(HaveLen(len(alertIndex())))
		Expect(sel.Alerts).To(HaveKey("VirtAPIDown"))
		Expect(sel.RecordingRules).To(HaveKey("cluster:kubevirt_virt_api_up:sum"))
		Expect(sel.RecordingRules).To(HaveKey("cluster:kubevirt_hco_feature_gate_enabled:max"))
	})

	// EveryGroup widens rules only. The metrics default already includes every
	// metric the pinned KubeVirt dropped, so this must not grow it further.
	It("leaves the metrics defaulting untouched", func() {
		sel, err := selection.ForFlags(testNamespace, "", "", "", groups.EveryGroup)
		Expect(err).ToNot(HaveOccurred())

		Expect(sel.Metrics).To(HaveLen(89))
		Expect(sel.Metrics).To(HaveKey("kubevirt_vmi_memory_resident_bytes"))
		Expect(sel.Metrics).To(HaveLen(len(metricIndex())))
	})

	It("still honours an explicit rule allowlist", func() {
		sel, err := selection.ForFlags(testNamespace, "", "none", "virt-api", groups.EveryGroup)
		Expect(err).ToNot(HaveOccurred())

		Expect(sel.RecordingRules).To(BeEmpty())
		Expect(sel.Alerts).To(HaveLen(4))
	})
})
