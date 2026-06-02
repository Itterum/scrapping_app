package processor

import "testing"

func TestValidateAcceptsSuccessfulResultWithRequiredMetadata(t *testing.T) {
	result := ParseResult{
		JobID:    "job_1",
		RunID:    "run_1",
		SourceID: "source_1",
		URL:      "https://example.com",
		Status:   "success",
	}

	if err := validate(result); err != nil {
		t.Fatalf("validate returned error: %v", err)
	}
}

func TestValidateRejectsMissingJobID(t *testing.T) {
	result := ParseResult{
		RunID:    "run_1",
		SourceID: "source_1",
		URL:      "https://example.com",
		Status:   "success",
	}

	if err := validate(result); err == nil {
		t.Fatal("validate returned nil error for missing jobId")
	}
}

func TestValidateRejectsUnsupportedStatus(t *testing.T) {
	result := ParseResult{
		JobID:    "job_1",
		RunID:    "run_1",
		SourceID: "source_1",
		URL:      "https://example.com",
		Status:   "failed",
	}

	if err := validate(result); err == nil {
		t.Fatal("validate returned nil error for unsupported status")
	}
}
