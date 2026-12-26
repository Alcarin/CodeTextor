//go:build windows

package embedding

import (
	"CodeTextor/backend/pkg/utils"
	"fmt"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processJob struct {
	handle windows.Handle
}

func configureSidecarCmd(cmd *exec.Cmd) {
	utils.SetHideWindow(cmd)
}

// attachToProcessJob binds a child process to an anonymous Win32 Job Object configured
// with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE. If CodeTextor exits or crashes unexpectedly,
// Windows automatically terminates the llama-server sidecar and frees all VRAM/RAM.
func attachToProcessJob(cmd *exec.Cmd) (*processJob, error) {
	if cmd == nil || cmd.Process == nil {
		return nil, fmt.Errorf("cannot attach job object: process not started")
	}

	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("CreateJobObject failed: %w", err)
	}

	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("SetInformationJobObject failed: %w", err)
	}

	procHandle, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE,
		false,
		uint32(cmd.Process.Pid),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("OpenProcess failed: %w", err)
	}
	defer windows.CloseHandle(procHandle)

	if err := windows.AssignProcessToJobObject(job, procHandle); err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("AssignProcessToJobObject failed: %w", err)
	}

	return &processJob{handle: job}, nil
}

func (j *processJob) Close() error {
	if j == nil || j.handle == 0 {
		return nil
	}
	h := j.handle
	j.handle = 0
	return windows.CloseHandle(h)
}
