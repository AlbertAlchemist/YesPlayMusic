package pages

import (
	"log"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// organizer keeps how a plugin lists the library's playlists.
type organizer struct {
	view *ui.Signal[*model.PlaylistView] // nil without a plugin that does
	turn int                             // of the question whose answer counts
}

func newOrganizer() *organizer {
	return &organizer{view: ui.NewSignalFunc[*model.PlaylistView](nil, nil)}
}

// organizing is the plugin that lists the playlists, nil when there is none.
func (p *Pages) organizing() *plugin.Source {
	if p.Plugins == nil {
		return nil
	}
	p.Plugins.Watch()
	return p.Plugins.PlaylistOrganizer()
}

// follow asks the plugin again as the playlists, the plugin or the language
// change, while what calls it shows.
func (o *organizer) follow(p *Pages) {
	type question struct {
		by   *plugin.Source
		list []model.Playlist
	}
	ui.Effect(func() {
		q := question{p.organizing(), p.Playlists.List().Get()}
		if p.Settings != nil {
			p.Settings.Lang()
		}
		ui.Untrack(func() any { o.ask(p, q.by, q.list, "", ""); return nil })
	})
}

// ask has the plugin list the playlists, with what the user chose.
func (o *organizer) ask(p *Pages, by *plugin.Source, list []model.Playlist, sort, group string) {
	o.turn++
	turn := o.turn
	if by == nil {
		if o.view.Peek() != nil {
			o.view.Set(nil)
		}
		return
	}
	source := p.Content.Source()
	go func() {
		v, err := by.OrganizePlaylists(source, list, sort, group)
		if err != nil {
			log.Printf("plugin %s: organizePlaylists: %v", by.ID(), err)
		}
		p.Post(func() {
			if o.turn == turn {
				o.view.Set(v)
			}
		})
	}()
}

// again asks as before, with what the user chose now.
func (o *organizer) again(p *Pages, sort, group string) {
	o.ask(p, ui.Untrack(p.organizing), p.Playlists.List().Peek(), sort, group)
}

// playlistGroup is playlists under a title, or with none.
type playlistGroup struct {
	title string
	list  []model.Playlist
}

// inSections puts playlists in the sections of v, in its order. Those it does
// not name, such as one just made, come last. Without v they stay as they are.
func inSections(list []model.Playlist, v *model.PlaylistView) []playlistGroup {
	if v == nil || len(v.Sections) == 0 {
		return []playlistGroup{{list: list}}
	}
	left := make(map[string]model.Playlist, len(list))
	for _, pl := range list {
		left[pl.ID] = pl
	}
	var out []playlistGroup
	at := func(title string) *playlistGroup {
		i := slices.IndexFunc(out, func(g playlistGroup) bool { return g.title == title })
		if i < 0 {
			i = len(out)
			out = append(out, playlistGroup{title: title})
		}
		return &out[i]
	}
	for _, sec := range v.Sections {
		for _, id := range sec.IDs {
			if pl, ok := left[id]; ok {
				g := at(sec.Title)
				g.list = append(g.list, pl)
				delete(left, id)
			}
		}
	}
	for _, pl := range list {
		if _, ok := left[pl.ID]; ok {
			g := at(v.Sections[len(v.Sections)-1].Title)
			g.list = append(g.list, pl)
		}
	}
	return out
}

func groupTitled(groups []playlistGroup, title string) []model.Playlist {
	for _, g := range groups {
		if g.title == title {
			return g.list
		}
	}
	return nil
}

// moveToGroup puts a playlist in a group of the plugin's, or with "" in none.
func (p *Pages) moveToGroup(pl model.Playlist, group string) {
	by := ui.Untrack(p.organizing)
	if by == nil {
		return
	}
	go func() {
		err := by.SetPlaylistGroup(pl.Source, pl.ID, group)
		p.Post(func() {
			if err != nil {
				p.Notify(l10n.Why(err, l10n.ToastActionFailed(l10n.MenuMoveToGroup())))
				return
			}
			p.library.organizer.again(p, "", "")
		})
	}()
}

// groupEntries reads the groups to put a playlist of the library in, nil when
// it has none to go in.
func (p *Pages) groupEntries(pl model.Playlist) func(func([]menuEntry, error)) {
	by := ui.Untrack(p.organizing)
	if by == nil || !by.Can(plugin.OpPlaylistGroups) || !by.Can(plugin.OpSetPlaylistGroup) ||
		!slices.ContainsFunc(p.Playlists.List().Peek(), func(x model.Playlist) bool { return x.ID == pl.ID && x.Source == pl.Source }) {
		return nil
	}
	return func(done func([]menuEntry, error)) {
		go func() {
			names, in, err := by.PlaylistGroups(pl.Source, pl.ID)
			p.Post(func() {
				if err != nil {
					done(nil, err)
					return
				}
				var out []menuEntry
				for _, name := range names {
					out = append(out, menuEntry{icon: "folder", label: name, checked: name == in, do: func() { p.moveToGroup(pl, name) }})
				}
				out = append(out, menuEntry{icon: "plus", label: l10n.PlaylistNewGroup(), do: func() { p.asks.group(pl) }})
				if in != "" {
					out = append(out, menuEntry{icon: "close", label: l10n.MenuLeaveGroup(), do: func() { p.moveToGroup(pl, "") }})
				}
				done(out, nil)
			})
		}()
	}
}

// playlistBar is what is over the library's playlists: a button to make one,
// and the ways to list them. It is not there with neither.
func (l *Library) playlistBar(source string) {
	creates := func() bool {
		return remoteSource(source) && l.Content != nil && l.Content.SourceCan(source, "createPlaylist")
	}
	organized := func() bool { return l.organizer.view.Get() != nil }
	ui.Show(func() bool { return creates() || organized() }, func() {
		ui.Row().Style(s.Height(48), s.NoShrink(true), s.Padding(8, 40, 0), s.Gap(8), s.Align(s.Center)).Children(func() {
			if creates() {
				widget.SoftPill("plus", l10n.MenuCreatePlaylist(), func() { l.newList.askEmpty(source) })
			}
			ui.Spacer()
			ui.Show(organized, func() {
				l.playlistPick(l10n.PlaylistSortBy(), func(v *model.PlaylistView) ([]model.PlaylistChoice, string) { return v.Sorts, v.Sort },
					func(id string) { l.organizer.again(l.Pages, id, "") })
				l.playlistPick(l10n.PlaylistGroupBy(), func(v *model.PlaylistView) ([]model.PlaylistChoice, string) { return v.Groupings, v.Grouping },
					func(id string) { l.organizer.again(l.Pages, "", id) })
			})
		})
	})
}

// playlistPick is a dropdown of ways to list playlists.
func (l *Library) playlistPick(label string, of func(*model.PlaylistView) ([]model.PlaylistChoice, string), choose func(id string)) {
	now := func() ([]model.PlaylistChoice, string) {
		if v := l.organizer.view.Get(); v != nil {
			return of(v)
		}
		return nil, ""
	}
	pick(label, func() string {
		all, id := now()
		for _, c := range all {
			if c.ID == id {
				return c.Label
			}
		}
		return ""
	}, func() []widget.Option {
		all, id := now()
		out := make([]widget.Option, len(all))
		for i, c := range all {
			out[i] = widget.Option{Label: c.Label, Chosen: c.ID == id, Choose: func() { choose(c.ID) }}
		}
		return out
	})
}
