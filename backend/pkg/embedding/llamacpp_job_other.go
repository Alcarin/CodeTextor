//go:build !windows && !linux

package embedding

import "os/exec"

type processJob struct{}

func configureSidecarCmd(_ *exec.Cmd) {}

func attachToProcessJob(_ *exec.Cmd) (*processJob, error) {
	return &processJob{}, nil
}

func (j *processJob) Close() error {
	return nil
}
