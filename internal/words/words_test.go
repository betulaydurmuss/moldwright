package words

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	for in, want := range map[string][]string{
		"order desk":     {"order", "desk"},
		"orderDesk":      {"order", "Desk"},
		"HTTPServer":     {"HTTP", "Server"},
		"my_HTTP-server": {"my", "HTTP", "server"},
		"v2Api":          {"v2", "Api"},
		"  --  ":         nil,
		"müşteriKaydı":   {"müşteri", "Kaydı"},
		"OrderDESK":      {"Order", "DESK"},
	} {
		if got := Split(in); !slices.Equal(got, want) {
			t.Errorf("Split(%q) = %q, want %q", in, got, want)
		}
	}
}
