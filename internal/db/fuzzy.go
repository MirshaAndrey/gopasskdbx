package db

import "github.com/sahilm/fuzzy"

// FuzzyFindEntries performs fuzzy matching on entry titles.
// Input is a []Match slice — pass db.AllMatches() for the full list.
// Results are returned sorted by fuzzy score (best match first).
//
// Unlike substring search, fuzzy matching tolerates gaps:
// query "ghb" will match "GitHub", "gh" will match "GitHub" and "GitLab".
func FuzzyFindEntries(matches []Match, query string) []Match {
	if query == "" {
		return matches
	}

	titles := make([]string, len(matches))
	for i, m := range matches {
		titles[i] = m.Entry.GetTitle()
	}

	results := fuzzy.Find(query, titles)

	out := make([]Match, 0, len(results))
	for _, r := range results {
		out = append(out, matches[r.Index])
	}
	return out
}
