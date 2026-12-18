package service_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/pz15-tests/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The stub returns controlled data; calls also record its use as a spy.
// Each subtest owns a fresh instance, with no shared mutable state.
type stubRepo struct {
	users map[string]service.User
	err   error
	calls []string
}

func (r *stubRepo) ByEmail(email string) (service.User, error) {
	r.calls = append(r.calls, email)
	if r.err != nil {
		return service.User{}, r.err
	}
	u, ok := r.users[email]
	if !ok {
		return service.User{}, service.ErrNotFound
	}
	return u, nil
}

func TestService_FindIDByEmail(t *testing.T) {
	tests := []struct {
		name, email string
		wantID      int64
		wantErr     error
	}{
		{"found", "user@example.com", 42, nil},
		{"not_found", "missing@example.com", 0, service.ErrNotFound},
		{"email_forwarded_unchanged", " User@example.com ", 0, service.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubRepo{users: map[string]service.User{
				"user@example.com": {ID: 42, Email: "user@example.com"},
			}}
			svc := service.New(repo)
			got, err := svc.FindIDByEmail(tt.email)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantID, got)
			assert.Equal(t, []string{tt.email}, repo.calls, "one call with the original email")
		})
	}
}

func TestService_RepositoryError(t *testing.T) {
	errUnavailable := errors.New("repository unavailable")
	repoErr := fmt.Errorf("lookup: %w", errUnavailable)
	repo := &stubRepo{err: repoErr}
	svc := service.New(repo)
	id, err := svc.FindIDByEmail("user@example.com")
	require.Error(t, err)
	assert.ErrorIs(t, err, errUnavailable, "the cause must remain available to errors.Is")
	assert.ErrorIs(t, err, repoErr)
	assert.Zero(t, id)
	assert.Equal(t, []string{"user@example.com"}, repo.calls)
}
