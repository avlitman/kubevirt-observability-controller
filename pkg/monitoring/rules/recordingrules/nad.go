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
	"github.com/rhobs/operator-observability-toolkit/pkg/operatormetrics"
	"github.com/rhobs/operator-observability-toolkit/pkg/operatorrules"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/groups"
)

var networkAttachmentDefinitionRecordingRules = []operatorrules.RecordingRule{
	{
		MetricsOpts: operatormetrics.MetricOpts{
			Name:        "cluster:kubevirt_network_attachment_definition_info:sum",
			ExtraFields: groups.Tag(groups.Inventory),
			Help: "Number of VirtualMachines attached to each NetworkAttachmentDefinition, summed for NetworkAttachmentDefinitions with this configuration. " +
				"Two interfaces on one NetworkAttachmentDefinition count once. " +
				"Keeps cni_type, ipam_type, udn_role, ovn_topology, and subnets_defined. " +
				"subnets_defined is true when subnets is non-empty. " +
				"A namespace/name reference is counted on that NetworkAttachmentDefinition. " +
				"Each CNI plugin of one NetworkAttachmentDefinition is counted separately.",
		},
		MetricType: operatormetrics.GaugeType,
		Expr: intstr.FromString(
			"sum by (cni_type, ipam_type, udn_role, ovn_topology, subnets_defined) (" +
				"label_replace(label_replace(" +
				"kubevirt_network_attachment_definition_info, " +
				"\"subnets_defined\", \"false\", \"ovn_subnets\", \".*\"), " +
				"\"subnets_defined\", \"true\", \"ovn_subnets\", \".+\") " +
				"* on (namespace, network) group_left() " +
				"count by (namespace, network) (" +
				"count by (namespace, network, name, vm_namespace) (" +
				"label_replace(label_replace(label_replace(" +
				"kubevirt_vm_vnic_info{network=~\".+/.+\"}, " +
				"\"vm_namespace\", \"$1\", \"namespace\", \"(.+)\"), " +
				"\"namespace\", \"$1\", \"network\", \"([^/]+)/.+\"), " +
				"\"network\", \"$1\", \"network\", \"[^/]+/(.+)\") " +
				"or label_replace(" +
				"kubevirt_vm_vnic_info{network!=\"pod networking\",network!~\".+/.+\"}, " +
				"\"vm_namespace\", \"$1\", \"namespace\", \"(.+)\")" +
				")))",
		),
	},
}
