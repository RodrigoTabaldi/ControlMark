//go:build windows

package stability

import (
	"bufio"
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestJobCloseStopsWorker(t *testing.T) {
	p := buildWorker(t)
	w, e := startWorker(context.Background(), p, []string{"-mode", "cpu", "-duration", "10s", "-threads", "1"})
	if e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- w.Wait(context.Background()) }()
	time.Sleep(100 * time.Millisecond)
	_ = windows.CloseHandle(w.job)
	w.job = 0
	select {
	case <-done:
		w.Close()
	case <-time.After(3 * time.Second):
		w.Close()
		t.Fatal("job did not terminate worker")
	}
}
func TestJobOwnerHelper(t *testing.T) {
	p := os.Getenv("CONTROLMARK_JOB_HELPER_WORKER")
	if p == "" {
		return
	}
	w, e := startWorker(context.Background(), p, []string{"-mode", "cpu", "-duration", "10s", "-threads", "1"})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	fmt.Println(w.pid)
	time.Sleep(20 * time.Second)
}
func TestParentExitClosesJob(t *testing.T) {
	p := buildWorker(t)
	owner := exec.Command(os.Args[0], "-test.run=^TestJobOwnerHelper$")
	owner.Env = append(os.Environ(), "CONTROLMARK_JOB_HELPER_WORKER="+p)
	pipe, e := owner.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = owner.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = owner.Process.Kill(); _ = owner.Wait() }()
	line := bufio.NewScanner(pipe)
	if !line.Scan() {
		t.Fatal("helper did not report worker")
	}
	pid, e := strconv.Atoi(strings.TrimSpace(line.Text()))
	if e != nil {
		t.Fatalf("invalid worker PID: %q", line.Text())
	}
	h, e := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(h)
	if e = owner.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	status, e := windows.WaitForSingleObject(h, 3000)
	if e != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatalf("worker survived owner exit: status=%d err=%v", status, e)
	}
}
func TestStartWorkerFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if w, e := startWorker(ctx, `C:\missing-worker.exe`, nil); e == nil || w != nil {
		t.Fatal("cancelled start accepted")
	}
	if w, e := startWorker(context.Background(), "relative.exe", nil); e == nil || w != nil {
		t.Fatal("relative path accepted")
	}
}
func TestSpawnDescendantHelper(t *testing.T) {
	p := os.Getenv("CONTROLMARK_DESCENDANT_WORKER")
	if p == "" {
		return
	}
	cmd := exec.Command(p, "-mode", "cpu", "-duration", "10s", "-threads", "1")
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
}
func TestDescendantCannotOutliveCompletedWorker(t *testing.T) {
	p := buildWorker(t)
	t.Setenv("CONTROLMARK_DESCENDANT_WORKER", p)
	w, e := startWorker(context.Background(), os.Args[0], []string{"-test.run=^TestSpawnDescendantHelper$"})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	err := w.Wait(context.Background())
	if err == nil || !strings.Contains(err.Error(), "job não esvaziou") {
		t.Fatalf("descendant was not detected: %v", err)
	}
	n, e := w.activeProcesses()
	if e != nil || n != 0 {
		t.Fatalf("job still active: %d %v", n, e)
	}
}
