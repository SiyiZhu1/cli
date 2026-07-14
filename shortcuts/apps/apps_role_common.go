// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package apps

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/larksuite/cli/internal/validate"
	"github.com/larksuite/cli/shortcuts/common"
)

const (
	roleListPath         = apiBasePath + "/apps/%s/roles"
	roleItemPath         = apiBasePath + "/apps/%s/roles/%s"
	roleMemberListPath   = apiBasePath + "/apps/%s/roles/%s/member_list"
	roleMemberAddPath    = apiBasePath + "/apps/%s/roles/%s/member_add"
	roleMemberRemovePath = apiBasePath + "/apps/%s/roles/%s/member_remove"
	roleMatchListPath    = apiBasePath + "/apps/%s/user_role_list"
	defaultRolePageSize  = 20
	maxRolePageSize      = 100
	maxRoleMembers       = 100
)

var optionalRoleIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

const (
	roleAppHint    = "verify --app-id is a Miaoda app_id you can access; list apps with `lark-cli apps +list`"
	roleItemHint   = "verify --role-id belongs to the app; if you only know a role name, resolve it with `lark-cli apps +role-list --app-id <app_id> --name <exact_name>` and use the unique returned role_id"
	roleCreateHint = "verify --app-id and role fields; omit --role-id unless you need a caller-provided role ID"
	roleMemberHint = "verify --role-id and member IDs; use user open_id, open_department_id, or open_chat_id values"
	roleMatchHint  = "use --user-id with a user open_id; do not pass role_id or enumerate roles manually"

	roleIDRequiredDesc = "role ID (required; [A-Za-z0-9_-]{1,64}; use role-list to find it)"
)

type roleMemberGroups struct {
	Users       []string `json:"users"`
	Departments []string `json:"departments"`
	Chats       []string `json:"chats"`
}

type roleMemberKind struct {
	memberType string
	dataKey    string
	flagName   string
	prefix     string
}

var roleMemberKinds = []roleMemberKind{
	{memberType: "user", dataKey: "users", flagName: "--users", prefix: "ou_"},
	{memberType: "department", dataKey: "departments", flagName: "--departments", prefix: "od-"},
	{memberType: "chat", dataKey: "chats", flagName: "--chats", prefix: "oc_"},
}

func roleAppID(rctx *common.RuntimeContext) string {
	return strings.TrimSpace(rctx.Str("app-id"))
}

func roleID(rctx *common.RuntimeContext) string {
	return strings.TrimSpace(rctx.Str("role-id"))
}

func validateRoleAppID(rctx *common.RuntimeContext) error {
	appID := roleAppID(rctx)
	if appID == "" {
		return appsValidationParamError("--app-id", "--app-id is required").
			WithHint("list your apps with `lark-cli apps +list`")
	}
	if strings.HasPrefix(appID, "cli_") {
		return appsValidationParamError("--app-id", "--app-id must be a Miaoda app_id, not a Lark app_id").
			WithHint("pass the app_... value from `lark-cli apps +list`, not the cli_... credential app id")
	}
	if !strings.HasPrefix(appID, "app_") || len(appID) == len("app_") {
		return appsValidationParamError("--app-id", "--app-id must be a Miaoda app_id starting with app_").
			WithHint("list Miaoda apps with `lark-cli apps +list`, then pass the returned app_id")
	}
	// app-id must not contain forward slashes (apps are identified by app_xxx IDs).
	for _, r := range appID {
		if r == '/' || r == '\\' || unicode.IsSpace(r) || unicode.IsControl(r) {
			return appsValidationParamError("--app-id", "--app-id must not contain slashes, whitespace, or control characters")
		}
	}
	// Defense-in-depth: block path traversal and URL metacharacters.
	if err := validateRolePathSegmentSafe(appID, "--app-id"); err != nil {
		return err
	}
	return nil
}

func validateRoleID(rctx *common.RuntimeContext) error {
	if err := validateRoleAppID(rctx); err != nil {
		return err
	}
	roleID := roleID(rctx)
	if roleID == "" {
		return appsValidationParamError("--role-id", "--role-id is required").
			WithHint("list roles with `lark-cli apps +role-list --app-id <app_id>`")
	}
	return validateExistingRoleIDValue(roleID)
}

// validateRolePathSegmentSafe rejects path-traversal segments ("..") and URL
// metacharacters (? # %) in values interpolated into a URL path, providing
// defense-in-depth alongside validate.EncodePathSegment.
func validateRolePathSegmentSafe(value, flagName string) error {
	for _, seg := range strings.Split(value, "/") {
		if seg == ".." {
			return appsValidationParamError(flagName, "%s must not contain '..' path traversal", flagName).
				WithHint("provide a valid %s without path traversal", flagName)
		}
	}
	if strings.ContainsAny(value, "?#%") {
		return appsValidationParamError(flagName, "%s contains invalid URL characters (?, #, %%)", flagName).
			WithHint("provide a valid %s without URL metacharacters", flagName)
	}
	return nil
}

func validateOptionalRoleID(roleID string) error {
	roleID = strings.TrimSpace(roleID)
	if roleID == "" {
		return nil
	}
	return validateCreateRoleIDValue(roleID)
}

func validateCreateRoleIDValue(roleID string) error {
	if !optionalRoleIDPattern.MatchString(roleID) {
		return appsValidationParamError("--role-id", "--role-id must match [A-Za-z0-9_-]{1,64}").
			WithHint("omit --role-id to let the server generate one")
	}
	return nil
}

func validateExistingRoleIDValue(roleID string) error {
	if !optionalRoleIDPattern.MatchString(roleID) {
		return appsValidationParamError("--role-id", "--role-id must match [A-Za-z0-9_-]{1,64}").
			WithHint("resolve the role with `lark-cli apps +role-list --app-id <app_id> --name <exact_name>` and pass its role_id")
	}
	return nil
}

func buildRolePageParams(rctx *common.RuntimeContext) (map[string]interface{}, error) {
	limit := defaultRolePageSize
	if rctx.Changed("page-size") {
		limit = rctx.Int("page-size")
	}
	if limit < 1 || limit > maxRolePageSize {
		return nil, appsValidationParamError("--page-size", "--page-size must be between 1 and %d", maxRolePageSize).
			WithHint("use --page-size between 1 and 100")
	}

	offset := 0
	pageToken := strings.TrimSpace(rctx.Str("page-token"))
	if pageToken != "" {
		parsedOffset, err := strconv.Atoi(pageToken)
		if err != nil || parsedOffset < 0 {
			return nil, appsValidationParamError("--page-token", "--page-token must be a non-negative integer offset").
				WithHint("reuse page_token from the previous +role-list response")
		}
		offset = parsedOffset
	}

	return map[string]interface{}{
		"limit":  limit,
		"offset": offset,
	}, nil
}

func roleNextPageToken(offset, limit int, hasMore bool) string {
	if !hasMore {
		return ""
	}
	return strconv.Itoa(offset + limit)
}

func splitRoleMemberCSV(s, flagName string) ([]string, error) {
	parts := strings.Split(s, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		// Reject values containing whitespace, control characters, or URL metacharacters
		// (member IDs are open_id/open_department_id/open_chat_id which are safe tokens).
		if err := validateMemberID(value, flagName); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

// validateMemberID rejects values containing characters that are invalid in
// open_id / open_department_id / open_chat_id tokens (whitespace, controls, URL metacharacters).
func validateMemberID(value, flagName string) error {
	if err := validateMemberIDPrefix(value, flagName); err != nil {
		return err
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return appsValidationParamError(flagName, "member IDs must not contain whitespace or control characters").
				WithHint("pass comma-separated open_id/open_department_id/open_chat_id values without spaces")
		}
		if r == '?' || r == '#' || r == '%' || r == '/' || r == '\\' {
			return appsValidationParamError(flagName, "member IDs must not contain URL metacharacters (?, #, %, /, \\)").
				WithHint("pass comma-separated open_id/open_department_id/open_chat_id values without URL characters")
		}
	}
	return nil
}

func validateMemberIDPrefix(value, flagName string) error {
	kind, ok := roleMemberKindForFlag(flagName)
	if !ok {
		return nil
	}
	if !strings.HasPrefix(value, kind.prefix) || len(value) == len(kind.prefix) {
		return appsValidationParamError(flagName, "%s must use %s IDs", flagName, kind.prefix).
			WithHint("resolve names or emails to open IDs before calling role member commands")
	}
	return nil
}

func roleMemberKindForFlag(flagName string) (roleMemberKind, bool) {
	if flagName == "--user-id" {
		flagName = "--users"
	}
	for _, kind := range roleMemberKinds {
		if kind.flagName == flagName {
			return kind, true
		}
	}
	return roleMemberKind{}, false
}

func roleMemberKindForType(memberType string) (roleMemberKind, bool) {
	for _, kind := range roleMemberKinds {
		if kind.memberType == memberType {
			return kind, true
		}
	}
	return roleMemberKind{}, false
}

func roleDisplayValue(value string) string {
	value = validate.SanitizeForTerminal(value)
	value = strings.NewReplacer("\n", " ", "\t", " ").Replace(value)
	return strings.TrimSpace(value)
}

func buildRoleMemberGroups(usersCSV, departmentsCSV, chatsCSV string) (roleMemberGroups, error) {
	users, err := splitRoleMemberCSV(usersCSV, "--users")
	if err != nil {
		return roleMemberGroups{}, err
	}
	departments, err := splitRoleMemberCSV(departmentsCSV, "--departments")
	if err != nil {
		return roleMemberGroups{}, err
	}
	chats, err := splitRoleMemberCSV(chatsCSV, "--chats")
	if err != nil {
		return roleMemberGroups{}, err
	}
	groups := roleMemberGroups{
		Users:       users,
		Departments: departments,
		Chats:       chats,
	}
	total := len(groups.Users) + len(groups.Departments) + len(groups.Chats)
	if total == 0 {
		return groups, appsValidationParamError("--users", "at least one of --users, --departments, or --chats is required").
			WithHint("resolve names to IDs first, then pass --users open_id, --departments open_department_id, or --chats open_chat_id")
	}
	if total > maxRoleMembers {
		return groups, appsValidationParamError(firstRoleMemberParam(groups), "role members cannot exceed %d", maxRoleMembers).
			WithHint("reduce the atomic request to at most 100 members; the CLI does not split member writes automatically")
	}
	return groups, nil
}

func buildRoleMemberBody(groups roleMemberGroups) map[string]interface{} {
	body := map[string]interface{}{}
	if len(groups.Users) > 0 {
		body["users"] = groups.Users
	}
	if len(groups.Departments) > 0 {
		body["departments"] = groups.Departments
	}
	if len(groups.Chats) > 0 {
		body["chats"] = groups.Chats
	}
	return body
}

func firstRoleMemberParam(groups roleMemberGroups) string {
	if len(groups.Users) > 0 {
		return "--users"
	}
	if len(groups.Departments) > 0 {
		return "--departments"
	}
	return "--chats"
}
