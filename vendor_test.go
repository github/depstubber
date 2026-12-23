package main

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestStubModulesTxtReplacements(t *testing.T) {
	dir, err := ioutil.TempDir("", "depstubber")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	}()

	const manifest = `module example.org/app

go 1.14

require (
 example.org/a v1.0.0
 example.org/b v1.1.0
 example.org/c v1.2.0
)
replace example.org/a v1.0.0 => example.org/fork v1.0.1
replace example.org/a => ./default
replace example.org/b => ./local
replace example.org/c v1.1.0 => ./unused
`
	if err := ioutil.WriteFile("go.mod", []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	stubModulesTxt()
	got, err := ioutil.ReadFile(filepath.Join("vendor", "modules.txt"))
	if err != nil {
		t.Fatal(err)
	}
	const want = `# example.org/a v1.0.0 => example.org/fork v1.0.1
## explicit
example.org/a
# example.org/b v1.1.0 => ./local
## explicit
example.org/b
# example.org/c v1.2.0
## explicit
example.org/c
# example.org/a => ./default
# example.org/b => ./local
# example.org/c v1.1.0 => ./unused
`
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
