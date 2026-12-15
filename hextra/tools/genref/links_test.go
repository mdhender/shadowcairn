package main

import (
	"regexp"
	"strings"
	"testing"
)

// plainLink matches a Markdown link whose target is not a relref shortcode.
var plainLink = regexp.MustCompile(`\]\((?:[^{)][^)]*)?\)`)

func TestOrderPageLinks(t *testing.T) {
	o := &order{
		Code: "SDAT", Name: "set_date", Title: "set_date", Slug: "set-date",
		Kind: kindCompilerControl, HasDate: true,
		Constants: []paramConstants{{Param: "date", Constants: []string{"TODAY"}}},
	}
	page := orderPage(o, 30)

	for _, want := range []string{
		`[leading parameters]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}})`,
		`[order constants]({{< relref "/handbook/reference/order-constants.md" >}})`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if m := plainLink.FindString(page); m != "" {
		t.Errorf("page has a plain link %s", m)
	}
}

func TestOrdersIndexLinks(t *testing.T) {
	orders := []*order{{Code: "SDAT", Name: "set_date", Title: "set_date", Slug: "set-date", Kind: kindCompilerControl, KindName: "compiler control"}}
	page := ordersIndex(orders)

	want := "[`set_date`]({{< relref \"/handbook/reference/orders/set-date.md\" >}})"
	if !strings.Contains(page, want) {
		t.Errorf("index lacks %s", want)
	}
	if m := plainLink.FindString(page); m != "" {
		t.Errorf("index has a plain link %s", m)
	}
}
