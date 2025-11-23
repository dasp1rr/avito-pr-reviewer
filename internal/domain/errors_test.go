package domain

import (
	"errors"
	"testing"
)

func TestDomainErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{"ErrTeamExists", ErrTeamExists, "TEAM_EXISTS"},
		{"ErrPRExists", ErrPRExists, "PR_EXISTS"},
		{"ErrPRMerged", ErrPRMerged, "PR_MERGED"},
		{"ErrNotAssigned", ErrNotAssigned, "NOT_ASSIGNED"},
		{"ErrNoCandidate", ErrNoCandidate, "NO_CANDIDATE"},
		{"ErrNotFound", ErrNotFound, "NOT_FOUND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("Expected error message '%s', got '%s'", tt.expected, tt.err.Error())
			}
			if !errors.Is(tt.err, tt.err) {
				t.Errorf("Error should be equal to itself")
			}
		})
	}
}

