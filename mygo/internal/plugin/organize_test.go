package plugin

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func year(y int) time.Time { return time.Date(y, 6, 1, 12, 0, 0, 0, time.UTC) }

// sections writes how a plugin lists playlists as "title:ids", in its order.
func sections(v *model.PlaylistView) string {
	var out []string
	for _, x := range v.Sections {
		out = append(out, x.Title+":"+strings.Join(x.IDs, ""))
	}
	return strings.Join(out, " ")
}

func startOrganizer(t *testing.T, data string) *Source {
	t.Helper()
	s, err := StartSource(filepath.Join("..", "..", "..", "plugins", "playlist-organizer"), SourceOptions{DataRoot: data, Language: "zh-CN"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestThePlaylistOrganizer(t *testing.T) {
	list := []model.Playlist{
		{ID: "1", Name: "喜欢", Count: 9, Created: year(2015)},
		{ID: "2", Name: "Beta", Count: 30, Created: year(2024), Themes: []string{"学习", "轻音乐"}},
		{ID: "3", Name: "安静", Count: 30},
		{ID: "4", Name: "Alpha", Count: 2, Created: year(2026), Themes: []string{"学习"}},
	}
	data := t.TempDir()
	s := startOrganizer(t, data)
	want := func(sort, group, want string) {
		t.Helper()
		v, err := s.OrganizePlaylists("src", list, sort, group)
		if err != nil {
			t.Fatal(err)
		}
		if got := sections(v); got != want {
			t.Errorf("%q %q: %q, want %q", sort, group, got, want)
		}
	}
	want("", "", ":1234")
	// Those of an unknown time come last either way.
	want("newest", "", ":4213")
	want("oldest", "", ":1243")
	want("name", "", ":4321") // by pinyin: Alpha, anjing, Beta, xihuan
	want("count", "", ":2314")
	want("default", "theme", "学习:24 未分组:13")
	want("", "year", "2026:4 2024:2 2015:1 创建时间未知:3")
	want("oldest", "", "2015:1 2024:2 2026:4 创建时间未知:3")

	// A playlist put in a group shows there, before its theme.
	want("default", "none", ":1234")
	for _, id := range []string{"1", "4"} {
		if err := s.SetPlaylistGroup("src", id, " 跑步 "); err != nil {
			t.Fatal(err)
		}
	}
	want("", "", "学习:2 跑步:14 未分组:3")
	if groups, in, err := s.PlaylistGroups("src", "4"); err != nil || in != "跑步" || !slices.Equal(groups, []string{"跑步"}) {
		t.Errorf("groups %q, in %q, %v", groups, in, err)
	}
	if groups, in, _ := s.PlaylistGroups("other", "4"); in != "" || len(groups) != 0 {
		t.Errorf("another source has the group: %q %q", groups, in)
	}
	// It is all there after a restart.
	s.Close()
	s = startOrganizer(t, data)
	want("", "", "学习:2 跑步:14 未分组:3")
	if err := s.SetPlaylistGroup("src", "4", ""); err != nil {
		t.Fatal(err)
	}
	want("", "", "学习:24 跑步:1 未分组:3")

	// A source that gives no times has nothing to choose by them.
	v, err := s.OrganizePlaylists("src", []model.Playlist{{ID: "9", Name: "x"}}, "newest", "year")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Sorts) != 3 || len(v.Groupings) != 2 || v.Sort != "default" || v.Grouping != "none" || sections(v) != ":9" {
		t.Errorf("without times: %+v", v)
	}
}

// The fork is a source of its own: with the id of the one it came from, an
// update of that would take its place.
func TestTheNeteaseForkIsItsOwnSource(t *testing.T) {
	s, err := StartSource(filepath.Join("..", "..", "..", "plugins", "netease"), SourceOptions{DataRoot: t.TempDir(), Language: "zh-CN", AppVersion: "3.2.0"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if s.ID() != "albertalchemist.netease" {
		t.Errorf("id %q", s.ID())
	}
	for _, op := range []Op{OpPlaylists, OpCreatePlaylist, OpRenamePlaylist, OpDeletePlaylist, OpStream, OpSignIn} {
		if !s.Can(op) {
			t.Errorf("it can't %s", op)
		}
	}
}
