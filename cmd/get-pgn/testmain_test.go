package main

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	sleep = func(time.Duration) {} // retries must not slow the tests
	os.Exit(m.Run())
}
