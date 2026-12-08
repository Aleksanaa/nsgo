package main

import (
	"bytes"
	"fmt"
	"html"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"strings"

	projectcfg "github.com/nsgo-dev/nsgo/project"
	_ "golang.org/x/image/webp"
)

// webMeta holds the static HTML <head> metadata generated from nsgo.yaml's web
// section for search engines and link previews. All string fields are
// HTML-escaped for text/template execution in indexHTML.
type webMeta struct {
	Title       string
	Description string
	URL         string
	Image       string
	ImageType   string
	ImageWidth  int
	ImageHeight int
	Locale      string
	TwitterCard string
}

// webImageInfo reads path and decodes its image header, returning its raw
// bytes, canonical file extension, MIME type, and pixel dimensions.
func webImageInfo(path string) (data []byte, ext, mimeType string, width, height int, err error) {
	data, err = os.ReadFile(path)
	if err != nil {
		return nil, "", "", 0, 0, fmt.Errorf("nsgo.yaml: web.image: %w", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", "", 0, 0, fmt.Errorf("nsgo.yaml: web.image: %w", err)
	}
	switch format {
	case "jpeg":
		ext, mimeType = ".jpg", "image/jpeg"
	case "png":
		ext, mimeType = ".png", "image/png"
	case "webp":
		ext, mimeType = ".webp", "image/webp"
	case "gif":
		ext, mimeType = ".gif", "image/gif"
	default:
		return nil, "", "", 0, 0, fmt.Errorf("nsgo.yaml: web.image: unsupported image format %q", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", "", 0, 0, fmt.Errorf("nsgo.yaml: web.image: invalid dimensions %dx%d", cfg.Width, cfg.Height)
	}
	return data, ext, mimeType, cfg.Width, cfg.Height, nil
}

// checkWebMeta verifies nsgo.yaml's web page metadata settings, including that
// web.image decodes as a supported raster image.
func (p *project) checkWebMeta() error {
	if err := projectcfg.ValidateWebURL(p.Web.URL); err != nil {
		return fmt.Errorf("nsgo.yaml: %w", err)
	}
	if err := projectcfg.ValidateWebLocale(p.Web.Locale); err != nil {
		return fmt.Errorf("nsgo.yaml: %w", err)
	}
	if p.Web.Image != "" {
		if _, _, _, _, _, err := webImageInfo(p.resolve(p.Web.Image)); err != nil {
			return err
		}
	}
	return nil
}

// webPageMeta builds the static page metadata for index.html from p.Web,
// copying any share image through write. It returns nil when none of web.url,
// web.description, web.image or web.locale is set so output stays unchanged.
func (p *project) webPageMeta(base string, write func(name string, data []byte) (string, error)) (*webMeta, error) {
	rawURL := p.Web.URL
	rawDesc := strings.TrimSpace(p.Web.Description)
	rawImage := p.Web.Image
	rawLocale := p.Web.Locale
	if rawURL == "" && rawDesc == "" && rawImage == "" && rawLocale == "" {
		return nil, nil
	}
	if err := projectcfg.ValidateWebURL(rawURL); err != nil {
		return nil, fmt.Errorf("nsgo.yaml: %w", err)
	}
	if err := projectcfg.ValidateWebLocale(rawLocale); err != nil {
		return nil, fmt.Errorf("nsgo.yaml: %w", err)
	}
	var imageURL, imageType string
	var width, height int
	if rawImage != "" {
		data, ext, mimeType, w, h, err := webImageInfo(p.resolve(rawImage))
		if err != nil {
			return nil, err
		}
		name, err := write("og-image"+ext, data)
		if err != nil {
			return nil, err
		}
		if rawURL != "" {
			imageURL = resolveWebAssetURL(rawURL, base, name)
		} else {
			imageURL = name
		}
		imageType, width, height = mimeType, w, h
	}
	card := "summary"
	if imageURL != "" {
		card = "summary_large_image"
	}
	return &webMeta{
		Title:       html.EscapeString(p.Name),
		Description: html.EscapeString(rawDesc),
		URL:         html.EscapeString(rawURL),
		Image:       html.EscapeString(imageURL),
		ImageType:   imageType,
		ImageWidth:  width,
		ImageHeight: height,
		Locale:      html.EscapeString(rawLocale),
		TwitterCard: card,
	}, nil
}

// resolveWebAssetURL resolves a sibling static asset filename against the
// site's canonical URL (and optional web.base deployment directory).
func resolveWebAssetURL(pageURL, base, asset string) string {
	u, err := url.Parse(pageURL)
	if err != nil {
		return asset
	}
	origin := &url.URL{Scheme: u.Scheme, Host: u.Host}
	if base != "" {
		origin.Path = base + asset
		return origin.String()
	}
	p := u.Path
	if strings.HasSuffix(p, ".html") || strings.HasSuffix(p, ".htm") {
		return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: p}).ResolveReference(&url.URL{Path: asset}).String()
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	origin.Path = p + asset
	return origin.String()
}
