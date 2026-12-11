package ai

type Image struct {
	Data     []byte
	MIMEType string
}

type DescriptionOptions struct {
	Style          string
	CharacterLimit int
	Subcategory    string
	Details        map[string]string
	SellerNotes    []string
}

type DMAutoReplyInput struct {
	ProductTitle           string
	ProductPrice           int
	ProductDetails         string
	ReceiverUsername       string
	ShareScheduleEnabled   bool
	ScheduleNote           string
	FAQNote                string
	NoPets                 bool
	NonSmoker              bool
	InstantBuyPolicy       string
	PriceNegotiationPolicy string
	History                []ChatMessage
	IncomingMessage        string
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ModerationResult struct {
	IsAppropriate     bool    `json:"is_appropriate"`
	ViolationCategory string  `json:"violation_category"`
	Reason            string  `json:"reason"`
	Confidence        float64 `json:"confidence"`
}

type SiteChatAction struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type SiteChatReply struct {
	Reply  string          `json:"reply"`
	Action *SiteChatAction `json:"action,omitempty"`
}

type SearchRefinement struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type SearchFollowUp struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type SearchIntent struct {
	Categories    []string        `json:"categories"`
	Subcategories []string        `json:"subcategories"`
	Keywords      []string        `json:"keywords"`
	MinPrice      *int            `json:"minPrice,omitempty"`
	MaxPrice      *int            `json:"maxPrice,omitempty"`
	Summary       string          `json:"summary"`
	FollowUp      *SearchFollowUp `json:"followUp,omitempty"`
}
