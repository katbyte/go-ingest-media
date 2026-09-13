package main

import (
	"os"

	c "github.com/gookit/color" // nolint: misspell
	"github.com/katbyte/go-ingest-media/cli"
	"github.com/katbyte/go-kt/clog"
)

const cmdName = "go-ingest-media"

func main() {
	// the log level comes from GO_INGEST_MEDIA_LOG; read it once here, before anything logs
	clog.SetLevelFromEnv("GO_INGEST_MEDIA_LOG")

	cmd, err := cli.Make(cmdName)
	if err != nil {
		clog.Log.Error(c.Sprintf("<red>%s: building cmd</> %v", cmdName, err))

		os.Exit(1)
	}

	if err := cmd.Execute(); err != nil {
		clog.Log.Error(c.Sprintf("<red>%s:</> %v", cmdName, err))

		os.Exit(1)
	}

	os.Exit(0)
}
