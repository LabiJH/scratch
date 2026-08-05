package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// go run main.go run 	<command> <args>
// docker - run <image> <command> <args>
func main() {
	switch os.Args[1] {
	case "run":
		run()
	default:
		panic("undefined.")
	}
}
func run() {
	fmt.Printf("Running %v as user %d in process %d\n", os.Args[2:], os.Getuid(), os.Getpid())

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}
	cmd.Run()
}

// err helper func
func mut(err error) {
	if err != nil {
		panic(err)
	}
}
