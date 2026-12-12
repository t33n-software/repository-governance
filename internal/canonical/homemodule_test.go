package canonical

import (
	"strings"
	"testing"
)

func TestHomeModuleAddressExactPin(t *testing.T) {
	// A major below two carries no suffix: the unsuffixed require line is a
	// legal addressable pin.
	module, err := HomeModuleAddress([]byte("require github.com/o/r v1.4.2\n"), "o/r")
	if err != nil || module != "github.com/o/r" {
		t.Fatalf("module = %q, err = %v", module, err)
	}
}

func TestHomeModuleAddressSuffixedMajor(t *testing.T) {
	for _, require := range []string{"require github.com/o/r/v2 v2.0.1\n", "require github.com/o/r/v10 v10.1.0\n"} {
		module, err := HomeModuleAddress([]byte(require), "o/r")
		if err != nil {
			t.Fatalf("HomeModuleAddress(%q): %v", require, err)
		}
		want := strings.Fields(require)[1]
		if module != want {
			t.Fatalf("module = %q, want %q", module, want)
		}
	}
}

func TestHomeModuleAddressBlockFormAndComment(t *testing.T) {
	toolsModule := `module example.com/tenant/tools

go 1.26.6

require (
	github.com/other/tool v1.0.0
	github.com/o/r/v2 v2.0.1 // the home verifier tool
)
`
	module, err := HomeModuleAddress([]byte(toolsModule), "o/r")
	if err != nil || module != "github.com/o/r/v2" {
		t.Fatalf("module = %q, err = %v", module, err)
	}
}

func TestHomeModuleAddressCRLF(t *testing.T) {
	module, err := HomeModuleAddress([]byte("require github.com/o/r/v2 v2.0.1\r\n"), "o/r")
	if err != nil || module != "github.com/o/r/v2" {
		t.Fatalf("module = %q, err = %v", module, err)
	}
}

func TestHomeModuleAddressIgnoresForeignPins(t *testing.T) {
	// A foreign module with its own major suffix is not the home pin; without
	// a home require the resolution fails closed.
	toolsModule := "module example.com/tenant/tools\n\nrequire github.com/other/thing/v3 v3.1.0\n"
	if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil {
		t.Fatal("expected the missing home pin rejection")
	}
}

func TestHomeModuleAddressIllegalSuffixFailsClosed(t *testing.T) {
	// A "/v1" suffix violates semantic import versioning and a non-numeric
	// suffix is no major at all; the single-line and the require-block form
	// both fail closed even though the candidate is otherwise a prefix.
	for _, toolsModule := range []string{
		"module example.com/tenant/tools\n\nrequire github.com/o/r/v1 v1.2.0\n",
		"module example.com/tenant/tools\n\nrequire github.com/o/r/vNext v0.0.0\n",
		"module example.com/tenant/tools\n\nrequire (\n\tgithub.com/o/r/v1 v1.2.0\n)\n",
	} {
		if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil || !strings.Contains(err.Error(), "illegal major suffix") {
			t.Fatalf("err = %v", err)
		}
	}
}

func TestHomeModuleAddressMissingPinFailsClosed(t *testing.T) {
	toolsModule := "module example.com/tenant/tools\n\ngo 1.26.6\n"
	if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil || !strings.Contains(err.Error(), "does not pin the home module") {
		t.Fatalf("err = %v", err)
	}
}

func TestHomeModuleAddressDoublePinFailsClosed(t *testing.T) {
	toolsModule := "require github.com/o/r v1.4.2\nrequire github.com/o/r/v2 v2.0.1\n"
	if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatalf("err = %v", err)
	}
}

func TestHomeModuleAddressUnterminatedBlockFailsClosed(t *testing.T) {
	toolsModule := "require (\n\tgithub.com/o/r/v2 v2.0.1\n"
	if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil || !strings.Contains(err.Error(), "unterminated require block") {
		t.Fatalf("err = %v", err)
	}
}

func TestHomeModuleAddressEmptyBlockFailsClosed(t *testing.T) {
	// The bare field-boundary line inside the block carries no module path;
	// the empty block fails closed through the missing-pin path.
	toolsModule := "require (\n)\n"
	if _, err := HomeModuleAddress([]byte(toolsModule), "o/r"); err == nil || !strings.Contains(err.Error(), "does not pin the home module") {
		t.Fatalf("err = %v", err)
	}
}
