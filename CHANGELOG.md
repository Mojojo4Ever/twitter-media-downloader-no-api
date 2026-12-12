# Changelog

## v1.16.0

First release of this fork.

### Fixed
- Retweet videos were downloaded twice. Retweet media is now saved once, with the `RE-` prefix.
- `-U` (update) skipped nothing for retweets, and made a request before checking the file.
- An interrupted or failed download left a partial file that `-U` then treated as finished. Downloads now go to a `.part` file renamed only when complete, and failures are reported.
- Entering bad cookies could overwrite a working saved login.
- With `-p`, downloads had no timeouts.
- One error stopped the whole run while downloads were still in progress.
- File names from `-f` could contain characters Windows refuses, or be too long.
- `-s` accepted any value containing small, normal or large; `-V` exited with an error status.

### Changed
- The saved login moved from `twmd_cookies.json` in the current folder to `%AppData%\twmd\cookies.json` (`~/.config/twmd/cookies.json` on Linux), readable by your user only. An old file is moved there on the next successful login.
- `-t` honours `-i` and `-v`; with neither it still downloads everything.
- At most 4 downloads run at once, with retries when X is busy. Change it with `-j`.
- Each run ends with a summary and exits with status 1 if anything failed.

### Added
- GIFs are downloaded as `.mp4` with the videos.
- `-j, --jobs` sets the number of parallel downloads.

### Removed
- The unmaintained GUI.
