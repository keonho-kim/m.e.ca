// Purpose: Verify process pressure and resident memory observations.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/processmemory.
// Related: internal/processmemory/pressure_linux.go, internal/processmemory/pressure_darwin.go, internal/processmemory/statm.go.
package processmemory

import (
	"os"
	"runtime"
	"testing"
)

func TestPressureObservation(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native pressure unavailable")
	}
	pressure, err := Pressure()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("MECA_TEST_MEMORY_PRESSURE") == "1" && !pressure {
		t.Fatal("constrained memory not detected")
	}
	t.Log("memory pressure:", pressure)
}

func TestResidentPages(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		pageSize   uint64
		want       uint64
		invalid    bool
	}{
		{"4KiB pages", "1000 42 7 2 0 3 0\n", 4096, 42 * 4096, false},
		{"16KiB pages", "1000\t42 7 2 0 3 0\n", 16384, 42 * 16384, false},
		{"missing", "1000", 4096, 0, true},
		{"not a count", "1000 invalid", 4096, 0, true},
		{"negative", "1000 -1", 4096, 0, true},
		{"overflow", "1000 18446744073709551615", 4096, 0, true},
		{"invalid page size", "1000 42", 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := residentPages([]byte(tc.text), tc.pageSize)
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatalf("bytes=%d error=%v; want bytes=%d invalid=%t", got, err, tc.want, tc.invalid)
			}
		})
	}
}
