package main

import "os"

var colorDisabled bool

func init() {
	// disable color when stdout is not a terminal (piped output)
	if info, err := os.Stdout.Stat(); err == nil {
		if info.Mode()&os.ModeCharDevice == 0 {
			colorDisabled = true
		}
	}
}

func colorize(code, s string) string {
	if colorDisabled {
		return s
	}
	return code + s + "\033[0m"
}

func colorRed(s string) string    { return colorize("\033[31m", s) }
func colorGreen(s string) string  { return colorize("\033[32m", s) }
func colorYellow(s string) string { return colorize("\033[33m", s) }
func colorCyan(s string) string   { return colorize("\033[36m", s) }
func colorBold(s string) string   { return colorize("\033[1m", s) }
