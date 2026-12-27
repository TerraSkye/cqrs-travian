package layout

import (
	"context"
	"strconv"
	"strings"
	"time"
)

func now() string { return time.Now().Format("15:04:05") }

func itoa(n int) string { return strconv.Itoa(n) }

// dayNight is the class of the header's day/night icon: night from 18:00
// to 05:00 server time, as header.tpl picked it.
func dayNight(ctx context.Context) string {
	h := time.Now().Hour()
	if pinned := chrome(ctx).Hour; pinned != nil {
		h = *pinned
	}
	if h >= 18 || h < 5 {
		return "night_image"
	}
	return "day_image"
}

// goldIcon is the gold sprite res.tpl showed: grey up to one gold.
func goldIcon(gold int) string {
	if gold <= 1 {
		return "/assets/gpack/travian_default/img/a/gold_g.gif"
	}
	return "/assets/gpack/travian_default/img/a/gold.gif"
}

func year() string { return itoa(time.Now().Year()) }

// externalLink strips the "*" that marks a direct link for a new window
// (links.tpl).
func externalLink(url string) (string, bool) {
	if trimmed, ok := strings.CutSuffix(url, "*"); ok {
		return trimmed, true
	}
	return url, false
}
