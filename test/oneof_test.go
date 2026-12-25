package test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidOneOfUseCase(t *testing.T) {
	writeTestFile(t, "valid.ts", `
import {LogEntryLevel, LogService} from "./log.pb";
import {DataSource} from "./datasource/datasource.pb"
import {Environment} from "./environment.pb"

(async () => {
  const cloudSourceResult = await LogService.FetchLog({
    source: DataSource.Cloud,
    service: "cloudService"
  })

  const dataCentreSourceResult = await LogService.StreamLog({
    source: DataSource.DataCentre,
    application: "data-centre-app"
  })

  const pushLogResult = await LogService.PushLog({
    entry: {
      service: "test",
      level: LogEntryLevel.INFO,
      elapsed: 5,
      env: Environment.Production,
      message: "error message ",
      tags: ["activity1", "service1"],
      timestamp: 1592221950509.390,
      hasStackTrace: true,
      stackTraces: [{
        exception: {
          type: 'network',
          message: "timeout connecting to xyz",
        },
        lines: [{
          identifier: "A.method1",
          file: "a.java",
          line: "233",
        }],
      }],
    },
    source: DataSource.Cloud
  })
})()
    `)
	cmd := getTSCCommand(t)
	err := cmd.Run()
	require.NoError(t, err)
	assert.Equal(t, 0, cmd.ProcessState.ExitCode())
}

func getTSCCommand(t *testing.T) *exec.Cmd {
	cmd := exec.CommandContext(t.Context(), "npx", "tsc", "--project", "../testdata/", "--noEmit")
	cmd.Dir = "../testdata/"
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	return cmd
}

func TestInvalidOneOfUseCase(t *testing.T) {
	writeTestFile(t, "invalid.ts", `
import {LogService} from "./log.pb";
import {DataSource} from "./datasource/datasource.pb"

(async () => {
  const cloudSourceResult = await LogService.FetchLog({
    source: DataSource.Cloud,
    service: "cloudService",
    application: "cloudApplication"
  })

})()
    `)
	cmd := getTSCCommand(t)
	err := cmd.Run()
	require.Error(t, err)
	assert.NotEqual(t, 0, cmd.ProcessState.ExitCode())
}

func writeTestFile(t *testing.T, fname, content string) {
	t.Helper()
	path := "../testdata/" + fname
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	t.Cleanup(func() { require.NoError(t, os.Remove(path)) })
}
