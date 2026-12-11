package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	if hasArg(args, "version") {
		fmt.Println("v2raya_core test")
		return
	}
	if hasArg(args, "--fixture-exit") {
		return
	}
	if stage := hookStage(args); stage != "" {
		runHook(stage)
		return
	}

	switch os.Getenv("V2RAYA_TEST_CORE_MODE") {
	case "hold":
		waitForever()
	case "exit-nonzero":
		os.Exit(1)
	case "exit-after-hook":
		exitAfterHook()
	}
}

func hasArg(args []string, target string) bool {
	for _, arg := range args {
		if arg == target {
			return true
		}
	}
	return false
}

func hookStage(args []string) string {
	for _, arg := range args {
		if stage, ok := strings.CutPrefix(arg, "--stage="); ok {
			return stage
		}
	}
	return ""
}

func runHook(stage string) {
	switch os.Getenv("V2RAYA_TEST_HOOK_MODE") {
	case "hold":
		if stage == "pre-start" {
			waitForever()
		}
	case "post-start":
		if stage != "post-start" {
			return
		}
		marker := os.Getenv("V2RAYA_EXIT_FIXTURE_HOOK")
		if marker == "" {
			fail("post-start hook marker path is empty")
		}
		if err := os.WriteFile(marker, nil, 0o600); err != nil {
			fail("write post-start hook marker: %v", err)
		}
		waitForFile(os.Getenv("V2RAYA_EXIT_FIXTURE_RELEASE"))
	}
}

func exitAfterHook() {
	addr := os.Getenv("V2RAYA_EXIT_FIXTURE_ADDR")
	if addr == "" {
		fail("readiness address is empty")
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fail("listen for readiness: %v", err)
	}
	defer listener.Close()
	conn, err := listener.Accept()
	if err != nil {
		fail("accept readiness connection: %v", err)
	}
	_ = conn.Close()
	waitForFile(os.Getenv("V2RAYA_EXIT_FIXTURE_HOOK"))
}

func waitForFile(path string) {
	if path == "" {
		fail("fixture marker path is empty")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, err := os.Stat(path)
		if err == nil {
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			fail("check fixture marker: %v", err)
		}
		if time.Now().After(deadline) {
			fail("timed out waiting for fixture marker %q", path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForever() {
	for {
		time.Sleep(time.Hour)
	}
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}
