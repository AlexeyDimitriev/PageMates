package domain

import "testing"

func TestThreadCanRead(t *testing.T) {
	for _, tc := range []struct {
		name            string
		total, required int
		progress        float64
		allowed         bool
	}{
		{"no spoilers", 100, 0, 0, true},
		{"below margin", 500, 300, 64.999999, false},
		{"at margin", 500, 300, 65, true},
		{"fraction below", 3, 1, 38.333333, false},
		{"fraction above", 3, 1, 38.333334, true},
		{"unfinished book", 100, 100, 99.999, false},
		{"finished book", 100, 100, 100, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			thread := Thread{TotalPages: tc.total, RequiredPages: tc.required}
			if got := thread.CanRead(tc.progress); got != tc.allowed {
				t.Fatalf("got %v, want %v", got, tc.allowed)
			}
		})
	}
}
