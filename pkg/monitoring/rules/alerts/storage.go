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
	promv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

const blockIOLatencyExpr = `count(
  (
    sum by (namespace, name) (
      increase(kubevirt_vmi_storage_io_latency_seconds_count[5m])
    )
    -
    sum by (namespace, name) (
      increase(kubevirt_vmi_storage_io_latency_seconds_bucket{le=~"1|1\\.0"}[5m])
    )
  ) > 0
) > 0`

var blockIOLatencyAlerts = []promv1.Rule{
	{
		Alert: "KubeVirtBlockIOLatencyHigh",
		Expr:  intstr.FromString(blockIOLatencyExpr),
		For:   ptr.To(promv1.Duration("5m")),
		Annotations: map[string]string{
			summaryAnnotationKey: "Block I/O on a virtual machine is slower than 1 second.",
			descriptionAnnotationKey: "{{ $value }} virtual machine(s) recorded block I/O slower than " +
				"1 second for 5 minutes. Operations of 30 seconds or more fall in this same histogram bucket.",
		},
		Labels: map[string]string{
			severityAlertLabelKey:        "warning",
			operatorHealthImpactLabelKey: "none",
		},
	},
}
