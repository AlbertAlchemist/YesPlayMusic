package plugin

import (
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// OrganizePlaylists has a plugin list the playlists of source, which may be
// another plugin. sort and group are the IDs of what the user just chose, ""
// for the plugin to go on as before.
func (s *Source) OrganizePlaylists(source string, list []model.Playlist, sort, group string) (*model.PlaylistView, error) {
	playlists := make([]any, len(list))
	for i, pl := range list {
		p := obj{"id": pl.ID, "name": pl.Name, "sortName": model.SortKey(pl.Name), "owner": pl.Owner,
			"trackCount": pl.Count, "plays": pl.Plays, "mine": pl.Mine, "saved": pl.Saved, "fixed": pl.Fixed}
		if !pl.Created.IsZero() {
			p["created"] = pl.Created.Local().Format(time.RFC3339) // the year in it is the user's
		}
		if len(pl.Themes) > 0 {
			p["themes"] = pl.Themes
		}
		playlists[i] = p
	}
	args := obj{"source": source, "playlists": playlists}
	if sort != "" {
		args["sort"] = sort
	}
	if group != "" {
		args["group"] = group
	}
	j, err := s.object(OpOrganizePlaylists, args)
	if err != nil {
		return nil, err
	}
	v := &model.PlaylistView{Sorts: playlistChoices(j["sorts"]), Groupings: playlistChoices(j["groupings"]),
		Sort: str(j["sort"]), Grouping: str(j["group"])}
	for _, x := range objs(j["sections"]) {
		v.Sections = append(v.Sections, model.PlaylistSection{Title: str(x["title"]), IDs: textsOf(x["ids"])})
	}
	return v, nil
}

func playlistChoices(v any) []model.PlaylistChoice {
	var out []model.PlaylistChoice
	for _, x := range objs(v) {
		if id, label := str(x["id"]), str(x["label"]); id != "" && label != "" {
			out = append(out, model.PlaylistChoice{ID: id, Label: label})
		}
	}
	return out
}

// PlaylistGroups are the groups a playlist of source can go in, and the one it
// is in, "" for none.
func (s *Source) PlaylistGroups(source, id string) (groups []string, in string, err error) {
	j, err := s.object(OpPlaylistGroups, obj{"source": source, "id": id})
	if err != nil {
		return nil, "", err
	}
	return textsOf(j["groups"]), str(j["group"]), nil
}

// SetPlaylistGroup puts a playlist of source in a group, or with "" in none.
func (s *Source) SetPlaylistGroup(source, id, group string) error {
	_, err := s.call(OpSetPlaylistGroup, obj{"source": source, "id": id, "group": group})
	return err
}
