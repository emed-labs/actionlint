package actionlint

import "strings"

// localUsesPath normalizes a uses specification which actionlint can resolve in
// the current project. For metadata lookup, a self-repository reference points
// to the same project file as the corresponding workspace-relative reference.
func localUsesPath(spec string) (string, bool) {
	if strings.HasPrefix(spec, "./") {
		return spec, true
	}
	if strings.HasPrefix(spec, "$/") && len(spec) > 2 {
		return "./" + spec[2:], true
	}
	return "", false
}
