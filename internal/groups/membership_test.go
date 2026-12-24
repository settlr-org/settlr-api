package groups

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	db "github.com/settlr-org/settlr-api/internal/db"
	"github.com/settlr-org/settlr-api/internal/testutil"
)

func TestRequireMembership(t *testing.T) {
	pool := testutil.CleanDB(t)
	ctx := t.Context()
	q := db.New(pool)

	ownerID, memberID, outsiderID, groupID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO users (id, name, email, password_hash) VALUES
		($1, 'Owner', 'owner-membership@test.local', 'x'),
		($2, 'Member', 'member-membership@test.local', 'x'),
		($3, 'Outsider', 'outsider-membership@test.local', 'x')`, ownerID, memberID, outsiderID)
	exec(`INSERT INTO groups (id, name, created_by) VALUES ($1, 'Membership', $2)`, groupID, ownerID)
	exec(`INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'OWNER'), ($1, $3, 'MEMBER')`, groupID, ownerID, memberID)

	t.Run("member gets their role", func(t *testing.T) {
		role, err := RequireMembership(ctx, q, groupID, ownerID)
		if err != nil {
			t.Fatalf("owner: %v", err)
		}
		if role != RoleOwner || !role.CanManage() {
			t.Fatalf("owner role = %q", role)
		}
		role, err = RequireMembership(ctx, q, groupID, memberID)
		if err != nil {
			t.Fatalf("member: %v", err)
		}
		if role != RoleMember || role.CanManage() {
			t.Fatalf("member role = %q", role)
		}
	})

	t.Run("non-member is ErrNotMember", func(t *testing.T) {
		role, err := RequireMembership(ctx, q, groupID, outsiderID)
		if !errors.Is(err, ErrNotMember) {
			t.Fatalf("err = %v, want ErrNotMember", err)
		}
		if role != "" {
			t.Fatalf("role = %q, want empty", role)
		}
	})

	t.Run("unknown group is ErrNotMember", func(t *testing.T) {
		_, err := RequireMembership(ctx, q, uuid.New(), ownerID)
		if !errors.Is(err, ErrNotMember) {
			t.Fatalf("err = %v, want ErrNotMember", err)
		}
	})
}

type failingMembershipStore struct{ err error }

func (f failingMembershipStore) IsMember(context.Context, db.IsMemberParams) (string, error) {
	return "", f.err
}

func TestRequireMembership_StoreErrorIsNotMembershipDenial(t *testing.T) {
	boom := errors.New("connection reset")
	_, err := RequireMembership(t.Context(), failingMembershipStore{err: boom}, uuid.New(), uuid.New())
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want wrapped store error", err)
	}
	if errors.Is(err, ErrNotMember) {
		t.Fatalf("store failure must not be reported as ErrNotMember")
	}
}
