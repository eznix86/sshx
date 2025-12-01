package sshx

import (
	"fmt"
	"strings"
)

// ParseTarget parses a target string in the format [user@]host[:port]
func ParseTarget(input string) (string, string, int) {
	user := DefaultUser
	port := DefaultSSHPort

	if strings.Contains(input, "@") {
		parts := strings.Split(input, "@")
		user = parts[0]
		input = parts[1]
	}

	if strings.Contains(input, ":") {
		parts := strings.Split(input, ":")
		input = parts[0]
		fmt.Sscanf(parts[1], "%d", &port)
	}

	return user, input, port
}
