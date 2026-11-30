package stf

import "testing"

func TestEnvParse(t *testing.T) {
	example := []byte("\xEF\xBB\xBFFOO=bar\r\nFIZZ=\"buzz\"\r\n PORT = 123\nSPACES = \"spaces \"\nQUOTE = quo\"te\nSINGLE = 'quote'")
	parsed := envParseFile(example)

	Assert(t, parsed["FOO"], "bar", "FOO")
	Assert(t, parsed["FIZZ"], "buzz", "FIZZ")
	Assert(t, parsed["PORT"], "123", "PORT")
	Assert(t, parsed["SPACES"], "spaces ", "SPACES")
	Assert(t, parsed["QUOTE"], "quo\"te", "QUOTE")
	Assert(t, parsed["SINGLE"], "quote", "SINGLE")
}
