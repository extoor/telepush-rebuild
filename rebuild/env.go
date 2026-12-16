// Added by telepush-rebuild, not part of upstream telepush. Built in as the package aaa_rebuild (aaa_rebuild/env.go),
// imported by main through import.go (zz_rebuild_import.go).
//
// The upstream image starts telepush through docker/entrypoint.sh, which turns the APP_* variables into command-line
// flags: the bot token and the URL secret end up in the process's argv, readable by anyone on the host (ps). This
// image has no shell. Instead, this file reads the same variables and appends the flags to os.Args inside the process
// before telepush parses them; the kernel's argv (ps, /proc/<pid>/cmdline) only shows what was really passed. The
// token is handed over as TELEPUSH_TOKEN, which telepush reads itself.
//
// It also sends the standard logger (all of telepush's logging) through a filter that replaces the bot token and the
// URL secret with ***: upstream logs the webhook path with the URL secret at start, and Go's HTTP errors quote the
// Telegram API URL, which holds the bot token.
//
// And it adds `telepush -healthcheck`: GET / of the running server, exit status 0 or 1 (HEALTHCHECK of the image).
//
// It has to run before telepush reads its configuration (config.Get, called while the packages are initialised).
// Go (1.21 and newer) initialises packages in the order of their import paths, each after its own imports; this
// package imports only the standard library and its path (github.com/muety/telepush/aaa_rebuild) sorts before every
// other package of telepush, so its init() runs first.
package rebuild

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// the variables of upstream's docker/entrypoint.sh, plus APP_PORT
var rebuildEnvFlags = []struct {
	env, flag string
	boolean   bool
}{
	{"APP_MODE", "mode", false},
	{"APP_METRICS", "metrics", true},
	{"APP_URL_SECRET", "urlSecret", false},
	{"APP_RATE_LIMIT", "rateLimit", false},
	{"APP_CMD_RATE_LIMIT", "cmdRateLimit", false},
	{"APP_BLACKLIST", "blacklist", false},
	{"APP_WHITELIST", "whitelist", false},
	{"APP_USE_HTTPS", "useHttps", true},
	{"APP_CERT_PATH", "certPath", false},
	{"APP_KEY_PATH", "keyPath", false},
	{"APP_PORT", "port", false},
}

func init() { rebuildApplyEnv() }

func rebuildTrue(v string) bool {
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	return err == nil && b
}

func rebuildApplyEnv() {
	if len(os.Args) == 2 && os.Args[1] == "-healthcheck" {
		os.Exit(rebuildHealthcheck())
	}
	if t := os.Getenv("APP_TOKEN"); t != "" && os.Getenv("TELEPUSH_TOKEN") == "" {
		if err := os.Setenv("TELEPUSH_TOKEN", t); err != nil {
			fmt.Fprintln(os.Stderr, "telepush-rebuild: cannot set TELEPUSH_TOKEN:", err)
			os.Exit(1)
		}
	}
	// upstream entrypoint defaults first, then the variables, then the real arguments: the last one of a flag wins
	args := []string{os.Args[0], "-address", "0.0.0.0", "-dataDir", "/srv/data", "-disableIPv6"}
	for _, f := range rebuildEnvFlags {
		v, ok := os.LookupEnv(f.env)
		if !ok || v == "" {
			continue
		}
		if f.boolean {
			// upstream: set unless "false"; here any value strconv reads as true
			if rebuildTrue(v) {
				args = append(args, "-"+f.flag+"=true")
			}
			continue
		}
		args = append(args, "-"+f.flag+"="+v)
	}
	os.Args = append(args, os.Args[1:]...)

	var secrets [][]byte
	for _, v := range []string{os.Getenv("TELEPUSH_TOKEN"), os.Getenv("APP_URL_SECRET")} {
		// very short values would blank out ordinary words
		if len(v) >= 6 {
			secrets = append(secrets, []byte(v))
		}
	}
	if len(secrets) > 0 {
		log.SetOutput(rebuildRedactor{w: log.Writer(), secrets: secrets})
	}
}

// rebuildRedactor replaces the secrets in every log message (the log package writes one message per Write).
type rebuildRedactor struct {
	w       io.Writer
	secrets [][]byte
}

func (r rebuildRedactor) Write(p []byte) (int, error) {
	n := len(p)
	for _, s := range r.secrets {
		p = bytes.ReplaceAll(p, s, []byte("***"))
	}
	if _, err := r.w.Write(p); err != nil {
		return 0, err
	}
	return n, nil
}

func rebuildHealthcheck() int {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck: bad APP_PORT")
		return 1
	}
	scheme := "http"
	tr := &http.Transport{Proxy: nil}
	if rebuildTrue(os.Getenv("APP_USE_HTTPS")) {
		scheme = "https"
		// own process on localhost: the certificate is for the public name, not 127.0.0.1
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}
	c := &http.Client{Timeout: 3 * time.Second, Transport: tr}
	resp, err := c.Get(scheme + "://127.0.0.1:" + port + "/")
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", resp.StatusCode)
		return 1
	}
	return 0
}
