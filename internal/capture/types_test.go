package capture

import (
	"errors"
	"testing"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	if opts.FPS != DefaultFPS || opts.TargetWidth != DefaultTargetWidth || opts.Quality != DefaultQuality {
		t.Fatalf("DefaultOptions = %+v", opts)
	}
	if err := opts.Validate(); err != nil {
		t.Fatalf("defaults must validate: %v", err)
	}
}

func TestOptionsNormalized(t *testing.T) {
	cases := []struct {
		name string
		in   Options
		want Options
	}{
		{"all zero", Options{}, Options{FPS: DefaultFPS, TargetWidth: DefaultTargetWidth, Quality: DefaultQuality}},
		{"fps only", Options{FPS: 15, Quality: 90}, Options{FPS: 15, TargetWidth: DefaultTargetWidth, Quality: 90}},
		{"keeps ids", Options{WindowID: 42, DisplayID: 3, FPS: 20}, Options{WindowID: 42, DisplayID: 3, FPS: 20, TargetWidth: DefaultTargetWidth, Quality: DefaultQuality}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.in.Normalized(); got != tc.want {
				t.Fatalf("Normalized() = %+v want %+v", got, tc.want)
			}
		})
	}
}

func TestOptionsValidate(t *testing.T) {
	cases := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{"defaults", DefaultOptions(), false},
		{"min fps", Options{FPS: MinFPS, TargetWidth: MinTargetWidth, Quality: MinQuality}, false},
		{"max values", Options{FPS: MaxFPS, TargetWidth: MaxTargetWidth, Quality: MaxQuality}, false},
		{"fps low", Options{FPS: MinFPS - 1, TargetWidth: 640, Quality: 60}, true},
		{"fps high", Options{FPS: MaxFPS + 1, TargetWidth: 640, Quality: 60}, true},
		{"width low", Options{FPS: 30, TargetWidth: MinTargetWidth - 1, Quality: 60}, true},
		{"width high", Options{FPS: 30, TargetWidth: MaxTargetWidth + 1, Quality: 60}, true},
		{"quality low", Options{FPS: 30, TargetWidth: 640, Quality: MinQuality - 1}, true},
		{"quality high", Options{FPS: 30, TargetWidth: 640, Quality: MaxQuality + 1}, true},
		{"both sources", Options{FPS: 30, TargetWidth: 640, Quality: 60, WindowID: 1, DisplayID: 2}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.opts.Validate()
			if tc.wantErr && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("Validate() = %v, want ErrInvalidOptions", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestSentinelErrorsDistinct(t *testing.T) {
	sentinels := []error{ErrUnsupported, ErrNotInitialized, ErrInvalidOptions, ErrClosed, ErrNoFrame}
	seen := map[string]bool{}
	for _, e := range sentinels {
		if e == nil {
			t.Fatal("nil sentinel")
		}
		if seen[e.Error()] {
			t.Fatalf("duplicate sentinel message %q", e.Error())
		}
		seen[e.Error()] = true
	}
}
