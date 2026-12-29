package metrics

import "strings"

// Exclusions are accounts left out of the report: the team's own and test
// accounts, which would skew the numbers while there are few real users.
type Exclusions struct {
	Emails  []string // exact addresses
	Domains []string // "@example.com": every address ending with it
}

// NewExclusions splits entries into addresses and "@domain" suffixes.
// Entries are expected in lower case, as config.Load gives them.
func NewExclusions(entries []string) Exclusions {
	var e Exclusions
	for _, s := range entries {
		if strings.HasPrefix(s, "@") {
			e.Domains = append(e.Domains, s)
		} else {
			e.Emails = append(e.Emails, s)
		}
	}
	return e
}
