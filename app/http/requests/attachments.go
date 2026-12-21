package requests

import (
	"maps"

	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"
)

// withFiles adds the checks of the files a ticket or a reply may bring: at
// most three photos or PDFs of 5 MB each. The content decides what a file
// is, not its name: a program renamed photo.jpg is refused.
func withFiles(rules validation.Rules) validation.Rules {
	rules["files"] = "array|max:3"
	rules["files.*"] = []any{rule.File().Types("jpg", "png", "webp", "pdf").Max("5mb")}
	return rules
}

// withFileMessages adds the messages of those checks.
func withFileMessages(messages map[string]string) map[string]string {
	maps.Copy(messages, map[string]string{
		"files.max":     "Send at most 3 files.",
		"files.*.mimes": "Send a photo (JPG, PNG or WebP) or a PDF.",
		"files.*.max":   "A file can be at most 5 MB.",
	})
	return messages
}
