package main

import "testing"

func TestCheckRiotURL(t *testing.T) {
	ok := []string{"https://europe.api.riotgames.com/riot/account/v1/accounts/by-puuid/x", "https://euw1.api.riotgames.com/lol/league/v4/entries/by-puuid/x"}
	bad := []string{"https://example.com/?riotgames.com", "https://riotgames.com.evil.net/x", "http://euw1.api.riotgames.com/x", "https://evilriotgames.com/x", "https://u@euw1.api.riotgames.com/", "https://euw1.api.riotgames.com:8443/", ""}
	for _, u := range ok {
		if checkRiotURL(u) != nil {
			t.Error("rejected", u)
		}
	}
	for _, u := range bad {
		if checkRiotURL(u) == nil {
			t.Error("accepted", u)
		}
	}
}
