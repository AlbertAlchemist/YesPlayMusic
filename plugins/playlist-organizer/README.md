# 歌单整理 / Playlist organizer

给音乐库的歌单排序和分组。分组只保存在本机，不会改动音乐平台上的歌单。

- 排序：默认顺序、最近创建、最早创建、名称 A-Z、歌曲最多
- 分组：按主题（自己建的分组优先，其次是音乐源给的标签）、按创建年份
- 右键歌单 →「移到分组」可以新建、更换或移出分组

需要支持 `organizePlaylists` 的应用版本（本仓库的 `mygo/`）。创建时间和标签由音乐源插件通过 `created` 和 `themes` 提供；没有时，相关选项不会出现。

安装：设置 → 插件 → 安装插件，粘贴 `https://github.com/AlbertAlchemist/YesPlayMusic/tree/main/plugins/playlist-organizer`。

---

Orders and groups the library's playlists. Groups are kept on this computer; playlists on the music service are not changed. It needs an app that calls `organizePlaylists` (the one in `mygo/` of this repository), and a music source that gives `created` and `themes` for the options that use them.
