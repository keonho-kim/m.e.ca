// Purpose: Sample MECA and its single active TypeScript compiler together.
// Pattern: Process-wide snapshot over native RSS readers.
// Usage: The TUI and server read ResidentBytes while tscompiler owns the child.
// Related: internal/tools/codemode/tscompiler/compile.go, internal/processmemory/resident_linux.go, internal/processmemory/resident_darwin.go.
package processmemory

import (
	"os"
	"sync/atomic"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

var compiler atomic.Pointer[os.Process]

// SetCompiler publishes the child between Start and Wait under the compiler slot.
func SetCompiler(child *os.Process) {
	compiler.Store(child)
}

// ResidentBytes reports current RSS, excluding unrelated subprocesses.
func ResidentBytes() (uint64, error) {
	child := compiler.Load()
	host, err := residentBytes(os.Getpid())
	if err != nil || child == nil {
		return host, err
	}
	extra, err := residentBytes(child.Pid)
	// The worker can exit or be replaced during the two native reads.
	if err != nil || compiler.Load() != child {
		return host, nil
	}
	if extra > ^uint64(0)-host {
		return 0, fault.Errorf(diag.ProcessmemoryResidentMemorySizeOverflows)
	}
	return host + extra, nil
}
