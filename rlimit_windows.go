//go:build windows

package main

// raiseNofileLimit is a no-op on Windows; RLIMIT_NOFILE is a Unix concept.
func raiseNofileLimit() error { return nil }
