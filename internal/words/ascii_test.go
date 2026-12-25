package words

import "testing"

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Çiçek Dükkânı": "cicek-dukkani", "Straße 7": "strasse-7", "naïve_Æon": "naive-aeon", "日本 shop": "shop",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
