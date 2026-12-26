package control

import (
	"errors"
	"regexp"
	"strings"
)

type Plan struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

var guid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var planLine = regexp.MustCompile(`(?i)([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\s+\((.*?)\)\s*(\*)?`)

func parsePlans(s string) []Plan {
	plans := []Plan{}
	for _, line := range strings.Split(s, "\n") {
		m := planLine.FindStringSubmatch(line)
		if len(m) > 0 {
			plans = append(plans, Plan{m[1], m[2], m[3] == "*"})
		}
	}
	return plans
}
func validate(id string) error {
	if !guid.MatchString(id) {
		return errors.New("identificador de plano inválido")
	}
	return nil
}
