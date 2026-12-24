package utils

import (
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/programme-lv/tester/internal/isolate"
)

// The output has to be complete even when the reader gets no CPU time until
// after the program has exited, as happens on a busy machine.
func TestRunIsolateCmdKeepsWholeOutput(t *testing.T) {
	isolate.SetDirectMode(true)
	defer isolate.SetDirectMode(false)

	box, err := isolate.NewBox()
	if err != nil {
		t.Fatal(err)
	}
	defer box.Close()

	stop := make(chan struct{})
	var busy sync.WaitGroup
	for range 8 * runtime.GOMAXPROCS(0) {
		busy.Add(1)
		go func() {
			defer busy.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
			}
		}()
	}
	defer busy.Wait()
	defer close(stop)

	const want = 60000
	for i := range 10 {
		cmd, err := box.Command("head -c 60000 /dev/zero", nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := RunIsolateCmd(cmd, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(data.Stdout) != want {
			t.Fatalf("run %d: got %d of %d output bytes", i+1, len(data.Stdout), want)
		}
	}
}

func TestRunIsolateCmdStopsSilentProgram(t *testing.T) {
	isolate.SetDirectMode(true)
	defer isolate.SetDirectMode(false)

	box, err := isolate.NewBox()
	if err != nil {
		t.Fatal(err)
	}
	defer box.Close()

	cmd, err := box.Command("sleep 5", &isolate.Constraints{CpuTimeLimInSec: 1, WallTimeLimInSec: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	data, err := RunIsolateCmd(cmd, []byte(strings.Repeat("x", 1<<20)))
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("wall time limit not enforced, took %v", elapsed)
	}
	if data.IsolateStatus == nil || *data.IsolateStatus != "TO" {
		t.Fatalf("expected status TO, got %v", data.IsolateStatus)
	}
}
