package images

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// QualifyUnstructuredWorkloads rewrites container/initContainer images on Pod
// templates (Deployment, DaemonSet, StatefulSet, Job, ReplicaSet, CronJob) so
// CRI-O on FCOS never sees short names.
func QualifyUnstructuredWorkloads(obj *unstructured.Unstructured) {
	if obj == nil || obj.Object == nil {
		return
	}
	switch obj.GetKind() {
	case "Deployment", "DaemonSet", "StatefulSet", "ReplicaSet", "Job":
		qualifyContainerSlice(obj, "spec", "template", "spec", "containers")
		qualifyContainerSlice(obj, "spec", "template", "spec", "initContainers")
	case "CronJob":
		qualifyContainerSlice(obj, "spec", "jobTemplate", "spec", "template", "spec", "containers")
		qualifyContainerSlice(obj, "spec", "jobTemplate", "spec", "template", "spec", "initContainers")
	case "Pod":
		qualifyContainerSlice(obj, "spec", "containers")
		qualifyContainerSlice(obj, "spec", "initContainers")
	}
}

func qualifyContainerSlice(obj *unstructured.Unstructured, path ...string) {
	items, found, err := unstructured.NestedSlice(obj.Object, path...)
	if err != nil || !found {
		return
	}
	changed := false
	for i := range items {
		m, ok := items[i].(map[string]interface{})
		if !ok {
			continue
		}
		img, _ := m["image"].(string)
		if img == "" {
			continue
		}
		q := Qualify(img)
		if q != img {
			m["image"] = q
			items[i] = m
			changed = true
		}
	}
	if changed {
		_ = unstructured.SetNestedSlice(obj.Object, items, path...)
	}
}
