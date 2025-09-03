package main

import "os"

// TODO: make this function get the context where it was called (fn name and line number)
func todo(format string, a ...any) {
	logln(CRASH, format, a...)
	os.Exit(1)
}

func handle(format string, a ...any) {
	logln(HANDLE, format, a...)
	os.Exit(1)
}
