package diagram

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func keyPath(keys ...string) []terraform.PathStep {
	p := make([]terraform.PathStep, 0, len(keys))
	for _, k := range keys {
		p = append(p, terraform.PathStep{Key: k})
	}
	return p
}

func TestClassOf_PlanMarks(t *testing.T) {
	idx := func(i int) terraform.PathStep { return terraform.PathStep{Index: i, IsIndex: true} }
	tests := []struct {
		name          string
		before, after any
		path          []terraform.PathStep
		want          Class
	}{
		{"no trees", nil, nil, keyPath("a"), ClassPlain},
		{"true at path on before", map[string]interface{}{"a": true}, nil, keyPath("a"), ClassSensitive},
		{"true at path on after", nil, map[string]interface{}{"a": true}, keyPath("a"), ClassSensitive},
		{"true at ancestor", map[string]interface{}{"a": true}, nil, keyPath("a", "b"), ClassSensitive},
		{"true below", nil, map[string]interface{}{"a": map[string]interface{}{"b": true}}, keyPath("a"), ClassSensitive},
		{"false is no mark", map[string]interface{}{"a": false}, nil, keyPath("a"), ClassPlain},
		{"other key", map[string]interface{}{"b": true}, nil, keyPath("a"), ClassPlain},
		{"bare true root", true, nil, keyPath("a"), ClassSensitive},
		{"bare true after", nil, true, keyPath("a", "b"), ClassSensitive},
		{"list index mark", map[string]interface{}{"l": []interface{}{false, true}}, nil,
			[]terraform.PathStep{{Key: "l"}, idx(1)}, ClassSensitive},
		{"list index no mark", map[string]interface{}{"l": []interface{}{false, true}}, nil,
			[]terraform.PathStep{{Key: "l"}, idx(0)}, ClassPlain},
		{"index out of range", map[string]interface{}{"l": []interface{}{}}, nil,
			[]terraform.PathStep{{Key: "l"}, idx(3)}, ClassPlain},
		{"malformed tree", "text", 12.5, keyPath("a"), ClassPlain},
		{"empty maps", map[string]interface{}{}, map[string]interface{}{}, keyPath("a"), ClassPlain},
		{"marked beats masked", map[string]interface{}{"password": true}, nil, keyPath("password"), ClassSensitive},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classOf(tt.before, tt.after, tt.path); got != tt.want {
				t.Errorf("classOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassOf_MaskedNames(t *testing.T) {
	masked := []string{
		"password", "db_password", "Password", "passwd", "passphrase", "pwd", "secret", "client_secret", "token",
		"auth_token", "credentials", "authorization", "bearer", "connection_string", "connectionString", "api_key",
		"apiKey", "private_key", "access_key", "primary_access_key", "secrets", "APIKey",
	}
	for _, name := range masked {
		t.Run("masked/"+name, func(t *testing.T) {
			if got := classOf(nil, nil, keyPath(name)); got != ClassMasked {
				t.Errorf("classOf(%q) = %v, want masked", name, got)
			}
		})
	}
	plain := []string{"public_key", "key_name", "key_id", "key", "monkey", "tokenizer_name", "instance_type", "connection", "string"}
	for _, name := range plain {
		t.Run("plain/"+name, func(t *testing.T) {
			if got := classOf(nil, nil, keyPath(name)); got != ClassPlain {
				t.Errorf("classOf(%q) = %v, want plain", name, got)
			}
		})
	}
	t.Run("deeper path", func(t *testing.T) {
		path := []terraform.PathStep{{Key: "settings"}, {Index: 0, IsIndex: true}, {Key: "admin_password"}}
		if got := classOf(nil, nil, path); got != ClassMasked {
			t.Errorf("classOf() = %v, want masked", got)
		}
	})
	t.Run("map named secrets", func(t *testing.T) {
		if got := classOf(nil, nil, keyPath("secrets", "anything")); got != ClassMasked {
			t.Errorf("classOf() = %v, want masked", got)
		}
	})
}
