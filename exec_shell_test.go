package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommandRun(t *testing.T) {
	ok := newCommandFilter(
		io.Discard,
		io.Discard,
		false,
		newFakeMuffetFactory("hello", nil),
	).Run([]string{"https://foo.com"})

	assert.True(t, ok)
}

func TestExecCommandLs(t *testing.T) {
	textOut, textErr, exitCode, err := executeCommand(false, "ls", "-alh")

	assert.True(t, strings.Contains(textOut, ".."), "textOut missing `..`:\n%s", textOut)
	assert.True(t, strings.Contains(textOut, "\n"), "textOut missing newline:\n%s", textOut)
	assert.Equal(t, "", textErr)
	assert.Equal(t, 0, exitCode)
	assert.Nil(t, err)
}
func TestExecCommandExitCodeNonZero(t *testing.T) {
	textOut, textErr, exitCode, err := executeCommand(false, "egrep", "hello", "./main.go")

	assert.Equal(t, "", textOut)
	assert.Equal(t, "", textErr)
	assert.Equal(t, 1, exitCode)
	assert.EqualError(t, err, "exit status 1")
}
func TestExecCommandBadCommand(t *testing.T) {
	textOut, textErr, exitCode, err := executeCommand(false, "noSuchCommand", "-alh")

	assert.Equal(t, "", textOut)
	assert.Equal(t, "", textErr)
	assert.Equal(t, -1, exitCode)
	assert.EqualError(t, err, "exec: \"noSuchCommand\": executable file not found in $PATH")
}

func TestExecCommandCapturesOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	textOut, textErr, exitCode, err := executeCommand(false, "sh", "-c", "printf 'first\nlast'; printf 'error\ndetail' >&2; exit 7")

	assert.Equal(t, "first\nlast", textOut)
	assert.Equal(t, "error\ndetail", textErr)
	assert.Equal(t, 7, exitCode)
	assert.EqualError(t, err, "exit status 7")
}

func TestHasWget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX executable")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)

	found, path := hasWget()
	assert.False(t, found)
	assert.Empty(t, path)

	wget := filepath.Join(dir, "wget")
	if err := os.WriteFile(wget, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	found, path = hasWget()
	assert.True(t, found)
	assert.Equal(t, wget, path)
}

func TestGetMuffetExplicitExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "muffet")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}

	downloaded, actualPath, err := getMuffet(&arguments{MuffetPath: path})
	assert.NoError(t, err)
	assert.False(t, downloaded)
	assert.Equal(t, path, actualPath)
}

func TestGetMuffetMuffetPathInvalid(t *testing.T) {
	isDownloaded, muffetPath, err := getMuffet(&arguments{MuffetPath: "noSuchMuffetExecutable"})
	assert.EqualError(t, err, "stat noSuchMuffetExecutable: no such file or directory")
	assert.Equal(t, "", muffetPath)
	assert.False(t, isDownloaded)
}
func TestGetMuffetMuffetPathValid(t *testing.T) {
	origTempMuffet := getTempDirWTrailingSlash() + getExtractedExecutableName(muffetExecutableBaseName)
	tempMuffetAlreadyExists, _ := doesFileExist(origTempMuffet)
	if !tempMuffetAlreadyExists {
		// download muffet executable
		isDownloaded, muffetPath, err := getMuffet(&arguments{Verbose: true})
		defer func() {
			_ = os.Remove(origTempMuffet)
		}()
		assert.Nil(t, err)
		assert.Equal(t, origTempMuffet, muffetPath)
		assert.True(t, isDownloaded)
	}

	isDownloaded, muffetPath, err := getMuffet(&arguments{MuffetPath: origTempMuffet})
	assert.Nil(t, err)
	assert.Equal(t, origTempMuffet, muffetPath)
	assert.False(t, isDownloaded)
}
