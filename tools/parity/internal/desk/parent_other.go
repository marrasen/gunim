//go:build !linux

package desk

import "os/exec"

// endWithParent leaves cmd as it is: only Linux ends a child with its parent.
func endWithParent(*exec.Cmd) {}
