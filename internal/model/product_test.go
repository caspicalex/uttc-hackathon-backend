package model

import (
	"encoding/json"
	"testing"
)

func TestProductJSONUsesSchemaAlignedFields(t *testing.T) {
	const input = `{"quality":"good","soldStatus":"available","imagePath":"./images/item.jpg"}`
	var item Product
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		t.Fatal(err)
	}
	if item.Quality != "good" || item.SoldStatus != "available" || item.ImagePath != "./images/item.jpg" {
		t.Fatalf("decoded product = %+v", item)
	}

	encoded, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"quality", "soldStatus", "imagePath"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("marshaled product missing %q", field)
		}
	}
	for _, oldField := range []string{"condition", "status", "imageUrl"} {
		if _, ok := fields[oldField]; ok {
			t.Errorf("marshaled product unexpectedly contains %q", oldField)
		}
	}
}
