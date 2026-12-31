// Orders the library's playlists and puts them in groups. What the user chose
// and the groups they made stay in this plugin's own storage: nothing is sent
// anywhere, and the playlists of the music source are not changed.

const SORTS = [
  { id: "default", label: "默认顺序" },
  { id: "newest", label: "最近创建", dated: true },
  { id: "oldest", label: "最早创建", dated: true },
  { id: "name", label: "名称 A-Z" },
  { id: "count", label: "歌曲最多" },
];
const GROUPINGS = [
  { id: "none", label: "不分组" },
  { id: "theme", label: "按主题" },
  { id: "year", label: "按创建年份", dated: true },
];

const seen = new Map(); // source → ids of the playlists it has now

const compare = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
const known = (list, id) => (list.some((x) => x.id === id) ? id : list[0].id);
const options = (list, dated) => list.filter((x) => dated || !x.dated).map((x) => ({ id: x.id, label: host.t(x.label) }));

// groupsOf are the groups the user put a source's playlists in, by id.
function groupsOf(source) {
  const all = host.storage.get("groups");
  return Object.assign(Object.create(null), all && all[source]);
}

function saveGroups(source, groups) {
  host.storage.set("groups", { ...(host.storage.get("groups") || {}), [source]: { ...groups } });
}

const byTime = (newest) => (a, b) => {
  // Those whose time is unknown come last either way.
  if (!a.created || !b.created) return (a.created ? 0 : 1) - (b.created ? 0 : 1);
  const d = Date.parse(a.created) - Date.parse(b.created);
  return newest ? -d : d;
};

function sorted(playlists, sort) {
  const by = {
    newest: byTime(true),
    oldest: byTime(false),
    name: (a, b) => compare(a.sortName, b.sortName),
    count: (a, b) => (b.trackCount || 0) - (a.trackCount || 0),
  }[sort];
  return by ? [...playlists].sort(by) : playlists;
}

function sectionsOf(source, playlists, sort, group) {
  if (group === "none") return [{ title: "", ids: playlists.map((p) => p.id) }];
  const own = groupsOf(source);
  const rest = host.t(group === "year" ? "创建时间未知" : "未分组");
  const sections = new Map();
  for (const p of playlists) {
    // The user's own group goes before the theme the source gives.
    const title = (group === "year" ? (p.created || "").slice(0, 4) : own[p.id] || (p.themes || [])[0]) || rest;
    if (!sections.has(title)) sections.set(title, { title, sortTitle: title.toLowerCase(), ids: [] });
    sections.get(title).ids.push(p.id);
  }
  const years = group === "year" && sort !== "oldest" ? -1 : 1;
  return [...sections.values()]
    .sort((a, b) => (a.title === rest) - (b.title === rest) || years * compare(a.sortTitle, b.sortTitle))
    .map(({ title, ids }) => ({ title, ids }));
}

// The app calls this to show the library's playlists. sort and group are what
// the user just chose, or left out to use what was chosen last.
export function organizePlaylists({ source, playlists, sort, group }) {
  seen.set(source, new Set(playlists.map((p) => p.id)));
  if (sort) host.storage.set("sort", known(SORTS, sort));
  if (group) host.storage.set("group", known(GROUPINGS, group));
  const dated = playlists.some((p) => p.created);
  const usable = (list, id) => known(list.filter((x) => dated || !x.dated), id);
  const now = { sort: usable(SORTS, host.storage.get("sort")), group: usable(GROUPINGS, host.storage.get("group")) };
  return {
    sorts: options(SORTS, dated),
    groupings: options(GROUPINGS, dated),
    ...now,
    sections: sectionsOf(source, sorted(playlists, now.sort), now.sort, now.group),
  };
}

// The groups there are to put a playlist in, and the one it is in.
export function playlistGroups({ source, id }) {
  const own = groupsOf(source);
  const here = seen.get(source);
  // A group whose playlists are all gone is gone too.
  const names = Object.keys(own).filter((x) => !here || here.has(x)).map((x) => own[x]);
  return { groups: [...new Set(names)].sort((a, b) => compare(a.toLowerCase(), b.toLowerCase())), group: own[id] || "" };
}

export function setPlaylistGroup({ source, id, group }) {
  const own = groupsOf(source);
  const name = (group || "").trim();
  if (name) own[id] = name;
  else delete own[id];
  saveGroups(source, own);
  // Groups show from then on, for the user to see where it went.
  if (name && known(GROUPINGS, host.storage.get("group")) === "none") host.storage.set("group", "theme");
}
