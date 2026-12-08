package ai_test

/* NOTE: This is not so much a unit test as an integration test
that requires Google Cloud credentials to be set up in the environment. */

import (
	"context"
	"fmt"
	"testing"

	"uttc/hackathon/internal/ai"
)

func TestGenerateDescription(t *testing.T) {
	description, err := ai.GenerateDescription(
		context.Background(), "スニーカー", "靴", "良好",
	)

	if err != nil {
		t.Fatal(err)
	}
	if description == "" {
		t.Fatal("description is empty")
	}

	fmt.Println("Generated description:", description)
}
