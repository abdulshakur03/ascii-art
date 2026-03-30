package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func TestGetInputText(t *testing.T) {
	// Save original args
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	tests := []struct {
		args      []string
		expText   string
		expBanner string
	}{
		{
			[]string{"cmd", "Hello"},
			"Hello",
			"standard.txt",
		},
		{
			[]string{"cmd", "Hello", "shadow.txt"},
			"Hello",
			"shadow.txt",
		},
		{
			[]string{"cmd", "Hello\\nWorld"},
			"Hello\nWorld",
			"standard.txt",
		},
	}

	for _, tt := range tests {
		os.Args = tt.args

		text, banner := getInputText()

		if text != tt.expText || banner != tt.expBanner {
			t.Errorf("Expected (%q, %q), got (%q, %q)",
				tt.expText, tt.expBanner, text, banner)
		}
	}
}

func TestReadBannerFile(t *testing.T) {
	banner, err := readBannerFile("standard.txt")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(banner) == 0 {
		t.Errorf("Expected banner to have content, got empty slice")
	}
}

func TestReadBannerFile_Invalid(t *testing.T) {
	_, err := readBannerFile("fake.txt")

	if err == nil {
		t.Errorf("Expected error for invalid file, got nil")
	}
}

func TestSplitInputLines(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"Hello", []string{"Hello"}},
		{"Hello\nWorld", []string{"Hello", "World"}},
		{"\n", []string{""}},
		{"", []string{}},
		{"Hello\n\nWorld", []string{"Hello", "", "World"}},
	}

	for _, test := range tests {
		result := splitInputLines(test.input)

		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("For input %q, expected %v but got %v",
				test.input, test.expected, result)
		}
	}
}

func TestPrintAscii(t *testing.T) {
	banner, _ := readBannerFile("standard.txt")

	lines := []string{"A"}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	printAscii(lines, banner)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)

	result := buf.String()

	if result == "" {
		t.Errorf("Expected output, got empty string")
	}
}
