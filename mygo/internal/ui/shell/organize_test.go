package shell_test

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
)

const listed = `
const lists = [
  { id: "p1", name: "老歌单", mine: true, trackCount: 3, created: "2015-06-01T12:00:00Z" },
  { id: "p2", name: "Beta", mine: true, trackCount: 8, created: "2024-06-01T12:00:00Z", themes: ["学习"] },
  { id: "p3", name: "Alpha", trackCount: 5, owner: "别人", saved: true, created: "2026-06-01T12:00:00Z" },
];
export const search = () => ({ tracks: [] });
export const playlists = () => lists;
export const playlist = ({ id }) => ({ ...lists.find((x) => x.id === id), tracks: [] });
export function createPlaylist({ name }) {
  const made = { id: "n" + lists.length, name, mine: true, trackCount: 0, created: "2026-12-31T12:00:00Z" };
  lists.push(made);
  return made;
}
`

// organized opens the playlists of a source, with the plugin that organizes
// them if with is on.
func organized(t *testing.T, with bool) *window {
	t.Helper()
	w := withSource(t, listed)
	if with {
		from := filepath.Join("..", "..", "..", "..", "plugins", "playlist-organizer")
		dir := filepath.Join(w.plugins.PluginsDir(), "organizer")
		if err := os.CopyFS(dir, os.DirFS(from)); err != nil {
			t.Fatal(err)
		}
		// The window of the tests is of an app older than the plugin asks for.
		manifest := filepath.Join(dir, "plugin.json")
		b, err := os.ReadFile(manifest)
		if err == nil {
			err = os.WriteFile(manifest, bytes.Replace(b, []byte(`"minAppVersion": "3.2.0"`), []byte(`"minAppVersion": "3.0.0"`), 1), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
		w.plugins.Load()
		w.until(func() bool { return w.plugins.PlaylistOrganizer() != nil })
	}
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library, Tab: navigation.Playlists})
	w.waitFor("Beta")
	w.step(time.Second)
	return w
}

// inOrder are those of texts that show, as they come in the window.
func (w *window) inOrder(texts ...string) []string {
	var out []string
	for _, x := range w.Texts() {
		// A card's name is there twice: as its label, and as its text.
		if slices.Contains(texts, x) && (len(out) == 0 || out[len(out)-1] != x) {
			out = append(out, x)
		}
	}
	return out
}

func (w *window) shoot(name string) {
	dir := os.Getenv("YPM_SHOTS")
	if dir == "" {
		return
	}
	w.wait(time.Second)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		w.t.Fatal(err)
	}
	if err := errors.Join(png.Encode(f, w.Image()), f.Close()); err != nil {
		w.t.Fatal(err)
	}
}

func TestAPluginOrganizesThePlaylists(t *testing.T) {
	w := organized(t, true)
	w.waitFor("默认顺序")
	shows := func(want ...string) {
		t.Helper()
		w.until(func() bool {
			return slices.Equal(w.inOrder("老歌单", "Beta", "Alpha", "跑步", "学习", "未分组", "2026", "2024", "2015"), want)
		})
	}
	shows("老歌单", "Beta", "Alpha")
	w.click("歌单排序")
	w.click("最近创建")
	shows("Alpha", "Beta", "老歌单")
	w.click("歌单分组")
	w.click("按创建年份")
	shows("2026", "Alpha", "2024", "Beta", "2015", "老歌单")
	w.click("歌单分组")
	w.click("不分组")
	shows("Alpha", "Beta", "老歌单")

	// A group made for one shows at once, with the theme the source gives.
	w.rightClick("老歌单")
	w.click("移到分组")
	w.waitFor("新建分组")
	w.click("新建分组")
	w.Type("跑步")
	w.click("确定")
	shows("学习", "Beta", "跑步", "老歌单", "未分组", "Alpha")
	w.shoot("groups")
	w.rightClick("老歌单")
	w.click("移到分组")
	w.waitFor("移出分组")
	w.shoot("menu")
	w.click("移出分组")
	shows("学习", "Beta", "未分组", "Alpha", "老歌单")

	// Without the plugin they are as the source has them.
	w.plugins.SetEnabled(w.plugins.PlaylistOrganizer().ID(), false)
	w.until(func() bool { return !w.HasText("最近创建") })
	shows("老歌单", "Beta", "Alpha")
}

func TestANewPlaylistIsMadeFromTheLibrary(t *testing.T) {
	w := organized(t, false)
	if w.HasText("默认顺序") {
		t.Error("an order to choose without a plugin that has one")
	}
	w.click("新建歌单")
	w.Type("今晚")
	w.click("确定")
	w.waitFor("今晚")
}
