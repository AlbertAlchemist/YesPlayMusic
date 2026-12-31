package pages

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const playlistCardHeight = 314

// playPlaylist plays a playlist from its first song, once its songs are read.
func (p *Pages) playPlaylist(source, id string, shuffled bool) {
	if source == "" {
		source = p.Content.Source()
	}
	stays := p.Playback.Staying()
	p.Playlists.Fetch(source, id, func(d *model.PlaylistDetail, err error) {
		if !stays() {
			return
		}
		if err != nil {
			p.Notify(l10n.Why(err, l10n.ToastPlayPlaylistFailed()))
			return
		}
		tracks := make([]*model.Track, len(d.Rows))
		for i, r := range d.Rows {
			tracks[i] = r.Track
		}
		songs := playback.Songs{Tracks: tracks, Origin: model.Origin{Kind: model.FromPlaylist, Name: d.Name, Source: source, ID: id}}
		if shuffled {
			p.Playback.PlayShuffled(songs)
		} else {
			p.Playback.PlayInOrder(songs)
		}
	})
}

// playlistMeta is what a card says under a playlist's name.
func playlistMeta(pl model.Playlist) string {
	switch {
	case pl.Mine && pl.Count > 0:
		return l10n.TrackCountShort(pl.Count)
	case pl.Mine:
		return l10n.LibraryCreatedByMe()
	case pl.Owner == "":
		return l10n.LibraryCollected()
	}
	return pl.Owner
}

// onlineMeta is what a card of an online page says under a playlist's name:
// its subtitle, else its owner or its songs, which first as Flutter has it
// in that place.
func onlineMeta(pl *model.Playlist, ownerFirst bool) string {
	count := ""
	if pl.Count > 0 {
		count = l10n.TrackCountShort(pl.Count)
	}
	switch {
	case pl.Subtitle != "":
		return pl.Subtitle
	case ownerFirst && pl.Owner != "":
		return pl.Owner
	case count != "":
		return count
	}
	return pl.Owner
}

// playlistGrid is the user's playlists, four in a row, as the plugin that
// organizes them has them.
func (l *Library) playlistGrid(source string) {
	l.organizer.follow(l.Pages)
	groups := ui.NewMemoFunc(func() []playlistGroup {
		tab := l.playlistTab.Get()
		var out []model.Playlist
		for _, pl := range l.Playlists.List().Get() {
			if tab == 0 || (tab == 1) == pl.Mine {
				out = append(out, pl)
			}
		}
		return inSections(out, l.organizer.view.Get())
	}, nil)
	l.playlistBar(source)
	type look struct {
		tab         int
		sort, group string
	}
	ui.DynamicOn(func() look {
		at := look{tab: l.playlistTab.Get()}
		if v := l.organizer.view.Get(); v != nil {
			at.sort, at.group = v.Sort, v.Grouping
		}
		return at
	}, func(at look) {
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			scroll := l.scrolls.at("library/" + source + "/playlists/" + string(rune('0'+at.tab)) + "/" + at.sort + "/" + at.group)
			grid := ui.ScrollView().TrackScroll(scroll).Scrollbars(false)
			width := grid.Size()
			card := func() float32 { return float32(math.Floor(float64((laidWidth(width) - 80 - 3*16) / 4))) }
			grid.Style(s.Size(s.Fill)).Children(func() {
				ui.Column().Style(s.Padding(20, 40, 120), s.Gap(28)).Children(func() {
					ui.For(groups.Get, func(g playlistGroup) string { return g.title }, func(g playlistGroup) {
						l.playlistSection(g.title, func() []model.Playlist { return groupTitled(groups.Get(), g.title) }, card)
					})
				})
			})
			edgeFade(scroll)
		})
	})
}

// playlistSection is a group of playlists under its title, or without one
// when they are not grouped.
func (l *Library) playlistSection(title string, shown func() []model.Playlist, card func() float32) {
	ui.Column().Style(s.Gap(14)).Children(func() {
		if title != "" {
			ui.Row().Style(s.Gap(8), s.Align(s.End)).Children(func() {
				ui.Text(title).Style(theme.Text(18, 700, theme.Semi), s.TextColor(theme.Ink), s.SingleLine(true), s.MinWidth(0))
				ui.Text(func() string { return strconv.Itoa(len(shown())) }).
					Style(theme.Text(12, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint), s.NoShrink(true), s.MarginBottom(2))
			})
		}
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
			// A playlist renamed is made again, with its new name.
			ui.For(shown, func(pl model.Playlist) string { return pl.ID + "\x00" + pl.Name }, func(pl model.Playlist) {
				l.playlistCard(pl, card)
			})
		})
	})
}

// noPicture fills what it is in, for a playlist or an artist without a picture.
func noPicture(icon int) {
	ui.Row().Style(s.Size(s.Fill), s.Background(s.RGBA(255, 255, 255, 0.08)), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() { ui.Icon(assets.Icon("music", 24)).Style(s.Size(float32(icon)), s.TextColor(theme.Faint)) })
}

func (l *Library) playlistCard(pl model.Playlist, width func() float32) {
	l.collectionCard(pl.Name, pl.Cover, func() string { return playlistMeta(pl) }, false, width,
		func() { l.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: pl.Source}) },
		func() { l.playPlaylist(pl.Source, pl.ID, false) },
		func() menu { return l.remotePlaylistMenu(pl, playlistMeta(pl)) })
}

// collectionCard is a playlist's card, or one like it. oneLine keeps a
// long subtitle, such as a folder's path, on one line.
func (l *Library) collectionCard(name, cover string, subtitle func() string, oneLine bool, width func() float32, open, play func(), menu func() menu) {
	colors := func() paletteColors { return colorsOf(l.Palettes.Of(cover)) }
	card := ui.ButtonBase().Label(name).OnClick(open).Group()
	widget.ComeIn(card, 0)
	held := l.contextMenu(card, menu)
	lifted := s.Of(s.Y(-6), s.Shadow(s.BoxShadow{Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.6)}))
	card.Style(
		s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Width(width), s.Height(playlistCardHeight), s.Padding(8), s.Radius(24),
		s.Background(func() s.Color { return colors().card }),
		ui.Animate(&ui.Transition{Pose: true, Shadow: true, Animation: theme.Curve(240*time.Millisecond, theme.EaseOutCubic)}),
		s.Hover(lifted), s.When(held, lifted),
	).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(206), s.Radius(18), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(
				s.Size(s.Fill), s.Scale(1), s.GroupHover(s.Scale(1.04)), s.When(held, s.Scale(1.04)),
				ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(400*time.Millisecond, theme.EaseOutCubic)}),
			).Children(func() {
				if cover == "" {
					noPicture(48)
					return
				}
				widget.Card(l.Artwork, cover, func() float32 { return max(width(), 206) }, func() float32 { return 0 })
			})
		})
		ui.Row().Style(s.Grow(1), s.PaddingX(12), s.Align(s.Center), s.Gap(8)).Children(func() {
			fg := func() s.Color { return colors().onCard }
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
				ui.Text(name).Style(theme.Text(20, 800, theme.Semi), s.TextColor(fg))
				ui.Text(subtitle).Style(s.SingleLine(oneLine), theme.Text(12, 600, theme.Body), s.TextColor(func() s.Color { return fg().Alpha(0.7) }))
			})
			ui.DynamicOn(func() bool { return colors().dark }, func(dark bool) {
				back, ink := theme.White, theme.Ground
				if dark {
					back, ink = theme.Ground, theme.White
				}
				ui.ButtonBase().Label(l10n.ActionPlay()).OnClick(play).
					Group().Style(widget.Press(0.94), s.GroupHover(s.Scale(1.1))).Children(func() {
					ui.Row().Style(s.Size(44), s.Radius(22), s.Align(s.Center), s.Justify(s.Center), s.Background(back)).
						Children(func() { widget.Icon("play", 20, ink) })
				})
			})
		})
	})

}

// playlistAsks ask for a playlist's new name, and whether to delete it.
type playlistAsks struct {
	renaming, removal, grouping *ui.Signal[bool]
	of                          *ui.Signal[model.Playlist]
}

func (a *playlistAsks) rename(pl model.Playlist) { a.of.Set(pl); a.renaming.Set(true) }
func (a *playlistAsks) remove(pl model.Playlist) { a.of.Set(pl); a.removal.Set(true) }
func (a *playlistAsks) group(pl model.Playlist)  { a.of.Set(pl); a.grouping.Set(true) }

func newPlaylistAsks() *playlistAsks {
	return &playlistAsks{renaming: ui.NewSignal(false), removal: ui.NewSignal(false), grouping: ui.NewSignal(false), of: ui.NewSignalFunc(model.Playlist{}, nil)}
}

// playlistDialogs are the dialogs of playlistAsks.
func (p *Pages) playlistDialogs() {
	a := p.asks
	widget.Dialog(a.renaming, "edit", l10n.MenuRenamePlaylist(), func() widget.DialogAction {
		pl := ui.Untrack(a.of.Get)
		name := ui.NewSignal(pl.Name)
		done := func() {
			next := strings.TrimSpace(ui.Untrack(name.Get))
			if next == "" {
				return
			}
			a.renaming.Set(false)
			if next == pl.Name {
				return
			}
			p.Playlists.Rename(pl.Source, pl.ID, next, func(err error) {
				if err != nil {
					p.Notify(l10n.Why(err, l10n.RenamePlaylistFail()))
					return
				}
				p.Notify(l10n.PlaylistRenamed(next))
			})
		}
		widget.DialogField(name, l10n.PlaylistNameHint(), widget.NameLimit, done)
		return widget.DialogAction{Label: l10n.ActionConfirm(), Do: done, Ready: func() bool { return strings.TrimSpace(name.Get()) != "" }}
	})
	widget.Dialog(a.grouping, "folder", l10n.PlaylistNewGroup(), func() widget.DialogAction {
		pl := ui.Untrack(a.of.Get)
		name := ui.NewSignal("")
		done := func() {
			group := strings.TrimSpace(ui.Untrack(name.Get))
			if group == "" {
				return
			}
			a.grouping.Set(false)
			p.moveToGroup(pl, group)
		}
		widget.DialogField(name, l10n.PlaylistGroupNameHint(), widget.NameLimit, done)
		return widget.DialogAction{Label: l10n.ActionConfirm(), Do: done, Ready: func() bool { return strings.TrimSpace(name.Get()) != "" }}
	})
	ui.DynamicOn(func() string { return l10n.PlaylistDeleteTitle(a.of.Get().Name) }, func(title string) {
		widget.DangerDialog(a.removal, "trash", title, func() widget.DialogAction {
			widget.DialogMessage(l10n.PlaylistDeleteNote())
			return widget.DialogAction{Label: l10n.MenuDeletePlaylist(), Do: func() {
				a.removal.Set(false)
				pl := ui.Untrack(a.of.Get)
				p.Playlists.Delete(pl.Source, pl.ID, func(err error) {
					if err != nil {
						p.Notify(l10n.Why(err, l10n.DeletePlaylistFail()))
						return
					}
					p.Notify(l10n.PlaylistDeleted(pl.Name))
					if r := p.Navigation.Route().Peek(); r.Page == navigation.Playlist && r.ID == pl.ID && (r.Source == "" || r.Source == pl.Source) {
						p.Navigation.Leave()
					}
				})
			}}
		})
	})
}
