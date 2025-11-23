package domain

import (
	"testing"
	"time"
)

func TestPRStatus(t *testing.T) {
	if PRStatusOpen != "OPEN" {
		t.Errorf("Expected PRStatusOpen to be 'OPEN', got %s", PRStatusOpen)
	}
	if PRStatusMerged != "MERGED" {
		t.Errorf("Expected PRStatusMerged to be 'MERGED', got %s", PRStatusMerged)
	}
}

func TestTeamMember(t *testing.T) {
	member := TeamMember{
		UserID:   "user1",
		Username: "testuser",
		IsActive: true,
	}
	if member.UserID != "user1" {
		t.Errorf("Expected UserID to be 'user1', got %s", member.UserID)
	}
	if member.Username != "testuser" {
		t.Errorf("Expected Username to be 'testuser', got %s", member.Username)
	}
	if !member.IsActive {
		t.Error("Expected IsActive to be true")
	}
}

func TestTeam(t *testing.T) {
	team := Team{
		TeamName: "team1",
		Members: []TeamMember{
			{UserID: "user1", Username: "user1", IsActive: true},
			{UserID: "user2", Username: "user2", IsActive: false},
		},
	}
	if team.TeamName != "team1" {
		t.Errorf("Expected TeamName to be 'team1', got %s", team.TeamName)
	}
	if len(team.Members) != 2 {
		t.Errorf("Expected 2 members, got %d", len(team.Members))
	}
}

func TestUser(t *testing.T) {
	user := User{
		UserID:   "user1",
		Username: "testuser",
		TeamName: "team1",
		IsActive: true,
	}
	if user.UserID != "user1" {
		t.Errorf("Expected UserID to be 'user1', got %s", user.UserID)
	}
	if user.TeamName != "team1" {
		t.Errorf("Expected TeamName to be 'team1', got %s", user.TeamName)
	}
}

func TestPullRequest(t *testing.T) {
	now := time.Now()
	pr := PullRequest{
		PullRequestID:     "pr1",
		PullRequestName:   "Test PR",
		AuthorID:          "author1",
		Status:            PRStatusOpen,
		AssignedReviewers: []string{"reviewer1", "reviewer2"},
		CreatedAt:         &now,
	}
	if pr.PullRequestID != "pr1" {
		t.Errorf("Expected PullRequestID to be 'pr1', got %s", pr.PullRequestID)
	}
	if pr.Status != PRStatusOpen {
		t.Errorf("Expected Status to be PRStatusOpen, got %s", pr.Status)
	}
	if len(pr.AssignedReviewers) != 2 {
		t.Errorf("Expected 2 reviewers, got %d", len(pr.AssignedReviewers))
	}
	if pr.CreatedAt == nil {
		t.Error("Expected CreatedAt to be set")
	}
}

func TestPullRequestShort(t *testing.T) {
	pr := PullRequestShort{
		PullRequestID:   "pr1",
		PullRequestName: "Test PR",
		AuthorID:        "author1",
		Status:          PRStatusMerged,
	}
	if pr.PullRequestID != "pr1" {
		t.Errorf("Expected PullRequestID to be 'pr1', got %s", pr.PullRequestID)
	}
	if pr.Status != PRStatusMerged {
		t.Errorf("Expected Status to be PRStatusMerged, got %s", pr.Status)
	}
}

