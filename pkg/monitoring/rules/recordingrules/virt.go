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
	"fmt"

	"github.com/rhobs/operator-observability-toolkit/pkg/operatormetrics"
	"github.com/rhobs/operator-observability-toolkit/pkg/operatorrules"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/kubevirt/kubevirt-observability-controller/pkg/monitoring/groups"
)

func virtRecordingRules(namespace string) []operatorrules.RecordingRule {
	return []operatorrules.RecordingRule{
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_api_up:sum",
				ExtraFields: groups.Tag(groups.VirtAPI),
				Help:        "The number of virt-api pods that are up.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(up{namespace='%s', pod=~'virt-api-.*'}) or vector(0)", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_api_pods_running:count",
				ExtraFields: groups.Tag(groups.VirtAPI),
				Help:        "The number of virt-api pods that are running.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(podsRunningExpr(namespace, "api")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_api_ready:sum",
				ExtraFields: groups.Tag(groups.VirtAPI),
				Help:        "The number of virt-api pods that are ready.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(readyExpr(namespace, "api", "kubevirt_virt_api_ready_status")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_controller_pods_running:count",
				ExtraFields: groups.Tag(groups.VirtController),
				Help:        "The number of virt-controller pods that are running.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(podsRunningExpr(namespace, "controller")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_controller_up:sum",
				ExtraFields: groups.Tag(groups.VirtController),
				Help:        "The number of virt-controller pods that are up.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(up{pod=~'virt-controller-.*', namespace='%s'}) or vector(0)", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_controller_ready:sum",
				ExtraFields: groups.Tag(groups.VirtController),
				Help:        "The number of virt-controller pods that are ready.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(readyExpr(namespace, "controller", "kubevirt_virt_controller_ready_status")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_controller_leading:sum",
				ExtraFields: groups.Tag(groups.VirtController),
				Help:        "The number of virt-controller pods that are leading.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(kubevirt_virt_controller_leading_status{namespace='%s'}) or vector(0)", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_operator_up:sum",
				ExtraFields: groups.Tag(groups.VirtOperator),
				Help:        "The number of virt-operator pods that are up.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(up{namespace='%s', pod=~'virt-operator-.*'}) or vector(0)", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_operator_pods_running:count",
				ExtraFields: groups.Tag(groups.VirtOperator),
				Help:        "The number of virt-operator pods that are running.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(podsRunningExpr(namespace, "operator")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_operator_ready:sum",
				ExtraFields: groups.Tag(groups.VirtOperator),
				Help:        "The number of virt-operator pods that are ready.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(readyExpr(namespace, "operator", "kubevirt_virt_operator_ready_status")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_operator_leading:sum",
				ExtraFields: groups.Tag(groups.VirtOperator),
				Help:        "The number of virt-operator pods that are leading.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(kubevirt_virt_operator_leading_status{namespace='%s'})", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_handler_up:sum",
				ExtraFields: groups.Tag(groups.VirtHandler),
				Help:        "The number of virt-handler pods that are up.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr: intstr.FromString(
				fmt.Sprintf("sum(up{pod=~'virt-handler-.*', namespace='%s'}) or vector(0)", namespace),
			),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_handler_pods_running:count",
				ExtraFields: groups.Tag(groups.VirtHandler),
				Help:        "The number of virt-handler pods that are running.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(podsRunningExpr(namespace, "handler")),
		},
		{
			MetricsOpts: operatormetrics.MetricOpts{
				Name:        "cluster:kubevirt_virt_handler_ready:sum",
				ExtraFields: groups.Tag(groups.VirtHandler),
				Help:        "The number of virt-handler pods that are ready.",
			},
			MetricType: operatormetrics.GaugeType,
			Expr:       intstr.FromString(readyExpr(namespace, "handler", "kubevirt_virt_handler_ready_status")),
		},
	}
}

// workloadReplicasExpr is the real replica count from the Deployment or DaemonSet.
func workloadReplicasExpr(namespace, component string) string {
	if component == "handler" {
		return fmt.Sprintf(
			"kube_daemonset_status_number_ready{namespace='%s', daemonset='virt-%s'}",
			namespace, component,
		)
	}
	return fmt.Sprintf(
		"kube_deployment_status_replicas{namespace='%s', deployment='virt-%s'}",
		namespace, component,
	)
}

// podsRunningExpr counts Running pods, then up, then the workload's replica count.
// Matches kubevirt's recording rule so a missing kube-state-metrics series is not 0.
func podsRunningExpr(namespace, component string) string {
	runningExpr := fmt.Sprintf(
		"count(kube_pod_status_phase{pod=~'virt-%s-.*', namespace='%s', phase='Running'} == 1)",
		component, namespace,
	)
	upFallbackExpr := fmt.Sprintf(
		"sum(up{namespace='%s', pod=~'virt-%s-.*'})",
		namespace, component,
	)
	workloadFallbackExpr := fmt.Sprintf("sum(%s)", workloadReplicasExpr(namespace, component))
	return fmt.Sprintf("%s or %s or %s", runningExpr, upFallbackExpr, workloadFallbackExpr)
}

// readyExpr joins pod readiness with the component's own ready gauge, then
// falls back to that gauge, a real 0 when the scrape is down, or 0 replicas.
func readyExpr(namespace, component, readyStatusMetric string) string {
	joinExpr := fmt.Sprintf(
		"kube_pod_status_ready{pod=~'virt-%s-.*', namespace='%s', condition='true'} * on(pod, namespace) %s{namespace='%s'}",
		component, namespace, readyStatusMetric, namespace,
	)
	selfReportedExpr := fmt.Sprintf("%s{namespace='%s'}", readyStatusMetric, namespace)
	scrapeDownExpr := fmt.Sprintf(
		"count(kube_pod_status_phase{pod=~'virt-%s-.*', namespace='%s', phase='Running'} == 1 "+
			"and on(pod, namespace) up{pod=~'virt-%s-.*', namespace='%s'} == 0) * 0",
		component, namespace, component, namespace,
	)
	zeroReplicasExpr := fmt.Sprintf("sum(%s == 0)", workloadReplicasExpr(namespace, component))
	return fmt.Sprintf("sum(%s) or sum(%s) or (%s) or (%s)", joinExpr, selfReportedExpr, scrapeDownExpr, zeroReplicasExpr)
}
