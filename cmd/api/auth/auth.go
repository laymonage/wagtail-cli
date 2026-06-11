// Package auth builds the `api auth` command group: login, logout, status, token.
package auth

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/wagtail/wagtail-cli/internal/client"
	"github.com/wagtail/wagtail-cli/internal/cmdutil"
	"github.com/wagtail/wagtail-cli/internal/config"
)

// NewCmdAuth builds the `auth` group and its subcommands.
func NewCmdAuth(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Authenticate and manage stored credentials",
	}
	cmd.AddCommand(
		newCmdLogin(f),
		newCmdLogout(f),
		newCmdStatus(f),
		newCmdToken(f),
	)
	return cmd
}

func newCmdLogin(f *cmdutil.Factory) *cobra.Command {
	var apiURLFlag, usernameFlag string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Obtain and store a bearer token for a profile",
		Long: "Obtain a bearer token by username/password and store it for the active profile.\n" +
			"The password is read interactively and never passed as a flag.",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}

			// API URL precedence for login: login's --api-url > persistent/env/config.
			apiURL := apiURLFlag
			if apiURL == "" {
				apiURL = cfg.APIURL
			}
			if apiURL == "" {
				return fmt.Errorf("no API URL: pass --api-url, set %s, or configure a profile", config.EnvAPIURL)
			}

			username := usernameFlag
			if username == "" {
				username, err = promptLine("Username: ")
				if err != nil {
					return err
				}
			}
			password, err := promptPassword("Password: ")
			if err != nil {
				return err
			}

			c, err := client.New(apiURL, "", client.WithVerbose(f.Verbose))
			if err != nil {
				return err
			}
			res, err := c.ObtainToken(context.Background(), username, password)
			if err != nil {
				return err
			}

			if err := config.SaveProfileAPIURL(cfg.Profile, apiURL); err != nil {
				return err
			}
			if err := config.SaveCredential(cfg.Profile, config.Credential{
				Token:    res.Token,
				Username: res.Username,
			}); err != nil {
				return err
			}

			w := f.Writer()
			if w.IsJSON() {
				return w.JSON(map[string]any{
					"profile":  cfg.Profile,
					"api_url":  apiURL,
					"username": res.Username,
					"status":   "logged_in",
				})
			}
			w.Println(fmt.Sprintf("Logged in as %s (profile %q, %s)", res.Username, cfg.Profile, apiURL))
			return nil
		},
	}
	cmd.Flags().StringVar(&apiURLFlag, "api-url", "", "API base URL to authenticate against (defaults to --api-url/env/config)")
	cmd.Flags().StringVar(&usernameFlag, "username", "", "username (prompted if omitted)")
	return cmd
}

func newCmdLogout(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the stored token for the active profile",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			if err := config.DeleteCredential(cfg.Profile); err != nil {
				return err
			}
			f.Writer().Println(fmt.Sprintf("Removed stored token for profile %q", cfg.Profile))
			return nil
		},
	}
}

func newCmdStatus(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the active profile, API URL, and whether a token is stored",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			creds, err := config.LoadCredentials()
			if err != nil {
				return err
			}
			cred := creds.Profiles[cfg.Profile]

			w := f.Writer()
			if w.IsJSON() {
				return w.JSON(map[string]any{
					"profile":       cfg.Profile,
					"api_url":       cfg.APIURL,
					"username":      cred.Username,
					"authenticated": cfg.Token != "",
				})
			}
			w.Println(fmt.Sprintf("Profile:       %s", cfg.Profile))
			w.Println(fmt.Sprintf("API URL:       %s", orNone(cfg.APIURL)))
			w.Println(fmt.Sprintf("Username:      %s", orNone(cred.Username)))
			w.Println(fmt.Sprintf("Authenticated: %t", cfg.Token != ""))
			return nil
		},
	}
}

func newCmdToken(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "token",
		Short: "Print the stored bearer token (for scripting)",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			token, err := cfg.RequireToken()
			if err != nil {
				return err
			}
			// Print the bare token so it can be piped/captured.
			fmt.Println(token)
			return nil
		},
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

// promptLine reads a single trimmed line from stdin after printing prompt to stderr.
func promptLine(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// promptPassword reads a password without echoing it when stdin is a terminal. When
// stdin is piped (tests, CI, scripts), it reads a plain line instead so the flow still
// works headlessly.
func promptPassword(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return promptLine(prompt)
}
