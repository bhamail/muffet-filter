package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockMuffetExecutor struct {
	result string
	err    error
}

func (m *mockMuffetExecutor) Check(args *arguments) (string, error) {
	return m.result, m.err
}

type mockMuffetFactory struct {
	executor *mockMuffetExecutor
}

func (m *mockMuffetFactory) Create(options muffetOptions) muffetExecutor {
	return m.executor
}

func TestCommandFilter_Help(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{})

	ok := cf.Run([]string{"--help"})

	assert.True(t, ok)
	assert.Equal(t, strings.TrimSpace(help())+"\n", stdout.String())
	assert.Empty(t, stderr.String())
}

func TestCommandFilter_Version(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{})

	// Save original values
	origVersion := version
	origCommit := commit
	origDate := date
	defer func() {
		version = origVersion
		commit = origCommit
		date = origDate
	}()

	version = "1.2.3"
	commit = "abc"
	date = "2023-01-01"

	ok := cf.Run([]string{"--version"})

	assert.True(t, ok)
	assert.Equal(t, "muffet-filter version \"1.2.3\" 2023-01-01 (abc)\n", stdout.String())
	assert.Empty(t, stderr.String())
}

func TestCommandFilter_ArgumentError(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{})

	// Too many arguments
	ok := cf.Run([]string{"url1", "url2"})

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), "invalid number of arguments")
	assert.Empty(t, stdout.String())
	assert.NotContains(t, stderr.String(), "muffet-filter version")
}

func TestCommandFilter_MuffetError(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	mockExec := &mockMuffetExecutor{err: errors.New("muffet failed")}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"https://example.com"})

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), "muffet failed")
	assert.Contains(t, stderr.String(), fmt.Sprintf("%s version \"%s\" %s (%s)\n", agentName, version, date, commit))
	assert.Empty(t, stdout.String())
}

func TestCommandFilter_Success(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	// Empty array of results means no broken links found by muffet
	mockExec := &mockMuffetExecutor{result: "[]"}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"https://example.com"})

	assert.True(t, ok)
	assert.Empty(t, stdout.String())
	assert.Equal(t, fmt.Sprintf("%s version \"%s\" %s (%s)\n", agentName, version, date, commit), stderr.String())
}

func TestCommandFilter_NoVersion(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		result string
		err    error
		ok     bool
		stdout string
		stderr string
	}{
		{name: "success", args: []string{"--no-version", "https://example.com"}, result: "[]", ok: true},
		{name: "error", args: []string{"--no-version", "https://example.com"}, err: errors.New("muffet failed"), stderr: "muffet failed\n"},
		{name: "explicit version", args: []string{"--no-version", "--version"}, ok: true, stdout: versionInfo() + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: &mockMuffetExecutor{result: tc.result, err: tc.err}})

			assert.Equal(t, tc.ok, cf.Run(tc.args))
			assert.Equal(t, tc.stdout, stdout.String())
			assert.Equal(t, tc.stderr, stderr.String())
		})
	}
}

func TestCommandFilter_NoVersionBrokenLinks(t *testing.T) {
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	mockExec := &mockMuffetExecutor{result: `[{"url":"https://example.com","links":[{"url":"https://broken.com","error":"404 Not Found"}]}]`}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"--no-version", "https://example.com"})

	assert.False(t, ok)
	assert.True(t, json.Valid(stdout.Bytes()))
	assert.Contains(t, stdout.String(), "https://broken.com")
	assert.Empty(t, stderr.String())
}

func TestCommandFilter_BrokenLinks(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	// Sample JSON report from muffet
	jsonReport := `[
			{
				"url": "https://example.com",
				"links": [
					{
						"url": "https://broken.com",
						"error": "404 Not Found"
					}
				]
			}
		]`

	mockExec := &mockMuffetExecutor{result: jsonReport}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"https://example.com"})

	assert.False(t, ok)
	assert.Contains(t, stdout.String(), "https://broken.com")
	assert.True(t, json.Valid(stdout.Bytes()))
	assert.Equal(t, fmt.Sprintf("%s version \"%s\" %s (%s)\n", agentName, version, date, commit), stderr.String())
}

func TestCommandFilter_Run(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	mockExec := &mockMuffetExecutor{err: errors.New("execution error")}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"https://example.com"})

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), "execution error")
}

func TestCommandFilter_PrintErrorTerminal(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cf := newCommandFilter(stdout, stderr, true, &mockMuffetFactory{})

	cf.printError("some error")

	assert.Contains(t, stderr.String(), "some error")
	// Should contain ANSI escape codes for red color
	assert.Contains(t, stderr.String(), "\x1b[31m")
}

func TestCommandFilter_IgnoreListError(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	mockExec := &mockMuffetExecutor{result: "[]"}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"--ignores", "non-existent.json", "https://example.com"})

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), "no such file or directory")
}

func TestCommandFilter_LoadReportError(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	mockExec := &mockMuffetExecutor{result: "invalid json"}
	cf := newCommandFilter(stdout, stderr, false, &mockMuffetFactory{executor: mockExec})

	ok := cf.Run([]string{"https://example.com"})

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), "invalid character")
}
