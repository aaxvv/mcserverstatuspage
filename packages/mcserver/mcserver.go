package mcserver

import (
	"slices"

	"github.com/dreamscached/minequery/v2"
)

type PlayerList struct {
	Count     int
	MaxCount  int
	Usernames []string
}

// https://minecraft.wiki/w/Minecraft_Wiki:Projects/wiki.vg_merge/Server_List_Ping
func ServerListPing(serverHost string, minecraftPort int) (PlayerList, error) {
	status, err := minequery.Ping17(serverHost, minecraftPort)
	if err != nil {
		return PlayerList{}, err
	}

	names := make([]string, 0, len(status.SamplePlayers))
	for _, player := range status.SamplePlayers {
		names = append(names, player.Nickname)
	}

	slices.Sort(names)

	return PlayerList{
		Count:     status.OnlinePlayers,
		MaxCount:  status.MaxPlayers,
		Usernames: names,
	}, nil
}
