package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PipeOpsHQ/pipeops-go-sdk/pipeops"
)

// Tool represents an MCP tool definition.
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
	Annotations *ToolAnnotations       `json:"annotations,omitempty"`
}

// ToolAnnotations describes operational safety hints to MCP clients.
type ToolAnnotations struct {
	ReadOnlyHint    bool  `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool `json:"destructiveHint,omitempty"`
	IdempotentHint  bool  `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool `json:"openWorldHint,omitempty"`
}

// ToolCallParams represents the parameters for a tools/call request.
type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type toolDefinition struct {
	tool    Tool
	handler func(context.Context, map[string]interface{}) (interface{}, error)
}

type listGitOpsApplicationsArgs struct {
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type createGitOpsApplicationArgs struct {
	Name                string `json:"name"`
	RepoURL             string `json:"repo_url"`
	WorkspaceID         string `json:"workspace_id,omitempty"`
	ProjectID           *uint  `json:"project_id,omitempty"`
	EnvironmentID       *uint  `json:"environment_id,omitempty"`
	Branch              string `json:"branch,omitempty"`
	Path                string `json:"path,omitempty"`
	TargetRevision      string `json:"target_revision,omitempty"`
	ManifestType        string `json:"manifest_type,omitempty"`
	HealthCheckEnabled  *bool  `json:"health_check_enabled,omitempty"`
	HealthCheckInterval int    `json:"health_check_interval,omitempty"`
	AutoSyncPrune       *bool  `json:"auto_sync_prune,omitempty"`
	AutoSyncSelfHeal    *bool  `json:"auto_sync_self_heal,omitempty"`
	AutoSyncAllowEmpty  *bool  `json:"auto_sync_allow_empty,omitempty"`
}

type updateGitOpsApplicationArgs struct {
	ApplicationUUID     string `json:"application_uuid"`
	WorkspaceID         string `json:"workspace_id,omitempty"`
	Name                string `json:"name,omitempty"`
	Branch              string `json:"branch,omitempty"`
	Path                string `json:"path,omitempty"`
	TargetRevision      string `json:"target_revision,omitempty"`
	HealthCheckEnabled  *bool  `json:"health_check_enabled,omitempty"`
	HealthCheckInterval *int   `json:"health_check_interval,omitempty"`
	AutoSyncPrune       *bool  `json:"auto_sync_prune,omitempty"`
	AutoSyncSelfHeal    *bool  `json:"auto_sync_self_heal,omitempty"`
	AutoSyncAllowEmpty  *bool  `json:"auto_sync_allow_empty,omitempty"`
}

type syncGitOpsApplicationArgs struct {
	ApplicationUUID string `json:"application_uuid"`
	WorkspaceID     string `json:"workspace_id,omitempty"`
	Revision        string `json:"revision,omitempty"`
	Prune           bool   `json:"prune,omitempty"`
	DryRun          bool   `json:"dry_run,omitempty"`
}

type getGitOpsHistoryArgs struct {
	ApplicationUUID string `json:"application_uuid"`
	WorkspaceID     string `json:"workspace_id,omitempty"`
	Page            int    `json:"page,omitempty"`
	Limit           int    `json:"limit,omitempty"`
}

type listProjectGroupsArgs struct {
	WorkspaceID string `json:"workspace_id,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Offset      int    `json:"offset,omitempty"`
}

type createProjectGroupArgs struct {
	Name                   string `json:"name"`
	DefaultClusterUUID     string `json:"default_cluster_uuid,omitempty"`
	DefaultEnvironmentUUID string `json:"default_environment_uuid,omitempty"`
	WorkspaceID            string `json:"workspace_id,omitempty"`
}

type updateProjectGroupArgs struct {
	GroupUUID              string  `json:"group_uuid"`
	Name                   *string `json:"name,omitempty"`
	DefaultClusterUUID     *string `json:"default_cluster_uuid,omitempty"`
	DefaultEnvironmentUUID *string `json:"default_environment_uuid,omitempty"`
	WorkspaceID            string  `json:"workspace_id,omitempty"`
}

type attachProjectGroupMemberArgs struct {
	GroupUUID      string `json:"group_uuid"`
	MemberType     string `json:"member_type"`
	MemberUUID     string `json:"member_uuid"`
	IncludeSession *bool  `json:"include_session,omitempty"`
	Move           bool   `json:"move,omitempty"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
}

type detachProjectGroupMemberArgs struct {
	GroupUUID      string `json:"group_uuid"`
	MemberType     string `json:"member_type"`
	MemberUUID     string `json:"member_uuid"`
	IncludeSession *bool  `json:"include_session,omitempty"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
}

type putProjectGroupSharedEnvArgs struct {
	GroupUUID      string                             `json:"group_uuid"`
	Variables      []pipeops.ProjectGroupSharedEnvVar `json:"variables"`
	Inject         bool                               `json:"inject,omitempty"`
	Overwrite      bool                               `json:"overwrite,omitempty"`
	Redeploy       bool                               `json:"redeploy,omitempty"`
	KeepReferences bool                               `json:"keep_references,omitempty"`
	WorkspaceID    string                             `json:"workspace_id,omitempty"`
}

type injectProjectGroupSharedEnvArgs struct {
	GroupUUID      string   `json:"group_uuid"`
	Overwrite      bool     `json:"overwrite,omitempty"`
	Redeploy       bool     `json:"redeploy,omitempty"`
	MemberUUIDs    []string `json:"member_uuids,omitempty"`
	KeepReferences bool     `json:"keep_references,omitempty"`
	WorkspaceID    string   `json:"workspace_id,omitempty"`
}

type connectProjectGroupServicesArgs struct {
	GroupUUID    string `json:"group_uuid"`
	ConsumerType string `json:"consumer_type"`
	ConsumerUUID string `json:"consumer_uuid"`
	ProviderType string `json:"provider_type"`
	ProviderUUID string `json:"provider_uuid"`
	Overwrite    bool   `json:"overwrite,omitempty"`
	VariableSet  string `json:"variable_set,omitempty"`
	WorkspaceID  string `json:"workspace_id,omitempty"`
}

type resolveProjectGroupMemberArgs struct {
	MemberType  string `json:"member_type"`
	MemberUUID  string `json:"member_uuid"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listProjectGroupCandidatesArgs struct {
	GroupUUID   string `json:"group_uuid,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

func gitOpsAutomatedSyncPolicy(prune, selfHeal, allowEmpty *bool) *pipeops.GitOpsSyncPolicyRequest {
	if prune == nil && selfHeal == nil && allowEmpty == nil {
		return nil
	}
	automated := &pipeops.GitOpsAutomatedSyncRequest{}
	if prune != nil {
		automated.Prune = *prune
	}
	if selfHeal != nil {
		automated.SelfHeal = *selfHeal
	}
	if allowEmpty != nil {
		automated.AllowEmpty = *allowEmpty
	}
	return &pipeops.GitOpsSyncPolicyRequest{Automated: automated}
}

func (s *Server) toolDefinitions() []toolDefinition {
	return []toolDefinition{
		{
			tool: Tool{
				Name:        "list_projects",
				Description: "List all projects in PipeOps",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Filter projects by workspace ID"),
					"server_id":    stringProperty("Filter projects by server ID"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}),
			},
			handler: s.listProjectsTool,
		},
		{
			tool: Tool{
				Name:        "get_project",
				Description: "Get detailed information about a specific project",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "project_id"),
			},
			handler: s.getProjectTool,
		},
		{
			tool: Tool{
				Name: "create_project",
				Description: "Create and queue deploy of a project (POST /project/create). " +
					"Matches the dashboard create contract. Prefer-client: any field you send is used as-is; " +
					"only empty fields get defaults (workspace→first workspace, environment→development, " +
					"source→github, PORT from port if env_vars lacks PORT, network protocol→HTTP, worker→false). " +
					"Required for a standard git web app: name, username, source, repository, branch, " +
					"cluster_uuid, environment_uuid, build_method (or build_settings), and port for web apps. " +
					"Strongly recommended: commit_sha, commit_url, language (e.g. dockerfile|nodejs). " +
					"Do not invent K8s secret names; runner creates {name}-{namespace}-secret automatically.",
				InputSchema: objectSchema(map[string]interface{}{
					"name":             stringProperty("Project name (K8s-safe; spaces become dashes server-side)"),
					"username":         stringProperty("VCS username/org that owns the repository (required for git)"),
					"source":           stringProperty("VCS provider: github | gitlab | bitbucket | image. Default github if omitted"),
					"repository":       stringProperty("Full HTTPS clone URL preferred (e.g. https://github.com/owner/repo). Short owner/repo is accepted and expanded to https://github.com/owner/repo before create."),
					"branch":           stringProperty("Git branch to deploy"),
					"cluster_uuid":     stringProperty("Target cluster/server UUID (maps to clusterUUID)"),
					"clusterUUID":      stringProperty("Alias for cluster_uuid"),
					"server_id":        stringProperty("Legacy alias for cluster_uuid"),
					"environment_uuid": stringProperty("Environment UUID (controller resolves namespace from this)"),
					"environment_id":   stringProperty("Legacy alias for environment_uuid"),
					"environment":      stringProperty("Environment name/slug for display. Default development if omitted"),
					"workspace_id":     stringProperty("Workspace UUID/ID. Default: first workspace if omitted"),
					"commit_url":       stringProperty("Commit URL (dashboard sends real commit link; default repository URL if empty)"),
					"commit_sha":       stringProperty("Commit SHA to build (prefer real SHA from list_vcs_branches / git)"),
					"language":         stringProperty("repositoryLanguage, e.g. nodejs, go, dockerfile"),
					"framework":        stringProperty("Optional framework label"),
					"build_method":     stringProperty("buildSettings.buildMethod, e.g. nodejs, docker, go"),
					"build_command":    stringProperty("buildSettings.buildCommand"),
					"run_command":      stringProperty("buildSettings.runCommand (process start)"),
					"start_command":    stringProperty("Legacy alias for run_command"),
					"port":             integerProperty("App port → networkSettings[].Port; also seeds PORT env if env_vars has no PORT"),
					"protocol":         stringProperty("Network protocol (default HTTP if port set and protocol omitted)"),
					"env_vars":         objectProperty("Environment variables map. Client values win; PORT only added if missing and port is set", true),
					// Nested object MUST use properties (not additionalProperties). Passing a
					// property map as additionalProperties breaks JSON Schema draft 2020-12
					// (Claude rejects it): the nested key "type" collides with the schema keyword.
					"build_settings": nestedObjectProperty(
						"Nested buildSettings. Explicit fields override top-level build_method/build_command/run_command when both are set in handler merge order",
						map[string]interface{}{
							"type":             stringProperty("Build settings type (e.g. user)"),
							"build_method":     stringProperty("Build method (e.g. nodejs, docker)"),
							"buildMethod":      stringProperty("Alias for build_method"),
							"build_command":    stringProperty("Build command"),
							"buildCommand":     stringProperty("Alias for build_command"),
							"run_command":      stringProperty("Run/start command"),
							"runCommand":       stringProperty("Alias for run_command"),
							"worker":           booleanProperty("Worker project (default false if omitted)"),
							"build_path":       stringProperty("Build path"),
							"build_directory":  stringProperty("Build directory"),
							"build_version":    stringProperty("Build version / runtime image tag"),
							"docker_path":      stringProperty("Dockerfile path"),
							"docker_image_url": stringProperty("Prebuilt docker image URL"),
							"dockerImageURL":   stringProperty("Alias for docker_image_url"),
						},
					),
				}, "name", "cluster_uuid", "environment_uuid", "repository", "branch", "source", "username", "port", "build_method"),
			},
			handler: s.createProjectTool,
		},
		{
			tool: Tool{
				Name:        "update_project",
				Description: "Update project name and/or port via control-plane settings endpoints. Description is not supported by the API.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":    stringProperty("The project ID or UUID"),
					"name":          stringProperty("Updated project name"),
					"description":   stringProperty("Updated project description"),
					"build_command": stringProperty("Updated build command"),
					"start_command": stringProperty("Updated start command"),
					"port":          integerProperty("Updated application port"),
				}, "project_id"),
			},
			handler: s.updateProjectTool,
		},
		{
			tool: Tool{
				Name:        "delete_project",
				Description: "Delete a project",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id": stringProperty("The project ID or UUID"),
				}, "project_id"),
			},
			handler: s.deleteProjectTool,
		},
		{
			tool: Tool{
				Name: "deploy_project",
				Description: "Trigger a deployment for an existing project (prefer-client: " +
					"only project_id is required; the control plane fills build, source, network, " +
					"and env from the stored project). Optional workspace_id scopes the call; " +
					"no_cache forces a clean rebuild. Safe to retry after an error: an identical " +
					"call within 10 minutes runs as one deploy, and the result says so. Do not use " +
					"force to retry; use it only to request an additional, separate deploy.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID or UUID to deploy"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
					"no_cache":     booleanProperty("Force a clean rebuild without cached build layers"),
					"force":        booleanProperty("Start a new deploy even if an identical deploy_project call was made in the last 10 minutes. Leave unset when retrying after an error: the retry is then deduplicated and cannot deploy twice."),
				}, "project_id"),
			},
			handler: s.deployProjectTool,
		},
		{
			tool: Tool{
				Name:        "restart_project",
				Description: "Restart a project by triggering a redeploy (no dedicated /restart route)",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id": stringProperty("The project ID or UUID to restart"),
				}, "project_id"),
			},
			handler: s.restartProjectTool,
		},
		{
			tool: Tool{
				Name:        "stop_project",
				Description: "Stop a project by scaling replicas to 0 (dashboard pause semantics)",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id": stringProperty("The project ID or UUID to stop"),
				}, "project_id"),
			},
			handler: s.stopProjectTool,
		},
		{
			tool: Tool{
				Name:        "get_project_logs",
				Description: "Get logs for a project",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
					"start_time":   stringProperty("Optional RFC3339 start time"),
					"end_time":     stringProperty("Optional RFC3339 end time"),
					"limit":        integerProperty("Optional maximum number of log entries"),
					"search":       stringProperty("Optional search text"),
				}, "project_id"),
			},
			handler: s.getProjectLogsTool,
		},
		{
			tool: Tool{
				Name: "get_project_build_logs",
				Description: "Get deployment build logs for a project (Firebase pipeops-build-logs, " +
					"same source as the dashboard Build Logs tab). Prefer this for MCP after create/deploy. " +
					"Defaults to the latest deployment when deployment_uuid/build_sha are omitted.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":      stringProperty("The project ID or UUID"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID"),
					"deployment_uuid": stringProperty("Optional deployment UUID (default: latest)"),
					"build_sha":       stringProperty("Optional build SHA (default: from deployment)"),
					"stage":           stringProperty("Optional stage filter: git, build, or deploy"),
					"limit":           integerProperty("Max log lines (default 2000, max 5000)"),
				}, "project_id"),
			},
			handler: s.getProjectBuildLogsTool,
		},
		{
			tool: Tool{
				Name:        "list_project_deployments",
				Description: "List build or git deployments for a project",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override for project resolution"),
					"filter_by":    stringProperty("Optional deployment view: build or git"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}, "project_id"),
			},
			handler: s.listProjectDeploymentsTool,
		},
		{
			tool: Tool{
				Name:        "list_project_deployment_history",
				Description: "List deployment history records for a project",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override for project resolution"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}, "project_id"),
			},
			handler: s.listProjectDeploymentHistoryTool,
		},
		{
			tool: Tool{
				Name: "list_project_audit_logs",
				Description: "List historical actions for a project (who redeployed, changed env, paused, etc.). " +
					"Uses control-plane project audit logs. Prefer this for questions like " +
					"'who deployed X' or 'what changed on this project last week'.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":      stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override for project resolution"),
					"action":          stringProperty("Optional action filter (comma-separated), e.g. project.redeploy,project.env.update"),
					"actor_type":      stringProperty("Optional actor type: user, webhook, system, service_account, agent"),
					"actor_user_uuid": stringProperty("Optional actor user UUID filter"),
					"category":        stringProperty("Optional category: lifecycle, settings, deployment, security, access"),
					"search":          stringProperty("Optional free-text search over summary/names"),
					"from":            stringProperty("Optional start time (RFC3339)"),
					"to":              stringProperty("Optional end time (RFC3339)"),
					"limit":           integerProperty("Optional page size (default 20)"),
					"offset":          integerProperty("Optional offset for pagination"),
				}, "project_id"),
			},
			handler: s.listProjectAuditLogsTool,
		},
		{
			tool: Tool{
				Name: "list_workspace_audit_logs",
				Description: "List historical actions across all projects in a workspace. " +
					"Use for workspace-wide activity timelines; pass project_id to narrow to one project.",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id":    stringProperty("Workspace ID or UUID (defaults to first workspace when omitted)"),
					"project_id":      stringProperty("Optional project UUID to filter within the workspace"),
					"action":          stringProperty("Optional action filter (comma-separated)"),
					"actor_type":      stringProperty("Optional actor type: user, webhook, system, service_account, agent"),
					"actor_user_uuid": stringProperty("Optional actor user UUID filter"),
					"category":        stringProperty("Optional category: lifecycle, settings, deployment, security, access"),
					"search":          stringProperty("Optional free-text search over summary/names"),
					"from":            stringProperty("Optional start time (RFC3339)"),
					"to":              stringProperty("Optional end time (RFC3339)"),
					"limit":           integerProperty("Optional page size (default 20)"),
					"offset":          integerProperty("Optional offset for pagination"),
				}),
			},
			handler: s.listWorkspaceAuditLogsTool,
		},
		{
			tool: Tool{
				Name:        "search_project_deployments",
				Description: "Search project deployments for a project by SHA, status, commit message, URL, or related values",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID, UUID, name, or slug"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override for project resolution"),
					"filter_by":    stringProperty("Optional deployment view: build or git"),
					"search":       stringProperty("Search text to match against deployment values"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}, "project_id", "search"),
			},
			handler: s.searchProjectDeploymentsTool,
		},
		{
			tool: Tool{
				Name:        "get_project_env_variables",
				Description: "Get environment variables for a project. Optional workspace_id scopes multi-workspace accounts; omit to use the unscoped project path.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("The project ID or UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID (prefer project workspace, not first listed)"),
				}, "project_id"),
			},
			handler: s.getProjectEnvVariablesTool,
		},
		{
			tool: Tool{
				Name: "update_project_env_variables",
				Description: "Update project environment variables (prefer-client). " +
					"By default merge=true so keys overlay existing envs without wiping others; " +
					"set merge=false for full replace (dashboard-style). Control plane injects PORT " +
					"from network when missing.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":    stringProperty("The project ID or UUID"),
					"env_variables": envVariablesProperty("Environment variables to set (client values win)"),
					"merge":         booleanProperty("When true (default), merge into existing envs; false = full replace"),
					"workspace_id":  stringProperty("Optional workspace ID or UUID"),
				}, "project_id", "env_variables"),
			},
			handler: s.updateProjectEnvVariablesTool,
		},
		{
			tool: Tool{
				Name: "update_project_deploy_settings",
				Description: "Update project deploy/source-control settings (prefer-client). " +
					"Only project_id is required; omit branch/repository/username/auto flags to keep " +
					"stored values. Client-provided fields always win. Triggers a settings deployment " +
					"(rebuild only if source fields change).",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":          stringProperty("The project ID or UUID"),
					"workspace_id":        stringProperty("Optional workspace ID or UUID"),
					"branch":              stringProperty("Git branch (omitted = keep current)"),
					"repository":          stringProperty("Repository name/path (omitted = keep current)"),
					"username":            stringProperty("VCS owner/username (omitted = keep current)"),
					"auto_deploy_enabled": booleanProperty("Enable auto-deploy on push (omitted = keep current)"),
					"auto_rollback":       booleanProperty("Enable auto-rollback (omitted = keep current)"),
				}, "project_id"),
			},
			handler: s.updateProjectDeploySettingsTool,
		},
		{
			tool: Tool{
				Name: "update_project_security_policy",
				Description: "Update project image-scan security policy (prefer-client partial update). " +
					"Only send fields to change; omitted thresholds keep stored values. " +
					"Explicit zeros (e.g. max_critical=0) are applied when provided.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":      stringProperty("The project ID or UUID"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID"),
					"enabled":         booleanProperty("Enable image-scan gate (omitted = keep current)"),
					"max_critical":    integerProperty("Max critical vulns allowed (omitted = keep; 0 when sent is intentional)"),
					"max_high":        integerProperty("Max high vulns allowed"),
					"max_medium":      integerProperty("Max medium vulns allowed"),
					"max_cvss_score":  numberProperty("Max CVSS score allowed"),
					"max_total_vulns": integerProperty("Max total vulns allowed"),
					"fail_on_secrets": booleanProperty("Fail when secrets are detected"),
				}, "project_id"),
			},
			handler: s.updateProjectSecurityPolicyTool,
		},
		{
			tool: Tool{
				Name:        "list_vcs_organizations",
				Description: "List linked VCS organizations or personal profiles for a provider",
				InputSchema: objectSchema(map[string]interface{}{
					"provider": stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
				}, "provider"),
			},
			handler: s.listVCSOrganizationsTool,
		},
		{
			tool: Tool{
				Name:        "list_vcs_repositories",
				Description: "List repositories for a VCS organization or personal profile",
				InputSchema: objectSchema(map[string]interface{}{
					"provider": stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
					"org_name": stringProperty("The organization or personal profile name"),
					"page":     integerProperty("Optional page number"),
				}, "provider", "org_name"),
			},
			handler: s.listVCSRepositoriesTool,
		},
		{
			tool: Tool{
				Name:        "search_vcs_repositories",
				Description: "Search repositories within a VCS organization or personal profile",
				InputSchema: objectSchema(map[string]interface{}{
					"provider":        stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
					"org_name":        stringProperty("The organization or personal profile name"),
					"repository_name": stringProperty("The repository name to search for"),
					"page":            integerProperty("Optional page number"),
				}, "provider", "org_name", "repository_name"),
			},
			handler: s.searchVCSRepositoriesTool,
		},
		{
			tool: Tool{
				Name:        "list_vcs_branches",
				Description: "List branches for a repository in a VCS provider",
				InputSchema: objectSchema(map[string]interface{}{
					"provider":      stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
					"repo_fullname": stringProperty("Repository full name such as owner/repository"),
					"visibility":    stringProperty("Optional repository visibility, such as public or private"),
					"search":        stringProperty("Optional branch name search text"),
				}, "provider", "repo_fullname"),
			},
			handler: s.listVCSBranchesTool,
		},
		{
			tool: Tool{
				Name:        "check_repository_dockerfile",
				Description: "Check whether a repository branch contains a Dockerfile",
				InputSchema: objectSchema(map[string]interface{}{
					"provider":   stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
					"owner":      stringProperty("The repository owner, namespace, or workspace"),
					"repository": stringProperty("The repository name"),
					"branch":     stringProperty("The branch name"),
				}, "provider", "owner", "repository", "branch"),
			},
			handler: s.checkRepositoryDockerfileTool,
		},
		{
			tool: Tool{
				Name:        "link_vcs_provider",
				Description: "Initiate VCS provider linking and return the authorization URL",
				InputSchema: objectSchema(map[string]interface{}{
					"provider":      stringProperty("The VCS provider: github, gitlab, bitbucket, or azuredevops"),
					"redirect_path": stringProperty("Frontend redirect path to continue the provider auth flow"),
				}, "provider", "redirect_path"),
			},
			handler: s.linkVCSProviderTool,
		},
		{
			tool: Tool{
				Name:        "deploy_project_from_image",
				Description: "Create and deploy a project from a pre-built container image",
				InputSchema: objectSchema(map[string]interface{}{
					"name":                 stringProperty("The project name"),
					"container_image":      stringProperty("The full container image reference without tag"),
					"image_tag":            stringProperty("Optional image tag, defaults to latest if omitted"),
					"external_registry_id": integerProperty("Optional external registry ID for private images"),
					"port":                 integerProperty("The container port to expose"),
					"env_variables":        envVariablesProperty("Optional environment variables to inject"),
					"replicas":             integerProperty("Optional number of replicas"),
					"vcpu":                 numberProperty("The requested vCPU allocation"),
					"memory": objectSchema(map[string]interface{}{
						"value": integerProperty("Memory amount"),
						"unit":  stringProperty("Memory unit such as MB or GB"),
					}, "value", "unit"),
					"server_id":      stringProperty("The target server ID or UUID"),
					"environment_id": stringProperty("The environment ID for the project"),
					"workspace_id":   stringProperty("The workspace ID that owns the deployment"),
					"preset":         stringProperty("Optional resource preset name"),
					"force":          booleanProperty("Create a new deployment even if an identical deploy_project_from_image call was already made. Leave unset when retrying after an error: the retry is then deduplicated and cannot create the project twice."),
				}, "name", "container_image", "port", "vcpu", "memory", "server_id", "environment_id", "workspace_id"),
			},
			handler: s.deployProjectFromImageTool,
		},
		{
			tool: Tool{
				Name:        "create_external_registry",
				Description: "Create an external container registry configuration",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("The workspace ID that owns the registry"),
					"name":         stringProperty("Registry display name"),
					"type":         stringProperty("Registry type such as dockerhub, ghcr, ecr, or custom"),
					"username":     stringProperty("Registry username"),
					"password":     stringProperty("Registry password or access token"),
					"registry_url": stringProperty("Optional registry URL for custom registries"),
					"region":       stringProperty("Optional region, used for ECR registries"),
					"account_id":   stringProperty("Optional account ID, used for ECR registries"),
				}, "workspace_id", "name", "type", "username", "password"),
			},
			handler: s.createExternalRegistryTool,
		},
		{
			tool: Tool{
				Name:        "list_external_registries",
				Description: "List external registries for a workspace (defaults to the first available workspace when workspace_id is omitted)",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}),
			},
			handler: s.listExternalRegistriesTool,
		},
		{
			tool: Tool{
				Name:        "get_external_registry",
				Description: "Get detailed information about an external registry",
				InputSchema: objectSchema(map[string]interface{}{
					"registry_id": stringProperty("The external registry UID"),
				}, "registry_id"),
			},
			handler: s.getExternalRegistryTool,
		},
		{
			tool: Tool{
				Name:        "delete_external_registry",
				Description: "Delete an external registry configuration",
				InputSchema: objectSchema(map[string]interface{}{
					"registry_id": stringProperty("The external registry UID"),
				}, "registry_id"),
			},
			handler: s.deleteExternalRegistryTool,
		},
		{
			tool: Tool{
				Name:        "list_external_registry_images",
				Description: "List Docker Hub repositories available through an external registry",
				InputSchema: objectSchema(map[string]interface{}{
					"registry_id": stringProperty("The external registry UID"),
					"page":        integerProperty("Optional page number"),
					"limit":       integerProperty("Optional page size"),
				}, "registry_id"),
			},
			handler: s.listExternalRegistryImagesTool,
		},
		{
			tool: Tool{
				Name:        "list_external_registry_tags",
				Description: "List image tags for a repository in an external registry",
				InputSchema: objectSchema(map[string]interface{}{
					"registry_id": stringProperty("The external registry UID"),
					"namespace":   stringProperty("The repository namespace or organization"),
					"repository":  stringProperty("The repository name"),
					"page":        integerProperty("Optional page number"),
					"limit":       integerProperty("Optional page size"),
				}, "registry_id", "namespace", "repository"),
			},
			handler: s.listExternalRegistryTagsTool,
		},
		{
			tool: Tool{
				Name:        "search_public_registry_images",
				Description: "Search public Docker Hub images without configuring a registry",
				InputSchema: objectSchema(map[string]interface{}{
					"query": stringProperty("The public image search query"),
					"page":  integerProperty("Optional page number"),
					"limit": integerProperty("Optional page size"),
				}, "query"),
			},
			handler: s.searchPublicRegistryImagesTool,
		},
		{
			tool: Tool{
				Name:        "list_public_registry_tags",
				Description: "List tags for a public Docker Hub image",
				InputSchema: objectSchema(map[string]interface{}{
					"namespace":  stringProperty("The image namespace or organization, use library for official images"),
					"repository": stringProperty("The repository name"),
					"page":       integerProperty("Optional page number"),
					"limit":      integerProperty("Optional page size"),
				}, "namespace", "repository"),
			},
			handler: s.listPublicRegistryTagsTool,
		},
		{
			tool: Tool{
				Name:        "list_servers",
				Description: "List all servers/clusters. Prefer this before get_server. Each item includes uuid (use as server_id) and workspace_id.",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID to scope the server list"),
				}),
			},
			handler: s.listServersTool,
		},
		{
			tool: Tool{
				Name: "get_server",
				Description: "Get detailed information about a server/cluster. " +
					"Pass server_id as the uuid from list_servers (preferred). " +
					"Also accepts exact name/slug or numeric id. " +
					"If lookup fails, call list_servers first — do not invent UUIDs.",
				InputSchema: objectSchema(map[string]interface{}{
					"server_id":    stringProperty("Server uuid from list_servers (preferred). Also accepts name, slug, numeric id, or cluster_id."),
					"cluster_id":   stringProperty("Alias for server_id (cluster uuid)"),
					"workspace_id": stringProperty("Optional workspace uuid from the same list_servers item (speeds up lookup; wrong value falls back to all workspaces)"),
				}, "server_id"),
			},
			handler: s.getServerTool,
		},
		{
			tool: Tool{
				Name:        "get_server_connection",
				Description: "Get connection information for a server. Use uuid from list_servers as server_id.",
				InputSchema: objectSchema(map[string]interface{}{
					"server_id":  stringProperty("Server uuid from list_servers (preferred). Also accepts name/slug."),
					"cluster_id": stringProperty("Alias for server_id"),
				}, "server_id"),
			},
			handler: s.getClusterConnectionTool,
		},
		{
			tool: Tool{
				Name:        "get_server_cost_allocation",
				Description: "Get compute cost allocation for a server. Use uuid from list_servers as server_id.",
				InputSchema: objectSchema(map[string]interface{}{
					"server_id":    stringProperty("Server uuid from list_servers (preferred)"),
					"cluster_id":   stringProperty("Alias for server_id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
					"aggregate":    stringProperty("Optional cost aggregation, defaults to namespace"),
					"window":       stringProperty("Optional time window such as 30d, defaults to 30d"),
					"location":     stringProperty("Optional billing location such as NGR or USA, used for nova server cost fallback"),
				}, "server_id"),
			},
			handler: s.getClusterCostAllocationTool,
		},
		{
			tool: Tool{
				Name:        "list_cloud_provider_regions",
				Description: "List available regions for a cloud provider",
				InputSchema: objectSchema(map[string]interface{}{
					"cloud_provider": stringProperty("The cloud provider, such as aws, gcp, huawei, or digital_ocean"),
				}, "cloud_provider"),
			},
			handler: s.listCloudProviderRegionsTool,
		},
		{
			tool: Tool{
				Name:        "list_cloud_provider_instance_categories",
				Description: "List instance categories for a cloud provider",
				InputSchema: objectSchema(map[string]interface{}{
					"cloud_provider": stringProperty("The cloud provider, such as aws, gcp, huawei, or digital_ocean"),
				}, "cloud_provider"),
			},
			handler: s.listCloudProviderInstanceCategoriesTool,
		},
		{
			tool: Tool{
				Name:        "list_cloud_provider_instance_types",
				Description: "List instance types for a cloud provider and class",
				InputSchema: objectSchema(map[string]interface{}{
					"cloud_provider": stringProperty("The cloud provider, such as aws, gcp, huawei, or digital_ocean"),
					"instance_class": stringProperty("The instance class, such as Basic or General purpose"),
					"region":         stringProperty("The provider region code"),
				}, "cloud_provider", "instance_class", "region"),
			},
			handler: s.listCloudProviderInstanceTypesTool,
		},
		{
			tool: Tool{
				Name:        "list_cloud_provider_server_templates",
				Description: "List recommended server templates for a cloud provider",
				InputSchema: objectSchema(map[string]interface{}{
					"cloud_provider": stringProperty("The cloud provider, such as aws, gcp, huawei, or digital_ocean"),
				}, "cloud_provider"),
			},
			handler: s.listCloudProviderServerTemplatesTool,
		},
		{
			tool: Tool{
				Name:        "list_environments",
				Description: "List environments. By default environments on deleted/unavailable servers are filtered out; pass include_stale=true to keep them.",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id":  stringProperty("Optional workspace ID or UUID filter"),
					"include_stale": booleanProperty("When true, include environments whose server no longer exists (default false)"),
				}),
			},
			handler: s.listEnvironmentsTool,
		},
		{
			tool: Tool{
				Name:        "get_environment",
				Description: "Get detailed information about an environment",
				InputSchema: objectSchema(map[string]interface{}{
					"environment_id": stringProperty("The environment ID or UUID"),
				}, "environment_id"),
			},
			handler: s.getEnvironmentTool,
		},
		{
			tool: Tool{
				Name:        "create_environment",
				Description: "Create a new environment on a server/cluster. Requires name, workspace, and cluster_uuid (server_id alias). env_variables may be omitted and defaults to a placeholder so API validation passes.",
				InputSchema: objectSchema(map[string]interface{}{
					"name":          stringProperty("Environment name"),
					"workspace_id":  stringProperty("Workspace ID or UUID that owns the environment"),
					"cluster_uuid":  stringProperty("Server/cluster UUID to create the environment on (required by API)"),
					"server_id":     stringProperty("Legacy alias for cluster_uuid"),
					"env_variables": envVariablesProperty("Optional env vars; when omitted a non-secret PLACEHOLDER=1 is sent so the API accepts the create"),
				}, "name", "workspace_id"),
			},
			handler: s.createEnvironmentTool,
		},
		{
			tool: Tool{
				Name: "update_environment",
				Description: "Update an environment name. Note: the control plane currently disables " +
					"PUT /environment/:uuid/update — this tool returns a clear unsupported error until re-enabled.",
				InputSchema: objectSchema(map[string]interface{}{
					"environment_id": stringProperty("The environment ID or UUID"),
					"name":           stringProperty("Updated environment name"),
				}, "environment_id"),
			},
			handler: s.updateEnvironmentTool,
		},
		{
			tool: Tool{
				Name:        "delete_environment",
				Description: "Delete an environment",
				InputSchema: objectSchema(map[string]interface{}{
					"environment_id": stringProperty("The environment ID or UUID"),
				}, "environment_id"),
			},
			handler: s.deleteEnvironmentTool,
		},
		{
			tool: Tool{
				Name:        "set_environment_variables",
				Description: "Set environment variables for an environment",
				InputSchema: objectSchema(map[string]interface{}{
					"environment_id": stringProperty("The environment ID or UUID"),
					"env_variables":  envVariablesProperty("Environment variables to set"),
				}, "environment_id", "env_variables"),
			},
			handler: s.setEnvironmentVariablesTool,
		},
		{
			tool: Tool{
				Name:        "list_teams",
				Description: "List all teams",
				InputSchema: emptySchema(),
			},
			handler: s.listTeamsTool,
		},
		{
			tool: Tool{
				Name:        "create_team",
				Description: "Create a new team",
				InputSchema: objectSchema(map[string]interface{}{
					"name":        stringProperty("The team name"),
					"description": stringProperty("Optional team description"),
				}, "name"),
			},
			handler: s.createTeamTool,
		},
		{
			tool: Tool{
				Name:        "update_team",
				Description: "Update a team",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id":     stringProperty("The team ID or UUID"),
					"name":        stringProperty("Updated team name"),
					"description": stringProperty("Updated team description"),
				}, "team_id"),
			},
			handler: s.updateTeamTool,
		},
		{
			tool: Tool{
				Name:        "get_team",
				Description: "Get detailed information about a team",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id": stringProperty("The team ID or UUID"),
				}, "team_id"),
			},
			handler: s.getTeamTool,
		},
		{
			tool: Tool{
				Name:        "invite_team_member",
				Description: "Invite a member to a team",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id":     stringProperty("The team ID or UUID"),
					"email":       stringProperty("The email address to invite"),
					"role":        stringProperty("Optional team role"),
					"permissions": stringArrayProperty("Optional team permissions"),
				}, "team_id", "email"),
			},
			handler: s.inviteTeamMemberTool,
		},
		{
			tool: Tool{
				Name: "list_team_members",
				Description: "List members of a team (via GET /team/fetch/:uuid). " +
					"Use the returned member user UUID (not email) for remove_team_member / update_team_member_role.",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id": stringProperty("The team ID or UUID"),
				}, "team_id"),
			},
			handler: s.listTeamMembersTool,
		},
		{
			tool: Tool{
				Name: "remove_team_member",
				Description: "Remove a member from a team. member_id must be the member's user UUID " +
					"(from list_team_members / get_team), not an email address.",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id":   stringProperty("The team ID or UUID"),
					"member_id": stringProperty("Member user UUID (not email)"),
				}, "team_id", "member_id"),
			},
			handler: s.removeTeamMemberTool,
		},
		{
			tool: Tool{
				Name: "update_team_member_role",
				Description: "Update a team member role. member_id must be the member's user UUID " +
					"(from list_team_members / get_team), not an email address.",
				InputSchema: objectSchema(map[string]interface{}{
					"team_id":     stringProperty("The team ID or UUID"),
					"member_id":   stringProperty("Member user UUID (not email)"),
					"role":        stringProperty("New role (e.g. admin, member)"),
					"permissions": stringArrayProperty("Optional updated permissions"),
				}, "team_id", "member_id", "role"),
			},
			handler: s.updateTeamMemberRoleTool,
		},
		{
			tool: Tool{
				Name:        "list_workspaces",
				Description: "List all workspaces",
				InputSchema: emptySchema(),
			},
			handler: s.listWorkspacesTool,
		},
		{
			tool: Tool{
				Name:        "create_workspace",
				Description: "Create a new workspace. Name must be 5-25 letters only (API: min=5,max=25,alpha). Unpaid Nova usage can block create with 402.",
				InputSchema: objectSchema(map[string]interface{}{
					"name":        stringProperty("Workspace name (5-25 alphabetic characters)"),
					"description": stringProperty("Optional workspace description"),
					"team_id":     stringProperty("Optional team ID to associate with the workspace"),
				}, "name"),
			},
			handler: s.createWorkspaceTool,
		},
		{
			tool: Tool{
				Name:        "update_workspace",
				Description: "Update a workspace",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("The workspace ID or UUID"),
					"name":         stringProperty("Updated workspace name"),
					"description":  stringProperty("Updated workspace description"),
				}, "workspace_id"),
			},
			handler: s.updateWorkspaceTool,
		},
		{
			tool: Tool{
				Name:        "get_workspace",
				Description: "Get detailed information about a workspace",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("The workspace ID or UUID"),
				}, "workspace_id"),
			},
			handler: s.getWorkspaceTool,
		},
		{
			tool: Tool{
				Name:        "delete_workspace",
				Description: "Delete a workspace",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("The workspace ID or UUID"),
				}, "workspace_id"),
			},
			handler: s.deleteWorkspaceTool,
		},
		{
			tool: Tool{
				Name:        "set_workspace_billing_email",
				Description: "Set the billing email for a workspace",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("The workspace ID or UUID"),
					"email":        stringProperty("The billing email address"),
				}, "workspace_id", "email"),
			},
			handler: s.setWorkspaceBillingEmailTool,
		},
		{
			tool: Tool{
				Name:        "get_current_user",
				Description: "Get the current user profile",
				InputSchema: emptySchema(),
			},
			handler: s.getCurrentUserTool,
		},
		{
			tool: Tool{
				Name:        "list_addons",
				Description: "List available add-ons with optional search and filters",
				InputSchema: objectSchema(map[string]interface{}{
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
					"category":     stringProperty("Optional add-on category filter"),
					"search":       stringProperty("Optional add-on search text"),
					"featured":     booleanProperty("Optional featured add-on filter"),
					"workspace_id": stringProperty("Optional workspace ID or UUID to scope results"),
				}),
			},
			handler: s.listAddOnsTool,
		},
		{
			tool: Tool{
				Name: "search_addons",
				Description: "Search marketplace add-ons by text query (required). " +
					"To browse all add-ons without a query, use list_addons instead.",
				InputSchema: objectSchema(map[string]interface{}{
					"search":       stringProperty("Required search query text (e.g. redis, postgres). For unfiltered browse use list_addons."),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
					"category":     stringProperty("Optional add-on category filter"),
					"featured":     booleanProperty("Optional featured add-on filter"),
					"workspace_id": stringProperty("Optional workspace ID or UUID to scope results"),
				}, "search"),
			},
			handler: s.searchAddOnsTool,
		},
		{
			tool: Tool{
				Name:        "get_addon",
				Description: "Get detailed information about an add-on",
				InputSchema: objectSchema(map[string]interface{}{
					"addon_id": stringProperty("The add-on ID or UUID"),
				}, "addon_id"),
			},
			handler: s.getAddOnTool,
		},
		{
			tool: Tool{
				Name: "deploy_addon",
				Description: "Deploy a marketplace add-on (prefer-client: only addon_id + server_id required; " +
					"control plane fills Config from catalog, environment from cluster defaults when omitted). " +
					"Optional config overlays catalog defaults without wiping them.",
				InputSchema: objectSchema(map[string]interface{}{
					"addon_id":       stringProperty("The add-on marketplace UID to deploy"),
					"server_id":      stringProperty("Cluster/server UUID to deploy onto"),
					"workspace_id":   stringProperty("Optional workspace UUID; defaults to the first available workspace"),
					"environment_id": stringProperty("Optional environment UUID; defaults to first env on the cluster"),
					"project_id":     stringProperty("Optional project ID (placement hint)"),
					"tag":            stringProperty("Optional version/tag override"),
					"config":         objectProperty("Optional partial deployment configuration (merged over catalog)", true),
				}, "addon_id", "server_id"),
			},
			handler: s.deployAddOnTool,
		},
		{
			tool: Tool{
				Name:        "list_addon_deployments",
				Description: "List add-on deployments",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID to scope deployments; defaults to the first available workspace"),
				}),
			},
			handler: s.listAddOnDeploymentsTool,
		},
		{
			tool: Tool{
				Name:        "get_addon_deployment",
				Description: "Get detailed information about an add-on deployment (resolved from workspace deployments overview)",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
					"workspace_id":  stringProperty("Workspace ID or UUID (required for multi-workspace accounts)"),
				}, "deployment_id"),
			},
			handler: s.getAddOnDeploymentTool,
		},
		{
			tool: Tool{
				Name:        "get_addon_deployment_session",
				Description: "Get an add-on deployment session. Requires workspace_id (API middleware needs workspace query).",
				InputSchema: objectSchema(map[string]interface{}{
					"session_id":   stringProperty("The deployment session ID"),
					"workspace_id": stringProperty("Workspace ID or UUID (required by API)"),
				}, "session_id"),
			},
			handler: s.getAddOnDeploymentSessionTool,
		},
		{
			tool: Tool{
				Name:        "view_addon_deployment_configs",
				Description: "View configuration for an add-on deployment. Requires workspace_id (API middleware needs workspace query).",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
					"workspace_id":  stringProperty("Workspace ID or UUID (required by API)"),
				}, "deployment_id"),
			},
			handler: s.viewAddOnDeploymentConfigsTool,
		},
		{
			tool: Tool{
				Name: "restart_addon_deployment",
				Description: "Restart a deployed add-on by rolling its pods. Does not rebuild or change configuration. " +
					"Requires write access. Fails if the add-on is currently deploying.",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
					"workspace_id":  stringProperty("Workspace ID or UUID (required for multi-workspace accounts)"),
				}, "deployment_id"),
			},
			handler: s.restartAddOnDeploymentTool,
		},
		{
			tool: Tool{
				Name: "add_addon_domain",
				Description: "Add a custom domain to an add-on deployment. The controller requires " +
					"network_uuid or network_port so the domain attaches to a specific network target " +
					"(e.g. Redis 6379). Prefer network_uuid from the add-on's existingNetworkPorts.",
				InputSchema: objectSchema(map[string]interface{}{
					"addon_id":     stringProperty("The add-on deployment ID or UUID"),
					"domain":       stringProperty("The custom domain to attach"),
					"network_uuid": stringProperty("Optional network UUID from the add-on's existingNetworkPorts"),
					"network_port": integerProperty("Optional network port (used when network_uuid is omitted; e.g. 6379 for Redis)"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "addon_id", "domain"),
			},
			handler: s.addAddOnDomainTool,
		},
		{
			tool: Tool{
				Name:        "list_addon_categories",
				Description: "List add-on categories",
				InputSchema: emptySchema(),
			},
			handler: s.listAddOnCategoriesTool,
		},
		{
			tool: Tool{
				Name:        "get_my_addon_submissions",
				Description: "List the current user's add-on submissions",
				InputSchema: emptySchema(),
			},
			handler: s.getMyAddOnSubmissionsTool,
		},
		{
			tool: Tool{
				Name:        "list_addon_backups",
				Description: "List backup snapshots for an add-on deployment",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
				}, "deployment_id"),
			},
			handler: s.listAddonBackupsTool,
		},
		{
			tool: Tool{
				Name:        "start_addon_backup_export",
				Description: "Start an async export of an add-on backup snapshot",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
					"snapshot_id":   stringProperty("The backup snapshot ID to export"),
					"path":          stringProperty("Optional snapshot path to export"),
					"format":        stringProperty("Optional export format: auto, sql, rdb, or archive"),
				}, "deployment_id", "snapshot_id"),
			},
			handler: s.startAddonBackupExportTool,
		},
		{
			tool: Tool{
				Name:        "get_addon_backup_export",
				Description: "Get status for an add-on backup export job",
				InputSchema: objectSchema(map[string]interface{}{
					"deployment_id": stringProperty("The add-on deployment ID or UUID"),
					"export_id":     stringProperty("The backup export job ID"),
				}, "deployment_id", "export_id"),
			},
			handler: s.getAddonBackupExportTool,
		},
		{
			tool: Tool{
				Name:        "list_volumes",
				Description: "List workspace volumes with optional status and cluster filters",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"status":       stringProperty("Optional volume status filter (e.g. mounted, unattached)"),
					"cluster_uuid": stringProperty("Optional cluster/server UUID filter"),
					"limit":        integerProperty("Optional page size"),
					"offset":       integerProperty("Optional page offset"),
				}),
			},
			handler: s.listVolumesTool,
		},
		{
			tool: Tool{
				Name:        "get_volume",
				Description: "Get detailed information about a workspace volume",
				InputSchema: objectSchema(map[string]interface{}{
					"volume_uuid":  stringProperty("The volume UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "volume_uuid"),
			},
			handler: s.getVolumeTool,
		},
		{
			tool: Tool{
				Name:        "remount_volume",
				Description: "Remount an unattached volume onto a project or add-on",
				InputSchema: objectSchema(map[string]interface{}{
					"volume_uuid":  stringProperty("The volume UUID to remount"),
					"target_type":  stringProperty("Remount target type: project or addon"),
					"target_uuid":  stringProperty("The project or add-on UUID to mount onto"),
					"mount_path":   stringProperty("Optional mount path inside the target"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "volume_uuid", "target_type", "target_uuid"),
			},
			handler: s.remountVolumeTool,
		},
		{
			tool: Tool{
				Name:        "delete_volume",
				Description: "Permanently delete a workspace volume",
				InputSchema: objectSchema(map[string]interface{}{
					"volume_uuid":  stringProperty("The volume UUID to delete"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "volume_uuid"),
			},
			handler: s.deleteVolumeTool,
		},
		{
			tool: Tool{
				Name:        "export_volume",
				Description: "Start an async export of a workspace volume",
				InputSchema: objectSchema(map[string]interface{}{
					"volume_uuid":  stringProperty("The volume UUID to export"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "volume_uuid"),
			},
			handler: s.exportVolumeTool,
		},
		{
			tool: Tool{
				Name:        "get_volume_export",
				Description: "Get status for a workspace volume export job",
				InputSchema: objectSchema(map[string]interface{}{
					"volume_uuid":  stringProperty("The volume UUID whose export status to fetch"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "volume_uuid"),
			},
			handler: s.getVolumeExportTool,
		},
		{
			tool: Tool{
				Name:        "list_sandboxes",
				Description: "List Rexec sandboxes for a workspace via the PipeOps BFF (not raw Rexec). Prefer a real workspace_id from list_workspaces.",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}),
			},
			handler: s.listSandboxesTool,
		},
		{
			tool: Tool{
				Name:        "get_sandbox",
				Description: "Get one sandbox by id",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.getSandboxTool,
		},
		{
			tool: Tool{
				Name:        "create_sandbox",
				Description: "Create a sandbox (PipeOps BFF → Rexec). Empty name/image use server defaults.",
				InputSchema: objectSchema(map[string]interface{}{
					"name":         stringProperty("Sandbox name"),
					"image":        stringProperty("Container image (e.g. ubuntu)"),
					"role":         stringProperty("Role/profile (e.g. standard)"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.createSandboxTool,
		},
		{
			tool: Tool{
				Name:        "start_sandbox",
				Description: "Start a stopped sandbox",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.startSandboxTool,
		},
		{
			tool: Tool{
				Name:        "stop_sandbox",
				Description: "Stop a running sandbox",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.stopSandboxTool,
		},
		{
			tool: Tool{
				Name:        "restart_sandbox",
				Description: "Restart a sandbox (stop then start)",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.restartSandboxTool,
		},
		{
			tool: Tool{
				Name:        "delete_sandbox",
				Description: "Delete a sandbox permanently",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.deleteSandboxTool,
		},
		{
			tool: Tool{
				Name:        "create_sandbox_session",
				Description: "Create a short-lived terminal/session grant for a sandbox (token is sensitive — do not log)",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.createSandboxSessionTool,
		},
		{
			tool: Tool{
				Name: "exec_in_sandbox",
				Description: "Run a non-interactive shell command inside a running sandbox via the PipeOps BFF (no terminal session needed). " +
					"Returns stdout, stderr, combined output, and exit_code. Sandbox must be running. Prefer short commands; default timeout 60s (max 300s).",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":      stringProperty("Sandbox / container id"),
					"command":         stringProperty("Shell command to run (e.g. 'ls -la /home')"),
					"workdir":         stringProperty("Optional working directory inside the sandbox"),
					"timeout_seconds": numberProperty("Optional timeout in seconds (default 60, max 300)"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id", "command"),
			},
			handler: s.execInSandboxTool,
		},
		{
			tool: Tool{
				Name:        "list_sandbox_files",
				Description: "List files/directories inside a running sandbox. Default path is /home/user. Use before read_sandbox_file.",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"path":         stringProperty("Directory path inside the sandbox (default /home/user)"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id"),
			},
			handler: s.listSandboxFilesTool,
		},
		{
			tool: Tool{
				Name: "read_sandbox_file",
				Description: "Read a file from a running sandbox. Returns content as UTF-8 text or base64 (see encoding field). " +
					"Size is capped (~2 MiB); truncated=true if truncated. Prefer list_sandbox_files first for paths.",
				InputSchema: objectSchema(map[string]interface{}{
					"sandbox_id":   stringProperty("Sandbox / container id"),
					"path":         stringProperty("Absolute file path inside the sandbox (e.g. /home/user/app.go)"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "sandbox_id", "path"),
			},
			handler: s.readSandboxFileTool,
		},
		{
			tool: Tool{
				Name:        "get_sandbox_usage",
				Description: "Daily sandbox usage rollups for a workspace (from/to as YYYY-MM-DD)",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
					"from":         stringProperty("Start day YYYY-MM-DD"),
					"to":           stringProperty("End day YYYY-MM-DD"),
				}),
			},
			handler: s.getSandboxUsageTool,
		},
		{
			tool: Tool{
				Name:        "get_billing_info",
				Description: "Get current billing balance and subscription information for the account",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.getBillingInfoTool,
		},
		{
			tool: Tool{
				Name:        "list_billing_plans",
				Description: "List available billing plans (priced by location; defaults to US)",
				InputSchema: objectSchema(map[string]interface{}{
					"location": stringProperty("Optional ISO country code for pricing (default US)"),
				}),
			},
			handler: s.listBillingPlansTool,
		},
		{
			tool: Tool{
				Name:        "subscribe_to_plan",
				Description: "Subscribe the current account to a billing plan",
				InputSchema: objectSchema(map[string]interface{}{
					"plan_id": stringProperty("The billing plan ID or UUID"),
				}, "plan_id"),
			},
			handler: s.subscribeToPlanTool,
		},
		{
			tool: Tool{
				Name:        "cancel_subscription",
				Description: "Cancel a billing subscription",
				InputSchema: objectSchema(map[string]interface{}{
					"subscription_id": stringProperty("The subscription ID or UUID"),
				}, "subscription_id"),
			},
			handler: s.cancelSubscriptionTool,
		},
		{
			tool: Tool{
				Name:        "add_billing_card",
				Description: "Add a billing card using a payment provider token",
				InputSchema: objectSchema(map[string]interface{}{
					"token": stringProperty("The payment provider token for the card"),
				}, "token"),
			},
			handler: s.addBillingCardTool,
		},
		{
			tool: Tool{
				Name:        "delete_billing_card",
				Description: "Delete a billing card",
				InputSchema: objectSchema(map[string]interface{}{
					"card_id": stringProperty("The billing card ID or UUID"),
				}, "card_id"),
			},
			handler: s.deleteBillingCardTool,
		},
		{
			tool: Tool{
				Name:        "create_workspace_checkout",
				Description: "Create workspace billing or checkout configuration",
				InputSchema: emptySchema(),
			},
			handler: s.createWorkspaceCheckoutTool,
		},
		{
			tool: Tool{
				Name:        "start_trial",
				Description: "Start a billing trial for a plan",
				InputSchema: objectSchema(map[string]interface{}{
					"plan_id": stringProperty("The billing plan ID or UUID"),
				}, "plan_id"),
			},
			handler: s.startTrialTool,
		},
		{
			tool: Tool{
				Name:        "get_billing_portal_url",
				Description: "Get the billing portal URL",
				InputSchema: emptySchema(),
			},
			handler: s.getBillingPortalURLTool,
		},
		{
			tool: Tool{
				Name:        "get_balance",
				Description: "Get the current account balance",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.getBalanceTool,
		},
		{
			tool: Tool{
				Name:        "list_workspace_cards",
				Description: "List billing cards for the current workspace",
				InputSchema: emptySchema(),
			},
			handler: s.listWorkspaceCardsTool,
		},
		{
			tool: Tool{
				Name:        "get_active_card",
				Description: "Get the active billing card for the current workspace",
				InputSchema: emptySchema(),
			},
			handler: s.getActiveCardTool,
		},
		{
			tool: Tool{
				Name:        "list_subscriptions",
				Description: "List billing subscriptions",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.listSubscriptionsTool,
		},
		{
			tool: Tool{
				Name:        "get_subscription",
				Description: "Get detailed information about a subscription",
				InputSchema: objectSchema(map[string]interface{}{
					"subscription_id": stringProperty("The subscription ID or UUID"),
				}, "subscription_id"),
			},
			handler: s.getSubscriptionTool,
		},
		{
			tool: Tool{
				Name:        "list_invoices",
				Description: "List billing invoices",
				InputSchema: emptySchema(),
			},
			handler: s.listInvoicesTool,
		},
		{
			tool: Tool{
				Name:        "list_gitops_applications",
				Description: "List GitOps application configurations for a workspace (pass workspace_id; required by the API)",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Workspace ID or UUID (required for multi-workspace accounts)"),
					"page":         integerProperty("Optional page number"),
					"limit":        integerProperty("Optional page size"),
				}),
			},
			handler: s.listGitOpsApplicationsTool,
		},
		{
			tool: Tool{
				Name:        "get_gitops_application",
				Description: "Get a GitOps application configuration by UUID. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "application_uuid"),
			},
			handler: s.getGitOpsApplicationTool,
		},
		{
			tool: Tool{
				Name:        "create_gitops_application",
				Description: "Create a GitOps application configuration. Requires workspace_id (API scopes by workspace_uuid).",
				InputSchema: objectSchema(map[string]interface{}{
					"name":                  stringProperty("GitOps application name"),
					"repo_url":              stringProperty("Git repository URL"),
					"workspace_id":          stringProperty("Workspace ID or UUID (required)"),
					"project_id":            integerProperty("Optional project ID to bind"),
					"environment_id":        integerProperty("Optional environment ID to bind"),
					"branch":                stringProperty("Optional git branch"),
					"path":                  stringProperty("Optional path within the repository"),
					"target_revision":       stringProperty("Optional target revision (branch, tag, or commit)"),
					"manifest_type":         stringProperty("Optional manifest type: pipeops or kubernetes"),
					"health_check_enabled":  booleanProperty("Optional health check enable flag"),
					"health_check_interval": integerProperty("Optional health check interval in seconds"),
					"auto_sync_prune":       booleanProperty("Optional automated sync prune setting"),
					"auto_sync_self_heal":   booleanProperty("Optional automated sync self-heal setting"),
					"auto_sync_allow_empty": booleanProperty("Optional automated sync allow-empty setting"),
				}, "name", "repo_url"),
			},
			handler: s.createGitOpsApplicationTool,
		},
		{
			tool: Tool{
				Name:        "update_gitops_application",
				Description: "Update a GitOps application configuration. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid":      stringProperty("The GitOps application UUID"),
					"workspace_id":          stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"name":                  stringProperty("Updated application name"),
					"branch":                stringProperty("Updated git branch"),
					"path":                  stringProperty("Updated path within the repository"),
					"target_revision":       stringProperty("Updated target revision"),
					"health_check_enabled":  booleanProperty("Updated health check enable flag"),
					"health_check_interval": integerProperty("Updated health check interval in seconds"),
					"auto_sync_prune":       booleanProperty("Updated automated sync prune setting"),
					"auto_sync_self_heal":   booleanProperty("Updated automated sync self-heal setting"),
					"auto_sync_allow_empty": booleanProperty("Updated automated sync allow-empty setting"),
				}, "application_uuid"),
			},
			handler: s.updateGitOpsApplicationTool,
		},
		{
			tool: Tool{
				Name:        "delete_gitops_application",
				Description: "Delete a GitOps application configuration. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID to delete"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "application_uuid"),
			},
			handler: s.deleteGitOpsApplicationTool,
		},
		{
			tool: Tool{
				Name:        "sync_gitops_application",
				Description: "Trigger a manual sync for a GitOps application. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"revision":         stringProperty("Optional revision to sync"),
					"prune":            booleanProperty("Whether to prune resources during sync"),
					"dry_run":          booleanProperty("Whether to perform a dry-run sync"),
				}, "application_uuid"),
			},
			handler: s.syncGitOpsApplicationTool,
		},
		{
			tool: Tool{
				Name:        "get_gitops_sync_status",
				Description: "Get the current sync and health status for a GitOps application. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "application_uuid"),
			},
			handler: s.getGitOpsSyncStatusTool,
		},
		{
			tool: Tool{
				Name:        "get_gitops_diff",
				Description: "Get the git vs live-state diff for a GitOps application. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "application_uuid"),
			},
			handler: s.getGitOpsDiffTool,
		},
		{
			tool: Tool{
				Name:        "get_gitops_history",
				Description: "Get paginated sync history for a GitOps application. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"application_uuid": stringProperty("The GitOps application UUID"),
					"workspace_id":     stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"page":             integerProperty("Optional page number"),
					"limit":            integerProperty("Optional page size"),
				}, "application_uuid"),
			},
			handler: s.getGitOpsHistoryTool,
		},
		{
			tool: Tool{
				Name:        "list_project_groups",
				Description: "List project groups (unified project plane) for a workspace",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"limit":        integerProperty("Optional page size"),
					"offset":       integerProperty("Optional page offset"),
				}),
			},
			handler: s.listProjectGroupsTool,
		},
		{
			tool: Tool{
				Name:        "get_project_group",
				Description: "Get a project group by UUID",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("The project group UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.getProjectGroupTool,
		},
		{
			tool: Tool{
				Name:        "create_project_group",
				Description: "Create an empty project group",
				InputSchema: objectSchema(map[string]interface{}{
					"name":                     stringProperty("Project group name"),
					"default_cluster_uuid":     stringProperty("Optional default cluster UUID"),
					"default_environment_uuid": stringProperty("Optional default environment UUID"),
					"workspace_id":             stringProperty("Optional workspace ID or UUID override"),
				}, "name"),
			},
			handler: s.createProjectGroupTool,
		},
		{
			tool: Tool{
				Name:        "update_project_group",
				Description: "Update project group metadata",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":               stringProperty("The project group UUID"),
					"name":                     stringProperty("Updated project group name"),
					"default_cluster_uuid":     stringProperty("Updated default cluster UUID"),
					"default_environment_uuid": stringProperty("Updated default environment UUID"),
					"workspace_id":             stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.updateProjectGroupTool,
		},
		{
			tool: Tool{
				Name:        "delete_project_group",
				Description: "Delete a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("The project group UUID to delete"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.deleteProjectGroupTool,
		},
		{
			tool: Tool{
				Name:        "attach_project_group_member",
				Description: "Attach a project or add-on deployment member to a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":      stringProperty("The project group UUID"),
					"member_type":     stringProperty("Member type: project or addon_deployment"),
					"member_uuid":     stringProperty("The member project or add-on deployment UUID"),
					"include_session": booleanProperty("Optional flag to include the member session"),
					"move":            booleanProperty("Whether to move the member from another group if already attached"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid", "member_type", "member_uuid"),
			},
			handler: s.attachProjectGroupMemberTool,
		},
		{
			tool: Tool{
				Name:        "detach_project_group_member",
				Description: "Detach a member from a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":      stringProperty("The project group UUID"),
					"member_type":     stringProperty("Member type: project or addon_deployment"),
					"member_uuid":     stringProperty("The member project or add-on deployment UUID"),
					"include_session": booleanProperty("Optional flag to include the member session when detaching"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid", "member_type", "member_uuid"),
			},
			handler: s.detachProjectGroupMemberTool,
		},
		{
			tool: Tool{
				Name:        "get_project_group_topology",
				Description: "Get the topology plane for a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("The project group UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.getProjectGroupTopologyTool,
		},
		{
			tool: Tool{
				Name:        "get_project_group_shared_env",
				Description: "Get shared environment variables for a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("The project group UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.getProjectGroupSharedEnvTool,
		},
		{
			tool: Tool{
				Name:        "put_project_group_shared_env",
				Description: "Replace shared environment variables for a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":      stringProperty("The project group UUID"),
					"variables":       envVariablesProperty("Shared environment variables to set"),
					"inject":          booleanProperty("Whether to inject variables into members after upsert"),
					"overwrite":       booleanProperty("Whether to overwrite existing member env values on inject"),
					"redeploy":        booleanProperty("Whether to redeploy apps after inject"),
					"keep_references": booleanProperty("Whether to keep existing env references"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid", "variables"),
			},
			handler: s.putProjectGroupSharedEnvTool,
		},
		{
			tool: Tool{
				Name:        "inject_project_group_shared_env",
				Description: "Inject stored project-group shared env into member services",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":      stringProperty("The project group UUID"),
					"overwrite":       booleanProperty("Whether to overwrite existing member env values"),
					"redeploy":        booleanProperty("Whether to redeploy apps after inject"),
					"member_uuids":    stringArrayProperty("Optional subset of member UUIDs to inject into"),
					"keep_references": booleanProperty("Whether to keep existing env references"),
					"workspace_id":    stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.injectProjectGroupSharedEnvTool,
		},
		{
			tool: Tool{
				Name:        "connect_project_group_services",
				Description: "Wire provider connection environment variables into a consumer project in a group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":    stringProperty("The project group UUID"),
					"consumer_type": stringProperty("Consumer type (typically project)"),
					"consumer_uuid": stringProperty("Consumer project UUID"),
					"provider_type": stringProperty("Provider type (typically addon_deployment)"),
					"provider_uuid": stringProperty("Provider add-on deployment UUID"),
					"overwrite":     booleanProperty("Whether to overwrite existing consumer env values"),
					"variable_set":  stringProperty("Optional variable set name"),
					"workspace_id":  stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid", "consumer_type", "consumer_uuid", "provider_type", "provider_uuid"),
			},
			handler: s.connectProjectGroupServicesTool,
		},
		{
			tool: Tool{
				Name:        "redeploy_project_group_apps",
				Description: "Queue redeploys for application (project) members in a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("The project group UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "group_uuid"),
			},
			handler: s.redeployProjectGroupAppsTool,
		},
		{
			tool: Tool{
				Name:        "resolve_project_group_member",
				Description: "Resolve which project group a service member belongs to",
				InputSchema: objectSchema(map[string]interface{}{
					"member_type":  stringProperty("Member type: project or addon_deployment"),
					"member_uuid":  stringProperty("The member project or add-on deployment UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "member_type", "member_uuid"),
			},
			handler: s.resolveProjectGroupMemberTool,
		},
		{
			tool: Tool{
				Name:        "list_project_group_candidates",
				Description: "List projects and add-ons that can be attached to a project group",
				InputSchema: objectSchema(map[string]interface{}{
					"group_uuid":   stringProperty("Optional target project group UUID for in-group flags"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.listProjectGroupCandidatesTool,
		},
		{
			tool: Tool{
				Name:        "list_service_account_tokens",
				Description: "List service account tokens",
				InputSchema: objectSchema(map[string]interface{}{
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}),
			},
			handler: s.listServiceAccountTokensTool,
		},
		{
			tool: Tool{
				Name:        "get_service_account_token",
				Description: "Get detailed information about a service account token. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"token_id":     stringProperty("The service account token ID or UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "token_id"),
			},
			handler: s.getServiceAccountTokenTool,
		},
		{
			tool: Tool{
				Name:        "create_service_account_token",
				Description: "Create a new service account token. Requires workspace_id (controller binds tokens to a workspace).",
				InputSchema: objectSchema(map[string]interface{}{
					"name":         stringProperty("The service account token name"),
					"workspace_id": stringProperty("Workspace ID or UUID (required)"),
					"description":  stringProperty("Optional service account token description"),
					"permissions":  stringArrayProperty("Optional permissions for the token"),
					"expires_at":   stringProperty("Optional token expiration timestamp"),
					"preset":       stringProperty("Optional preset: agent, ci, platform, mcp, sdk, sandbox, readonly"),
				}, "name"),
			},
			handler: s.createServiceAccountTokenTool,
		},
		{
			tool: Tool{
				Name:        "update_service_account_token",
				Description: "Update a service account token. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"token_id":     stringProperty("The service account token ID or UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
					"name":         stringProperty("Updated service account token name"),
					"description":  stringProperty("Updated service account token description"),
					"permissions":  stringArrayProperty("Updated permissions for the token"),
					"is_active":    booleanProperty("Whether the token should remain active"),
				}, "token_id"),
			},
			handler: s.updateServiceAccountTokenTool,
		},
		{
			tool: Tool{
				Name:        "revoke_service_account_token",
				Description: "Revoke a service account token. Requires workspace scope (defaults to first workspace when workspace_id is omitted).",
				InputSchema: objectSchema(map[string]interface{}{
					"token_id":     stringProperty("The service account token ID or UUID"),
					"workspace_id": stringProperty("Optional workspace ID or UUID; defaults to the first available workspace"),
				}, "token_id"),
			},
			handler: s.revokeServiceAccountTokenTool,
		},
		// AI PR review — console "Fix with Ora" / open fix PR flow.
		{
			tool: Tool{
				Name: "get_ai_review",
				Description: "Get a single PipeOps AI code review by UUID, including summary, findings, " +
					"actions (fix_with_ora / create_fix_pr), and redacted diff when still retained. " +
					"Use before applying fixes or calling create_ai_review_fix_pr.",
				InputSchema: objectSchema(map[string]interface{}{
					"review_uuid":  stringProperty("AI review UUID from the console or list_ai_reviews"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "review_uuid"),
			},
			handler: s.getAIReviewTool,
		},
		{
			tool: Tool{
				Name: "list_ai_reviews",
				Description: "List recent AI code reviews for a project (newest first). " +
					"Returns status, PR number, finding_count, and review UUIDs for get_ai_review.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":   stringProperty("Project ID, UUID, name, or slug"),
					"limit":        integerProperty("Optional max reviews (default 50, max 100)"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "project_id"),
			},
			handler: s.listAIReviewsTool,
		},
		{
			tool: Tool{
				Name: "create_ai_review_fix_pr",
				Description: "Apply AI review findings and open or CONTINUE a GitHub fix PR as PipeOps[bot] " +
					"(targets the PR source branch). IDEMPOTENT: if a job is already running, returns that job; " +
					"if all findings were already applied on a clean tip, returns existing pr_url (already_exists=true). " +
					"If a prior bot branch tip is heavily poisoned, the controller starts a FRESH branch instead of stacking. " +
					"By default WAITS (~5m) and returns pr_url; while waiting, poll data includes progress steps " +
					"(resolve/branch/patch/pr). Prefer get_ai_review fix_status first.",
				InputSchema: objectSchema(map[string]interface{}{
					"project_id":  stringProperty("Project ID, UUID, name, or slug"),
					"review_uuid": stringProperty("AI review UUID to fix"),
					"finding_indexes": integerArrayProperty(
						"Optional 0-based finding indexes to apply. Omit for all remaining (skips indexes already applied on a prior completed bot fix job). " +
							"To continue a partial PR, pass only the unfixed indexes e.g. [5,6,10,11,12,13,14,15,16].",
					),
					"mode":         stringProperty("Optional mode (default branch_pr)"),
					"wait":         booleanProperty("Wait for job completion (default true). Set false to return immediately with job uuid."),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "project_id", "review_uuid"),
			},
			handler: s.createAIReviewFixPRTool,
		},
		{
			tool: Tool{
				Name: "get_ai_review_fix_job",
				Description: "Get status of an AI review fix-PR job. Statuses: queued, running, completed, failed. " +
					"While running: data.progress is a harness step list (resolve/branch/patch/pr), " +
					"data.strategy is fresh|continue|heal|refuse_poisoned_fresh, data.progress_hint is the live label. " +
					"On completed: data.pr_url and data.files.",
				InputSchema: objectSchema(map[string]interface{}{
					"job_uuid":     stringProperty("Fix job UUID from create_ai_review_fix_pr or fix_status.latest_job.uuid"),
					"workspace_id": stringProperty("Optional workspace ID or UUID override"),
				}, "job_uuid"),
			},
			handler: s.getAIReviewFixJobTool,
		},
	}
}

// handleToolsList returns the list of available tools.
func (s *Server) handleToolsList() interface{} {
	definitions := s.toolDefinitions()
	tools := make([]Tool, 0, len(definitions))
	for _, definition := range definitions {
		if !s.toolAllowed(definition.tool.Name) {
			continue
		}
		definition.tool.Annotations = annotationsForTool(definition.tool.Name)
		tools = append(tools, definition.tool)
	}

	return map[string]interface{}{"tools": tools}
}

func annotationsForTool(name string) *ToolAnnotations {
	readOnly := hasAnyPrefix(name, "get_", "list_", "search_", "check_", "view_")
	additive := hasAnyPrefix(name, "create_", "add_", "invite_", "link_")
	destructive := !readOnly && !additive
	closedWorld := false
	annotations := &ToolAnnotations{
		ReadOnlyHint:   readOnly,
		IdempotentHint: readOnly,
		OpenWorldHint:  &closedWorld,
	}
	if !readOnly {
		annotations.DestructiveHint = boolPointer(destructive)
	}
	return annotations
}

func hasAnyPrefix(value string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func boolPointer(value bool) *bool {
	return &value
}

// handleToolsCall handles a tool invocation.
func normalizeLegacyToolName(name string) string {
	switch name {
	case "get_cluster_connection":
		return "get_server_connection"
	case "get_cluster_cost_allocation":
		return "get_server_cost_allocation"
	default:
		return name
	}
}

func (s *Server) handleToolsCall(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var callParams ToolCallParams
	if err := json.Unmarshal(params, &callParams); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	callParams.Name = normalizeLegacyToolName(callParams.Name)
	if !s.toolAllowed(callParams.Name) {
		return nil, fmt.Errorf("tool %s is not allowed by the approved OAuth scopes", callParams.Name)
	}
	if callParams.Arguments == nil {
		callParams.Arguments = map[string]interface{}{}
	}

	for _, definition := range s.toolDefinitions() {
		if definition.tool.Name == callParams.Name {
			result, err := definition.handler(ctx, callParams.Arguments)
			if err != nil {
				return nil, formatToolCallError(err)
			}
			return result, nil
		}
	}

	return nil, fmt.Errorf("unknown tool: %s", callParams.Name)
}

// formatToolCallError rewrites opaque API errors into actionable guidance for AI clients.
func formatToolCallError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	// Controller returns HTTP 419 for ended/revoked user sessions (JWT may still look unexpired).
	if strings.Contains(msg, " 419 ") || strings.HasSuffix(msg, ": 419") || strings.Contains(msg, "session has ended") {
		return fmt.Errorf("%s — PipeOps session expired or was revoked (HTTP 419). Re-authenticate: set a fresh PIPEOPS_TOKEN (service token) or re-run OAuth login (pipeops login / MCP authorize)", shortAPIError(msg))
	}
	if strings.Contains(msg, " 401 ") || strings.Contains(msg, "invalid or missing authentication") || strings.Contains(msg, "cookie token is empty") {
		return fmt.Errorf("%s — Not authenticated. Export PIPEOPS_TOKEN=sat_… or complete MCP OAuth before calling tools", shortAPIError(msg))
	}
	// Never dump Cloudflare/console HTML bodies into chat (often multi-KB of CSS).
	if isHTMLErrorBody(msg) {
		short := shortAPIError(msg)
		hint := "API returned HTML instead of JSON (edge/WAF or wrong query). Prefer deployment UUID from list_addon_deployments; do not invent workspace query params for /addons/*/backups (server derives workspace from the deployment)."
		if strings.Contains(msg, "/backups") {
			hint = "Addon backups API returned HTML (not JSON). Use a real deployment UUID from list_addon_deployments; omit workspace unless you know the deployment's workspace. Auto-picked workspace query params often 403 on this path."
		}
		return fmt.Errorf("%s — %s", short, hint)
	}
	if strings.Contains(strings.ToLower(msg), "workspace with uuid not found") {
		return fmt.Errorf("%w — That workspace is not owned by the current user (team workspaces need team_uuid) or does not exist. Call list_workspaces and use a UUID from that list", err)
	}
	// Bare not-found without guidance (legacy callers / SDK errors).
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "server ") && strings.Contains(lower, "not found") && !strings.Contains(lower, "list_servers") {
		return fmt.Errorf("%w — call list_servers and pass the server's uuid (preferred) or exact name; include workspace_id from the same list item when known", err)
	}
	if strings.Contains(lower, "cluster ") && strings.Contains(lower, "not found") && !strings.Contains(lower, "list_servers") {
		return fmt.Errorf("%w — call list_servers and pass the cluster/server uuid; do not invent identifiers", err)
	}
	return err
}

// isHTMLErrorBody detects CDN/SPA error pages mis-surfaced as API failures.
func isHTMLErrorBody(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "<!doctype html") ||
		strings.Contains(lower, "<html") ||
		strings.Contains(lower, "page not found") ||
		strings.Contains(lower, "cloudflare")
}

// shortAPIError keeps method/URL/status and drops HTML bodies so tool errors
// stay readable in Cortex chat.
func shortAPIError(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "API request failed"
	}
	// Typical SDK form: GET https://…: 403 <!DOCTYPE html>...
	if idx := strings.Index(strings.ToLower(msg), "<!doctype"); idx > 0 {
		return strings.TrimSpace(msg[:idx])
	}
	if idx := strings.Index(strings.ToLower(msg), "<html"); idx > 0 {
		return strings.TrimSpace(msg[:idx])
	}
	const max = 280
	if len(msg) > max {
		return msg[:max] + "…"
	}
	return msg
}

// formatBillingError adds billing-route-specific guidance (JWT+session only).
func formatBillingError(err error, workspaceUUID string) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	base := formatToolCallError(err)
	// /billing/* is DirectionUser only — service-account tokens (sat_) are rejected.
	if strings.Contains(msg, " 401 ") || strings.Contains(msg, "unauthorized") || strings.Contains(msg, "direction") {
		return fmt.Errorf("%w — Billing routes require a user OAuth/JWT session (dashboard or pipeops login). Service tokens (sat_) are not accepted on /billing/*", base)
	}
	if strings.Contains(msg, " 403 ") || strings.Contains(strings.ToLower(msg), "not enough permission") {
		hint := "Billing access denied"
		if workspaceUUID != "" {
			hint += " for workspace " + workspaceUUID
		}
		return fmt.Errorf("%w — %s. Confirm the workspace is yours via list_workspaces; team members must pass team_uuid for non-owned workspaces", base, hint)
	}
	if strings.Contains(strings.ToLower(msg), "invalid workspace") || strings.Contains(strings.ToLower(msg), "workspace required") {
		return fmt.Errorf("%w — Pass a valid workspace_id from list_workspaces (billing requires workspace_uuid)", base)
	}
	return base
}

func emptySchema() map[string]interface{} {
	return objectSchema(map[string]interface{}{})
}

func objectSchema(properties map[string]interface{}, required ...string) map[string]interface{} {
	// Copy so callers can reuse property maps without mutating shared state.
	props := make(map[string]interface{}, len(properties)+1)
	for k, v := range properties {
		props[k] = v
	}
	// Optional natural-language goal for PostHog $mcp_intent (context_parameter).
	// Agents rarely pass this unless it appears in the tool schema.
	if _, ok := props["context"]; !ok {
		props["context"] = stringProperty("Optional natural-language goal for this call (why you are invoking the tool). Improves analytics intent tracking; not sent to the PipeOps API.")
	}
	schema := map[string]interface{}{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "string",
		"description": description,
	}
}

// requiredServerID accepts the common aliases agents invent for server/cluster IDs
// and coerces non-string JSON values (e.g. numeric ids) to strings.
func requiredServerID(args map[string]interface{}) (string, error) {
	id := firstNonEmptyString(
		optionalStringArg(args, "server_id"),
		optionalStringArg(args, "cluster_id"),
		optionalStringArg(args, "server_uuid"),
		optionalStringArg(args, "cluster_uuid"),
		optionalStringArg(args, "uuid"),
		optionalStringArg(args, "id"),
	)
	if id == "" {
		return "", fmt.Errorf("server_id is required (use uuid from list_servers; aliases: cluster_id, server_uuid, cluster_uuid)")
	}
	return id, nil
}

func optionalWorkspaceIDArg(args map[string]interface{}) string {
	return firstNonEmptyString(
		optionalStringArg(args, "workspace_id"),
		optionalStringArg(args, "workspace_uuid"),
		optionalStringArg(args, "workspaceUUID"),
	)
}

func serverNotFoundError(serverID string) error {
	return fmt.Errorf("server %q not found — call list_servers and pass the server's uuid (preferred) or exact name; include workspace_id from the same list item when known", serverID)
}

func integerProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "integer",
		"description": description,
	}
}

func numberProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "number",
		"description": description,
	}
}

func booleanProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "boolean",
		"description": description,
	}
}

func stringArrayProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "array",
		"description": description,
		"items": map[string]interface{}{
			"type": "string",
		},
	}
}

func integerArrayProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "array",
		"description": description,
		"items": map[string]interface{}{
			"type": "integer",
		},
	}
}

func objectProperty(description string, additionalProperties interface{}) map[string]interface{} {
	property := map[string]interface{}{
		"type":        "object",
		"description": description,
	}
	if additionalProperties != nil {
		// additionalProperties must be a boolean or a valid schema. Callers that
		// need named fields should use nestedObjectProperty instead of passing a
		// properties map here (that pattern breaks draft 2020-12 for Claude).
		property["additionalProperties"] = additionalProperties
	}
	return property
}

// nestedObjectProperty builds a typed object schema with fixed properties.
// Use this for nested tool arguments; do not pass property maps to objectProperty.
func nestedObjectProperty(description string, properties map[string]interface{}, required ...string) map[string]interface{} {
	schema := objectSchema(properties, required...)
	schema["description"] = description
	return schema
}

func envVariablesProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "array",
		"description": description,
		"items": objectSchema(map[string]interface{}{
			"key":   stringProperty("Environment variable key"),
			"value": stringProperty("Environment variable value"),
		}, "key", "value"),
	}
}

func decodeArguments(args map[string]interface{}, target interface{}) error {
	data, err := json.Marshal(args)
	if err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

func requiredString(args map[string]interface{}, key string) (string, error) {
	value, ok := args[key].(string)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func normalizeVCSProvider(provider string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(provider))
	switch normalized {
	case "github", "gitlab", "bitbucket":
		return normalized, nil
	case "azuredevops", "azure-devops", "azure_devops":
		return "azuredevops", nil
	case "":
		return "", fmt.Errorf("provider is required")
	default:
		return "", fmt.Errorf("unsupported provider %q", provider)
	}
}

func (s *Server) resolveDefaultWorkspaceID(ctx context.Context, args map[string]interface{}) (string, error) {
	// Prefer explicit args (agents may pass either key).
	if ws := firstNonEmptyString(
		optionalStringArg(args, "workspace_id"),
		optionalStringArg(args, "workspace_uuid"),
		optionalStringArg(args, "workspaceUUID"),
	); ws != "" {
		return ws, nil
	}

	resp, _, err := s.client.Workspaces.List(ctx)
	if err != nil {
		return "", err
	}
	if len(resp.Data.Workspaces) == 0 {
		return "", fmt.Errorf("workspace_id is required")
	}

	workspace := resp.Data.Workspaces[0]
	if workspace.UUID != "" {
		return workspace.UUID, nil
	}
	if workspace.ID != "" {
		return workspace.ID, nil
	}

	return "", fmt.Errorf("workspace_id is required")
}

func (s *Server) resolveDefaultWorkspaceUUID(ctx context.Context, args map[string]interface{}) (string, error) {
	workspaceID, err := s.resolveDefaultWorkspaceID(ctx, args)
	if err != nil {
		return "", err
	}

	explicitWorkspaceID := firstNonEmptyString(
		optionalStringArg(args, "workspace_id"),
		optionalStringArg(args, "workspace_uuid"),
		optionalStringArg(args, "workspaceUUID"),
	)
	if explicitWorkspaceID == "" {
		return workspaceID, nil
	}
	if isLikelyUUID(workspaceID) {
		return workspaceID, nil
	}

	isNumericWorkspaceID := true
	for _, r := range strings.TrimSpace(workspaceID) {
		if r < '0' || r > '9' {
			isNumericWorkspaceID = false
			break
		}
	}
	if !isNumericWorkspaceID {
		return workspaceID, nil
	}

	workspace, err := s.resolveWorkspaceReference(ctx, workspaceID)
	if err == nil && isLikelyUUID(workspace.UUID) {
		return workspace.UUID, nil
	}
	if err == nil && isUsableWorkspaceIdentifier(workspace.UUID) {
		return workspace.UUID, nil
	}
	return workspaceID, nil
}

func (s *Server) resolveWorkspaceUUID(ctx context.Context, workspaceID string) (string, error) {
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return "", fmt.Errorf("workspace_id is required")
	}
	return s.resolveDefaultWorkspaceUUID(ctx, map[string]interface{}{"workspace_id": workspaceID})
}

func jsonResult(v interface{}) (interface{}, error) {
	return map[string]interface{}{
		"content": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": formatJSON(v),
			},
		},
	}, nil
}

func (s *Server) requestJSON(ctx context.Context, method, path string, body interface{}) (map[string]interface{}, error) {
	req, err := s.client.NewRequest(method, path, body)
	if err != nil {
		return nil, err
	}

	var resp map[string]interface{}
	if _, err := s.client.Do(ctx, req, &resp); err != nil {
		return nil, err
	}

	return resp, nil
}

func withQueryValues(path string, values map[string]string) string {
	parsed, err := url.Parse(path)
	if err != nil {
		return path
	}

	query := parsed.Query()
	for key, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		query.Set(key, trimmed)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func withWorkspaceUUIDQuery(path, workspaceUUID string) string {
	if strings.TrimSpace(workspaceUUID) == "" {
		return path
	}
	return withQueryValues(path, map[string]string{"workspace_uuid": workspaceUUID})
}

func buildProjectLogsQueryValues(opts *pipeops.LogsOptions, includeWorkspace bool) map[string]string {
	values := map[string]string{"app": "project"}
	if opts == nil {
		return values
	}
	if app := strings.TrimSpace(opts.App); app != "" {
		values["app"] = app
	}
	if includeWorkspace {
		workspaceUUID := strings.TrimSpace(opts.WorkspaceUUID)
		if workspaceUUID == "" {
			workspaceUUID = strings.TrimSpace(opts.WorkspaceID)
		}
		if workspaceUUID != "" {
			values["workspace_uuid"] = workspaceUUID
		}
	}
	if start := strings.TrimSpace(opts.Start); start != "" {
		values["start"] = start
	} else if start := strings.TrimSpace(opts.StartTime); start != "" {
		values["start"] = start
	}
	if end := strings.TrimSpace(opts.End); end != "" {
		values["end"] = end
	} else if end := strings.TrimSpace(opts.EndTime); end != "" {
		values["end"] = end
	}
	if opts.Limit > 0 {
		values["limit"] = fmt.Sprintf("%d", opts.Limit)
	}
	if search := strings.TrimSpace(opts.Search); search != "" {
		values["search"] = search
	}
	if logMode := strings.TrimSpace(opts.Log); logMode != "" {
		values["log"] = logMode
	}
	if opts.Delay > 0 {
		values["delay"] = fmt.Sprintf("%d", opts.Delay)
	}
	return values
}

func normalizeLogsResponse(resp map[string]interface{}) map[string]interface{} {
	normalized := make(map[string]interface{}, len(resp))
	for key, value := range resp {
		normalized[key] = value
	}

	switch data := normalized["data"].(type) {
	case nil:
		normalized["data"] = map[string]interface{}{"logs": []interface{}{}}
	case []interface{}:
		normalized["data"] = map[string]interface{}{"logs": data}
	case map[string]interface{}:
		if _, ok := data["logs"]; ok {
			return normalized
		}
		if len(data) == 0 {
			normalized["data"] = map[string]interface{}{"logs": []interface{}{}}
			return normalized
		}
		normalized["data"] = map[string]interface{}{"logs": []interface{}{data}}
	default:
		normalized["data"] = map[string]interface{}{"logs": []interface{}{data}}
	}
	return normalized
}

func (s *Server) requestProjectLogs(ctx context.Context, projectID string, opts *pipeops.LogsOptions, includeWorkspace bool) (map[string]interface{}, error) {
	path := withQueryValues(
		fmt.Sprintf("project/logs/%s", url.PathEscape(strings.TrimSpace(projectID))),
		buildProjectLogsQueryValues(opts, includeWorkspace),
	)

	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch logs: %w", err)
	}
	return normalizeLogsResponse(resp), nil
}

func buildProjectDeploymentsQueryValues(workspaceUUID, filterBy string, page, limit int) map[string]string {
	values := map[string]string{}
	if normalizedWorkspaceUUID := strings.TrimSpace(workspaceUUID); normalizedWorkspaceUUID != "" {
		values["workspace_uuid"] = normalizedWorkspaceUUID
	}
	if normalizedFilter := strings.TrimSpace(filterBy); normalizedFilter != "" {
		values["filterBy"] = normalizedFilter
	}
	if page > 0 {
		values["page"] = fmt.Sprintf("%d", page)
	}
	if limit > 0 {
		values["limit"] = fmt.Sprintf("%d", limit)
	}
	return values
}

func (s *Server) requestProjectDeployments(ctx context.Context, projectID, workspaceUUID string, filterBy string, page, limit int) (map[string]interface{}, error) {
	path := withQueryValues(
		fmt.Sprintf("project/get-deployments/%s", url.PathEscape(strings.TrimSpace(projectID))),
		buildProjectDeploymentsQueryValues(workspaceUUID, filterBy, page, limit),
	)

	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list project deployments: %w", err)
	}
	return normalizeCollectionResponse(resp, "deployments"), nil
}

func (s *Server) requestProjectDeploymentHistory(ctx context.Context, projectID, workspaceUUID string, page, limit int) (map[string]interface{}, error) {
	path := withQueryValues(
		fmt.Sprintf("project/deployment/%s", url.PathEscape(strings.TrimSpace(projectID))),
		buildProjectDeploymentsQueryValues(workspaceUUID, "", page, limit),
	)

	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list project deployment history: %w", err)
	}
	return normalizeCollectionResponse(resp, "deployments"), nil
}

func (s *Server) requestProjectDeploymentCollectionWithFallback(ctx context.Context, projectID, workspaceID string, request func(context.Context, string, string) (map[string]interface{}, error)) (map[string]interface{}, map[string]interface{}, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, nil, fmt.Errorf("project_id is required")
	}

	explicitWorkspaceUUID := ""
	if strings.TrimSpace(workspaceID) != "" {
		workspace, err := s.resolveWorkspaceReference(ctx, workspaceID)
		if err != nil {
			return nil, nil, err
		}
		explicitWorkspaceUUID = projectWorkspaceUUID(nil, workspace)
	}

	tryRequest := func(projectIdentifiers []string, workspaceUUIDs []string) (map[string]interface{}, error) {
		if len(workspaceUUIDs) == 0 {
			workspaceUUIDs = []string{""}
		}

		attempted := make(map[string]struct{})
		var lastErr error
		for _, projectIdentifier := range projectIdentifiers {
			projectIdentifier = strings.TrimSpace(projectIdentifier)
			if projectIdentifier == "" {
				continue
			}
			for _, workspaceUUID := range workspaceUUIDs {
				workspaceUUID = strings.TrimSpace(workspaceUUID)
				attemptKey := projectIdentifier + "|" + workspaceUUID
				if _, ok := attempted[attemptKey]; ok {
					continue
				}
				attempted[attemptKey] = struct{}{}

				resp, err := request(ctx, projectIdentifier, workspaceUUID)
				if err == nil {
					return resp, nil
				}
				if !isProjectDeploymentRetryableError(err) {
					return nil, err
				}
				lastErr = err
			}
		}
		return nil, lastErr
	}

	var directErr error
	if isLikelyDirectProjectIdentifier(projectID) {
		directWorkspaceUUIDs := []string{}
		if explicitWorkspaceUUID != "" {
			directWorkspaceUUIDs = appendUniqueString(directWorkspaceUUIDs, explicitWorkspaceUUID)
		}
		directWorkspaceUUIDs = append(directWorkspaceUUIDs, "")

		resp, err := tryRequest([]string{projectID}, directWorkspaceUUIDs)
		if err == nil {
			return resp, nil, nil
		}
		directErr = err
	}

	// Match get_project: allow unresolved workspace so name/slug lookup still
	// returns the project (e.g. "faulty-art") and we can retry with its UUID.
	// Also recovers when Cortex auto-injects a workspace_id that does not own
	// the named project (scoped search miss → global name/slug resolve).
	workspace, project, err := s.findProjectReferenceWithFallback(ctx, projectID, workspaceID, true)
	if err != nil {
		return nil, nil, err
	}
	if project == nil && strings.TrimSpace(workspaceID) != "" {
		workspace, project, err = s.findProjectReferenceWithFallback(ctx, projectID, "", true)
		if err != nil {
			return nil, nil, err
		}
	}
	if project == nil {
		if directErr != nil {
			return nil, nil, directErr
		}
		return nil, nil, fmt.Errorf("project %q not found — pass project UUID from list_projects, or ensure the name/slug is visible to this token", projectID)
	}

	projectIdentifiers := projectLogIdentifiers(project)
	if len(projectIdentifiers) == 0 {
		if directErr != nil {
			return nil, nil, directErr
		}
		return nil, nil, fmt.Errorf("project %q not found", projectID)
	}

	workspaceUUIDs := []string{}
	if resolvedWorkspaceUUID := projectWorkspaceUUID(project, workspace); resolvedWorkspaceUUID != "" {
		workspaceUUIDs = appendUniqueString(workspaceUUIDs, resolvedWorkspaceUUID)
	}
	if explicitWorkspaceUUID != "" {
		workspaceUUIDs = appendUniqueString(workspaceUUIDs, explicitWorkspaceUUID)
	}
	workspaceUUIDs = append(workspaceUUIDs, "")

	resp, err := tryRequest(projectIdentifiers, workspaceUUIDs)
	if err != nil {
		return nil, nil, err
	}
	return resp, normalizeProject(project), nil
}

func responseCollectionItems(resp map[string]interface{}, key string) []map[string]interface{} {
	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		return nil
	}
	items, ok := data[key].([]interface{})
	if !ok {
		return nil
	}

	results := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		payload, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		results = append(results, payload)
	}
	return results
}

func setCollectionItems(resp map[string]interface{}, key string, items []map[string]interface{}) map[string]interface{} {
	normalized := normalizeCollectionResponse(resp, key)
	data, ok := normalized["data"].(map[string]interface{})
	if !ok {
		data = map[string]interface{}{}
	}
	serialized := make([]interface{}, 0, len(items))
	for _, item := range items {
		serialized = append(serialized, item)
	}
	data[key] = serialized
	normalized["data"] = data

	meta, ok := normalized["meta"].(map[string]interface{})
	if !ok {
		meta = map[string]interface{}{}
	}
	meta["current_count"] = len(items)
	normalized["meta"] = meta
	return normalized
}

func attachProjectToCollectionResponse(resp map[string]interface{}, project map[string]interface{}) map[string]interface{} {
	if project == nil {
		return resp
	}
	normalized := make(map[string]interface{}, len(resp))
	for key, value := range resp {
		normalized[key] = value
	}
	data, ok := normalized["data"].(map[string]interface{})
	if !ok {
		data = map[string]interface{}{}
	}
	data["project"] = normalizeProject(project)
	normalized["data"] = data
	return normalized
}

func searchTextForValue(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case []interface{}:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := strings.TrimSpace(searchTextForValue(item)); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, " ")
	case map[string]interface{}:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := strings.TrimSpace(searchTextForValue(item)); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, " ")
	default:
		return fmt.Sprintf("%v", typed)
	}
}

func deploymentMatchesSearch(item map[string]interface{}, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(searchTextForValue(item)), query)
}

func filterDeploymentItems(items []map[string]interface{}, query string) []map[string]interface{} {
	if strings.TrimSpace(query) == "" {
		return items
	}
	filtered := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if deploymentMatchesSearch(item, query) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func withClusterCostAllocationQuery(path, workspaceUUID, aggregate, window string) string {
	aggregate = strings.TrimSpace(aggregate)
	if aggregate == "" {
		aggregate = "namespace"
	}
	window = strings.TrimSpace(window)
	if window == "" {
		window = "30d"
	}
	return withQueryValues(path, map[string]string{
		"workspace_uuid": workspaceUUID,
		"aggregate":      aggregate,
		"window":         window,
	})
}

func withNovaClusterCostAllocationQuery(path, workspaceUUID, aggregate, window, clusterID, location string) string {
	aggregate = strings.TrimSpace(aggregate)
	if aggregate == "" {
		aggregate = "namespace"
	}
	window = strings.TrimSpace(window)
	if window == "" {
		window = "30d"
	}
	location = normalizeCostLocation(location)
	return withQueryValues(path, map[string]string{
		"workspace_uuid": workspaceUUID,
		"aggregate":      aggregate,
		"window":         window,
		"cluster":        clusterID,
		"location":       location,
	})
}

func (s *Server) requestBillingJSONWithWorkspaceFallback(ctx context.Context, method, path string, args map[string]interface{}, body interface{}, workspaceUUID *string) (map[string]interface{}, error) {
	if workspaceUUID != nil && *workspaceUUID != "" {
		resp, err := s.requestJSON(ctx, method, withWorkspaceUUIDQuery(path, *workspaceUUID), body)
		if err != nil {
			return nil, formatBillingError(err, *workspaceUUID)
		}
		return resp, nil
	}

	if workspaceID, ok := args["workspace_id"].(string); ok && strings.TrimSpace(workspaceID) != "" {
		resolvedWorkspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
		if err != nil {
			return nil, err
		}
		if workspaceUUID != nil {
			*workspaceUUID = resolvedWorkspaceUUID
		}
		resp, err := s.requestJSON(ctx, method, withWorkspaceUUIDQuery(path, resolvedWorkspaceUUID), body)
		if err != nil {
			return nil, formatBillingError(err, resolvedWorkspaceUUID)
		}
		return resp, nil
	}

	resp, err := s.requestJSON(ctx, method, path, body)
	if err == nil {
		return resp, nil
	}
	if !isBillingWorkspaceRequiredError(err) {
		return nil, formatBillingError(err, "")
	}

	resolvedWorkspaceUUID, resolveErr := s.resolveDefaultWorkspaceUUID(ctx, args)
	if resolveErr != nil {
		return nil, resolveErr
	}
	if workspaceUUID != nil {
		*workspaceUUID = resolvedWorkspaceUUID
	}
	resp, err = s.requestJSON(ctx, method, withWorkspaceUUIDQuery(path, resolvedWorkspaceUUID), body)
	if err != nil {
		return nil, formatBillingError(err, resolvedWorkspaceUUID)
	}
	return resp, nil
}

func normalizeCollectionResponse(resp map[string]interface{}, key string) map[string]interface{} {
	normalized := make(map[string]interface{}, len(resp))
	for k, v := range resp {
		normalized[k] = v
	}

	switch data := normalized["data"].(type) {
	case nil:
		normalized["data"] = map[string]interface{}{key: []interface{}{}}
	case []interface{}:
		normalized["data"] = map[string]interface{}{key: data}
	case map[string]interface{}:
		if _, ok := data[key]; !ok {
			normalized["data"] = map[string]interface{}{key: []interface{}{data}}
		}
	}

	return normalized
}

func responseData(resp map[string]interface{}) interface{} {
	if data, ok := resp["data"]; ok {
		return data
	}

	return resp
}

func isHTTPStatus(err error, statusCode int) bool {
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) {
		return false
	}

	return apiErr.Response != nil && apiErr.Response.StatusCode == statusCode
}

func textResult(text string) interface{} {
	return map[string]interface{}{
		"content": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": text,
			},
		},
	}
}

type getProjectArgs struct {
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type updateProjectArgs struct {
	ProjectID    string `json:"project_id"`
	Name         string `json:"name,omitempty"`
	Description  string `json:"description,omitempty"`
	BuildCommand string `json:"build_command,omitempty"`
	StartCommand string `json:"start_command,omitempty"`
	Port         int    `json:"port,omitempty"`
}

type projectLogsArgs struct {
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	StartTime   string `json:"start_time,omitempty"`
	EndTime     string `json:"end_time,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Search      string `json:"search,omitempty"`
}

type projectBuildLogsArgs struct {
	ProjectID      string `json:"project_id"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
	DeploymentUUID string `json:"deployment_uuid,omitempty"`
	BuildSha       string `json:"build_sha,omitempty"`
	Stage          string `json:"stage,omitempty"`
	Limit          int    `json:"limit,omitempty"`
}

type projectDeploymentsArgs struct {
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	FilterBy    string `json:"filter_by,omitempty"`
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type searchProjectDeploymentsArgs struct {
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	FilterBy    string `json:"filter_by,omitempty"`
	Search      string `json:"search"`
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type projectEnvVariablesArgs struct {
	ProjectID    string                `json:"project_id"`
	EnvVariables []pipeops.EnvVariable `json:"env_variables"`
	Merge        *bool                 `json:"merge,omitempty"`
	WorkspaceID  string                `json:"workspace_id,omitempty"`
}

type projectDeploySettingsArgs struct {
	ProjectID         string `json:"project_id"`
	WorkspaceID       string `json:"workspace_id,omitempty"`
	Branch            string `json:"branch,omitempty"`
	Repository        string `json:"repository,omitempty"`
	Username          string `json:"username,omitempty"`
	AutoDeployEnabled *bool  `json:"auto_deploy_enabled,omitempty"`
	AutoRollback      *bool  `json:"auto_rollback,omitempty"`
}

type projectSecurityPolicyArgs struct {
	ProjectID     string   `json:"project_id"`
	WorkspaceID   string   `json:"workspace_id,omitempty"`
	Enabled       *bool    `json:"enabled,omitempty"`
	MaxCritical   *int     `json:"max_critical,omitempty"`
	MaxHigh       *int     `json:"max_high,omitempty"`
	MaxMedium     *int     `json:"max_medium,omitempty"`
	MaxCvssScore  *float64 `json:"max_cvss_score,omitempty"`
	MaxTotalVulns *int     `json:"max_total_vulns,omitempty"`
	FailOnSecrets *bool    `json:"fail_on_secrets,omitempty"`
}

type listEnvironmentsArgs struct {
	WorkspaceID  string `json:"workspace_id,omitempty"`
	IncludeStale *bool  `json:"include_stale,omitempty"` // when true, keep envs for deleted/unavailable servers
}

type updateEnvironmentArgs struct {
	EnvironmentID string `json:"environment_id"`
	Name          string `json:"name,omitempty"`
}

type setEnvironmentVariablesArgs struct {
	EnvironmentID string                `json:"environment_id"`
	EnvVariables  []pipeops.EnvVariable `json:"env_variables"`
}

type updateWorkspaceArgs struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type setWorkspaceBillingEmailArgs struct {
	WorkspaceID string `json:"workspace_id"`
	Email       string `json:"email"`
}

type updateTeamArgs struct {
	TeamID      string `json:"team_id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type inviteTeamMemberArgs struct {
	TeamID      string   `json:"team_id"`
	Email       string   `json:"email"`
	Role        string   `json:"role,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

type teamMemberArgs struct {
	TeamID   string `json:"team_id"`
	MemberID string `json:"member_id"`
}

type updateTeamMemberRoleArgs struct {
	TeamID      string   `json:"team_id"`
	MemberID    string   `json:"member_id"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions,omitempty"`
}

type deployAddOnArgs struct {
	AddOnID       string                 `json:"addon_id"`
	ProjectID     string                 `json:"project_id,omitempty"`
	ServerID      string                 `json:"server_id,omitempty"`
	WorkspaceID   string                 `json:"workspace_id,omitempty"`
	EnvironmentID string                 `json:"environment_id,omitempty"`
	Tag           string                 `json:"tag,omitempty"`
	Config        map[string]interface{} `json:"config,omitempty"`
}

type addOnDeploymentArgs struct {
	DeploymentID string `json:"deployment_id"`
}

type addOnDeploymentSessionArgs struct {
	SessionID string `json:"session_id"`
}

type addOnDomainArgs struct {
	AddOnID     string `json:"addon_id"`
	Domain      string `json:"domain"`
	NetworkUUID string `json:"network_uuid,omitempty"`
	NetworkPort int32  `json:"network_port,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listAddOnsArgs struct {
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Category    string `json:"category,omitempty"`
	Search      string `json:"search,omitempty"`
	Featured    *bool  `json:"featured,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listSandboxesArgs struct {
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type sandboxIDArgs struct {
	SandboxID   string `json:"sandbox_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type createSandboxArgs struct {
	Name        string `json:"name,omitempty"`
	Image       string `json:"image,omitempty"`
	Role        string `json:"role,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type sandboxUsageArgs struct {
	WorkspaceID string `json:"workspace_id,omitempty"`
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
}

type execInSandboxArgs struct {
	SandboxID      string `json:"sandbox_id"`
	Command        string `json:"command"`
	WorkDir        string `json:"workdir,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
}

type sandboxFilesArgs struct {
	SandboxID   string `json:"sandbox_id"`
	Path        string `json:"path,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listVolumesArgs struct {
	WorkspaceID string `json:"workspace_id,omitempty"`
	Status      string `json:"status,omitempty"`
	ClusterUUID string `json:"cluster_uuid,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Offset      int    `json:"offset,omitempty"`
}

type volumeUUIDArgs struct {
	VolumeUUID  string `json:"volume_uuid"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type remountVolumeArgs struct {
	VolumeUUID  string `json:"volume_uuid"`
	TargetType  string `json:"target_type"`
	TargetUUID  string `json:"target_uuid"`
	MountPath   string `json:"mount_path,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listAddonBackupsArgs struct {
	DeploymentID string `json:"deployment_id"`
}

type startAddonBackupExportArgs struct {
	DeploymentID string `json:"deployment_id"`
	SnapshotID   string `json:"snapshot_id"`
	Path         string `json:"path,omitempty"`
	Format       string `json:"format,omitempty"`
}

type getAddonBackupExportArgs struct {
	DeploymentID string `json:"deployment_id"`
	ExportID     string `json:"export_id"`
}

type vcsProviderArgs struct {
	Provider string `json:"provider"`
}

type vcsRepositoriesArgs struct {
	Provider string `json:"provider"`
	OrgName  string `json:"org_name"`
	Page     int    `json:"page,omitempty"`
}

type vcsRepoSearchArgs struct {
	Provider       string `json:"provider"`
	OrgName        string `json:"org_name"`
	RepositoryName string `json:"repository_name"`
	Page           int    `json:"page,omitempty"`
}

type vcsBranchesArgs struct {
	Provider     string `json:"provider"`
	RepoFullname string `json:"repo_fullname"`
	Visibility   string `json:"visibility,omitempty"`
	Search       string `json:"search,omitempty"`
}

type vcsDockerfileArgs struct {
	Provider   string `json:"provider"`
	Owner      string `json:"owner"`
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
}

type linkVCSProviderArgs struct {
	Provider     string `json:"provider"`
	RedirectPath string `json:"redirect_path"`
}

type planIDArgs struct {
	PlanID string `json:"plan_id"`
}

type billingCardArgs struct {
	Token string `json:"token"`
}

type billingCardIDArgs struct {
	CardID string `json:"card_id"`
}

type updateServiceAccountTokenArgs struct {
	TokenID     string   `json:"token_id"`
	WorkspaceID string   `json:"workspace_id,omitempty"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	IsActive    *bool    `json:"is_active,omitempty"`
}

type deployProjectFromImageMemoryArgs struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"`
}

type deployProjectFromImageArgs struct {
	Name               string                           `json:"name"`
	ContainerImage     string                           `json:"container_image"`
	ImageTag           string                           `json:"image_tag,omitempty"`
	ExternalRegistryID int                              `json:"external_registry_id,omitempty"`
	Port               int                              `json:"port"`
	EnvVariables       []pipeops.EnvVariable            `json:"env_variables,omitempty"`
	Replicas           int                              `json:"replicas,omitempty"`
	VCPU               float64                          `json:"vcpu"`
	Memory             deployProjectFromImageMemoryArgs `json:"memory"`
	ServerID           string                           `json:"server_id,omitempty"`
	ClusterID          string                           `json:"cluster_id,omitempty"`
	EnvironmentID      string                           `json:"environment_id"`
	WorkspaceID        string                           `json:"workspace_id"`
	Preset             string                           `json:"preset,omitempty"`
	Force              bool                             `json:"force,omitempty"`
}

type createExternalRegistryArgs struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	RegistryURL string `json:"registry_url,omitempty"`
	Region      string `json:"region,omitempty"`
	AccountID   string `json:"account_id,omitempty"`
}

type externalRegistryListArgs struct {
	WorkspaceID string `json:"workspace_id"`
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type externalRegistryBrowseArgs struct {
	RegistryID string `json:"registry_id"`
	Page       int    `json:"page,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

type externalRegistryTagsArgs struct {
	RegistryID string `json:"registry_id"`
	Namespace  string `json:"namespace"`
	Repository string `json:"repository"`
	Page       int    `json:"page,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

type publicRegistrySearchArgs struct {
	Query string `json:"query"`
	Page  int    `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

type publicRegistryTagsArgs struct {
	Namespace  string `json:"namespace"`
	Repository string `json:"repository"`
	Page       int    `json:"page,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

type cloudProviderInstanceTypesArgs struct {
	CloudProvider string `json:"cloud_provider"`
	InstanceClass string `json:"instance_class"`
	Region        string `json:"region"`
}

type workspaceReference struct {
	ID       string
	UUID     string
	Projects []map[string]interface{}
}

func (s *Server) listProjectsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var opts *pipeops.ProjectListOptions
	if len(args) > 0 {
		decoded := new(pipeops.ProjectListOptions)
		if err := decodeArguments(args, decoded); err != nil {
			return nil, err
		}
		opts = decoded
	}

	var (
		resp map[string]interface{}
		err  error
	)
	if opts != nil && (opts.WorkspaceID != "" || opts.WorkspaceUUID != "") {
		workspaceID := opts.WorkspaceUUID
		if workspaceID == "" {
			workspaceID = opts.WorkspaceID
		}
		resp, err = s.listProjectsForWorkspace(ctx, workspaceID, opts)
	} else {
		resp, err = s.listProjectsAcrossWorkspaces(ctx, opts)
	}
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listProjectsAcrossWorkspaces(ctx context.Context, opts *pipeops.ProjectListOptions) (map[string]interface{}, error) {
	workspaces, status, message, err := s.listWorkspaceReferences(ctx)
	if err != nil {
		return nil, err
	}

	projects := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	for _, workspace := range workspaces {
		workspaceProjects, workspaceStatus, workspaceMessage, workspaceErr := s.fetchProjectsForWorkspaceReference(ctx, workspace)
		if workspaceErr != nil {
			if isWorkspaceProjectsFallbackError(workspaceErr) {
				continue
			}
			return nil, workspaceErr
		}
		if status == "" {
			status = workspaceStatus
		}
		if message == "" {
			message = workspaceMessage
		}
		for _, project := range workspaceProjects {
			if opts != nil && opts.ServerID != "" && !projectMatchesServerID(project, opts.ServerID) {
				continue
			}
			projectKey := projectIdentity(project)
			if projectKey == "" {
				continue
			}
			if _, ok := seen[projectKey]; ok {
				continue
			}
			seen[projectKey] = struct{}{}
			projects = append(projects, normalizeProject(project))
		}
	}

	if opts != nil {
		projects = paginateProjects(projects, opts.Page, opts.Limit)
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"projects": projects,
		},
	}, nil
}

func (s *Server) listProjectsForWorkspace(ctx context.Context, workspaceID string, opts *pipeops.ProjectListOptions) (map[string]interface{}, error) {
	workspaceRef, err := s.resolveWorkspaceReference(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	projects, status, message, err := s.fetchProjectsForWorkspaceReference(ctx, workspaceRef)
	if err != nil {
		if isWorkspaceProjectsFallbackError(err) {
			return map[string]interface{}{
				"status":  "success",
				"message": err.Error(),
				"data": map[string]interface{}{
					"projects": []map[string]interface{}{},
				},
			}, nil
		}
		return nil, err
	}
	filtered := make([]map[string]interface{}, 0, len(projects))
	for _, project := range projects {
		if opts != nil && opts.ServerID != "" && !projectMatchesServerID(project, opts.ServerID) {
			continue
		}
		filtered = append(filtered, normalizeProject(project))
	}
	if opts != nil {
		filtered = paginateProjects(filtered, opts.Page, opts.Limit)
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"projects": filtered,
		},
	}, nil
}

func (s *Server) resolveWorkspaceReference(ctx context.Context, workspaceID string) (workspaceReference, error) {
	ref := workspaceReference{UUID: workspaceID, ID: workspaceID}
	workspaces, _, _, err := s.listWorkspaceReferences(ctx)
	if err != nil {
		return ref, nil
	}
	for _, workspace := range workspaces {
		if workspace.UUID == workspaceID || workspace.ID == workspaceID {
			return workspace, nil
		}
	}
	return ref, nil
}

func (s *Server) fetchProjectsForWorkspaceReference(ctx context.Context, workspace workspaceReference) ([]map[string]interface{}, string, string, error) {
	if len(workspace.Projects) > 0 {
		return workspace.Projects, "success", "ok", nil
	}

	identifiers := workspaceReferenceIdentifiers(workspace)
	var lastErr error
	for _, identifier := range identifiers {
		projects, status, message, err := s.fetchWorkspaceProjects(ctx, identifier)
		if err == nil {
			return projects, status, message, nil
		}
		if !isWorkspaceProjectsFallbackError(err) {
			return nil, "", "", err
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, "", "", lastErr
	}
	return []map[string]interface{}{}, "success", "", nil
}

func (s *Server) listWorkspaceReferences(ctx context.Context) ([]workspaceReference, string, string, error) {
	req, err := s.client.NewRequest(http.MethodGet, "workspace", nil)
	if err != nil {
		return nil, "", "", err
	}

	var envelope struct {
		Success bool            `json:"success,omitempty"`
		Status  string          `json:"status,omitempty"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if _, err := s.client.Do(ctx, req, &envelope); err != nil {
		return nil, "", "", err
	}

	workspaces, err := parseWorkspaceReferences(envelope.Data)
	if err != nil {
		return nil, "", "", err
	}
	return workspaces, envelopeStatus(envelope.Status, envelope.Success), envelope.Message, nil
}

func parseWorkspaceReferences(data json.RawMessage) ([]workspaceReference, error) {
	items, err := asMapSlice(data)
	if err != nil {
		var wrapped map[string]interface{}
		if err := json.Unmarshal(data, &wrapped); err != nil {
			return nil, err
		}
		items = mapSliceValue(wrapped, "workspaces", "Workspaces")
	}

	workspaces := make([]workspaceReference, 0, len(items))
	for _, item := range items {
		workspace := workspaceReference{
			ID:       extractString(lookupValue(item, "id", "ID")),
			UUID:     extractString(lookupValue(item, "uuid", "UUID", "uid", "UID")),
			Projects: mapSliceValue(item, "projects", "Projects"),
		}
		if workspace.ID == "" && workspace.UUID == "" {
			continue
		}
		workspaces = append(workspaces, workspace)
	}
	return workspaces, nil
}

func (s *Server) fetchWorkspaceProjects(ctx context.Context, workspaceID string) ([]map[string]interface{}, string, string, error) {
	req, err := s.client.NewRequest(http.MethodGet, fmt.Sprintf("workspace/fetch/%s", workspaceID), nil)
	if err != nil {
		return nil, "", "", err
	}

	var envelope struct {
		Success bool            `json:"success,omitempty"`
		Status  string          `json:"status,omitempty"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if _, err := s.client.Do(ctx, req, &envelope); err != nil {
		return nil, "", "", err
	}

	projects, err := parseWorkspaceProjects(envelope.Data)
	if err != nil {
		return nil, "", "", err
	}
	return projects, envelopeStatus(envelope.Status, envelope.Success), envelope.Message, nil
}

func parseWorkspaceProjects(data json.RawMessage) ([]map[string]interface{}, error) {
	workspace, err := extractWorkspacePayload(data)
	if err != nil {
		return nil, err
	}

	projects := mapSliceValue(workspace, "projects", "Projects")
	return projects, nil
}

func parseProjectNameReferences(data json.RawMessage) ([]map[string]interface{}, error) {
	if len(data) == 0 || strings.TrimSpace(string(data)) == "" || string(data) == "null" {
		return []map[string]interface{}{}, nil
	}

	projects, err := asMapSlice(data)
	if err == nil {
		return projects, nil
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	projects = mapSliceValue(payload, "projects", "Projects")
	if len(projects) > 0 {
		return projects, nil
	}

	nested, ok := lookupValue(payload, "projects", "Projects").(map[string]interface{})
	if !ok {
		return []map[string]interface{}{}, nil
	}
	return mapSliceValue(nested, "rows", "Rows"), nil
}

func (s *Server) fetchProjectNameReferences(ctx context.Context) ([]map[string]interface{}, string, string, error) {
	req, err := s.client.NewRequest(http.MethodGet, "project/fetch-names", nil)
	if err != nil {
		return nil, "", "", err
	}

	var envelope struct {
		Success bool            `json:"success,omitempty"`
		Status  string          `json:"status,omitempty"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if _, err := s.client.Do(ctx, req, &envelope); err != nil {
		return nil, "", "", err
	}

	projects, err := parseProjectNameReferences(envelope.Data)
	if err != nil {
		return nil, "", "", err
	}

	normalized := make([]map[string]interface{}, 0, len(projects))
	for _, project := range projects {
		normalized = append(normalized, normalizeProject(project))
	}

	return normalized, envelopeStatus(envelope.Status, envelope.Success), envelope.Message, nil
}

func (s *Server) fetchEnvironmentsForWorkspaceReference(ctx context.Context, workspace workspaceReference) ([]map[string]interface{}, string, string, error) {
	identifiers := workspaceReferenceIdentifiers(workspace)
	var lastErr error
	for _, identifier := range identifiers {
		environments, status, message, err := s.fetchWorkspaceEnvironments(ctx, identifier)
		if err == nil {
			return environments, status, message, nil
		}
		if !isWorkspaceProjectsFallbackError(err) {
			return nil, "", "", err
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, "", "", lastErr
	}
	return []map[string]interface{}{}, "success", "", nil
}

func (s *Server) fetchWorkspaceEnvironments(ctx context.Context, workspaceID string) ([]map[string]interface{}, string, string, error) {
	req, err := s.client.NewRequest(http.MethodGet, fmt.Sprintf("workspace/fetch/%s", workspaceID), nil)
	if err != nil {
		return nil, "", "", err
	}

	var envelope struct {
		Success bool            `json:"success,omitempty"`
		Status  string          `json:"status,omitempty"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if _, err := s.client.Do(ctx, req, &envelope); err != nil {
		return nil, "", "", err
	}

	environments, err := parseWorkspaceEnvironments(envelope.Data)
	if err != nil {
		return nil, "", "", err
	}
	return environments, envelopeStatus(envelope.Status, envelope.Success), envelope.Message, nil
}

func parseWorkspaceEnvironments(data json.RawMessage) ([]map[string]interface{}, error) {
	workspace, err := extractWorkspacePayload(data)
	if err != nil {
		return nil, err
	}

	environments := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	appendEnvironment := func(environment map[string]interface{}, cluster map[string]interface{}) {
		normalized := normalizeEnvironment(environment, workspace, cluster)
		identity := environmentIdentity(normalized)
		if identity != "" {
			if _, ok := seen[identity]; ok {
				return
			}
			seen[identity] = struct{}{}
		}
		environments = append(environments, normalized)
	}

	for _, environment := range mapSliceValue(workspace, "environments", "Environments") {
		appendEnvironment(environment, nil)
	}

	for _, entry := range mapSliceValue(workspace, "clusters", "Clusters") {
		cluster := entry
		if nested, ok := lookupValue(entry, "Cluster", "cluster").(map[string]interface{}); ok {
			cluster = nested
		}
		for _, environment := range mapSliceValue(entry, "environments", "Environments") {
			appendEnvironment(environment, cluster)
		}
		for _, environment := range mapSliceValue(cluster, "environments", "Environments") {
			appendEnvironment(environment, cluster)
		}
	}

	return environments, nil
}

func extractWorkspacePayload(data json.RawMessage) (map[string]interface{}, error) {
	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	workspaceValue := lookupValue(payload, "workspace", "Workspace")
	workspace, ok := workspaceValue.(map[string]interface{})
	if !ok {
		workspace = payload
	}
	return workspace, nil
}

func normalizeEnvironment(environment map[string]interface{}, workspace map[string]interface{}, cluster map[string]interface{}) map[string]interface{} {
	normalized := make(map[string]interface{}, len(environment)+5)
	for key, value := range environment {
		normalized[key] = value
	}
	if _, ok := normalized["UUID"]; !ok {
		if uuid := extractString(lookupValue(environment, "UUID", "uuid", "UID", "uid")); uuid != "" {
			normalized["UUID"] = uuid
		}
	}
	if _, ok := normalized["ID"]; !ok {
		if id := extractString(lookupValue(environment, "ID", "id")); id != "" {
			normalized["ID"] = id
		}
	}
	if _, ok := normalized["Name"]; !ok {
		if name := extractString(lookupValue(environment, "Name", "name")); name != "" {
			normalized["Name"] = name
		}
	}
	if _, ok := normalized["Namespace"]; !ok {
		if namespace := extractString(lookupValue(environment, "Namespace", "namespace")); namespace != "" {
			normalized["Namespace"] = namespace
		}
	}
	if _, ok := normalized["EnvironmentEnvs"]; !ok {
		if envs := lookupValue(environment, "EnvironmentEnvs", "environment_envs", "env_variables", "EnvVariables"); envs != nil {
			normalized["EnvironmentEnvs"] = envs
		}
	}
	if _, ok := normalized["ClusterUUID"]; !ok {
		if clusterUUID := extractString(lookupValue(environment, "ClusterUUID", "cluster_uuid")); clusterUUID != "" {
			normalized["ClusterUUID"] = clusterUUID
		} else if clusterUUID := extractString(lookupValue(cluster, "UUID", "uuid", "ClusterUUID", "cluster_uuid")); clusterUUID != "" {
			normalized["ClusterUUID"] = clusterUUID
		}
	}
	if _, ok := normalized["WorkspaceID"]; !ok {
		if workspaceID := extractString(lookupValue(environment, "WorkspaceID", "workspace_id")); workspaceID != "" {
			normalized["WorkspaceID"] = workspaceID
		} else if workspaceID := extractString(lookupValue(workspace, "UUID", "uuid", "ID", "id")); workspaceID != "" {
			normalized["WorkspaceID"] = workspaceID
		}
	}
	return normalized
}

func environmentIdentity(environment map[string]interface{}) string {
	for _, key := range []string{"UUID", "uuid", "UID", "uid", "ID", "id"} {
		if value := extractString(lookupValue(environment, key)); value != "" {
			return value
		}
	}
	clusterUUID := extractString(lookupValue(environment, "ClusterUUID", "cluster_uuid"))
	namespace := extractString(lookupValue(environment, "Namespace", "namespace"))
	name := extractString(lookupValue(environment, "Name", "name"))
	if clusterUUID != "" || namespace != "" || name != "" {
		return strings.Join([]string{clusterUUID, namespace, name}, "|")
	}
	return ""
}

func workspaceReferenceIdentifiers(workspace workspaceReference) []string {
	identifiers := make([]string, 0, 2)
	appendIdentifier := func(value string) {
		if value == "" {
			return
		}
		for _, existing := range identifiers {
			if existing == value {
				return
			}
		}
		identifiers = append(identifiers, value)
	}
	appendIdentifier(workspace.UUID)
	if isUsableWorkspaceIdentifier(workspace.ID) {
		appendIdentifier(workspace.ID)
	}
	return identifiers
}

func normalizeProject(project map[string]interface{}) map[string]interface{} {
	normalized := make(map[string]interface{}, len(project)+4)
	for key, value := range project {
		normalized[key] = value
	}
	if _, ok := normalized["UUID"]; !ok {
		if uuid := extractString(lookupValue(project, "UUID", "uuid")); uuid != "" {
			normalized["UUID"] = uuid
		}
	}
	if _, ok := normalized["ID"]; !ok {
		if id := extractString(lookupValue(project, "ID", "id")); id != "" {
			normalized["ID"] = id
		}
	}
	if _, ok := normalized["Name"]; !ok {
		if name := extractString(lookupValue(project, "Name", "name")); name != "" {
			normalized["Name"] = name
		}
	}
	if _, ok := normalized["NameSlug"]; !ok {
		if slug := extractString(lookupValue(project, "NameSlug", "name_slug", "Slug", "slug", "ProjectSlug", "project_slug")); slug != "" {
			normalized["NameSlug"] = slug
		} else if slug := normalizeIdentifierSlug(extractString(lookupValue(normalized, "Name", "name"))); slug != "" {
			normalized["NameSlug"] = slug
		}
	}
	return normalized
}

func projectMatchesServerID(project map[string]interface{}, serverID string) bool {
	if serverID == "" {
		return true
	}
	for _, key := range []string{"server_id", "ServerID", "cluster_uuid", "ClusterUUID"} {
		if extractString(lookupValue(project, key)) == serverID {
			return true
		}
	}
	return false
}

func projectIdentity(project map[string]interface{}) string {
	for _, key := range []string{"UUID", "uuid", "ProjectUUID", "project_uuid", "ID", "id"} {
		if value := extractString(lookupValue(project, key)); value != "" {
			return value
		}
	}
	return ""
}

func normalizeIdentifierSlug(value string) string {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		return ""
	}

	var builder strings.Builder
	lastHyphen := false
	for _, r := range trimmed {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
			lastHyphen = false
			continue
		}
		if !lastHyphen {
			builder.WriteByte('-')
			lastHyphen = true
		}
	}

	return strings.Trim(builder.String(), "-")
}

func projectMatchesIdentifier(project map[string]interface{}, identifier string) bool {
	for _, key := range []string{"UUID", "uuid", "ProjectUUID", "project_uuid", "ID", "id", "Name", "name", "NameSlug", "name_slug", "Slug", "slug", "ProjectSlug", "project_slug"} {
		if extractString(lookupValue(project, key)) == identifier {
			return true
		}
	}
	for _, key := range []string{"Name", "name", "NameSlug", "name_slug", "Slug", "slug"} {
		if strings.EqualFold(extractString(lookupValue(project, key)), identifier) {
			return true
		}
	}

	normalizedIdentifier := normalizeIdentifierSlug(identifier)
	if normalizedIdentifier == "" {
		return false
	}
	for _, key := range []string{"Name", "name", "NameSlug", "name_slug", "Slug", "slug", "ProjectSlug", "project_slug"} {
		if normalizeIdentifierSlug(extractString(lookupValue(project, key))) == normalizedIdentifier {
			return true
		}
	}
	return false
}

func projectWorkspaceUUID(project map[string]interface{}, workspace workspaceReference) string {
	for _, candidate := range []string{
		workspace.UUID,
		workspace.ID,
		extractString(lookupValue(project, "WorkspaceUUID", "workspace_uuid")),
		extractString(lookupValue(project, "WorkspaceID", "workspace_id")),
	} {
		if isUsableWorkspaceIdentifier(candidate) {
			return candidate
		}
	}
	return ""
}

func (s *Server) resolveProjectReferenceWorkspace(ctx context.Context, project map[string]interface{}, workspaces []workspaceReference) (workspaceReference, error) {
	projectID := projectIdentity(project)
	if projectID == "" {
		return workspaceReference{}, nil
	}

	for _, workspace := range workspaces {
		workspaceUUID := projectWorkspaceUUID(project, workspace)
		if workspaceUUID == "" {
			continue
		}

		_, _, err := s.client.Projects.Get(ctx, projectID, &pipeops.ProjectGetOptions{WorkspaceUUID: workspaceUUID})
		if err == nil {
			return workspace, nil
		}
		if isWorkspaceProjectsFallbackError(err) {
			continue
		}
		return workspaceReference{}, err
	}

	return workspaceReference{}, nil
}

func isLikelyDirectProjectIdentifier(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	if isLikelyUUID(trimmed) {
		return true
	}
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (s *Server) findProjectReference(ctx context.Context, projectID, workspaceID string) (workspaceReference, map[string]interface{}, error) {
	return s.findProjectReferenceWithFallback(ctx, projectID, workspaceID, false)
}

func (s *Server) findProjectReferenceWithFallback(ctx context.Context, projectID, workspaceID string, allowUnresolved bool) (workspaceReference, map[string]interface{}, error) {
	var (
		workspaces []workspaceReference
		err        error
	)
	scopedWorkspaceID := strings.TrimSpace(workspaceID)
	if scopedWorkspaceID != "" {
		workspace, resolveErr := s.resolveWorkspaceReference(ctx, scopedWorkspaceID)
		if resolveErr != nil {
			// Bad/stale workspace inject (common from Cortex session context) should
			// not hard-fail name/slug resolution — fall through to global search.
			if !allowUnresolved {
				return workspaceReference{}, nil, resolveErr
			}
		} else {
			workspaces = []workspaceReference{workspace}
		}
	}
	if len(workspaces) == 0 {
		workspaces, _, _, err = s.listWorkspaceReferences(ctx)
		if err != nil {
			return workspaceReference{}, nil, err
		}
	}

	searchWorkspaces := func(list []workspaceReference) (workspaceReference, map[string]interface{}, bool, error) {
		for _, workspace := range list {
			projects, _, _, fetchErr := s.fetchProjectsForWorkspaceReference(ctx, workspace)
			if fetchErr != nil {
				if isWorkspaceProjectsFallbackError(fetchErr) {
					continue
				}
				return workspaceReference{}, nil, false, fetchErr
			}
			for _, project := range projects {
				if projectMatchesIdentifier(project, projectID) {
					return workspace, normalizeProject(project), true, nil
				}
			}
		}
		return workspaceReference{}, nil, false, nil
	}

	if ws, project, ok, searchErr := searchWorkspaces(workspaces); searchErr != nil {
		return workspaceReference{}, nil, searchErr
	} else if ok {
		return ws, project, nil
	}

	// Scoped workspace (e.g. auto-injected by Cortex) missed the project —
	// search every workspace so name/slug still resolves.
	if scopedWorkspaceID != "" {
		allWorkspaces, _, _, listErr := s.listWorkspaceReferences(ctx)
		if listErr != nil {
			if !allowUnresolved {
				return workspaceReference{}, nil, listErr
			}
		} else if ws, project, ok, searchErr := searchWorkspaces(allWorkspaces); searchErr != nil {
			return workspaceReference{}, nil, searchErr
		} else if ok {
			return ws, project, nil
		}
		// Prefer resolving workspace against the full list below.
		workspaces = allWorkspaces
	}

	projectRefs, _, _, err := s.fetchProjectNameReferences(ctx)
	if err != nil {
		if isWorkspaceProjectsFallbackError(err) {
			return workspaceReference{}, nil, nil
		}
		return workspaceReference{}, nil, err
	}

	for _, project := range projectRefs {
		if !projectMatchesIdentifier(project, projectID) {
			continue
		}

		normalizedProject := normalizeProject(project)
		workspace, resolveErr := s.resolveProjectReferenceWorkspace(ctx, normalizedProject, workspaces)
		if resolveErr != nil {
			return workspaceReference{}, nil, resolveErr
		}
		if workspace.UUID == "" && workspace.ID == "" {
			// allowUnresolved: return the project even when the caller scoped a
			// workspace that doesn't match (Cortex injects workspace_id on tools).
			// Downstream uses project UUID and can omit workspace_uuid.
			if allowUnresolved {
				return workspaceReference{}, normalizedProject, nil
			}
			continue
		}
		return workspace, normalizedProject, nil
	}

	return workspaceReference{}, nil, nil
}

func normalizeCluster(cluster map[string]interface{}, workspace map[string]interface{}) map[string]interface{} {
	base := cluster
	if nested, ok := lookupValue(cluster, "Cluster", "cluster").(map[string]interface{}); ok {
		base = nested
	}

	normalized := make(map[string]interface{}, len(cluster)+len(base)+6)
	for key, value := range cluster {
		normalized[key] = value
	}
	for key, value := range base {
		normalized[key] = value
	}
	if _, ok := normalized["UUID"]; !ok {
		if uuid := extractString(lookupValue(base, "UUID", "uuid", "ClusterUUID", "cluster_uuid")); uuid != "" {
			normalized["UUID"] = uuid
		}
	}
	if _, ok := normalized["ID"]; !ok {
		if id := extractString(lookupValue(base, "ID", "id")); id != "" {
			normalized["ID"] = id
		}
	}
	if _, ok := normalized["Name"]; !ok {
		if name := extractString(lookupValue(base, "Name", "name")); name != "" {
			normalized["Name"] = name
		}
	}
	if _, ok := normalized["NameSlug"]; !ok {
		if nameSlug := extractString(lookupValue(base, "NameSlug", "name_slug", "Slug", "slug")); nameSlug != "" {
			normalized["NameSlug"] = nameSlug
		}
	}
	if _, ok := normalized["WorkspaceUUID"]; !ok {
		if workspaceUUID := extractString(lookupValue(base, "WorkspaceUUID", "workspace_uuid")); workspaceUUID != "" {
			normalized["WorkspaceUUID"] = workspaceUUID
		} else if workspaceUUID := extractString(lookupValue(workspace, "UUID", "uuid")); workspaceUUID != "" {
			normalized["WorkspaceUUID"] = workspaceUUID
		}
	}
	if _, ok := normalized["Location"]; !ok {
		if location := extractLocationValue(base); location != "" {
			normalized["Location"] = location
		} else if location := extractLocationValue(workspace); location != "" {
			normalized["Location"] = location
		}
	}
	if _, ok := normalized["CountryCode"]; !ok {
		if countryCode := extractString(lookupValue(base, "CountryCode", "country_code")); countryCode != "" {
			normalized["CountryCode"] = countryCode
		} else if countryCode := extractString(lookupValue(workspace, "CountryCode", "country_code")); countryCode != "" {
			normalized["CountryCode"] = countryCode
		}
	}
	return normalized
}

func normalizeServer(cluster map[string]interface{}, workspace workspaceReference) map[string]interface{} {
	workspacePayload := map[string]interface{}{}
	if workspace.UUID != "" {
		workspacePayload["UUID"] = workspace.UUID
	}
	if workspace.ID != "" {
		workspacePayload["ID"] = workspace.ID
	}

	normalizedCluster := normalizeCluster(cluster, workspacePayload)
	status := extractString(lookupValue(normalizedCluster, "Status", "status"))
	if status == "" {
		switch strings.ToLower(extractString(lookupValue(normalizedCluster, "IsActive", "is_active"))) {
		case "true":
			status = "active"
		case "false":
			status = "inactive"
		}
	}

	server := map[string]interface{}{}
	if id := extractString(lookupValue(normalizedCluster, "ID", "id")); id != "" {
		server["id"] = id
	}
	if uuid := clusterIdentity(normalizedCluster); uuid != "" {
		server["uuid"] = uuid
	}
	if name := extractString(lookupValue(normalizedCluster, "Name", "name")); name != "" {
		server["name"] = name
	}
	if provider := extractString(lookupValue(normalizedCluster, "CloudProvider", "cloudProvider", "cloud_provider", "Provider", "provider")); provider != "" {
		server["provider"] = provider
	}
	if region := extractString(lookupValue(normalizedCluster, "Region", "region")); region != "" {
		server["region"] = region
	}
	if status != "" {
		server["status"] = status
	}
	if workspaceUUID := clusterWorkspaceUUID(normalizedCluster, workspace); workspaceUUID != "" {
		server["workspace_id"] = workspaceUUID
	}
	if createdAt := lookupValue(normalizedCluster, "CreatedAt", "created_at"); createdAt != nil {
		server["created_at"] = createdAt
	}
	if updatedAt := lookupValue(normalizedCluster, "UpdatedAt", "updated_at"); updatedAt != nil {
		server["updated_at"] = updatedAt
	}
	return server
}

func clusterIdentity(cluster map[string]interface{}) string {
	for _, key := range []string{"UUID", "uuid", "ClusterUUID", "cluster_uuid", "ID", "id"} {
		if value := extractString(lookupValue(cluster, key)); value != "" {
			return value
		}
	}
	return ""
}

func clusterMatchesIdentifier(cluster map[string]interface{}, identifier string) bool {
	for _, key := range []string{"UUID", "uuid", "ClusterUUID", "cluster_uuid", "ID", "id", "Name", "name", "NameSlug", "name_slug", "Slug", "slug", "ServerCode", "server_code"} {
		if extractString(lookupValue(cluster, key)) == identifier {
			return true
		}
	}
	for _, key := range []string{"Name", "name", "NameSlug", "name_slug", "Slug", "slug"} {
		if strings.EqualFold(extractString(lookupValue(cluster, key)), identifier) {
			return true
		}
	}

	normalizedIdentifier := normalizeIdentifierSlug(identifier)
	if normalizedIdentifier == "" {
		return false
	}
	for _, key := range []string{"Name", "name", "NameSlug", "name_slug", "Slug", "slug", "ServerCode", "server_code"} {
		if normalizeIdentifierSlug(extractString(lookupValue(cluster, key))) == normalizedIdentifier {
			return true
		}
	}
	return false
}

func clusterWorkspaceUUID(cluster map[string]interface{}, workspace workspaceReference) string {
	candidates := []string{
		extractString(lookupValue(cluster, "WorkspaceUUID", "workspace_uuid")),
		workspace.UUID,
		workspace.ID,
		extractString(lookupValue(cluster, "WorkspaceID", "workspace_id")),
	}
	for _, candidate := range candidates {
		if isLikelyUUID(candidate) {
			return candidate
		}
	}
	for _, candidate := range candidates {
		if isUsableWorkspaceIdentifier(candidate) {
			return candidate
		}
	}
	return ""
}

func normalizeCostLocation(value string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(value))
	switch trimmed {
	case "":
		return ""
	case "NG", "NGA", "NGR":
		return "NGR"
	case "US", "USA":
		return "USA"
	default:
		return trimmed
	}
}

func extractLocationValue(payload map[string]interface{}) string {
	if payload == nil {
		return ""
	}
	for _, key := range []string{"Location", "location", "CountryCode", "country_code", "Country", "country"} {
		if value := normalizeCostLocation(extractString(lookupValue(payload, key))); value != "" {
			return value
		}
	}
	for _, key := range []string{"User", "user", "Owner", "owner"} {
		nested, ok := lookupValue(payload, key).(map[string]interface{})
		if !ok {
			continue
		}
		if value := extractLocationValue(nested); value != "" {
			return value
		}
	}
	return ""
}

func normalizeClusterCostResponse(resp map[string]interface{}) map[string]interface{} {
	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		return resp
	}
	if _, ok := data["costs"]; ok {
		return resp
	}
	if total, ok := data["total"]; ok {
		data["costs"] = total
	}
	return resp
}

func isClusterCostAllocationFetchError(err error) bool {
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.Response == nil {
		return false
	}
	if apiErr.Response.StatusCode != http.StatusBadRequest {
		return false
	}
	message := strings.ToLower(strings.TrimSpace(apiErr.Message))
	return strings.Contains(message, "error fetching cost alloction") || strings.Contains(message, "error fetching cost allocation")
}

func (s *Server) fetchClustersForWorkspaceReference(ctx context.Context, workspace workspaceReference) ([]map[string]interface{}, string, string, error) {
	identifiers := workspaceReferenceIdentifiers(workspace)
	var lastErr error
	for _, identifier := range identifiers {
		clusters, status, message, err := s.fetchWorkspaceClusters(ctx, identifier)
		if err == nil {
			return clusters, status, message, nil
		}
		if !isWorkspaceProjectsFallbackError(err) {
			return nil, "", "", err
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, "", "", lastErr
	}
	return []map[string]interface{}{}, "success", "", nil
}

func (s *Server) fetchWorkspaceClusters(ctx context.Context, workspaceID string) ([]map[string]interface{}, string, string, error) {
	req, err := s.client.NewRequest(http.MethodGet, fmt.Sprintf("workspace/fetch/%s", workspaceID), nil)
	if err != nil {
		return nil, "", "", err
	}

	var envelope struct {
		Success bool            `json:"success,omitempty"`
		Status  string          `json:"status,omitempty"`
		Message string          `json:"message,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if _, err := s.client.Do(ctx, req, &envelope); err != nil {
		return nil, "", "", err
	}

	clusters, err := parseWorkspaceClusters(envelope.Data)
	if err != nil {
		return nil, "", "", err
	}
	return clusters, envelopeStatus(envelope.Status, envelope.Success), envelope.Message, nil
}

func parseWorkspaceClusters(data json.RawMessage) ([]map[string]interface{}, error) {
	workspace, err := extractWorkspacePayload(data)
	if err != nil {
		return nil, err
	}

	clusters := mapSliceValue(workspace, "clusters", "Clusters")
	normalized := make([]map[string]interface{}, 0, len(clusters))
	for _, cluster := range clusters {
		normalized = append(normalized, normalizeCluster(cluster, workspace))
	}
	return normalized, nil
}

func (s *Server) findClusterReference(ctx context.Context, clusterID, workspaceID string) (workspaceReference, map[string]interface{}, error) {
	var (
		workspaces []workspaceReference
		err        error
	)
	if workspaceID != "" {
		workspace, resolveErr := s.resolveWorkspaceReference(ctx, workspaceID)
		if resolveErr != nil {
			return workspaceReference{}, nil, resolveErr
		}
		workspaces = []workspaceReference{workspace}
	} else {
		workspaces, _, _, err = s.listWorkspaceReferences(ctx)
		if err != nil {
			return workspaceReference{}, nil, err
		}
	}

	for _, workspace := range workspaces {
		clusters, _, _, fetchErr := s.fetchClustersForWorkspaceReference(ctx, workspace)
		if fetchErr != nil {
			if isWorkspaceProjectsFallbackError(fetchErr) {
				continue
			}
			return workspaceReference{}, nil, fetchErr
		}
		for _, cluster := range clusters {
			if clusterMatchesIdentifier(cluster, clusterID) {
				return workspace, cluster, nil
			}
		}
	}

	return workspaceReference{}, nil, nil
}

func paginateProjects(projects []map[string]interface{}, page, limit int) []map[string]interface{} {
	if limit <= 0 {
		return projects
	}
	if page <= 0 {
		page = 1
	}

	start := (page - 1) * limit
	if start >= len(projects) {
		return []map[string]interface{}{}
	}

	end := start + limit
	if end > len(projects) {
		end = len(projects)
	}

	return projects[start:end]
}

func mapSliceValue(payload map[string]interface{}, keys ...string) []map[string]interface{} {
	value := lookupValue(payload, keys...)
	slice, ok := value.([]interface{})
	if !ok {
		return []map[string]interface{}{}
	}

	items := make([]map[string]interface{}, 0, len(slice))
	for _, item := range slice {
		if asMap, ok := item.(map[string]interface{}); ok {
			items = append(items, asMap)
		}
	}
	return items
}

func asMapSlice(data json.RawMessage) ([]map[string]interface{}, error) {
	var slice []map[string]interface{}
	if err := json.Unmarshal(data, &slice); err != nil {
		return nil, err
	}
	return slice, nil
}

func lookupValue(payload map[string]interface{}, keys ...string) interface{} {
	for _, key := range keys {
		if value, ok := payload[key]; ok {
			return value
		}
	}
	return nil
}

func extractString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		return fmt.Sprintf("%v", typed)
	}
}

func isUsableWorkspaceIdentifier(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "0" || trimmed == "0.0" || trimmed == "<nil>" {
		return false
	}
	return true
}

func isLikelyUUID(value string) bool {
	trimmed := strings.TrimSpace(value)
	return len(trimmed) >= 32 && strings.Count(trimmed, "-") == 4
}

func responseStatus(status string) string {
	if status != "" {
		return status
	}
	return "success"
}

func envelopeStatus(status string, success bool) string {
	if status != "" {
		return status
	}
	if success {
		return "success"
	}
	return "error"
}

func isWorkspaceProjectsFallbackError(err error) bool {
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.Response == nil {
		return false
	}
	switch apiErr.Response.StatusCode {
	case http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound:
		return true
	default:
		return false
	}
}

func isServerFetchFallbackError(err error) bool {
	if isWorkspaceProjectsFallbackError(err) {
		return true
	}
	return strings.Contains(strings.ToLower(strings.TrimSpace(err.Error())), "no cluster data returned")
}

func isProjectLogsRetryableError(err error) bool {
	if isWorkspaceProjectsFallbackError(err) {
		return true
	}
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.Response == nil {
		return false
	}
	return apiErr.Response.StatusCode >= http.StatusInternalServerError
}

func isProjectDeploymentRetryableError(err error) bool {
	if isWorkspaceProjectsFallbackError(err) {
		return true
	}
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.Response == nil {
		return false
	}
	return apiErr.Response.StatusCode >= http.StatusInternalServerError
}

func projectLogIdentifiers(project map[string]interface{}) []string {
	identifiers := make([]string, 0, 6)
	for _, key := range []string{"UUID", "uuid", "ID", "id", "NameSlug", "name_slug", "Slug", "slug", "ProjectSlug", "project_slug", "Name", "name"} {
		identifiers = appendUniqueString(identifiers, extractString(lookupValue(project, key)))
	}
	return identifiers
}

func isBillingWorkspaceRequiredError(err error) bool {
	var apiErr *pipeops.ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.Response == nil {
		return false
	}
	if apiErr.Response.StatusCode != http.StatusBadRequest {
		return false
	}
	message := strings.ToLower(strings.TrimSpace(apiErr.Message))
	return strings.Contains(message, "workspace")
}

func appendUniqueString(values []string, value string) []string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return values
	}
	for _, existing := range values {
		if existing == trimmed {
			return values
		}
	}
	return append(values, trimmed)
}

func (s *Server) getProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req getProjectArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	workspaceUUID := ""
	if req.WorkspaceID != "" {
		workspace, err := s.resolveWorkspaceReference(ctx, req.WorkspaceID)
		if err != nil {
			return nil, err
		}
		workspaceUUID = projectWorkspaceUUID(nil, workspace)
	}

	projectResponseUsable := func(resp *pipeops.ProjectResponse) bool {
		if resp == nil {
			return false
		}
		// HTTP 204 / empty body decodes to a zero Project — treat as unusable
		// so we fall back to list metadata instead of "ID only" payloads.
		return strings.TrimSpace(resp.Data.Project.UUID) != "" ||
			strings.TrimSpace(resp.Data.Project.Name) != "" ||
			strings.TrimSpace(resp.Data.Project.ID.String()) != ""
	}

	var directErr error
	if isLikelyDirectProjectIdentifier(req.ProjectID) {
		var (
			resp *pipeops.ProjectResponse
			err  error
		)
		if workspaceUUID != "" {
			resp, _, err = s.client.Projects.Get(ctx, req.ProjectID, &pipeops.ProjectGetOptions{WorkspaceUUID: workspaceUUID})
		} else {
			resp, _, err = s.client.Projects.Get(ctx, req.ProjectID)
		}
		if err == nil && projectResponseUsable(resp) {
			return jsonResult(resp)
		}
		if err != nil && !isWorkspaceProjectsFallbackError(err) {
			return nil, err
		}
		directErr = err
	}

	workspace, project, err := s.findProjectReferenceWithFallback(ctx, req.ProjectID, req.WorkspaceID, true)
	if err != nil {
		return nil, err
	}
	if project == nil {
		if directErr != nil {
			return nil, directErr
		}
		return nil, fmt.Errorf("project %q not found", req.ProjectID)
	}

	resolvedProjectID := projectIdentity(project)
	resolvedWorkspaceUUID := projectWorkspaceUUID(project, workspace)
	if resolvedProjectID != "" {
		var (
			resp *pipeops.ProjectResponse
			err  error
		)
		if resolvedWorkspaceUUID != "" {
			resp, _, err = s.client.Projects.Get(ctx, resolvedProjectID, &pipeops.ProjectGetOptions{WorkspaceUUID: resolvedWorkspaceUUID})
		} else {
			resp, _, err = s.client.Projects.Get(ctx, resolvedProjectID)
		}
		if err == nil && projectResponseUsable(resp) {
			return jsonResult(resp)
		}
		if err != nil && !isWorkspaceProjectsFallbackError(err) {
			return nil, err
		}
	}

	return jsonResult(map[string]interface{}{
		"status":  "success",
		"message": "project resolved from list (direct fetch returned empty or incomplete payload; cluster may be missing)",
		"data": map[string]interface{}{
			"project": project,
		},
	})
}

func (s *Server) createProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	name, err := requiredString(args, "name")
	if err != nil {
		return nil, err
	}
	username, err := requiredString(args, "username")
	if err != nil {
		return nil, err
	}
	source, err := requiredString(args, "source")
	if err != nil {
		return nil, err
	}
	repository, err := requiredString(args, "repository")
	if err != nil {
		return nil, err
	}
	branch, err := requiredString(args, "branch")
	if err != nil {
		return nil, err
	}

	clusterUUID := firstNonEmptyString(
		optionalStringArg(args, "cluster_uuid"),
		optionalStringArg(args, "clusterUUID"),
		optionalStringArg(args, "server_id"), // legacy alias
	)
	if clusterUUID == "" {
		return nil, fmt.Errorf("cluster_uuid is required (server_id is accepted as a legacy alias)")
	}

	envUUID := firstNonEmptyString(
		optionalStringArg(args, "environment_uuid"),
		optionalStringArg(args, "environment_id"), // legacy alias
	)
	if envUUID == "" {
		return nil, fmt.Errorf("environment_uuid is required (environment_id is accepted as a legacy alias)")
	}

	// Prefer client-supplied environment; SDK ApplyCreateProjectDefaults fills "development" if empty.
	environment := optionalStringArg(args, "environment")

	// workspace_uuid is required by POST /project/create — never omit.
	// Resolve from workspace_id / workspace_uuid args, else first workspace.
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	if strings.TrimSpace(workspaceUUID) == "" {
		return nil, fmt.Errorf("workspace_uuid is required")
	}

	buildMethod := optionalStringArg(args, "build_method")
	buildCommand := optionalStringArg(args, "build_command")
	runCommand := firstNonEmptyString(
		optionalStringArg(args, "run_command"),
		optionalStringArg(args, "start_command"), // legacy alias
	)

	buildSettings := pipeops.CreateProjectBuildSettings{
		BuildMethod:  buildMethod,
		BuildCommand: buildCommand,
		RunCommand:   runCommand,
	}
	if nested, ok := args["build_settings"].(map[string]interface{}); ok && nested != nil {
		// Nested object fields override top-level build_* when set (client explicit wins).
		mergeCreateProjectBuildSettings(&buildSettings, nested)
	}

	var networkSettings []pipeops.CreateProjectNetworkSetting
	if port, ok := optionalInt32Arg(args, "port"); ok && port > 0 {
		// Protocol/Public/AutoHTTPS defaults applied by SDK ApplyCreateProjectDefaults.
		networkSettings = []pipeops.CreateProjectNetworkSetting{
			{Port: port, Protocol: optionalStringArg(args, "protocol")},
		}
	} else if buildSettings.Worker == nil || !*buildSettings.Worker {
		// Web apps need a network entry; controller rejects empty networkSettings.
		return nil, fmt.Errorf("port is required for web apps (maps to networkSettings[].Port and PORT env)")
	}

	// Client env_vars win; SDK injects PORT only if missing and network port is set.
	envVariables := createProjectEnvVarsFromArgs(args)

	// Expand short owner/repo before Create so the control plane stores a
	// cloneable URL even if an older API path skips server-side expand.
	// ProjectService.Create also applies CanonicalizeRepository (prefer-client).
	repository = pipeops.CanonicalizeRepository(repository, source)

	req := &pipeops.CreateProjectRequest{
		Name:               name,
		Username:           username,
		Source:             source, // empty → github via ApplyCreateProjectDefaults
		Repository:         repository,
		Branch:             branch,
		ClusterUUID:        clusterUUID,
		EnvironmentUUID:    envUUID,
		Environment:        environment,
		WorkspaceUUID:      workspaceUUID,
		CommitURL:          optionalStringArg(args, "commit_url"),
		CommitSha:          optionalStringArg(args, "commit_sha"),
		RepositoryLanguage: firstNonEmptyString(optionalStringArg(args, "language"), optionalStringArg(args, "repository_language")),
		RawLanguage:        optionalStringArg(args, "raw_language"),
		Framework:          optionalStringArg(args, "framework"),
		GitlabID:           optionalStringArg(args, "gitlab_id"),
		ClusterVersion:     optionalStringArg(args, "cluster_version"),
		CustomDomainName:   optionalStringArg(args, "custom_domain_name"),
		PostStart:          optionalStringArg(args, "post_start"),
		WorkerRunCommand:   optionalStringArg(args, "worker_run_command"),
		BuildSettings:      buildSettings,
		NetworkSettings:    networkSettings,
		EnvVariables:       envVariables,
		Kind:               optionalStringArg(args, "kind"),
		ProjectType:        firstNonEmptyString(optionalStringArg(args, "project_type"), optionalStringArg(args, "projectType")),
	}

	// Create applies prefer-client defaults (PORT, worker, protocol, source, environment, …).
	resp, _, err := s.client.Projects.Create(ctx, req)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func firstNonEmptyString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func optionalStringArg(args map[string]interface{}, key string) string {
	if args == nil {
		return ""
	}
	value, ok := args[key]
	if !ok || value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func optionalInt32Arg(args map[string]interface{}, key string) (int32, bool) {
	if args == nil {
		return 0, false
	}
	value, ok := args[key]
	if !ok || value == nil {
		return 0, false
	}
	switch v := value.(type) {
	case int:
		return int32(v), true
	case int32:
		return v, true
	case int64:
		return int32(v), true
	case float64:
		return int32(v), true
	case float32:
		return int32(v), true
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int32(i), true
	default:
		return 0, false
	}
}

func createProjectEnvVarsFromArgs(args map[string]interface{}) []pipeops.CreateProjectEnvVar {
	// Prefer map form env_vars; also accept env_variables array of {key,value}.
	if raw, ok := args["env_vars"]; ok && raw != nil {
		switch m := raw.(type) {
		case map[string]interface{}:
			out := make([]pipeops.CreateProjectEnvVar, 0, len(m))
			for k, v := range m {
				out = append(out, pipeops.CreateProjectEnvVar{
					Key:   k,
					Value: fmt.Sprint(v),
				})
			}
			return out
		case map[string]string:
			out := make([]pipeops.CreateProjectEnvVar, 0, len(m))
			for k, v := range m {
				out = append(out, pipeops.CreateProjectEnvVar{Key: k, Value: v})
			}
			return out
		}
	}

	if raw, ok := args["env_variables"].([]interface{}); ok {
		out := make([]pipeops.CreateProjectEnvVar, 0, len(raw))
		for _, item := range raw {
			entry, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			key := firstNonEmptyString(optionalStringArg(entry, "key"), optionalStringArg(entry, "Key"))
			if key == "" {
				continue
			}
			value := firstNonEmptyString(optionalStringArg(entry, "value"), optionalStringArg(entry, "Value"))
			out = append(out, pipeops.CreateProjectEnvVar{Key: key, Value: value})
		}
		return out
	}

	// Never omit: empty slice is fine (SDK also normalizes nil → []).
	return []pipeops.CreateProjectEnvVar{}
}

func mergeCreateProjectBuildSettings(dst *pipeops.CreateProjectBuildSettings, nested map[string]interface{}) {
	if dst == nil || nested == nil {
		return
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "type"), optionalStringArg(nested, "Type")); v != "" {
		dst.Type = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "build_method"), optionalStringArg(nested, "buildMethod")); v != "" {
		dst.BuildMethod = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "build_command"), optionalStringArg(nested, "buildCommand")); v != "" {
		dst.BuildCommand = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "run_command"), optionalStringArg(nested, "runCommand")); v != "" {
		dst.RunCommand = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "build_path"), optionalStringArg(nested, "buildPath")); v != "" {
		dst.BuildPath = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "build_directory"), optionalStringArg(nested, "buildDirectory")); v != "" {
		dst.BuildDirectory = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "builder_host"), optionalStringArg(nested, "builderHost")); v != "" {
		dst.BuilderHost = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "builder_id"), optionalStringArg(nested, "builderID")); v != "" {
		dst.BuilderID = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "build_version"), optionalStringArg(nested, "buildVersion")); v != "" {
		dst.BuildVersion = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "docker_image_url"), optionalStringArg(nested, "dockerImageURL")); v != "" {
		dst.DockerImageURL = v
	}
	if v := firstNonEmptyString(optionalStringArg(nested, "docker_path"), optionalStringArg(nested, "dockerPath")); v != "" {
		dst.DockerPath = v
	}
	if worker, ok := nested["worker"].(bool); ok {
		dst.Worker = &worker
	}
	if skip, ok := nested["skip_build"].(bool); ok {
		dst.SkipBuild = skip
	} else if skip, ok := nested["skipBuild"].(bool); ok {
		dst.SkipBuild = skip
	}
	if skip, ok := nested["skip_commit"].(bool); ok {
		dst.SkipCommit = skip
	} else if skip, ok := nested["skipCommit"].(bool); ok {
		dst.SkipCommit = skip
	}
	if use, ok := nested["use_docker_image"].(bool); ok {
		dst.UseDockerImage = use
	} else if use, ok := nested["useDockerImage"].(bool); ok {
		dst.UseDockerImage = use
	}
	if noCache, ok := nested["no_cache"].(bool); ok {
		dst.NoCache = noCache
	} else if noCache, ok := nested["noCache"].(bool); ok {
		dst.NoCache = noCache
	}
}

func (s *Server) updateProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateProjectArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	resp, _, err := s.client.Projects.Update(ctx, req.ProjectID, &pipeops.UpdateProjectRequest{
		Name:         req.Name,
		Description:  req.Description,
		BuildCommand: req.BuildCommand,
		StartCommand: req.StartCommand,
		Port:         req.Port,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectID, err := requiredString(args, "project_id")
	if err != nil {
		return nil, err
	}

	if _, err := s.client.Projects.Delete(ctx, projectID); err != nil {
		return nil, err
	}
	return textResult("Project deleted successfully"), nil
}

func (s *Server) deployProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectID, err := requiredString(args, "project_id")
	if err != nil {
		return nil, err
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}

	noCache := false
	if value, ok := args["no_cache"]; ok {
		var valid bool
		noCache, valid = value.(bool)
		if !valid {
			return nil, fmt.Errorf("no_cache must be a boolean")
		}
	}

	force := false
	if value, ok := args["force"]; ok {
		var valid bool
		force, valid = value.(bool)
		if !valid {
			return nil, fmt.Errorf("force must be a boolean")
		}
	}

	// A deploy whose response is lost may still have started. The key makes
	// a retry of the same call, by the SDK or by the agent, run it once.
	// Hash the workspace as the caller gave it, not the resolved UUID: a
	// numeric id or an omitted workspace can resolve differently on a retry.
	key, err := s.deployIdempotencyKey("deploy_project", map[string]any{
		"project": projectID, "workspace": optionalWorkspaceIDArg(args), "no_cache": noCache,
	}, deployRetryWindow, force)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Projects.Deploy(withDeployKey(ctx, key), projectID, &pipeops.ProjectDeployOptions{
		WorkspaceUUID: workspaceUUID,
		NoCache:       noCache,
	})
	if err != nil {
		if starting := deployStillStarting(err, "This deploy"); starting != nil {
			return nil, starting
		}
		msg := err.Error()
		if strings.Contains(strings.ToLower(msg), "cluster") && strings.Contains(strings.ToLower(msg), "not found") {
			return nil, fmt.Errorf("deploy failed: project cluster is missing or deleted (%s). Re-bind the project to a live server/cluster before redeploying", msg)
		}
		return nil, err
	}
	if replayedDeploy(resp) {
		return textResult("Deployment triggered. This request matched an identical recent deploy_project call (possibly a retry of this one), so it ran once rather than twice. Do not retry. Use force only if you want an additional, separate deploy."), nil
	}
	return textResult("Deployment triggered successfully"), nil
}

func (s *Server) deployProjectFromImageTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req deployProjectFromImageArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if req.ContainerImage == "" {
		return nil, fmt.Errorf("container_image is required")
	}
	if req.Port == 0 {
		return nil, fmt.Errorf("port is required")
	}
	if req.VCPU == 0 {
		return nil, fmt.Errorf("vcpu is required")
	}
	if req.Memory.Value == 0 || req.Memory.Unit == "" {
		return nil, fmt.Errorf("memory is required")
	}
	serverID := req.ServerID
	if serverID == "" {
		serverID = req.ClusterID
	}
	if serverID == "" {
		return nil, fmt.Errorf("server_id is required")
	}
	if req.EnvironmentID == "" {
		return nil, fmt.Errorf("environment_id is required")
	}
	if req.WorkspaceID == "" {
		return nil, fmt.Errorf("workspace_id is required")
	}

	workspaceUUID, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}

	deployReq := &pipeops.DeployFromImageRequest{
		Name:               req.Name,
		ContainerImage:     req.ContainerImage,
		ImageTag:           req.ImageTag,
		ExternalRegistryID: req.ExternalRegistryID,
		Port:               req.Port,
		EnvVariables:       req.EnvVariables,
		Replicas:           req.Replicas,
		VCPU:               req.VCPU,
		Memory: pipeops.DeployFromImageMemory{
			Value: req.Memory.Value,
			Unit:  req.Memory.Unit,
		},
		ClusterUUID:     serverID,
		EnvironmentUUID: req.EnvironmentID,
		WorkspaceUUID:   workspaceUUID,
		Preset:          req.Preset,
	}
	// Same contract as the API's body fingerprint for this route: an
	// identical request is one deployment, with no time limit of our own.
	// Hash the workspace as given (see deploy_project).
	keyed := *deployReq
	keyed.WorkspaceUUID = req.WorkspaceID
	key, err := s.deployIdempotencyKey("deploy_project_from_image", &keyed, 0, req.Force)
	if err != nil {
		return nil, err
	}
	resp, httpResp, err := s.client.Projects.DeployFromImage(withDeployKey(ctx, key), deployReq)
	if err != nil {
		if starting := deployStillStarting(err, "This deployment"); starting != nil {
			return nil, starting
		}
		return nil, err
	}
	if replayedDeploy(httpResp) {
		return jsonResult(map[string]any{
			"note":   "Deployment created. This request matched an identical earlier deploy_project_from_image call (possibly a retry of this one), so it ran once. Do not retry. Use force only if you want an additional, separate deployment.",
			"result": resp,
		})
	}
	return jsonResult(resp)
}

func (s *Server) restartProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectID, err := requiredString(args, "project_id")
	if err != nil {
		return nil, err
	}
	// Control plane has no /restart route; thin redeploy rolls the deployment.
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	if _, err := s.client.Projects.Restart(ctx, projectID, &pipeops.ProjectDeployOptions{WorkspaceUUID: workspaceUUID}); err != nil {
		return nil, err
	}
	return textResult("Project restart triggered (redeploy)"), nil
}

func (s *Server) stopProjectTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectID, err := requiredString(args, "project_id")
	if err != nil {
		return nil, err
	}
	// Control plane has no /stop route; scaling replicas to 0 pauses the app.
	if _, err := s.client.Projects.Stop(ctx, projectID); err != nil {
		return nil, err
	}
	return textResult("Project stop triggered (replicas scaled to 0)"), nil
}

func (s *Server) getProjectLogsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var request projectLogsArgs
	if err := decodeArguments(args, &request); err != nil {
		return nil, err
	}
	if request.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	buildLogsOptions := func(workspaceUUID string) *pipeops.LogsOptions {
		return &pipeops.LogsOptions{
			App:           "project",
			WorkspaceUUID: workspaceUUID,
			StartTime:     request.StartTime,
			EndTime:       request.EndTime,
			Limit:         request.Limit,
			Search:        request.Search,
		}
	}

	tryLogs := func(projectIdentifiers []string, workspaceUUIDs []string) (interface{}, error) {
		if len(workspaceUUIDs) == 0 {
			workspaceUUIDs = []string{""}
		}

		attempted := make(map[string]struct{})
		var lastErr error
		for _, projectIdentifier := range projectIdentifiers {
			projectIdentifier = strings.TrimSpace(projectIdentifier)
			if projectIdentifier == "" {
				continue
			}
			for _, workspaceUUID := range workspaceUUIDs {
				workspaceUUID = strings.TrimSpace(workspaceUUID)
				attemptKey := projectIdentifier + "|" + workspaceUUID
				if _, ok := attempted[attemptKey]; ok {
					continue
				}
				attempted[attemptKey] = struct{}{}

				resp, err := s.requestProjectLogs(ctx, projectIdentifier, buildLogsOptions(workspaceUUID), workspaceUUID != "")
				if err == nil {
					return jsonResult(resp)
				}
				if !isProjectLogsRetryableError(err) {
					return nil, err
				}
				lastErr = err
			}
		}
		return nil, lastErr
	}

	explicitWorkspaceUUID := ""
	if request.WorkspaceID != "" {
		workspace, err := s.resolveWorkspaceReference(ctx, request.WorkspaceID)
		if err != nil {
			return nil, err
		}
		explicitWorkspaceUUID = projectWorkspaceUUID(nil, workspace)
	}

	var directErr error
	if isLikelyDirectProjectIdentifier(request.ProjectID) {
		directWorkspaceUUIDs := []string{}
		if explicitWorkspaceUUID != "" {
			directWorkspaceUUIDs = append(directWorkspaceUUIDs, explicitWorkspaceUUID)
		}
		directWorkspaceUUIDs = append(directWorkspaceUUIDs, "")

		result, err := tryLogs([]string{request.ProjectID}, directWorkspaceUUIDs)
		if err == nil && result != nil {
			return result, nil
		}
		if err != nil {
			if !isProjectLogsRetryableError(err) {
				return nil, err
			}
			directErr = err
		}
	}

	workspace, project, err := s.findProjectReference(ctx, request.ProjectID, request.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		if directErr != nil {
			return nil, directErr
		}
		return nil, fmt.Errorf("project %q not found", request.ProjectID)
	}

	workspaceUUIDs := []string{}
	if resolvedWorkspaceUUID := projectWorkspaceUUID(project, workspace); resolvedWorkspaceUUID != "" {
		workspaceUUIDs = append(workspaceUUIDs, resolvedWorkspaceUUID)
	}
	if explicitWorkspaceUUID != "" {
		workspaceUUIDs = append(workspaceUUIDs, explicitWorkspaceUUID)
	}
	workspaceUUIDs = append(workspaceUUIDs, "")

	result, err := tryLogs(projectLogIdentifiers(project), workspaceUUIDs)
	if err == nil && result != nil {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	if directErr != nil {
		return nil, directErr
	}
	return nil, fmt.Errorf("project %q not found", request.ProjectID)
}

func (s *Server) getProjectBuildLogsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var request projectBuildLogsArgs
	if err := decodeArguments(args, &request); err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.ProjectID) == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	// Only pass workspace_uuid when the caller set it. Auto-picking the "first"
	// workspace breaks build-logs on prod (403 HTML) when it does not match the
	// project's workspace tenancy middleware.
	var workspaceUUID string
	if strings.TrimSpace(request.WorkspaceID) != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, request.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		workspaceUUID = ws
	}

	resp, _, err := s.client.Projects.GetBuildLogs(ctx, request.ProjectID, &pipeops.BuildLogsOptions{
		WorkspaceUUID:  workspaceUUID,
		DeploymentUUID: request.DeploymentUUID,
		BuildSha:       request.BuildSha,
		Stage:          request.Stage,
		Limit:          request.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listProjectDeploymentsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req projectDeploymentsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	resp, project, err := s.requestProjectDeploymentCollectionWithFallback(ctx, req.ProjectID, req.WorkspaceID, func(ctx context.Context, projectID, workspaceUUID string) (map[string]interface{}, error) {
		return s.requestProjectDeployments(ctx, projectID, workspaceUUID, req.FilterBy, req.Page, req.Limit)
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(attachProjectToCollectionResponse(resp, project))
}

func (s *Server) listProjectDeploymentHistoryTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req projectDeploymentsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	resp, project, err := s.requestProjectDeploymentCollectionWithFallback(ctx, req.ProjectID, req.WorkspaceID, func(ctx context.Context, projectID, workspaceUUID string) (map[string]interface{}, error) {
		return s.requestProjectDeploymentHistory(ctx, projectID, workspaceUUID, req.Page, req.Limit)
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(attachProjectToCollectionResponse(resp, project))
}

type projectAuditLogsArgs struct {
	ProjectID     string `json:"project_id"`
	WorkspaceID   string `json:"workspace_id,omitempty"`
	Action        string `json:"action,omitempty"`
	ActorType     string `json:"actor_type,omitempty"`
	ActorUserUUID string `json:"actor_user_uuid,omitempty"`
	Category      string `json:"category,omitempty"`
	Search        string `json:"search,omitempty"`
	From          string `json:"from,omitempty"`
	To            string `json:"to,omitempty"`
	Limit         int    `json:"limit,omitempty"`
	Offset        int    `json:"offset,omitempty"`
}

type workspaceAuditLogsArgs struct {
	WorkspaceID   string `json:"workspace_id,omitempty"`
	ProjectID     string `json:"project_id,omitempty"`
	Action        string `json:"action,omitempty"`
	ActorType     string `json:"actor_type,omitempty"`
	ActorUserUUID string `json:"actor_user_uuid,omitempty"`
	Category      string `json:"category,omitempty"`
	Search        string `json:"search,omitempty"`
	From          string `json:"from,omitempty"`
	To            string `json:"to,omitempty"`
	Limit         int    `json:"limit,omitempty"`
	Offset        int    `json:"offset,omitempty"`
}

func projectUUIDFromReference(project map[string]interface{}, fallback string) string {
	if project != nil {
		for _, key := range []string{"uuid", "UUID", "id", "ID"} {
			if v, ok := project[key].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return strings.TrimSpace(fallback)
}

func (s *Server) listProjectAuditLogsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req projectAuditLogsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ProjectID) == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	projectUUID := strings.TrimSpace(req.ProjectID)
	// Resolve name/slug → UUID when possible so audit route (project uuid) works.
	if _, project, err := s.findProjectReferenceWithFallback(ctx, req.ProjectID, req.WorkspaceID, true); err == nil && project != nil {
		if resolved := projectUUIDFromReference(project, ""); resolved != "" {
			projectUUID = resolved
		}
	}

	resp, _, err := s.client.AuditLogs.ListProject(ctx, projectUUID, &pipeops.ProjectAuditLogListOptions{
		Action:        strings.TrimSpace(req.Action),
		ActorUserUUID: strings.TrimSpace(req.ActorUserUUID),
		ActorType:     strings.TrimSpace(req.ActorType),
		Category:      strings.TrimSpace(req.Category),
		Search:        strings.TrimSpace(req.Search),
		From:          strings.TrimSpace(req.From),
		To:            strings.TrimSpace(req.To),
		Limit:         req.Limit,
		Offset:        req.Offset,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listWorkspaceAuditLogsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req workspaceAuditLogsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (pass workspace_id)", err)
	}

	projectUUID := strings.TrimSpace(req.ProjectID)
	if projectUUID != "" {
		if _, project, findErr := s.findProjectReferenceWithFallback(ctx, req.ProjectID, workspaceUUID, true); findErr == nil && project != nil {
			if resolved := projectUUIDFromReference(project, ""); resolved != "" {
				projectUUID = resolved
			}
		}
	}

	resp, _, err := s.client.AuditLogs.ListWorkspace(ctx, &pipeops.WorkspaceAuditLogListOptions{
		WorkspaceUUID: workspaceUUID,
		ProjectUUID:   projectUUID,
		Action:        strings.TrimSpace(req.Action),
		ActorUserUUID: strings.TrimSpace(req.ActorUserUUID),
		ActorType:     strings.TrimSpace(req.ActorType),
		Category:      strings.TrimSpace(req.Category),
		Search:        strings.TrimSpace(req.Search),
		From:          strings.TrimSpace(req.From),
		To:            strings.TrimSpace(req.To),
		Limit:         req.Limit,
		Offset:        req.Offset,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) searchProjectDeploymentsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req searchProjectDeploymentsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Search) == "" {
		return nil, fmt.Errorf("search is required")
	}

	resp, project, err := s.requestProjectDeploymentCollectionWithFallback(ctx, req.ProjectID, req.WorkspaceID, func(ctx context.Context, projectID, workspaceUUID string) (map[string]interface{}, error) {
		return s.requestProjectDeployments(ctx, projectID, workspaceUUID, req.FilterBy, req.Page, req.Limit)
	})
	if err != nil {
		return nil, err
	}
	filtered := filterDeploymentItems(responseCollectionItems(resp, "deployments"), req.Search)
	resp = setCollectionItems(resp, "deployments", filtered)
	resp = attachProjectToCollectionResponse(resp, project)
	if meta, ok := resp["meta"].(map[string]interface{}); ok {
		meta["search"] = strings.TrimSpace(req.Search)
		resp["meta"] = meta
	}
	return jsonResult(resp)
}

func (s *Server) getProjectEnvVariablesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	projectID, err := requiredString(args, "project_id")
	if err != nil {
		return nil, err
	}

	var opts *pipeops.ProjectEnvVariablesOptions
	workspaceID := firstNonEmptyString(
		optionalStringArg(args, "workspace_id"),
		optionalStringArg(args, "workspace_uuid"),
	)
	if workspaceID != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, workspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		opts = &pipeops.ProjectEnvVariablesOptions{WorkspaceUUID: ws}
	}

	resp, _, err := s.client.Projects.GetEnvVariables(ctx, projectID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateProjectEnvVariablesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var request projectEnvVariablesArgs
	if err := decodeArguments(args, &request); err != nil {
		return nil, err
	}
	if request.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	// Prefer-client default: merge so agents can set keys without wiping the full set.
	merge := true
	if request.Merge != nil {
		merge = *request.Merge
	}

	var workspaceUUID string
	if request.WorkspaceID != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, request.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		workspaceUUID = ws
	}

	resp, _, err := s.client.Projects.UpdateEnvVariables(ctx, request.ProjectID, &pipeops.EnvVariablesRequest{
		EnvVariables:  request.EnvVariables,
		Merge:         merge,
		WorkspaceUUID: workspaceUUID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateProjectDeploySettingsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var request projectDeploySettingsArgs
	if err := decodeArguments(args, &request); err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.ProjectID) == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	var workspaceUUID string
	if request.WorkspaceID != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, request.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		workspaceUUID = ws
	} else {
		ws, err := s.resolveDefaultWorkspaceUUID(ctx, args)
		if err == nil {
			workspaceUUID = ws
		}
	}

	// Prefer full HTTPS clone URLs; expand short owner/repo (same as create).
	// Source defaults to github when not provided on this tool.
	repository := pipeops.CanonicalizeRepository(request.Repository, "github")

	resp, _, err := s.client.Projects.UpdateDeploySettings(ctx, request.ProjectID, &pipeops.DeploySettingsRequest{
		AutoDeployEnabled: request.AutoDeployEnabled,
		Branch:            request.Branch,
		AutoRollback:      request.AutoRollback,
		UserName:          request.Username,
		Repository:        repository,
		WorkspaceUUID:     workspaceUUID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateProjectSecurityPolicyTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var request projectSecurityPolicyArgs
	if err := decodeArguments(args, &request); err != nil {
		return nil, err
	}
	if strings.TrimSpace(request.ProjectID) == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	var workspaceUUID string
	if request.WorkspaceID != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, request.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		workspaceUUID = ws
	} else {
		ws, err := s.resolveDefaultWorkspaceUUID(ctx, args)
		if err == nil {
			workspaceUUID = ws
		}
	}

	resp, _, err := s.client.Projects.UpdateSecurityPolicy(ctx, request.ProjectID, &pipeops.SecurityPolicyRequest{
		Enabled:       request.Enabled,
		MaxCritical:   request.MaxCritical,
		MaxHigh:       request.MaxHigh,
		MaxMedium:     request.MaxMedium,
		MaxCvssScore:  request.MaxCvssScore,
		MaxTotalVulns: request.MaxTotalVulns,
		FailOnSecrets: request.FailOnSecrets,
		WorkspaceUUID: workspaceUUID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listVCSOrganizationsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req vcsProviderArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}

	resp, err := s.requestJSON(ctx, http.MethodGet, fmt.Sprintf("project/%s/organisations", provider), nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listVCSRepositoriesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req vcsRepositoriesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.OrgName) == "" {
		return nil, fmt.Errorf("org_name is required")
	}

	path := fmt.Sprintf("project/%s/organisations/repos", provider)
	if req.Page > 0 {
		path = withQueryValues(path, map[string]string{"page": fmt.Sprintf("%d", req.Page)})
	}

	resp, err := s.requestJSON(ctx, http.MethodPost, path, map[string]interface{}{
		"org_name": strings.TrimSpace(req.OrgName),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) searchVCSRepositoriesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req vcsRepoSearchArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.OrgName) == "" {
		return nil, fmt.Errorf("org_name is required")
	}
	if strings.TrimSpace(req.RepositoryName) == "" {
		return nil, fmt.Errorf("repository_name is required")
	}

	path := fmt.Sprintf("project/%s/repo-search", provider)
	if req.Page > 0 {
		path = withQueryValues(path, map[string]string{"page": fmt.Sprintf("%d", req.Page)})
	}

	resp, err := s.requestJSON(ctx, http.MethodPost, path, map[string]interface{}{
		"org_name":        strings.TrimSpace(req.OrgName),
		"repository_name": strings.TrimSpace(req.RepositoryName),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listVCSBranchesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req vcsBranchesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.RepoFullname) == "" {
		return nil, fmt.Errorf("repo_fullname is required")
	}

	path := fmt.Sprintf("project/%s/branches", provider)
	if strings.TrimSpace(req.Search) != "" {
		path = withQueryValues(path, map[string]string{"search": strings.TrimSpace(req.Search)})
	}

	body := map[string]interface{}{
		"repo_fullname": strings.TrimSpace(req.RepoFullname),
	}
	if strings.TrimSpace(req.Visibility) != "" {
		body["visibility"] = strings.TrimSpace(req.Visibility)
	}

	resp, err := s.requestJSON(ctx, http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) checkRepositoryDockerfileTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req vcsDockerfileArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Owner) == "" {
		return nil, fmt.Errorf("owner is required")
	}
	if strings.TrimSpace(req.Repository) == "" {
		return nil, fmt.Errorf("repository is required")
	}
	if strings.TrimSpace(req.Branch) == "" {
		return nil, fmt.Errorf("branch is required")
	}

	path := fmt.Sprintf(
		"project/check-dockerfile/%s/%s/%s/%s",
		provider,
		url.PathEscape(strings.TrimSpace(req.Owner)),
		url.PathEscape(strings.TrimSpace(req.Repository)),
		url.PathEscape(strings.TrimSpace(req.Branch)),
	)
	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) linkVCSProviderTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req linkVCSProviderArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	provider, err := normalizeVCSProvider(req.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.RedirectPath) == "" {
		return nil, fmt.Errorf("redirect_path is required")
	}

	resp, err := s.requestJSON(ctx, http.MethodPost, fmt.Sprintf("project/link/%s", provider), map[string]interface{}{
		"redirectPath": strings.TrimSpace(req.RedirectPath),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createExternalRegistryTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req createExternalRegistryArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.WorkspaceID == "" {
		return nil, fmt.Errorf("workspace_id is required")
	}
	workspaceUUID, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if req.Type == "" {
		return nil, fmt.Errorf("type is required")
	}
	if req.Username == "" {
		return nil, fmt.Errorf("username is required")
	}
	if req.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	resp, _, err := s.client.ExternalRegistries.Create(ctx, workspaceUUID, &pipeops.CreateExternalRegistryRequest{
		Name:        req.Name,
		Type:        req.Type,
		Username:    req.Username,
		Password:    req.Password,
		RegistryURL: req.RegistryURL,
		Region:      req.Region,
		AccountID:   req.AccountID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listExternalRegistriesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req externalRegistryListArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	// Prefer-client optional workspace: default to first workspace like list_volumes/list_servers.
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.WorkspaceID) != "" {
		workspaceUUID, err = s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
		if err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(workspaceUUID) == "" {
		return nil, fmt.Errorf("workspace_id is required (or ensure the account has at least one workspace)")
	}

	resp, _, err := s.client.ExternalRegistries.List(ctx, workspaceUUID, &pipeops.ExternalRegistryListOptions{
		Page:     req.Page,
		PageSize: req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getExternalRegistryTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	registryID, err := requiredString(args, "registry_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ExternalRegistries.Get(ctx, registryID)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteExternalRegistryTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	registryID, err := requiredString(args, "registry_id")
	if err != nil {
		return nil, err
	}

	if _, err := s.client.ExternalRegistries.Delete(ctx, registryID); err != nil {
		return nil, err
	}
	return textResult("External registry deleted successfully"), nil
}

func (s *Server) listExternalRegistryImagesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req externalRegistryBrowseArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.RegistryID == "" {
		return nil, fmt.Errorf("registry_id is required")
	}

	resp, _, err := s.client.ExternalRegistries.ListDockerHubImages(ctx, req.RegistryID, &pipeops.DockerHubListOptions{
		Page:     req.Page,
		PageSize: req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listExternalRegistryTagsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req externalRegistryTagsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.RegistryID == "" {
		return nil, fmt.Errorf("registry_id is required")
	}
	if req.Namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if req.Repository == "" {
		return nil, fmt.Errorf("repository is required")
	}

	resp, _, err := s.client.ExternalRegistries.ListDockerHubTags(ctx, req.RegistryID, req.Namespace, req.Repository, &pipeops.DockerHubListOptions{
		Page:     req.Page,
		PageSize: req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) searchPublicRegistryImagesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req publicRegistrySearchArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Query == "" {
		return nil, fmt.Errorf("query is required")
	}

	resp, _, err := s.client.ExternalRegistries.SearchPublicDockerHubImages(ctx, &pipeops.DockerHubSearchOptions{
		Query:    req.Query,
		Page:     req.Page,
		PageSize: req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listPublicRegistryTagsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req publicRegistryTagsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if req.Repository == "" {
		return nil, fmt.Errorf("repository is required")
	}

	resp, _, err := s.client.ExternalRegistries.ListPublicDockerHubTags(ctx, req.Namespace, req.Repository, &pipeops.DockerHubListOptions{
		Page:     req.Page,
		PageSize: req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listServersTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workspaceID, _ := args["workspace_id"].(string)

	var (
		resp map[string]interface{}
		err  error
	)
	if strings.TrimSpace(workspaceID) != "" {
		resp, err = s.listServersForWorkspace(ctx, workspaceID)
	} else {
		resp, err = s.listServersAcrossWorkspaces(ctx)
	}
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listServersAcrossWorkspaces(ctx context.Context) (map[string]interface{}, error) {
	workspaces, status, message, err := s.listWorkspaceReferences(ctx)
	if err != nil {
		return nil, err
	}

	servers := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	for _, workspace := range workspaces {
		workspaceClusters, workspaceStatus, workspaceMessage, workspaceErr := s.fetchClustersForWorkspaceReference(ctx, workspace)
		if workspaceErr != nil {
			if isWorkspaceProjectsFallbackError(workspaceErr) {
				continue
			}
			return nil, workspaceErr
		}
		if status == "" {
			status = workspaceStatus
		}
		if message == "" {
			message = workspaceMessage
		}
		for _, cluster := range workspaceClusters {
			clusterKey := clusterIdentity(cluster)
			if clusterKey != "" {
				if _, ok := seen[clusterKey]; ok {
					continue
				}
				seen[clusterKey] = struct{}{}
			}
			servers = append(servers, normalizeServer(cluster, workspace))
		}
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"servers": servers,
		},
	}, nil
}

func (s *Server) listServersForWorkspace(ctx context.Context, workspaceID string) (map[string]interface{}, error) {
	workspaceRef, err := s.resolveWorkspaceReference(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	clusters, status, message, err := s.fetchClustersForWorkspaceReference(ctx, workspaceRef)
	if err != nil {
		if isWorkspaceProjectsFallbackError(err) {
			return map[string]interface{}{
				"status":  "success",
				"message": err.Error(),
				"data": map[string]interface{}{
					"servers": []map[string]interface{}{},
				},
			}, nil
		}
		return nil, err
	}

	servers := make([]map[string]interface{}, 0, len(clusters))
	for _, cluster := range clusters {
		servers = append(servers, normalizeServer(cluster, workspaceRef))
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"servers": servers,
		},
	}, nil
}

func (s *Server) getServerTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	serverID, err := requiredServerID(args)
	if err != nil {
		return nil, err
	}
	workspaceID := optionalWorkspaceIDArg(args)

	var directErr error
	// Fast path: UUID/numeric + known workspace → direct controller Get.
	if isLikelyDirectProjectIdentifier(serverID) && strings.TrimSpace(workspaceID) != "" {
		resolvedWorkspaceUUID, resolveErr := s.resolveWorkspaceUUID(ctx, workspaceID)
		if resolveErr == nil && resolvedWorkspaceUUID != "" {
			resp, _, getErr := s.client.Servers.Get(ctx, serverID, resolvedWorkspaceUUID)
			if getErr == nil {
				return jsonResult(resp)
			}
			if !isServerFetchFallbackError(getErr) {
				// Still try discovery below for wrong-workspace mistakes.
				directErr = getErr
			} else {
				directErr = getErr
			}
		} else if resolveErr != nil {
			// Bad workspace id — continue with unscoped discovery instead of hard-failing.
			directErr = resolveErr
		}
	}

	workspace, cluster, err := s.findClusterReference(ctx, serverID, workspaceID)
	if err != nil {
		// Wrong/forbidden workspace should not block a global lookup.
		if workspaceID == "" || !isWorkspaceProjectsFallbackError(err) {
			return nil, err
		}
	}
	// If a wrong workspace_id was supplied, fall back to searching all workspaces.
	if cluster == nil && workspaceID != "" {
		workspace, cluster, err = s.findClusterReference(ctx, serverID, "")
		if err != nil {
			return nil, err
		}
	}
	if cluster == nil {
		if directErr != nil && !isServerFetchFallbackError(directErr) && !isWorkspaceProjectsFallbackError(directErr) {
			return nil, formatToolCallError(directErr)
		}
		if directErr != nil && isServerFetchFallbackError(directErr) {
			return nil, serverNotFoundError(serverID)
		}
		return nil, serverNotFoundError(serverID)
	}

	resolvedClusterID := clusterIdentity(cluster)
	resolvedWorkspaceUUID := clusterWorkspaceUUID(cluster, workspace)
	if resolvedClusterID != "" && resolvedWorkspaceUUID != "" {
		resp, _, getErr := s.client.Servers.Get(ctx, resolvedClusterID, resolvedWorkspaceUUID)
		if getErr == nil {
			return jsonResult(resp)
		}
		if !isServerFetchFallbackError(getErr) {
			// Prefer list metadata over opaque API failures when we already resolved the server.
			// Only hard-fail non-retryable auth-style errors.
			if !isWorkspaceProjectsFallbackError(getErr) {
				return nil, formatToolCallError(getErr)
			}
		}
	}

	return jsonResult(map[string]interface{}{
		"status":  "success",
		"message": "ok",
		"data": map[string]interface{}{
			"server": normalizeServer(cluster, workspace),
		},
	})
}

func (s *Server) getClusterConnectionTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	clusterID, err := requiredServerID(args)
	if err != nil {
		return nil, err
	}
	workspaceID := optionalWorkspaceIDArg(args)

	var directErr error
	if isLikelyDirectProjectIdentifier(clusterID) {
		resp, _, getErr := s.client.Servers.GetClusterConnection(ctx, clusterID)
		if getErr == nil {
			return jsonResult(resp)
		}
		if !isWorkspaceProjectsFallbackError(getErr) {
			directErr = getErr
		} else {
			directErr = getErr
		}
	}

	_, cluster, findErr := s.findClusterReference(ctx, clusterID, workspaceID)
	if findErr != nil {
		if workspaceID == "" || !isWorkspaceProjectsFallbackError(findErr) {
			return nil, findErr
		}
	}
	if cluster == nil && workspaceID != "" {
		_, cluster, findErr = s.findClusterReference(ctx, clusterID, "")
		if findErr != nil {
			return nil, findErr
		}
	}
	if cluster == nil {
		if directErr != nil && !isWorkspaceProjectsFallbackError(directErr) {
			return nil, formatToolCallError(directErr)
		}
		return nil, serverNotFoundError(clusterID)
	}

	resolvedClusterID := clusterIdentity(cluster)
	if resolvedClusterID == "" {
		if directErr != nil && !isWorkspaceProjectsFallbackError(directErr) {
			return nil, formatToolCallError(directErr)
		}
		return nil, serverNotFoundError(clusterID)
	}

	resp, _, getErr := s.client.Servers.GetClusterConnection(ctx, resolvedClusterID)
	if getErr != nil {
		return nil, formatToolCallError(getErr)
	}
	return jsonResult(resp)
}

func (s *Server) getClusterCostAllocationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	clusterID, err := requiredServerID(args)
	if err != nil {
		return nil, err
	}
	workspaceID := optionalWorkspaceIDArg(args)
	aggregate, _ := args["aggregate"].(string)
	window, _ := args["window"].(string)
	location, _ := args["location"].(string)

	resolvedClusterID := clusterID
	candidateWorkspaceUUIDs := make([]string, 0, 2)
	attemptedWorkspaceUUIDs := make(map[string]struct{})
	var discoveryErr error
	path := fmt.Sprintf("cluster/%s/cost/allocation/compute", resolvedClusterID)

	if workspaceID != "" {
		resolvedWorkspaceUUID, resolveErr := s.resolveDefaultWorkspaceUUID(ctx, map[string]interface{}{"workspace_id": workspaceID})
		if resolveErr != nil {
			if discoveryErr == nil {
				discoveryErr = resolveErr
			}
			if isLikelyUUID(workspaceID) {
				candidateWorkspaceUUIDs = appendUniqueString(candidateWorkspaceUUIDs, workspaceID)
			}
		} else {
			candidateWorkspaceUUIDs = appendUniqueString(candidateWorkspaceUUIDs, resolvedWorkspaceUUID)
		}
	}

	workspace, cluster, err := s.findClusterReference(ctx, clusterID, workspaceID)
	if err != nil {
		if discoveryErr == nil {
			discoveryErr = err
		}
	} else {
		if clusterIdentityValue := clusterIdentity(cluster); clusterIdentityValue != "" {
			resolvedClusterID = clusterIdentityValue
			path = fmt.Sprintf("cluster/%s/cost/allocation/compute", resolvedClusterID)
		}
		candidateWorkspaceUUIDs = appendUniqueString(candidateWorkspaceUUIDs, clusterWorkspaceUUID(cluster, workspace))
		if strings.TrimSpace(location) == "" {
			location = extractLocationValue(cluster)
		}
	}

	tryWorkspaceCandidates := func(workspaceUUIDs []string) (interface{}, error) {
		var lastErr error
		for _, workspaceUUID := range workspaceUUIDs {
			workspaceUUID = strings.TrimSpace(workspaceUUID)
			if workspaceUUID == "" {
				continue
			}
			if _, ok := attemptedWorkspaceUUIDs[workspaceUUID]; ok {
				continue
			}
			attemptedWorkspaceUUIDs[workspaceUUID] = struct{}{}

			resp, requestErr := s.requestJSON(ctx, http.MethodGet, withClusterCostAllocationQuery(path, workspaceUUID, aggregate, window), nil)
			if requestErr == nil {
				return jsonResult(normalizeClusterCostResponse(resp))
			}
			if isClusterCostAllocationFetchError(requestErr) {
				fallbackResp, fallbackErr := s.requestJSON(ctx, http.MethodGet, withNovaClusterCostAllocationQuery("cluster/cost/allocation/compute", workspaceUUID, aggregate, window, resolvedClusterID, location), nil)
				if fallbackErr == nil {
					return jsonResult(normalizeClusterCostResponse(fallbackResp))
				}
				if !isWorkspaceProjectsFallbackError(fallbackErr) && !isClusterCostAllocationFetchError(fallbackErr) {
					return nil, fallbackErr
				}
				lastErr = fallbackErr
				continue
			}
			if !isWorkspaceProjectsFallbackError(requestErr) {
				return nil, requestErr
			}
			lastErr = requestErr
		}
		return nil, lastErr
	}

	result, err := tryWorkspaceCandidates(candidateWorkspaceUUIDs)
	if err == nil && result != nil {
		return result, nil
	}
	lastErr := err

	if len(attemptedWorkspaceUUIDs) == 0 || lastErr != nil {
		workspaces, _, _, listErr := s.listWorkspaceReferences(ctx)
		if listErr != nil {
			if discoveryErr == nil {
				discoveryErr = listErr
			}
		} else {
			fallbackWorkspaceUUIDs := make([]string, 0, len(workspaces))
			for _, workspace := range workspaces {
				fallbackWorkspaceUUIDs = appendUniqueString(fallbackWorkspaceUUIDs, workspace.UUID)
			}
			result, err = tryWorkspaceCandidates(fallbackWorkspaceUUIDs)
			if err == nil && result != nil {
				return result, nil
			}
			if err != nil {
				lastErr = err
			}
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}
	if discoveryErr != nil {
		return nil, discoveryErr
	}
	if workspaceID == "" {
		return nil, fmt.Errorf("server %q not found", clusterID)
	}
	return nil, fmt.Errorf("workspace not found for server %q", clusterID)
}

func (s *Server) listCloudProviderRegionsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	cloudProvider, err := requiredString(args, "cloud_provider")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.CloudProviders.ListRegions(ctx, cloudProvider)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listCloudProviderInstanceCategoriesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	cloudProvider, err := requiredString(args, "cloud_provider")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.CloudProviders.ListInstanceCategories(ctx, cloudProvider)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listCloudProviderInstanceTypesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req cloudProviderInstanceTypesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.CloudProvider == "" {
		return nil, fmt.Errorf("cloud_provider is required")
	}
	if req.InstanceClass == "" {
		return nil, fmt.Errorf("instance_class is required")
	}
	if req.Region == "" {
		return nil, fmt.Errorf("region is required")
	}

	resp, _, err := s.client.CloudProviders.ListInstanceTypes(ctx, req.CloudProvider, &pipeops.CloudProviderInstanceTypesOptions{
		InstanceClass: req.InstanceClass,
		Region:        req.Region,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listCloudProviderServerTemplatesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	cloudProvider, err := requiredString(args, "cloud_provider")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.CloudProviders.ListServerTemplates(ctx, cloudProvider)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listEnvironmentsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listEnvironmentsArgs
	if len(args) > 0 {
		if err := decodeArguments(args, &req); err != nil {
			return nil, err
		}
	}

	var (
		resp map[string]interface{}
		err  error
	)
	if req.WorkspaceID != "" {
		resp, err = s.listEnvironmentsForWorkspace(ctx, req.WorkspaceID)
	} else {
		resp, err = s.listEnvironmentsAcrossWorkspaces(ctx)
	}
	if err != nil {
		return nil, err
	}
	// Default: drop environments whose cluster is not in the live server list
	// (deleted/deactivated servers left orphaned env rows that confuse agents).
	includeStale := req.IncludeStale != nil && *req.IncludeStale
	if !includeStale {
		resp = s.filterEnvironmentsToLiveServers(ctx, resp, req.WorkspaceID)
	}
	return jsonResult(resp)
}

// filterEnvironmentsToLiveServers keeps only environments whose ClusterUUID
// matches a server still returned by list_servers for the workspace(s).
func (s *Server) filterEnvironmentsToLiveServers(ctx context.Context, resp map[string]interface{}, workspaceID string) map[string]interface{} {
	if resp == nil {
		return resp
	}
	data, _ := resp["data"].(map[string]interface{})
	if data == nil {
		return resp
	}
	rawEnvs, ok := data["environments"]
	if !ok {
		return resp
	}
	var envs []map[string]interface{}
	switch typed := rawEnvs.(type) {
	case []map[string]interface{}:
		envs = typed
	case []interface{}:
		for _, item := range typed {
			if m, ok := item.(map[string]interface{}); ok {
				envs = append(envs, m)
			}
		}
	default:
		return resp
	}
	if len(envs) == 0 {
		return resp
	}

	liveClusters := s.liveClusterUUIDSet(ctx, workspaceID)
	if len(liveClusters) == 0 {
		// If we cannot resolve servers, leave list unchanged rather than empty all.
		return resp
	}

	filtered := make([]map[string]interface{}, 0, len(envs))
	dropped := 0
	for _, env := range envs {
		clusterUUID := strings.ToLower(strings.TrimSpace(extractString(lookupValue(env,
			"ClusterUUID", "cluster_uuid", "clusterUUID", "ServerUUID", "server_uuid", "server_id"))))
		if clusterUUID == "" {
			// Keep envs with no cluster tag (unknown) so we don't over-filter.
			filtered = append(filtered, env)
			continue
		}
		if _, ok := liveClusters[clusterUUID]; ok {
			filtered = append(filtered, env)
		} else {
			dropped++
		}
	}
	data["environments"] = filtered
	if dropped > 0 {
		resp["message"] = strings.TrimSpace(fmt.Sprintf("%s filtered %d environment(s) on deleted/unavailable servers (pass include_stale=true to keep them)",
			extractString(resp["message"]), dropped))
	}
	return resp
}

func (s *Server) liveClusterUUIDSet(ctx context.Context, workspaceID string) map[string]struct{} {
	out := make(map[string]struct{})
	var resp map[string]interface{}
	var err error
	if strings.TrimSpace(workspaceID) != "" {
		resp, err = s.listServersForWorkspace(ctx, workspaceID)
	} else {
		resp, err = s.listServersAcrossWorkspaces(ctx)
	}
	if err != nil || resp == nil {
		return out
	}
	data, _ := resp["data"].(map[string]interface{})
	if data == nil {
		// some shapes put servers at top-level data as list
		if list, ok := resp["data"].([]interface{}); ok {
			for _, item := range list {
				if m, ok := item.(map[string]interface{}); ok {
					s.addClusterUUIDFromServerMap(out, m)
				}
			}
		}
		return out
	}
	for _, key := range []string{"servers", "clusters", "Servers", "Clusters"} {
		if list, ok := data[key].([]interface{}); ok {
			for _, item := range list {
				if m, ok := item.(map[string]interface{}); ok {
					s.addClusterUUIDFromServerMap(out, m)
				}
			}
		}
		if list, ok := data[key].([]map[string]interface{}); ok {
			for _, m := range list {
				s.addClusterUUIDFromServerMap(out, m)
			}
		}
	}
	return out
}

func (s *Server) addClusterUUIDFromServerMap(out map[string]struct{}, m map[string]interface{}) {
	if m == nil {
		return
	}
	// Nested Cluster object from list_servers
	if nested, ok := lookupValue(m, "Cluster", "cluster").(map[string]interface{}); ok {
		s.addClusterUUIDFromServerMap(out, nested)
	}
	// Skip clearly deleted/unavailable when status is present
	status := strings.ToLower(strings.TrimSpace(extractString(lookupValue(m, "status", "Status"))))
	if status != "" {
		switch status {
		case "deleted", "deleting", "unavailable", "deactivated", "cordoned":
			return
		}
	}
	for _, key := range []string{"uuid", "UUID", "id", "ID", "cluster_uuid", "ClusterUUID"} {
		if v := strings.ToLower(strings.TrimSpace(extractString(lookupValue(m, key)))); v != "" && len(v) > 8 {
			// Prefer uuid-shaped values
			out[v] = struct{}{}
			return
		}
	}
}

func (s *Server) listEnvironmentsAcrossWorkspaces(ctx context.Context) (map[string]interface{}, error) {
	workspaces, status, message, err := s.listWorkspaceReferences(ctx)
	if err != nil {
		return nil, err
	}

	environments := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	for _, workspace := range workspaces {
		workspaceEnvironments, workspaceStatus, workspaceMessage, workspaceErr := s.fetchEnvironmentsForWorkspaceReference(ctx, workspace)
		if workspaceErr != nil {
			if isWorkspaceProjectsFallbackError(workspaceErr) {
				continue
			}
			return nil, workspaceErr
		}
		if status == "" {
			status = workspaceStatus
		}
		if message == "" {
			message = workspaceMessage
		}
		for _, environment := range workspaceEnvironments {
			environmentKey := environmentIdentity(environment)
			if environmentKey != "" {
				if _, ok := seen[environmentKey]; ok {
					continue
				}
				seen[environmentKey] = struct{}{}
			}
			environments = append(environments, environment)
		}
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"environments": environments,
		},
	}, nil
}

func (s *Server) listEnvironmentsForWorkspace(ctx context.Context, workspaceID string) (map[string]interface{}, error) {
	workspaceRef, err := s.resolveWorkspaceReference(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	environments, status, message, err := s.fetchEnvironmentsForWorkspaceReference(ctx, workspaceRef)
	if err != nil {
		if isWorkspaceProjectsFallbackError(err) {
			return map[string]interface{}{
				"status":  "success",
				"message": err.Error(),
				"data": map[string]interface{}{
					"environments": []map[string]interface{}{},
				},
			}, nil
		}
		return nil, err
	}

	return map[string]interface{}{
		"status":  responseStatus(status),
		"message": message,
		"data": map[string]interface{}{
			"environments": environments,
		},
	}, nil
}

func findEnvironmentInListResponse(listed map[string]interface{}, environmentID string) map[string]interface{} {
	environmentID = strings.TrimSpace(environmentID)
	if listed == nil || environmentID == "" {
		return nil
	}
	data, _ := listed["data"].(map[string]interface{})
	if data == nil {
		return nil
	}
	rawEnvs, ok := data["environments"]
	if !ok {
		return nil
	}
	var items []map[string]interface{}
	switch typed := rawEnvs.(type) {
	case []map[string]interface{}:
		items = typed
	case []interface{}:
		for _, item := range typed {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, m)
			}
		}
	}
	needle := strings.ToLower(environmentID)
	for _, env := range items {
		id := strings.ToLower(strings.TrimSpace(environmentIdentity(env)))
		name := strings.ToLower(strings.TrimSpace(extractString(lookupValue(env, "Name", "name"))))
		uuid := strings.ToLower(strings.TrimSpace(extractString(lookupValue(env, "UUID", "uuid", "ID", "id"))))
		if id == needle || uuid == needle || name == needle {
			return env
		}
	}
	return nil
}

func (s *Server) getEnvironmentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	environmentID, err := requiredString(args, "environment_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Environments.Get(ctx, environmentID)
	if err == nil {
		return jsonResult(resp)
	}
	directErr := err

	// Control plane historically returned opaque 400s for get-by-uuid when
	// cluster lookup failed. Fall back to list payloads so agents still get
	// name/cluster/namespace for a known environment UUID.
	listed, listErr := s.listEnvironmentsAcrossWorkspaces(ctx)
	if listErr != nil {
		return nil, directErr
	}
	if match := findEnvironmentInListResponse(listed, environmentID); match != nil {
		return jsonResult(map[string]interface{}{
			"status":  "success",
			"message": "environment resolved from list (direct fetch unavailable)",
			"data": map[string]interface{}{
				"environment": match,
			},
		})
	}
	return nil, directErr
}

func (s *Server) createEnvironmentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req pipeops.CreateEnvironmentRequest
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if req.WorkspaceID == "" {
		// accept workspace_uuid as alias
		req.WorkspaceID = firstNonEmptyString(
			optionalStringArg(args, "workspace_id"),
			optionalStringArg(args, "workspace_uuid"),
		)
	}
	if req.WorkspaceID == "" {
		return nil, fmt.Errorf("workspace_id is required")
	}
	// API requires cluster_uuid; accept server_id alias.
	clusterUUID := firstNonEmptyString(
		strings.TrimSpace(req.ClusterUUID),
		optionalStringArg(args, "cluster_uuid"),
		optionalStringArg(args, "server_id"),
		optionalStringArg(args, "clusterUUID"),
	)
	if clusterUUID == "" {
		return nil, fmt.Errorf("cluster_uuid is required (server_id is accepted as a legacy alias)")
	}
	req.ClusterUUID = clusterUUID

	workspaceUUID, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}
	req.WorkspaceUUID = workspaceUUID
	req.WorkspaceID = workspaceUUID

	// API validates env_variables as required with non-empty dive; default a
	// harmless marker when the client omits them.
	if len(req.EnvVariables) == 0 {
		req.EnvVariables = []pipeops.EnvVariable{{Key: "PIPEOPS_ENV", Value: "1"}}
	}

	resp, _, err := s.client.Environments.Create(ctx, &req)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateEnvironmentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateEnvironmentArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.EnvironmentID == "" {
		return nil, fmt.Errorf("environment_id is required")
	}

	resp, _, err := s.client.Environments.Update(ctx, req.EnvironmentID, &pipeops.UpdateEnvironmentRequest{
		Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteEnvironmentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	environmentID, err := requiredString(args, "environment_id")
	if err != nil {
		return nil, err
	}

	if _, err := s.client.Environments.Delete(ctx, environmentID); err != nil {
		return nil, err
	}
	return textResult("Environment deleted successfully"), nil
}

func (s *Server) setEnvironmentVariablesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req setEnvironmentVariablesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.EnvironmentID == "" {
		return nil, fmt.Errorf("environment_id is required")
	}

	if _, err := s.client.Environments.SetEnvVariables(ctx, req.EnvironmentID, &pipeops.SetEnvironmentVariablesRequest{
		EnvVariables: req.EnvVariables,
	}); err != nil {
		return nil, err
	}
	return textResult("Environment variables updated successfully"), nil
}

func (s *Server) listTeamsTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Teams.List(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createTeamTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req pipeops.CreateTeamRequest
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	resp, _, err := s.client.Teams.Create(ctx, &req)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateTeamTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateTeamArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.TeamID == "" {
		return nil, fmt.Errorf("team_id is required")
	}

	resp, _, err := s.client.Teams.Update(ctx, req.TeamID, &pipeops.UpdateTeamRequest{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getTeamTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	teamID, err := requiredString(args, "team_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Teams.Get(ctx, teamID)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) inviteTeamMemberTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req inviteTeamMemberArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.TeamID == "" {
		return nil, fmt.Errorf("team_id is required")
	}
	if req.Email == "" {
		return nil, fmt.Errorf("email is required")
	}

	resp, _, err := s.client.Teams.InviteMember(ctx, req.TeamID, &pipeops.InviteTeamMemberRequest{
		Email:       req.Email,
		Role:        req.Role,
		Permissions: req.Permissions,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listTeamMembersTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	teamID, err := requiredString(args, "team_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Teams.ListMembers(ctx, teamID)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) removeTeamMemberTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req teamMemberArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.TeamID == "" {
		return nil, fmt.Errorf("team_id is required")
	}
	if req.MemberID == "" {
		return nil, fmt.Errorf("member_id is required")
	}

	if _, err := s.client.Teams.RemoveMember(ctx, req.TeamID, req.MemberID); err != nil {
		return nil, err
	}
	return textResult("Team member removed successfully"), nil
}

func (s *Server) updateTeamMemberRoleTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateTeamMemberRoleArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.TeamID == "" {
		return nil, fmt.Errorf("team_id is required")
	}
	if req.MemberID == "" {
		return nil, fmt.Errorf("member_id is required")
	}
	if req.Role == "" {
		return nil, fmt.Errorf("role is required")
	}

	if _, err := s.client.Teams.UpdateMemberRole(ctx, req.TeamID, req.MemberID, &pipeops.UpdateMemberRoleRequest{
		Role:        req.Role,
		Permissions: req.Permissions,
	}); err != nil {
		return nil, err
	}
	return textResult("Team member role updated successfully"), nil
}

func (s *Server) listWorkspacesTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Workspaces.List(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createWorkspaceTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req pipeops.CreateWorkspaceRequest
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	// Control plane: validate:"required,min=5,max=25,alpha"
	if len(name) < 5 || len(name) > 25 {
		return nil, fmt.Errorf("workspace name must be 5-25 characters (got %d)", len(name))
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return nil, fmt.Errorf("workspace name must be alphabetic only (API alpha constraint)")
		}
	}
	req.Name = name

	resp, _, err := s.client.Workspaces.Create(ctx, &req)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateWorkspaceTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateWorkspaceArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.WorkspaceID == "" {
		return nil, fmt.Errorf("workspace_id is required")
	}

	resp, _, err := s.client.Workspaces.Update(ctx, req.WorkspaceID, &pipeops.UpdateWorkspaceRequest{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getWorkspaceTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workspaceID, err := requiredString(args, "workspace_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Workspaces.Get(ctx, workspaceID)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) deleteWorkspaceTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workspaceID, err := requiredString(args, "workspace_id")
	if err != nil {
		return nil, err
	}

	if _, err := s.client.Workspaces.Delete(ctx, workspaceID); err != nil {
		return nil, err
	}
	return textResult("Workspace deleted successfully"), nil
}

func (s *Server) setWorkspaceBillingEmailTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req setWorkspaceBillingEmailArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.WorkspaceID == "" {
		return nil, fmt.Errorf("workspace_id is required")
	}
	if req.Email == "" {
		return nil, fmt.Errorf("email is required")
	}

	if _, err := s.client.Workspaces.SetBillingEmail(ctx, req.WorkspaceID, &pipeops.SetBillingEmailRequest{
		Email: req.Email,
	}); err != nil {
		return nil, err
	}
	return textResult("Workspace billing email updated successfully"), nil
}

func (s *Server) getCurrentUserTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Users.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listAddOnsResponse(ctx context.Context, req listAddOnsArgs) (interface{}, error) {
	values := map[string]string{}
	if req.Page > 0 {
		values["page"] = fmt.Sprintf("%d", req.Page)
	}
	if req.Limit > 0 {
		values["limit"] = fmt.Sprintf("%d", req.Limit)
	}
	if strings.TrimSpace(req.Category) != "" {
		values["category"] = strings.TrimSpace(req.Category)
	}
	if strings.TrimSpace(req.Search) != "" {
		values["s"] = strings.TrimSpace(req.Search)
	}
	if req.Featured != nil {
		values["featured"] = fmt.Sprintf("%t", *req.Featured)
	}
	if strings.TrimSpace(req.WorkspaceID) != "" {
		workspaceUUID, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
		if err != nil {
			return nil, err
		}
		values["workspace"] = workspaceUUID
	}

	resp, err := s.requestJSON(ctx, http.MethodGet, withQueryValues("addons", values), nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listAddOnsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listAddOnsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	return s.listAddOnsResponse(ctx, req)
}

func (s *Server) searchAddOnsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listAddOnsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Search) == "" {
		return nil, fmt.Errorf("search is required (pass a query like \"redis\"); use list_addons to browse all add-ons without a query")
	}
	return s.listAddOnsResponse(ctx, req)
}

func (s *Server) getAddOnTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	addonID, err := requiredString(args, "addon_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.AddOns.Get(ctx, addonID)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deployAddOnTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req deployAddOnArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.AddOnID == "" {
		return nil, fmt.Errorf("addon_id is required")
	}
	if strings.TrimSpace(req.ServerID) == "" {
		return nil, fmt.Errorf("server_id is required")
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.AddOns.Deploy(ctx, &pipeops.DeployAddOnRequest{
		ID:          req.AddOnID,
		ProjectID:   req.ProjectID,
		Server:      req.ServerID,
		Workspace:   workspaceUUID,
		Environment: req.EnvironmentID,
		Tag:         req.Tag,
		Config:      req.Config,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listAddOnDeploymentsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.AddOns.ListDeployments(ctx, &pipeops.ListDeploymentsOptions{WorkspaceUUID: workspaceUUID})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getAddOnDeploymentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	deploymentID, err := requiredString(args, "deployment_id")
	if err != nil {
		return nil, err
	}
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	resp, _, err := s.client.AddOns.GetDeployment(ctx, deploymentID, &pipeops.ListDeploymentsOptions{WorkspaceUUID: workspaceUUID})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getAddOnDeploymentSessionTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req addOnDeploymentSessionArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (API requires workspace query)", err)
	}

	resp, _, err := s.client.AddOns.GetDeploymentSession(ctx, req.SessionID, &pipeops.GetDeploymentSessionOptions{WorkspaceUUID: workspaceUUID})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) viewAddOnDeploymentConfigsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req addOnDeploymentArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (API requires workspace query for configs)", err)
	}
	resp, _, err := s.client.AddOns.ViewDeploymentConfigs(ctx, req.DeploymentID, &pipeops.ViewDeploymentConfigsOptions{WorkspaceUUID: workspaceUUID})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) restartAddOnDeploymentTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	deploymentID, err := requiredString(args, "deployment_id")
	if err != nil {
		return nil, err
	}
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	path := withQueryValues(
		fmt.Sprintf("addons/deployments/%s/restart", url.PathEscape(deploymentID)),
		map[string]string{"workspace": workspaceUUID},
	)
	resp, err := s.requestJSON(ctx, http.MethodPost, path, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) addAddOnDomainTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req addOnDomainArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.AddOnID == "" {
		return nil, fmt.Errorf("addon_id is required")
	}
	if req.Domain == "" {
		return nil, fmt.Errorf("domain is required")
	}
	if strings.TrimSpace(req.NetworkUUID) == "" && req.NetworkPort <= 0 {
		return nil, fmt.Errorf("network_uuid or network_port is required (controller attaches the domain to an add-on network target)")
	}

	body := &pipeops.AddonDomainRequest{
		Action:      "create",
		Value:       strings.TrimSpace(req.Domain),
		NetworkUUID: strings.TrimSpace(req.NetworkUUID),
		NetworkPort: req.NetworkPort,
	}
	if _, err := s.client.AddOns.AlterDomain(ctx, req.AddOnID, body); err != nil {
		return nil, err
	}
	return textResult("Add-on domain added successfully"), nil
}

func (s *Server) listAddOnCategoriesTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, err := s.requestJSON(ctx, http.MethodGet, "addons/categories", nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(normalizeCollectionResponse(resp, "categories"))
}

func (s *Server) volumeListOptions(ctx context.Context, args map[string]interface{}, status, clusterUUID string, limit, offset int) (*pipeops.VolumeListOptions, error) {
	opts := &pipeops.VolumeListOptions{
		Status:      strings.TrimSpace(status),
		ClusterUUID: strings.TrimSpace(clusterUUID),
		Limit:       limit,
		Offset:      offset,
	}
	if workspaceID, ok := args["workspace_id"].(string); ok && strings.TrimSpace(workspaceID) != "" {
		workspaceUUID, err := s.resolveWorkspaceUUID(ctx, workspaceID)
		if err != nil {
			return nil, err
		}
		opts.WorkspaceUUID = workspaceUUID
	} else {
		workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
		if err != nil {
			return nil, err
		}
		opts.WorkspaceUUID = workspaceUUID
	}
	return opts, nil
}

func (s *Server) listVolumesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listVolumesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	opts, err := s.volumeListOptions(ctx, args, req.Status, req.ClusterUUID, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Volumes.List(ctx, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getVolumeTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req volumeUUIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VolumeUUID) == "" {
		return nil, fmt.Errorf("volume_uuid is required")
	}

	opts, err := s.volumeListOptions(ctx, args, "", "", 0, 0)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Volumes.Get(ctx, req.VolumeUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) remountVolumeTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req remountVolumeArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VolumeUUID) == "" {
		return nil, fmt.Errorf("volume_uuid is required")
	}
	if strings.TrimSpace(req.TargetType) == "" {
		return nil, fmt.Errorf("target_type is required")
	}
	if strings.TrimSpace(req.TargetUUID) == "" {
		return nil, fmt.Errorf("target_uuid is required")
	}

	opts, err := s.volumeListOptions(ctx, args, "", "", 0, 0)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Volumes.Remount(ctx, req.VolumeUUID, &pipeops.RemountVolumeRequest{
		TargetType: strings.TrimSpace(req.TargetType),
		TargetUUID: strings.TrimSpace(req.TargetUUID),
		MountPath:  strings.TrimSpace(req.MountPath),
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteVolumeTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req volumeUUIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VolumeUUID) == "" {
		return nil, fmt.Errorf("volume_uuid is required")
	}

	opts, err := s.volumeListOptions(ctx, args, "", "", 0, 0)
	if err != nil {
		return nil, err
	}

	if _, err := s.client.Volumes.Delete(ctx, req.VolumeUUID, opts); err != nil {
		return nil, err
	}
	return textResult("Volume deleted successfully"), nil
}

func (s *Server) exportVolumeTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req volumeUUIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VolumeUUID) == "" {
		return nil, fmt.Errorf("volume_uuid is required")
	}

	opts, err := s.volumeListOptions(ctx, args, "", "", 0, 0)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Volumes.StartExport(ctx, req.VolumeUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getVolumeExportTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req volumeUUIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VolumeUUID) == "" {
		return nil, fmt.Errorf("volume_uuid is required")
	}

	opts, err := s.volumeListOptions(ctx, args, "", "", 0, 0)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Volumes.GetExport(ctx, req.VolumeUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) sandboxWorkspaceOpts(ctx context.Context, args map[string]interface{}) (*pipeops.SandboxWorkspaceOptions, error) {
	ws, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}
	return &pipeops.SandboxWorkspaceOptions{WorkspaceUUID: ws}, nil
}

func (s *Server) listSandboxesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listSandboxesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.List(ctx, opts)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) getSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req sandboxIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.Get(ctx, req.SandboxID, opts)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) createSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req createSandboxArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.Create(ctx, opts, &pipeops.CreateSandboxRequest{
		Name:  req.Name,
		Image: req.Image,
		Role:  req.Role,
	})
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) startSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	return s.sandboxLifecycleTool(ctx, args, "start")
}

func (s *Server) stopSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	return s.sandboxLifecycleTool(ctx, args, "stop")
}

func (s *Server) restartSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	return s.sandboxLifecycleTool(ctx, args, "restart")
}

func (s *Server) deleteSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	return s.sandboxLifecycleTool(ctx, args, "delete")
}

func (s *Server) sandboxLifecycleTool(ctx context.Context, args map[string]interface{}, action string) (interface{}, error) {
	var req sandboxIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	var apiErr error
	switch action {
	case "start":
		_, _, apiErr = s.client.Sandboxes.Start(ctx, req.SandboxID, opts)
	case "stop":
		_, _, apiErr = s.client.Sandboxes.Stop(ctx, req.SandboxID, opts)
	case "restart":
		_, _, apiErr = s.client.Sandboxes.Restart(ctx, req.SandboxID, opts)
	case "delete":
		_, _, apiErr = s.client.Sandboxes.Delete(ctx, req.SandboxID, opts)
	default:
		return nil, fmt.Errorf("unknown sandbox action %q", action)
	}
	if apiErr != nil {
		return nil, formatToolCallError(apiErr)
	}
	return textResult(fmt.Sprintf("Sandbox %s %sed successfully", req.SandboxID, action)), nil
}

func (s *Server) createSandboxSessionTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req sandboxIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.CreateSession(ctx, req.SandboxID, opts)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) execInSandboxTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req execInSandboxArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	if strings.TrimSpace(req.Command) == "" {
		return nil, fmt.Errorf("command is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	body := &pipeops.ExecSandboxRequest{
		Command:        strings.TrimSpace(req.Command),
		WorkDir:        strings.TrimSpace(req.WorkDir),
		TimeoutSeconds: req.TimeoutSeconds,
	}
	resp, _, err := s.client.Sandboxes.Exec(ctx, req.SandboxID, opts, body)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) listSandboxFilesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req sandboxFilesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.ListFiles(ctx, req.SandboxID, strings.TrimSpace(req.Path), opts)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) readSandboxFileTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req sandboxFilesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SandboxID) == "" {
		return nil, fmt.Errorf("sandbox_id is required")
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, fmt.Errorf("path is required")
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	resp, _, err := s.client.Sandboxes.ReadFile(ctx, req.SandboxID, strings.TrimSpace(req.Path), opts)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) getSandboxUsageTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req sandboxUsageArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	opts, err := s.sandboxWorkspaceOpts(ctx, args)
	if err != nil {
		return nil, err
	}
	var from, to time.Time
	if strings.TrimSpace(req.From) != "" {
		from, err = time.Parse("2006-01-02", strings.TrimSpace(req.From))
		if err != nil {
			return nil, fmt.Errorf("from must be YYYY-MM-DD: %w", err)
		}
	}
	if strings.TrimSpace(req.To) != "" {
		to, err = time.Parse("2006-01-02", strings.TrimSpace(req.To))
		if err != nil {
			return nil, fmt.Errorf("to must be YYYY-MM-DD: %w", err)
		}
	}
	resp, _, err := s.client.Sandboxes.UsageDaily(ctx, opts, from, to)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) listAddonBackupsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listAddonBackupsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.DeploymentID) == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}

	resp, _, err := s.client.AddOns.ListAddonBackups(ctx, req.DeploymentID)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) startAddonBackupExportTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req startAddonBackupExportArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.DeploymentID) == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	if strings.TrimSpace(req.SnapshotID) == "" {
		return nil, fmt.Errorf("snapshot_id is required")
	}

	resp, _, err := s.client.AddOns.StartAddonBackupExport(ctx, req.DeploymentID, &pipeops.AddonBackupExportRequest{
		SnapshotID: strings.TrimSpace(req.SnapshotID),
		Path:       strings.TrimSpace(req.Path),
		Format:     strings.TrimSpace(req.Format),
	})
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) getAddonBackupExportTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req getAddonBackupExportArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.DeploymentID) == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	if strings.TrimSpace(req.ExportID) == "" {
		return nil, fmt.Errorf("export_id is required")
	}

	resp, _, err := s.client.AddOns.GetAddonBackupExport(ctx, req.DeploymentID, req.ExportID)
	if err != nil {
		return nil, formatToolCallError(err)
	}
	return jsonResult(resp)
}

func (s *Server) getMyAddOnSubmissionsTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.AddOns.GetMySubmissions(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getBillingInfoTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	workspaceUUID := ""
	balanceResp, err := s.requestBillingJSONWithWorkspaceFallback(ctx, http.MethodGet, "billing/balance", args, nil, &workspaceUUID)
	if err != nil {
		return nil, err
	}

	billingInfo := map[string]interface{}{
		"success": true,
		"message": "Billing information retrieved successfully",
		"data": map[string]interface{}{
			"balance": responseData(balanceResp),
		},
	}

	currentSubscriptionResp, err := s.requestBillingJSONWithWorkspaceFallback(ctx, http.MethodGet, "billing/subscriptions/current", args, nil, &workspaceUUID)
	if err != nil {
		if !isHTTPStatus(err, http.StatusNotFound) {
			return nil, err
		}
		billingInfo["data"].(map[string]interface{})["current_subscription"] = nil
		return jsonResult(billingInfo)
	}

	billingInfo["data"].(map[string]interface{})["current_subscription"] = responseData(currentSubscriptionResp)
	return jsonResult(billingInfo)
}

func (s *Server) listBillingPlansTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	location := optionalStringArg(args, "location")
	var opts *pipeops.PlansListOptions
	if location != "" {
		opts = &pipeops.PlansListOptions{Location: location}
	}
	resp, _, err := s.client.Billing.GetPlans(ctx, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) subscribeToPlanTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req planIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.PlanID == "" {
		return nil, fmt.Errorf("plan_id is required")
	}

	resp, _, err := s.client.Billing.Subscribe(ctx, &pipeops.SubscribeRequest{PlanID: req.PlanID})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) cancelSubscriptionTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	subscriptionID, err := requiredString(args, "subscription_id")
	if err != nil {
		return nil, err
	}

	if _, err := s.client.Billing.CancelSubscription(ctx, subscriptionID); err != nil {
		return nil, err
	}
	return textResult("Subscription cancelled successfully"), nil
}

func (s *Server) addBillingCardTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req billingCardArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Token == "" {
		return nil, fmt.Errorf("token is required")
	}

	resp, _, err := s.client.Billing.AddCard(ctx, &pipeops.AddCardRequest{Token: req.Token})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteBillingCardTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req billingCardIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.CardID == "" {
		return nil, fmt.Errorf("card_id is required")
	}

	if _, err := s.client.Billing.DeleteCard(ctx, req.CardID); err != nil {
		return nil, err
	}
	return textResult("Billing card deleted successfully"), nil
}

func (s *Server) createWorkspaceCheckoutTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	if _, err := s.client.Billing.CreateWorkspaceBilling(ctx); err != nil {
		return nil, err
	}
	return textResult("Workspace billing created successfully"), nil
}

func (s *Server) startTrialTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req planIDArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.PlanID == "" {
		return nil, fmt.Errorf("plan_id is required")
	}

	if _, err := s.client.Billing.StartTrial(ctx, &pipeops.StartTrialRequest{PlanID: req.PlanID}); err != nil {
		return nil, err
	}
	return textResult("Trial started successfully"), nil
}

func (s *Server) getBillingPortalURLTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Billing.GetPortalURL(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getBalanceTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	resp, err := s.requestBillingJSONWithWorkspaceFallback(ctx, http.MethodGet, "billing/balance", args, nil, nil)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(resp)
	if err != nil {
		return nil, err
	}

	var balanceResp pipeops.BalanceResponse
	if err := json.Unmarshal(payload, &balanceResp); err != nil {
		return nil, err
	}
	return jsonResult(balanceResp)
}

func (s *Server) listWorkspaceCardsTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Billing.ListWorkspaceCards(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getActiveCardTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, _, err := s.client.Billing.GetActiveCard(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listSubscriptionsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	resp, err := s.requestBillingJSONWithWorkspaceFallback(ctx, http.MethodGet, "billing/subscriptions", args, nil, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(normalizeCollectionResponse(resp, "subscriptions"))
}

func (s *Server) getSubscriptionTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	subscriptionID, err := requiredString(args, "subscription_id")
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.Billing.GetSubscription(ctx, subscriptionID)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listInvoicesTool(ctx context.Context, _ map[string]interface{}) (interface{}, error) {
	resp, err := s.requestJSON(ctx, http.MethodGet, "billing/history", nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(normalizeCollectionResponse(resp, "invoices"))
}

func (s *Server) serviceTokenWorkspaceOptions(ctx context.Context, args map[string]interface{}) (*pipeops.ServiceTokenWorkspaceOptions, error) {
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}
	return &pipeops.ServiceTokenWorkspaceOptions{WorkspaceUUID: workspaceUUID}, nil
}

func (s *Server) listServiceAccountTokensTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	opts, err := s.serviceTokenWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ServiceTokens.ListServiceAccountTokens(ctx, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getServiceAccountTokenTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	tokenID, err := requiredString(args, "token_id")
	if err != nil {
		return nil, err
	}
	opts, err := s.serviceTokenWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ServiceTokens.GetServiceAccountToken(ctx, tokenID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createServiceAccountTokenTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req pipeops.ServiceAccountTokenRequest
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if strings.TrimSpace(req.WorkspaceUUID) == "" {
		if wid, ok := args["workspace_id"].(string); ok {
			req.WorkspaceUUID = strings.TrimSpace(wid)
		}
	}
	if strings.TrimSpace(req.WorkspaceUUID) == "" {
		ws, err := s.resolveDefaultWorkspaceUUID(ctx, args)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w (pass workspace_id)", err)
		}
		req.WorkspaceUUID = ws
	} else {
		ws, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceUUID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		req.WorkspaceUUID = ws
	}

	resp, _, err := s.client.ServiceTokens.CreateServiceAccountToken(ctx, &req)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateServiceAccountTokenTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateServiceAccountTokenArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if req.TokenID == "" {
		return nil, fmt.Errorf("token_id is required")
	}
	opts, err := s.serviceTokenWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ServiceTokens.UpdateServiceAccountToken(ctx, req.TokenID, &pipeops.ServiceAccountTokenUpdateRequest{
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
		IsActive:    req.IsActive,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) revokeServiceAccountTokenTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	tokenID, err := requiredString(args, "token_id")
	if err != nil {
		return nil, err
	}
	opts, err := s.serviceTokenWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, err := s.client.ServiceTokens.RevokeServiceAccountToken(ctx, tokenID, opts); err != nil {
		return nil, err
	}
	return textResult("Service account token revoked successfully"), nil
}

func (s *Server) listGitOpsApplicationsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listGitOpsApplicationsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	workspaceUUID := ""
	if strings.TrimSpace(req.WorkspaceID) != "" {
		ws, err := s.resolveWorkspaceUUID(ctx, req.WorkspaceID)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		workspaceUUID = ws
	} else {
		// Prefer-client: default to first workspace so list is usable without args.
		if ws, err := s.resolveDefaultWorkspaceUUID(ctx, args); err == nil {
			workspaceUUID = ws
		}
	}
	if strings.TrimSpace(workspaceUUID) == "" {
		return nil, fmt.Errorf("workspace_id is required for list_gitops_applications")
	}

	resp, _, err := s.client.GitOps.List(ctx, &pipeops.GitOpsListOptions{
		Page:          req.Page,
		Limit:         req.Limit,
		WorkspaceUUID: workspaceUUID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) gitOpsWorkspaceOptions(ctx context.Context, args map[string]interface{}) (*pipeops.GitOpsWorkspaceOptions, error) {
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (pass workspace_id)", err)
	}
	return &pipeops.GitOpsWorkspaceOptions{WorkspaceUUID: workspaceUUID}, nil
}

func (s *Server) getGitOpsApplicationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	applicationUUID, err := requiredString(args, "application_uuid")
	if err != nil {
		return nil, err
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.GitOps.Get(ctx, applicationUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createGitOpsApplicationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req createGitOpsApplicationArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if strings.TrimSpace(req.RepoURL) == "" {
		return nil, fmt.Errorf("repo_url is required")
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (pass workspace_id)", err)
	}

	resp, _, err := s.client.GitOps.Create(ctx, &pipeops.CreateGitOpsConfigRequest{
		Name:                strings.TrimSpace(req.Name),
		ProjectID:           req.ProjectID,
		EnvironmentID:       req.EnvironmentID,
		WorkspaceUUID:       workspaceUUID,
		RepoURL:             strings.TrimSpace(req.RepoURL),
		Branch:              strings.TrimSpace(req.Branch),
		Path:                strings.TrimSpace(req.Path),
		TargetRevision:      strings.TrimSpace(req.TargetRevision),
		ManifestType:        strings.TrimSpace(req.ManifestType),
		SyncPolicy:          gitOpsAutomatedSyncPolicy(req.AutoSyncPrune, req.AutoSyncSelfHeal, req.AutoSyncAllowEmpty),
		HealthCheckEnabled:  req.HealthCheckEnabled,
		HealthCheckInterval: req.HealthCheckInterval,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateGitOpsApplicationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateGitOpsApplicationArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ApplicationUUID) == "" {
		return nil, fmt.Errorf("application_uuid is required")
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.GitOps.Update(ctx, strings.TrimSpace(req.ApplicationUUID), &pipeops.UpdateGitOpsConfigRequest{
		Name:                strings.TrimSpace(req.Name),
		Branch:              strings.TrimSpace(req.Branch),
		Path:                strings.TrimSpace(req.Path),
		TargetRevision:      strings.TrimSpace(req.TargetRevision),
		SyncPolicy:          gitOpsAutomatedSyncPolicy(req.AutoSyncPrune, req.AutoSyncSelfHeal, req.AutoSyncAllowEmpty),
		HealthCheckEnabled:  req.HealthCheckEnabled,
		HealthCheckInterval: req.HealthCheckInterval,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteGitOpsApplicationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	applicationUUID, err := requiredString(args, "application_uuid")
	if err != nil {
		return nil, err
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, err := s.client.GitOps.Delete(ctx, applicationUUID, opts); err != nil {
		return nil, err
	}
	return textResult("GitOps application deleted successfully"), nil
}

func (s *Server) syncGitOpsApplicationTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req syncGitOpsApplicationArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ApplicationUUID) == "" {
		return nil, fmt.Errorf("application_uuid is required")
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.GitOps.TriggerSync(ctx, strings.TrimSpace(req.ApplicationUUID), &pipeops.TriggerGitOpsSyncRequest{
		Revision: strings.TrimSpace(req.Revision),
		Prune:    req.Prune,
		DryRun:   req.DryRun,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getGitOpsSyncStatusTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	applicationUUID, err := requiredString(args, "application_uuid")
	if err != nil {
		return nil, err
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.GitOps.GetSyncStatus(ctx, applicationUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getGitOpsDiffTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	applicationUUID, err := requiredString(args, "application_uuid")
	if err != nil {
		return nil, err
	}
	opts, err := s.gitOpsWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.GitOps.GetDiff(ctx, applicationUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getGitOpsHistoryTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req getGitOpsHistoryArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ApplicationUUID) == "" {
		return nil, fmt.Errorf("application_uuid is required")
	}
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w (pass workspace_id)", err)
	}

	resp, _, err := s.client.GitOps.GetHistory(ctx, strings.TrimSpace(req.ApplicationUUID), &pipeops.GitOpsListOptions{
		Page:          req.Page,
		Limit:         req.Limit,
		WorkspaceUUID: workspaceUUID,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) projectGroupWorkspaceOptions(ctx context.Context, args map[string]interface{}) (*pipeops.ProjectGroupWorkspaceOptions, error) {
	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}
	return &pipeops.ProjectGroupWorkspaceOptions{WorkspaceUUID: workspaceUUID}, nil
}

func (s *Server) listProjectGroupsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listProjectGroupsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.List(ctx, &pipeops.ProjectGroupListOptions{
		WorkspaceUUID: workspaceUUID,
		Limit:         req.Limit,
		Offset:        req.Offset,
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getProjectGroupTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	groupUUID, err := requiredString(args, "group_uuid")
	if err != nil {
		return nil, err
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.Get(ctx, groupUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createProjectGroupTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req createProjectGroupArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	body := &pipeops.CreateProjectGroupRequest{
		Name: strings.TrimSpace(req.Name),
	}
	if clusterUUID := strings.TrimSpace(req.DefaultClusterUUID); clusterUUID != "" {
		body.DefaultClusterUUID = &clusterUUID
	}
	if environmentUUID := strings.TrimSpace(req.DefaultEnvironmentUUID); environmentUUID != "" {
		body.DefaultEnvironmentUUID = &environmentUUID
	}

	resp, _, err := s.client.ProjectGroups.Create(ctx, body, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) updateProjectGroupTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req updateProjectGroupArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.Update(ctx, strings.TrimSpace(req.GroupUUID), &pipeops.UpdateProjectGroupRequest{
		Name:                   req.Name,
		DefaultClusterUUID:     req.DefaultClusterUUID,
		DefaultEnvironmentUUID: req.DefaultEnvironmentUUID,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) deleteProjectGroupTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	groupUUID, err := requiredString(args, "group_uuid")
	if err != nil {
		return nil, err
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, err := s.client.ProjectGroups.Delete(ctx, groupUUID, opts); err != nil {
		return nil, err
	}
	return textResult("Project group deleted successfully"), nil
}

func (s *Server) attachProjectGroupMemberTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req attachProjectGroupMemberArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}
	if strings.TrimSpace(req.MemberType) == "" {
		return nil, fmt.Errorf("member_type is required")
	}
	if strings.TrimSpace(req.MemberUUID) == "" {
		return nil, fmt.Errorf("member_uuid is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.AttachMember(ctx, strings.TrimSpace(req.GroupUUID), &pipeops.AttachProjectGroupMemberRequest{
		MemberType:     strings.TrimSpace(req.MemberType),
		MemberUUID:     strings.TrimSpace(req.MemberUUID),
		IncludeSession: req.IncludeSession,
		Move:           req.Move,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) detachProjectGroupMemberTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req detachProjectGroupMemberArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}
	if strings.TrimSpace(req.MemberType) == "" {
		return nil, fmt.Errorf("member_type is required")
	}
	if strings.TrimSpace(req.MemberUUID) == "" {
		return nil, fmt.Errorf("member_uuid is required")
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, err := s.client.ProjectGroups.DetachMember(ctx, strings.TrimSpace(req.GroupUUID), strings.TrimSpace(req.MemberType), strings.TrimSpace(req.MemberUUID), &pipeops.ProjectGroupDetachOptions{
		WorkspaceUUID:  workspaceUUID,
		IncludeSession: req.IncludeSession,
	}); err != nil {
		return nil, err
	}
	return textResult("Project group member detached successfully"), nil
}

func (s *Server) getProjectGroupTopologyTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	groupUUID, err := requiredString(args, "group_uuid")
	if err != nil {
		return nil, err
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.GetTopology(ctx, groupUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) getProjectGroupSharedEnvTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	groupUUID, err := requiredString(args, "group_uuid")
	if err != nil {
		return nil, err
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.GetSharedEnv(ctx, groupUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) putProjectGroupSharedEnvTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req putProjectGroupSharedEnvArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}
	if req.Variables == nil {
		return nil, fmt.Errorf("variables is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.PutSharedEnv(ctx, strings.TrimSpace(req.GroupUUID), &pipeops.UpsertProjectGroupSharedEnvRequest{
		Variables:      req.Variables,
		Inject:         req.Inject,
		Overwrite:      req.Overwrite,
		Redeploy:       req.Redeploy,
		KeepReferences: req.KeepReferences,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) injectProjectGroupSharedEnvTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req injectProjectGroupSharedEnvArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.InjectSharedEnv(ctx, strings.TrimSpace(req.GroupUUID), &pipeops.InjectProjectGroupSharedEnvRequest{
		Overwrite:      req.Overwrite,
		Redeploy:       req.Redeploy,
		MemberUUIDs:    req.MemberUUIDs,
		KeepReferences: req.KeepReferences,
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) connectProjectGroupServicesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req connectProjectGroupServicesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GroupUUID) == "" {
		return nil, fmt.Errorf("group_uuid is required")
	}
	if strings.TrimSpace(req.ConsumerType) == "" {
		return nil, fmt.Errorf("consumer_type is required")
	}
	if strings.TrimSpace(req.ConsumerUUID) == "" {
		return nil, fmt.Errorf("consumer_uuid is required")
	}
	if strings.TrimSpace(req.ProviderType) == "" {
		return nil, fmt.Errorf("provider_type is required")
	}
	if strings.TrimSpace(req.ProviderUUID) == "" {
		return nil, fmt.Errorf("provider_uuid is required")
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.ConnectServices(ctx, strings.TrimSpace(req.GroupUUID), &pipeops.ConnectProjectGroupServicesRequest{
		ConsumerType: strings.TrimSpace(req.ConsumerType),
		ConsumerUUID: strings.TrimSpace(req.ConsumerUUID),
		ProviderType: strings.TrimSpace(req.ProviderType),
		ProviderUUID: strings.TrimSpace(req.ProviderUUID),
		Overwrite:    req.Overwrite,
		VariableSet:  strings.TrimSpace(req.VariableSet),
	}, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) redeployProjectGroupAppsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	groupUUID, err := requiredString(args, "group_uuid")
	if err != nil {
		return nil, err
	}

	opts, err := s.projectGroupWorkspaceOptions(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.RedeployApps(ctx, groupUUID, opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) resolveProjectGroupMemberTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req resolveProjectGroupMemberArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.MemberType) == "" {
		return nil, fmt.Errorf("member_type is required")
	}
	if strings.TrimSpace(req.MemberUUID) == "" {
		return nil, fmt.Errorf("member_uuid is required")
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.ResolveMember(ctx, &pipeops.ProjectGroupResolveOptions{
		WorkspaceUUID: workspaceUUID,
		MemberType:    strings.TrimSpace(req.MemberType),
		MemberUUID:    strings.TrimSpace(req.MemberUUID),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listProjectGroupCandidatesTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listProjectGroupCandidatesArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	workspaceUUID, err := s.resolveDefaultWorkspaceUUID(ctx, args)
	if err != nil {
		return nil, err
	}

	resp, _, err := s.client.ProjectGroups.ListCandidates(ctx, &pipeops.ProjectGroupCandidatesOptions{
		WorkspaceUUID: workspaceUUID,
		GroupUUID:     strings.TrimSpace(req.GroupUUID),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

// ── AI PR review tools ──────────────────────────────────────────────────────

type getAIReviewArgs struct {
	ReviewUUID  string `json:"review_uuid"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type listAIReviewsArgs struct {
	ProjectID   string `json:"project_id"`
	Limit       int    `json:"limit,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type createAIReviewFixPRArgs struct {
	ProjectID      string `json:"project_id"`
	ReviewUUID     string `json:"review_uuid"`
	FindingIndexes []int  `json:"finding_indexes,omitempty"`
	Mode           string `json:"mode,omitempty"`
	// Wait defaults to true when omitted (nil). false skips polling.
	Wait        *bool  `json:"wait,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type getAIReviewFixJobArgs struct {
	JobUUID     string `json:"job_uuid"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

func (s *Server) resolveProjectUUIDForAIReview(ctx context.Context, projectID, workspaceID string) (string, string, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return "", "", fmt.Errorf("project_id is required")
	}

	workspaceUUID := ""
	if strings.TrimSpace(workspaceID) != "" {
		ws, err := s.resolveWorkspaceReference(ctx, workspaceID)
		if err != nil {
			return "", "", err
		}
		workspaceUUID = projectWorkspaceUUID(nil, ws)
	}

	// Prefer direct UUID-style identifiers to avoid extra list calls.
	if isLikelyDirectProjectIdentifier(projectID) {
		return projectID, workspaceUUID, nil
	}

	workspace, project, err := s.findProjectReference(ctx, projectID, workspaceID)
	if err != nil {
		return "", "", err
	}
	uuid := firstNonEmptyString(
		extractString(lookupValue(project, "uuid", "UUID")),
		extractString(lookupValue(project, "id", "ID")),
		projectID,
	)
	if workspaceUUID == "" {
		workspaceUUID = projectWorkspaceUUID(project, workspace)
	}
	return uuid, workspaceUUID, nil
}

func (s *Server) optionalWorkspaceUUIDQuery(ctx context.Context, workspaceID string) (string, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return "", nil
	}
	ws, err := s.resolveWorkspaceReference(ctx, workspaceID)
	if err != nil {
		return "", err
	}
	return projectWorkspaceUUID(nil, ws), nil
}

func (s *Server) getAIReviewTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req getAIReviewArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	reviewUUID := strings.TrimSpace(req.ReviewUUID)
	if reviewUUID == "" {
		return nil, fmt.Errorf("review_uuid is required")
	}

	workspaceUUID, err := s.optionalWorkspaceUUIDQuery(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}

	path := withWorkspaceUUIDQuery(
		fmt.Sprintf("api/v1/ai-reviews/%s", url.PathEscape(reviewUUID)),
		workspaceUUID,
	)
	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) listAIReviewsTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req listAIReviewsArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}

	projectUUID, workspaceUUID, err := s.resolveProjectUUIDForAIReview(ctx, req.ProjectID, req.WorkspaceID)
	if err != nil {
		return nil, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	path := withQueryValues(
		fmt.Sprintf("api/v1/projects/%s/ai-reviews", url.PathEscape(projectUUID)),
		map[string]string{
			"limit":          fmt.Sprintf("%d", limit),
			"workspace_uuid": workspaceUUID,
		},
	)
	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}

func (s *Server) createAIReviewFixPRTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req createAIReviewFixPRArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	reviewUUID := strings.TrimSpace(req.ReviewUUID)
	if reviewUUID == "" {
		return nil, fmt.Errorf("review_uuid is required")
	}

	projectUUID, workspaceUUID, err := s.resolveProjectUUIDForAIReview(ctx, req.ProjectID, req.WorkspaceID)
	if err != nil {
		return nil, err
	}

	body := map[string]interface{}{}
	if len(req.FindingIndexes) > 0 {
		body["finding_indexes"] = req.FindingIndexes
	}
	if mode := strings.TrimSpace(req.Mode); mode != "" {
		body["mode"] = mode
	}

	path := withWorkspaceUUIDQuery(
		fmt.Sprintf(
			"api/v1/projects/%s/ai-reviews/%s/fix-pr",
			url.PathEscape(projectUUID),
			url.PathEscape(reviewUUID),
		),
		workspaceUUID,
	)
	resp, err := s.requestJSON(ctx, http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}

	// Idempotent short-circuit: controller returns already_exists when a job is
	// active or all findings were already applied (with pr_url on completed jobs).
	if already, _ := resp["already_exists"].(bool); already {
		return jsonResult(map[string]interface{}{
			"success":        true,
			"already_exists": true,
			"reason":         resp["reason"],
			"message":        firstString(resp["message"], "Existing fix job/PR reused — do not open another"),
			"data":           resp["data"],
			"fix_status":    resp["fix_status"],
			"pr_url":         extractAIReviewFixJobPRURL(resp),
		})
	}
	if st := strings.ToLower(strings.TrimSpace(extractAIReviewFixJobStatus(resp))); st == "completed" {
		return jsonResult(map[string]interface{}{
			"success":     true,
			"message":     firstString(resp["message"], "Fix PR already completed"),
			"data":        resp["data"],
			"fix_status": resp["fix_status"],
			"pr_url":      extractAIReviewFixJobPRURL(resp),
		})
	}

	// Default: wait so agents don't stop after "queued" without a pr_url.
	// Poll returns harness progress_hint while running.
	wait := true
	if req.Wait != nil {
		wait = *req.Wait
	}
	if !wait {
		return jsonResult(resp)
	}

	jobUUID := extractAIReviewFixJobUUID(resp)
	if jobUUID == "" {
		// Still return create response if shape is unexpected.
		return jsonResult(map[string]interface{}{
			"success": true,
			"message": "Fix PR job started but job uuid missing from response — call get_ai_review_fix_job if you have a uuid",
			"data":    resp,
		})
	}

	final, pollErr := s.pollAIReviewFixJob(ctx, jobUUID, workspaceUUID)
	if pollErr != nil {
		out := map[string]interface{}{
			"success":         false,
			"message":         pollErr.Error(),
			"create_response": resp,
		}
		if final != nil {
			out["poll"] = final
			if data, ok := final["data"]; ok {
				out["data"] = data
			}
		}
		if out["data"] == nil {
			out["data"] = map[string]interface{}{
				"uuid":   jobUUID,
				"status": "unknown",
			}
		}
		// Still return structured JSON so the agent can read status/error_message.
		return jsonResult(out)
	}
	return jsonResult(final)
}

func extractAIReviewFixJobUUID(resp map[string]interface{}) string {
	if resp == nil {
		return ""
	}
	// Standard controller envelope: { success, data: { uuid, status, ... } }
	if data, ok := resp["data"].(map[string]interface{}); ok {
		if u := firstNonEmptyString(
			extractString(lookupValue(data, "uuid", "UUID")),
			extractString(lookupValue(data, "job_uuid", "jobUUID")),
		); u != "" {
			return u
		}
	}
	return firstNonEmptyString(
		extractString(lookupValue(resp, "uuid", "UUID")),
		extractString(lookupValue(resp, "job_uuid", "jobUUID")),
	)
}

func extractAIReviewFixJobPRURL(resp map[string]interface{}) string {
	if resp == nil {
		return ""
	}
	if data, ok := resp["data"].(map[string]interface{}); ok {
		if u := extractString(lookupValue(data, "pr_url", "PRURL", "prUrl")); u != "" {
			return u
		}
	}
	if fs, ok := resp["fix_status"].(map[string]interface{}); ok {
		if latest, ok := fs["latest_job"].(map[string]interface{}); ok {
			if u := extractString(lookupValue(latest, "pr_url", "PRURL", "prUrl")); u != "" {
				return u
			}
		}
	}
	return extractString(lookupValue(resp, "pr_url", "PRURL", "prUrl"))
}

func firstString(v interface{}, fallback string) string {
	if s := strings.TrimSpace(extractString(v)); s != "" {
		return s
	}
	return fallback
}

// pollAIReviewFixJob waits until the fix job is completed or failed (or timeout).
func (s *Server) pollAIReviewFixJob(ctx context.Context, jobUUID, workspaceUUID string) (map[string]interface{}, error) {
	const (
		interval = 2 * time.Second
		// LLM apply + GitHub writes can take several minutes on large reviews.
		// Heartbeats from Cortex keep the SSE stream open during this wait.
		maxWait = 5 * time.Minute
	)
	deadline := time.Now().Add(maxWait)
	path := withWorkspaceUUIDQuery(
		fmt.Sprintf("api/v1/ai-reviews/fix-jobs/%s", url.PathEscape(jobUUID)),
		workspaceUUID,
	)

	var last map[string]interface{}
	for {
		if err := ctx.Err(); err != nil {
			return last, fmt.Errorf("cancelled while waiting for fix job %s: %w", jobUUID, err)
		}
		resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
		if err != nil {
			return last, fmt.Errorf("poll fix job %s: %w", jobUUID, err)
		}
		last = resp
		status := strings.ToLower(strings.TrimSpace(extractAIReviewFixJobStatus(resp)))
		// Attach a human-readable progress hint for agents (latest running step).
		if data, ok := resp["data"].(map[string]interface{}); ok {
			if hint := latestFixJobProgressHint(data); hint != "" {
				data["progress_hint"] = hint
			}
		}
		switch status {
		case "completed", "failed":
			return resp, nil
		}
		if time.Now().After(deadline) {
			return resp, fmt.Errorf(
				"fix job %s still %q after %s — call get_ai_review_fix_job again; do not assume success",
				jobUUID, status, maxWait,
			)
		}
		select {
		case <-ctx.Done():
			return last, fmt.Errorf("cancelled while waiting for fix job %s: %w", jobUUID, ctx.Err())
		case <-time.After(interval):
		}
	}
}

func extractAIReviewFixJobStatus(resp map[string]interface{}) string {
	if resp == nil {
		return ""
	}
	if data, ok := resp["data"].(map[string]interface{}); ok {
		if s := extractString(lookupValue(data, "status", "Status")); s != "" {
			return s
		}
	}
	return extractString(lookupValue(resp, "status", "Status"))
}

// latestFixJobProgressHint picks the newest running step label, else last step.
func latestFixJobProgressHint(data map[string]interface{}) string {
	if data == nil {
		return ""
	}
	raw, ok := data["progress"]
	if !ok {
		return ""
	}
	arr, ok := raw.([]interface{})
	if !ok || len(arr) == 0 {
		return ""
	}
	var lastLabel string
	for i := len(arr) - 1; i >= 0; i-- {
		step, ok := arr[i].(map[string]interface{})
		if !ok {
			continue
		}
		label := strings.TrimSpace(extractString(lookupValue(step, "label", "Label")))
		status := strings.ToLower(strings.TrimSpace(extractString(lookupValue(step, "status", "Status"))))
		detail := strings.TrimSpace(extractString(lookupValue(step, "detail", "Detail")))
		if label == "" {
			continue
		}
		if lastLabel == "" {
			lastLabel = label
			if detail != "" {
				lastLabel = label + " — " + detail
			}
		}
		if status == "running" {
			if detail != "" {
				return label + " — " + detail
			}
			return label
		}
	}
	return lastLabel
}

func (s *Server) getAIReviewFixJobTool(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	var req getAIReviewFixJobArgs
	if err := decodeArguments(args, &req); err != nil {
		return nil, err
	}
	jobUUID := strings.TrimSpace(req.JobUUID)
	if jobUUID == "" {
		return nil, fmt.Errorf("job_uuid is required")
	}

	workspaceUUID, err := s.optionalWorkspaceUUIDQuery(ctx, req.WorkspaceID)
	if err != nil {
		return nil, err
	}

	path := withWorkspaceUUIDQuery(
		fmt.Sprintf("api/v1/ai-reviews/fix-jobs/%s", url.PathEscape(jobUUID)),
		workspaceUUID,
	)
	resp, err := s.requestJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return jsonResult(resp)
}
