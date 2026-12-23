//go:build !windows

package main

import (
	"fmt"
	"syscall"
)

// raiseNofileLimit bumps RLIMIT_NOFILE up to the hard cap.
// Unprivileged processes can only raise Cur up to Max, so we try
// the hard max first and fall back to soft-max on EPERM.
func raiseNofileLimit() error {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		return fmt.Errorf("getrlimit RLIMIT_NOFILE: %w", err)
	}

	if lim.Cur == lim.Max && lim.Cur >= 65535 {
		return nil
	}

	target := uint64(1048576)
	if lim.Max > 0 && uint64(lim.Max) < target {
		target = uint64(lim.Max)
	}
	next := syscall.Rlimit{Cur: target, Max: target}
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &next); err == nil {
		return nil
	}

	next = syscall.Rlimit{Cur: lim.Max, Max: lim.Max}
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &next); err != nil {
		return fmt.Errorf("setrlimit RLIMIT_NOFILE: %w", err)
	}
	return nil
}
