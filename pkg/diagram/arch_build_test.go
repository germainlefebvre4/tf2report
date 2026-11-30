package diagram

import (
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

var archFixtures = []string{"arch-aws", "arch-azure", "arch-gcp", "arch-modules"}

// expectedHomes is the expected container of every resource of the four fixtures (SC-008).
var expectedHomes = map[string]map[string]string{
	"arch-aws": {
		"aws_cloudwatch_log_group.app": "group:Observability",
		"aws_db_instance.main":         "aws_vpc.main",
		"aws_db_subnet_group.db":       "aws_vpc.main",
		"aws_iam_role.app":             "group:Security and identity",
		"aws_instance.old":             "group:Compute",
		"aws_instance.web":             "aws_vpc.main > aws_subnet.private",
		"aws_lb.front":                 "aws_vpc.main",
		"aws_route53_zone.main":        "group:Edge and DNS",
		"aws_s3_bucket.assets":         "group:Storage",
		"aws_security_group.web":       "aws_vpc.main",
		"aws_sqs_queue.jobs":           "group:Messaging",
		"aws_subnet.private":           "aws_vpc.main > aws_subnet.private",
		"aws_subnet.public":            "aws_vpc.main > aws_subnet.public",
		"aws_unknown_thing.x":          "group:Other",
		"aws_vpc.main":                 "aws_vpc.main",
	},
	"arch-azure": {
		"azurerm_key_vault.kv":               "group:Security and identity",
		"azurerm_linux_virtual_machine.vm":   "azurerm_virtual_network.vnet > azurerm_subnet.app",
		"azurerm_network_interface.nic":      "azurerm_virtual_network.vnet > azurerm_subnet.app",
		"azurerm_network_security_group.nsg": "group:Security and identity",
		"azurerm_resource_group.rg":          "group:Other",
		"azurerm_storage_account.sa":         "group:Storage",
		"azurerm_subnet.app":                 "azurerm_virtual_network.vnet > azurerm_subnet.app",
		"azurerm_virtual_network.vnet":       "azurerm_virtual_network.vnet",
	},
	"arch-gcp": {
		"google_compute_instance.vm":    "google_compute_network.vpc > google_compute_subnetwork.sub",
		"google_compute_network.vpc":    "google_compute_network.vpc",
		"google_compute_subnetwork.sub": "google_compute_network.vpc > google_compute_subnetwork.sub",
		"google_pubsub_topic.t":         "group:Messaging",
		"google_service_account.sa":     "group:Security and identity",
		"google_storage_bucket.b":       "group:Storage",
	},
	"arch-modules": {
		// The module path never decides the container: module.app sits in the network of module.network.
		"module.app.aws_instance.loner":        "group:Compute",
		"module.app.aws_instance.srv":          "module.network.aws_vpc.main",
		"module.app.aws_s3_bucket.cyc":         "group:Storage",
		"module.network.aws_subnet.a":          "module.network.aws_vpc.main > module.network.aws_subnet.a",
		"module.network.aws_subnet.b":          "module.network.aws_vpc.main > module.network.aws_subnet.b",
		"module.network.aws_subnet.counted[0]": "module.network.aws_vpc.main > module.network.aws_subnet.counted[0]",
		"module.network.aws_subnet.counted[1]": "module.network.aws_vpc.main > module.network.aws_subnet.counted[1]",
		"module.network.aws_subnet.counted[2]": "module.network.aws_vpc.main > module.network.aws_subnet.counted[2]",
		"module.network.aws_vpc.main":          "module.network.aws_vpc.main",
	},
}

func TestBuildArchitecturePlacementOfFixtures(t *testing.T) {
	for _, name := range archFixtures {
		t.Run(name, func(t *testing.T) {
			got := homes(archScene(t, "diagram/"+name+".json", Options{}))
			if !reflect.DeepEqual(got, expectedHomes[name]) {
				t.Errorf("placement differs:\n got %v\nwant %v", got, expectedHomes[name])
			}
		})
	}
}

// checkContainer asserts the per-container invariants and records what it sees.
func checkContainer(t *testing.T, c *Container, seen map[*Node]int, ids map[string]bool, order *[]string) {
	t.Helper()

	if ids[c.ID] {
		t.Errorf("duplicate container id %s", c.ID)
	}
	ids[c.ID] = true
	*order = append(*order, c.ID)
	if c.Kind == KindGroup && (len(c.Children) != 0 || len(c.Nodes) == 0) {
		t.Errorf("group %s must hold nodes only, and at least one", c.Label)
	}
	if c.Backing != nil {
		seen[c.Backing]++
		if c.Backing.Backs != c || c.Placeholder {
			t.Errorf("container %s: bad backing links", c.ID)
		}
	}
	for _, n := range c.Nodes {
		seen[n]++
		if n.Backs != nil {
			t.Errorf("%s is a member and a header", n.Address)
		}
	}
	for _, ch := range c.Children {
		checkContainer(t, ch, seen, ids, order)
	}
}

func TestBuildArchitectureInvariants(t *testing.T) {
	for _, name := range archFixtures {
		t.Run(name, func(t *testing.T) {
			s := archScene(t, "diagram/"+name+".json", Options{})
			if s.View != ViewArchitecture {
				t.Errorf("Scene.View = %v", s.View)
			}
			seen := map[*Node]int{}
			ids := map[string]bool{}
			var order []string
			for _, c := range s.Containers {
				checkContainer(t, c, seen, ids, &order)
			}
			for _, n := range s.Nodes {
				if seen[n] != 1 {
					t.Errorf("%s appears %d times", n.Address, seen[n])
				}
			}
			// Depth-first ids: c1, c2, ... in walk order.
			for i, id := range order {
				if want := "c" + strconv.Itoa(i+1); id != want {
					t.Errorf("container id %d = %s, want %s", i, id, want)
				}
			}
		})
	}
}

func TestBuildArchitectureTopLevelOrder(t *testing.T) {
	s := archScene(t, "diagram/arch-aws.json", Options{})
	var got []string
	for _, c := range s.Containers {
		got = append(got, string(c.Kind)+":"+c.Label)
	}
	want := []string{
		"network:main", "group:Compute", "group:Storage", "group:Security and identity", "group:Messaging",
		"group:Observability", "group:Edge and DNS", "group:Other",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("top level = %v, want %v", got, want)
	}
}

func TestBuildArchitectureUndrawnNetworkContainersStayWithoutFilter(t *testing.T) {
	plan := planFrom(item{address: "aws_vpc.main"}, item{address: "aws_subnet.a", refs: []string{"aws_vpc.main.id"}})
	scene, err := Build(plan, Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Containers) != 1 || len(scene.Containers[0].Children) != 1 || scene.Empty {
		t.Errorf("an empty network and subnet must be drawn: %+v", scene.Containers)
	}
}

// pkg/diagram must not depend on pkg/report (FR-013).
func TestDiagramDoesNotImportReport(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Skipf("go list unavailable: %v", err)
	}
	if strings.Contains(string(out), "tf2report/pkg/report") {
		t.Error("pkg/diagram imports pkg/report")
	}
}
