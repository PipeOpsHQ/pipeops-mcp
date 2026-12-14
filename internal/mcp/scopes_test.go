package mcp

import (
	"strings"
	"testing"
)

// Pentest #27: an api:write grant must not reach account administration,
// which its consent text does not mention.
func TestToolAllowed_AdminToolsNeedAdminScope(t *testing.T) {
	write := &Server{allowedScopes: map[string]struct{}{scopeRead: {}, scopeWrite: {}}}
	admin := &Server{allowedScopes: map[string]struct{}{scopeRead: {}, scopeWrite: {}, scopeAdmin: {}}}
	direct := &Server{} // direct bearer token: the controller enforces its own scopes

	for name := range adminScopeTools {
		if write.toolAllowed(name) {
			t.Errorf("api:write grant can call admin tool %s", name)
		}
		if !admin.toolAllowed(name) {
			t.Errorf("api:admin grant cannot call %s", name)
		}
		if !direct.toolAllowed(name) {
			t.Errorf("direct token cannot call %s", name)
		}
	}
	for _, name := range []string{"deploy_project", "create_project", "delete_volume", "get_project"} {
		if !write.toolAllowed(name) {
			t.Errorf("api:write grant cannot call %s", name)
		}
	}
	onlyAdmin := &Server{allowedScopes: map[string]struct{}{scopeAdmin: {}}}
	if onlyAdmin.toolAllowed("deploy_project") {
		t.Error("api:admin alone must not imply api:write")
	}
}

func TestAdminScopeToolsExist(t *testing.T) {
	known := map[string]bool{}
	for _, def := range (&Server{}).toolDefinitions() {
		known[def.tool.Name] = true
	}
	for name := range adminScopeTools {
		if !known[name] {
			t.Errorf("adminScopeTools lists unknown tool %s", name)
		}
	}
}

func TestDefaultChallengeScopeOmitsAdmin(t *testing.T) {
	got := defaultChallengeScope(defaultMCPScopes())
	if strings.Contains(got, scopeAdmin) || !strings.Contains(got, scopeWrite) {
		t.Fatalf("challenge scope = %q", got)
	}
}

func TestConsentLinesNameAdministration(t *testing.T) {
	lines := strings.Join(consentScopeLines([]string{scopeAdmin}), " ")
	for _, want := range []string{"team members", "billing", "service-account tokens", "sandboxes"} {
		if !strings.Contains(lines, want) {
			t.Errorf("api:admin consent text missing %q: %s", want, lines)
		}
	}
}

// Every tool in these account-administration families must need api:admin.
// A new tool that matches one of them and is not listed fails here.
func TestAdminFamiliesAreGated(t *testing.T) {
	families := []string{
		"_workspace", "workspace_", "_team", "billing", "subscription", "subscribe",
		"_card", "checkout", "trial", "service_account_token", "vcs_provider",
		"sandbox_session", "exec_in_sandbox", "sandbox_file",
	}
	// Reads in those families that api:read keeps.
	readOK := map[string]bool{
		"list_workspaces": true, "get_workspace": true, "list_workspace_audit_logs": true,
		"list_workspace_cards": true, "list_teams": true, "get_team": true,
		"list_team_members": true, "get_billing_info": true, "list_billing_plans": true,
		"get_subscription": true, "list_subscriptions": true, "get_active_card": true,
		"list_service_account_tokens": true, "get_service_account_token": true,
	}
	for _, def := range (&Server{}).toolDefinitions() {
		name := def.tool.Name
		if readOK[name] || toolNeedsAdminScope(name) {
			continue
		}
		for _, f := range families {
			if strings.Contains(name, f) {
				t.Errorf("tool %s looks like account administration (%q) but does not need api:admin", name, f)
				break
			}
		}
	}
	for _, name := range []string{"create_external_registry", "delete_external_registry", "read_sandbox_file", "list_sandbox_files"} {
		if !toolNeedsAdminScope(name) {
			t.Errorf("%s must need api:admin", name)
		}
	}
}

func TestDefaultScopesIncludeAdmin(t *testing.T) {
	for _, s := range defaultMCPScopes() {
		if s == scopeAdmin {
			return
		}
	}
	t.Fatal("defaultMCPScopes must advertise api:admin")
}
