package clif

import (
	"bytes"
	"strings"
	"testing"
)

func TestChooseKeyOrder(t *testing.T) {
	for _, tt := range []struct {
		choices map[string]string
		order   string
	}{
		{map[string]string{"10": "ten", "2": "two", "1": "one"}, "1, 2, 10"},
		{map[string]string{"10": "ten", "2": "two", "a": "letter"}, "10, 2, a"},
		{map[string]string{"10": "ten", "2": "two", "02": "padded", "-1": "negative"}, "-1, 02, 2, 10"},
	} {
		var out bytes.Buffer
		in := NewDefaultInput(strings.NewReader("invalid\n2\n"), NewMonochromeOutput(&out))
		if got := in.Choose("Pick", tt.choices); got != "2" {
			t.Errorf("selected key = %q, want 2", got)
		}
		prompt := strings.SplitN(out.String(), "Choose:", 2)[0]
		for _, key := range strings.Split(tt.order, ", ") {
			i := strings.Index(prompt, "  "+key+")")
			if i < 0 {
				t.Fatalf("expected %q in order %q, got %q", key, tt.order, out.String())
			}
			prompt = prompt[i+1:]
		}
		if !strings.Contains(out.String(), "Choose one of: "+tt.order+"\n") {
			t.Errorf("want order %q, got:\n%s", tt.order, out.String())
		}
	}
}
