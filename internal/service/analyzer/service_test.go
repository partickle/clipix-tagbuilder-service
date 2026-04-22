package analyzer

import (
	"context"
	"errors"
	"testing"
)

type visionClientMock struct {
	tagsByURI   []string
	tagsByBytes []string
	err         error
	calledURI   bool
	calledBytes bool
}

func (m *visionClientMock) DetectLabelsFromURI(_ context.Context, _ string, _ int) ([]string, error) {
	m.calledURI = true
	return m.tagsByURI, m.err
}

func (m *visionClientMock) DetectLabelsFromBytes(_ context.Context, _ []byte, _ int) ([]string, error) {
	m.calledBytes = true
	return m.tagsByBytes, m.err
}

func TestAnalyzeUsesURIWhenURLProvided(t *testing.T) {
	mock := &visionClientMock{tagsByURI: []string{"Cat", "Pet"}}
	svc := New(mock)

	tags, err := svc.Analyze(context.Background(), AnalyzeRequest{ImageURL: "https://example.com/cat.jpg"})
	if err != nil {
		t.Fatalf("Analyze returned error: %v", err)
	}
	if !mock.calledURI {
		t.Fatal("expected URI client method to be called")
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tags))
	}
}

func TestAnalyzeReturnsErrorWhenInputEmpty(t *testing.T) {
	mock := &visionClientMock{}
	svc := New(mock)

	_, err := svc.Analyze(context.Background(), AnalyzeRequest{})
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("expected ErrEmptyInput, got: %v", err)
	}
}
