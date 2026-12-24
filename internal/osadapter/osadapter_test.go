package osadapter

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDistroProfileMatchingAndTemplateSafety(t *testing.T) {
	reg, err := LoadRegistry("")
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"arch", "debian", "fedora", "generic"}
	if got := reg.ProfileIDs(); !reflect.DeepEqual(got, wantIDs) {
		t.Fatalf("expected sorted profile IDs %v, got %v", wantIDs, got)
	}

	cases := []struct {
		id, like, want string
	}{
		{"arch", "", "arch"},
		{"endeavouros", "arch", "arch"},
		{"ubuntu", "debian", "debian"},
		{"fedora", "", "fedora"},
		{"nixos", "", "generic"},
	}
	for _, tc := range cases {
		p := reg.Match("", tc.id, tc.like)
		if p.ID != tc.want {
			t.Errorf("Match(%q,%q)=%q want %q", tc.id, tc.like, p.ID, tc.want)
		}
	}

	arch := reg.Match("", "arch", "")
	bin, args, reqRoot, ok := arch.ResolveCommand("pkg_install", map[string]string{"package": "firefox"})
	if !ok || bin != "pacman" || !reqRoot || len(args) != 3 || args[2] != "firefox" {
		t.Fatalf("unexpected Arch pkg_install template: ok=%v bin=%s args=%v root=%v", ok, bin, args, reqRoot)
	}
	if _, _, _, ok := arch.ResolveCommand("pkg_install", map[string]string{}); ok {
		t.Fatal("expected unresolved template placeholder to return ok=false")
	}

	// Custom user-supplied distro profile overrides/extends without core rewrite.
	extra := t.TempDir()
	custom := `{"id":"alpine","display_name":"Alpine Linux","match_ids":["alpine"],"package_manager":"apk","init_system":"openrc","commands":{"pkg_install":{"bin":"apk","args":["add","{{package}}"],"requires_root":true}}}`
	if err := os.WriteFile(filepath.Join(extra, "alpine.json"), []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	reg2, err := LoadRegistry(extra)
	if err != nil {
		t.Fatal(err)
	}
	if p := reg2.Match("", "alpine", ""); p.ID != "alpine" || p.PackageManager != "apk" {
		t.Fatalf("expected custom alpine profile, got %+v", p)
	}
}

func TestResolveDriveHint(t *testing.T) {
	mounts := []MountInfo{
		{MountPoint: "/mnt/data", FSType: "ntfs3"},
	}
	res, cands, _ := ResolveDriveHint(mounts, "D", "/home/user")
	if res != "/mnt/data" || len(cands) != 1 {
		t.Fatalf("expected /mnt/data mapping, got res=%q cands=%v", res, cands)
	}
	res2, cands2, _ := ResolveDriveHint(nil, "D", "/home/user")
	if res2 != "" || len(cands2) != 1 || cands2[0] != "/home/user" {
		t.Fatalf("expected fallback hint to /home/user, got res=%q cands=%v", res2, cands2)
	}
}
