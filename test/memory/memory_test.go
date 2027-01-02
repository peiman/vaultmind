//go:build memory

// Package memory is the pre-release memory gate: it runs a real ORT build of
// vaultmind with the BGE-M3 model and fails when embedding or the warm server
// uses more memory than it was measured to need. 0.10.13 shipped a re-embed
// that took one process past 100 GB; unit tests had not looked at memory.
//
// Run with `task test:memory` (it builds the binary and sets
// VAULTMIND_MEMORY_BINARY). It needs the BGE-M3 model in the cache; the first
// run downloads it (about 2.2 GB).
package memory

import (
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// peakBudget is the most memory a full embed or the warm server may peak at,
// model included. Measured 2026-10-16 on an ORT build: 2.8–3.2 GB for full
// embeds of real vaults, 2.2 GB for the server over 100 asks.
const peakBudget = 4 << 30

func binary(t *testing.T) string {
	t.Helper()
	bin := os.Getenv("VAULTMIND_MEMORY_BINARY")
	require.NotEmpty(t, bin, "set VAULTMIND_MEMORY_BINARY to an ORT build of vaultmind (task test:memory does)")
	_, err := os.Stat(bin)
	require.NoError(t, err)
	return bin
}

// env isolates data and state but keeps the model cache, so the gate does not
// download the model on every run.
func env(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	return append(os.Environ(),
		"XDG_DATA_HOME="+filepath.Join(dir, "data"),
		"XDG_STATE_HOME="+filepath.Join(dir, "state"),
		// Turn off the embed pass's own memory stop (app.embed_max_rss_mb) so
		// the gate measures the pass instead of the stop.
		"VAULTMIND_APP_EMBED_MAX_RSS_MB=0",
	)
}

// peakOf reports a finished child's peak resident memory in bytes.
func peakOf(t *testing.T, ps *os.ProcessState) int64 {
	t.Helper()
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	require.True(t, ok, "no resource usage for the child on %s", runtime.GOOS)
	if runtime.GOOS == "darwin" {
		return ru.Maxrss
	}
	return ru.Maxrss * 1024
}

var words = strings.Fields(`memory retrieval note vault index embedding sparse dense token batch model
	query answer agent session research graph link activation consolidation sleep recall context
	window budget hybrid ranking keyword semantic vector cosine fusion reciprocal rank evidence
	decision source concept person project review measure threshold baseline replay plasticity
	learning forgetting curve spacing practice episode arc identity principle trust signal noise
	floor calibration latency throughput process server socket request response cache disk swap
	the of and to in is that for it as with on by this be are from at or an which was not but
	can have has more one all their when what there been also into than its other these such`)

// body is deterministic English-like text of about chars bytes.
func body(r *rand.Rand, chars int) string {
	var b strings.Builder
	for b.Len() < chars {
		b.WriteString(words[r.IntN(len(words))])
		if r.IntN(12) == 0 {
			b.WriteString(". ")
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// longNoteVault writes a vault shaped like the one that broke 0.10.13: notes
// past the token cap among many mid-length and short ones.
func longNoteVault(t *testing.T) (dir string, notes int) {
	t.Helper()
	dir = t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".vaultmind"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".vaultmind", "config.yaml"),
		[]byte("types:\n  concept:\n    required: [title]\n"), 0o644))
	r := rand.New(rand.NewPCG(1, 2))
	sizes := []struct{ count, chars int }{{10, 40000}, {25, 6000}, {35, 800}}
	for _, s := range sizes {
		for range s.count {
			id := fmt.Sprintf("concept-n%03d", notes)
			content := fmt.Sprintf("---\nid: %s\ntype: concept\ntitle: Note %d\n---\n%s\n", id, notes, body(r, s.chars))
			require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("n%03d.md", notes)), []byte(content), 0o644))
			notes++
		}
	}
	return dir, notes
}

func TestFullEmbed_PeakMemoryStaysInBudget(t *testing.T) {
	bin := binary(t)
	vault, notes := longNoteVault(t)
	cmd := exec.Command(bin, "index", "--vault", vault, "--full", "--embed")
	cmd.Env = env(t)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "index --embed failed:\n%s", out)
	require.Contains(t, string(out), fmt.Sprintf("Embedded %d notes (0 skipped, 0 errors) [model: bge-m3]", notes),
		"every note must be embedded with BGE-M3, or the peak measures something else:\n%s", out)
	peak := peakOf(t, cmd.ProcessState)
	t.Logf("full embed of %d notes: peak %d MiB (budget %d MiB)", notes, peak>>20, int64(peakBudget)>>20)
	require.LessOrEqual(t, peak, int64(peakBudget), "a full embed peaked at %d MiB", peak>>20)
}

// askLoadedModel reports whether an ask ran the model itself, i.e. it did not
// reach the server. An ask the server answers stays far below 1 GiB.
const askLoadedModel = int64(1 << 30)

// serverReadyDeadline bounds the wait for the server to answer its first ask.
// Generous: the gate runs on machines shared with other agents' builds.
const serverReadyDeadline = 90 * time.Second

// waitForSocket waits until the test's server listens on its socket under
// stateDir. No ask may run before that: an ask that finds no server starts one
// of its own, and if that one takes the socket first, it answers every ask
// while the test measures a server that stepped aside.
func waitForSocket(t *testing.T, stateDir string, exited <-chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(serverReadyDeadline)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			require.Fail(t, "the server exited before it listened")
		default:
		}
		socks, err := filepath.Glob(filepath.Join(stateDir, "*", "serve", "*.sock"))
		require.NoError(t, err)
		for _, sock := range socks {
			if conn, err := net.Dial("unix", sock); err == nil {
				_ = conn.Close()
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	require.Fail(t, "the server did not listen in time", "no socket under %s within %s", stateDir, serverReadyDeadline)
}

// requireRunning fails when the server has exited. Signalling it would not
// tell: a child that exited still accepts signal 0 until it is waited for.
func requireRunning(t *testing.T, exited <-chan struct{}, when string) {
	t.Helper()
	select {
	case <-exited:
		require.Fail(t, "the server exited "+when)
	default:
	}
}

// waitForServer polls with probe asks until one is answered by the server,
// failing the test by name if none is within serverReadyDeadline or if the
// server exits first. A probe that falls back to a local model is retried.
func waitForServer(t *testing.T, bin string, e []string, vault string, exited <-chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(serverReadyDeadline)
	for attempt := 1; ; attempt++ {
		requireRunning(t, exited, "before it answered an ask")
		probe := exec.Command(bin, "ask", "readiness probe", "--vault", vault, "--budget", "200")
		probe.Env = e
		out, err := probe.CombinedOutput()
		require.NoError(t, err, "readiness probe %d failed:\n%s", attempt, out)
		if peakOf(t, probe.ProcessState) < askLoadedModel {
			t.Logf("server answered readiness probe %d", attempt)
			return
		}
		require.True(t, time.Now().Before(deadline), "the server did not answer an ask within %s (%d probes)", serverReadyDeadline, attempt)
		time.Sleep(time.Second)
	}
}

func TestServe_PeakMemoryStaysInBudgetOver100Asks(t *testing.T) {
	bin := binary(t)
	vault, _ := longNoteVault(t)
	// A short path, so the socket stays in the state dir: a long one moves it
	// to a shared temp dir (internal/serve SocketPath).
	stateDir, err := os.MkdirTemp("/tmp", "vm-mem")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(stateDir) })
	e := append(env(t), "XDG_STATE_HOME="+stateDir)
	index := exec.Command(bin, "index", "--vault", vault, "--embed")
	index.Env = e
	out, err := index.CombinedOutput()
	require.NoError(t, err, "index --embed failed:\n%s", out)
	require.Contains(t, string(out), "[model: bge-m3]", "the vault must be embedded with BGE-M3:\n%s", out)

	// The server's own cap is off so the test measures it; the asks below
	// reach it because it listens on this binary's socket.
	server := exec.Command(bin, "serve", "--idle", "5m", "--max-rss-mb", "0")
	server.Env = e
	var serverOut strings.Builder
	server.Stdout, server.Stderr = &serverOut, &serverOut
	require.NoError(t, server.Start())
	exited := make(chan struct{})
	var exitErr error // read only after exited is closed
	go func() {
		exitErr = server.Wait()
		close(exited)
	}()
	t.Cleanup(func() { // a failed assertion below must not leave the server running
		_ = server.Process.Signal(syscall.SIGTERM)
		<-exited
	})
	t.Cleanup(func() { // runs first: report what the server was doing
		if !t.Failed() {
			return
		}
		_ = server.Process.Signal(syscall.SIGQUIT) // Go prints every goroutine's stack
		<-exited                                   // the output is complete
		t.Logf("server output:\n%s", serverOut.String())
	})
	// Wait until the server answers instead of sleeping a fixed time: under a
	// heavy load average it can take longer than any guess to listen and load
	// the model (#368). The socket path depends on the version string and the
	// executable (cmd/serve_helpers.go serveSocket), so readiness is judged the
	// way the asks below are judged: by an ask that does not load the model.
	waitForSocket(t, stateDir, exited)
	waitForServer(t, bin, e, vault, exited)

	queries := []string{"memory consolidation during sleep", "how is a batch planned", "reciprocal rank fusion",
		"what does the noise floor calibrate", "why did the server grow", "spacing and forgetting"}
	for i := range 100 {
		ask := exec.Command(bin, "ask", queries[i%len(queries)]+fmt.Sprintf(" %d", i), "--vault", vault, "--budget", "1500")
		ask.Env = e
		out, err := ask.CombinedOutput()
		require.NoError(t, err, "ask %d failed:\n%s", i, out)
		// An ask the server answers never loads the model. One that fell back
		// to running here would, and the server's peak would not count it.
		require.Less(t, peakOf(t, ask.ProcessState), askLoadedModel, "ask %d loaded the model itself: it did not reach the server", i)
	}
	requireRunning(t, exited, "during the asks")
	require.NoError(t, server.Process.Signal(syscall.SIGTERM))
	<-exited
	require.NoError(t, exitErr)
	peak := peakOf(t, server.ProcessState)
	t.Logf("serve over 100 asks: peak %d MiB (budget %d MiB)", peak>>20, int64(peakBudget)>>20)
	require.Greater(t, peak, int64(1<<30), "the server never loaded the model, so it answered no asks")
	require.LessOrEqual(t, peak, int64(peakBudget), "the server peaked at %d MiB", peak>>20)
}
