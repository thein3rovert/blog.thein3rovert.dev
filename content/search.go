package content

import (
	"sort"
	"strings"
)

// Search performs case-insensitive in-memory search across visible posts,
// ranking title and tag matches ahead of description and body matches.
func (s *Store) Search(query string) []Post {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	terms := strings.Fields(q)
	type scored struct {
		post  Post
		score int
	}
	var matches []scored
	for _, p := range s.Visible() {
		titleLow := strings.ToLower(p.Title)
		descLow := strings.ToLower(p.Description)
		bodyLow := strings.ToLower(string(p.Raw))
		tagsLow := strings.ToLower(strings.Join(p.Tags, " "))

		score := 0
		matchedAll := true
		for _, term := range terms {
			termScore := 0
			if strings.Contains(titleLow, term) {
				termScore += 10
			}
			if strings.Contains(tagsLow, term) {
				termScore += 6
			}
			if strings.Contains(descLow, term) {
				termScore += 4
			}
			if strings.Contains(bodyLow, term) {
				termScore += 1
			}
			if termScore == 0 {
				matchedAll = false
				break
			}
			score += termScore
		}
		if matchedAll && score > 0 {
			matches = append(matches, scored{post: p, score: score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].post.PublishDate.After(matches[j].post.PublishDate)
	})
	out := make([]Post, len(matches))
	for i, m := range matches {
		out[i] = m.post
	}
	return out
}
