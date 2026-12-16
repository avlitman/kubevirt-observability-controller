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

package alerts

import (
	"fmt"

	promv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

// excludedFilesystemTypesRegex contains filesystem types that should be ignored by space-usage alerts.
// Rationale:
// - Read-only image filesystems often appear 100% used and are not actionable for capacity (iso9660/CDFS, udf, squashfs, cramfs).
// - Windows QEMU Guest Agent reports optical media as CDFS (ISO 9660) or UDF, with casing that varies
// by guest; Linux reports iso9660/udf. Matching is case-insensitive so CDROMs (0 bytes free by definition)
// do not fire GuestFilesystemAlmostOutOfSpace.
// - Pseudo/kernel/ephemeral filesystems are not meaningful indicators of guest disk pressure
// (e.g., tmpfs, proc, sysfs, cgroup*, overlay, fuse.*).
// Keep this list aligned with common node_exporter exclusions to minimize noise in alerts.
const excludedFilesystemTypesRegex = "(?i)CDFS|iso9660|udf|squashfs|cramfs|tmpfs|devtmpfs|proc|sysfs|selinuxfs|securityfs|pstore|debugfs|" +
	"tracefs|configfs|binfmt_misc|bpf|devpts|mqueue|nsfs|rpc_pipefs|ramfs|rootfs|overlay|cgroup.*|fuse\\\\..*|fusectl"

// guestFilesystemUsagePercentExpr is used/capacity * 100 for guest filesystems that
// represent real, writable capacity (excludes optical/pseudo filesystems and Windows
// "System Reserved").
var guestFilesystemUsagePercentExpr = fmt.Sprintf(
	"(kubevirt_vmi_filesystem_used_bytes{%[1]s} / kubevirt_vmi_filesystem_capacity_bytes{%[1]s})*100",
	fmt.Sprintf(
		"namespace!='',file_system_type!~'%s',mount_point!='System Reserved'",
		excludedFilesystemTypesRegex,
	),
)

// withVMLabel wraps a PromQL expression with label_replace to add a "vm"
// typed resource label derived from the "name" label. This enables the
// monitoring-plugin to navigate from alerts to the VM resource page.
func withVMLabel(expr string) string {
	return withVMLabelFrom(expr, "name")
}

// withVMLabelFrom is like withVMLabel but copies from sourceLabel instead of
// "name" (e.g. KubeVirtVMIExcessiveMigrations exposes "vmi").
func withVMLabelFrom(expr, sourceLabel string) string {
	return fmt.Sprintf(`label_replace(%s, "vm", "$1", %q, "(.+)")`, expr, sourceLabel)
}

// clusterStatusAlerts are cluster-wide workload-health alerts: they carry
// operator_health_impact and no per-VM labels, so they classify as the
// virtualization operator at cluster layer while staying in the vmi-status
// selection group.
var clusterStatusAlerts = []promv1.Rule{
	{
		Alert: "VirtLauncherPodsStuckFailed",
		Expr: intstr.FromString(
			"sum(kube_pod_status_phase{phase='Failed', pod=~'virt-launcher-.*'}) >= 200",
		),
		For: ptr.To(promv1.Duration("10m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "At least 200 virt-launcher pods are stuck in Failed state " +
				"and not deleted for 10 minutes.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "critical",
			operatorHealthImpactLabelKey: "critical",
		},
	},
	{
		Alert: "OrphanedVirtualMachineInstances",
		Expr: intstr.FromString(
			"(((max by (node) (kube_pod_status_ready{condition='true',pod=~'virt-handler.*'} " +
				"* on(pod) group_left(node) max by(pod,node)" +
				"(kube_pod_info{pod=~'virt-handler.*',node!=''})) ) == 1) " +
				"or (count by (node)( kube_pod_info{pod=~'virt-launcher.*',node!=''})*0)) == 0",
		),
		For: ptr.To(promv1.Duration("10m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "No ready virt-handler pod detected on node {{ $labels.node }} " +
				"with running vmis for more than 10 minutes",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "warning",
		},
	},
}

var vmiStatusAlerts = []promv1.Rule{
	{
		Alert: "VMCannotBeEvicted",
		Expr: intstr.FromString(withVMLabel(
			"kubevirt_vmi_non_evictable * on(name, namespace) group_left() " +
				"topk by(name, namespace) (1, kubevirt_vmi_info{phase='running'}) == 1",
		)),
		For: ptr.To(promv1.Duration("1m")),
		Annotations: map[string]string{
			descriptionAnnotationKey: "Eviction policy for VirtualMachine {{ $labels.name }} " +
				"in namespace {{ $labels.namespace }} (on node {{ $labels.node }}) is set to " +
				"Live Migration but the VM is not migratable",
			summaryAnnotationKey: "The VM's eviction strategy is set to Live Migration " +
				"but the VM is not migratable",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "OutdatedVirtualMachineInstanceWorkloads",
		Expr:  intstr.FromString("kubevirt_vmi_number_of_outdated{namespace!=''} != 0"),
		For:   ptr.To(promv1.Duration("24h")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Some running VMIs are still active in outdated pods after " +
				"KubeVirt control plane update has completed.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "VMNonRecoverableOSPanic",
		// Diverges from kubevirt's original expression. The panic counter
		// is process-local in virt-handler: it resets when the handler
		// restarts, and a handler that starts observing an already
		// panicking VMI (after a restart or a live migration) begins a
		// fresh series at 1 instead of the VMI's lifetime count. The
		// new-counter fallback is therefore decided per exporter series,
		// keeping the instance and pod labels: a series exposed by a new
		// virt-handler is treated as new, while the previous handler's
		// stale series falls back to increase(). A new series counts its
		// first sample in the window plus the reset-aware increase:
		// increase() alone excludes the initial value, and the current
		// value alone loses panics from before a mid-window reset. The
		// first sample equals last_over_time minus delta, the raw
		// difference between the last and first samples. delta() and
		// increase() need at least two samples, so a series scraped
		// only once in the window falls back to its current value,
		// which is also its first sample. last_over_time also tolerates
		// scrape gaps at the 24h mark so an old counter is not mistaken
		// for a new one.
		Expr: intstr.FromString(withVMLabel(`
			floor(
				sum by (namespace, name) (
					(
						(
							last_over_time(kubevirt_vmi_guest_os_panic_total[24h])
							- delta(kubevirt_vmi_guest_os_panic_total[24h])
							+ increase(kubevirt_vmi_guest_os_panic_total[24h])
						)
						unless last_over_time(kubevirt_vmi_guest_os_panic_total[30m] offset 24h)
					)
					or (
						last_over_time(kubevirt_vmi_guest_os_panic_total[24h])
						unless last_over_time(kubevirt_vmi_guest_os_panic_total[30m] offset 24h)
					)
					or increase(kubevirt_vmi_guest_os_panic_total[24h])
				)
			) > 5
		`)),
		For: ptr.To(promv1.Duration("1m")),
		Annotations: map[string]string{
			summaryAnnotationKey:     "VM {{ $labels.name }} in namespace {{ $labels.namespace }} experienced a non-recoverable guest OS panic",
			descriptionAnnotationKey: "The VM has experienced {{ $value }} non-recoverable guest OS panic(s) in the last 24 hours.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "critical",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmStatusAlerts = []promv1.Rule{
	{
		Alert: "VirtualMachineStuckInUnhealthyState",
		Expr: intstr.FromString(withVMLabel(
			"sum by (name, namespace, status)(kubevirt_vm_info{status='provisioning'}==1 or " +
				"kubevirt_vm_info{status='starting'} == 1 " +
				"or kubevirt_vm_info{status='terminating'} == 1 or kubevirt_vm_info{status_group='error'} == 1) " +
				"unless on(name, namespace) kubevirt_vmi_info",
		)),
		For: ptr.To(promv1.Duration("10m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Virtual machine in {{ $labels.status }} state for more than 10 minutes",
			descriptionAnnotationKey: "Virtual machine {{ $labels.name }} in namespace {{ $labels.namespace }} " +
				"has been in {{ $labels.status }} state for more than 10 minutes.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "VirtualMachineStuckOnNode",
		Expr: intstr.FromString(withVMLabel(
			"sum by (name, namespace, status, node)((kubevirt_vm_info{status='starting'} == 1 " +
				"or kubevirt_vm_info{status='stopping'} == 1 or kubevirt_vm_info{status='terminating'} == 1 " +
				"or (kubevirt_vm_info{status_group='error'} == 1 " +
				"and on(name, namespace) kubevirt_vmi_info{phase=~'scheduled|running'}) ) " +
				"* on(name, namespace) group_left(node) topk by(name, namespace) (1, kubevirt_vmi_info{phase=~'scheduled|running'}))",
		)),
		For: ptr.To(promv1.Duration("5m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Virtual machine stuck in unhealthy state for more than 5 minutes",
			descriptionAnnotationKey: "Virtual machine {{ $labels.name }} in namespace {{ $labels.namespace }} " +
				"on node {{ $labels.node }} has been in {{ $labels.status }} state for more than 5 minutes. " +
				"This may indicate issues with the VM lifecycle on the target node.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmiMigrationAlerts = []promv1.Rule{
	{
		Alert: "KubeVirtVMIExcessiveMigrations",
		Expr: intstr.FromString(withVMLabelFrom(
			"sum by (vmi, namespace) (topk by (vmi, namespace, vmim) (1, max_over_time(kubevirt_vmi_migration_succeeded[1d]))) >= 12",
			"vmi",
		)),
		Annotations: map[string]string{
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.vmi }} in namespace " +
				"{{ $labels.namespace }} has been migrated more than 12 times during the last 24 hours",
			summaryAnnotationKey: "An excessive amount of migrations have been detected on " +
				"a VirtualMachineInstance in the last 24 hours.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmiCPUAlerts = []promv1.Rule{
	{
		Alert: "GuestVCPUQueueHighWarning",
		Expr:  intstr.FromString(withVMLabel("vmi:kubevirt_vmi_guest_queue_length:sum{namespace!=''} > 10")),
		Annotations: map[string]string{
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.name }} CPU queue length > 10",
			summaryAnnotationKey:     "Guest vCPU Queue within collection cycle > 10",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "GuestVCPUQueueHighCritical",
		Expr:  intstr.FromString(withVMLabel("vmi:kubevirt_vmi_guest_queue_length:sum{namespace!=''} > 20")),
		Annotations: map[string]string{
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.name }} CPU queue length > 20",
			summaryAnnotationKey:     "Guest vCPU Queue within collection cycle > 20",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "critical",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmiMemoryAlerts = []promv1.Rule{
	{
		Alert: "KubeVirtVMGuestMemoryPressure",
		Expr: intstr.FromString("((" +
			"(vmi:kubevirt_vmi_memory_headroom_ratio:sum < 0.05) and (vmi:kubevirt_vmi_pgmajfaults:rate5m > 5 " +
			"or (vmi:kubevirt_vmi_swap_traffic_bytes:rate5m > 1048576)) and (vmi:kubevirt_vmi_memory_available_bytes:sum > 0)) " +
			"* on(name, namespace) group_left(vm) " +
			"topk by(name, namespace) (1, " +
			"label_replace(label_replace(kubevirt_vmi_info{phase='running'}, 'vm', '$1', 'name', '(.+)'), 'name', '$1', 'vmi_pod', '(.+)')" +
			"))",
		),
		For: ptr.To(promv1.Duration("5m")),
		Annotations: map[string]string{
			descriptionAnnotationKey: "VirtualMachine {{ $labels.vm }} in namespace {{ $labels.namespace }} " +
				"is under memory pressure: low usable memory with elevated major faults and/or swap IO.",
			summaryAnnotationKey: "The VirtualMachine is under memory pressure (possible thrashing)",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "KubeVirtVMGuestMemoryAvailableLow",
		Expr: intstr.FromString(
			"((" +
				"(vmi:kubevirt_vmi_memory_headroom_ratio:sum < 0.03) " +
				"and (vmi:kubevirt_vmi_swap_traffic_bytes:rate30m < 2048) " +
				"and (vmi:kubevirt_vmi_pgmajfaults:rate30m < 1) " +
				"and (vmi:kubevirt_vmi_memory_available_bytes:sum > 0)) " +
				"* on(name, namespace) group_left(vm) " +
				"topk by(name, namespace) (1, " +
				"label_replace(label_replace(kubevirt_vmi_info{phase='running'}, 'vm', '$1', 'name', '(.+)'), 'name', '$1', 'vmi_pod', '(.+)'))" +
				")",
		),
		For: ptr.To(promv1.Duration("30m")),
		Annotations: map[string]string{
			descriptionAnnotationKey: "VirtualMachine {{ $labels.vm }} in namespace {{ $labels.namespace }} " +
				"has very low available memory (<3% headroom) for 30 minutes with no meaningful swap IO (likely no swap).",
			summaryAnnotationKey: "The VirtualMachine has low available memory without swap",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "info",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var guestFilesystemAlerts = []promv1.Rule{
	{
		Alert: "GuestFilesystemAlmostOutOfSpace",
		Expr:  intstr.FromString(withVMLabel(guestFilesystemUsagePercentExpr + " >= 85 < 95")),
		For:   ptr.To(promv1.Duration("10m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Guest filesystem is running out of space",
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.name }} in namespace {{ $labels.namespace }} " +
				"has filesystem {{ $labels.disk_name }} ({{ $labels.mount_point }}) usage above 85% (current: {{ $value }}%).",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
	{
		Alert: "GuestFilesystemAlmostOutOfSpace",
		Expr:  intstr.FromString(withVMLabel(guestFilesystemUsagePercentExpr + " >= 95")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Guest filesystem is critically low on space",
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.name }} in namespace {{ $labels.namespace }} " +
				"has filesystem {{ $labels.disk_name }} ({{ $labels.mount_point }}) usage above 95% (current: {{ $value }}%).",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "critical",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var guestDriverAlerts = []promv1.Rule{
	{
		Alert: "OutdatedGuestDeviceDrivers",
		Expr:  intstr.FromString(withVMLabel("vmi:kubevirt_vmi_guest_device_driver_build_number:max{namespace!=''}")),
		For:   ptr.To(promv1.Duration("1h")),
		Annotations: map[string]string{
			summaryAnnotationKey: "A guest device driver is outdated: its installed build is below the minimum " +
				"known build for that device and guest OS version.",
			descriptionAnnotationKey: "VirtualMachine {{ $labels.name }} in namespace {{ $labels.namespace }} " +
				"is running driver {{ $labels.driver_name }} version {{ $labels.driver_version }}, " +
				"which is below the minimum for guest OS version {{ $labels.guest_os_version_id }}.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmiInterfaceAlerts = []promv1.Rule{
	{
		Alert: "KubeVirtVMIOrdinalPodInterfaceName",
		Expr: intstr.FromString(withVMLabel(
			"count by (namespace, name) (" +
				"kubevirt_vmi_vnic_info{pod_interface_name=~'net[0-9]+'}" +
				") and on (namespace, name) " +
				"kubevirt_vmi_info{phase='running'}",
		)),
		For: ptr.To(promv1.Duration("5m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "A VirtualMachineInstance uses the deprecated " +
				"ordinal pod network interface naming scheme.",
			descriptionAnnotationKey: "VirtualMachineInstance {{ $labels.name }} in " +
				"namespace {{ $labels.namespace }} uses the deprecated ordinal pod " +
				"network interface naming scheme. Live-migrate it once, or stop and " +
				"start it, to adopt the new naming scheme.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}

var vmSnapshotAlerts = []promv1.Rule{
	{
		Alert: "VirtualMachineSnapshotFailed",
		// kubevirt_vmsnapshot_info already carries the real "vm" label (the
		// snapshot's source VM), so this expression must not use withVMLabel:
		// that would overwrite "vm" with the snapshot name.
		//
		// The max by drops the phase label, so a snapshot that moves from
		// InProgress to Failed stays one series and the "for" timer is not
		// reset by the phase transition. Keeping uid in the grouping gives
		// a snapshot that is deleted and recreated under the same name a
		// fresh alert identity, so the replacement does not inherit the
		// pending "for" timer.
		// A succeeded snapshot can still be waiting for CSI readiness.
		Expr: intstr.FromString(
			`max by (namespace, name, vm, uid) (` +
				`kubevirt_vmsnapshot_info{phase=~"failed|inprogress",ready_to_use="false"}) == 1`,
		),
		For: ptr.To(promv1.Duration("15m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "A VirtualMachineSnapshot has been unready and either failed or in progress " +
				"for at least 15 minutes.",
			descriptionAnnotationKey: "VirtualMachineSnapshot {{ $labels.name }} of VirtualMachine {{ $labels.vm }} " +
				"in namespace {{ $labels.namespace }} has been unready and either failed or in progress for at least 15 minutes.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}
