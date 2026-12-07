package main

import "testing"

func TestExportDefaultName(t *testing.T) {
	cases := []struct {
		name         string
		templateName string
		format       string
		ext          string
		start        int
		end          int
		total        int
		forceRange   bool
		want         string
	}{
		{"all svg zip", "shipping-label-4x6", "svg", "zip", 1, 20, 20, false, "shipping-label-4x6-all-svg.zip"},
		{"range svg zip", "shipping-label-4x6", "svg", "zip", 1, 10, 20, true, "shipping-label-4x6-1-10-svg.zip"},
		{"range png zip", "shipping-label-4x6", "png", "zip", 5, 8, 20, true, "shipping-label-4x6-5-8-png.zip"},
		{"range jpeg zip", "shipping-label-4x6", "jpeg", "zip", 2, 4, 20, true, "shipping-label-4x6-2-4-jpeg.zip"},
		{"range jpg zip", "shipping-label-4x6", "jpg", "zip", 2, 4, 20, true, "shipping-label-4x6-2-4-jpeg.zip"},
		{"all pdf", "shipping-label-4x6", "pdf", "pdf", 1, 20, 20, false, "shipping-label-4x6-all.pdf"},
		{"range pdf", "shipping-label-4x6", "pdf", "pdf", 1, 10, 20, true, "shipping-label-4x6-1-10.pdf"},
		{"range covers all", "shipping-label-4x6", "svg", "zip", 1, 10, 10, true, "shipping-label-4x6-1-10-svg.zip"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := exportDefaultName(tc.templateName, tc.format, tc.ext, tc.start, tc.end, tc.total, tc.forceRange); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
