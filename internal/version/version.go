package version

import (
	"strconv"
	"strings"
)

func parse(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, " -+_"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	nums := make([]int, len(parts))
	for i, p := range parts {
		n, _ := strconv.Atoi(strings.TrimSpace(p))
		nums[i] = n
	}
	return nums
}

// Less reports whether version a is less than b using numeric
// component-wise comparison. Non-numeric suffixes are stripped.
func Less(a, b string) bool {
	an, bn := parse(a), parse(b)
	for i := 0; i < len(an) && i < len(bn); i++ {
		if an[i] != bn[i] {
			return an[i] < bn[i]
		}
	}
	return len(an) < len(bn)
}
