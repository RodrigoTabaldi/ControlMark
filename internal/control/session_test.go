package control

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakePower struct {
	active string
	fail   bool
	ignore bool
}

func (f *fakePower) Plans() ([]Plan, error) {
	return []Plan{{ID: "a", Active: f.active == "a"}, {ID: "b", Active: f.active == "b"}, {ID: "c", Active: f.active == "c"}}, nil
}
func (f *fakePower) Activate(id string) error {
	if f.fail {
		return errors.New("failed")
	}
	if !f.ignore {
		f.active = id
	}
	return nil
}
func TestSessionRestoreOriginal(t *testing.T) {
	f := &fakePower{active: "a"}
	s := NewSession(f)
	if s.Apply("b") != nil || s.Apply("c") != nil || f.active != "c" {
		t.Fatal("apply")
	}
	if s.Restore() != nil || f.active != "a" {
		t.Fatal("restore")
	}
	if s.Restore() == nil {
		t.Fatal("restored twice")
	}
}
func TestSessionVerificationFailure(t *testing.T) {
	f := &fakePower{active: "a", ignore: true}
	s := NewSession(f)
	if s.Apply("b") == nil {
		t.Fatal("unconfirmed apply accepted")
	}
	f.ignore = false
	if s.Restore() != nil || f.active != "a" {
		t.Fatal("original lost after unconfirmed apply")
	}
}

type persistentFake struct {
	active string
	fail   bool
	writes int
}

const planA = "381b4222-f694-41f0-9685-ff5bb260df2e"
const planB = "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"

func (f *persistentFake) Plans() ([]Plan, error) {
	return []Plan{{ID: planA, Active: f.active == planA}, {ID: planB, Active: f.active == planB}}, nil
}
func (f *persistentFake) Activate(id string) error {
	f.writes++
	if f.fail {
		return errors.New("uncertain write")
	}
	f.active = id
	return nil
}
func TestPersistentRecoveryAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restore.txt")
	f := &persistentFake{active: planA}
	s := NewPersistentSession(f, path)
	if err := s.Apply(planB); err != nil {
		t.Fatal(err)
	}
	if f.active != planB {
		t.Fatal("apply failed")
	}
	s = NewPersistentSession(f, path)
	if err := s.Apply(planB); err == nil {
		t.Fatal("unrestored journal overwritten")
	}
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
	if f.active != planA {
		t.Fatal("original not restored")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("journal remains: %v", err)
	}
}
func TestPersistentFailureKeepsRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restore.txt")
	f := &persistentFake{active: planA, fail: true}
	s := NewPersistentSession(f, path)
	if s.Apply(planB) == nil {
		t.Fatal("failure not reported")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("journal missing", err)
	}
	f.fail = false
	s = NewPersistentSession(f, path)
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
}
func TestCorruptJournalBlocksRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restore.txt")
	if e := os.WriteFile(path, []byte("invalid"), 0600); e != nil {
		t.Fatal(e)
	}
	f := &persistentFake{active: planA}
	s := NewPersistentSession(f, path)
	if s.Restore() == nil || f.writes != 0 {
		t.Fatal("corrupt journal caused a write")
	}
	if s.Apply(planB) == nil || f.writes != 0 {
		t.Fatal("existing journal overwritten")
	}
}
