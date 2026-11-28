package app

import (
	"os"
	"syscall"
)

func trustedPanelUpdateFiles() bool {
	for _, path := range []string{"/usr/local", "/usr/local/m-ui", "/usr/local/m-ui/m-ui.sh"} {
		info, err := os.Lstat(path)
		if err != nil || info.Mode().Perm()&0022 != 0 {
			return false
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != 0 {
			return false
		}
		if path == "/usr/local/m-ui/m-ui.sh" {
			if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
				return false
			}
		} else if !info.IsDir() {
			return false
		}
	}
	return true
}
