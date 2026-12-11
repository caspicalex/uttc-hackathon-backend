package ai

import (
	"testing"

	"uttc/hackathon/docs"
)

func TestEmbeddedFAQJSONLIsValid(t *testing.T) {
	entries, err := ParseFAQJSONL(docs.FAQJSONL)
	if err != nil {
		t.Fatalf("ParseFAQJSONL returned error: %v", err)
	}
	if len(entries) < 300 {
		t.Fatalf("expected at least 300 FAQ entries, got %d", len(entries))
	}

	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.ID == "" || entry.Category == "" || entry.Question == "" || entry.Answer == "" {
			t.Fatalf("FAQ entry missing required fields: %+v", entry)
		}
		if _, dup := seen[entry.ID]; dup {
			t.Fatalf("duplicate FAQ entry id %q", entry.ID)
		}
		seen[entry.ID] = struct{}{}
		if len(entry.Keywords) == 0 {
			t.Fatalf("FAQ entry %q must define keywords", entry.ID)
		}
		if entry.Action != nil {
			if entry.Action.Label == "" {
				t.Fatalf("FAQ entry %q has action with empty label", entry.ID)
			}
			if _, ok := allowedSiteChatPaths[entry.Action.Path]; !ok {
				t.Fatalf("FAQ entry %q has disallowed action path %q", entry.ID, entry.Action.Path)
			}
		}
	}
}

func TestRetrieveRelevantFAQ(t *testing.T) {
	entries, err := ParseFAQJSONL(docs.FAQJSONL)
	if err != nil {
		t.Fatalf("ParseFAQJSONL returned error: %v", err)
	}

	cases := []struct {
		query      string
		wantPrefix string
	}{
		{"お気に入りは別端末でも同期されますか？", "favorites-sync"},
		{"メッセージの既読をオフにしたい", "comm-read"},
		{"価格の相場ヒストグラムについて教えて", "sell-histogram"},
		{"スニーカーを探したいです", "subcat-find"},
		{"ログアウトしたらお気に入りは消えますか？", "favorites-sync"},
	}

	for _, tc := range cases {
		results := RetrieveRelevantFAQ(entries, tc.query, 5)
		if len(results) == 0 {
			t.Fatalf("RetrieveRelevantFAQ(%q) returned no results", tc.query)
		}
		found := false
		for _, r := range results {
			if len(r.ID) >= len(tc.wantPrefix) && r.ID[:len(tc.wantPrefix)] == tc.wantPrefix {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("RetrieveRelevantFAQ(%q) top-5 did not include prefix %q; got %q", tc.query, tc.wantPrefix, results[0].ID)
		}
	}
}
