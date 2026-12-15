// Package text implements the bilingual (English/German) text, grammar,
// number formatting, name-list, and template-filling routines needed by
// reports and orders.
//
// Ported from mstd_grammar and the Reports/Orders subset of mstd_string_and_text.
package text

import (
	"fmt"
	"strings"
)

// Lang identifies a report/order language (gcs_ENGLISH / gcs_GERMAN).
type Lang string

const (
	English Lang = "ENGLISH"
	German  Lang = "GERMAN"
)

// IsGerman reports whether l is German.
func (l Lang) IsGerman() bool {
	return strings.EqualFold(string(l), string(German))
}

// Gender matches mstd_character_constants's gci_GENDER_* values.
type Gender int

const (
	GenderNone   Gender = 0 // gci_GENDER_NO_SEX
	GenderFemale Gender = 1 // gci_GENDER_FEMALE
	GenderMale   Gender = 2 // gci_GENDER_MALE
	GenderNeuter Gender = 3 // gci_GENDER_NEUTER
)

// Case matches mstd_grammar's gci_CASE_* grammatical cases.
type Case int

const (
	Nominative Case = 1 // gci_CASE_NOMINATIVE
	Genitive   Case = 2 // gci_CASE_GENITIVE
	Dative     Case = 3 // gci_CASE_DATIVE
	Accusative Case = 4 // gci_CASE_ACCUSATIVE
)

// Pluralize implements mstd_grammar.Pluralize. Pass empty appendEN/appendDE to
// use the legacy defaults ("s" and "e").
func Pluralize(n int, word string, lang Lang, appendEN, appendDE string) string {
	if n == 1 {
		return word
	}
	if lang.IsGerman() {
		if appendDE == "" {
			appendDE = "e"
		}
		return word + appendDE
	}
	if appendEN == "" {
		appendEN = "s"
	}
	return word + appendEN
}

// PersonalPronoun implements mstd_grammar.Personal_Pronoun.
func PersonalPronoun(lang Lang, gender Gender, c Case, singular bool) string {
	if lang.IsGerman() {
		if singular {
			switch gender {
			case GenderFemale:
				switch c {
				case Nominative, Accusative:
					return "sie"
				case Dative, Genitive:
					return "ihr"
				}
			case GenderMale:
				switch c {
				case Nominative:
					return "er"
				case Accusative:
					return "ihn"
				case Dative, Genitive:
					return "ihm"
				}
			case GenderNeuter:
				switch c {
				case Nominative, Accusative:
					return "es"
				case Dative, Genitive:
					return "ihm"
				}
			}
		} else {
			switch gender {
			case GenderFemale, GenderMale, GenderNeuter:
				switch c {
				case Nominative, Accusative:
					return "sie"
				case Dative:
					return "ihnen"
				case Genitive:
					return "ihre"
				}
			}
		}
		return ""
	}

	if singular {
		switch gender {
		case GenderFemale:
			switch c {
			case Nominative:
				return "she"
			case Accusative, Dative:
				return "her"
			case Genitive:
				return "of her"
			}
		case GenderMale:
			switch c {
			case Nominative:
				return "he"
			case Accusative, Dative:
				return "him"
			case Genitive:
				return "of him"
			}
		case GenderNeuter:
			return "it"
		}
	} else {
		switch gender {
		case GenderFemale, GenderMale, GenderNeuter:
			switch c {
			case Nominative:
				return "they"
			case Accusative, Dative:
				return "them"
			case Genitive:
				return "of theirs"
			}
		}
	}
	return ""
}

// PersonalPronounTextList implements mstd_grammar.Personal_Pronoun_Text_List.
func PersonalPronounTextList(gender Gender, c Case, singular bool) TextList {
	return TextList{
		EN: PersonalPronoun(English, gender, c, singular),
		DE: PersonalPronoun(German, gender, c, singular),
	}
}

// DefiniteArticle implements mstd_grammar.Definite_Article.
func DefiniteArticle(lang Lang, gender Gender, c Case, singular bool) string {
	if lang.IsGerman() {
		if singular {
			switch gender {
			case GenderFemale:
				switch c {
				case Nominative, Accusative:
					return "die"
				case Dative, Genitive:
					return "der"
				}
			case GenderMale:
				switch c {
				case Nominative:
					return "der"
				case Accusative:
					return "den"
				case Dative:
					return "dem"
				case Genitive:
					return "des"
				}
			case GenderNeuter:
				switch c {
				case Nominative, Accusative:
					return "das"
				case Dative:
					return "dem"
				case Genitive:
					return "des"
				}
			}
			return ""
		}
		switch c {
		case Nominative, Accusative:
			return "die"
		case Dative:
			return "den"
		case Genitive:
			return "der"
		}
		return ""
	}

	if c == Genitive {
		return "of the"
	}
	return "the"
}

// DemonstrativePronoun implements mstd_grammar.Demonstrative_Pronoun.
func DemonstrativePronoun(lang Lang, gender Gender, c Case, singular bool) string {
	if lang.IsGerman() {
		if singular {
			switch gender {
			case GenderFemale:
				switch c {
				case Nominative, Accusative:
					return "diese"
				case Dative, Genitive:
					return "dieser"
				}
			case GenderMale:
				switch c {
				case Nominative:
					return "dieser"
				case Genitive:
					return "dieses"
				case Dative:
					return "diesem"
				case Accusative:
					return "diesen"
				}
			case GenderNeuter:
				switch c {
				case Nominative, Accusative, Genitive:
					return "dieses"
				case Dative:
					return "diesem"
				}
			}
			return ""
		}
		switch c {
		case Nominative, Accusative:
			return "diese"
		case Dative:
			return "diesen"
		case Genitive:
			return "dieser"
		}
		return ""
	}

	if singular {
		if c == Genitive {
			return "of this"
		}
		return "this"
	}
	if c == Genitive {
		return "of these"
	}
	return "these"
}

// IndefiniteArticle implements mstd_grammar.Indefinite_Article.
func IndefiniteArticle(lang Lang, gender Gender, c Case, followingWord string) string {
	if lang.IsGerman() {
		switch gender {
		case GenderFemale:
			switch c {
			case Nominative, Accusative:
				return "eine"
			case Dative, Genitive:
				return "einer"
			}
		case GenderMale:
			switch c {
			case Nominative:
				return "ein"
			case Accusative:
				return "einen"
			case Dative:
				return "einem"
			case Genitive:
				return "eines"
			}
		case GenderNeuter:
			switch c {
			case Nominative, Accusative:
				return "ein"
			case Dative:
				return "einem"
			case Genitive:
				return "eines"
			}
		}
		return ""
	}

	art := "a"
	if followingWord != "" {
		switch strings.ToLower(followingWord[:1]) {
		case "a", "e", "i", "o", "u":
			art = "an"
		}
	}
	if c == Genitive {
		return "of " + art
	}
	return art
}

// PossessivePronoun implements mstd_grammar.Possessive_Pronoun.
func PossessivePronoun(lang Lang, gender Gender, c Case, singular bool, possessionGender Gender, possessionSingular bool) string {
	if lang.IsGerman() {
		if singular {
			switch gender {
			case GenderFemale:
				switch c {
				case Nominative:
					if possessionGender == GenderFemale || !possessionSingular {
						return "ihre"
					}
					return "ihr"
				case Accusative:
					if possessionGender == GenderFemale || !possessionSingular {
						return "ihre"
					}
					return "ihren"
				case Dative:
					if !possessionSingular {
						return "ihren"
					}
					if possessionGender == GenderFemale {
						return "ihrer"
					}
					return "ihrem"
				case Genitive:
					if possessionGender == GenderFemale || !possessionSingular {
						return "ihrer"
					}
					return "ihres"
				}
			case GenderMale, GenderNeuter:
				switch c {
				case Nominative:
					if possessionGender == GenderFemale || !possessionSingular {
						return "seine"
					}
					return "sein"
				case Accusative:
					if possessionGender == GenderFemale || !possessionSingular {
						return "seine"
					}
					if possessionGender == GenderMale {
						return "seinen"
					}
					return "sein"
				case Dative:
					if !possessionSingular {
						return "seinen"
					}
					if possessionGender == GenderFemale {
						return "seiner"
					}
					return "seinem"
				case Genitive:
					if possessionGender == GenderFemale || !possessionSingular {
						return "seiner"
					}
					return "seines"
				}
			}
			return ""
		}
		switch c {
		case Nominative, Accusative:
			return "ihre"
		case Dative:
			return "ihren"
		case Genitive:
			return "ihrer"
		}
		return ""
	}

	if singular {
		switch gender {
		case GenderFemale:
			return "her"
		case GenderMale:
			return "his"
		case GenderNeuter:
			return "its"
		}
		return ""
	}
	return "their"
}

// AdjectivePostfixGerman implements mstd_grammar.Adjective_Postfix_German.
func AdjectivePostfixGerman(gender Gender, c Case, singular, precedingDefiniteArticle, definiteDescription bool) string {
	if singular {
		switch c {
		case Nominative:
			switch gender {
			case GenderFemale:
				return "e"
			case GenderMale:
				if definiteDescription {
					return "e"
				}
				return "er"
			case GenderNeuter:
				if definiteDescription {
					return "e"
				}
				return "es"
			}
		case Accusative:
			switch gender {
			case GenderFemale:
				return "e"
			case GenderMale:
				return "en"
			case GenderNeuter:
				if definiteDescription {
					return "e"
				}
				return "es"
			}
		case Dative:
			switch gender {
			case GenderFemale:
				if definiteDescription {
					return "en"
				}
				return "er"
			case GenderMale:
				return "em"
			case GenderNeuter:
				return "en"
			}
		case Genitive:
			return "en"
		}
		return ""
	}

	if !precedingDefiniteArticle {
		switch c {
		case Nominative, Accusative:
			return "e"
		case Dative:
			return "en"
		case Genitive:
			return "er"
		}
		return ""
	}
	return "en"
}

// ArticleTextList implements mstd_string_and_text.Article_Text_List.
func ArticleTextList(gender Gender, c Case, indefinite bool, followingWord string, singular, useArticles bool) TextList {
	if !useArticles {
		return TextList{}
	}
	if indefinite {
		return TextList{
			EN: IndefiniteArticle(English, gender, c, followingWord),
			DE: IndefiniteArticle(German, gender, c, ""),
		}
	}
	return TextList{
		EN: DefiniteArticle(English, gender, c, singular),
		DE: DefiniteArticle(German, gender, c, singular),
	}
}

// AdjectivePostfixTextList implements mstd_string_and_text.Adjective_Postfix_Text_List.
func AdjectivePostfixTextList(gender Gender, c Case, singular, precedingDefiniteArticle, definiteDescription bool) TextList {
	en := ""
	if !singular {
		en = "s"
	}
	return TextList{
		EN: en,
		DE: AdjectivePostfixGerman(gender, c, singular, precedingDefiniteArticle, definiteDescription),
	}
}

// PossessiveFormOfNoun implements mstd_grammar.Possessive_Form_of_Noun.
// Any trailing parenthesized ID (e.g. "Richard (#5)") is preserved after the
// possessive suffix ("Richard's (#5)" / "Richards (#5)").
func PossessiveFormOfNoun(noun string, lang Lang) string {
	base := noun
	idSuffix := ""
	if idx := strings.Index(base, "("); idx >= 0 {
		if spaceIdx := strings.Index(base, " ("); spaceIdx >= 0 {
			idx = spaceIdx
		}
		idSuffix = base[idx:]
		base = base[:idx]
	}
	if base == "" {
		return idSuffix
	}
	last := base[len(base)-1:]
	if lang.IsGerman() {
		switch strings.ToLower(last) {
		case "s", "z", "x":
			base += "es"
		default:
			base += "s"
		}
	} else {
		if strings.EqualFold(last, "s") {
			base += "'"
		} else {
			base += "'s"
		}
	}
	return base + idSuffix
}

// ReportIDFormat implements mstd_game_object.Report_ID_Format.
func ReportIDFormat(id int64, lang Lang, typeName string, includeParens bool) string {
	prefix := "#"
	if lang.IsGerman() {
		prefix = "Nr. "
	}
	body := fmt.Sprintf("%s%d", prefix, id)
	if typeName != "" {
		body = typeName + " " + body
	}
	if includeParens {
		return "(" + body + ")"
	}
	return body
}
