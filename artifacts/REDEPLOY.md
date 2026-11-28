# KubeOps operators — redeploy (v1.3.2)

Packed after FCOS/CRI-O image qualification + control-plane placement fixes.

## Artifacts

```text
artifacts/images/kubeops-console-1.3.2-amd64.tar
artifacts/images/kubeops-authentication-1.3.2-amd64.tar
artifacts/images/kubeops-nfs-1.3.2-amd64.tar
artifacts/images/kubeops-virtualization-1.3.2-amd64.tar
artifacts/images/kubeops-monitoring-1.3.2-amd64.tar
artifacts/images/kubeops-ceph-1.3.2-amd64.tar
artifacts/images/kubeops-metallb-1.3.2-amd64.tar
```

(Archives are gitignored; produce them with the pack steps below.)

## Highlights (v1.3.2)

- Fully-qualified images platform-wide (`images.Qualify*`) for CRI-O / FCOS
- Control-plane `nodeSelector` + tolerations for operators, Dex, dashboard, metrics, addon controllers/UIs
- MetalLB controller on CP; speakers remain DaemonSet-wide

## Pack (maintainer)

```bash
cd /root/kubeops-platform/operator   # or repo root operator/
VERSION=1.3.2
mkdir -p ../artifacts/images bin
for name_pkg in \
  kubeops-console:console \
  kubeops-authentication:oidc \
  kubeops-nfs:nfs \
  kubeops-monitoring:monitoring \
  kubeops-ceph:ceph \
  kubeops-virtualization:virtualization \
  kubeops-metallb:metallb
 do
  name=${name_pkg%%:*}; pkg=${name_pkg##*:}
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "bin/${name}" "./cmd/${pkg}"
  python3 ../scripts/pack-static-image.py "bin/${name}" "localhost/${name}:${VERSION}" \
    "../artifacts/images/${name}-${VERSION}-amd64.tar" --entrypoint /manager
done
```

## Redeploy

```bash
cd /path/to/kubeops-platform
# After loading tars onto every control-plane node (podman load / ctr import):
VERSION=1.3.2 LOAD_IMAGES=false BUILD_OPERATORS=false PACK_IMAGES=false ./scripts/install-operators.sh
```
