package report

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// providerNotice maps each vendor directory to the provider name that NOTICE.md must carry.
var providerNotice = map[string]string{"aws": "Amazon Web Services", "azure": "Microsoft Azure", "gcp": "Google Cloud", "k8s": "Kubernetes"}

// Every embedded vendor icon belongs to a provider named in the notice, and no file carries the name
// of Cloudcraft (SC-008, FR-016).
func TestIcons_NoticeCoversEveryVendor(t *testing.T) {
	notice, err := os.ReadFile(filepath.Join("icons", "vendor", "NOTICE.md"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join("icons", "vendor"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name, ok := providerNotice[e.Name()]
		if !ok {
			t.Errorf("vendor directory %q has no provider in this test: add it, and its entry to NOTICE.md", e.Name())
			continue
		}
		if !strings.Contains(string(notice), name) {
			t.Errorf("NOTICE.md does not name %s for the icons of %s", name, e.Name())
		}
		files, _ := filepath.Glob(filepath.Join("icons", "vendor", e.Name(), "*.svg"))
		if len(files) == 0 {
			t.Errorf("vendor directory %q holds no icon", e.Name())
		}
	}
}

func TestIcons_NoCloudcraftArtwork(t *testing.T) {
	err := filepath.WalkDir("icons", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(d.Name()), "cloudcraft") {
			t.Errorf("%s: no Cloudcraft artwork may be embedded", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
