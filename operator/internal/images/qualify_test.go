package images

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestQualify(t *testing.T) {
	cases := map[string]string{
		"nginx:1.27-alpine":                    "docker.io/library/nginx:1.27-alpine",
		"busybox:1.36":                         "docker.io/library/busybox:1.36",
		"kubeops-console:1.3.2":                "localhost/kubeops-console:1.3.2",
		"kubernetesui/dashboard:v2.7.0":        "docker.io/kubernetesui/dashboard:v2.7.0",
		"kubevirtmanager/kubevirt-manager:1.5.4": "docker.io/kubevirtmanager/kubevirt-manager:1.5.4",
		"docker.io/library/nginx:1.27-alpine":  "docker.io/library/nginx:1.27-alpine",
		"localhost/kubeops-nfs:1.3.2":          "localhost/kubeops-nfs:1.3.2",
		"quay.io/oauth2-proxy/oauth2-proxy:v7": "quay.io/oauth2-proxy/oauth2-proxy:v7",
		"ghcr.io/dexidp/dex:v2.41.1":           "ghcr.io/dexidp/dex:v2.41.1",
		"registry.k8s.io/metrics-server/x:v1":  "registry.k8s.io/metrics-server/x:v1",
	}
	for in, want := range cases {
		if got := Qualify(in); got != want {
			t.Errorf("Qualify(%q)=%q want %q", in, got, want)
		}
	}
}

func TestQualifyUnstructuredWorkloads(t *testing.T) {
	obj := &unstructured.Unstructured{Object: map[string]interface{}{
		"kind": "Deployment",
		"spec": map[string]interface{}{
			"template": map[string]interface{}{
				"spec": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{"name": "c", "image": "nginx:1.27-alpine"},
					},
					"initContainers": []interface{}{
						map[string]interface{}{"name": "i", "image": "busybox:1.36"},
					},
				},
			},
		},
	}}
	QualifyUnstructuredWorkloads(obj)
	c, _, _ := unstructured.NestedString(obj.Object, "spec", "template", "spec", "containers", "0", "image")
	// NestedString with index path may not work — read slice
	items, _, _ := unstructured.NestedSlice(obj.Object, "spec", "template", "spec", "containers")
	img := items[0].(map[string]interface{})["image"].(string)
	if img != "docker.io/library/nginx:1.27-alpine" {
		t.Fatalf("container image=%q", img)
	}
	inits, _, _ := unstructured.NestedSlice(obj.Object, "spec", "template", "spec", "initContainers")
	iimg := inits[0].(map[string]interface{})["image"].(string)
	if iimg != "docker.io/library/busybox:1.36" {
		t.Fatalf("init image=%q", iimg)
	}
	_ = c
}
