package ai

import (
	"bufio"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"uttc/hackathon/docs"
)

type FAQEntry struct {
	ID       string          `json:"id"`
	Category string          `json:"category"`
	Question string          `json:"question"`
	Answer   string          `json:"answer"`
	Keywords []string        `json:"keywords"`
	Action   *SiteChatAction `json:"action"`
}

var (
	cachedFAQOnce    sync.Once
	cachedFAQEntries []FAQEntry
)

func embeddedFAQEntries() []FAQEntry {
	cachedFAQOnce.Do(func() {
		entries, err := ParseFAQJSONL(docs.FAQJSONL)
		if err == nil {
			cachedFAQEntries = entries
		}
	})
	return cachedFAQEntries
}

func ParseFAQJSONL(raw string) ([]FAQEntry, error) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	entries := make([]FAQEntry, 0, 32)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry FAQEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("parse faq.jsonl line %d: %w", lineNo, err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan faq.jsonl: %w", err)
	}
	return entries, nil
}

func RetrieveRelevantFAQ(entries []FAQEntry, query string, topK int) []FAQEntry {
	if topK <= 0 || len(entries) == 0 {
		return nil
	}
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == "" {
		return nil
	}
	queryBigrams := charBigrams(normalized)

	type scored struct {
		entry FAQEntry
		score int
		index int
	}
	matches := make([]scored, 0, len(entries))
	for index, entry := range entries {
		score := 0
		for _, kw := range entry.Keywords {
			k := strings.ToLower(strings.TrimSpace(kw))
			if k != "" && strings.Contains(normalized, k) {
				score += 6
			}
		}
		qLower := strings.ToLower(entry.Question)
		aLower := strings.ToLower(entry.Answer)
		if strings.Contains(qLower, normalized) {
			score += 8
		}
		if strings.Contains(aLower, normalized) {
			score += 4
		}
		if len(queryBigrams) > 0 {
			for bg := range queryBigrams {
				if strings.Contains(qLower, bg) {
					score += 2
				} else if strings.Contains(aLower, bg) {
					score += 1
				}
			}
		}
		if score > 0 {
			matches = append(matches, scored{entry: entry, score: score, index: index})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].index < matches[j].index
	})

	if len(matches) > topK {
		matches = matches[:topK]
	}
	result := make([]FAQEntry, len(matches))
	for i, m := range matches {
		result[i] = m.entry
	}
	return result
}

func charBigrams(text string) map[string]struct{} {
	runes := make([]rune, 0, len(text))
	for _, r := range text {
		switch r {
		case ' ', '\t', '\n', '\r', '　', '？', '?', '。', '、', '！', '!', '・', '「', '」', '（', '）':
			continue
		default:
			runes = append(runes, r)
		}
	}
	if len(runes) < 2 {
		return nil
	}
	bigrams := make(map[string]struct{}, len(runes)-1)
	for i := 0; i < len(runes)-1; i++ {
		bigrams[string(runes[i:i+2])] = struct{}{}
	}
	return bigrams
}

func FormatFAQContext(entries []FAQEntry) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	for _, entry := range entries {
		data, err := json.Marshal(entry)
		if err != nil {
			continue
		}
		b.Write(data)
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String())
}
