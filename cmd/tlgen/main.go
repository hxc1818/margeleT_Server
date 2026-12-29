package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type fieldKind int

const (
	fieldFlagBitfield fieldKind = iota // flags:#
	fieldFlagTrue                      // foo:flags.0?true
	fieldScalar                        // int, long, double, string, bytes, int128, int256
	fieldGenericObj                    // !X
	fieldVector                        // Vector<T> or vector<T>
	fieldBoxed                         // Boxed TL type (ResultClass)
)

type tlField struct {
	TLName       string
	GoName       string
	CondFlagName string
	CondBit      int
	HasCond      bool
	Kind         fieldKind
	ElemRawType  string
	IsBareVec    bool
	IsBareElem   bool
}

type tlDef struct {
	Name          string
	GoName        string
	ID            uint32
	IsFunction    bool
	GenericParams []string
	Fields        []tlField
	ResultType    string
	ResultGoIface string
	Source        string
}

func main() {
	schemaDir := filepath.Join("schema", "layer237")
	outDir := filepath.Join("pkg", "tl")

	mtprotoDefs, err := parseTLFile(filepath.Join(schemaDir, "mtproto.tl"), "mtproto")
	if err != nil {
		fatalf("parse mtproto.tl: %v", err)
	}
	apiDefs, err := parseTLFile(filepath.Join(schemaDir, "api.tl"), "api")
	if err != nil {
		fatalf("parse api.tl: %v", err)
	}

	allDefs := make([]tlDef, 0, len(mtprotoDefs)+len(apiDefs))
	allDefs = append(allDefs, mtprotoDefs...)
	allDefs = append(allDefs, apiDefs...)

	ctorByTLName := make(map[string]tlDef)
	resultTypes := make(map[string]string)
	idSeen := make(map[uint32]string)

	for i := range allDefs {
		d := &allDefs[i]
		if prev, ok := idSeen[d.ID]; ok {
			fatalf("duplicate constructor id 0x%08x: %s vs %s", d.ID, prev, d.Name)
		}
		idSeen[d.ID] = d.Name

		if d.IsFunction {
			d.GoName = toPascal(d.Name) + "Request"
		} else {
			d.GoName = toPascal(d.Name)
			ctorByTLName[d.Name] = *d
			if d.ResultType != "" && !isGenericParam(d.ResultType, d.GenericParams) {
				iface := toPascal(d.ResultType) + "Class"
				d.ResultGoIface = iface
				resultTypes[d.ResultType] = iface
			}
		}
	}

	for i := range allDefs {
		d := &allDefs[i]
		if d.IsFunction && d.ResultType != "" && !isGenericParam(d.ResultType, d.GenericParams) {
			d.ResultGoIface = toPascal(d.ResultType) + "Class"
		}
		resolveFieldNames(d, ctorByTLName)
	}

	var mtOut, apiTypes, apiFuncs []tlDef
	for _, d := range allDefs {
		if d.Source == "mtproto" {
			mtOut = append(mtOut, d)
		} else if d.IsFunction {
			apiFuncs = append(apiFuncs, d)
		} else {
			apiTypes = append(apiTypes, d)
		}
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("mkdir %s: %v", outDir, err)
	}

	if err := writeFormatted(filepath.Join(outDir, "gen_mtproto.go"), renderDefsFile(mtOut, resultTypes)); err != nil {
		fatalf("write gen_mtproto.go: %v", err)
	}
	if err := writeFormatted(filepath.Join(outDir, "gen_types.go"), renderDefsFile(apiTypes, resultTypes)); err != nil {
		fatalf("write gen_types.go: %v", err)
	}
	if err := writeFormatted(filepath.Join(outDir, "gen_functions.go"), renderDefsFile(apiFuncs, nil)); err != nil {
		fatalf("write gen_functions.go: %v", err)
	}
	if err := writeFormatted(filepath.Join(outDir, "gen_registry.go"), renderRegistryFile(allDefs, apiFuncs)); err != nil {
		fatalf("write gen_registry.go: %v", err)
	}

	fmt.Printf("Generated Layer 237 TL code: %d mtproto defs, %d api types, %d api functions\n",
		len(mtOut), len(apiTypes), len(apiFuncs))
}

func parseTLFile(path, source string) ([]tlDef, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var defs []tlDef
	inFunctions := false
	lines := strings.Split(string(raw), "\n")
	for lineNo, line := range lines {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "//") {
			continue
		}
		if s == "---functions---" {
			inFunctions = true
			continue
		}
		if s == "---types---" {
			inFunctions = false
			continue
		}
		if !strings.Contains(s, "#") || strings.Contains(s, " ? = ") || strings.Contains(s, "*[") || strings.HasPrefix(s, "vector#") || strings.HasPrefix(s, "vector ") {
			continue
		}
		if !strings.HasSuffix(s, ";") {
			return nil, fmt.Errorf("%s:%d: expected trailing ';': %s", path, lineNo+1, s)
		}
		s = strings.TrimSuffix(s, ";")
		eqIdx := strings.LastIndex(s, "=")
		if eqIdx < 0 {
			return nil, fmt.Errorf("%s:%d: missing '=': %s", path, lineNo+1, s)
		}
		lhs := strings.TrimSpace(s[:eqIdx])
		rhs := strings.TrimSpace(s[eqIdx+1:])

		tokens := strings.Fields(lhs)
		if len(tokens) == 0 {
			return nil, fmt.Errorf("%s:%d: empty lhs", path, lineNo+1)
		}
		head := tokens[0]
		hashIdx := strings.IndexByte(head, '#')
		if hashIdx <= 0 {
			continue
		}
		name := head[:hashIdx]
		idHex := head[hashIdx+1:]
		idVal, err := strconv.ParseUint(idHex, 16, 32)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: bad id %q: %w", path, lineNo+1, idHex, err)
		}

		var genericParams []string
		var fields []tlField
		for _, tok := range tokens[1:] {
			if strings.HasPrefix(tok, "{") && strings.HasSuffix(tok, "}") {
				inner := strings.TrimSuffix(strings.TrimPrefix(tok, "{"), "}")
				parts := strings.SplitN(inner, ":", 2)
				if len(parts) == 2 && parts[1] == "Type" {
					genericParams = append(genericParams, parts[0])
				}
				continue
			}
			f, err := parseField(tok, genericParams)
			if err != nil {
				return nil, fmt.Errorf("%s:%d (%s): %w", path, lineNo+1, name, err)
			}
			fields = append(fields, f)
		}

		defs = append(defs, tlDef{
			Name:          name,
			ID:            uint32(idVal),
			IsFunction:    inFunctions,
			GenericParams: genericParams,
			Fields:        fields,
			ResultType:    rhs,
			Source:        source,
		})
	}
	return defs, nil
}

func parseField(tok string, genericParams []string) (tlField, error) {
	colon := strings.IndexByte(tok, ':')
	if colon <= 0 {
		return tlField{}, fmt.Errorf("invalid field token %q", tok)
	}
	fname := tok[:colon]
	ftype := tok[colon+1:]

	var f tlField
	f.TLName = fname
	f.GoName = toPascal(fname)

	if ftype == "#" {
		f.Kind = fieldFlagBitfield
		return f, nil
	}

	if qIdx := strings.IndexByte(ftype, '?'); qIdx > 0 {
		cond := ftype[:qIdx]
		ftype = ftype[qIdx+1:]
		dotIdx := strings.IndexByte(cond, '.')
		if dotIdx <= 0 {
			return tlField{}, fmt.Errorf("invalid condition %q", cond)
		}
		bit, err := strconv.Atoi(cond[dotIdx+1:])
		if err != nil {
			return tlField{}, fmt.Errorf("invalid bit in %q: %w", cond, err)
		}
		f.HasCond = true
		f.CondFlagName = cond[:dotIdx]
		f.CondBit = bit
	}

	if ftype == "true" {
		if !f.HasCond {
			return tlField{}, fmt.Errorf("unconditional true field %q", tok)
		}
		f.Kind = fieldFlagTrue
		return f, nil
	}

	if strings.HasPrefix(ftype, "!") {
		param := strings.TrimPrefix(ftype, "!")
		if !isGenericParam(param, genericParams) {
			return tlField{}, fmt.Errorf("unknown generic type %q", ftype)
		}
		f.Kind = fieldGenericObj
		f.ElemRawType = param
		return f, nil
	}

	if strings.HasPrefix(ftype, "Vector<") && strings.HasSuffix(ftype, ">") {
		f.Kind = fieldVector
		f.IsBareVec = false
		f.ElemRawType = strings.TrimSuffix(strings.TrimPrefix(ftype, "Vector<"), ">")
		return f, nil
	}
	if strings.HasPrefix(ftype, "vector<") && strings.HasSuffix(ftype, ">") {
		f.Kind = fieldVector
		f.IsBareVec = true
		f.ElemRawType = strings.TrimSuffix(strings.TrimPrefix(ftype, "vector<"), ">")
		return f, nil
	}

	if isScalarTL(ftype) {
		f.Kind = fieldScalar
		f.ElemRawType = ftype
		return f, nil
	}

	f.Kind = fieldBoxed
	f.ElemRawType = ftype
	return f, nil
}

func resolveFieldNames(d *tlDef, ctors map[string]tlDef) {
	seen := make(map[string]int)
	for i := range d.Fields {
		f := &d.Fields[i]
		if f.Kind == fieldVector && f.IsBareVec && !isScalarTL(f.ElemRawType) {
			if _, isCtor := ctors[f.ElemRawType]; isCtor && startsLower(f.ElemRawType) {
				f.IsBareElem = true
			}
		}
		if f.Kind == fieldFlagBitfield {
			continue
		}
		base := f.GoName
		if base == "TypeID" || base == "Encode" || base == "Decode" || base == "MethodName" {
			base += "Field"
		}
		if n := seen[base]; n > 0 {
			f.GoName = fmt.Sprintf("%s%d", base, n+1)
		} else {
			f.GoName = base
		}
		seen[base]++
	}
}

func startsLower(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	return c >= 'a' && c <= 'z'
}

func isScalarTL(t string) bool {
	switch t {
	case "int", "long", "double", "string", "bytes", "int128", "int256":
		return true
	default:
		return false
	}
}

func isGenericParam(t string, params []string) bool {
	for _, p := range params {
		if p == t {
			return true
		}
	}
	return false
}

func toPascal(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '.' || r == '_'
	})
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(p[1:])
		}
	}
	return b.String()
}

func goScalarType(t string) string {
	switch t {
	case "int":
		return "int32"
	case "long":
		return "int64"
	case "double":
		return "float64"
	case "string":
		return "string"
	case "bytes":
		return "[]byte"
	case "int128":
		return "[16]byte"
	case "int256":
		return "[32]byte"
	default:
		return "UNKNOWN_" + t
	}
}

func goVecElemType(f tlField) string {
	if isScalarTL(f.ElemRawType) {
		return goScalarType(f.ElemRawType)
	}
	if f.IsBareElem {
		return toPascal(f.ElemRawType)
	}
	return toPascal(f.ElemRawType) + "Class"
}

func goFieldType(f tlField) string {
	switch f.Kind {
	case fieldFlagTrue:
		return "bool"
	case fieldScalar:
		base := goScalarType(f.ElemRawType)
		if f.HasCond {
			return "*" + base
		}
		return base
	case fieldGenericObj:
		return "Object"
	case fieldVector:
		sl := "[]" + goVecElemType(f)
		if f.HasCond {
			return "*" + sl
		}
		return sl
	case fieldBoxed:
		return toPascal(f.ElemRawType) + "Class"
	default:
		return "any"
	}
}

func renderDefsFile(defs []tlDef, resultTypes map[string]string) []byte {
	var body bytes.Buffer

	if len(resultTypes) > 0 {
		present := make(map[string]bool)
		for _, d := range defs {
			if !d.IsFunction && d.ResultType != "" {
				present[d.ResultType] = true
			}
		}
		keys := make([]string, 0, len(present))
		for k := range present {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			iface := resultTypes[k]
			fmt.Fprintf(&body, "// %s represents the boxed TL type %s.\n", iface, k)
			fmt.Fprintf(&body, "type %s interface {\n\tObject\n\tis%s()\n}\n\n", iface, iface)
		}
	}

	for _, d := range defs {
		renderStruct(&body, d)
	}

	var out bytes.Buffer
	out.WriteString("// Code generated by cmd/tlgen from Layer 237 schemas; DO NOT EDIT.\n\n")
	out.WriteString("package tl\n\n")
	if bytes.Contains(body.Bytes(), []byte("fmt.")) {
		out.WriteString("import (\n\t\"fmt\"\n)\n\n")
	}
	out.Write(body.Bytes())
	return out.Bytes()
}

func renderStruct(buf *bytes.Buffer, d tlDef) {
	if d.IsFunction {
		fmt.Fprintf(buf, "// %s implements TL RPC function %s#0x%08x.\n", d.GoName, d.Name, d.ID)
	} else {
		fmt.Fprintf(buf, "// %s implements TL constructor %s#0x%08x.\n", d.GoName, d.Name, d.ID)
	}
	fmt.Fprintf(buf, "type %s struct {\n", d.GoName)
	for _, f := range d.Fields {
		if f.Kind == fieldFlagBitfield {
			continue
		}
		fmt.Fprintf(buf, "\t%s %s\n", f.GoName, goFieldType(f))
	}
	fmt.Fprintf(buf, "}\n\n")

	fmt.Fprintf(buf, "func (*%s) TypeID() uint32 { return 0x%08x }\n\n", d.GoName, d.ID)
	if d.IsFunction {
		fmt.Fprintf(buf, "func (*%s) MethodName() string { return %q }\n\n", d.GoName, d.Name)
	} else if d.ResultGoIface != "" {
		fmt.Fprintf(buf, "func (*%s) is%s() {}\n\n", d.GoName, d.ResultGoIface)
	}

	// Collect bitfields in declaration order.
	var bitfields []string
	condByBitfield := make(map[string][]tlField)
	for _, f := range d.Fields {
		if f.Kind == fieldFlagBitfield {
			bitfields = append(bitfields, f.TLName)
		} else if f.HasCond {
			condByBitfield[f.CondFlagName] = append(condByBitfield[f.CondFlagName], f)
		}
	}

	// Encode
	fmt.Fprintf(buf, "func (x *%s) Encode(b *Buffer) error {\n", d.GoName)
	for _, bf := range bitfields {
		fmt.Fprintf(buf, "\tvar %sVal uint32\n", bf)
		for _, cf := range condByBitfield[bf] {
			if cf.Kind == fieldFlagTrue {
				fmt.Fprintf(buf, "\tif x.%s { %sVal |= 1 << %d }\n", cf.GoName, bf, cf.CondBit)
			} else {
				fmt.Fprintf(buf, "\tif x.%s != nil { %sVal |= 1 << %d }\n", cf.GoName, bf, cf.CondBit)
			}
		}
	}

	for _, f := range d.Fields {
		switch f.Kind {
		case fieldFlagBitfield:
			fmt.Fprintf(buf, "\tb.PutUint32(%sVal)\n", f.TLName)
		case fieldFlagTrue:
			// Flag bit only; nothing on wire.
		default:
			if f.HasCond {
				fmt.Fprintf(buf, "\tif (%sVal & (1 << %d)) != 0 {\n", f.CondFlagName, f.CondBit)
				emitEncodeField(buf, d.GoName, f, "\t\t")
				fmt.Fprintf(buf, "\t}\n")
			} else {
				emitEncodeField(buf, d.GoName, f, "\t")
			}
		}
	}
	fmt.Fprintf(buf, "\treturn nil\n}\n\n")

	// Decode
	fmt.Fprintf(buf, "func (x *%s) Decode(b *Buffer) error {\n", d.GoName)
	seenFlags := make(map[string]bool)
	for _, f := range d.Fields {
		switch f.Kind {
		case fieldFlagBitfield:
			seenFlags[f.TLName] = true
			fmt.Fprintf(buf, "\t%sVal, err := b.Uint32()\n", f.TLName)
			fmt.Fprintf(buf, "\tif err != nil { return err }\n")
			fmt.Fprintf(buf, "\t_ = %sVal\n", f.TLName)
		case fieldFlagTrue:
			if !seenFlags[f.CondFlagName] {
				fatalf("%s: field %s references unseen flag %s", d.Name, f.TLName, f.CondFlagName)
			}
			fmt.Fprintf(buf, "\tx.%s = (%sVal & (1 << %d)) != 0\n", f.GoName, f.CondFlagName, f.CondBit)
		default:
			if f.HasCond {
				if !seenFlags[f.CondFlagName] {
					fatalf("%s: field %s references unseen flag %s", d.Name, f.TLName, f.CondFlagName)
				}
				fmt.Fprintf(buf, "\tif (%sVal & (1 << %d)) != 0 {\n", f.CondFlagName, f.CondBit)
				emitDecodeField(buf, d.GoName, f, "\t\t")
				fmt.Fprintf(buf, "\t}\n")
			} else {
				emitDecodeField(buf, d.GoName, f, "\t")
			}
		}
	}
	fmt.Fprintf(buf, "\treturn nil\n}\n\n")
}

func emitEncodeField(buf *bytes.Buffer, structName string, f tlField, ind string) {
	switch f.Kind {
	case fieldScalar:
		expr := "x." + f.GoName
		if f.HasCond {
			fmt.Fprintf(buf, "%svar v %s\n", ind, goScalarType(f.ElemRawType))
			fmt.Fprintf(buf, "%sif %s != nil { v = *%s }\n", ind, expr, expr)
			expr = "v"
		}
		emitEncodeScalar(buf, f.ElemRawType, expr, ind)
	case fieldGenericObj, fieldBoxed:
		if f.HasCond {
			fmt.Fprintf(buf, "%sif x.%s == nil { return fmt.Errorf(\"tl: %s.%s is nil while shared flag %s.%d is set\") }\n",
				ind, f.GoName, structName, f.GoName, f.CondFlagName, f.CondBit)
		}
		fmt.Fprintf(buf, "%sif err := EncodeObject(b, x.%s); err != nil { return err }\n", ind, f.GoName)
	case fieldVector:
		elemType := goVecElemType(f)
		sliceExpr := "x." + f.GoName
		if f.HasCond {
			fmt.Fprintf(buf, "%svar vec []%s\n", ind, elemType)
			fmt.Fprintf(buf, "%sif %s != nil { vec = *%s }\n", ind, sliceExpr, sliceExpr)
			sliceExpr = "vec"
		}
		if f.IsBareVec {
			fmt.Fprintf(buf, "%sb.PutInt32(int32(len(%s)))\n", ind, sliceExpr)
		} else {
			fmt.Fprintf(buf, "%sEncodeVectorHeader(b, len(%s))\n", ind, sliceExpr)
		}
		fmt.Fprintf(buf, "%sfor i := range %s {\n", ind, sliceExpr)
		item := fmt.Sprintf("%s[i]", sliceExpr)
		if isScalarTL(f.ElemRawType) {
			emitEncodeScalar(buf, f.ElemRawType, item, ind+"\t")
		} else if f.IsBareElem {
			fmt.Fprintf(buf, "%s\tif err := %s.Encode(b); err != nil { return err }\n", ind, item)
		} else {
			fmt.Fprintf(buf, "%s\tif err := EncodeObject(b, %s); err != nil { return err }\n", ind, item)
		}
		fmt.Fprintf(buf, "%s}\n", ind)
	}
}

func emitEncodeScalar(buf *bytes.Buffer, scalarType, expr, ind string) {
	switch scalarType {
	case "int":
		fmt.Fprintf(buf, "%sb.PutInt32(%s)\n", ind, expr)
	case "long":
		fmt.Fprintf(buf, "%sb.PutInt64(%s)\n", ind, expr)
	case "double":
		fmt.Fprintf(buf, "%sb.PutFloat64(%s)\n", ind, expr)
	case "string":
		fmt.Fprintf(buf, "%sif err := b.PutString(%s); err != nil { return err }\n", ind, expr)
	case "bytes":
		fmt.Fprintf(buf, "%sif err := b.PutBytes(%s); err != nil { return err }\n", ind, expr)
	case "int128":
		fmt.Fprintf(buf, "%sb.PutInt128(%s)\n", ind, expr)
	case "int256":
		fmt.Fprintf(buf, "%sb.PutInt256(%s)\n", ind, expr)
	}
}

func emitDecodeField(buf *bytes.Buffer, structName string, f tlField, ind string) {
	switch f.Kind {
	case fieldScalar:
		if f.HasCond {
			emitDecodeScalarVar(buf, f.ElemRawType, "v", ind)
			fmt.Fprintf(buf, "%sx.%s = &v\n", ind, f.GoName)
		} else {
			emitDecodeScalarAssign(buf, f.ElemRawType, "x."+f.GoName, ind)
		}
	case fieldGenericObj:
		fmt.Fprintf(buf, "%s{\n%s\tobj, err := DecodeObject(b)\n%s\tif err != nil { return err }\n%s\tx.%s = obj\n%s}\n",
			ind, ind, ind, ind, f.GoName, ind)
	case fieldBoxed:
		iface := toPascal(f.ElemRawType) + "Class"
		fmt.Fprintf(buf, "%s{\n%s\tobj, err := DecodeObject(b)\n%s\tif err != nil { return err }\n%s\tval, ok := obj.(%s)\n%s\tif !ok { return fmt.Errorf(\"tl: %s.%s expected %s, got %%T (0x%%08x)\", obj, obj.TypeID()) }\n%s\tx.%s = val\n%s}\n",
			ind, ind, ind, ind, iface, ind, structName, f.GoName, iface, ind, f.GoName, ind)
	case fieldVector:
		elemType := goVecElemType(f)
		fmt.Fprintf(buf, "%s{\n", ind)
		if f.IsBareVec {
			fmt.Fprintf(buf, "%s\tn32, err := b.Int32()\n%s\tif err != nil { return err }\n%s\tif n32 < 0 { return fmt.Errorf(\"tl: negative bare vector count: %%d\", n32) }\n%s\tn := int(n32)\n", ind, ind, ind, ind)
		} else {
			fmt.Fprintf(buf, "%s\tn, err := DecodeVectorHeader(b)\n%s\tif err != nil { return err }\n", ind, ind)
		}
		fmt.Fprintf(buf, "%s\tvec := make([]%s, n)\n", ind, elemType)
		fmt.Fprintf(buf, "%s\tfor i := 0; i < n; i++ {\n", ind)
		if isScalarTL(f.ElemRawType) {
			emitDecodeScalarAssign(buf, f.ElemRawType, "vec[i]", ind+"\t\t")
		} else if f.IsBareElem {
			fmt.Fprintf(buf, "%s\t\tif err := vec[i].Decode(b); err != nil { return err }\n", ind)
		} else {
			iface := toPascal(f.ElemRawType) + "Class"
			fmt.Fprintf(buf, "%s\t\tobj, err := DecodeObject(b)\n%s\t\tif err != nil { return err }\n%s\t\tval, ok := obj.(%s)\n%s\t\tif !ok { return fmt.Errorf(\"tl: %s.%s[%%d] expected %s, got %%T\", i, obj) }\n%s\t\tvec[i] = val\n",
				ind, ind, ind, iface, ind, structName, f.GoName, iface, ind)
		}
		fmt.Fprintf(buf, "%s\t}\n", ind)
		if f.HasCond {
			fmt.Fprintf(buf, "%s\tx.%s = &vec\n", ind, f.GoName)
		} else {
			fmt.Fprintf(buf, "%s\tx.%s = vec\n", ind, f.GoName)
		}
		fmt.Fprintf(buf, "%s}\n", ind)
	}
}

func emitDecodeScalarVar(buf *bytes.Buffer, scalarType, varName, ind string) {
	fn := scalarReadCall(scalarType)
	fmt.Fprintf(buf, "%s%s, err := %s\n", ind, varName, fn)
	fmt.Fprintf(buf, "%sif err != nil { return err }\n", ind)
}

func emitDecodeScalarAssign(buf *bytes.Buffer, scalarType, target, ind string) {
	fn := scalarReadCall(scalarType)
	fmt.Fprintf(buf, "%s{\n%s\tv, err := %s\n%s\tif err != nil { return err }\n%s\t%s = v\n%s}\n",
		ind, ind, fn, ind, ind, target, ind)
}

func scalarReadCall(scalarType string) string {
	switch scalarType {
	case "int":
		return "b.Int32()"
	case "long":
		return "b.Int64()"
	case "double":
		return "b.Float64()"
	case "string":
		return "b.String()"
	case "bytes":
		return "b.ReadBytes()"
	case "int128":
		return "b.Int128()"
	case "int256":
		return "b.Int256()"
	default:
		return "UNKNOWN"
	}
}

func renderRegistryFile(allDefs []tlDef, apiFuncs []tlDef) []byte {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/tlgen from Layer 237 schemas; DO NOT EDIT.\n\n")
	buf.WriteString("package tl\n\n")
	buf.WriteString("const Layer = 237\n\n")
	buf.WriteString("// RPCMethodInfo describes a single API RPC function from api.tl.\n")
	buf.WriteString("type RPCMethodInfo struct {\n\tName string\n\tID uint32\n}\n\n")

	buf.WriteString("// Constructors maps every generated TL constructor/function ID to a fresh zero-value Object.\n")
	buf.WriteString("var Constructors = map[uint32]func() Object{\n")
	for _, d := range allDefs {
		fmt.Fprintf(&buf, "\t0x%08x: func() Object { return &%s{} },\n", d.ID, d.GoName)
	}
	buf.WriteString("}\n\n")

	buf.WriteString("// AllRPCMethods lists every RPC function defined in Layer 237 api.tl.\n")
	buf.WriteString("var AllRPCMethods = []RPCMethodInfo{\n")
	for _, f := range apiFuncs {
		fmt.Fprintf(&buf, "\t{Name: %q, ID: 0x%08x},\n", f.Name, f.ID)
	}
	buf.WriteString("}\n")
	return buf.Bytes()
}

func writeFormatted(path string, src []byte) error {
	formatted, err := format.Source(src)
	if err != nil {
		// Write unformatted source on error to make debugging trivial.
		_ = os.WriteFile(path, src, 0o644)
		return fmt.Errorf("gofmt %s: %w", path, err)
	}
	return os.WriteFile(path, formatted, 0o644)
}

func fatalf(formatStr string, args ...any) {
	fmt.Fprintf(os.Stderr, "tlgen: "+formatStr+"\n", args...)
	os.Exit(1)
}
