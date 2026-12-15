package main

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// Order kinds, the tfix_order_type ids.
const (
	kindCompilerControl  = 1
	kindExpression       = 3
	kindCharacterAction  = 4
	kindOrganizationalAc = 5
)

// kindOrder is the order of the sections on the orders index page.
var kindOrder = []int{kindCharacterAction, kindOrganizationalAc, kindExpression, kindCompilerControl}

// keywords are written bare, without parentheses.
var keywords = map[string]bool{"and": true, "or": true, "xor": true, "not": true, "if": true, "then": true}

type order struct {
	Code, Name, NameDE string
	Kind               int
	KindName           string
	Routine            string
	HasDate            bool
	HasRetries         bool
	HasRepeats         bool
	HasExecutor        bool
	ExecutorType       string
	Params             string
	Description        string

	Targets, Space, Location, Distance, Duration     string
	Understandability, Morality, Legality, Danger    string
	MaterialGain, FameGain, Skills                   string
	WhileTraveling, WhileEnslaved, WhileHospitalized bool
	WhileImprisoned, NeedsBody                       bool

	Synonyms, SynonymsDE []string

	Title, Slug, SyntaxOverride string
	Summary                     string // for the index; by default the description's first sentence
	Corrections                 []string
	Notes                       string // hand-written Markdown from notes.yaml

	// Constants lists, per parameter, the order-specific constants meant for it.
	Constants []paramConstants
}

type paramConstants struct {
	Param     string
	Constants []string
}

func (o *order) isAction() bool {
	return o.Kind == kindCharacterAction || o.Kind == kindOrganizationalAc
}

func (o *order) summary() string {
	if o.Summary != "" {
		return o.Summary
	}
	return firstSentence(o.Description)
}

// syntax builds the order's call syntax the way the order compiler reads it:
// the optional date, retries and repeats come first, then the executor, then
// the order's own parameters.
func (o *order) syntax() string {
	if o.SyntaxOverride != "" {
		return o.SyntaxOverride
	}
	if keywords[o.Name] || slugify(o.Name) == "" {
		return strings.TrimSpace(o.Name + " " + o.Params)
	}
	var lead []string
	if o.HasDate {
		lead = append(lead, "<date>")
	}
	if o.HasRetries {
		lead = append(lead, "<retries>")
	}
	if o.HasRepeats {
		lead = append(lead, "<repeats>")
	}
	var b strings.Builder
	b.WriteString(o.Name + "(")
	if len(lead) > 0 {
		b.WriteString("[" + strings.Join(lead, ",") + ",]")
	}
	params := o.Params
	if o.HasExecutor {
		t := o.ExecutorType
		if t == "" || t == "unknown" {
			t = "executor"
		}
		b.WriteString("<" + t + ">")
	} else {
		switch {
		case strings.HasPrefix(params, ","):
			params = params[1:]
		case strings.HasPrefix(params, "[,"):
			params = "[" + params[2:]
		}
	}
	b.WriteString(params + ")")
	return b.String()
}

func loadOrders(db *sql.DB) ([]*order, error) {
	rows, err := db.Query(`
		SELECT o.id_order_code, COALESCE(o.ds_order_name, ''), COALESCE(o.ds_order_name_german, ''),
			o.fi_order_type, COALESCE(t.ds_order_type_name, ''), COALESCE(o.ds_basic_routine, ''),
			o.db_date_parameter, o.db_retry_parameter, o.db_repeat_parameter, o.db_executor_parameter,
			COALESCE(p.ds_order_additional_parameter_type, ''), COALESCE(o.ds_additional_parameters, ''),
			COALESCE(o.dm_description, ''),
			COALESCE(o.ds_targets, ''), COALESCE(o.ds_execution_space, ''), COALESCE(o.ds_execution_location, ''),
			COALESCE(o.ds_execution_distance, ''), COALESCE(o.ds_execution_duration, ''),
			COALESCE(o.ds_understandability, ''), COALESCE(o.ds_morality, ''), COALESCE(o.ds_legality, ''),
			COALESCE(o.ds_danger, ''), COALESCE(o.ds_material_gain, ''), COALESCE(o.ds_fame_gain, ''),
			COALESCE(o.ds_skills, ''),
			o.db_do_while_traveling, o.db_do_while_enslaved, o.db_do_while_inhospitalized,
			o.db_do_while_imprisoned, o.db_need_material_body
		FROM tfix_order o
		LEFT JOIN tfix_order_type t ON t.id_order_type = o.fi_order_type
		LEFT JOIN tfix_order_additional_parameter_type p
			ON p.id_order_additional_parameter_type = o.fi_executor_parameter_type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byCode := map[string]*order{}
	var orders []*order
	for rows.Next() {
		o := &order{}
		err := rows.Scan(&o.Code, &o.Name, &o.NameDE, &o.Kind, &o.KindName, &o.Routine,
			&o.HasDate, &o.HasRetries, &o.HasRepeats, &o.HasExecutor,
			&o.ExecutorType, &o.Params, &o.Description,
			&o.Targets, &o.Space, &o.Location, &o.Distance, &o.Duration,
			&o.Understandability, &o.Morality, &o.Legality, &o.Danger,
			&o.MaterialGain, &o.FameGain, &o.Skills,
			&o.WhileTraveling, &o.WhileEnslaved, &o.WhileHospitalized, &o.WhileImprisoned, &o.NeedsBody)
		if err != nil {
			return nil, err
		}
		o.Description = normalize(o.Description)
		o.Title, o.Slug = o.Name, slugify(o.Name)
		if o.Slug == "" {
			o.Slug = strings.ToLower(o.Code)
		}
		orders = append(orders, o)
		byCode[o.Code] = o
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	syn, err := db.Query(`SELECT id_order_synonym, fi_order, db_alternative_language FROM tfix_order_synonym`)
	if err != nil {
		return nil, err
	}
	defer syn.Close()
	for syn.Next() {
		var name, code string
		var german bool
		if err := syn.Scan(&name, &code, &german); err != nil {
			return nil, err
		}
		o, ok := byCode[code]
		if !ok {
			return nil, fmt.Errorf("synonym %s names unknown order %s", name, code)
		}
		if german {
			o.SynonymsDE = append(o.SynonymsDE, name)
		} else {
			o.Synonyms = append(o.Synonyms, name)
		}
	}
	for _, o := range orders {
		slices.Sort(o.Synonyms)
		slices.Sort(o.SynonymsDE)
	}
	return orders, syn.Err()
}

func applyOrderCorrections(orders []*order, c Corrections) error {
	byCode := map[string]*order{}
	for _, o := range orders {
		byCode[o.Code] = o
	}
	for _, code := range sortedKeys(c.Orders) {
		oc := c.Orders[code]
		o, ok := byCode[code]
		if !ok {
			return fmt.Errorf("corrections: unknown order code %s", code)
		}
		reasons, err := oc.apply(o)
		if err != nil {
			return err
		}
		o.Corrections = reasons
	}
	return nil
}

// dropDamaged clears descriptions that are still damaged after corrections.
func dropDamaged(orders []*order, src *sources) {
	for _, o := range orders {
		if damaged(o.Description) {
			o.Description = ""
			src.lost("order %s: description damaged", o.Name)
		}
	}
}

func attachConstants(orders []*order, links []constantLink) {
	byCode := map[string]*order{}
	for _, o := range orders {
		byCode[o.Code] = o
	}
	for _, l := range links {
		o := byCode[l.OrderCode]
		if o == nil {
			continue // reported by the constants page
		}
		i := slices.IndexFunc(o.Constants, func(p paramConstants) bool { return p.Param == l.Param })
		if i < 0 {
			o.Constants = append(o.Constants, paramConstants{Param: l.Param})
			i = len(o.Constants) - 1
		}
		o.Constants[i].Constants = append(o.Constants[i].Constants, l.Constant)
	}
	for _, o := range orders {
		slices.SortFunc(o.Constants, func(a, b paramConstants) int { return strings.Compare(a.Param, b.Param) })
	}
}

func sortOrders(orders []*order) {
	slices.SortFunc(orders, func(a, b *order) int { return strings.Compare(a.Slug, b.Slug) })
}

// orderPage renders one order's reference page.
func orderPage(o *order, weight int) string {
	var b strings.Builder
	frontMatter(&b, o.Title, weight)
	for _, r := range o.Corrections {
		fmt.Fprintf(&b, "<!-- correction: %s -->\n", strings.ReplaceAll(r, "--", "-"))
	}
	if o.isAction() && o.Routine == "" {
		b.WriteString("\n{{< callout type=\"warning\" >}}\n")
		b.WriteString("The 2008 game engine has no routine for this order, so it was probably never carried out.\n")
		b.WriteString("{{< /callout >}}\n")
	}

	b.WriteString("\n## Syntax\n\n```text\n" + o.syntax() + "\n```\n")
	var notes []string
	if o.HasDate || o.HasRetries || o.HasRepeats {
		notes = append(notes, "The parameters in the first brackets are optional and are explained under [leading parameters]("+relref(ordersIndexFile+"#leading-parameters")+").")
	}
	if o.NameDE != "" && o.NameDE != o.Name {
		notes = append(notes, fmt.Sprintf("In German, the order is `%s`.", o.NameDE))
	}
	if len(o.Synonyms) > 0 {
		notes = append(notes, fmt.Sprintf("You can also write %s.", codeList(o.Synonyms)))
	}
	if len(o.SynonymsDE) > 0 {
		notes = append(notes, fmt.Sprintf("In German, you can also write %s.", codeList(o.SynonymsDE)))
	}
	if len(notes) > 0 {
		b.WriteString("\n" + strings.Join(notes, "\n") + "\n")
	}

	if d := renderText(o.Description); d != "" {
		b.WriteString("\n## Description\n\n" + d)
	} else {
		b.WriteString("\n## Description\n\n<!-- TODO: the description was lost from the database export. -->\n")
	}

	if len(o.Constants) > 0 {
		b.WriteString("\n## Constants\n\nThese [order constants](" + relref("/handbook/reference/order-constants.md") + ") are meant for this order's parameters.\n\n")
		for _, p := range o.Constants {
			names := make([]string, len(p.Constants))
			for i, c := range p.Constants {
				names[i] = "`$" + c + "`"
			}
			label := "any parameter"
			if p.Param != "" {
				label = "`<" + p.Param + ">`"
			}
			fmt.Fprintf(&b, "- %s: %s\n", label, strings.Join(names, ", "))
		}
	}

	if o.Notes != "" {
		b.WriteString("\n## Notes\n\n" + o.Notes + "\n")
	}

	rows := [][2]string{
		{"Order code", "`" + o.Code + "`"},
		{"Kind", o.KindName},
		{"Targets", o.Targets},
		{"Where it can be done", joinNonEmpty("; ", o.Space, o.Location)},
		{"Distance to the target", o.Distance},
		{"Duration", o.Duration},
		{"Understandability", o.Understandability},
		{"Morality", o.Morality},
		{"Legality", o.Legality},
		{"Danger", o.Danger},
		{"Material gain", o.MaterialGain},
		{"Fame gain", o.FameGain},
		{"Skills", o.Skills},
	}
	if o.isAction() {
		rows = append(rows,
			[2]string{"Possible while traveling", yesNo(o.WhileTraveling)},
			[2]string{"Possible while enslaved", yesNo(o.WhileEnslaved)},
			[2]string{"Possible while in hospital", yesNo(o.WhileHospitalized)},
			[2]string{"Possible while imprisoned", yesNo(o.WhileImprisoned)},
			[2]string{"Needs a material body", yesNo(o.NeedsBody)},
		)
	}
	b.WriteString("\n## At a glance\n\n| | |\n|---|---|\n")
	for _, r := range rows {
		if r[1] != "" {
			fmt.Fprintf(&b, "| %s | %s |\n", r[0], cell(r[1]))
		}
	}
	return b.String()
}

// ordersIndex renders the concise table of all orders, grouped by kind.
func ordersIndex(orders []*order) string {
	var b strings.Builder
	frontMatter(&b, "Orders", 20)
	b.WriteString(`
This section lists every order of the player order language.
Each order has its own page with its syntax, description and effects.

## Leading parameters

<!-- source: ../game/orders/eval.go, set_date in tfix_order -->

Most actions accept up to three optional parameters before the executor.
An order's syntax shows which ones it takes, in the first brackets.

- ` + "`<date>`" + ` is the day on which to carry out the order.
  Give a game date as text, such as ` + "`\"21-Ice-501\"`" + `, or a number of days after the default date.
  If you leave it out, the default date is used.
  The default date is the date of compilation, unless you change it with [set_date](` + orderRef("set-date") + `).
- ` + "`<retries>`" + ` is how many times to try again if the order cannot be carried out, at most 30.
  If you leave it out, your position's setting is used.
- ` + "`<repeats>`" + ` is how many more times to carry out the order, at most 90.

You can leave out all of the leading parameters.
If the first parameter is text that is not a date, the compiler takes it as the executor.
`)
	for _, k := range kindOrder {
		var group []*order
		for _, o := range orders {
			if o.Kind == k {
				group = append(group, o)
			}
		}
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %ss\n\n| Order | German | Summary |\n|---|---|---|\n", capitalize(group[0].KindName))
		for _, o := range group {
			fmt.Fprintf(&b, "| [`%s`](%s) | `%s` | %s |\n", o.Title, orderRef(o.Slug), o.NameDE, cell(o.summary()))
		}
	}
	return b.String()
}

func codeList(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = "`" + n + "`"
	}
	return strings.Join(q, " or ")
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}
