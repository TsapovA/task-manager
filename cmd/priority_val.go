package cmd

import (
	"fmt"
	"task-manager/internal/model"
)

type priorityValue struct {
	p *model.Priority
}

func (pv *priorityValue) Set(s string) error {
	switch s {
	case "low", "Low", "LOW":
		*pv.p = model.Low
	case "medium", "Medium", "MEDIUM", "mid", "Mid":
		*pv.p = model.Medium
	case "high", "High", "HIGH":
		*pv.p = model.High
	default:
		return fmt.Errorf("invalid priority %q, allowed: low, medium, high", s)
	}
	return nil
}

func (pv *priorityValue) Type() string {
	return "priority"
}

func (pv *priorityValue) String() string {
	if pv.p == nil {
		return "medium"
	}
	return pv.p.String()
}
