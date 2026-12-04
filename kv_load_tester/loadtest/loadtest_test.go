package main

import "testing"

func TestLoadGenerator_print_results(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cserverURL   string
		cnum_threads int
		cduration    int
		cworkload    WorkloadType
		cpopularKeys int
		cvalue_size  int
		// Named input parameters for target function.
		duration float64
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lg := NewLoadGenerator(tt.cserverURL, tt.cnum_threads, tt.cduration, tt.cworkload, tt.cpopularKeys, tt.cvalue_size)
			lg.print_results(tt.duration)
		})
	}
}
