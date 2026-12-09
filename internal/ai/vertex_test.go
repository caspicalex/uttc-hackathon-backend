package ai_test

/* NOTE: This is not so much a unit test as an integration test
that requires Google Cloud credentials to be set up in the environment. */

import (
	"context"
	"fmt"
	"os"
	"testing"

	"uttc/hackathon/internal/ai"
)

func TestGenerateDescription(t *testing.T) {
	if os.Getenv("RUN_VERTEX_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_VERTEX_INTEGRATION_TESTS=1 to call Vertex AI")
	}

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
