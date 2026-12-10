package model

type PriceHistogram struct {
	Category           string        `json:"category"`
	Subcategory        string        `json:"subcategory,omitempty"`
	FallbackToCategory bool          `json:"fallbackToCategory,omitempty"`
	SampleSize         int           `json:"sampleSize"`
	MinPrice           int           `json:"minPrice"`
	MaxPrice           int           `json:"maxPrice"`
	Buckets            []PriceBucket `json:"buckets"`
}

type PriceBucket struct {
	MinPrice int `json:"minPrice"`
	MaxPrice int `json:"maxPrice"`
	Count    int `json:"count"`
}
