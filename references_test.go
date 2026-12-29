package identifier_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The hub, whose data files the tests of the tables read; hubsuite/ reads its stated cases.
const (
	hubName     = "ltr8-unicode-identifier"
	hubVariable = "LTR8_HUB_UNICODE_IDENTIFIER"
)

// hubDirectory is the hub's checkout that scripts/fetch-references.sh makes, or the one that an
// environment variable names, so that a change to the hub can be tried before its commit is pinned.
// A hub that is not fetched fails the test, and never skips it.
func hubDirectory(t testing.TB, name, variable string) string {
	t.Helper()
	if dir := os.Getenv(variable); dir != "" {
		return dir
	}
	dir := filepath.Join(".references", "hubs", name)
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(fmt.Errorf("the hub is not here; ./scripts/fetch-references.sh fetches it: %w", err))
	}
	return dir
}

// hubFile is a file of the hub's checkout, by its path in it.
func hubFile(t testing.TB, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(hubDirectory(t, hubName, hubVariable), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// parseSpan reads "0590..05FF" or "0000".
func parseSpan(t testing.TB, span string) (lo, hi rune) {
	t.Helper()
	first, last, isRange := strings.Cut(span, "..")
	if !isRange {
		last = first
	}
	a, err1 := strconv.ParseUint(strings.TrimSpace(first), 16, 32)
	b, err2 := strconv.ParseUint(strings.TrimSpace(last), 16, 32)
	if err1 != nil || err2 != nil {
		t.Fatalf("a span %q", span)
	}
	return rune(a), rune(b)
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// inputCeilingOfTheHub is the figure that the hub's README states for INPUT_LENGTH, 8,192, and
// marksInARowOfTheHub the one it states for MARKS_IN_A_ROW, 30; hubsuite/ holds each limit's
// refusal to the README's figure.
const (
	inputCeilingOfTheHub = 8192
	marksInARowOfTheHub  = 30
)
