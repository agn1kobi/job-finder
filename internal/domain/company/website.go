package company

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
)

// ProofYou is for a website that you filled in yourself. A search never replaces it.
const ProofYou = "you"

var (
	ErrBadWebsite        = errors.New("this is not the address of a website, such as https://example.com")
	ErrUnreadableWebsite = errors.New("the website is saved, but it could not be read, so its jobs page is not known")
)

// WebsiteAddress accepts what people type, such as example.com.
func WebsiteAddress(typed string) (string, error) {
	typed = strings.TrimSpace(typed)
	if !strings.Contains(typed, "://") {
		typed = "https://" + typed
	}
	address, err := url.Parse(typed)
	if err != nil || address.Scheme != "https" && address.Scheme != "http" || address.User != nil || !isPublicHost(address.Hostname()) {
		return "", ErrBadWebsite
	}
	return address.String(), nil
}

func isPublicHost(host string) bool {
	_, err := netip.ParseAddr(host)
	isNumber := err == nil
	return !isNumber && strings.Contains(strings.Trim(host, "."), ".") && !strings.ContainsAny(host, " _") && !strings.HasSuffix(host, ".internal")
}
