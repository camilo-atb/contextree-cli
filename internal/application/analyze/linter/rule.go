package linter

import "contextree/internal/domain"

type Issue struct {
	Rule        string
	Description string
	Severity    string
	Passed      bool
	Evidence    []string
}

type Rule interface {
	Name() string
	Check(tree domain.Tree) Issue
}
