package permode

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want Mode
		bad  bool
	}{
		{"", Workspace, false},
		{"read-only", ReadOnly, false},
		{"readonly", ReadOnly, false},
		{"workspace", Workspace, false},
		{"full", Full, false},
		{"auto", Auto, false},
		{"yolo", Auto, false},
		{"AUTO", Auto, false},
		{"bogus", "", true},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if c.bad {
			if err == nil {
				t.Errorf("Parse(%q): want error, got %v", c.in, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("Parse(%q) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}
}

func TestHolderSetReportsTransitions(t *testing.T) {
	h := NewHolder(Workspace)
	var got []string
	h.SetOnChange(func(from, to Mode, by string) {
		got = append(got, string(from)+"->"+string(to)+":"+by)
	})
	h.Set(Auto, "cli")
	h.Set(Auto, "cli") // no-op transition stays silent
	h.Set(ReadOnly, "serve")
	if len(got) != 2 || got[0] != "workspace->auto:cli" || got[1] != "auto->read-only:serve" {
		t.Fatalf("transitions = %v", got)
	}
	if h.IsAuto() {
		t.Fatal("IsAuto after switching away from auto")
	}
}

func TestWritable(t *testing.T) {
	if ReadOnly.Writable() {
		t.Fatal("read-only must not be writable")
	}
	for _, m := range []Mode{Workspace, Full, Auto} {
		if !m.Writable() {
			t.Fatalf("%s must be writable", m)
		}
	}
}
