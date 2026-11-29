package diagram

import (
	"reflect"
	"testing"
)

func TestFamily_Kubernetes(t *testing.T) {
	tests := []struct {
		resourceType string
		want         []string
	}{
		{"kubernetes_deployment", []string{"k8s-deploy", "k8s", "generic"}},
		{"kubernetes_deployment_v1", []string{"k8s-deploy", "k8s", "generic"}},
		{"kubernetes_horizontal_pod_autoscaler_v2", []string{"k8s-hpa", "k8s", "generic"}},
		{"kubernetes_ingress_v1", []string{"k8s-ing", "k8s", "generic"}},
		{"kubernetes_unknown_thing", []string{"k8s", "generic"}},
		{"helm_release", []string{"generic"}},
	}
	for _, tt := range tests {
		t.Run(tt.resourceType, func(t *testing.T) {
			if got := Family(tt.resourceType, ""); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Family(%q) = %v, want %v", tt.resourceType, got, tt.want)
			}
		})
	}
}
