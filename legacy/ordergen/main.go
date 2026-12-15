package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type paramCheck struct {
	Offset    int
	Kind      string
	MissingOK bool
	ZeroOK    bool
	NegOK     bool
	Required  bool // for GOB_by_Name where empty string fails (SWPG)
}

type orderSpec struct {
	Code        string
	Routine     string
	Fixed       []paramCheck
	RepeatStart int
	Repeat      []paramCheck
}

var (
	reFunc   = regexp.MustCompile(`(?m)^Public Function (myr_\w+)\(`)
	reCode   = regexp.MustCompile(`Const\s+cs_MY_ORDER_ID\s*=\s*"([^"]+)"`)
	reCheck  = regexp.MustCompile(`Check_Parameters_Correctness\(\s*v_param_array\(\)\s*,\s*([^,]+),\s*([^,]+),\s*(True|False)(?:\s*,\s*(True|False))?(?:\s*,\s*(True|False))?\s*\)`)
	reGOB    = regexp.MustCompile(`GOB_by_Name\s+([^,]+),.*,\s*True\s*,\s*gb_Order_Syntax_OK(?:\s*,\s*(True|False))?\s*$`)
	reFor    = regexp.MustCompile(`^For\s+i\s*=\s*i_index\s*(?:\+\s*(\d+)\s*)?To\s+UBound\([^)]+\)(?:\s+Step\s+(\d+))?`)
	reDoInit = regexp.MustCompile(`^i\s*=\s*i_index(?:\s*\+\s*(\d+))?$`)
)

// handWritten lists orders whose compile-time checks use custom list(...) or
// DB-lookup logic (CASP, CAIS) and live in game/orders/params.go.
var handWritten = map[string]bool{
	"CASP": true,
	"CAIS": true,
}

func main() {
	srcPath := flag.String("src", "channing/mysproj/Program & Game Mechanics/Code/Modules_2008_02_04_00/morg_player_order_code.txt", "path to morg_player_order_code.txt")
	outPath := flag.String("out", "game/orders/params_gen.go", "output Go file")
	flag.Parse()

	raw, err := os.ReadFile(*srcPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", *srcPath, err)
		os.Exit(1)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")

	specs, err := parseModule(text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	out, err := generate(specs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate error: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	fmt.Printf("Generated %s (%d order specs; %d hand-written)\n", *outPath, len(specs), len(handWritten))
}

func parseModule(text string) ([]orderSpec, error) {
	locs := reFunc.FindAllStringSubmatchIndex(text, -1)
	var specs []orderSpec
	for idx, loc := range locs {
		end := len(text)
		if idx+1 < len(locs) {
			end = locs[idx+1][0]
		}
		fnText := text[loc[0]:end]
		routine := text[loc[2]:loc[3]]
		mCode := reCode.FindStringSubmatch(fnText)
		if mCode == nil {
			return nil, fmt.Errorf("%s: missing cs_MY_ORDER_ID", routine)
		}
		code := mCode[1]
		if handWritten[code] {
			continue
		}
		compStart := strings.Index(fnText, "If gi_Execute_Order_Mode = gci_ORDER_EXECUTION_COMPILE Then")
		compEnd := strings.Index(fnText, "ElseIf gi_Execute_Order_Mode")
		if compStart < 0 || compEnd < 0 || compEnd <= compStart {
			return nil, fmt.Errorf("%s (%s): missing compile block", code, routine)
		}
		comp := fnText[compStart:compEnd]
		spec, err := parseCompileBlock(code, routine, comp)
		if err != nil {
			return nil, fmt.Errorf("%s (%s): %w", code, routine, err)
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func parseCompileBlock(code, routine, comp string) (orderSpec, error) {
	spec := orderSpec{Code: code, Routine: routine, RepeatStart: -1}
	lines := strings.Split(comp, "\n")

	indexShift := 0
	inLoop := false
	loopBase := 0
	doStep := 0
	var lastVarOffset int = -1

	for i := 0; i < len(lines); i++ {
		line := stripComment(lines[i])
		if line == "" {
			continue
		}
		// Skip boilerplate lines.
		if strings.HasPrefix(line, "If gi_Execute_Order_Mode") ||
			strings.HasPrefix(line, "ReDim ") ||
			strings.HasPrefix(line, "For i = LBound(") ||
			strings.HasPrefix(line, "v_param_array(i) = v_param(i)") ||
			line == "Next i" ||
			strings.HasPrefix(line, "Get_Compiletime_Params ") ||
			strings.HasPrefix(line, "i_index = gi_Order_First_Runtime_Param") {
			continue
		}
		if line == "i_index = i_index - 1" {
			indexShift = -1
			continue
		}
		if m := reFor.FindStringSubmatch(line); m != nil {
			off := 0
			if m[1] != "" {
				off, _ = strconv.Atoi(m[1])
			}
			spec.RepeatStart = off + indexShift
			inLoop = true
			loopBase = 0
			continue
		}
		if m := reDoInit.FindStringSubmatch(line); m != nil {
			off := 0
			if m[1] != "" {
				off, _ = strconv.Atoi(m[1])
			}
			spec.RepeatStart = off + indexShift
			inLoop = true
			loopBase = 0
			doStep = 0
			continue
		}
		if strings.HasPrefix(line, "Do Until ") || strings.HasPrefix(line, "Do While ") {
			continue
		}
		if line == "Next" || line == "Loop" {
			inLoop = false
			continue
		}
		if line == "i = i + 1" {
			doStep++
			continue
		}
		if line == "i = i + 2" {
			doStep += 2
			continue
		}

		// Track helper string variables like: s_item = Get_Optional_Parameters(v_param_array, i + 1, "", vbString)
		// or s_group = v_param(i_index + 1)
		if strings.HasPrefix(line, "s_") && strings.Contains(line, "=") {
			if off, ok := extractOffset(line, inLoop, indexShift, doStep); ok {
				lastVarOffset = off
				// STEL has a legacy typo reading `i` instead of `i + 1` for s_item inside `If UBound(...) >= i + 1`;
				// if the previous line checked `>= i + 1` and we're in a Step 2 loop, use offset 1.
				if code == "STEL" && inLoop && off == 0 {
					lastVarOffset = 1
				}
			}
			continue
		}

		// SWPG explicitly sets gb_Order_Syntax_OK = False in an Else branch when s_group is empty.
		if line == "gb_Order_Syntax_OK = False" {
			if len(spec.Fixed) > 0 {
				spec.Fixed[len(spec.Fixed)-1].Required = true
			}
			continue
		}

		if m := reCheck.FindStringSubmatch(line); m != nil {
			off, ok := parseIndexExpr(m[1], inLoop, indexShift, doStep)
			if !ok {
				return spec, fmt.Errorf("cannot parse index expr %q in %q", m[1], line)
			}
			kind, err := mapParamKind(strings.TrimSpace(m[2]))
			if err != nil {
				return spec, err
			}
			chk := paramCheck{
				Offset:    off + loopBase,
				Kind:      kind,
				MissingOK: m[3] == "True",
				ZeroOK:    m[4] == "True",
				NegOK:     m[5] == "True",
			}
			if inLoop {
				spec.Repeat = append(spec.Repeat, chk)
			} else {
				spec.Fixed = append(spec.Fixed, chk)
			}
			continue
		}

		if m := reGOB.FindStringSubmatch(line); m != nil {
			arg := strings.TrimSpace(m[1])
			var off int
			var ok bool
			if strings.HasPrefix(arg, "s_") {
				off, ok = lastVarOffset, lastVarOffset >= 0
			} else {
				off, ok = extractOffset(arg, inLoop, indexShift, doStep)
			}
			if !ok {
				return spec, fmt.Errorf("cannot parse GOB_by_Name arg %q in %q", arg, line)
			}
			chk := paramCheck{
				Offset:    off + loopBase,
				Kind:      "paramGOB",
				MissingOK: true,
				ZeroOK:    m[2] == "True",
			}
			if inLoop {
				spec.Repeat = append(spec.Repeat, chk)
			} else {
				spec.Fixed = append(spec.Fixed, chk)
			}
			continue
		}

		// Guard lines like If UBound(...) / Else / End If are safe to ignore.
		if strings.HasPrefix(line, "If ") || line == "Else" || line == "End If" {
			continue
		}

		return spec, fmt.Errorf("unrecognized compile-block line: %q", line)
	}
	return spec, nil
}

func stripComment(line string) string {
	inQuote := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			inQuote = !inQuote
		} else if !inQuote && line[i] == '\'' {
			line = line[:i]
			break
		}
	}
	return strings.TrimSpace(line)
}

func parseIndexExpr(expr string, inLoop bool, indexShift, doStep int) (int, bool) {
	e := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	if inLoop {
		if e == "i" {
			return doStep, true
		}
		if strings.HasPrefix(e, "i+") {
			n, err := strconv.Atoi(strings.TrimPrefix(e, "i+"))
			return doStep + n, err == nil
		}
	}
	if e == "i_index" {
		return indexShift, true
	}
	if strings.HasPrefix(e, "i_index+") {
		n, err := strconv.Atoi(strings.TrimPrefix(e, "i_index+"))
		return n + indexShift, err == nil
	}
	return 0, false
}

var reIdxInParens = regexp.MustCompile(`(?:v_param_array|v_param)\(\s*([^)]+)\s*\)|Get_Optional_Parameters\(\s*v_param_array\s*,\s*([^,]+)`)

func extractOffset(s string, inLoop bool, indexShift, doStep int) (int, bool) {
	m := reIdxInParens.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	expr := m[1]
	if expr == "" {
		expr = m[2]
	}
	return parseIndexExpr(expr, inLoop, indexShift, doStep)
}

func mapParamKind(vbaType string) (string, error) {
	switch vbaType {
	case "0":
		return "paramAny", nil
	case "vbDouble":
		return "paramDouble", nil
	case "vbLong":
		return "paramLong", nil
	case "vbBoolean":
		return "paramBool", nil
	case "vbString":
		return "paramString", nil
	case "vbDate":
		return "paramDate", nil
	default:
		return "", fmt.Errorf("unknown VBA type %q", vbaType)
	}
}

func generate(specs []orderSpec) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated by legacy/ordergen from morg_player_order_code.txt; DO NOT EDIT.\n\n")
	b.WriteString("package orders\n\n")
	b.WriteString("var generatedParamSpecs = map[string]orderParamSpec{\n")
	for _, s := range specs {
		fmt.Fprintf(&b, "\t%q: { // %s\n", s.Code, s.Routine)
		if len(s.Fixed) > 0 {
			b.WriteString("\t\tfixed: []paramCheck{\n")
			for _, c := range s.Fixed {
				writeCheck(&b, c)
			}
			b.WriteString("\t\t},\n")
		}
		if s.RepeatStart >= 0 && len(s.Repeat) > 0 {
			fmt.Fprintf(&b, "\t\trepeatStart: %d,\n", s.RepeatStart)
			b.WriteString("\t\trepeat: []paramCheck{\n")
			for _, c := range s.Repeat {
				writeCheck(&b, c)
			}
			b.WriteString("\t\t},\n")
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")
	return format.Source(b.Bytes())
}

func writeCheck(b *bytes.Buffer, c paramCheck) {
	fmt.Fprintf(b, "\t\t\t{offset: %d, kind: %s", c.Offset, c.Kind)
	if c.MissingOK {
		b.WriteString(", missingOK: true")
	}
	if c.ZeroOK {
		b.WriteString(", zeroOK: true")
	}
	if c.NegOK {
		b.WriteString(", negOK: true")
	}
	if c.Required {
		b.WriteString(", required: true")
	}
	b.WriteString("},\n")
}
