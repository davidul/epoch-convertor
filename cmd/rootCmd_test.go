package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test_Execute_RootHelp verifies that the root command prints usage/help.
func Test_Execute_RootHelp(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)
	RootCmd.SetArgs([]string{"--help"})

	err := RootCmd.Execute()
	if !assert.NoError(t, err, "root command should execute without error") {
		return
	}
	out := b.String()
	assert.Contains(t, out, "epc", "help output should mention the command")
	assert.True(t, strings.Contains(out, "flags") || strings.Contains(out, "Flags"),
		"help output should list flags, got: %q", out)
}

// Test_Execute_RootUnknownFlag verifies the root command fails on unknown flags.
func Test_Execute_RootUnknownFlag(t *testing.T) {
	b := new(bytes.Buffer)
	RootCmd.SetOut(b)
	RootCmd.SetErr(b)
	RootCmd.SetArgs([]string{"--not-a-real-flag"})

	err := RootCmd.Execute()
	assert.Error(t, err, "unknown flag should produce an error")
}