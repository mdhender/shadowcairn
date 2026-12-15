package main

import (
	"regexp"
	"strings"
	"testing"
)

// plainLink matches a Markdown link whose target is not a relref shortcode.
var plainLink = regexp.MustCompile(`\]\((?:[^{)][^)]*)?\)`)

func TestOrderPageLinksAndWeight(t *testing.T) {
	o := &order{
		Code: "SDAT", Name: "set_date", Title: "set_date", Slug: "set-date",
		Kind: kindCompilerControl, HasDate: true,
		Constants: []paramConstants{{Param: "date", Constants: []string{"TODAY"}}},
	}
	page := orderPage(o, 30)

	if !strings.Contains(page, "\nweight: 30\n") {
		t.Errorf("page does not set weight 30:\n%s", page)
	}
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

func TestOrdersIndexLinksAndWeight(t *testing.T) {
	orders := []*order{{Code: "SDAT", Name: "set_date", Title: "set_date", Slug: "set-date", Kind: kindCompilerControl, KindName: "compiler control"}}
	page := ordersIndex(orders)

	if !strings.Contains(page, "\nweight: 20\n") {
		t.Errorf("index does not set weight 20")
	}
	want := "[`set_date`]({{< relref \"/handbook/reference/orders/set-date.md\" >}})"
	if !strings.Contains(page, want) {
		t.Errorf("index lacks %s", want)
	}
	if m := plainLink.FindString(page); m != "" {
		t.Errorf("index has a plain link %s", m)
	}
}
