# Dirstalk
![](https://github.com/stefanoj3/dirstalk/workflows/CI/badge.svg)
[![codecov](https://codecov.io/gh/stefanoj3/dirstalk/branch/master/graph/badge.svg)](https://codecov.io/gh/stefanoj3/dirstalk)
[![Scrutinizer Code Quality](https://scrutinizer-ci.com/g/stefanoj3/dirstalk/badges/quality-score.png?b=master)](https://scrutinizer-ci.com/g/stefanoj3/dirstalk/?branch=master)
![Docker Pulls](https://img.shields.io/docker/pulls/stefanoj3/dirstalk.svg)
![GitHub](https://img.shields.io/github/license/stefanoj3/dirstalk.svg)

Dirstalk is a multi threaded application designed to brute force paths on web servers.

The tool contains functionalities similar to the ones offered by
[dirbuster](https://www.owasp.org/index.php/Category:OWASP_DirBuster_Project) 
and [dirb](https://tools.kali.org/web-applications/dirb).

Here you can see it in action:
[![asciicast](https://asciinema.org/a/ehvNAUetjWbNExQegA2KPaHuY.svg)](https://asciinema.org/a/ehvNAUetjWbNExQegA2KPaHuY)

## Contents
- [How to use it](#-how-to-use-it)
    - [Scan](#scan)
    - [Scan flags by example](#scan-flags-by-example)
    - [Scanning old servers](#scanning-old-servers)
    - [Working with results](#working-with-results)
    - [Useful resources](#useful-resources)
    - [Dictionary generator](#dictionary-generator)
- [Download](#-download)
- [Development](#-development)
- [License](https://github.com/stefanoj3/dirstalk/blob/master/LICENSE.md)

## [↑](#contents) How to use it

The application is self-documenting, launching `dirstalk -h` will return all the available commands with a 
short description, you can get the help for each command by doing `distalk <command> -h`.

EG `dirstalk result.diff -h`

### Scan

To perform a scan you need to provide at least a dictionary and a URL:
```shell script
dirstalk scan http://someaddress.url/ --dictionary mydictionary.txt
```

As mentioned before, to see all the flags available for the scan command you can 
just call the command with the `-h` flag:
```shell script
dirstalk scan -h
```

##### Example of how you can customize a scan:
```shell script
dirstalk scan http://someaddress.url/ \
--dictionary mydictionary.txt \
--http-methods GET,POST \
--http-timeout 10000 \
--scan-depth 10 \
--threads 10 \
--socks5 127.0.0.1:9150 \
--cookie name=value \
--use-cookie-jar \
--user-agent my_user_agent \
--header "Authorization: Bearer 123"
```


##### Currently available flags:
```shell script
      --cookie stringArray             cookie to add to each request; eg name=value (can be specified multiple times)
  -d, --dictionary string              dictionary to use for the scan (path to local file or remote url)
      --dictionary-get-timeout int     timeout in milliseconds (used when fetching remote dictionary) (default 50000)
      --header stringArray             header to add to each request; eg "name: value" (can be specified multiple times)
  -h, --help                           help for scan
      --http-cache-requests            cache requests to avoid performing the same request multiple times within the same scan (EG if the server reply with the same redirect location multiple times, dirstalk will follow it only once) (default true)
      --http-methods strings           comma separated list of http methods to use; eg: GET,POST,PUT (default [GET])
      --http-statuses-to-ignore ints   comma separated list of http statuses to ignore when showing and processing results; eg: 404,301 (default [404])
      --http-timeout int               timeout in milliseconds (default 5000)
      --ignore-empty-body              ignore HTTP 20x responses with empty body
      --no-check-certificate           to skip checking the validity of SSL certificates
      --out string                     path where to store result output
      --scan-depth int                 scan depth (default 3)
      --socks5 string                  socks5 host to use
  -t, --threads int                    amount of threads for concurrent requests (default 3)
      --tls-legacy-ciphers             also offer the old TLS ciphers (RSA key exchange and 3DES) that are disabled by default because they are weak; use it when a legacy server refuses the connection with a TLS handshake failure
      --use-cookie-jar                 enables the use of a cookie jar: it will retain any cookie sent from the server and send them for the following requests
      --user-agent string              user agent to use for http requests
```

### Scan flags by example

Every example needs a URL and a dictionary, like any scan.

##### The dictionary
A dictionary is a text file with one entry per line. Empty lines and lines starting
with `#` are skipped. `--dictionary` (or `-d`) takes a local path or a URL:
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt
dirstalk scan http://someaddress.url/ -d https://anotheraddress.url/mydictionary.txt --dictionary-get-timeout 10000
```
A remote dictionary is downloaded with the same proxy, cookies, headers and user agent
used for the scan. `--dictionary-get-timeout` is how long to wait for the download, in
milliseconds (default 50000).

##### Depth, speed and timeouts
When dirstalk finds a path that does not look like a file (it has no extension), it
tries the whole dictionary again under it. `--scan-depth` is how many levels down it is
allowed to go (default 3). Redirects are followed only when they stay on the same host,
and each one uses up a level too.
```shell script
# only try the dictionary entries right under the given URL, without following redirects
dirstalk scan http://someaddress.url/ -d mydictionary.txt --scan-depth 0

# go 5 levels down, with 20 requests in parallel, waiting at most 2 seconds for each reply
dirstalk scan http://someaddress.url/ -d mydictionary.txt --scan-depth 5 --threads 20 --http-timeout 2000
```
`--threads` (or `-t`) defaults to 3 and `--http-timeout` to 5000 milliseconds.

##### Methods and repeated requests
By default every entry is requested with GET. With `--http-methods` each entry is
requested once per method:
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt --http-methods GET,POST,PUT
```
dirstalk never sends the same request (same method, host and path) twice in a scan,
which saves time when many pages redirect to the same place. To switch that off:
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt --http-cache-requests=false
```

##### Filtering the results
Responses with a status listed in `--http-statuses-to-ignore` are not reported, and
dirstalk does not look any deeper under them. The default is `404`. The list you pass
replaces the default, so keep `404` in it:
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt --http-statuses-to-ignore 404,403,500
```
Some servers answer `200` with an empty page to anything you ask.
`--ignore-empty-body` drops every 2xx response that has an empty body:
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt --ignore-empty-body
```

##### User agent, headers and cookies
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt \
--user-agent "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/115.0" \
--header "Authorization: Bearer 123" \
--header "X-Forwarded-For: 127.0.0.1" \
--cookie session=abc123 \
--cookie lang=en \
--use-cookie-jar
```
- `--user-agent`: no `User-Agent` header is sent unless you set this flag.
- `--header`: written as `"Name: value"`, repeat the flag to add more headers.
The value cannot contain a `:`.
- `--cookie`: written as `name=value`, repeat the flag to add more cookies.
The value cannot contain a `=`.
- `--use-cookie-jar`: keeps the cookies the server sets and sends them back with the
following requests, like a browser does. Useful when the site hands out a session cookie
on the first visit. It can be combined with `--cookie`.

##### Proxy
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt --socks5 127.0.0.1:9150
```
All the requests, including the download of a remote dictionary, go through the SOCKS5
proxy at the given `host:port` (see tordock in the [useful resources](#useful-resources)
for an easy way to get one).

##### HTTPS
```shell script
dirstalk scan https://someaddress.url/ -d mydictionary.txt --no-check-certificate
```
`--no-check-certificate` accepts any certificate: self signed, expired, or issued for a
different host. For servers that are too old to agree on a cipher see
[Scanning old servers](#scanning-old-servers).

##### Seeing more and saving the results
`-v` (or `--verbose`) works with every command and prints debug information, for
example each request that is about to be sent. `--out` saves the results to a file, see
[Working with results](#working-with-results).
```shell script
dirstalk scan http://someaddress.url/ -d mydictionary.txt -v --out scan.txt
```

### Scanning old servers

dirstalk offers a server only the TLS ciphers that are considered safe today. Some old
servers support none of them (appliances and boxes that were last updated many years ago
are the usual suspects), and the connection is refused before any request is sent.
In the output it looks like this:
```
level=error msg="failed to perform request" depth=3 error="Get \"https://someaddress.url/index\": remote error: tls: handshake failure" method=GET path=index
```

`--tls-legacy-ciphers` offers the old ciphers too, on top of the modern ones:
```shell script
dirstalk scan https://someaddress.url/ --dictionary mydictionary.txt --tls-legacy-ciphers
```

The ciphers it adds are the ones with RSA key exchange
(`TLS_RSA_WITH_AES_128_GCM_SHA256`, `TLS_RSA_WITH_AES_256_GCM_SHA384`,
`TLS_RSA_WITH_AES_128_CBC_SHA`, `TLS_RSA_WITH_AES_256_CBC_SHA`) and the 3DES ones
(`TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA`, `TLS_RSA_WITH_3DES_EDE_CBC_SHA`).

A few things to know before using it:
- It is off by default because those ciphers are weak. RSA key exchange has no forward
secrecy: whoever records the traffic can read it later if they get hold of the server
key. 3DES is open to the [Sweet32](https://sweet32.info/) attack. Whatever you pass with
`--cookie` and `--header` travels over that connection, so use the flag only on the
targets that need it.
- The modern ciphers are still offered and come first, so a server that supports them
will normally keep using them.
- Certificates are still checked. Old servers often have certificates that no longer
validate, in that case add `--no-check-certificate` as well.
- It does not bring back TLS 1.0 and 1.1. A server that only speaks those fails with a
protocol version error, and this flag does not change that.
- With this flag, as with `--no-check-certificate`, requests are sent over HTTP/1.1 and
HTTP/2 is not used.

### Working with results
`--out` saves the results of a scan to a file, one JSON object per line:
```shell script
dirstalk scan http://someaddress.url/ --dictionary mydictionary.txt --out scan1.txt
```

`result.view` reads a saved scan and prints the tree of what was found
(`-r` is the short form of `--result-file`):
```shell script
dirstalk result.view --result-file scan1.txt
```

`result.diff` compares two saved scans, for example the same target a week apart.
What is only in the first file is printed in red, what is only in the second one in
green (`-f` and `-s` are the short forms):
```shell script
dirstalk result.diff --first scan1.txt --second scan2.txt
```
If the two scans are identical it exits with an error saying that no diffs were found.

##### Useful resources
- [here](https://github.com/dustyfresh/dictionaries/tree/master/DirBuster-Lists) you can find dictionaries that can be used with dirstalk
- [tordock](https://github.com/stefanoj3/tordock) is a containerized Tor SOCKS5 that you can use easily with dirstalk 
(just `docker run -d -p 127.0.0.1:9150:9150 stefanoj3/tordock:latest` and then when launching a
 scan specify the following flag: `--socks5 127.0.0.1:9150`)

### Dictionary generator
Dirstalk can also produce it's own dictionaries, useful for example if you
want to check if a specific set of files is available on a given web server.

##### Example:
```shell script
dirstalk dictionary.generate /path/to/local/files --out mydictionary.txt
```
The result will be printed to the stdout if no out flag is specified.

By default the dictionary contains the name of every file and folder found, each one
once. With `--absolute-only` it contains the path of every file instead. The paths start
with the folder you passed, so run it from inside the folder to get paths relative to it:
```shell script
cd /path/to/local/files
dirstalk dictionary.generate . --absolute-only --out /tmp/mydictionary.txt
```

## [↑](#contents) Download
You can download a release from [here](https://github.com/stefanoj3/dirstalk/releases)
or you can use a docker image. (eg `docker run stefanoj3/dirstalk dirstalk <cmd>`)

If you are using an arch based linux distribution you can fetch it via AUR: https://aur.archlinux.org/packages/dirstalk/

Example:
```shell script
yay -S aur/dirstalk
```


## [↑](#contents) Development
All you need to do local development is to have [make](https://www.gnu.org/software/make/)
and [golang](https://golang.org/) (1.27 or newer) available and the GOPATH correctly configured.

Then you can just clone the project, enter the folder and:
```shell script
make dep                                     # to fetch dependencies
make tests                                   # to run the test suite
make check                                   # to check for any code style issue
make fix                                     # to automatically fix the code style using goimports
make build                                   # to build an executable for your host OS (not tested under windows) 
```

```shell script
make help
```
will print a description of every command available in the Makefile.

Wanna add a functionality? fix a bug? fork and create a PR.

## [↑](#contents) Plans for the future
- Add support for rotating SOCKS5 proxies
- Scan a website pages looking for links to bruteforce
- Expose a webserver that can be used to launch scans and check their status
- Introduce metrics that can give a sense of how much of the dictionary was found on the remote server
