package mcp

const (
	scopeRead  = "api:read"
	scopeWrite = "api:write"
	// scopeAdmin covers account administration: workspaces, team
	// membership, billing, service-account tokens, registry credentials, and
	// running commands in or reading files from sandboxes. An api:write grant
	// does not include it.
	scopeAdmin = "api:admin"
)

// adminScopeTools need api:admin on an OAuth grant. These are the tools
// that change who can act on an account, what it pays, or that mint or run
// arbitrary credentials and commands; api:write's consent text ("projects
// and deployments") does not cover them.
var adminScopeTools = map[string]struct{}{
	// Workspaces
	"create_workspace":            {},
	"update_workspace":            {},
	"delete_workspace":            {},
	"set_workspace_billing_email": {},
	// Teams and membership
	"create_team":             {},
	"update_team":             {},
	"invite_team_member":      {},
	"remove_team_member":      {},
	"update_team_member_role": {},
	// Billing
	"subscribe_to_plan":         {},
	"cancel_subscription":       {},
	"add_billing_card":          {},
	"delete_billing_card":       {},
	"create_workspace_checkout": {},
	"start_trial":               {},
	"get_billing_portal_url":    {},
	// Credentials
	"create_service_account_token": {},
	"update_service_account_token": {},
	"revoke_service_account_token": {},
	"link_vcs_provider":            {},
	// Registry credentials (username and password or access token)
	"create_external_registry": {},
	"delete_external_registry": {},
	// Arbitrary commands and files in a sandbox
	"exec_in_sandbox":        {},
	"create_sandbox_session": {},
	"list_sandbox_files":     {},
	"read_sandbox_file":      {},
}

func toolNeedsAdminScope(name string) bool {
	_, ok := adminScopeTools[name]
	return ok
}
