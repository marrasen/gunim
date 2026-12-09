package desk

import (
	"os/exec"
	"syscall"
)

// endWithParent has cmd end when the tool does, however the tool ends.
func endWithParent(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}
