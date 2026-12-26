//go:build linux

package embedding

import (
	"os/exec"
	"syscall"
)

type processJob struct{}

func configureSidecarCmd(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
}

func attachToProcessJob(_ *exec.Cmd) (*processJob, error) {
	return &processJob{}, nil
}

func (j *processJob) Close() error {
	return nil
}
