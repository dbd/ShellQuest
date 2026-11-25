package types

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// tagTypes are the types in this package that implement Tag.
var tagTypes = map[string]bool{
	"DamageType":             true,
	"WeaponSkill":            true,
	"AttackType":             true,
	"ItemCategory":           true,
	"WeaponCategory":         true,
	"WeaponMastery":          true,
	"ArmorCategory":          true,
	"Skill":                  true,
	"SavingThrowProficiency": true,
	"Tool":                   true,
}

// TestTagFromString_RoundTripsEveryConstant reads every constant of a tag
// type from this package's source and checks that TagFromString returns it
// from its String() value, so a new constant can't be left out of tagsByKey.
func TestTagFromString_RoundTripsEveryConstant(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	seen := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", f, err)
		}
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				typ, ok := vs.Type.(*ast.Ident)
				if !ok || !tagTypes[typ.Name] {
					continue
				}
				for i, name := range vs.Names {
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						t.Errorf("%s: value is not a string literal", name.Name)
						continue
					}
					key, _ := strconv.Unquote(lit.Value)
					if prev, dup := seen[key]; dup {
						t.Errorf("%s and %s share the key %q", prev, name.Name, key)
					}
					seen[key] = name.Name

					got := TagFromString(key)
					if got == nil {
						t.Errorf("TagFromString(%q) = nil, want %s", key, name.Name)
						continue
					}
					if gotType := fmt.Sprintf("%T", got); gotType != "types."+typ.Name {
						t.Errorf("TagFromString(%q) type = %s, want types.%s", key, gotType, typ.Name)
					}
					if got.String() != key {
						t.Errorf("%s.String() = %q, want %q", name.Name, got.String(), key)
					}
				}
			}
		}
	}
	if len(seen) == 0 {
		t.Fatal("found no tag constants")
	}
	if len(seen) != len(tagsByKey) {
		t.Errorf("found %d tag constants, tagsByKey has %d", len(seen), len(tagsByKey))
	}
}

func TestTagFromString_Unknown(t *testing.T) {
	if got := TagFromString("tag.bogus"); got != nil {
		t.Errorf("TagFromString(unknown) = %v, want nil", got)
	}
}
