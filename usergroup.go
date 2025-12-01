package sshx

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// validUserGroupName validates that a username or group name is safe
// Allows alphanumeric, underscore, hyphen, and dot (common in valid usernames)
var validUserGroupName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// validateUserGroupName checks if a user or group name is safe to use in shell commands
func validateUserGroupName(name string) error {
	if name == "" {
		return nil
	}
	if !validUserGroupName.MatchString(name) {
		return fmt.Errorf("invalid user/group name: %q (contains unsafe characters)", name)
	}
	if len(name) > 32 {
		return fmt.Errorf("invalid user/group name: %q (too long, max 32 chars)", name)
	}
	return nil
}

// resolveUserGroup resolves user and group names to their UIDs and GIDs
// Note: If only owner is provided, group defaults to owner's primary group
// If only group is provided, owner defaults to group (for symmetry)
func (m *Machine) resolveUserGroup(owner, group string) (int, int, error) {
	if owner == "" && group == "" {
		return -1, -1, nil
	}

	// Validate input to prevent command injection
	if err := validateUserGroupName(owner); err != nil {
		return 0, 0, err
	}
	if err := validateUserGroupName(group); err != nil {
		return 0, 0, err
	}

	// Default behavior: if only one is specified, use it for both lookups
	if owner != "" && group == "" {
		group = owner
	}
	if owner == "" && group != "" {
		owner = group
	}

	uid, err := m.lookupUID(owner)
	if err != nil {
		return 0, 0, err
	}

	// If group == owner → use primary GID for efficiency
	var gid int
	if group == owner {
		gid, err = m.lookupPrimaryGID(owner)
	} else {
		gid, err = m.lookupGIDByGroupName(group)
	}

	if err != nil {
		return 0, 0, err
	}

	return uid, gid, nil
}

// lookupUID returns the UID for a given username
func (m *Machine) lookupUID(user string) (int, error) {
	if err := validateUserGroupName(user); err != nil {
		return 0, err
	}

	// Using explicit /dev/null redirect instead of shell redirection for clarity
	cmd := fmt.Sprintf("id -u '%s' 2>/dev/null", user)
	out, err := m.Run(cmd)
	if err != nil || strings.TrimSpace(out) == "" {
		return 0, fmt.Errorf("failed to lookup UID for user %q", user)
	}

	return strconv.Atoi(strings.TrimSpace(out))
}

// lookupPrimaryGID returns the primary GID for a given username
func (m *Machine) lookupPrimaryGID(user string) (int, error) {
	if err := validateUserGroupName(user); err != nil {
		return 0, err
	}

	cmd := fmt.Sprintf("id -g '%s' 2>/dev/null", user)
	out, err := m.Run(cmd)
	if err != nil || strings.TrimSpace(out) == "" {
		return 0, fmt.Errorf("failed to lookup primary GID for user %q", user)
	}

	return strconv.Atoi(strings.TrimSpace(out))
}

// lookupGIDByGroupName returns the GID for a given group name
func (m *Machine) lookupGIDByGroupName(group string) (int, error) {
	if err := validateUserGroupName(group); err != nil {
		return 0, err
	}

	cmd := fmt.Sprintf("getent group '%s' | cut -d: -f3", group)
	out, err := m.Run(cmd)
	if err != nil || strings.TrimSpace(out) == "" {
		return 0, fmt.Errorf("failed to lookup GID for group %q", group)
	}

	return strconv.Atoi(strings.TrimSpace(out))
}
