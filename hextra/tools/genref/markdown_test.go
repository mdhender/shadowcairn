package main

import (
	"slices"
	"testing"
)

func TestSentences(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"One. Two.", []string{"One.", "Two."}},
		{"Use roads, e.g. Main Road. Then stop.", []string{"Use roads, e.g. Main Road.", "Then stop."}},
		{"The default value is $NO. $YES means go.", []string{"The default value is $NO.", "$YES means go."}},
		{"Give it. <target> is next.", []string{"Give it.", "<target> is next."}},
		{"ends in 1. lower case stays", []string{"ends in 1. lower case stays"}},
		{"Is it urgent? Yes.", []string{"Is it urgent?", "Yes."}},
	}
	for _, tt := range tests {
		if got := sentences(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("sentences(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestInline(t *testing.T) {
	if got, want := inline("Give <target character> here."), "Give `<target character>` here."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := inline("# not a heading"), `\# not a heading`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := cell("a | b\n<c>"), "a \\| b `<c>`"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderText(t *testing.T) {
	in := "Set a date. Then go.\r\nExample use:\r\n\r\nset_date(\"21-Ice-501\") ;set it\r\nbuy(\"c#555\",10,2)\r\n<urgent?>\r\n- First note. Second note.\r\n"
	want := "Set a date.\nThen go.\n\nExample use:\n\n```text\nset_date(\"21-Ice-501\") ;set it\nbuy(\"c#555\",10,2)\n```\n\n**`<urgent?>`**\n\n- First note.\n  Second note.\n"
	if got := renderText(in); got != want {
		t.Errorf("renderText:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFirstSentence(t *testing.T) {
	if got, want := firstSentence("\n<x>\nTravel along the map. More."), "Travel along the map."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSyntax(t *testing.T) {
	tests := []struct {
		o    order
		want string
	}{
		{order{Name: "attack", HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true,
			ExecutorType: "char./group", Params: ",<target>[,<urgent?>]"},
			"attack([<date>,<retries>,<repeats>,]<char./group>,<target>[,<urgent?>])"},
		{order{Name: "call_to_arms", HasDate: true, HasRetries: true, Params: ",<target>[,<troops>]"},
			"call_to_arms([<date>,<retries>,]<target>[,<troops>])"},
		{order{Name: "revoke_all_orders", HasDate: true, HasRetries: true, Params: "[,<until>,<from>]"},
			"revoke_all_orders([<date>,<retries>,][<until>,<from>])"},
		{order{Name: "begin_Mys", Params: "<game>,<position>"}, "begin_Mys(<game>,<position>)"},
		{order{Name: "end_Mys"}, "end_Mys()"},
		{order{Name: "if"}, "if"},
		{order{Name: ";", Params: "[<comment>]"}, "; [<comment>]"},
		{order{Name: "list", SyntaxOverride: "list(<v1>,...)"}, "list(<v1>,...)"},
	}
	for _, tt := range tests {
		if got := tt.o.syntax(); got != tt.want {
			t.Errorf("syntax(%s) = %q, want %q", tt.o.Name, got, tt.want)
		}
	}
}
