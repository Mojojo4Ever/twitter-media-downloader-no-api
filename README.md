# twmd: CLI twitter media downloader (without api key)

This twitter downloader doesn't require Credentials or an api key. It's based on [twitter-scraper](https://github.com/jeffrey12cali/twitter-scraper).

### Note
For NSFW or private accounts, you will need to log in (-L). Username and password login isn't supported anymore. You'll have to log in with a browser and copy auth_token and ct0 cookies (right click => inspect => storage => cookies).
The login is saved to `%AppData%\twmd\cookies.json` on Windows (`~/.config/twmd/cookies.json` on Linux) so you will not have to enter these cookies every time. A `twmd_cookies.json` left in the current folder by older versions is moved there automatically. Keep this file private: it gives full access to your account.


## usage: 

```
Usage:
-h, --help                   Show this help
-u, --user=USERNAME          User you want to download
-t, --tweet=TWEET_ID         Single tweet to download
-n, --nbr=NBR                Number of tweets to download
-i, --img                    Download images only
-v, --video                  Download videos only (GIFs included)
-a, --all                    Download images and videos
-r, --retweet                Download retweet too
-z, --url                    Print media url without download it
-R, --retweet-only           Download only retweet
-M, --mediatweet-only        Download only media tweet
-s, --size=SIZE              Choose size between small|normal|large (default
                             large)
-U, --update                 Download missing tweet only
-o, --output=DIR             Output directory
-f, --file-format=FORMAT     Formatted name for the downloaded file, {DATE}
                             {USERNAME} {NAME} {TITLE} {ID}
-d, --date-format=FORMAT     Apply custom date format.
                             (https://go.dev/src/time/format.go)
-L, --login                  Login (needed for NSFW tweets)
-C, --cookies                Use cookies for authentication
-j, --jobs=N                 Number of parallel downloads (default 4)
-p, --proxy=PROXY            Use proxy (proto://ip:port)
-V, --version                Print version and exit
-B, --no-banner              Don't print banner
```

### Examples:

#### Download 300 tweets from @Spraytrains.

If the tweet doesn't contain a photo or video nothing will be downloaded but it will count towards the 300.

```sh
twmd -u Spraytrains -o ~/Downloads -a -n 300
```

Due to rate limits of twitter, it is possible to fetch at most 500–600 tweets.
To fetch as more tweets as possible, change the argument of `-n` to a bigger number, like 3000.

You can use `-r|--retweet` to download retweets as well, or `-R|--retweet-only` to download retweet only

`-U|--update` will only download missing media.

#### Download a single tweet:

```sh
twmd -t 156170319961391104
```

#### NSFW tweets

You'll need to login `-L|--login` for downloading nsfw tweets. Or you can provide cookies `-C|--cookies` to complete the login.


#### Using proxy

Both http and socks4/5 can be used:

```sh
twmd  --proxy socks5://127.0.0.1:9050 -t 156170319961391104
```

### Installation:

Prebuilt binaries for Windows, Linux, macOS and Android are on the [releases page](https://github.com/Mojojo4Ever/twitter-media-downloader-no-api/releases/latest).


#### Cli:

```sh
git clone https://github.com/Mojojo4Ever/twitter-media-downloader-no-api.git
cd twitter-media-downloader-no-api
make
sudo make install
# OR
sudo make all
# Clean
sudo make clean
```

#### Windows:

Needs [Go](https://go.dev/dl/) 1.24 or newer.

```powershell
git clone https://github.com/Mojojo4Ever/twitter-media-downloader-no-api.git
cd twitter-media-downloader-no-api
go build -o twmd.exe .
```

#### Termux (no root):

installation: 

```sh
git clone https://github.com/Mojojo4Ever/twitter-media-downloader-no-api.git
cd twitter-media-downloader-no-api
make
make termux-install
# OR
make termux-all
# Clean
make termux-clean
```

You may also want to add stuff in ~/bin/termux-url-opener to automatically download profile or post when share with termux.

```sh
cd ~/storage/downloads
if grep twitter <<< "$1" >/dev/null; then
  if [[ $(tr -cd '/' <<< "$1" | wc -c) -eq 3 ]]; then
    userid=$(cut -d '/' -f 4 <<< "$1" |  cut -d '?' -f 1)
    echo "$userid"
    twmd -B -u "$userid" -o twitter -i -v -n 3000
  else 
    postid=$(cut -d '/' -f 6 <<< "$1" |  cut -d '?' -f 1)
    twmd -B -t "$postid" -o twitter
  fi
fi
```


Check [here](https://gist.github.com/mmpx12/f0741d40909ed3f182fd6f9b33b580d7) for a full termux-url-opener example.


#### Gifs

GIFs are downloaded as `.mp4` files with the videos (`-v` or `-a`).
