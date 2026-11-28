# Product overview — Kube Dashboard / kubeops-platform v1.3.2

Short product summary. Install and operations live in the root [README.md](../README.md).

## Positioning

**Kube Dashboard** is a themed Kubernetes console based on upstream Dashboard **v2.7.0**, managed by **`kubeops-*` operators**, with Dex OIDC login by default. Addons (NFS, Virtualization, Monitoring, Ceph, MetalLB) install from the console **Addons** page.

## Release **v1.3.2**

Focused on **Fedora CoreOS / CRI-O** and multi-node HA labs:

- Fully-qualified container images everywhere (`images.Qualify` / `QualifyPodSpec` / `QualifyUnstructuredWorkloads`) — no short names that CRI-O rejects without a TTY
- Platform Deployments (operators, Dex, dashboard, metrics, addon controllers/UIs) pinned to **control-plane** nodes (`nodeSelector` + NoSchedule tolerations)
- MetalLB **controller** on controllers; **speakers** remain DaemonSet-wide for L2
- Install script (`install-operators.sh`) re-applies CP placement for Dex/dashboard/metrics after install

Operator images: `localhost/kubeops-*:1.3.2`.

## Deliverables

- Operators + CRDs (`operator/`)
- Install automation (`scripts/install-operators.sh`, `scripts/kubeops-installer.sh`)
- Classic kustomize path (`deploy/`, `scripts/install.sh`)
- Product docs (`README.md`, `docs/`)

## Support model

Community / lab packaging. Validate against your cluster security policy before production use.
