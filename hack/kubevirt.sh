#!/bin/bash
#
# Copyright 2022 Red Hat, Inc.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

export KUBEVIRT_PROVIDER=k8s-1.36
# Head of kubevirt/kubevirt#20423, which drops the metrics this controller
# now publishes by default. The commit is not on main yet, so install falls
# back to that pull ref when the SHA itself cannot be fetched.
export KUBEVIRT_COMMIT="${KUBEVIRT_COMMIT:-18daef1ee01b3c5e490a3a13fefc2b5a87816d4e}"
export KUBEVIRT_MEMORY_SIZE="${KUBEVIRT_MEMORY_SIZE:-9216M}"
export KUBEVIRT_DEPLOY_NP=true
export KUBEVIRT_DEPLOY_PROMETHEUS=true
export FEATURE_GATES="VMStatsCollector"

_base_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
_kubectl="${_base_dir}/_kubevirt/kubevirtci/cluster-up/kubectl.sh"
_kubessh="${_base_dir}/_kubevirt/kubevirtci/cluster-up/ssh.sh"
_kubevirtcicli="${_base_dir}/_kubevirt/kubevirtci/cluster-up/cli.sh"
_action=$1
shift

function kubevirt::install() {
  if [[ ! -d ${_base_dir}/_kubevirt ]]; then
    git init --quiet "${_base_dir}/_kubevirt"
    git -C "${_base_dir}/_kubevirt" remote add origin https://github.com/kubevirt/kubevirt.git
  fi

  # Re-fetch whenever the checkout is not already at KUBEVIRT_COMMIT
  local head
  head=$(git -C "${_base_dir}/_kubevirt" rev-parse HEAD 2>/dev/null || echo "")
  if [[ ${head} != "${KUBEVIRT_COMMIT}" ]]; then
    if ! git -C "${_base_dir}/_kubevirt" fetch --quiet --depth 1 origin "${KUBEVIRT_COMMIT}"; then
      # The pin can be a commit that exists only as the head of the migration
      # PR. Fetch that ref, then refuse anything other than the pinned SHA.
      if ! git -C "${_base_dir}/_kubevirt" fetch --quiet --depth 1 origin pull/20423/head; then
        echo "ERROR: could not fetch KUBEVIRT_COMMIT=${KUBEVIRT_COMMIT} in ${_base_dir}/_kubevirt" >&2
        exit 1
      fi
      local fetched
      fetched=$(git -C "${_base_dir}/_kubevirt" rev-parse FETCH_HEAD)
      if [[ ${fetched} != "${KUBEVIRT_COMMIT}" ]]; then
        echo "ERROR: pull/20423/head is ${fetched}, wanted KUBEVIRT_COMMIT=${KUBEVIRT_COMMIT}" >&2
        exit 1
      fi
    fi
    if ! git -C "${_base_dir}/_kubevirt" checkout --quiet FETCH_HEAD; then
      echo "ERROR: could not check out KUBEVIRT_COMMIT=${KUBEVIRT_COMMIT} in ${_base_dir}/_kubevirt" >&2
      exit 1
    fi
  fi
}

function kubevirt::up() {
  make cluster-up -C "${_base_dir}/_kubevirt" && make cluster-sync -C "${_base_dir}/_kubevirt"
}

function kubevirt::down() {
  make cluster-down -C "${_base_dir}/_kubevirt"
}

function kubevirt::sync() {
  make cluster-sync -C "${_base_dir}/_kubevirt"
}

function kubevirt::kubeconfig() {
  "${_base_dir}/_kubevirt/kubevirtci/cluster-up/kubeconfig.sh"
}

function kubevirt::registry() {
  port=$(${_kubevirtcicli} ports registry 2>/dev/null)
  echo "localhost:${port}"
}

kubevirt::install

case ${_action} in
  "install")
    ;;
  "up")
    kubevirt::up
    ;;
  "down")
    kubevirt::down
    ;;
  "sync")
    kubevirt::sync
    ;;
  "ssh")
    ${_kubessh} "$@"
    ;;
  "kubeconfig")
    kubevirt::kubeconfig
    ;;
  "registry")
    kubevirt::registry
    ;;
  "kubectl")
    ${_kubectl} "$@"
    ;;
  *)
    echo "No command provided, known commands are 'install', 'up', 'down', 'sync', 'ssh', 'kubeconfig', 'registry', 'kubectl'"
    exit 1
    ;;
esac
