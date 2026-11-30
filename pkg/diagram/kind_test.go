package diagram

import (
	"reflect"
	"testing"
)

func TestKind(t *testing.T) {
	tests := []struct {
		resourceType string
		want         ResourceKind
	}{
		{"aws_vpc", ResNetwork}, {"azurerm_virtual_network", ResNetwork}, {"google_compute_network", ResNetwork},
		{"aws_subnet", ResSubnet}, {"azurerm_subnet", ResSubnet}, {"google_compute_subnetwork", ResSubnet},
		{"aws_instance", ResCompute}, {"aws_db_instance", ResData}, {"aws_s3_bucket", ResStorage},
		{"aws_lb", ResNetworking}, {"aws_iam_role", ResSecurity}, {"aws_sqs_queue", ResMessaging},
		{"aws_cloudwatch_log_group", ResObservability}, {"aws_route53_zone", ResEdge},
		{"azurerm_linux_virtual_machine", ResCompute}, {"azurerm_key_vault", ResSecurity},
		{"azurerm_resource_group", ResOther}, {"google_pubsub_topic", ResMessaging},
		{"google_compute_instance", ResCompute}, {"kubernetes_deployment", ResCompute},
		{"kubernetes_service", ResNetworking}, {"kubernetes_namespace", ResOther},
		// keyword heuristic, whole tokens only
		{"aws_kinesis_stream", ResMessaging}, {"aws_cloudwatch_metric_alarm", ResObservability},
		{"aws_waf_rule", ResSecurity}, {"aws_vpc_endpoint", ResNetworking}, {"aws_vpc_peering_connection", ResNetworking},
		{"aws_elasticache_replication_group", ResOther}, // no whole-token keyword
		{"random_pet", ResOther}, {"", ResOther}, {"aws_unknown_thing", ResOther},
	}
	for _, tt := range tests {
		t.Run(tt.resourceType, func(t *testing.T) {
			if got := Kind(tt.resourceType); got != tt.want {
				t.Errorf("Kind(%q) = %q, want %q", tt.resourceType, got, tt.want)
			}
		})
	}
}

// A new icon family must come with a kind.
func TestEveryFamilyHasAKind(t *testing.T) {
	check := func(table map[string]string) {
		t.Helper()
		for resourceType, id := range table {
			if familyKinds[id] == "" {
				t.Errorf("family %q (used by %s) has no kind", id, resourceType)
			}
			if Kind(resourceType) == "" {
				t.Errorf("Kind(%q) is empty", resourceType)
			}
		}
	}
	check(serviceFamilies)
	check(kubernetesFamilies)
}

func TestGroupOrderAndLabels(t *testing.T) {
	wantLabels := []string{
		"Compute", "Data", "Storage", "Networking", "Security and identity", "Messaging", "Observability", "Edge and DNS", "Other",
	}
	var got []string
	for _, k := range GroupOrder() {
		got = append(got, k.Label())
	}
	if !reflect.DeepEqual(got, wantLabels) {
		t.Errorf("group labels = %v, want %v", got, wantLabels)
	}
	if ResNetwork.Label() != "network" {
		t.Errorf("a kind that is not a group is labeled with its name, got %q", ResNetwork.Label())
	}
	// The returned order is a copy.
	order := GroupOrder()
	order[0] = ResOther
	if GroupOrder()[0] != ResCompute {
		t.Error("GroupOrder must return a copy")
	}
}
