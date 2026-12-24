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
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	k8sv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/cache"

	k6tv1 "kubevirt.io/api/core/v1"
	instancetypeapi "kubevirt.io/api/instancetype"
	instancetypev1beta1 "kubevirt.io/api/instancetype/v1beta1"
)

var revisionDecoder = func() runtime.Decoder {
	scheme := runtime.NewScheme()
	_ = instancetypev1beta1.AddToScheme(scheme)
	return serializer.NewCodecFactory(scheme).UniversalDeserializer()
}()

// applyInstanceTypeAndPreference fills CPU topology and guest memory on a
// copy of the VM, the same way kubevirt does before it reads resource
// requests. The cached object is left unchanged.
func applyInstanceTypeAndPreference(vm *k6tv1.VirtualMachine) {
	if vm.Spec.Instancetype == nil || vm.Spec.Template == nil {
		return
	}

	itSpec, itOK := findInstancetypeSpec(vm)
	prefSpec, prefOK := findPreferenceSpec(vm)
	if !itOK || !prefOK || itSpec == nil {
		return
	}

	spec := &vm.Spec.Template.Spec
	applyInstancetypeCPU(itSpec, prefSpec, spec)
	applyInstancetypeMemory(itSpec, spec)
}

func applyInstancetypeCPU(
	itSpec *instancetypev1beta1.VirtualMachineInstancetypeSpec,
	preferenceSpec *instancetypev1beta1.VirtualMachinePreferenceSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) {
	if itSpec.CPU.Guest == 0 || cpuConflicts(itSpec, vmiSpec) {
		return
	}

	if vmiSpec.Domain.CPU == nil {
		vmiSpec.Domain.CPU = &k6tv1.CPU{}
	}

	applyGuestCPUTopology(itSpec.CPU.Guest, preferenceSpec, vmiSpec)
}

func cpuConflicts(
	itSpec *instancetypev1beta1.VirtualMachineInstancetypeSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) bool {
	if _, ok := vmiSpec.Domain.Resources.Requests[k8sv1.ResourceCPU]; ok {
		return true
	}
	if _, ok := vmiSpec.Domain.Resources.Limits[k8sv1.ResourceCPU]; ok {
		return true
	}
	if vmiSpec.Domain.CPU == nil {
		return false
	}

	cpu := vmiSpec.Domain.CPU
	if cpu.Sockets != 0 || cpu.Cores != 0 || cpu.Threads != 0 {
		return true
	}
	if cpu.Model != "" && itSpec.CPU.Model != nil {
		return true
	}
	if cpu.DedicatedCPUPlacement && itSpec.CPU.DedicatedCPUPlacement != nil {
		return true
	}
	if cpu.IsolateEmulatorThread && itSpec.CPU.IsolateEmulatorThread != nil {
		return true
	}
	if cpu.NUMA != nil && itSpec.CPU.NUMA != nil {
		return true
	}
	if cpu.Realtime != nil && itSpec.CPU.Realtime != nil {
		return true
	}
	return false
}

func applyGuestCPUTopology(
	vCPUs uint32,
	preferenceSpec *instancetypev1beta1.VirtualMachinePreferenceSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) {
	vmiSpec.Domain.CPU.Cores = 1
	vmiSpec.Domain.CPU.Sockets = 1
	vmiSpec.Domain.CPU.Threads = 1
	if vCPUs == 1 {
		return
	}

	switch preferredTopology(preferenceSpec) {
	case instancetypev1beta1.DeprecatedPreferCores, instancetypev1beta1.Cores:
		vmiSpec.Domain.CPU.Cores = vCPUs
	case instancetypev1beta1.DeprecatedPreferThreads, instancetypev1beta1.Threads:
		vmiSpec.Domain.CPU.Threads = vCPUs
	case instancetypev1beta1.DeprecatedPreferSpread, instancetypev1beta1.Spread:
		applySpreadTopology(vCPUs, preferenceSpec, vmiSpec)
	default:
		vmiSpec.Domain.CPU.Sockets = vCPUs
	}
}

func preferredTopology(
	preferenceSpec *instancetypev1beta1.VirtualMachinePreferenceSpec,
) instancetypev1beta1.PreferredCPUTopology {
	if preferenceSpec != nil &&
		preferenceSpec.CPU != nil &&
		preferenceSpec.CPU.PreferredCPUTopology != nil {
		return *preferenceSpec.CPU.PreferredCPUTopology
	}
	return instancetypev1beta1.Sockets
}

func applySpreadTopology(
	vCPUs uint32,
	preferenceSpec *instancetypev1beta1.VirtualMachinePreferenceSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) {
	const defaultSpreadRatio uint32 = 2
	ratio := defaultSpreadRatio
	across := instancetypev1beta1.SpreadAcrossSocketsCores
	if preferenceSpec != nil {
		if preferenceSpec.PreferSpreadSocketToCoreRatio != 0 {
			ratio = preferenceSpec.PreferSpreadSocketToCoreRatio
		}
		if preferenceSpec.CPU != nil && preferenceSpec.CPU.SpreadOptions != nil {
			if preferenceSpec.CPU.SpreadOptions.Across != nil {
				across = *preferenceSpec.CPU.SpreadOptions.Across
			}
			if preferenceSpec.CPU.SpreadOptions.Ratio != nil {
				ratio = *preferenceSpec.CPU.SpreadOptions.Ratio
			}
		}
	}
	if ratio == 0 {
		ratio = defaultSpreadRatio
	}

	switch across {
	case instancetypev1beta1.SpreadAcrossCoresThreads:
		vmiSpec.Domain.CPU.Threads = ratio
		vmiSpec.Domain.CPU.Cores = vCPUs / ratio
	case instancetypev1beta1.SpreadAcrossSocketsCoresThreads:
		const threadsPerCore = 2
		vmiSpec.Domain.CPU.Threads = threadsPerCore
		vmiSpec.Domain.CPU.Cores = ratio
		vmiSpec.Domain.CPU.Sockets = vCPUs / threadsPerCore / ratio
	default:
		vmiSpec.Domain.CPU.Cores = ratio
		vmiSpec.Domain.CPU.Sockets = vCPUs / ratio
	}
}

func applyInstancetypeMemory(
	itSpec *instancetypev1beta1.VirtualMachineInstancetypeSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) {
	if itSpec.Memory.Guest.IsZero() || memoryConflicts(itSpec, vmiSpec) {
		return
	}

	if vmiSpec.Domain.Memory == nil {
		vmiSpec.Domain.Memory = &k6tv1.Memory{}
	}

	guest := itSpec.Memory.Guest.DeepCopy()
	vmiSpec.Domain.Memory.Guest = &guest

	const totalPercentage = 100
	if overcommit := itSpec.Memory.OvercommitPercent; overcommit > 0 {
		if vmiSpec.Domain.Resources.Requests == nil {
			vmiSpec.Domain.Resources.Requests = k8sv1.ResourceList{}
		}
		requested := int64(float32(guest.Value()) * (1 - float32(overcommit)/totalPercentage))
		vmiSpec.Domain.Resources.Requests[k8sv1.ResourceMemory] = *resource.NewQuantity(requested, guest.Format)
	}

	if itSpec.Memory.Hugepages != nil {
		vmiSpec.Domain.Memory.Hugepages = itSpec.Memory.Hugepages.DeepCopy()
	}
	if itSpec.Memory.MaxGuest != nil {
		maxGuest := itSpec.Memory.MaxGuest.DeepCopy()
		vmiSpec.Domain.Memory.MaxGuest = &maxGuest
	}
}

func memoryConflicts(
	itSpec *instancetypev1beta1.VirtualMachineInstancetypeSpec,
	vmiSpec *k6tv1.VirtualMachineInstanceSpec,
) bool {
	if vmiSpec.Domain.Memory != nil {
		if vmiSpec.Domain.Memory.Guest != nil {
			return true
		}
		if vmiSpec.Domain.Memory.Hugepages != nil && itSpec.Memory.Hugepages != nil {
			return true
		}
		if vmiSpec.Domain.Memory.MaxGuest != nil && itSpec.Memory.MaxGuest != nil {
			return true
		}
	}
	if _, ok := vmiSpec.Domain.Resources.Requests[k8sv1.ResourceMemory]; ok {
		return true
	}
	if _, ok := vmiSpec.Domain.Resources.Limits[k8sv1.ResourceMemory]; ok {
		return true
	}
	return false
}

func findInstancetypeSpec(
	vm *k6tv1.VirtualMachine,
) (*instancetypev1beta1.VirtualMachineInstancetypeSpec, bool) {
	rev, state := referencedRevision(
		vm.Namespace,
		vm.Spec.Instancetype.RevisionName,
		revisionNameFromRef(vm.Status.InstancetypeRef),
		vm.Spec.Instancetype.Name,
	)
	switch state {
	case revisionMissing:
		return nil, false
	case revisionReady:
		return instancetypeSpecFromRevision(rev)
	default:
		return instancetypeSpecFromStore(vm), true
	}
}

func findPreferenceSpec(
	vm *k6tv1.VirtualMachine,
) (*instancetypev1beta1.VirtualMachinePreferenceSpec, bool) {
	if vm.Spec.Preference == nil {
		return nil, true
	}
	rev, state := referencedRevision(
		vm.Namespace,
		vm.Spec.Preference.RevisionName,
		preferenceRevisionName(vm),
		vm.Spec.Preference.Name,
	)
	switch state {
	case revisionMissing:
		return nil, false
	case revisionReady:
		return preferenceSpecFromRevision(rev)
	default:
		return preferenceSpecFromStore(vm), true
	}
}

func revisionNameFromRef(ref *k6tv1.InstancetypeStatusRef) string {
	if ref == nil || ref.ControllerRevisionRef == nil {
		return ""
	}
	return ref.ControllerRevisionRef.Name
}

func preferenceRevisionName(vm *k6tv1.VirtualMachine) string {
	if vm.Status.PreferenceRef == nil || vm.Status.PreferenceRef.ControllerRevisionRef == nil {
		return ""
	}
	return vm.Status.PreferenceRef.ControllerRevisionRef.Name
}

const (
	revisionNone = iota
	revisionReady
	revisionMissing
)

func referencedRevision(
	namespace, revisionName, statusRevisionName, objectName string,
) (*appsv1.ControllerRevision, int) {
	if revisionName != "" {
		rev := revisionFromStore(namespace, revisionName)
		if rev == nil {
			return nil, revisionMissing
		}
		return rev, revisionReady
	}
	if statusRevisionName == "" {
		return nil, revisionNone
	}
	rev := revisionFromStore(namespace, statusRevisionName)
	if rev == nil {
		return nil, revisionMissing
	}
	if rev.Labels[instancetypeapi.ControllerRevisionObjectNameLabel] != objectName {
		return nil, revisionNone
	}
	return rev, revisionReady
}

func revisionFromStore(namespace, name string) *appsv1.ControllerRevision {
	s := getStores()
	if s == nil || s.ControllerRevision == nil || name == "" {
		return nil
	}
	obj, ok := storeObject(s.ControllerRevision, types.NamespacedName{Namespace: namespace, Name: name}.String())
	if !ok {
		return nil
	}
	rev, _ := obj.(*appsv1.ControllerRevision)
	return rev
}

func instancetypeSpecFromStore(vm *k6tv1.VirtualMachine) *instancetypev1beta1.VirtualMachineInstancetypeSpec {
	s := getStores()
	if s == nil {
		return nil
	}
	kind := strings.ToLower(vm.Spec.Instancetype.Kind)
	switch {
	case kind == instancetypeapi.SingularResourceName || kind == instancetypeapi.PluralResourceName:
		obj, ok := storeObject(s.Instancetype, types.NamespacedName{
			Namespace: vm.Namespace, Name: vm.Spec.Instancetype.Name,
		}.String())
		if !ok {
			return nil
		}
		it, _ := obj.(*instancetypev1beta1.VirtualMachineInstancetype)
		if it == nil {
			return nil
		}
		return &it.Spec
	case kind == "" ||
		kind == instancetypeapi.ClusterSingularResourceName ||
		kind == instancetypeapi.ClusterPluralResourceName:
		obj, ok := storeObject(s.ClusterInstancetype, vm.Spec.Instancetype.Name)
		if !ok {
			return nil
		}
		it, _ := obj.(*instancetypev1beta1.VirtualMachineClusterInstancetype)
		if it == nil {
			return nil
		}
		return &it.Spec
	default:
		return nil
	}
}

func preferenceSpecFromStore(vm *k6tv1.VirtualMachine) *instancetypev1beta1.VirtualMachinePreferenceSpec {
	s := getStores()
	if s == nil || vm.Spec.Preference == nil {
		return nil
	}
	kind := strings.ToLower(vm.Spec.Preference.Kind)
	switch {
	case kind == instancetypeapi.SingularPreferenceResourceName ||
		kind == instancetypeapi.PluralPreferenceResourceName:
		obj, ok := storeObject(s.Preference, types.NamespacedName{
			Namespace: vm.Namespace, Name: vm.Spec.Preference.Name,
		}.String())
		if !ok {
			return nil
		}
		pref, _ := obj.(*instancetypev1beta1.VirtualMachinePreference)
		if pref == nil {
			return nil
		}
		return &pref.Spec
	case kind == "" ||
		kind == instancetypeapi.ClusterSingularPreferenceResourceName ||
		kind == instancetypeapi.ClusterPluralPreferenceResourceName:
		obj, ok := storeObject(s.ClusterPreference, vm.Spec.Preference.Name)
		if !ok {
			return nil
		}
		pref, _ := obj.(*instancetypev1beta1.VirtualMachineClusterPreference)
		if pref == nil {
			return nil
		}
		return &pref.Spec
	default:
		return nil
	}
}

func storeObject(store cache.Store, key string) (any, bool) {
	if store == nil {
		return nil, false
	}
	obj, exists, err := store.GetByKey(key)
	if err != nil || !exists {
		return nil, false
	}
	return obj, true
}

func instancetypeSpecFromRevision(
	rev *appsv1.ControllerRevision,
) (*instancetypev1beta1.VirtualMachineInstancetypeSpec, bool) {
	obj, ok := decodeRevision(rev)
	if !ok {
		return nil, false
	}
	switch typed := obj.(type) {
	case *instancetypev1beta1.VirtualMachineInstancetype:
		return &typed.Spec, true
	case *instancetypev1beta1.VirtualMachineClusterInstancetype:
		return &typed.Spec, true
	default:
		return nil, false
	}
}

func preferenceSpecFromRevision(
	rev *appsv1.ControllerRevision,
) (*instancetypev1beta1.VirtualMachinePreferenceSpec, bool) {
	obj, ok := decodeRevision(rev)
	if !ok {
		return nil, false
	}
	switch typed := obj.(type) {
	case *instancetypev1beta1.VirtualMachinePreference:
		return &typed.Spec, true
	case *instancetypev1beta1.VirtualMachineClusterPreference:
		return &typed.Spec, true
	default:
		return nil, false
	}
}

func decodeRevision(rev *appsv1.ControllerRevision) (runtime.Object, bool) {
	if rev == nil {
		return nil, false
	}
	if len(rev.Data.Raw) == 0 {
		if rev.Data.Object == nil {
			return nil, false
		}
		return rev.Data.Object, true
	}
	obj, _, err := revisionDecoder.Decode(rev.Data.Raw, nil, nil)
	if err != nil {
		return nil, false
	}
	return obj, true
}
