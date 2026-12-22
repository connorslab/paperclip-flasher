package main

import (
	"os"
	"strconv"
	"time"
)

const heartbeatPath = "/tmp/paperclip-heartbeat"

// writeHeartbeat replaces the heartbeat file atomically. os.WriteFile
// truncates before writing, so supervisor.sh can read an empty file, treat
// it as last=0 and kill a healthy controller once it is past the 180 s
// startup window.
func writeHeartbeat(path string, now time.Time) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, []byte(strconv.FormatInt(now.Unix(), 10)), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
