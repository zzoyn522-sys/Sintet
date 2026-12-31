//go:build linux

package main

import _ "embed"

// Linux ships the same Java agent as Windows, so mixed lobby login and the
// raised lobby limit behave the same on both systems.
//
//go:embed bridge/sintet-bridge.jar
var gameBridgeBinary []byte
