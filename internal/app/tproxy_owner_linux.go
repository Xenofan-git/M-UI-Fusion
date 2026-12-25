//go:build linux

package app

import (
	"encoding/json"
	"fmt"
	"os"
	"syscall"
)

func lockHostInterception() (func(), error) {
	const path = "/run/lock/hydra-mui-tproxy.lock"
	fd, e := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(fd), path)
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != nil || st.Uid != 0 || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Mode&0077 != 0 || st.Nlink != 1 {
		f.Close()
		return nil, fmt.Errorf("unsafe host interception lock")
	}
	if e = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, fmt.Errorf("another interception operation is in progress")
	}
	return func() { _ = f.Close() }, nil
}

// HydraRoute's table and reserved policy objects also cover partially
// completed transactions. Detect them before activation, not on cleanup;
// the user must be able to disable M-UI even when another owner is present.
func tproxyOtherOwnerCheck() error {
	out, e := tproxyCmd("", "nft", "-j", "list", "tables")
	if e != nil {
		return e
	}
	var doc struct {
		NFT []map[string]json.RawMessage `json:"nftables"`
	}
	if e = json.Unmarshal(out, &doc); e != nil || doc.NFT == nil {
		return fmt.Errorf("cannot verify TProxy owner")
	}
	for _, entry := range doc.NFT {
		if raw, ok := entry["table"]; ok {
			var t struct{ Name string }
			if json.Unmarshal(raw, &t) != nil {
				return fmt.Errorf("cannot verify TProxy table")
			}
			if t.Name == "hrcore_tproxy_v1" {
				return fmt.Errorf("disable HydraRoute Core TProxy before enabling M-UI")
			}
		}
	}
	for _, args := range [][]string{{"-j", "-4", "rule", "show"}, {"-j", "-4", "route", "show", "table", "all"}} {
		out, e = tproxyCmd("", "ip", args...)
		if e != nil {
			return e
		}
		var rows []map[string]any
		if e = json.Unmarshal(out, &rows); e != nil || rows == nil {
			return fmt.Errorf("cannot verify TProxy routing ownership")
		}
		for _, r := range rows {
			if fmt.Sprint(r["priority"]) == "4201" || fmt.Sprint(r["table"]) == "20436" {
				return fmt.Errorf("HydraRoute Core TProxy policy is active or incomplete; disable it first")
			}
		}
	}
	return nil
}
