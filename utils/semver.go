package utils

import (
	"strconv"
	"strings"
)

// Semver is a minimal MAJOR.MINOR.PATCH version. It intentionally accepts an
// optional leading "v" because older projects used v-prefixed tags.
type Semver struct {
	Major int
	Minor int
	Patch int
}

func ParseSemver(value string) (Semver, bool) {
	s := strings.TrimSpace(value)
	s = strings.TrimPrefix(s, "v")

	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Semver{}, false
	}

	nums := make([]int, 3)
	for i, part := range parts {
		if part == "" {
			return Semver{}, false
		}

		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return Semver{}, false
		}

		nums[i] = n
	}

	return Semver{
		Major: nums[0],
		Minor: nums[1],
		Patch: nums[2],
	}, true
}

func (v Semver) String() string {
	return strconv.Itoa(v.Major) + "." +
		strconv.Itoa(v.Minor) + "." +
		strconv.Itoa(v.Patch)
}

// CompareSemver compares two parsed versions. It returns -1 when a < b, 0 when
// equal and 1 when a > b.
func CompareSemver(a, b Semver) int {
	if a.Major != b.Major {
		return compareInt(a.Major, b.Major)
	}

	if a.Minor != b.Minor {
		return compareInt(a.Minor, b.Minor)
	}

	return compareInt(a.Patch, b.Patch)
}

func compareInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
