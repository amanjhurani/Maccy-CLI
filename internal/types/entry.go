package types

import (
	"fmt"
	"strings"
	"time"
)

type EntryType string

const (
	TypeText EntryType = "text"
	TypeURL  EntryType = "url"
	TypeCode EntryType = "code"
	TypeCmd  EntryType = "cmd"
)

type Entry struct {
	ID        int64
	Text      string
	Type      EntryType
	Pinned    bool
	CreatedAt time.Time
}

func (e Entry) ShortTime() string {
	d := time.Since(e.CreatedAt)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return e.CreatedAt.Format("Jan 2")
	}
}

func DetectType(s string) EntryType {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return TypeURL
	}
	cmdPrefixes := []string{"git ", "npm ", "go ", "docker ", "brew ", "pip ", "curl ", "ssh ", "cd ", "ls ", "mv ", "cp ", "rm ", "sudo ", "make ", "kubectl "}
	lower := strings.ToLower(s)
	for _, p := range cmdPrefixes {
		if strings.HasPrefix(lower, p) {
			return TypeCmd
		}
	}
	codeMarkers := []string{"func ", "const ", "var ", "import ", "package ", "class ", "def ", "SELECT ", "INSERT ", "UPDATE ", ":=", "=>", "->", "{", "};"}
	for _, m := range codeMarkers {
		if strings.Contains(s, m) {
			return TypeCode
		}
	}
	return TypeText
}
