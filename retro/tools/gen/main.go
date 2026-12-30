// Command gen reads the Go game's source and prints a first draft of the C++ declarations the
// retro port needs: every struct with its fields, and a prototype for every function and
// method, with Go types mapped by the port's rules (see retro/README.md). The draft is a
// starting point that is then edited by hand; it is not part of the build.
//
//	go run ./retro/tools/gen types  > retro/build/gen/types_draft.h
//	go run ./retro/tools/gen funcs  > retro/build/gen/api_draft.h
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var skipFiles = map[string]bool{"mapview.go": true, "session.go": true}

func typeStr(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		switch t.Name {
		case "string":
			return "Str"
		case "int":
			return "Int"
		case "int64":
			return "i64"
		case "uint64":
			return "u64"
		case "float64":
			return "real"
		case "bool":
			return "bool"
		case "error":
			return "Str /*error*/"
		case "any":
			return "void * /*any*/"
		}
		return t.Name
	case *ast.StarExpr:
		return typeStr(t.X) + " *"
	case *ast.ArrayType:
		if t.Len != nil {
			return fmt.Sprintf("/*array %s*/ %s", exprText(t.Len), typeStr(t.Elt))
		}
		el := typeStr(t.Elt)
		if el == "Str" {
			return "StrList"
		}
		return "List<" + el + ">"
	case *ast.MapType:
		return fmt.Sprintf("/*TODO map[%s]%s*/", typeStr(t.Key), typeStr(t.Value))
	case *ast.FuncType:
		return "/*TODO func*/"
	case *ast.SelectorExpr:
		if id, ok := t.X.(*ast.Ident); ok && id.Name == "game" {
			return t.Sel.Name
		}
		return "/*TODO " + exprText(e) + "*/"
	case *ast.Ellipsis:
		el := typeStr(t.Elt)
		if el == "Str" {
			return "StrList"
		}
		return "List<" + el + ">"
	case *ast.IndexListExpr, *ast.IndexExpr:
		return "/*TODO " + exprText(e) + "*/"
	case *ast.StructType:
		return "/*TODO anonymous struct*/"
	}
	return "/*TODO " + exprText(e) + "*/"
}

func exprText(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.BasicLit:
		return t.Value
	case *ast.SelectorExpr:
		return exprText(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprText(t.X)
	case *ast.ArrayType:
		return "[]" + exprText(t.Elt)
	case *ast.MapType:
		return "map[" + exprText(t.Key) + "]" + exprText(t.Value)
	case *ast.IndexExpr:
		return exprText(t.X) + "[" + exprText(t.Index) + "]"
	case *ast.IndexListExpr:
		return exprText(t.X) + "[...]"
	case *ast.FuncType:
		return "func"
	case *ast.Ellipsis:
		return "..." + exprText(t.Elt)
	}
	return fmt.Sprintf("%T", e)
}

func params(fl *ast.FieldList) []string {
	var out []string
	if fl == nil {
		return out
	}
	n := 0
	for _, f := range fl.List {
		ts := typeStr(f.Type)
		if len(f.Names) == 0 {
			n++
			out = append(out, fmt.Sprintf("%s arg%d", ts, n))
			continue
		}
		for _, name := range f.Names {
			out = append(out, join(ts, name.Name))
		}
	}
	return out
}

func join(ts, name string) string {
	if strings.HasSuffix(ts, "*") {
		return ts + name
	}
	return ts + " " + name
}

// results maps Go results to a C++ return type plus any trailing out-parameters.
func results(fl *ast.FieldList) (ret string, outs []string) {
	if fl == nil || len(fl.List) == 0 {
		return "void", nil
	}
	type res struct{ ts, name string }
	var rs []res
	for _, f := range fl.List {
		ts := typeStr(f.Type)
		if len(f.Names) == 0 {
			rs = append(rs, res{ts, ""})
			continue
		}
		for _, name := range f.Names {
			rs = append(rs, res{ts, name.Name})
		}
	}
	if len(rs) == 1 {
		return rs[0].ts, nil
	}
	if len(rs) == 2 && rs[0].ts == "bool" && rs[1].ts == "Str" {
		return "OkMsg", nil
	}
	if len(rs) == 2 && rs[1].ts == "Str /*error*/" {
		return rs[0].ts, []string{"Str *err"}
	}
	for i, r := range rs {
		name := r.name
		if name == "" {
			name = fmt.Sprintf("out%d", i+1)
		}
		outs = append(outs, join(r.ts+" *", name))
	}
	return "void", outs
}

func recvInfo(fd *ast.FuncDecl) (typ string, ptr bool) {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return "", false
	}
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		return exprText(s.X), true
	}
	return exprText(t), false
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "types" && os.Args[1] != "funcs") {
		fmt.Fprintln(os.Stderr, "usage: gen types|funcs")
		os.Exit(2)
	}
	mode := os.Args[1]
	dirs := []string{"internal/game", "internal/chronicle", "internal/cli"}
	fset := token.NewFileSet()
	methods := map[string][]string{}
	for _, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		sort.Strings(files)
		for _, path := range files {
			base := filepath.Base(path)
			if strings.HasSuffix(base, "_test.go") || skipFiles[base] {
				continue
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("\n// ===== %s =====\n", path)
			for _, d := range f.Decls {
				switch decl := d.(type) {
				case *ast.GenDecl:
					if mode != "types" || decl.Tok != token.TYPE {
						continue
					}
					for _, spec := range decl.Specs {
						ts := spec.(*ast.TypeSpec)
						st, ok := ts.Type.(*ast.StructType)
						if !ok {
							fmt.Printf("// type %s = %s  (%s)\n", ts.Name.Name, exprText(ts.Type), typeStr(ts.Type))
							continue
						}
						var bases []string
						var lines []string
						for _, fld := range st.Fields.List {
							tag := ""
							if fld.Tag != nil {
								tag = " // " + strings.Trim(fld.Tag.Value, "`")
							}
							if len(fld.Names) == 0 {
								bases = append(bases, exprText(fld.Type))
								continue
							}
							for _, name := range fld.Names {
								lines = append(lines, fmt.Sprintf("    %s;%s", join(typeStr(fld.Type), name.Name), tag))
							}
						}
						head := "struct " + ts.Name.Name
						if len(bases) > 0 {
							head += " : " + strings.Join(bases, ", ")
						}
						fmt.Printf("%s {\n%s\n};\n", head, strings.Join(lines, "\n"))
					}
				case *ast.FuncDecl:
					if mode != "funcs" {
						continue
					}
					ret, outs := results(decl.Type.Results)
					ps := append(params(decl.Type.Params), outs...)
					generic := ""
					if decl.Type.TypeParams != nil {
						generic = " /*TODO generic*/"
					}
					rt, ptr := recvInfo(decl)
					if rt == "" {
						fmt.Printf("%s%s(%s);%s\n", retPrefix(ret), decl.Name.Name, strings.Join(ps, ", "), generic)
						continue
					}
					cst := ""
					if !ptr {
						cst = " const"
					}
					methods[rt] = append(methods[rt], fmt.Sprintf("    %s%s(%s)%s;%s // %s", retPrefix(ret), decl.Name.Name, strings.Join(ps, ", "), cst, generic, base))
				}
			}
		}
	}
	if mode == "funcs" {
		var recvs []string
		for r := range methods {
			recvs = append(recvs, r)
		}
		sort.Strings(recvs)
		for _, r := range recvs {
			fmt.Printf("\n// ===== methods of %s =====\n%s\n", r, strings.Join(methods[r], "\n"))
		}
	}
}

func retPrefix(ret string) string {
	if strings.HasSuffix(ret, "*") {
		return ret
	}
	return ret + " "
}
