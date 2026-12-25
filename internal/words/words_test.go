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

func TestCases(t *testing.T) {
	const in = "order HTTPDesk"
	for name, x := range map[string]struct {
		fn   func(string) string
		want string
	}{
		"kebab": {Kebab, "order-http-desk"}, "snake": {Snake, "order_http_desk"}, "constant": {Constant, "ORDER_HTTP_DESK"},
		"pascal": {Pascal, "OrderHttpDesk"}, "camel": {Camel, "orderHttpDesk"}, "title": {Title, "Order HTTP Desk"},
	} {
		if got := x.fn(in); got != x.want {
			t.Errorf("%s: %q, want %q", name, got, x.want)
		}
		if got := x.fn(""); got != "" {
			t.Errorf("%s of nothing: %q", name, got)
		}
	}
}
