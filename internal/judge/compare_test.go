package judge

import "testing"

func TestCompareOutputAcceptsCRLFAndTrailingWhitespace(t *testing.T) {
	if !CompareOutput("1 2\r\n3 4   \n\n", "1 2\n3 4") {
		t.Fatal("expected outputs to match after line ending and trailing whitespace normalization")
	}
}

func TestCompareOutputRejectsDifferentContent(t *testing.T) {
	if CompareOutput("1 2\n3 5\n", "1 2\n3 4\n") {
		t.Fatal("expected different outputs to be rejected")
	}
}
