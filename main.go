// Command cf-cache is a small CLI for purging Cloudflare cache.
//
//	cf-cache --token <token>                 save an API token
//	cf-cache clear https://zeus.zuselab.dev  purge a URL
//	cf-cache clear --all https://...         purge a whole zone
//	cf-cache help                            show usage
package main

import (
	"os"

	"github.com/diyrex/cf-cache/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
