package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const randomURL = "https://www.behindthename.com/random/random.php"

var (
	resultsRe = regexp.MustCompile(`(?s)<div class="random-results">(.*?)</div>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
)

func main() {
	gender := flag.String("g", "", `gender of the generated name: "m" (masculine) or "f" (feminine); omit for both`)

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [-g m|f]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	genderParam, err := genderToParam(*gender)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		flag.Usage()
		os.Exit(2)
	}

	name, err := randomName(genderParam)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println(name)
}

// genderToParam maps the CLI gender option to the value expected by
// behindthename.com.
func genderToParam(gender string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(gender)) {
	case "":
		return "both", nil
	case "m":
		return "m", nil
	case "f":
		return "f", nil
	default:
		return "", fmt.Errorf("invalid gender %q: must be %q or %q", gender, "m", "f")
	}
}

func randomName(gender string) (string, error) {
	u := randomURL + "?gender=" + url.QueryEscape(gender) + "&number=1&sets=1&surname=&all=yes"

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "name/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	m := resultsRe.FindSubmatch(body)
	if m == nil {
		return "", errors.New("could not find a name in the response")
	}

	// Strip the links/markup and collapse the remaining whitespace.
	text := tagRe.ReplaceAllString(string(m[1]), " ")
	text = html.UnescapeString(text)
	name := strings.Join(strings.Fields(text), " ")
	if name == "" {
		return "", errors.New("the response contained an empty name")
	}

	return name, nil
}
