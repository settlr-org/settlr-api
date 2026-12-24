package groups

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/settlr-org/settlr-api/internal/db"
	"github.com/settlr-org/settlr-api/internal/httpx"
)

// Role is a member's role within a group, as stored in group_members.role.
type Role string

const (
	RoleOwner  Role = "OWNER"
	RoleAdmin  Role = "ADMIN"
	RoleMember Role = "MEMBER"
)

// CanManage reports whether the role may administer the group and its
// contents on behalf of other members (owners and admins).
func (r Role) CanManage() bool { return r == RoleOwner || r == RoleAdmin }

// ErrNotMember is returned by RequireMembership when the user is not a member
// of the group, which includes the group not existing. It is the shared httpx
// sentinel, so handlers can hand it straight to httpx.WriteError and callers
// see the same 403 GROUP_MEMBER_REQUIRED response they always have.
var ErrNotMember = httpx.ErrGroupMemberRequired

// MembershipStore is the seam RequireMembership reads through. *db.Queries
// (and anything bound to a transaction via WithTx) satisfies it.
type MembershipStore interface {
	IsMember(ctx context.Context, arg db.IsMemberParams) (string, error)
}

// RequireMembership is the single authorisation check for group-scoped
// resources: it answers "is userID in groupID, and as what?". It returns the
// member's Role, ErrNotMember when they are not a member (or the group does not
// exist), and a wrapped error when the store itself fails so an outage is
// never mistaken for a denial.
func RequireMembership(ctx context.Context, q MembershipStore, groupID, userID uuid.UUID) (Role, error) {
	role, err := q.IsMember(ctx, db.IsMemberParams{GroupID: groupID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotMember
	}
	if err != nil {
		return "", fmt.Errorf("groups: look up membership of %s in %s: %w", userID, groupID, err)
	}
	return Role(role), nil
}

// NotMemberAs maps ErrNotMember to the error a call site reports it as, for
// instance httpx.ErrNotFound when a resource in a hidden group should look
// absent, or a 422 when the non-member is a request field rather than the
// caller. Any other error (a store failure) passes through unchanged.
func NotMemberAs(err, as error) error {
	if errors.Is(err, ErrNotMember) {
		return as
	}
	return err
}
