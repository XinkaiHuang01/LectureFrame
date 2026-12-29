//go:build !windows

package main

import "os/exec"

var mediaCommand = exec.CommandContext
