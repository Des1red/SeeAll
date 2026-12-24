package img

import (
	"net/url"
	"regexp"
	"strings"

	feedhttp "SeeAll/internal/http"
)

var unwantedImage = regexp.MustCompile(
	`(?i)1x1|pixel|tracker|beacon|spacer|blank|transparent|[./_-]ad\.`,
)

func CleanImageURL(raw string) string {

	return resolveImageURL(
		strings.ReplaceAll(raw, "&amp;", "&"),
		nil,
	)
}

func resolveImageURL(
	raw string,
	base *url.URL,
) string {

	raw = strings.TrimSpace(raw)

	if raw == "" || strings.HasPrefix(raw, "#") {
		return ""
	}

	u, err := url.Parse(raw)

	if err != nil {
		return ""
	}

	if base != nil {

		u = base.ResolveReference(u)

	} else if u.Scheme == "" && u.Host != "" {

		u.Scheme = "https"
	}

	if feedhttp.ValidateExternalURL(u) != nil {
		return ""
	}

	image := u.String()

	if unwantedImage.MatchString(image) ||
		strings.HasSuffix(
			strings.ToLower(u.Path),
			".gif",
		) {

		return ""
	}

	return image
}
