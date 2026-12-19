package config_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/support-loop/omnidesk-mcp/internal/config"
)

func TestNewLoadsOmnideskKeys(t *testing.T) {
	t.Setenv("OMNIDESK__DOMAIN", "https://example-test.omnidesk.ru")
	t.Setenv("OMNIDESK__STAFF_EMAIL", "staff-test@example.com")
	t.Setenv("OMNIDESK__API_KEY", "api-key-test")

	cfg, err := config.New()
	if err != nil {
		t.Fatalf("config load failed: %v", err)
	}
	if cfg.OmniDesk.Domain != "https://example-test.omnidesk.ru" {
		t.Error("OMNIDESK__DOMAIN was not loaded")
	}
	if cfg.OmniDesk.StaffEmail != "staff-test@example.com" {
		t.Error("OMNIDESK__STAFF_EMAIL was not loaded")
	}
	if cfg.OmniDesk.APIKey != "api-key-test" {
		t.Error("OMNIDESK__API_KEY was not loaded")
	}
}

// Config loading tolerates empty OmniDesk values so env/YAML parsing never
// fails; the serve graph still requires them at startup (see README).
func TestNewWithoutOmnideskKeys(t *testing.T) {
	t.Setenv("OMNIDESK__DOMAIN", "")
	t.Setenv("OMNIDESK__STAFF_EMAIL", "")
	t.Setenv("OMNIDESK__API_KEY", "")

	cfg, err := config.New()
	if err != nil {
		t.Fatalf("missing OmniDesk keys must not fail config load: %v", err)
	}
	if cfg.OmniDesk.Domain != "" || cfg.OmniDesk.StaffEmail != "" || cfg.OmniDesk.APIKey != "" {
		t.Error("missing OmniDesk keys must stay empty")
	}
}

func TestTestOnlyOmnideskKeysAreIgnored(t *testing.T) {
	t.Setenv("OMNIDESK__DOMAIN", "")
	t.Setenv("OMNIDESK__STAFF_EMAIL", "")
	t.Setenv("OMNIDESK__API_KEY", "")
	t.Setenv("OMNIDESK__TEST_CASE_ID", "12345")
	t.Setenv("OMNIDESK__WRITABLE_SECTION_IDS", "81234")
	t.Setenv("OMNIDESK__STAFF_ID", "777")

	cfg, err := config.New()
	if err != nil {
		t.Fatalf("config load failed: %v", err)
	}
	if cfg.OmniDesk.Domain != "" || cfg.OmniDesk.StaffEmail != "" || cfg.OmniDesk.APIKey != "" {
		t.Error("test-only env keys must not reach the module config")
	}
}

func TestOmnideskConfigTagsAreConventional(t *testing.T) {
	t.Parallel()

	cfgType := reflect.TypeFor[config.Config]()
	field, ok := cfgType.FieldByName("OmniDesk")
	if !ok {
		t.Fatal("OmniDesk must be a nested module-owned config")
	}
	if got := field.Tag.Get("koanf"); got != "omnidesk" {
		t.Fatalf("OmniDesk koanf tag = %q, want omnidesk", got)
	}

	forbidden := []string{"test_case", "writable_section", "staff_id", "category", "squash"}
	for _, typ := range []reflect.Type{cfgType, field.Type} {
		for f := range typ.Fields() {
			key := strings.ToLower(f.Tag.Get("koanf"))
			for _, bad := range forbidden {
				if strings.Contains(key, bad) {
					t.Errorf("%s.%s exposes forbidden key %q", typ.Name(), f.Name, key)
				}
			}
		}
	}

	want := map[string]bool{"domain": false, "staff_email": false, "api_key": false}
	for f := range field.Type.Fields() {
		if _, present := want[f.Tag.Get("koanf")]; present {
			want[f.Tag.Get("koanf")] = true
		}
	}
	for key, found := range want {
		if !found {
			t.Errorf("nested omnidesk config is missing key %q", key)
		}
	}
}
