# KubeVirt Observability Controller Metrics and Recording Rules

| Name | Group | Kind | Type | Description |
|------|-------|------|------|-------------|
| kubevirt_guest_device_driver_config_invalid | `guest-drivers` | Metric | Gauge | 1 while the guest device drivers ConfigMap present in the cluster is rejected and the last valid versions are kept, 0 otherwise. |
| kubevirt_guest_device_driver_minimum_build_number | `guest-drivers` | Metric | Gauge | Minimum guest device driver build number for a device and guest OS version, as declared in the guest device drivers ConfigMap. |
| kubevirt_network_attachment_definition_info | `inventory` | Metric | Gauge | Details about additional network interfaces attached to Virtual Machines. |
| kubevirt_vm_create_date_timestamp_seconds | `vm-status` | Metric | Gauge | Virtual Machine creation timestamp. |
| kubevirt_vm_disk_allocated_size_bytes | `vm-status` | Metric | Gauge | Allocated disk size of a Virtual Machine in bytes. |
| kubevirt_vm_error_status_last_transition_timestamp_seconds | `vm-status` | Metric | Counter | Virtual Machine last transition timestamp to error status. |
| kubevirt_vm_info | `vm-status` | Metric | Gauge | Information about Virtual Machines. |
| kubevirt_vm_labels | `vm-status` | Metric | Gauge | The metric exposes the VM labels as Prometheus labels. Configure allowed and ignored labels via the 'kubevirt-vm-labels-config' ConfigMap. |
| kubevirt_vm_migrating_status_last_transition_timestamp_seconds | `vm-status` | Metric | Counter | Virtual Machine last transition timestamp to migrating status. |
| kubevirt_vm_non_running_status_last_transition_timestamp_seconds | `vm-status` | Metric | Counter | Virtual Machine last transition timestamp to paused/stopped status. |
| kubevirt_vm_resource_limits | `vm-status` | Metric | Gauge | Resource limits set for a Virtual Machine. |
| kubevirt_vm_resource_requests | `vm-status` | Metric | Gauge | Resources requested by Virtual Machine. |
| kubevirt_vm_restart_required | `vm-status` | Metric | Gauge | 1 if the VirtualMachine has the RestartRequired condition set to True. 0 if the condition is false, absent, or unknown. |
| kubevirt_vm_running_status_last_transition_timestamp_seconds | `vm-status` | Metric | Counter | Virtual Machine last transition timestamp to running status. |
| kubevirt_vm_starting_status_last_transition_timestamp_seconds | `vm-status` | Metric | Counter | Virtual Machine last transition timestamp to starting status. |
| kubevirt_vm_vnic_info | `vm-status` | Metric | Gauge | Details of Virtual Machine vNIC interfaces. |
| kubevirt_vmclone_create_date_timestamp_seconds | `inventory` | Metric | Gauge | Virtual Machine Clone creation timestamp. |
| kubevirt_vmclone_info | `inventory` | Metric | Gauge | Information about VirtualMachineClones. |
| kubevirt_vmexport_info | `inventory` | Metric | Gauge | Information about VirtualMachineExports. |
| kubevirt_vmexport_ttl_expiration_timestamp_seconds | `inventory` | Metric | Gauge | Time at which a VirtualMachineExport will be deleted according to its TTL (status.ttlExpirationTime). |
| kubevirt_vmi_cpu_system_usage_seconds_total | `vmi-cpu` | Metric | Counter | Total CPU time spent in system mode. |
| kubevirt_vmi_cpu_usage_seconds_total | `vmi-cpu` | Metric | Counter | Total CPU time spent in all modes (sum of both vcpu and hypervisor usage). |
| kubevirt_vmi_cpu_user_usage_seconds_total | `vmi-cpu` | Metric | Counter | Total CPU time spent in user mode. |
| kubevirt_vmi_dirty_rate_bytes_per_second | `vmi-dirty-rate` | Metric | Gauge | Guest dirty-rate in bytes per second. |
| kubevirt_vmi_filesystem_capacity_bytes | `guest-filesystem` | Metric | Gauge | Total VM filesystem capacity in bytes. |
| kubevirt_vmi_filesystem_used_bytes | `guest-filesystem` | Metric | Gauge | Used VM filesystem capacity in bytes. |
| kubevirt_vmi_guest_agent_connected | `guest-agent` | Metric | Gauge | Whether the QEMU guest agent is connected to the VMI, from the AgentConnected condition in the VMI status. |
| kubevirt_vmi_guest_device_driver_build_number | `guest-drivers` | Metric | Gauge | Build number of the driver of a guest device, the last component of its version, as reported by the guest agent. Windows guests only. |
| kubevirt_vmi_guest_hostname | `guest-agent` | Metric | Gauge | Guest hostname from the guest agent. |
| kubevirt_vmi_guest_interface_info | `vmi-interfaces` | Metric | Gauge | Network interface information reported by the guest agent in the VMI status. |
| kubevirt_vmi_guest_load_15m | `vmi-cpu` | Metric | Gauge | Guest system load average over 15 minutes. |
| kubevirt_vmi_guest_load_1m | `vmi-cpu` | Metric | Gauge | Guest system load average over 1 minute. |
| kubevirt_vmi_guest_load_5m | `vmi-cpu` | Metric | Gauge | Guest system load average over 5 minutes. |
| kubevirt_vmi_guest_os_info | `guest-os` | Metric | Gauge | Guest OS information reported in the VMI status. |
| kubevirt_vmi_guest_timezone | `guest-agent` | Metric | Gauge | Guest timezone from the guest agent. |
| kubevirt_vmi_guest_user_count | `guest-agent` | Metric | Gauge | Number of logged-in users in the guest. |
| kubevirt_vmi_info | `vmi-status` | Metric | Gauge | Information about VirtualMachineInstances. |
| kubevirt_vmi_launcher_memory_overhead_bytes | `vmi-status` | Metric | Gauge | Estimation of the memory amount required for virt-launcher's infrastructure components. |
| kubevirt_vmi_memory_actual_balloon_bytes | `vmi-memory` | Metric | Gauge | Current balloon size in bytes. |
| kubevirt_vmi_memory_available_bytes | `vmi-memory` | Metric | Gauge | Amount of usable memory as seen by the domain. |
| kubevirt_vmi_memory_cached_bytes | `vmi-memory` | Metric | Gauge | The amount of memory that is being used to cache I/O and is available to be reclaimed. |
| kubevirt_vmi_memory_domain_bytes | `vmi-memory` | Metric | Gauge | The amount of memory in bytes allocated to the domain. |
| kubevirt_vmi_memory_pgmajfault_total | `vmi-memory` | Metric | Counter | The number of page faults when disk IO was required. |
| kubevirt_vmi_memory_pgminfault_total | `vmi-memory` | Metric | Counter | The number of other page faults, when disk IO was not required. |
| kubevirt_vmi_memory_resident_bytes | `vmi-memory` | Metric | Gauge | Resident set size of the process running the domain. |
| kubevirt_vmi_memory_swap_in_traffic_bytes | `vmi-memory` | Metric | Gauge | The total amount of data read from swap space of the guest in bytes. |
| kubevirt_vmi_memory_swap_out_traffic_bytes | `vmi-memory` | Metric | Gauge | The total amount of memory written out to swap space of the guest in bytes. |
| kubevirt_vmi_memory_unused_bytes | `vmi-memory` | Metric | Gauge | The amount of memory left completely unused by the system. |
| kubevirt_vmi_memory_usable_bytes | `vmi-memory` | Metric | Gauge | The amount of memory which can be reclaimed by balloon without pushing the guest system to swap. |
| kubevirt_vmi_migration_end_time_seconds | `vmi-migration` | Metric | Gauge | The time at which the migration ended. |
| kubevirt_vmi_migration_failed | `vmi-migration` | Metric | Gauge | Indicates if the VMI migration failed. |
| kubevirt_vmi_migration_info | `inventory` | Metric | Gauge | Information about VirtualMachineInstanceMigrations. |
| kubevirt_vmi_migration_start_time_seconds | `vmi-migration` | Metric | Gauge | The time at which the migration started. |
| kubevirt_vmi_migration_succeeded | `vmi-migration` | Metric | Gauge | Indicates if the VMI migration succeeded. |
| kubevirt_vmi_migrations_in_pending_phase | `vmi-migration` | Metric | Gauge | Number of current pending migrations. |
| kubevirt_vmi_migrations_in_running_phase | `vmi-migration` | Metric | Gauge | Number of current running migrations. |
| kubevirt_vmi_migrations_in_scheduling_phase | `vmi-migration` | Metric | Gauge | Number of current scheduling migrations. |
| kubevirt_vmi_migrations_in_unset_phase | `vmi-migration` | Metric | Gauge | Number of current unset migrations. |
| kubevirt_vmi_network_receive_bytes_total | `vmi-network` | Metric | Counter | Total network traffic received in bytes. |
| kubevirt_vmi_network_receive_errors_total | `vmi-network` | Metric | Counter | Total network received error packets. |
| kubevirt_vmi_network_receive_packets_dropped_total | `vmi-network` | Metric | Counter | The total number of rx packets dropped on vNIC interfaces. |
| kubevirt_vmi_network_receive_packets_total | `vmi-network` | Metric | Counter | Total network traffic received packets. |
| kubevirt_vmi_network_transmit_bytes_total | `vmi-network` | Metric | Counter | Total network traffic transmitted in bytes. |
| kubevirt_vmi_network_transmit_errors_total | `vmi-network` | Metric | Counter | Total network transmitted error packets. |
| kubevirt_vmi_network_transmit_packets_dropped_total | `vmi-network` | Metric | Counter | The total number of tx packets dropped on vNIC interfaces. |
| kubevirt_vmi_network_transmit_packets_total | `vmi-network` | Metric | Counter | Total network traffic transmitted packets. |
| kubevirt_vmi_non_evictable | `vmi-status` | Metric | Gauge | Indication for a VirtualMachine that its eviction strategy is set to Live Migration but is not migratable. |
| kubevirt_vmi_status_addresses | `vmi-status` | Metric | Gauge | The addresses of a VirtualMachineInstance. |
| kubevirt_vmi_storage_flush_requests_total | `vmi-storage` | Metric | Counter | Total storage flush requests. |
| kubevirt_vmi_storage_flush_times_seconds_total | `vmi-storage` | Metric | Counter | Total time spent on cache flushing. |
| kubevirt_vmi_storage_iops_read_total | `vmi-storage` | Metric | Counter | Total number of I/O read operations. |
| kubevirt_vmi_storage_iops_write_total | `vmi-storage` | Metric | Counter | Total number of I/O write operations. |
| kubevirt_vmi_storage_read_times_seconds_total | `vmi-storage` | Metric | Counter | Total time spent on read operations. |
| kubevirt_vmi_storage_read_traffic_bytes_total | `vmi-storage` | Metric | Counter | Total number of bytes read from storage. |
| kubevirt_vmi_storage_write_times_seconds_total | `vmi-storage` | Metric | Counter | Total time spent on write operations. |
| kubevirt_vmi_storage_write_traffic_bytes_total | `vmi-storage` | Metric | Counter | Total number of written bytes. |
| kubevirt_vmi_vcpu_delay_seconds_total | `vmi-vcpu` | Metric | Counter | Amount of time spent by each vcpu waiting in the queue instead of running. |
| kubevirt_vmi_vcpu_seconds_total | `vmi-vcpu` | Metric | Counter | Total amount of time spent in each state by each vcpu. |
| kubevirt_vmi_vcpu_wait_seconds_total | `vmi-vcpu` | Metric | Counter | Amount of time spent by each vcpu while waiting on I/O. |
| kubevirt_vmi_vnic_info | `vmi-status` | Metric | Gauge | Details of VirtualMachineInstance vNIC interfaces. |
| kubevirt_vmpool_desired_replicas | `inventory` | Metric | Gauge | Desired number of VirtualMachine replicas in a VirtualMachinePool (spec.replicas, default 1). |
| kubevirt_vmpool_info | `inventory` | Metric | Gauge | Information about VirtualMachinePools. |
| kubevirt_vmpool_paused | `inventory` | Metric | Gauge | Whether a VirtualMachinePool is paused (spec.paused). 1 if paused, 0 otherwise. |
| kubevirt_vmpool_ready_replicas | `inventory` | Metric | Gauge | Number of ready VirtualMachine replicas in a VirtualMachinePool (status.readyReplicas). |
| kubevirt_vmpool_replica_failure | `inventory` | Metric | Gauge | Whether a VirtualMachinePool has a ReplicaFailure condition set to True. 1 if failing, 0 otherwise. |
| kubevirt_vmpool_replicas | `inventory` | Metric | Gauge | Current number of VirtualMachine replicas in a VirtualMachinePool (status.replicas). |
| kubevirt_vmrestore_info | `inventory` | Metric | Gauge | Information about VirtualMachineRestores. |
| kubevirt_vmsnapshot_create_date_timestamp_seconds | `inventory` | Metric | Gauge | Virtual Machine Snapshot creation timestamp. |
| kubevirt_vmsnapshot_info | `inventory` | Metric | Gauge | Information about VirtualMachineSnapshots. |
| cluster:kubevirt_api_request_deprecated_total:sum | `virt-api` | Recording rule | Counter | The total number of requests to deprecated KubeVirt APIs, by API verb (e.g., LIST, WATCH). |
| cluster:kubevirt_hco_feature_gate_enabled:max | `inventory` | Recording rule | Gauge | Whether an alpha or beta HyperConverged feature gate is configured as enabled (1) or disabled (0), by feature_gate and phase. Reports enabled if any replica reports enabled; absent when no source series is available. |
| cluster:kubevirt_network_attachment_definition_info:sum | `inventory` | Recording rule | Gauge | Number of VirtualMachines attached to each NetworkAttachmentDefinition, summed for NetworkAttachmentDefinitions with this configuration. Two interfaces on one NetworkAttachmentDefinition count once. Keeps cni_type, ipam_type, udn_role, ovn_topology, and subnets_defined. subnets_defined is true when subnets is non-empty. A namespace/name reference is counted on that NetworkAttachmentDefinition. Each CNI plugin of one NetworkAttachmentDefinition is counted separately. |
| cluster:kubevirt_nodes_allocatable:count | `cluster-nodes` | Recording rule | Gauge | The number of allocatable nodes in the cluster. |
| cluster:kubevirt_nodes_with_kvm:count | `cluster-nodes` | Recording rule | Gauge | The number of nodes in the cluster that have the devices.kubevirt.io/kvm resource available. |
| cluster:kubevirt_non_schedulable_nodes:sum | `cluster-nodes` | Recording rule | Gauge | The number of non-schedulable nodes in the cluster. |
| cluster:kubevirt_virt_api_pods_running:count | `virt-api` | Recording rule | Gauge | The number of virt-api pods that are running. |
| cluster:kubevirt_virt_api_ready:sum | `virt-api` | Recording rule | Gauge | The number of virt-api pods that are ready. |
| cluster:kubevirt_virt_api_up:sum | `virt-api` | Recording rule | Gauge | The number of virt-api pods that are up. |
| cluster:kubevirt_virt_controller_leading:sum | `virt-controller` | Recording rule | Gauge | The number of virt-controller pods that are leading. |
| cluster:kubevirt_virt_controller_pods_running:count | `virt-controller` | Recording rule | Gauge | The number of virt-controller pods that are running. |
| cluster:kubevirt_virt_controller_ready:sum | `virt-controller` | Recording rule | Gauge | The number of virt-controller pods that are ready. |
| cluster:kubevirt_virt_controller_up:sum | `virt-controller` | Recording rule | Gauge | The number of virt-controller pods that are up. |
| cluster:kubevirt_virt_handler_pods_running:count | `virt-handler` | Recording rule | Gauge | The number of virt-handler pods that are running. |
| cluster:kubevirt_virt_handler_ready:sum | `virt-handler` | Recording rule | Gauge | The number of virt-handler pods that are ready. |
| cluster:kubevirt_virt_handler_up:sum | `virt-handler` | Recording rule | Gauge | The number of virt-handler pods that are up. |
| cluster:kubevirt_virt_operator_leading:sum | `virt-operator` | Recording rule | Gauge | The number of virt-operator pods that are leading. |
| cluster:kubevirt_virt_operator_pods_running:count | `virt-operator` | Recording rule | Gauge | The number of virt-operator pods that are running. |
| cluster:kubevirt_virt_operator_ready:sum | `virt-operator` | Recording rule | Gauge | The number of virt-operator pods that are ready. |
| cluster:kubevirt_virt_operator_up:sum | `virt-operator` | Recording rule | Gauge | The number of virt-operator pods that are up. |
| container:kubevirt_memory_delta_from_requested_bytes:max | `virt-operator` | Recording rule | Gauge | The delta between the pod with highest memory working set or rss and its requested memory for each container, virt-controller, virt-handler, virt-api, virt-operator and compute(virt-launcher). |
| kubevirt_allocatable_nodes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_nodes_allocatable:count. |
| kubevirt_api_request_deprecated_total | `deprecated` | Recording rule | Counter | [Deprecated] Replaced by cluster:kubevirt_api_request_deprecated_total:sum. |
| kubevirt_memory_delta_from_requested_bytes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by container:kubevirt_memory_delta_from_requested_bytes:max. |
| kubevirt_nodes_with_kvm | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_nodes_with_kvm:count. |
| kubevirt_number_of_vms | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by namespace:kubevirt_vm:sum. |
| kubevirt_virt_api_up | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_api_up:sum. |
| kubevirt_virt_controller_ready | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_controller_ready:sum. |
| kubevirt_virt_controller_up | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_controller_up:sum. |
| kubevirt_virt_handler_up | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_handler_up:sum. |
| kubevirt_virt_operator_leading | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_operator_leading:sum. |
| kubevirt_virt_operator_ready | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_operator_ready:sum. |
| kubevirt_virt_operator_up | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by cluster:kubevirt_virt_operator_up:sum. |
| kubevirt_vm_container_memory_request_margin_based_on_rss_bytes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by pod_container:kubevirt_vm_memory_request_margin_based_on_rss_bytes:sum. |
| kubevirt_vm_container_memory_request_margin_based_on_working_set_bytes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by pod_container:kubevirt_vm_memory_request_margin_based_on_working_set_bytes:sum. |
| kubevirt_vm_created_total | `deprecated` | Recording rule | Counter | [Deprecated] The total number of VMs created by namespace, since install. |
| kubevirt_vmi_guest_vcpu_queue | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by vmi:kubevirt_vmi_guest_queue_length:sum. |
| kubevirt_vmi_memory_used_bytes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by vmi:kubevirt_vmi_memory_used_bytes:sum. |
| kubevirt_vmi_migration_data_total_bytes | `deprecated` | Recording rule | Counter | [Deprecated] Replaced by kubevirt_vmi_migration_data_bytes_total. |
| kubevirt_vmi_phase_count | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by node:kubevirt_vmi_phase:sum. |
| kubevirt_vmsnapshot_disks_restored_from_source | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by vm:kubevirt_vmsnapshot_disks_restored:sum. |
| kubevirt_vmsnapshot_disks_restored_from_source_bytes | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by vm:kubevirt_vmsnapshot_restored_bytes:sum. |
| kubevirt_vmsnapshot_persistentvolumeclaim_labels | `deprecated` | Recording rule | Gauge | [Deprecated] Replaced by pvc:kubevirt_vmsnapshot_labels:info. |
| namespace:kubevirt_vm:sum | `vm-status` | Recording rule | Gauge | The number of VMs in the cluster by namespace. |
| node:kubevirt_vmi_phase:sum | `vmi-status` | Recording rule | Gauge | Sum of VMIs per phase and node. `phase` can be one of the following: [`Pending`, `Scheduling`, `Scheduled`, `Running`, `Succeeded`, `Failed`, `Unknown`]. |
| pod_container:kubevirt_vm_memory_request_margin_based_on_rss_bytes:sum | `vm-status` | Recording rule | Gauge | Difference between requested memory and rss for VM containers (request margin). Can be negative when usage exceeds request. |
| pod_container:kubevirt_vm_memory_request_margin_based_on_working_set_bytes:sum | `vm-status` | Recording rule | Gauge | Difference between requested memory and working set for VM containers (request margin). Can be negative when usage exceeds request. |
| pvc:kubevirt_suspected_orphaned_storage_bytes:info | `cluster-storage` | Recording rule | Gauge | Suspected orphaned persistent volume claims with their requested storage size in bytes. A PVC is considered suspected orphaned when it is not mounted by any pod and not allocated to any KubeVirt virtual machine disk. |
| pvc:kubevirt_vmsnapshot_labels:info | `vm-snapshot` | Recording rule | Gauge | Returns the labels of the persistent volume claims that are used for restoring virtual machines. |
| vm:kubevirt_vmsnapshot_disks_restored:sum | `vm-snapshot` | Recording rule | Gauge | Returns the total number of virtual machine disks restored from the source virtual machine. |
| vm:kubevirt_vmsnapshot_restored_bytes:sum | `vm-snapshot` | Recording rule | Gauge | Returns the amount of space in bytes restored from the source virtual machine. |
| vmi:kubevirt_vmi_gpu_fb_free:sum | `vmi-gpu` | Recording rule | Gauge | Framebuffer memory free (in bytes) of the GPU passed through to a virtual machine instance. |
| vmi:kubevirt_vmi_gpu_fb_used:sum | `vmi-gpu` | Recording rule | Gauge | Framebuffer memory used (in bytes) of the GPU passed through to a virtual machine instance. |
| vmi:kubevirt_vmi_gpu_gr_engine_active_ratio:sum | `vmi-gpu` | Recording rule | Gauge | Ratio (0-1) of the time the graphics engine was active on the GPU passed through to a virtual machine instance. |
| vmi:kubevirt_vmi_gpu_mem_copy_utilization_ratio:sum | `vmi-gpu` | Recording rule | Gauge | Memory utilization (0-1) of the GPU passed through to a virtual machine instance. |
| vmi:kubevirt_vmi_gpu_utilization_ratio:sum | `vmi-gpu` | Recording rule | Gauge | Utilization (0-1) of the time the GPU passed through to a virtual machine instance was busy. |
| vmi:kubevirt_vmi_guest_device_driver_build_number:max | `guest-drivers` | Recording rule | Gauge | One series per outdated (VMI, device) pair, valued at the installed build number: the installed guest device driver build is below the minimum known for that device and guest OS version. |
| vmi:kubevirt_vmi_guest_queue_length:sum | `vmi-cpu` | Recording rule | Gauge | Guest queue length. |
| vmi:kubevirt_vmi_memory_available_bytes:sum | `vmi-memory` | Recording rule | Gauge | Sum of available memory bytes per VMI (aggregated by name, namespace). |
| vmi:kubevirt_vmi_memory_headroom_ratio:sum | `vmi-memory` | Recording rule | Gauge | Usable memory to available memory ratio per VMI (aggregated by name, namespace). |
| vmi:kubevirt_vmi_memory_used_bytes:sum | `vmi-memory` | Recording rule | Gauge | Amount of `used` memory as seen by the domain. |
| vmi:kubevirt_vmi_pgmajfaults:rate30m | `vmi-memory` | Recording rule | Gauge | Rate of major page faults over 30 minutes per VMI (aggregated by name, namespace). |
| vmi:kubevirt_vmi_pgmajfaults:rate5m | `vmi-memory` | Recording rule | Gauge | Rate of major page faults over 5 minutes per VMI (aggregated by name, namespace). |
| vmi:kubevirt_vmi_swap_traffic_bytes:rate30m | `vmi-memory` | Recording rule | Gauge | Total swap I/O traffic rate over 30 minutes per VMI (swap in + swap out, aggregated by name, namespace). |
| vmi:kubevirt_vmi_swap_traffic_bytes:rate5m | `vmi-memory` | Recording rule | Gauge | Total swap I/O traffic rate over 5 minutes per VMI (swap in + swap out, aggregated by name, namespace). |
| vmi:kubevirt_vmi_vcpu:count | `vmi-vcpu` | Recording rule | Gauge | The number of the VMI vCPUs. |

## Groups

Metrics, recording rules, and alerts are selected by group. A column marked
`on` is enabled when that flag is empty, which is exactly the set
KubeVirt does not publish itself. Metrics and rules can differ: KubeVirt can
drop a group's metrics and keep its recording rules and alerts. See
[deployment.md](deployment.md#selecting-what-to-expose) for the flag grammar.

With `--enable-vmstats` the alert and recording rule defaults widen to
every group, because that flag depends on the VMStatsCollector feature gate
and the gate makes virt-operator skip prometheus-kubevirt-rules. The metrics
column is unchanged. See
[deployment.md](deployment.md#the-default-set-with---enable-vmstats).

| Group | Metrics | Rules | Description |
|-------|---------|-------|-------------|
| `virt-api` | off | off | virt-api availability, REST errors, and deprecated API usage |
| `virt-controller` | off | off | virt-controller availability, leadership, and REST errors |
| `virt-handler` | off | off | virt-handler rollout health and REST errors |
| `virt-operator` | off | off | virt-operator availability, leadership, and memory delta |
| `cluster-nodes` | off | off | Node counts for KVM capacity and schedulability |
| `cluster-storage` | off | off | Cluster storage capacity and allocation |
| `vm-status` | on | off | VirtualMachine status, resources, and lifecycle timestamps |
| `vm-snapshot` | off | off | VolumeSnapshot restore sizes and PVC labels |
| `vmi-status` | on | off | VirtualMachineInstance status, vNICs, and launcher overhead |
| `vmi-migration` | on | off | Migration phase counts, outcomes, and timestamps |
| `vmi-cpu` | on | off | Guest CPU time and load averages |
| `vmi-memory` | on | off | Guest memory usage, swap traffic, and page faults |
| `vmi-network` | on | off | Guest network interface traffic, errors, and drops |
| `vmi-storage` | on | on | Guest block device IOPS, traffic, and latency |
| `vmi-vcpu` | on | off | Per-vCPU time, wait, and delay |
| `vmi-dirty-rate` | on | off | Guest memory dirty rate |
| `vmi-gpu` | off | off | Guest GPU utilization |
| `vmi-interfaces` | on | on | Guest network interfaces and ordinal pod interface naming |
| `guest-agent` | on | on | Guest hostname, timezone, and logged-in user count |
| `guest-filesystem` | on | off | Guest filesystem capacity and usage |
| `guest-os` | on | on | Guest operating system identity |
| `guest-drivers` | on | on | Guest device driver versions and staleness |
| `inventory` | on | on | Snapshot, restore, export, clone, pool, migration, network attachment, and HCO feature-gate inventory |
| `deprecated` | off | off | Superseded recording rules kept for compatibility |

## Developing new metrics

All metrics documented here are auto-generated and reflect exactly what is being
exposed. After developing new metrics or changing old ones please regenerate
this document.
