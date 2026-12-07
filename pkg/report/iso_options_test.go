package report

import "testing"

func TestParseStyle(t *testing.T) {
	tests := []struct {
		in      string
		want    Style
		wantErr string
	}{
		{"", StyleFlat, ""},
		{"flat", StyleFlat, ""},
		{"isometric", StyleIsometric, ""},
		{"Isometric", StyleIsometric, ""},
		{"ISOMETRIC", StyleIsometric, ""},
		{" flat ", StyleFlat, ""},
		{"cubist", StyleFlat, "invalid style: cubist (supported: flat, isometric)"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseStyle(tc.in)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("ParseStyle(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
			}
		})
	}
}

func TestParseBackground(t *testing.T) {
	tests := []struct {
		in      string
		want    Background
		wantErr string
	}{
		{"", BackgroundLight, ""},
		{"light", BackgroundLight, ""},
		{"dark", BackgroundDark, ""},
		{"transparent", BackgroundTransparent, ""},
		{"Dark", BackgroundDark, ""},
		{"TRANSPARENT", BackgroundTransparent, ""},
		{"pink", BackgroundLight, "invalid --background: pink (accepted: transparent, light, dark)"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseBackground(tc.in)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("ParseBackground(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
			}
		})
	}
}

func TestNewIsoOptions(t *testing.T) {
	ok := func(arrow, w, h int, bg string) IsoOptions {
		o, err := NewIsoOptions(true, true, arrow, w, h, bg)
		if err != nil {
			t.Fatalf("NewIsoOptions(%d, %d, %d, %q): %v", arrow, w, h, bg, err)
		}
		return o
	}

	t.Run("defaults are accepted", func(t *testing.T) {
		got := ok(2, 0, 0, "light")
		if got != DefaultIsoOptions() {
			t.Errorf("got %+v, want %+v", got, DefaultIsoOptions())
		}
	})
	t.Run("bounds are accepted", func(t *testing.T) {
		for _, arrow := range []int{1, 6} {
			ok(arrow, 0, 0, "")
		}
		for _, side := range []int{0, 320, 20000} {
			o := ok(2, side, side, "dark")
			if o.Width != side || o.Height != side || o.Background != BackgroundDark {
				t.Errorf("side %d: got %+v", side, o)
			}
		}
	})
	t.Run("booleans are kept", func(t *testing.T) {
		o, err := NewIsoOptions(false, false, 3, 0, 0, "transparent")
		if err != nil || o.Grid || o.Labels || o.ArrowWidth != 3 || o.Background != BackgroundTransparent {
			t.Errorf("got %+v, %v", o, err)
		}
	})

	errs := []struct {
		name          string
		arrow, w, h   int
		background    string
		wantSubstring string
	}{
		{"arrow width 0", 0, 0, 0, "light", "invalid --arrow-width: 0 (accepted: 1 to 6)"},
		{"arrow width 7", 7, 0, 0, "light", "invalid --arrow-width: 7 (accepted: 1 to 6)"},
		{"arrow width 9", 9, 0, 0, "light", "invalid --arrow-width: 9 (accepted: 1 to 6)"},
		{"arrow width negative", -1, 0, 0, "light", "invalid --arrow-width: -1 (accepted: 1 to 6)"},
		{"width 319", 2, 319, 0, "light", "invalid --width: 319 (accepted: 0, or 320 to 20000)"},
		{"width 20001", 2, 20001, 0, "light", "invalid --width: 20001 (accepted: 0, or 320 to 20000)"},
		{"width negative", 2, -5, 0, "light", "invalid --width: -5 (accepted: 0, or 320 to 20000)"},
		{"width 100", 2, 100, 0, "light", "invalid --width: 100 (accepted: 0, or 320 to 20000)"},
		{"height 319", 2, 0, 319, "light", "invalid --height: 319 (accepted: 0, or 320 to 20000)"},
		{"height 20001", 2, 0, 20001, "light", "invalid --height: 20001 (accepted: 0, or 320 to 20000)"},
		{"unknown background", 2, 0, 0, "pink", "invalid --background: pink (accepted: transparent, light, dark)"},
	}
	for _, tc := range errs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewIsoOptions(true, true, tc.arrow, tc.w, tc.h, tc.background)
			if err == nil || err.Error() != tc.wantSubstring {
				t.Errorf("error = %v, want %q", err, tc.wantSubstring)
			}
		})
	}
}
