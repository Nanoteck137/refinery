package refinery

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/golang-cz/devslog"
)

var AppName = "refinery"
var CliAppName = AppName + "-cli"

var Version = "no-version"
var Commit = "no-commit"

var BootTime = time.Now()

func VersionTemplate(appName string) string {
	return fmt.Sprintf(
		"%s: %s (%s)\n",
		appName, Version, Commit,
	)
}

func DefaultLogger() *slog.Logger {
	if Version == "no-version" || Commit == "no-commit" || os.Getenv("REFINERY_DEV") != "" {
		return slog.New(devslog.NewHandler(os.Stdout, nil))
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func init() {
	slog.SetDefault(DefaultLogger())
}
