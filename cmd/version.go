package cmd

import (
	"fmt"

	ver "github.com/hashicorp/go-version"
)

//export binary perperties
var (
	GitCommit string
	GitTag    string
	BuildDate string

	version    = "v6.0.0"
	prerelease = "alpha.1" // blank if full release
)

func buildVersion() string {
	verStr := version
	if prerelease != "" {
		verStr = fmt.Sprintf("%s-%s", version, prerelease)
	}

	// check for git tag via ldflags
	if len(GitTag) > 0 {
		verStr = GitTag
	}

	// make sure we fail fast (panic) if bad version - this will get caught in CI tests
	ver.Must(ver.NewVersion(verStr))
	return verStr
}
