package utils

import (
	"bytes"
	"fmt"
	"io"

	"github.com/programme-lv/tester/api"
	"github.com/programme-lv/tester/internal/isolate"
	"golang.org/x/sync/errgroup"
)

func RunIsolateCmd(p *isolate.Cmd, input []byte) (*api.RuntimeData, error) {
	var eg errgroup.Group

	err := p.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start isolate command: %w", err)
	}

	// write everything to stdin
	if input != nil {
		eg.Go(func() error {
			// A program may exit without reading all of its input.
			_, _ = io.Copy(p.Stdin(), bytes.NewReader(input))
			_ = p.Stdin().Close()
			return nil
		})
	}

	// read everything from stdout
	var stdout []byte
	eg.Go(func() (err error) {
		stdout, err = ReadStdout(p.Stdout(), MaxStdoutBytes)
		return err
	})

	// read everything from stderr
	var stderr []byte
	eg.Go(func() (err error) {
		stderr, err = ReadStderr(p.Stderr(), MaxStderrBytes)
		return err
	})

	// Wait closes the output pipes as soon as the process exits, so everything
	// has to be read before it. Otherwise a busy machine loses the end of the
	// output and a correct solution gets a wrong answer.
	readErr := eg.Wait()
	metrics, err := p.Wait()
	if err != nil {
		return nil, fmt.Errorf("wait for isolate command: %w", err)
	}
	if readErr != nil {
		return nil, fmt.Errorf("read output of isolate command: %w", readErr)
	}

	return &api.RuntimeData{
		Stdin:         string(input),
		Stdout:        string(stdout),
		Stderr:        string(stderr),
		ExitCode:      metrics.ExitCode,
		CpuMillis:     metrics.CpuMillis,
		WallMillis:    metrics.WallMillis,
		RamKiBytes:    metrics.CgMemKb,
		IsolateStatus: metrics.Status,
		CtxSwV:        metrics.CswVoluntary,
		CtxSwF:        metrics.CswForced,
		ExitSignal:    metrics.ExitSig,
		IsolateMsg:    metrics.Message,
		CgOomKilled:   metrics.CgOomKilled,
	}, nil
}
