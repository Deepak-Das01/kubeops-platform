package images

import (
	corev1 "k8s.io/api/core/v1"
)

// QualifyPodSpec rewrites all container and initContainer images on a PodSpec.
func QualifyPodSpec(spec *corev1.PodSpec) {
	if spec == nil {
		return
	}
	for i := range spec.Containers {
		spec.Containers[i].Image = Qualify(spec.Containers[i].Image)
	}
	for i := range spec.InitContainers {
		spec.InitContainers[i].Image = Qualify(spec.InitContainers[i].Image)
	}
	for i := range spec.EphemeralContainers {
		spec.EphemeralContainers[i].Image = Qualify(spec.EphemeralContainers[i].Image)
	}
}
