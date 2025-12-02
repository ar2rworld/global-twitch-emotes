package globaltwitchemotes_test

import (
	"testing"

	globaltwitchemotes "github.com/ar2rworld/global-twitch-emotes"
)

func TestIsEmote(t *testing.T) {
	PogChamp := "PogChamp"
	isEmote := globaltwitchemotes.IsEmote(PogChamp)
	if !isEmote {
		t.Fatalf("Expected true on %s emote but got: %t", PogChamp, isEmote)
	}

	pogchamp := "pogchamp"
	isSlowerCasedEmote := globaltwitchemotes.IsEmote(pogchamp)
	if !isSlowerCasedEmote {
		t.Fatalf("Expected true on %s emote but got: %t", pogchamp, isSlowerCasedEmote)
	}
}
