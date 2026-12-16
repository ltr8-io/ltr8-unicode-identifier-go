package identifier_test

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// listedLimits are the refusals that the hub's README lists under "The limits", each with its
// bound. This library has two, INPUT_LENGTH and MARKS_IN_A_ROW, which Parse answers as a
// *LimitError, so a limit that the hub adds later fails the suite here and does not pass unheld.
func listedLimits(readme string) map[string]string {
	limits := map[string]string{}
	_, section, ok := strings.Cut(readme, "\n## The limits\n")
	if !ok {
		limits["(no section The limits)"] = ""
		return limits
	}
	if i := strings.Index(section, "\n## "); i >= 0 {
		section = section[:i]
	}
	row := regexp.MustCompile("^\\| `([A-Za-z_]+)` \\|.*\\| ([0-9,]+) \\|$")
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "| `max_length`") {
			break
		}
		if m := row.FindStringSubmatch(line); m != nil {
			limits[m[1]] = strings.ReplaceAll(m[2], ",", "")
		}
	}
	return limits
}

// assertTheLimits holds the hub's list of limits to the two that this port maps: INPUT_LENGTH and
// MARKS_IN_A_ROW, each of the figure that the port's *LimitError carries.
func assertTheLimits(t *testing.T, readme string) {
	t.Helper()
	limits := listedLimits(readme)
	want := map[string]string{"INPUT_LENGTH": strconv.Itoa(inputCeilingOfTheHub),
		"MARKS_IN_A_ROW": strconv.Itoa(marksInARowOfTheHub)}
	if !maps.Equal(limits, want) {
		t.Errorf("the hub lists the limits %v, and the port maps exactly %v to a *LimitError", limits, want)
	}
	for reason := range want {
		if !slices.Contains(identifierFormat.reasons, reason) {
			t.Errorf("the suite's reader does not list %s as a reason", reason)
		}
	}
}
