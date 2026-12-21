package enums

import "slices"

// Role is what somebody may do in the help desk.
type Role string

const (
	RoleCustomer Role = "customer" // sends tickets and follows their own
	RoleAgent    Role = "agent"    // works on the desk
	RoleAdmin    Role = "admin"    // works on the desk and runs the team
)

// Roles are all cases, in order.
var Roles = []Role{RoleCustomer, RoleAgent, RoleAdmin}

// Valid reports whether r is one of the roles.
func (r Role) Valid() bool { return slices.Contains(Roles, r) }

// Label is what people read.
func (r Role) Label() string {
	switch r {
	case RoleAgent:
		return "Agent"
	case RoleAdmin:
		return "Admin"
	default:
		return "Customer"
	}
}
