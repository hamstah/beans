package commands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/pkg/bean"
)

func TestClaimWorkflow(t *testing.T) {
	work := &bean.Bean{ID: "test-work", Title: "Fix build", Status: "todo", Body: "\nInspect logs"}
	setupWorkflow(t, work,
		&bean.Bean{ID: "test-gate", Status: "in-progress", Blocking: []string{"test-wait"}},
		&bean.Bean{ID: "test-wait", Status: "todo", Priority: "critical"},
		&bean.Bean{ID: "test-sub1", Status: "todo", Parent: "test-wait"},
		&bean.Bean{ID: "test-done", Status: "completed"},
		&bean.Bean{ID: "test-sub2", Status: "todo", Parent: "test-done"},
		&bean.Bean{ID: "test-old1", Status: "todo", Priority: "critical"},
	)
	if err := core.Archive("test-old1"); err != nil {
		t.Fatal(err)
	}
	claim := func(code string, args ...string) *bean.Bean {
		t.Helper()
		data, err := runWorkflow(t, append([]string{"claim", "--json"}, args...)...)
		var resp output.Response
		if json.Unmarshal([]byte(data), &resp) != nil || resp.Code != code || resp.Success != (code == "") || (err == nil) != resp.Success {
			t.Fatalf("claim %v: got %s, err=%v; expected code %q", args, data, err, code)
		}
		return resp.Bean
	}
	version := work.ETag()
	claim(output.ErrValidation, " ")
	claim(output.ErrValidation, "--if-match", version)
	claim(output.ErrNotFound, "none")
	for _, id := range []string{"gate", "wait", "sub1", "done", "sub2", "old1"} {
		claim(output.ErrConflict, id)
	}
	claim(output.ErrConflict, "work", "--if-match=")
	claim(output.ErrConflict, "work", "--if-match", "stale")
	cfg.Beans.RequireIfMatch = true
	claim(output.ErrConflict, "work")
	b := claim("", "work", "--if-match", version)
	if b == nil || b.ID != work.ID || b.Status != "in-progress" || b.Body != work.Body {
		t.Fatalf("unexpected claim: %+v", b)
	}
	claim(output.ErrConflict, "work", "--if-match", version)
	if got := claim(""); got != nil {
		t.Fatalf("expected empty queue, got %+v", got)
	}
}

// Release independent CLI processes together. A process-local mutex cannot
// protect the read/choose/write interval across these competing clients.
func TestClaimProcesses(t *testing.T) {
	if dir := os.Getenv("BEANS_CLAIM_TEST_DIR"); dir != "" {
		cmd := NewRootCmd()
		RegisterClaimCmd(cmd)
		cmd.SetArgs([]string{"--beans-path", dir, "claim", "--json"})
		fmt.Println("ready")
		if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}
	setupWorkflow(t,
		&bean.Bean{ID: "test-low1", Status: "todo", Priority: "low"},
		&bean.Bean{ID: "test-high", Status: "todo", Priority: "high"},
	)
	read, start, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	defer start.Close()
	type client struct {
		cmd *exec.Cmd
		out *bufio.Reader
	}
	var clients []client
	for range 4 {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestClaimProcesses$")
		cmd.Env = append(os.Environ(), "BEANS_CLAIM_TEST_DIR="+core.Root())
		cmd.Stdin, cmd.Stderr = read, os.Stderr
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		clients = append(clients, client{cmd, bufio.NewReader(stdout)})
	}
	for _, c := range clients {
		if line, err := c.out.ReadString('\n'); err != nil || strings.TrimSpace(line) != "ready" {
			t.Fatalf("starting client: %q, %v", line, err)
		}
	}
	start.Close()
	claimed := map[string]int{}
	for _, c := range clients {
		var resp output.Response
		if err := json.NewDecoder(c.out).Decode(&resp); err != nil || !resp.Success {
			t.Errorf("claim: %+v, %v", resp, err)
		} else if resp.Bean != nil {
			claimed[resp.Bean.ID]++
		}
		if err := c.cmd.Wait(); err != nil {
			t.Error(err)
		}
	}
	if len(claimed) != 2 || claimed["test-high"] != 1 || claimed["test-low1"] != 1 {
		t.Fatalf("expected one winner per bean: %v", claimed)
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	for id := range claimed {
		if b, err := core.Get(id); err != nil || b.Status != "in-progress" {
			t.Fatalf("%s not claimed on disk: %+v %v", id, b, err)
		}
	}
}
