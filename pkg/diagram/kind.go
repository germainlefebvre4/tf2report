//nolint:goconst // the tables below are data: repeated family ids are clearer as literals
package diagram

import "strings"

// ResourceKind is the functional kind of a resource type, used by the
// architecture view to place a resource in a container or a group.
type ResourceKind string

// Resource kinds. ResNetwork and ResSubnet are drawn as containers; the others
// (except those never grouped) are functional groups. None of the values is
// named like a ContainerKind constant.
const (
	ResNetwork       ResourceKind = "network"
	ResSubnet        ResourceKind = "subnet"
	ResCompute       ResourceKind = "compute"
	ResData          ResourceKind = "data"
	ResStorage       ResourceKind = "storage"
	ResNetworking    ResourceKind = "networking"
	ResSecurity      ResourceKind = "security"
	ResMessaging     ResourceKind = "messaging"
	ResObservability ResourceKind = "observability"
	ResEdge          ResourceKind = "edge"
	ResOther         ResourceKind = "other"
)

// groupOrder is the fixed order of the functional groups in the image.
var groupOrder = []ResourceKind{
	ResCompute, ResData, ResStorage, ResNetworking, ResSecurity, ResMessaging, ResObservability, ResEdge, ResOther,
}

var groupLabels = map[ResourceKind]string{
	ResCompute:       "Compute",
	ResData:          "Data",
	ResStorage:       "Storage",
	ResNetworking:    "Networking",
	ResSecurity:      "Security and identity",
	ResMessaging:     "Messaging",
	ResObservability: "Observability",
	ResEdge:          "Edge and DNS",
	ResOther:         "Other",
}

// GroupOrder returns the functional groups in the fixed order of the image.
func GroupOrder() []ResourceKind {
	return append([]ResourceKind(nil), groupOrder...)
}

// Label returns the label of the functional group of the kind. A kind that is
// not a group (network, subnet) is labeled with its own name.
func (k ResourceKind) Label() string {
	if l, ok := groupLabels[k]; ok {
		return l
	}
	return string(k)
}

// networkTypes, subnetTypes and attachmentTypes are read-only tables of resource
// types: containers of the architecture view and the resources whose only job is
// to link another resource to a subnet or a network.
var (
	networkTypes = map[string]bool{
		"aws_vpc": true, "azurerm_virtual_network": true, "google_compute_network": true,
	}
	subnetTypes = map[string]bool{
		"aws_subnet": true, "azurerm_subnet": true, "google_compute_subnetwork": true,
	}
	attachmentTypes = map[string]bool{
		"aws_network_interface": true, "aws_db_subnet_group": true, "aws_elasticache_subnet_group": true,
		"aws_efs_mount_target": true, "azurerm_network_interface": true, "azurerm_private_endpoint": true,
		"google_vpc_access_connector": true,
	}
)

// familyKinds maps a service family id of the icon tables to its kind. A test
// asserts that every family id of the icon tables is listed here.
var familyKinds = map[string]ResourceKind{
	// AWS
	"aws-ec2": ResCompute, "aws-autoscaling": ResCompute, "aws-lambda": ResCompute, "aws-eks": ResCompute,
	"aws-ecs": ResCompute, "aws-ecr": ResCompute,
	"aws-rds": ResData, "aws-dynamodb": ResData, "aws-elasticache": ResData,
	"aws-s3": ResStorage, "aws-ebs": ResStorage, "aws-efs": ResStorage,
	"aws-route-table": ResNetworking, "aws-igw": ResNetworking, "aws-nat": ResNetworking, "aws-elb": ResNetworking,
	"aws-sg": ResSecurity, "aws-iam": ResSecurity, "aws-kms": ResSecurity,
	"aws-sqs": ResMessaging, "aws-sns": ResMessaging,
	"aws-cloudwatch": ResObservability,
	"aws-route53":    ResEdge, "aws-cloudfront": ResEdge, "aws-apigw": ResEdge,
	"aws-vpc": ResNetwork, "aws-subnet": ResSubnet,
	// Azure
	"azure-vm": ResCompute, "azure-vmss": ResCompute, "azure-aks": ResCompute, "azure-acr": ResCompute,
	"azure-functions": ResCompute, "azure-appservice": ResCompute,
	"azure-sql": ResData, "azure-postgres": ResData, "azure-cosmos": ResData, "azure-redis": ResData,
	"azure-storage": ResStorage,
	"azure-nic":     ResNetworking, "azure-pip": ResNetworking, "azure-lb": ResNetworking, "azure-appgw": ResNetworking,
	"azure-nsg": ResSecurity, "azure-keyvault": ResSecurity, "azure-identity": ResSecurity,
	"azure-servicebus": ResMessaging,
	"azure-monitor":    ResObservability,
	"azure-dns":        ResEdge,
	"azure-rg":         ResOther,
	"azure-vnet":       ResNetwork, "azure-subnet": ResSubnet,
	// GCP
	"gcp-gce": ResCompute, "gcp-gke": ResCompute, "gcp-run": ResCompute, "gcp-functions": ResCompute, "gcp-artifact": ResCompute,
	"gcp-sql": ResData, "gcp-bigquery": ResData, "gcp-memorystore": ResData,
	"gcp-gcs": ResStorage, "gcp-disk": ResStorage,
	"gcp-address": ResNetworking, "gcp-lb": ResNetworking, "gcp-router": ResNetworking, "gcp-nat": ResNetworking,
	"gcp-firewall": ResSecurity, "gcp-iam": ResSecurity, "gcp-kms": ResSecurity, "gcp-secret": ResSecurity,
	"gcp-pubsub":  ResMessaging,
	"gcp-logging": ResObservability,
	"gcp-dns":     ResEdge,
	"gcp-vpc":     ResNetwork, "gcp-subnet": ResSubnet,
	// Kubernetes
	"k8s-deploy": ResCompute, "k8s-ds": ResCompute, "k8s-sts": ResCompute, "k8s-job": ResCompute, "k8s-cronjob": ResCompute,
	"k8s-pod": ResCompute, "k8s-rs": ResCompute, "k8s-hpa": ResCompute, "k8s-vpa": ResCompute,
	"k8s-svc": ResNetworking, "k8s-ing": ResNetworking, "k8s-netpol": ResNetworking, "k8s-ep": ResNetworking,
	"k8s-pv": ResStorage, "k8s-pvc": ResStorage, "k8s-sc": ResStorage,
	"k8s-sa": ResSecurity, "k8s-role": ResSecurity, "k8s-rb": ResSecurity, "k8s-c-role": ResSecurity,
	"k8s-crb": ResSecurity, "k8s-psp": ResSecurity, "k8s-secret": ResSecurity,
	"k8s-cm": ResOther, "k8s-ns": ResOther, "k8s-crd": ResOther, "k8s-quota": ResOther, "k8s-limits": ResOther,
}

// kindKeywords is the heuristic for types that are not in the family tables. It is
// checked in this fixed priority order; a keyword is a run of whole `_`-separated
// tokens. It never yields ResNetwork or ResSubnet.
var kindKeywords = []struct {
	kind     ResourceKind
	keywords []string
}{
	{ResMessaging, []string{
		"queue", "topic", "sqs", "sns", "pubsub", "servicebus", "kinesis", "eventbridge", "event", "stream", "notification",
	}},
	{ResObservability, []string{
		"log", "logs", "logging", "monitor", "metric", "alarm", "cloudwatch", "dashboard", "trace", "insights",
	}},
	{ResEdge, []string{"dns", "route53", "cdn", "cloudfront", "zone", "record", "front_door"}},
	{ResSecurity, []string{
		"iam", "role", "policy", "kms", "key", "secret", "vault", "security", "firewall", "certificate", "identity", "waf",
	}},
	{ResData, []string{
		"db", "database", "sql", "redis", "dynamodb", "cosmos", "cache", "rds", "mongo", "opensearch", "elasticsearch",
	}},
	{ResStorage, []string{"bucket", "storage", "disk", "volume", "efs", "blob", "snapshot"}},
	{ResNetworking, []string{"vpc", "subnet", "network", "route", "gateway", "lb", "nat", "peering", "interface", "endpoint"}},
	{ResCompute, []string{
		"instance", "virtual_machine", "function", "cluster", "container", "app_service", "lambda", "node", "autoscaling",
	}},
}

// Kind returns the functional kind of a resource type. It never fails: the order
// is the container tables, the family tables, the keyword heuristic, then ResOther.
func Kind(resourceType string) ResourceKind {
	if networkTypes[resourceType] {
		return ResNetwork
	}
	if subnetTypes[resourceType] {
		return ResSubnet
	}
	if id, ok := serviceFamilies[resourceType]; ok {
		return familyKinds[id]
	}
	if id, ok := kubernetesFamilies[resourceType]; ok {
		return familyKinds[id]
	}
	name := resourceType
	if i := strings.Index(name, "_"); i >= 0 {
		name = name[i+1:]
	}
	padded := "_" + name + "_"
	for _, k := range kindKeywords {
		for _, kw := range k.keywords {
			if strings.Contains(padded, "_"+kw+"_") {
				return k.kind
			}
		}
	}
	return ResOther
}
