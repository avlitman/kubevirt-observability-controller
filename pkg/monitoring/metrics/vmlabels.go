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
	"context"
	"slices"
	"strings"
	"sync"

	k8sv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	ctrl "sigs.k8s.io/controller-runtime"
)

const VMLabelsConfigMapName = "kubevirt-vm-labels-config"

const (
	vmLabelsAllowlistKey  = "allowlist"
	vmLabelsIgnorelistKey = "ignorelist"
)

type vmLabelsConfig struct {
	mu         sync.RWMutex
	allowlist  []string
	ignorelist []string
	allowAll   bool
}

var vmLabelsCfg = defaultVMLabelsConfig()

func defaultVMLabelsConfig() *vmLabelsConfig {
	return &vmLabelsConfig{
		allowlist:  []string{"*"},
		ignorelist: []string{},
		allowAll:   true,
	}
}

func (c *vmLabelsConfig) ShouldReport(label string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.allowlist) == 0 {
		return false
	}
	if slices.Contains(c.ignorelist, label) {
		return false
	}
	if c.allowAll {
		return true
	}
	return slices.Contains(c.allowlist, label)
}

func (c *vmLabelsConfig) update(cm *k8sv1.ConfigMap) {
	if cm == nil || cm.Data == nil {
		c.reset()
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if data, ok := cm.Data[vmLabelsAllowlistKey]; ok {
		c.allowlist = parseVMLabelList(data)
	} else {
		c.allowlist = []string{"*"}
	}
	c.allowAll = slices.Contains(c.allowlist, "*")
	if data, ok := cm.Data[vmLabelsIgnorelistKey]; ok {
		c.ignorelist = parseVMLabelList(data)
	} else {
		c.ignorelist = []string{}
	}
}

func (c *vmLabelsConfig) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.allowlist = []string{"*"}
	c.ignorelist = []string{}
	c.allowAll = true
}

func parseVMLabelList(data string) []string {
	parts := strings.Split(data, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		label := strings.TrimSpace(part)
		if label != "" {
			out = append(out, label)
		}
	}
	return out
}

func updateVMLabelsConfig(cm *k8sv1.ConfigMap) {
	vmLabelsCfg.update(cm)
}

func resetVMLabelsConfig() {
	vmLabelsCfg.reset()
}

// StartVMLabelsInformer watches kubevirt-vm-labels-config in the controller
// namespace and keeps the allowlist used by kubevirt_vm_labels. The manager
// cache already watches a different ConfigMap, so this informer is separate.
// It blocks until ctx is canceled.
func StartVMLabelsInformer(ctx context.Context, cfg *rest.Config, namespace string) error {
	if namespace == "" || cfg == nil {
		<-ctx.Done()
		return nil
	}

	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return err
	}

	lw := cache.NewListWatchFromClient(
		clientset.CoreV1().RESTClient(),
		"configmaps",
		namespace,
		fields.OneTermEqualSelector("metadata.name", VMLabelsConfigMapName),
	)
	informer := cache.NewSharedIndexInformer(lw, &k8sv1.ConfigMap{}, 0, cache.Indexers{})
	if _, err := informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    func(obj any) { updateVMLabelsConfig(configMapFromInformer(obj)) },
		UpdateFunc: func(_, obj any) { updateVMLabelsConfig(configMapFromInformer(obj)) },
		DeleteFunc: func(any) { resetVMLabelsConfig() },
	}); err != nil {
		return err
	}

	ctrl.Log.WithName("vm-labels").Info(
		"watching VM label ConfigMap", "namespace", namespace, "name", VMLabelsConfigMapName,
	)
	informer.Run(ctx.Done())
	return nil
}

func configMapFromInformer(obj any) *k8sv1.ConfigMap {
	if cm, ok := obj.(*k8sv1.ConfigMap); ok {
		return cm
	}
	if tombstone, ok := obj.(cache.DeletedFinalStateUnknown); ok {
		cm, _ := tombstone.Obj.(*k8sv1.ConfigMap)
		return cm
	}
	return nil
}
