//go:build !windows

package control

import "errors"

func Plans() ([]Plan, error) {
	return nil, errors.New("planos de energia disponíveis apenas no Windows")
}
func Activate(id string) error { return errors.New("planos de energia disponíveis apenas no Windows") }
