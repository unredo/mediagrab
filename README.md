# Media Grab
This is a small, fun project designed to replace VLC as a media stream downloader. VLC can download your media streams for offline use (e.g., train rides). In simple cases, however, this can be a bit cumbersome.

This software downloads and merges stream files referenced via a hosted [Extended M3U](https://en.wikipedia.org/wiki/M3U) file. It can also follow the first reference to a second M3U file and download the media files referenced from there.

```diagram
+------+    +-----+        +------+    +------+    +-----+
| .m3u | -> | .ts |        | .m3u | -> | .m3u | -> | .ts |
+------+    +-----+        +------+    +------+    +-----+
    |       +-----+                        |       +-----+
    +---->  | .ts |                        +-----> | .ts |
            +-----+                                +-----+
```

## Howto
- build the program 
- run it and provide a URL which points to a media stream file
- e.g. `./grab -u http://my.media-server.org/files/23/index.m3u8`
- the tool will download the referenced media stream files and concatenate them
- name of the final ouput can be changed (`-o somename.ts`)
- view the help text like so `./grab -h`

## Folders
- `internal`
  - files: code to handle file operations
  - network: code to fetch data
  - logging: logging related functions 
  - mediahelp: M3U file handling functions
  - urlhelp: URL checking & creating functions 
- `test`
  - create some test data: `go run helper.go`
  - `index.m3u` file references the `nextindex.m3u` file
  - `nextindex.m3u` references the stream files
  - serve to test the program (e.g. with python http.server)
  - get the files: `go run main.go -u localhost:8000/index.m3u`

## Note
Do not use this software to infringe on copyrights. This software is for educational and testing purposes only.
