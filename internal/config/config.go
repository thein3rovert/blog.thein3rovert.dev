// Package config holds site-wide metadata, navigation links, social links,
// and runtime environment configuration.
package config

import "os"

type SiteInfo struct {
	Title       string
	Author      string
	Description string
	Lang        string
	OGLocale    string
	SiteURL     string // no trailing slash
	DefaultOG   string
}

type MenuLink struct {
	Path  string
	Title string
}

type SocialLinks struct {
	GitHub    string
	LinkedIn  string
	Threads   string
	Instagram string
}

var Site = SiteInfo{
	Title:       "thein3rovert",
	Author:      "Samad Olaibi",
	Description: "Personal blog and digital garden of Samad Olaibi — NixOS, homelab, Linux, and software engineering.",
	Lang:        "en-GB",
	OGLocale:    "en_GB",
	SiteURL:     "https://blog.thein3rovert.dev",
	DefaultOG:   "/social-card.png",
}

var MenuLinks = []MenuLink{
	{Path: "/", Title: "Home"},
	{Path: "/about", Title: "About"},
	{Path: "/blog", Title: "Blog"},
	{Path: "/now", Title: "Now"},
	{Path: "/glossary", Title: "Glossary"},
	{Path: "/career", Title: "Career"},
	{Path: "/search", Title: "Search"},
}

var Socials = SocialLinks{
	GitHub:    "https://github.com/thein3rovert",
	LinkedIn:  "https://www.linkedin.com/in/samad-olaibi/",
	Threads:   "https://threads.net/thein3rovert",
	Instagram: "https://instagram.com/thein3rovert",
}

// Addr returns the HTTP listen address from SITE_ADDR (default :8080).
func Addr() string {
	if v := os.Getenv("SITE_ADDR"); v != "" {
		return v
	}
	return ":8080"
}
