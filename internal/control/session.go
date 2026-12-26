package control

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type PowerBackend interface {
	Plans() ([]Plan, error)
	Activate(string) error
}
type SystemPower struct{}

func (SystemPower) Plans() ([]Plan, error)   { return Plans() }
func (SystemPower) Activate(id string) error { return Activate(id) }

type Session struct {
	mu       sync.Mutex
	backend  PowerBackend
	original string
	journal  string
}

func NewSession(b PowerBackend) *Session { return &Session{backend: b} }
func NewPersistentSession(b PowerBackend, path string) *Session {
	return &Session{backend: b, journal: path}
}
func (s *Session) saveOriginal(id string) error {
	if s.journal == "" {
		return nil
	}
	if err := validate(id); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.journal), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.journal, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("não foi possível registrar o plano anterior; restaure qualquer alteração pendente: %w", err)
	}
	_, err = f.WriteString(id)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(s.journal)
		return fmt.Errorf("falha ao registrar plano anterior: %w", err)
	}
	return nil
}
func (s *Session) loadOriginal() (string, error) {
	if s.journal == "" {
		return s.original, nil
	}
	b, err := os.ReadFile(s.journal)
	if err != nil {
		return "", err
	}
	id := string(b)
	if err = validate(id); err != nil {
		return "", fmt.Errorf("registro de recuperação inválido: %w", err)
	}
	return id, nil
}
func activePlan(p []Plan) (string, error) {
	id := ""
	for _, v := range p {
		if v.Active {
			if id != "" {
				return "", fmt.Errorf("mais de um plano ativo reportado")
			}
			id = v.ID
		}
	}
	if id == "" {
		return "", fmt.Errorf("plano ativo não identificado")
	}
	return id, nil
}
func (s *Session) Apply(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, e := s.backend.Plans()
	if e != nil {
		return e
	}
	before, e := activePlan(p)
	if e != nil {
		return e
	}
	found := false
	for _, plan := range p {
		if strings.EqualFold(plan.ID, id) {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("plano não encontrado")
	}
	if s.original == "" {
		if e = s.saveOriginal(before); e != nil {
			return e
		}
		s.original = before
	}
	if e = s.backend.Activate(id); e != nil {
		return e
	}
	p, e = s.backend.Plans()
	if e != nil {
		return fmt.Errorf("alteração enviada, mas não foi possível confirmar: %w", e)
	}
	after, e := activePlan(p)
	if e != nil || !strings.EqualFold(after, id) {
		return fmt.Errorf("não foi possível confirmar o plano solicitado")
	}
	return nil
}
func (s *Session) Restore() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.original == "" {
		original, err := s.loadOriginal()
		if err != nil {
			return fmt.Errorf("nenhum plano anterior recuperável: %w", err)
		}
		s.original = original
	}
	if s.original == "" {
		return fmt.Errorf("nenhum plano anterior registrado")
	}
	if e := s.backend.Activate(s.original); e != nil {
		return e
	}
	p, e := s.backend.Plans()
	if e != nil {
		return fmt.Errorf("restauração enviada, mas não foi possível confirmar: %w", e)
	}
	id, e := activePlan(p)
	if e != nil || !strings.EqualFold(id, s.original) {
		return fmt.Errorf("não foi possível confirmar a restauração")
	}
	if s.journal != "" {
		if err := os.Remove(s.journal); err != nil {
			return fmt.Errorf("plano restaurado, mas o registro não pôde ser removido: %w", err)
		}
	}
	s.original = ""
	return nil
}
