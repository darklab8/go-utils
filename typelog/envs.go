package typelog

import (
	"os"
	"strings"
)

const (
	TOOL_NAME = "typelog"
)

type TypelogEnvs struct {
	EnableJson        bool
	EnableFileShown   bool
	EnableScopesShown bool
}

var Env, envPresent = readEnv()

func readEnv() (values, present TypelogEnvs) {
	// An explicit false overrides a logger option. Empty values leave it alone.
	flag := func(names ...string) (enabled, set bool) {
		for _, name := range names {
			value := os.Getenv(strings.ToUpper(TOOL_NAME) + "_" + name)
			enabled = enabled || value == "true"
			set = set || value != ""
		}
		return
	}
	values.EnableJson, present.EnableJson = flag("LOG_JSON", "JSON")
	values.EnableFileShown, present.EnableFileShown = flag("LOG_FILE_SHOWING", "FILES")
	values.EnableScopesShown, present.EnableScopesShown = flag("SCOPES")
	return
}
