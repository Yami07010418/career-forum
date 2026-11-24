package password

import "testing"

func TestBcryptRoundTrip(t *testing.T) {
	h, err := Hash("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if !IsBcrypt(h) {
		t.Fatalf("expected bcrypt hash, got %q", h)
	}
	if ok, up := Verify(h, "secret123"); !ok || up {
		t.Fatalf("correct password: ok=%v needUpgrade=%v", ok, up)
	}
	if ok, _ := Verify(h, "wrong"); ok {
		t.Fatal("wrong password accepted")
	}
	h2, _ := Hash("secret123")
	if h == h2 {
		t.Fatal("same password produced identical hashes; salt missing")
	}
}

func TestLegacyVerifyAndUpgrade(t *testing.T) {
	stored := legacyHash("abc123")
	if ok, up := Verify(stored, "abc123"); !ok || !up {
		t.Fatalf("legacy password: ok=%v needUpgrade=%v", ok, up)
	}
	if ok, _ := Verify(stored, "abc124"); ok {
		t.Fatal("wrong legacy password accepted")
	}
}

func TestRecoverLegacy(t *testing.T) {
	plain, ok := RecoverLegacy(legacyHash("hello!"))
	if !ok || plain != "hello!" {
		t.Fatalf("recover: ok=%v plain=%q", ok, plain)
	}
	h, _ := Hash("hello!")
	if _, ok := RecoverLegacy(h); ok {
		t.Fatal("bcrypt hash must not be recoverable")
	}
}
