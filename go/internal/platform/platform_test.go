package platform

import "testing"

func TestTargetsListsTheFivePlatformsInBuildOrder(t *testing.T) {
	var names []string
	for _, p := range Targets() {
		names = append(names, p.FileName())
	}
	want := []string{
		"rb-compound-darwin-amd64",
		"rb-compound-darwin-arm64",
		"rb-compound-linux-amd64",
		"rb-compound-windows-amd64.exe",
		"rb-compound-windows-arm64.exe",
	}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}
}

func TestSelectNormalisesDeclaredSpellings(t *testing.T) {
	cases := []struct{ os, arch, want string }{
		{"Darwin", "x86_64", "rb-compound-darwin-amd64"},
		{"darwin", "arm64", "rb-compound-darwin-arm64"},
		{"Linux", "x86_64", "rb-compound-linux-amd64"},
		{"linux", "x86_64", "rb-compound-linux-amd64"},
		{"windows", "AMD64", "rb-compound-windows-amd64.exe"},
		{"windows", "ARM64", "rb-compound-windows-arm64.exe"},
	}
	for _, c := range cases {
		p, err := Select(c.os, c.arch)
		if err != nil {
			t.Fatalf("%s/%s: %v", c.os, c.arch, err)
		}
		if p.FileName() != c.want {
			t.Errorf("%s/%s: got %s, want %s", c.os, c.arch, p.FileName(), c.want)
		}
	}
}

func TestSelectEveryTargetIsReachable(t *testing.T) {
	reach := map[string][2]string{
		"rb-compound-darwin-amd64":      {"Darwin", "x86_64"},
		"rb-compound-darwin-arm64":      {"Darwin", "arm64"},
		"rb-compound-linux-amd64":       {"Linux", "x86_64"},
		"rb-compound-windows-amd64.exe": {"windows", "AMD64"},
		"rb-compound-windows-arm64.exe": {"windows", "ARM64"},
	}
	for _, target := range Targets() {
		d, ok := reach[target.FileName()]
		if !ok {
			t.Fatalf("no declaration for %s", target.FileName())
		}
		p, err := Select(d[0], d[1])
		if err != nil || p != target {
			t.Errorf("%v: got %v, %v", d, p, err)
		}
	}
}

func TestSelectNamesBothAsDeclaredWhenNoTargetMatches(t *testing.T) {
	_, err := Select("Linux", "aarch64")
	if err == nil {
		t.Fatal("expected an error")
	}
	if err.Error() != "no executable for Linux/aarch64" {
		t.Errorf("got %q", err.Error())
	}
}
