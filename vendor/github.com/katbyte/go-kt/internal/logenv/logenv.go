// Package logenv remembers which of go-kt's two ways a tool used to set how much it logs from its LOG variable, so that using both is caught: a
// word there that is no level would otherwise be reported twice.
package logenv

import "sync/atomic"

// Clog is the variable clog.SetLevelFromEnv read, nil until it is called.
var Clog atomic.Pointer[string]

// Settings is the variable settings.Flags read, nil until it is called.
var Settings atomic.Pointer[string]

// Both is what a tool that used both ways is stopped with.
func Both(clog, settings string) string {
	return "clog.SetLevelFromEnv(\"" + clog + "\") and settings.Flags both set how much is logged from the environment: take the clog line out of main, as settings.Flags reads " + settings + " itself, or set From.OwnLog to keep it"
}
