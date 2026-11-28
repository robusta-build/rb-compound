package cli

import (
	"bytes"
	"strings"
	"testing"
)

type fake struct {
	name string
	code int
	got  []string
}

func (f *fake) Name() string { return f.name }
func (f *fake) Run(args []string, s Stdio) int {
	f.got = args
	s.Out.Write([]byte("ran " + f.name))
	return f.code
}

func stdio() (Stdio, *bytes.Buffer, *bytes.Buffer) {
	out, err := &bytes.Buffer{}, &bytes.Buffer{}
	return Stdio{In: strings.NewReader(""), Out: out, Err: err}, out, err
}

func TestDispatchRunsTheNamedCommandWithTheRestOfTheArgs(t *testing.T) {
	a, b := &fake{name: "alpha", code: 0}, &fake{name: "beta", code: 7}
	s, out, _ := stdio()
	code := Dispatch([]Command{a, b}, []string{"beta", "x", "y"}, s)
	if code != 7 {
		t.Errorf("code %d", code)
	}
	if out.String() != "ran beta" || strings.Join(b.got, ",") != "x,y" || a.got != nil {
		t.Errorf("out %q, got %v", out.String(), b.got)
	}
}

func TestDispatchWithoutSubcommandPrintsUsageAndExits1(t *testing.T) {
	s, _, errb := stdio()
	code := Dispatch([]Command{&fake{name: "alpha"}, &fake{name: "beta"}}, nil, s)
	if code != 1 {
		t.Errorf("code %d", code)
	}
	if !strings.Contains(errb.String(), "alpha") || !strings.Contains(errb.String(), "beta") {
		t.Errorf("usage %q", errb.String())
	}
}

func TestDispatchUnknownSubcommandPrintsUsageAndExits1(t *testing.T) {
	s, out, errb := stdio()
	code := Dispatch([]Command{&fake{name: "alpha"}}, []string{"nope"}, s)
	if code != 1 || out.Len() != 0 {
		t.Errorf("code %d, out %q", code, out.String())
	}
	if !strings.Contains(errb.String(), "nope") || !strings.Contains(errb.String(), "alpha") {
		t.Errorf("usage %q", errb.String())
	}
}
