package version

import "testing"

func TestMeta(t *testing.T) {
	if Creator != "@qyyur" {
		t.Fatal(Creator)
	}
	if Slogan == "" || Repo == "" {
		t.Fatal("empty meta")
	}
}
