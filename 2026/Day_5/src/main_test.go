package main

import "testing"

func TestFancyMicrowave_divide(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		button int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var fm FancyMicrowave
			fm.divide(tt.button)
		})
	}
}
