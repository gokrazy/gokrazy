package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/unix"
)

// mustDropPrivileges executes the program in a child process, dropping root
// privileges, but retaining the CAP_SYS_TIME capability to change the system
// clock.
func mustDropPrivileges(rtc, timefile *os.File) {
	// Get current capabilities
	hdr := unix.CapUserHeader{
		Version: unix.LINUX_CAPABILITY_VERSION_3,
	}
	var data [2]unix.CapUserData
	if err := unix.Capget(&hdr, &data[0]); err != nil {
		log.Fatalf("SYS_CAPGET: %v", err)
	}

	// Add CAP_SYS_TIME to the permitted and inheritable capability mask,
	// otherwise we will not be able to add it to the ambient capability mask.
	data[0].Permitted |= 1 << uint(unix.CAP_SYS_TIME)
	data[0].Inheritable |= 1 << uint(unix.CAP_SYS_TIME)
	if err := unix.Capset(&hdr, &data[0]); err != nil {
		log.Fatalf("SYS_CAPSET: %v", err)
	}

	cmd := exec.Command(os.Args[0], os.Args[1:]...)
	cmd.Env = append(os.Environ(), "NTP_PRIVILEGES_DROPPED=1")
	if rtc != nil {
		cmd.Env = append(cmd.Env, "NTP_RTC=1")
		cmd.ExtraFiles = append(cmd.ExtraFiles, rtc)
	}
	if timefile != nil {
		cmd.Env = append(cmd.Env, "NTP_TIMEFILE=1")
		cmd.ExtraFiles = append(cmd.ExtraFiles, timefile)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{
			Uid: 65534,
			Gid: 65534,
		},
		AmbientCaps: []uintptr{unix.CAP_SYS_TIME},
	}
	log.Fatal(cmd.Run())
}
