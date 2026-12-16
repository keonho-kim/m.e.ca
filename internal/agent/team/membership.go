// Purpose: Page current and historical team membership.
// Pattern: Repository-backed projection of persisted identities and active work.
// Usage: The list_team_members tool reads the roster through Peer.Members.
// Related: internal/agent/team/types.go, internal/tools/team/coordination.go.
package team

import "context"

func (p *Peer) Members(ctx context.Context, after string) (MemberPage, error) {
	members, err := p.room.options.Store.TeamMembers(ctx, after, 33)
	if err != nil {
		return MemberPage{}, err
	}
	page := MemberPage{Members: make([]MemberStatus, 0, min(32, len(members)))}
	if len(members) > 32 {
		members = members[:32]
		page.Next = members[31].ID
	}
	r := p.room
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, member := range members {
		live := r.active[member.ID]
		value := MemberStatus{ID: member.ID, Summary: member.Summary, Active: live != nil && !live.closed && !live.leaving}
		if value.Active {
			value.Domain, value.WorkRef = live.invited.Domain, live.invited.WorkRef
		}
		if scope := r.work.Scope(member.ID); scope.Revision > 0 {
			value.Work = &scope
		}
		page.Members = append(page.Members, value)
	}
	return page, nil
}
