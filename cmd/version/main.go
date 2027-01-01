// Lệnh version in phiên bản của app (bản đầu tiên trong changelog.json) và ghi
// số đó vào winres/winres.json để file exe mang đúng phiên bản.
package main

import (
	"fmt"
	"os"
	"regexp"

	"l4d2-launcher/internal/app"
)

const resources = "winres/winres.json"

func main() {
	old, err := os.ReadFile(resources)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := regexp.MustCompile(`("(?:(?:file|product)_)?version": )"\d+\.\d+\.\d+\.\d+"`).
		ReplaceAllString(string(old), `${1}"`+app.Version+`.0"`)
	out = regexp.MustCompile(`("(?:File|Product)Version": )"[^"]*"`).
		ReplaceAllString(out, `${1}"`+app.Version+`"`)
	if out != string(old) {
		if err := os.WriteFile(resources, []byte(out), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Println(app.Version)
}
