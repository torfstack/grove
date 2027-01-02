package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// Darwin's flock excludes other writers but cannot report the holder's PID.
// Keep the process lock on a separate inode because closing any descriptor
// for that inode in this process releases its POSIX locks.
func desktopOwner(profile string, command int) (*os.File, int32, error) {
	flags := syscall.O_NOFOLLOW | syscall.O_NONBLOCK | syscall.O_CLOEXEC | syscall.O_RDWR
	if command == syscall.F_SETLK {
		flags |= syscall.O_CREAT
	}
	file, err := os.OpenFile(filepath.Join(profile, "desktop-owner.lock"), flags, 0600)
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		_ = file.Close()
		return nil, 0, errors.New("invalid desktop owner file")
	}
	lock := syscall.Flock_t{Type: syscall.F_WRLCK}
	if err := syscall.FcntlFlock(file.Fd(), command, &lock); err != nil {
		_ = file.Close()
		return nil, 0, err
	}
	if command == syscall.F_GETLK && lock.Type != syscall.F_WRLCK {
		_ = file.Close()
		return nil, 0, errors.New("no desktop owner")
	}
	return file, lock.Pid, nil
}

func claimDesktopOwner(profile string) (func() error, error) {
	file, _, err := desktopOwner(profile, syscall.F_SETLK)
	if err != nil {
		return nil, err
	}
	return file.Close, nil
}

func DesktopOwnedBy(profile string, pid int32) bool {
	file, owner, err := desktopOwner(profile, syscall.F_GETLK)
	if err != nil {
		return false
	}
	return file.Close() == nil && pid > 0 && owner == pid
}
