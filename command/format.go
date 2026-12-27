package command

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/common/minecraft/component/codec/legacy"
)

var (
	legacyCodec          = &legacy.Legacy{Char: legacy.AmpersandChar}
	entityNamePattern    = regexp.MustCompile(`^[a-z0-9_+-]{1,64}$`)
	commandContextKey    = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
	durationTokenPattern = regexp.MustCompile(`^(\d+(?:\.\d+)?)(mo|ms|us|µs|ns|y|w|d|h|m|s)`)
)

const (
	maxCommandContexts   = 16
	maxCommandContextVal = 128
	maxDurationSeconds   = int64(315360000) // 10 years
	maxDuration          = time.Duration(maxDurationSeconds) * time.Second
)

// Msg converts a legacy ampersand-colored string to a Component, with optional sprintf formatting.
func Msg(msg string, a ...any) c.Component {
	if len(a) > 0 {
		msg = fmt.Sprintf(msg, a...)
	}
	comp, err := legacyCodec.Unmarshal([]byte(msg))
	if err != nil {
		return &c.Text{Content: msg}
	}
	return comp
}

// MsgPlain converts a pre-formatted string directly to a Component.
func MsgPlain(msg string) c.Component {
	comp, err := legacyCodec.Unmarshal([]byte(msg))
	if err != nil {
		return &c.Text{Content: msg}
	}
	return comp
}

// Msgf formats a legacy ampersand-colored string using fmt.Sprintf and converts it to a Component.
func Msgf(msg string, a ...any) c.Component {
	return Msg(msg, a...)
}

// ClickableCmd creates a text component with a hover tooltip and click event to insert the command into chat.
func ClickableCmd(displayCmd, insertCmd, description string) c.Component {
	cmdComp := MsgPlain(displayCmd)
	hoverText := MsgPlain(fmt.Sprintf("&eClick to insert into chat:\n&b%s\n&7%s", insertCmd, description))

	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.SuggestCommand(insertCmd)
			st.HoverEvent = c.ShowText(hoverText)
		}
	}

	applyStyle(cmdComp)
	for _, child := range cmdComp.Children() {
		applyStyle(child)
	}

	return &c.Text{
		Extra: []c.Component{
			MsgPlain("  "),
			cmdComp,
			MsgPlain("&7 - " + description + "&r"),
		},
	}
}

// ClickableRunCmd creates a text component with a hover tooltip and click event to directly execute the command on click.
func ClickableRunCmd(displayCmd, runCmd, description string) c.Component {
	cmdComp := MsgPlain(displayCmd)
	hoverText := MsgPlain(fmt.Sprintf("&aClick to execute:\n&b%s\n&7%s", runCmd, description))

	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.RunCommand(runCmd)
			st.HoverEvent = c.ShowText(hoverText)
		}
	}

	applyStyle(cmdComp)
	for _, child := range cmdComp.Children() {
		applyStyle(child)
	}

	return &c.Text{
		Extra: []c.Component{
			MsgPlain("  "),
			cmdComp,
			MsgPlain("&7 - " + description + "&r"),
		},
	}
}

// ClickableURL creates a text component with a hover tooltip and click event to open a URL.
func ClickableURL(displayText, targetURL, hoverHint string) c.Component {
	comp := MsgPlain(displayText)
	hover := MsgPlain(fmt.Sprintf("&eClick to open:\n&b%s\n&7%s", compactURLPreview(targetURL), hoverHint))

	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.OpenUrl(targetURL)
			st.HoverEvent = c.ShowText(hover)
		}
	}

	applyStyle(comp)
	for _, child := range comp.Children() {
		applyStyle(child)
	}

	return &c.Text{
		Extra: []c.Component{
			MsgPlain("  "),
			comp,
		},
	}
}

// isCompactURL reports whether a URL is a long or portable #data= link that should
// render as a compact clickable button in player chat rather than wrapping across many lines.
func isCompactURL(targetURL string) bool {
	return strings.Contains(targetURL, "#data=") || len(targetURL) > 120
}

// compactURLPreview truncates very long portable URLs for hover tooltips.
func compactURLPreview(targetURL string) string {
	if len(targetURL) <= 120 {
		return targetURL
	}
	return fmt.Sprintf("%s... (%d chars)", targetURL[:116], len(targetURL))
}

// ClickableURLForAudience builds a clickable link component tailored for either an
// in-game player (compact [Open ...] + [Copy URL] buttons for long portable URLs,
// full clickable URL + [Copy] for short session URLs) or a console sender (full raw URL).
func ClickableURLForAudience(isPlayer bool, buttonLabel, targetURL, hoverHint string) c.Component {
	if !isPlayer {
		return ClickableURL("&a&n"+targetURL+"&r", targetURL, hoverHint)
	}

	compact := isCompactURL(targetURL)
	display := "&a&n" + targetURL + "&r"
	copyLabel := "&7[Copy]&r"
	if compact {
		label := strings.TrimSpace(buttonLabel)
		if label == "" {
			label = "Open Link"
		}
		display = "&a&n[" + label + "]&r"
		copyLabel = "&e[Copy URL]&r"
	}

	openComp := MsgPlain(display)
	openHover := MsgPlain(fmt.Sprintf("&eClick to open:\n&b%s\n&7%s", compactURLPreview(targetURL), hoverHint))
	applyOpen := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.OpenUrl(targetURL)
			st.HoverEvent = c.ShowText(openHover)
		}
	}
	applyOpen(openComp)
	for _, child := range openComp.Children() {
		applyOpen(child)
	}

	copyComp := MsgPlain(copyLabel)
	copyHover := MsgPlain("&7Click to copy the full URL to your clipboard")
	applyCopy := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.CopyToClipboard(targetURL)
			st.HoverEvent = c.ShowText(copyHover)
		}
	}
	applyCopy(copyComp)
	for _, child := range copyComp.Children() {
		applyCopy(child)
	}

	return &c.Text{
		Extra: []c.Component{
			MsgPlain("  "),
			openComp,
			MsgPlain(" "),
			copyComp,
		},
	}
}

// PageButton creates a styled clickable button to jump between help pages.
func PageButton(label, command, hoverText string) c.Component {
	btn := MsgPlain(label)
	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.RunCommand(command)
			st.HoverEvent = c.ShowText(MsgPlain(hoverText))
		}
	}
	applyStyle(btn)
	for _, child := range btn.Children() {
		applyStyle(child)
	}
	return btn
}

// Prefix returns the standard StonyPerms [SP] message prefix.
const Prefix = "&6[SP]&r "

// stripColor removes Minecraft formatting codes (& and §) to calculate visible character width.
func stripColor(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if (s[i] == '&' || s[i] == '§') && i+1 < len(s) {
			i++ // skip the color code
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

// Header formats a centered section header fitting Minecraft's standard chat width (~48-52 chars).
func Header(title string) string {
	visibleLen := len(stripColor(title))
	paddingLen := (48 - visibleLen - 2) / 2
	if paddingLen < 3 {
		paddingLen = 3
	}
	if paddingLen > 8 {
		paddingLen = 8
	}
	bars := strings.Repeat("=", paddingLen)
	return fmt.Sprintf("&b%s &e&l%s &b%s&r", bars, title, bars)
}

// SubHeader formats a subsection line.
func SubHeader(title string) string {
	return fmt.Sprintf("&3> &b&l%s:&r", title)
}

// Separator returns a horizontal divider bar.
func Separator() string {
	return "&8" + strings.Repeat("-", 40) + "&r"
}

// FormatBool returns colored true/false string.
func FormatBool(b bool) string {
	if b {
		return "&atrue&r"
	}
	return "&cfalse&r"
}

// FormatDuration formats a time.Duration into a clean human-readable string like "2d 4h 15m".
func FormatDuration(d time.Duration) string {
	if d <= 0 {
		return "expired"
	}
	d = d.Round(time.Second)
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	minutes := d / time.Minute
	d -= minutes * time.Minute
	seconds := d / time.Second

	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%dm", minutes))
	}
	if seconds > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%ds", seconds))
	}
	return strings.Join(parts, " ")
}

// ParseDuration parses human duration strings like "10s", "5m", "2h", "7d", "30d12h", "1h30m", "1y",
// as well as "permanent" / "perm" (returning 0), enforcing the canonical 10-year (315360000s) cap.
func ParseDuration(input string) (time.Duration, error) {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if input == "permanent" || input == "perm" {
		return 0, nil
	}
	if strings.HasPrefix(input, "-") {
		return 0, fmt.Errorf("duration cannot be negative: %s", input)
	}

	var total time.Duration
	remaining := input
	matchedAny := false
	for remaining != "" {
		m := durationTokenPattern.FindStringSubmatch(remaining)
		if m == nil {
			return 0, fmt.Errorf("invalid duration: %s", input)
		}
		matchedAny = true
		numStr, unit := m[1], m[2]
		remaining = remaining[len(m[0]):]

		var unitDur time.Duration
		switch unit {
		case "y":
			unitDur = 365 * 24 * time.Hour
		case "mo":
			unitDur = 30 * 24 * time.Hour
		case "w":
			unitDur = 7 * 24 * time.Hour
		case "d":
			unitDur = 24 * time.Hour
		case "h":
			unitDur = time.Hour
		case "m":
			unitDur = time.Minute
		case "s":
			unitDur = time.Second
		case "ms":
			unitDur = time.Millisecond
		case "us", "µs":
			unitDur = time.Microsecond
		case "ns":
			unitDur = time.Nanosecond
		default:
			return 0, fmt.Errorf("unknown duration unit %q in %s", unit, input)
		}

		var part time.Duration
		if strings.ContainsRune(numStr, '.') {
			f, err := strconv.ParseFloat(numStr, 64)
			if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
				return 0, fmt.Errorf("invalid duration value %q in %s", numStr, input)
			}
			ns := f * float64(unitDur)
			if ns > float64(maxDuration) {
				return 0, fmt.Errorf("duration %q exceeds maximum of 10 years (%ds)", input, maxDurationSeconds)
			}
			part = time.Duration(math.Round(ns))
		} else {
			n, err := strconv.ParseInt(numStr, 10, 64)
			if err != nil || n < 0 {
				return 0, fmt.Errorf("invalid duration value %q in %s", numStr, input)
			}
			if n > int64(maxDuration/unitDur) {
				return 0, fmt.Errorf("duration %q exceeds maximum of 10 years (%ds)", input, maxDurationSeconds)
			}
			part = time.Duration(n) * unitDur
		}

		if part > maxDuration-total {
			return 0, fmt.Errorf("duration %q exceeds maximum of 10 years (%ds)", input, maxDurationSeconds)
		}
		total += part
	}
	if !matchedAny {
		return 0, fmt.Errorf("invalid duration: %s", input)
	}
	return total, nil
}

// ParseContexts validates key=value context pairs from command arguments.
// Any token that is not a valid key=value pair returns an error so typos never
// silently widen a permission or parent to global scope.
func ParseContexts(args []string) (map[string]string, error) {
	contexts := make(map[string]string)

	for _, arg := range args {
		if !strings.Contains(arg, "=") {
			return nil, fmt.Errorf("invalid context %q: expected key=value", arg)
		}
		parts := strings.SplitN(arg, "=", 2)
		k := strings.ToLower(strings.TrimSpace(parts[0]))
		v := strings.TrimSpace(parts[1])
		if k == "" || v == "" {
			return nil, fmt.Errorf("invalid context %q: expected key=value", arg)
		}
		if !commandContextKey.MatchString(k) {
			return nil, fmt.Errorf("invalid context key %q", k)
		}
		if len(v) > maxCommandContextVal {
			return nil, fmt.Errorf("context %q value exceeds %d bytes", k, maxCommandContextVal)
		}
		for _, r := range v {
			if r < 0x20 || r == 0x7f {
				return nil, fmt.Errorf("context %q contains control characters", k)
			}
		}
		contexts[k] = v
		if len(contexts) > maxCommandContexts {
			return nil, fmt.Errorf("at most %d contexts are allowed", maxCommandContexts)
		}
	}

	return contexts, nil
}

// FormatContexts formats a context map into "[server=lobby, world=hub]".
func FormatContexts(contexts map[string]string) string {
	if len(contexts) == 0 {
		return ""
	}
	keys := make([]string, 0, len(contexts))
	for k := range contexts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%s", k, contexts[k]))
	}
	return "&8[" + strings.Join(pairs, ", ") + "]&r"
}
