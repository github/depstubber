package model

import (
	"net/url"
	"reflect"
	"sort"
	"testing"
)

type Params struct{ url.Values }

func (Params) Local()  {}
func (*Params) Reset() {}

type Overrides struct{ url.Values }

func (Overrides) Get(key string) string  { return key }
func (*Overrides) Set(key, value string) {}

type Inner struct{}

func (Inner) Value()    {}
func (*Inner) Pointer() {}

type Outer struct{ Inner }
type WithPointer struct{ *Inner }

type hidden struct{}

func (hidden) Visible() {}

type WithHidden struct{ hidden }

func TestEmbeddedMethods(t *testing.T) {
	for _, tc := range []struct {
		value interface{}
		want  []string
	}{
		{Params{}, []string{"Local", "Reset"}},
		{Overrides{}, []string{"Get", "Set"}},
		{Outer{}, nil},
		{WithPointer{}, nil},
		{Inner{}, []string{"Pointer", "Value"}},
		{WithHidden{}, []string{"Visible"}},
	} {
		typ := reflect.TypeOf(tc.value)
		t.Run(typ.Name(), func(t *testing.T) {
			pkg := NewPackage(typ.PkgPath(), false)
			if err := pkg.AddType(typ.Name(), typ); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, m := range pkg.Exports[typ.Name()].(*NamedType).Methods {
				got = append(got, m.Name)
			}
			sort.Strings(got)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("stub declares %v, want %v", got, tc.want)
			}
		})
	}
}
