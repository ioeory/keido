package model

const (
	RoleAdmin  = "admin"
	RoleAuthor = "author"
	RoleMember = "member"
)

var roleRank = map[string]int{
	RoleMember: 1,
	RoleAuthor: 2,
	RoleAdmin:  3,
}

func RoleAtLeast(role, min string) bool {
	return roleRank[role] >= roleRank[min]
}

func ValidRole(role string) bool {
	_, ok := roleRank[role]
	return ok
}
