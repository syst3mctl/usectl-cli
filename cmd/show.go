package cmd

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/giorgi/usectl/api"
)

// usectl show — "Let me show you" demo links (manager.usectl.com/show).
// Builds the link only; nothing is sent anywhere.

var (
	showMachine string
	showRepo    string
	showDomain  string
	showSass    bool
	showOpen    bool
)

var showSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}$`)

var showCmd = &cobra.Command{
	Use:   "show [demo | \"question\"]",
	Short: "Make a 'Let me show you' link that plays a usectl demo",
	Long: `Print a link to a short animated demo that shows someone how to do
something in usectl. Anyone can watch it — no account needed.

Pass a demo name (add-postgres, custom-domain, deploy, no-dockerfile,
env-vars, logs, rollback, add-worker, invite, resize, or a custom demo) or
a question in quotes: the question types itself into a search box and the
matching demo plays.

With no argument it opens the link maker, which lists every demo.`,
	Example: `  usectl show add-postgres --machine shop
  usectl show "how do I connect my domain" --domain shop.example.com
  usectl show                    # open the link maker`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		base := strings.TrimRight(api.NewClientUnauth(apiURL).BaseURL, "/")
		q := url.Values{}
		if showMachine != "" {
			q.Set("machine", strings.ToLower(showMachine))
		}
		if showRepo != "" {
			q.Set("repo", showRepo)
		}
		if showDomain != "" {
			q.Set("domain", strings.ToLower(showDomain))
		}
		if showSass {
			q.Set("sass", "1")
		}
		var link string
		switch {
		case len(args) == 0:
			link = base + "/show"
		case showSlugRe.MatchString(args[0]):
			link = base + "/show/" + args[0]
			if len(q) > 0 {
				link += "?" + q.Encode()
			}
		default:
			q.Set("q", strings.TrimSpace(args[0]))
			link = base + "/show?" + q.Encode()
		}
		fmt.Println(link)
		if showOpen || len(args) == 0 {
			_ = openBrowser(link)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
	showCmd.Flags().StringVar(&showMachine, "machine", "", "Use this machine name in the demo")
	showCmd.Flags().StringVar(&showRepo, "repo", "", "Use this repository URL in the demo")
	showCmd.Flags().StringVar(&showDomain, "domain", "", "Use this domain in the demo")
	showCmd.Flags().BoolVar(&showSass, "sass", false, "Sassy ending (for friends, not customers)")
	showCmd.Flags().BoolVar(&showOpen, "open", false, "Also open the link in your browser")
}
