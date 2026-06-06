// Package cli wires command-line arguments to the config and cloudflare
// packages and renders human-friendly output.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strings"

	"github.com/diyrex/cf-cache/internal/cloudflare"
	"github.com/diyrex/cf-cache/internal/config"
)

// Version is overridden at build time via -ldflags "-X ...cli.Version=...".
var Version = "dev"

const usage = `cf-cache — purge Cloudflare cache from the command line

USAGE:
    cf-cache <command> [arguments]

COMMANDS:
    --token <token|->      Save a Cloudflare API token for future use
    clear <url>...         Purge the given URL(s) from the cache
    clear --all <url>      Purge the ENTIRE cache for the URL's zone
    help                   Show this help text
    version                Print the version

OPTIONS (for clear):
    --all                  Purge everything in the zone instead of single URLs
    --token <token|->      Use this token for one invocation (not saved)
    --yes, -y              Skip the confirmation prompt for --all

EXAMPLES:
    cf-cache --token cf_xxxxxxxxxxxxxxxxxxxx
    printf '%s' "$CF_TOKEN" | cf-cache --token -      # read from stdin (no ps leak)
    cf-cache clear https://zeus.zuselab.dev
    cf-cache clear https://zeus.zuselab.dev/app.css https://zeus.zuselab.dev/main.js
    cf-cache clear --all https://zeus.zuselab.dev

TOKEN RESOLUTION (highest priority first):
    1. --token flag (use "-" to read from stdin and avoid the process table)
    2. CF_API_TOKEN / CLOUDFLARE_API_TOKEN environment variable
    3. saved config file (~/.config/cf-cache/config.json, mode 0600)

The token needs the "Zone → Cache Purge" permission for the target zone(s).
`

// Run is the program entry point. It returns a process exit code.
func Run(args []string) int {
	if len(args) == 0 {
		os.Stdout.WriteString(usage)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		os.Stdout.WriteString(usage)
		return 0
	case "version", "--version", "-v":
		fmt.Printf("cf-cache %s\n", Version)
		return 0
	case "--token":
		return runSaveToken(args[1:])
	case "clear":
		return runClear(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
		os.Stderr.WriteString(usage)
		return 2
	}
}

// runSaveToken handles `cf-cache --token <token>`.
//
// Passing "-" reads the token from stdin instead of the argument, which keeps
// it out of the shell history and the process table (where `ps` could expose
// a literal --token value to other users on the host).
func runSaveToken(args []string) int {
	if len(args) == 0 || args[0] == "" {
		fmt.Fprintln(os.Stderr, "error: --token requires a value (or - to read from stdin)")
		return 2
	}
	token, err := readToken(args[0])
	if err != nil {
		return fail(err)
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, "error: empty token")
		return 2
	}
	path, err := config.SaveToken(token)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("%s Token saved (%s) → %s\n", green("✓"), config.Mask(token), path)
	return 0
}

// readToken returns val verbatim, or reads a single line from stdin when val
// is "-". The trailing newline is trimmed.
func readToken(val string) (string, error) {
	if val != "-" {
		return val, nil
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.TrimRight(line, "\r\n")
	if err != nil && line == "" {
		return "", fmt.Errorf("read token from stdin: %w", err)
	}
	return line, nil
}

// clearOpts holds parsed flags for the clear command.
type clearOpts struct {
	all       bool
	yes       bool
	token     string
	positions []string
}

func parseClear(args []string) (clearOpts, error) {
	var o clearOpts
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--all":
			o.all = true
		case "--yes", "-y":
			o.yes = true
		case "--token":
			if i+1 >= len(args) {
				return o, fmt.Errorf("--token requires a value")
			}
			i++
			o.token = args[i]
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf("unknown flag %q", a)
			}
			o.positions = append(o.positions, a)
		}
	}
	return o, nil
}

// runClear handles `cf-cache clear ...`.
func runClear(args []string) int {
	opts, err := parseClear(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}
	if len(opts.positions) == 0 {
		fmt.Fprintln(os.Stderr, "error: clear requires at least one URL")
		return 2
	}

	// Normalise inputs into URLs and confirm they share a single host.
	urls, host, err := normalizeURLs(opts.positions)
	if err != nil {
		return fail(err)
	}

	flagToken, err := readToken(opts.token)
	if err != nil {
		return fail(err)
	}
	token, err := config.ResolveToken(flagToken)
	if err != nil {
		return fail(err)
	}

	// Cancel in-flight requests cleanly on Ctrl-C / SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client := cloudflare.New(token)

	zone, err := client.ResolveZone(ctx, host)
	if err != nil {
		return fail(err)
	}

	// Show what we are about to act on, as requested.
	fmt.Println(bold("Cloudflare cache purge"))
	fmt.Printf("  %-7s %s  %s\n", "Zone", cyan(zone.Name), dim("("+zone.ID+")"))
	fmt.Printf("  %-7s %s\n", "Domain", cyan(host))
	if opts.all {
		fmt.Printf("  %-7s %s\n", "Scope", yellow("EVERYTHING in this zone"))
	} else {
		fmt.Printf("  %-7s\n", "URLs")
		for _, u := range urls {
			fmt.Printf("    • %s\n", u)
		}
	}
	fmt.Println()

	if opts.all {
		if !opts.yes && !confirm(fmt.Sprintf("Purge the ENTIRE cache for %s?", zone.Name)) {
			fmt.Println("Aborted.")
			return 1
		}
		if err := client.PurgeEverything(ctx, zone.ID); err != nil {
			return fail(err)
		}
		fmt.Printf("%s Purged entire cache for %s\n", green("✓"), zone.Name)
		return 0
	}

	if err := client.PurgeFiles(ctx, zone.ID, urls); err != nil {
		return fail(err)
	}
	fmt.Printf("%s Purged %d URL(s) from %s\n", green("✓"), len(urls), zone.Name)
	return 0
}

// normalizeURLs validates inputs, prepends https:// when no scheme is given,
// and ensures every URL belongs to the same host (one zone per invocation).
func normalizeURLs(inputs []string) (urls []string, host string, err error) {
	for _, in := range inputs {
		raw := in
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, perr := url.Parse(raw)
		if perr != nil || u.Host == "" {
			return nil, "", fmt.Errorf("invalid URL %q", in)
		}
		if host == "" {
			host = u.Hostname()
		} else if u.Hostname() != host {
			return nil, "", fmt.Errorf(
				"all URLs must share one host: got %q and %q (run clear separately per domain)",
				host, u.Hostname(),
			)
		}
		urls = append(urls, u.String())
	}
	return urls, host, nil
}

// confirm prompts on stderr and reads a yes/no answer from stdin.
func confirm(question string) bool {
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	var ans string
	_, _ = fmt.Fscanln(os.Stdin, &ans)
	ans = strings.ToLower(strings.TrimSpace(ans))
	return ans == "y" || ans == "yes"
}

// fail prints an error and returns exit code 1.
func fail(err error) int {
	fmt.Fprintf(os.Stderr, "%s %v\n", red("✗"), err)
	return 1
}
