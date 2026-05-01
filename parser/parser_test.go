package parser

import (
	"testing"
)

func TestParseLine(t *testing.T) {
	testLine := "203.0.113.99 - - [28/Apr/2026:20:14:25 +0000] \"GET /healthz HTTP/1.1\" 200 4371 \"https://t.co/abc\" \"curl/8.4.0\" 0.005"
	_, expectedError := ParseLine(testLine)

	if expectedError != nil {
		t.Errorf("Expected nil, got %v instead.\n", expectedError)
	}
}

func TestParseLineError(t *testing.T) {
	testLine := "#$$#!@!@! - - [28/Apr/2026:20:14:25 +0000] GET /healthz HTTP/1.1\" 200 4371 \"https://t.co/abc\" \"curl/8.4.0\" 0.005"
	_, expectedError := ParseLine(testLine)

	if expectedError != nil && expectedError.Error() != "malformed line" {
		t.Errorf("Expected nil, got %v instead.\n", expectedError)
	}
}

func TestParseLineEntry(t *testing.T) {
	testLine := "203.0.113.99 - - [28/Apr/2026:20:14:25 +0000] \"GET /healthz HTTP/1.1\" 200 4371 \"https://t.co/abc\" \"curl/8.4.0\" 0.005"
	expectedEntry, expectedError := ParseLine(testLine)

	if expectedError != nil {
		t.Errorf("Expected nil, got %v instead.\n", expectedError)
	}

	if expectedEntry.IP != "203.0.113.99" {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.IP)
	}

	if expectedEntry.Latency != 0.005 {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.Latency)
	}

	if expectedEntry.Method != "GET" {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.Method)
	}

	if expectedEntry.Referer != "https://t.co/abc" {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.Referer)
	}

	if expectedEntry.Size != 4371 {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.Size)
	}

	if expectedEntry.Status != 200 {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.Status)
	}

	if expectedEntry.UA != "curl/8.4.0" {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.UA)
	}

	if expectedEntry.URL != "/healthz" {
		t.Errorf("Expected %v, got %v instead.\n", "", expectedEntry.URL)
	}
}
