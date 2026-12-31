// language: Go, file: rlimit.go
//go:build unix

package main

import "syscall"

// raiseNofileLimit bumps RLIMIT_NOFILE soft limit up to hard limit.
func raiseNofileLimit() {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		return
	}
	if lim.Cur < lim.Max {
		lim.Cur = lim.Max
		_ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lim)
	}
}
