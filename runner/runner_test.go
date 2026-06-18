package runner

import "testing"

func TestDefaultConcurrency(t *testing.T) {
	tests := []struct {
		name     string
		cpuCount int
		want     int
	}{
		{
			name:     "single CPU",
			cpuCount: 1,
			want:     1,
		},
		{
			name:     "two CPUs",
			cpuCount: 2,
			want:     1,
		},
		{
			name:     "eight CPUs",
			cpuCount: 8,
			want:     4,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := defaultConcurrency(test.cpuCount); got != test.want {
				t.Fatalf("defaultConcurrency(%d) = %d, want %d", test.cpuCount, got, test.want)
			}
		})
	}
}
