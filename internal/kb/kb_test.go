package kb

import "testing"

func TestEmbeddedKnowledgeBaseAndMatching(t *testing.T) {
	store, err := Load()
	if err != nil {
		t.Fatalf("failed to load embedded KB: %v", err)
	}
	if len(store.Actions) < 10 || len(store.Errors) < 8 {
		t.Fatalf("unexpectedly small KB: actions=%d errors=%d", len(store.Actions), len(store.Errors))
	}

	if _, ok := store.GetAction("pkg.install"); !ok {
		t.Fatal("expected pkg.install action in KB")
	}

	matches := store.MatchError("error: unable to lock database /var/lib/pacman/db.lck", "arch")
	if len(matches) == 0 || matches[0].ID != "err_pacman_lock" {
		t.Fatalf("expected err_pacman_lock top match for Arch, got %+v", matches)
	}

	res := store.Search("وای‌فای")
	errs, _ := res["errors"].([]ErrorSignature)
	if len(errs) == 0 {
		t.Fatal("expected Persian KB search hit for وای‌فای")
	}
}
