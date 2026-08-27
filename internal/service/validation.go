package service

import "strings"

func required(value string) bool     { return strings.TrimSpace(value) != "" }
func normalized(value string) string { return strings.TrimSpace(value) }
