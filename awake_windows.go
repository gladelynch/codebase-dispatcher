//go:build windows

package main

import (
	"syscall"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var setThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")

const (
	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
)

func PreventSleep() {
	setThreadExecutionState.Call(uintptr(esContinuous | esSystemRequired))
}

func AllowSleep() {
	setThreadExecutionState.Call(uintptr(esContinuous))
}
