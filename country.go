package main

import (
	"fmt"
	"strings"
)

// site holds the values that differ between AH Netherlands and AH Belgium.
// appie-go handles its own requests via appie.WithSite; these are for our own
// OAuth flow and token calls in auth.go.
type site struct {
	code        string // passed to appie.WithSite
	apiBase     string
	loginBase   string
	application string // x-application header
	clientID    string
}

var sites = map[string]site{
	"NL": {"nl", "https://api.ah.nl", "https://login.ah.nl", "AHWEBSHOP", "appie-ios"},
	"BE": {"be", "https://api.ah.be", "https://login.ah.be", "AHBEWEBSHOP", "appie-be-ios"},
}

// ah is the active site, chosen once at startup from AH_COUNTRY.
var ah = sites["NL"]

// loadCountry sets ah from AH_COUNTRY (NL or BE, default NL).
func loadCountry() error {
	c := strings.ToUpper(envOr("AH_COUNTRY", "NL"))
	s, ok := sites[c]
	if !ok {
		return fmt.Errorf("AH_COUNTRY=%q is not supported, use NL or BE", c)
	}
	ah = s
	return nil
}
