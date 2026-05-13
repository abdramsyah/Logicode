package util

import "fmt"

func FormatRbacSubject(userID uint) string {
	return fmt.Sprintf("user%d", userID)
}

func FormatRbacRole(roleID uint) string {
	return fmt.Sprintf("role%d", roleID)
}
