package execution

import (
	"os/exec"
	"syscall"
)

func configureTerminal(cmd *exec.Cmd) {
	const detachedProcess = 0x00000008 // Do not inherit the parent's console.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess}
}
