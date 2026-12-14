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
