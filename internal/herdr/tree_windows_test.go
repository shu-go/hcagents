//go:build windows

package herdr

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestTreeHelper is not a test: TestTreeSparesChildren runs it as the program
// ("parent") and as what the program starts ("child").
func TestTreeHelper(t *testing.T) {
	switch os.Getenv("HCAGENTS_TREE_HELPER") {
	case "parent":
		cmd := exec.Command(os.Args[0], "-test.run=^TestTreeHelper$")
		cmd.Env = append(os.Environ(), "HCAGENTS_TREE_HELPER=child")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		os.Stdout.WriteString(strconv.Itoa(cmd.Process.Pid) + "\n")
		time.Sleep(30 * time.Second)
	case "child":
		time.Sleep(30 * time.Second)
	default:
		t.Skip("helper")
	}
}

// `hc events` starts the core when none runs: ending the command must not end it.
func TestTreeSparesChildren(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTreeHelper$")
	cmd.Env = append(os.Environ(), "HCAGENTS_TREE_HELPER=parent")
	cmd.WaitDelay = waitDelay
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	tr := newTree(cmd)
	if err := tr.start(); err != nil {
		t.Fatal(err)
	}
	if tr.job == 0 {
		t.Error("no job: the program wouldn't die with us")
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	child, err := os.FindProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Kill()

	cancel()
	cmd.Wait() // returns: the program itself was killed
	tr.close()

	ended := make(chan struct{})
	go func() { child.Wait(); close(ended) }()
	select {
	case <-ended:
		t.Error("the child was killed with the program")
	case <-time.After(time.Second):
	}
}

func TestResolveShim(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	real := write("real.exe", "")
	plain := write("plain.exe", "")
	shim := write("hc.exe", "")
	write("hc.shim", "path = \""+real+"\"\r\n")
	withArgs := write("a.exe", "")
	write("a.shim", "path = \""+real+"\"\nargs = --x\n")
	gone := write("g.exe", "")
	write("g.shim", "path = \""+filepath.Join(dir, "none.exe")+"\"\n")

	for in, want := range map[string]string{
		shim: real, plain: plain, withArgs: withArgs, gone: gone,
		"hcagents-no-such-program": "hcagents-no-such-program",
	} {
		if got := resolveShim(in); got != want {
			t.Errorf("resolveShim(%q) = %q, want %q", in, got, want)
		}
	}
}
