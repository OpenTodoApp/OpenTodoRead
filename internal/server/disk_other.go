//go:build !linux && !darwin

package server

func diskFree(string) (uint64, bool) { return 0, false }
