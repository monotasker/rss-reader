package utils

import (
	"github.com/rivo/uniseg"
)

func VisualLength(s string) int {
	return uniseg.StringWidth(s)
}

func Truncate(s string, limit int) string {
	if uniseg.StringWidth(s) <= limit {
		return s
	}

	state := -1
	graphemeWidth := 0
	rest := s
	byteIndex := 0

	for {
		cluster, newRest, boundaries, newState := uniseg.StepString(rest, state)
		graphemeWidth += boundaries >> uniseg.ShiftWidth
		if graphemeWidth > limit-1 {
			break
		}
		rest = newRest
		state = newState
		byteIndex += len(cluster)
	}
	return s[:byteIndex] + "…"
}
