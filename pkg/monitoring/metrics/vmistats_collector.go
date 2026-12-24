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
	"slices"
	"strconv"
	"strings"

	"github.com/rhobs/operator-observability-toolkit/pkg/operatormetrics"
	k8sv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/cache"

	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/groups"

	k6tv1 "kubevirt.io/api/core/v1"

	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/metrics/internal/inventory"
)

// Interface info source reported in VirtualMachineInstanceNetworkInterface,
const infoSourceGuestAgent = "guest-agent"

var (
	VMIStatsCollector = operatormetrics.Collector{
		Metrics: []operatormetrics.Metric{
			vmiInfo,
			vmiEvictionBlocker,
			vmiAddresses,
			vmiMigrationStartTime,
			vmiMigrationEndTime,
			vmiVnicInfo,
			vmiLauncherMemoryOverhead,
			vmiGuestOSInfo,
			vmiGuestInterfaceInfo,
			vmiGuestAgentConnected,
		},
		CollectCallback: vmiStatsCollectorCallback,
	}

	vmiInfo = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_info",
			ExtraFields: groups.Tag(groups.VMIStatus),
			Help:        "Information about VirtualMachineInstances.",
		},
		[]string{
			"node", "namespace", "name", "uid",
			"phase", "os", "workload", "flavor",
			"instance_type", "preference",
			"guest_os_kernel_release", "guest_os_machine",
			"guest_os_arch", "guest_os_name", "guest_os_version_id",
			"evictable", "outdated",
			"has_panic_device",
			"vmi_pod",
		},
	)

	vmiEvictionBlocker = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_non_evictable",
			ExtraFields: groups.Tag(groups.VMIStatus),
			Help: "Indication for a VirtualMachine that its eviction strategy " +
				"is set to Live Migration but is not migratable.",
		},
		[]string{"node", "namespace", "name"},
	)

	vmiAddresses = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_status_addresses",
			ExtraFields: groups.Tag(groups.VMIStatus),
			Help:        "The addresses of a VirtualMachineInstance.",
		},
		[]string{
			"node", "namespace", "name",
			"vnic_name", "interface_name", "address", "type",
		},
	)

	vmiMigrationStartTime = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_migration_start_time_seconds",
			ExtraFields: groups.Tag(groups.VMIMigration),
			Help:        "The time at which the migration started.",
		},
		[]string{"node", "namespace", "name", "migration_name", "uid"},
	)

	vmiMigrationEndTime = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_migration_end_time_seconds",
			ExtraFields: groups.Tag(groups.VMIMigration),
			Help:        "The time at which the migration ended.",
		},
		[]string{"node", "namespace", "name", "migration_name", "uid", "status"},
	)

	vmiVnicInfo = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_vnic_info",
			ExtraFields: groups.Tag(groups.VMIStatus),
			Help:        "Details of VirtualMachineInstance vNIC interfaces.",
		},
		[]string{
			"name", "namespace", "vnic_name",
			"binding_type", "network", "binding_name", "model",
			"pod_interface_name",
		},
	)

	vmiLauncherMemoryOverhead = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_launcher_memory_overhead_bytes",
			ExtraFields: groups.Tag(groups.VMIStatus),
			Help: "Estimation of the memory amount required for " +
				"virt-launcher's infrastructure components.",
		},
		[]string{"namespace", "name"},
	)

	vmiGuestOSInfo = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_guest_os_info",
			ExtraFields: groups.Tag(groups.GuestOS),
			Help:        "Guest OS information reported in the VMI status.",
		},
		[]string{
			"node", "namespace", "name",
			"os_name", "os_version", "os_id", "kernel_release", "machine",
		},
	)

	vmiGuestInterfaceInfo = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_guest_interface_info",
			ExtraFields: groups.Tag(groups.VMIInterfaces),
			Help: "Network interface information reported by the guest agent " +
				"in the VMI status.",
		},
		[]string{
			"node", "namespace", "name",
			"interface_name", "network_name", "mac", "ip_address",
		},
	)

	vmiGuestAgentConnected = operatormetrics.NewGaugeVec(
		operatormetrics.MetricOpts{
			Name:        "kubevirt_vmi_guest_agent_connected",
			ExtraFields: groups.Tag(groups.GuestAgent),
			Help: "Whether the QEMU guest agent is connected to the VMI, " +
				"from the AgentConnected condition in the VMI status.",
		},
		[]string{"node", "namespace", "name"},
	)
)

func vmiStatsCollectorCallback() []operatormetrics.CollectorResult {
	s := getStores()
	if s == nil || s.VMI == nil {
		return []operatormetrics.CollectorResult{}
	}

	cachedObjs := s.VMI.List()
	if len(cachedObjs) == 0 {
		return []operatormetrics.CollectorResult{}
	}

	vmis := make([]*k6tv1.VirtualMachineInstance, len(cachedObjs))
	for i, obj := range cachedObjs {
		vmis[i] = obj.(*k6tv1.VirtualMachineInstance)
	}

	return ReportVMIsStats(vmis)
}

func ReportVMIsStats(
	vmis []*k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	crs := make([]operatormetrics.CollectorResult, 0, len(vmis)*8)

	for _, vmi := range vmis {
		crs = append(crs, CollectVMIInfo(vmi), getEvictionBlocker(vmi))
		crs = append(crs, collectVMIInterfacesInfo(vmi)...)
		crs = append(crs, CollectVMIMigrationTime(vmi)...)
		crs = append(crs, CollectVMIsVnicInfo(vmi)...)
		crs = append(crs, collectVMILauncherMemoryOverhead(vmi))
		crs = append(crs, collectVMIGuestOSInfo(vmi)...)
		crs = append(crs, collectVMIGuestInterfaces(vmi)...)
		crs = append(crs, collectVMIGuestAgentConnected(vmi))
	}

	return crs
}

func collectVMILauncherMemoryOverhead(
	vmi *k6tv1.VirtualMachineInstance,
) operatormetrics.CollectorResult {
	var memoryOverheadValue int64
	if vmi.Status.Memory != nil && vmi.Status.Memory.MemoryOverhead != nil {
		memoryOverheadValue = vmi.Status.Memory.MemoryOverhead.Value()
	}

	return operatormetrics.CollectorResult{
		Metric: vmiLauncherMemoryOverhead,
		Labels: []string{vmi.Namespace, vmi.Name},
		Value:  float64(memoryOverheadValue),
	}
}

func CollectVMIInfo(
	vmi *k6tv1.VirtualMachineInstance,
) operatormetrics.CollectorResult {
	os, workload, flavor := GetSystemInfoFromAnnotations(vmi.Annotations)
	instanceType := getVMIInstancetype(vmi)
	preference := getVMIPreference(vmi)
	kernelRelease, machineArch, name, versionID := GetGuestOSInfo(vmi)
	machineType := getVMIMachine(vmi)
	vmiPod := getVMIPod(vmi)
	var relatedVMLabels map[string]string
	if vmName := relatedVirtualMachineName(vmi); vmName != None {
		relatedVMLabels = map[string]string{"vm": vmName}
	}

	return operatormetrics.CollectorResult{
		Metric: vmiInfo,
		Labels: []string{
			vmi.Status.NodeName, vmi.Namespace, vmi.Name, string(vmi.UID),
			GetVMIPhase(vmi), os, workload, flavor,
			instanceType, preference,
			kernelRelease, machineType, machineArch, name, versionID,
			strconv.FormatBool(IsVMIEvictable(vmi)),
			strconv.FormatBool(IsVMIOutdated(vmi)),
			strconv.FormatBool(hasPanicDevice(vmi)),
			vmiPod,
		},
		ConstLabels: relatedVMLabels,
		Value:       1.0,
	}
}

func relatedVirtualMachineName(vmi *k6tv1.VirtualMachineInstance) string {
	owner := metav1.GetControllerOf(vmi)
	if owner == nil || owner.Kind != k6tv1.VirtualMachineGroupVersionKind.Kind {
		return None
	}
	return owner.Name
}

func hasPanicDevice(vmi *k6tv1.VirtualMachineInstance) bool {
	return len(vmi.Spec.Domain.Devices.PanicDevices) > 0
}

func getVMIMachine(vmi *k6tv1.VirtualMachineInstance) string {
	if vmi.Status.Machine != nil {
		return vmi.Status.Machine.Type
	}
	return ""
}

func getVMIPod(vmi *k6tv1.VirtualMachineInstance) string {
	idx := getIndexers()
	if idx == nil || idx.KVPod == nil {
		return None
	}

	objs, err := idx.KVPod.ByIndex(
		cache.NamespaceIndex, vmi.Namespace,
	)
	if err != nil {
		return None
	}

	for _, obj := range objs {
		pod, ok := obj.(*k8sv1.Pod)
		if !ok {
			continue
		}

		if pod.Labels["kubevirt.io/created-by"] == string(vmi.UID) &&
			pod.Status.Phase == k8sv1.PodRunning &&
			vmi.Status.NodeName == pod.Spec.NodeName {
			return pod.Name
		}
	}

	return None
}

func getVMIInstancetype(vmi *k6tv1.VirtualMachineInstance) string {
	s := getStores()
	if name, ok := vmi.Annotations[k6tv1.InstancetypeAnnotation]; ok {
		key := types.NamespacedName{
			Namespace: vmi.Namespace, Name: name,
		}
		return FetchResourceName(key.String(), s.Instancetype)
	}

	if name, ok := vmi.Annotations[k6tv1.ClusterInstancetypeAnnotation]; ok {
		return FetchResourceName(name, s.ClusterInstancetype)
	}

	return None
}

func getVMIPreference(vmi *k6tv1.VirtualMachineInstance) string {
	s := getStores()
	if name, ok := vmi.Annotations[k6tv1.PreferenceAnnotation]; ok {
		key := types.NamespacedName{
			Namespace: vmi.Namespace, Name: name,
		}
		return FetchResourceName(key.String(), s.Preference)
	}

	if name, ok := vmi.Annotations[k6tv1.ClusterPreferenceAnnotation]; ok {
		return FetchResourceName(name, s.ClusterPreference)
	}

	return None
}

func getEvictionBlocker(
	vmi *k6tv1.VirtualMachineInstance,
) operatormetrics.CollectorResult {
	nonEvictable := 1.0
	if IsVMIEvictable(vmi) {
		nonEvictable = 0.0
	}

	return operatormetrics.CollectorResult{
		Metric: vmiEvictionBlocker,
		Labels: []string{vmi.Status.NodeName, vmi.Namespace, vmi.Name},
		Value:  nonEvictable,
	}
}

func collectVMIInterfacesInfo(
	vmi *k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	var crs []operatormetrics.CollectorResult

	for _, iface := range vmi.Status.Interfaces {
		if cr := collectVMIInterfaceInfo(vmi, iface); cr != nil {
			crs = append(crs, *cr)
		}
	}

	return crs
}

func collectVMIInterfaceInfo(
	vmi *k6tv1.VirtualMachineInstance,
	iface k6tv1.VirtualMachineInstanceNetworkInterface,
) *operatormetrics.CollectorResult {
	interfaceType := "ExternalInterface"

	if iface.IP == "" {
		if iface.Name == "" && iface.InterfaceName == "" {
			return nil
		}
		interfaceType = "SystemInterface"
	}

	return &operatormetrics.CollectorResult{
		Metric: vmiAddresses,
		Labels: []string{
			vmi.Status.NodeName, vmi.Namespace, vmi.Name,
			iface.Name, iface.InterfaceName, iface.IP, interfaceType,
		},
		Value: 1.0,
	}
}

func collectVMIGuestOSInfo(
	vmi *k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	info := vmi.Status.GuestOSInfo
	if info.Name == "" && info.Version == "" && info.ID == "" &&
		info.KernelRelease == "" && info.Machine == "" {
		return nil
	}

	return []operatormetrics.CollectorResult{{
		Metric: vmiGuestOSInfo,
		Labels: []string{
			vmi.Status.NodeName, vmi.Namespace, vmi.Name,
			info.Name, info.Version, info.ID, info.KernelRelease, info.Machine,
		},
		Value: 1.0,
	}}
}

func collectVMIGuestInterfaces(
	vmi *k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	interfaces := vmi.Status.Interfaces
	crs := make([]operatormetrics.CollectorResult, 0, len(interfaces))

	for _, iface := range interfaces {
		if !guestAgentReported(iface.InfoSource) {
			continue
		}

		crs = append(crs, operatormetrics.CollectorResult{
			Metric: vmiGuestInterfaceInfo,
			Labels: []string{
				vmi.Status.NodeName, vmi.Namespace, vmi.Name,
				iface.InterfaceName, iface.Name, iface.MAC, iface.IP,
			},
			Value: 1.0,
		})
	}

	return crs
}

func guestAgentReported(infoSource string) bool {
	for source := range strings.SplitSeq(infoSource, ",") {
		if strings.TrimSpace(source) == infoSourceGuestAgent {
			return true
		}
	}

	return false
}

func collectVMIGuestAgentConnected(
	vmi *k6tv1.VirtualMachineInstance,
) operatormetrics.CollectorResult {
	return operatormetrics.CollectorResult{
		Metric: vmiGuestAgentConnected,
		Labels: []string{vmi.Status.NodeName, vmi.Namespace, vmi.Name},
		Value:  inventory.BoolGaugeValue(isGuestAgentConnected(vmi)),
	}
}

// isGuestAgentConnected reports whether the VMI carries the
// AgentConnected condition with status True. virt-handler removes the
// condition when the agent channel disconnects, so a VMI without the
// condition has no connected agent.
func isGuestAgentConnected(vmi *k6tv1.VirtualMachineInstance) bool {
	return slices.ContainsFunc(vmi.Status.Conditions, func(condition k6tv1.VirtualMachineInstanceCondition) bool {
		return condition.Type == k6tv1.VirtualMachineInstanceAgentConnected &&
			condition.Status == k8sv1.ConditionTrue
	})
}

func CollectVMIMigrationTime(
	vmi *k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	var cr []operatormetrics.CollectorResult

	if vmi.Status.MigrationState == nil {
		return cr
	}

	migrationName := getMigrationNameFromUID(
		vmi.Status.MigrationState.MigrationUID,
	)

	if vmi.Status.MigrationState.StartTimestamp != nil {
		cr = append(cr, operatormetrics.CollectorResult{
			Metric: vmiMigrationStartTime,
			Value: float64(
				vmi.Status.MigrationState.StartTimestamp.Unix(),
			),
			Labels: []string{
				vmi.Status.NodeName, vmi.Namespace, vmi.Name, migrationName,
				string(vmi.Status.MigrationState.MigrationUID),
			},
		})
	}

	if vmi.Status.MigrationState.EndTimestamp != nil {
		cr = append(cr, operatormetrics.CollectorResult{
			Metric: vmiMigrationEndTime,
			Value: float64(
				vmi.Status.MigrationState.EndTimestamp.Unix(),
			),
			Labels: []string{
				vmi.Status.NodeName, vmi.Namespace, vmi.Name,
				migrationName,
				string(vmi.Status.MigrationState.MigrationUID),
				CalculateMigrationStatus(vmi.Status.MigrationState),
			},
		})
	}

	return cr
}

func getMigrationNameFromUID(migrationUID types.UID) string {
	idx := getIndexers()
	if idx == nil || idx.VMIMigration == nil {
		return None
	}

	objs, err := idx.VMIMigration.ByIndex(
		ByMigrationUIDIndex, string(migrationUID),
	)
	if err != nil || len(objs) == 0 {
		return None
	}

	return objs[0].(*k6tv1.VirtualMachineInstanceMigration).Name
}

func CollectVMIsVnicInfo(
	vmi *k6tv1.VirtualMachineInstance,
) []operatormetrics.CollectorResult {
	interfaces := vmi.Spec.Domain.Devices.Interfaces
	results := make(
		[]operatormetrics.CollectorResult, 0, len(interfaces),
	)
	networks := vmi.Spec.Networks
	podInterfaceNames := podInterfaceNamesByVnic(vmi)

	for _, iface := range interfaces {
		model := ModelNone
		if iface.Model != "" {
			model = iface.Model
		}
		bindingType, bindingName := GetBinding(iface)
		networkName, matchFound := GetNetworkName(iface.Name, networks)
		if !matchFound {
			continue
		}

		results = append(results, operatormetrics.CollectorResult{
			Metric: vmiVnicInfo,
			Labels: []string{
				vmi.Name, vmi.Namespace, iface.Name,
				bindingType, networkName, bindingName, model,
				podInterfaceNames[iface.Name],
			},
			Value: 1.0,
		})
	}

	return results
}

// podInterfaceNamesByVnic maps a vNIC's logical name to the pod network
// interface name reported for it in the VMI status (e.g. eth0,
// pod914f438d88d). The name is empty when the status has no matching entry yet.
func podInterfaceNamesByVnic(
	vmi *k6tv1.VirtualMachineInstance,
) map[string]string {
	names := make(map[string]string, len(vmi.Status.Interfaces))
	for _, iface := range vmi.Status.Interfaces {
		names[iface.Name] = iface.PodInterfaceName
	}

	return names
}
