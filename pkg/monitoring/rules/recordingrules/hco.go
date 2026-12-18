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

var hcoRecordingRules = []operatorrules.RecordingRule{
	{
		MetricsOpts: operatormetrics.MetricOpts{
			Name:        "cluster:kubevirt_hco_feature_gate_enabled:max",
			ExtraFields: groups.Tag(groups.Inventory),
			Help: "Whether an alpha or beta HyperConverged feature gate is configured as enabled (1) or disabled (0), " +
				"by feature_gate and phase. Reports enabled if any replica reports enabled; " +
				"absent when no source series is available.",
		},
		MetricType: operatormetrics.GaugeType,
		Expr:       intstr.FromString("max by (feature_gate, phase) (kubevirt_hco_feature_gate_enabled)"),
	},
}
