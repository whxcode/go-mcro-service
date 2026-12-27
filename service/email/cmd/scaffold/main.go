// Command scaffold adds missing methods from the generated micro handler
// interface to handler/email.go. Existing methods are left untouched.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

const (
	generatedFile = "proto/email.pb.micro.go"
	handlerFile   = "handler/email.go"
)

func main() {
	flag.Parse()

	generated, err := parser.ParseFile(token.NewFileSet(), generatedFile, nil, 0)
	if err != nil {
		fail("parse generated micro code", err)
	}

	methods, err := handlerMethods()
	if err != nil {
		fail("inspect handler", err)
	}

	var additions strings.Builder
	for _, method := range interfaceMethods(generated, "EmailServiceHandler") {
		if methods[method.name] {
			continue
		}
		addition, err := renderMethod(method)
		if err != nil {
			fail("render "+method.name, err)
		}
		additions.WriteString("\n\n")
		additions.WriteString(addition)
		methods[method.name] = true
	}

	if additions.Len() == 0 {
		fmt.Println("handler is up to date")
		return
	}

	data, err := os.ReadFile(handlerFile)
	if err != nil {
		fail("read handler file", err)
	}
	data = append(data, []byte(additions.String()+"\n")...)
	if err := os.WriteFile(handlerFile, data, 0644); err != nil {
		fail("write handler file", err)
	}
	fmt.Printf("added missing handler methods to %s\n", handlerFile)
}

type interfaceMethod struct {
	name  string
	type_ *ast.FuncType
}

func interfaceMethods(file *ast.File, interfaceName string) []interfaceMethod {
	var result []interfaceMethod
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok.String() != "type" {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != interfaceName {
				continue
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, field := range iface.Methods.List {
				if len(field.Names) != 1 {
					continue
				}
				if fn, ok := field.Type.(*ast.FuncType); ok {
					result = append(result, interfaceMethod{field.Names[0].Name, fn})
				}
			}
		}
	}
	return result
}

func handlerMethods() (map[string]bool, error) {
	result := make(map[string]bool)
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join(filepath.Dir(handlerFile), "*.go"))
	if err != nil {
		return nil, err
	}
	for _, filename := range files {
		file, err := parser.ParseFile(fset, filename, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv != nil {
				result[fn.Name.Name] = true
			}
		}
	}
	return result, nil
}

func renderMethod(method interfaceMethod) (string, error) {
	params := method.type_.Params.List
	if len(params) != 3 {
		return "", fmt.Errorf("expected 3 parameters, got %d", len(params))
	}

	paramNames := []string{"ctx", "req", "rsp"}
	if strings.Contains(exprString(params[2].Type), "StreamStream") {
		paramNames[2] = "stream"
	}

	var result bytes.Buffer
	fmt.Fprintf(&result, "// %s is generated from EmailServiceHandler. Add the business logic here.\n", method.name)
	fmt.Fprintf(&result, "func (e *Email) %s(%s %s, %s %s, %s %s) error {\n",
		method.name,
		paramNames[0], qualifiedType(params[0].Type),
		paramNames[1], qualifiedType(params[1].Type),
		paramNames[2], qualifiedType(params[2].Type))
	result.WriteString("\t// TODO: implement this RPC.\n\treturn nil\n}")

	formatted, err := format.Source(result.Bytes())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(formatted)), nil
}

func exprString(expr ast.Expr) string {
	var buf bytes.Buffer
	_ = format.Node(&buf, token.NewFileSet(), expr)
	return buf.String()
}

func qualifiedType(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.SelectorExpr:
		if ident, ok := value.X.(*ast.Ident); ok && ident.Name == "context" {
			return "context." + value.Sel.Name
		}
	case *ast.StarExpr:
		return "*" + qualifiedType(value.X)
	case *ast.Ident:
		return "pb." + value.Name
	}
	return exprString(expr)
}

func fail(action string, err error) {
	fmt.Fprintf(os.Stderr, "scaffold: %s: %v\n", action, err)
	os.Exit(1)
}
