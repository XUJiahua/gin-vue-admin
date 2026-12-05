// Package legacytools classifies legacy data tools excluded from production.
package legacytools

import "strings"

// Contains uses a matched route pattern with the configured server prefix removed.
// The same namespace is denied even if a future router accidentally registers it.
func Contains(path string) bool {
	for _, namespace := range []string{"/sysExportTemplate", "/fileUploadAndDownload", "/attachmentCategory", "/sysVersion", "/sysApiToken", "/customer"} {
		if path == namespace || strings.HasPrefix(path, namespace+"/") {
			return true
		}
	}
	return false
}
