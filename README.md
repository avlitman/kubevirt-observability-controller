# kubevirt-observability-controller

A Kubernetes controller that externalizes KubeVirt monitoring, metrics,
recording rules, and alerts, into a standalone operator, decoupled from the main
KubeVirt deployment.

## Overview

The controller watches KubeVirt resources (VirtualMachine,
VirtualMachineInstance, migrations, snapshots, restores, exports, clones,
pools, and instance types) and exposes Prometheus metrics about them. It also
reconciles Prometheus Operator resources (PrometheusRule, ServiceMonitor) so
Prometheus can scrape those metrics and evaluate alerting/recording rules.

## Prerequisites

- Kubernetes cluster (v1.26+) with KubeVirt installed
- `kubectl` configured to access the cluster
- Container build tool (`docker` or `podman`)
- prometheus-operator CRDs installed (for PrometheusRule and ServiceMonitor)

## Quick Start

Build and push the image:

```sh
IMG=<your-registry>/virt-observability-controller:latest
make docker-build docker-push IMG=$IMG
```

Deploy to the cluster:

```sh
make deploy IMG=$IMG
```

For detailed deployment options, configuration flags, and verification steps, see [docs/deployment.md](docs/deployment.md).

## Selecting what to expose

KubeVirt still publishes the recording rules and alerts. Running both without
filtering double-publishes those. The metrics KubeVirt has dropped are on here
by default.

Selection works by **group**, a named bundle of metrics, recording rules, and
alerts that belong together. A group's metrics are on by default when KubeVirt
does not publish them, and its recording rules and alerts are on by default
only when KubeVirt does not publish those either. KubeVirt can drop the metrics
and keep the rules, so the two defaults are separate:

| Group | Metrics on by default |
|-------|------------------------|
| `vm-status`, `vmi-status`, `vmi-migration` | VM, VMI, and migration state collected from the API |
| `vmi-cpu`, `vmi-memory`, `vmi-network`, `vmi-storage`, `vmi-vcpu`, `vmi-dirty-rate`, `guest-filesystem` | Domain and guest stats. Collected only while `--enable-vmstats` is set |
| `guest-drivers`, `guest-agent`, `guest-os`, `vmi-interfaces`, `inventory` | Signals KubeVirt does not publish |

The recording rules and alerts in the VM, VMI, migration, and domain-stat
groups stay off, because KubeVirt still ships them in
`prometheus-kubevirt-rules`. The `virt-*` control plane groups stay off. See
[docs/metrics.md](docs/metrics.md#groups) for the full group listing.

With `--enable-vmstats`, the alert and recording rule defaults widen to every
group. That flag requires KubeVirt's `VMStatsCollector` feature gate, which
also makes virt-operator stop publishing `prometheus-kubevirt-rules` — so
there is no longer anything to duplicate, and the narrow rule default would
leave those rules published by nobody. See
[docs/deployment.md](docs/deployment.md#the-default-set-with---enable-vmstats).

### Changing the selection

```sh
# defaults, minus two groups
--metrics-allowlist=-guest-agent,-inventory

# defaults, plus the memory recording rules
--recording-rules-allowlist=+vmi-memory

# exactly one group, nothing else
--metrics-allowlist=guest-drivers

# exactly one metric
--metrics-allowlist=kubevirt_vmi_guest_device_driver_build_number
```

Each entry is a group name or an individual item name. A bare list is
absolute. Prefixing every entry with `+` or `-` adjusts the default set. The
two forms cannot be mixed. `all` and `none` select everything or nothing.
Unknown names are rejected at startup rather than silently ignored.

To replace KubeVirt's own monitoring rather than supplement it, pass `all` to
all three flags.

## Documentation

- [Deployment Guide](docs/deployment.md) — build, deploy, configure, and verify
- [Metrics Reference](docs/metrics.md) — full list of exposed metrics and recording rules
- [Monitoring Guidelines](docs/monitoring-guidelines.md) — conventions for alerts and recording rules
- [Running E2E Tests](docs/running-e2e-tests.md) — how to run end-to-end tests with kubevirtci

## Development

### Build

```sh
make build
```

### Run Tests

```sh
make test        # unit tests, Go rule linters, localized promtool tests, group defaults
make check       # all unit/rule tests plus the metric-name linter
make test-e2e    # end-to-end tests and published runbook checks (requires kubevirtci cluster)
```

### Lint

```sh
make lint
make lint-fix
make lint-metrics      # metric/recording-rule name linter (needs docker or podman)
make test-rules        # generated rule syntax + localized promtool unit tests
make prom-rules-verify # alias for test-rules
```

`make test` includes `test-rules`, which downloads a pinned native `promtool`.
To use an existing executable, set `PROMTOOL=/absolute/path/to/promtool`.
`make check` also runs `lint-metrics`, which needs `docker` or `podman`
(`CONTAINER_TOOL`, default `docker`).

`make test` also includes `verify-origins`, which checks every group's `Default`
flag against the KubeVirt release `hack/kubevirt.sh` pins. It clones that
checkout into `_kubevirt/` first; the test skips without one, so run it through
the target rather than as a bare `go test`. Point it at an existing clone with
`KUBEVIRT_DIR=/path/to/kubevirt go test ./test/origins/`.

`make test-e2e` checks each deployed alert's `runbook_url` with an HTTP HEAD
request and requires HTTP 200, as in KubeVirt. Merge the runbook into
`kubevirt/monitoring` and wait for it to be published before adding an alert.
Missing runbooks and network errors fail the check. The required
`pull-koc-functest` presubmit runs this suite through `automation/test.sh`.

Place rule fixtures beside their definitions under `pkg/monitoring/rules/`,
using the suffix `_test.promtool.yml` and `rule_files: [rules.yaml]`.
The runner generates all rules with install namespace `ci` and default runbook
URLs, then discovers and runs every fixture, including recording-rule tests.

Inventory collectors for snapshots, restores, exports, clones, and pools live
in `pkg/monitoring/metrics/vm/`; migration collectors live in
`pkg/monitoring/metrics/vmi/`. Registration, filtering, and informer setup stay
in the parent package. Collectors receive store getters so each scrape reads
the current informer store, including stores initialized after registration.

### Generate

```sh
make manifests   # regenerate RBAC manifests
make generate    # regenerate deepcopy and metrics docs
```

## Uninstall

If deployed with kustomize:

```sh
make undeploy
```

If deployed with a static manifest:

```sh
kubectl delete -f dist/install.yaml
```

## Contributing

Run `make help` for the full list of available `make` targets.

## License

Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
