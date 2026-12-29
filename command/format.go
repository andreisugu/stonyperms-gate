package command

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.minekube.com/common/minecraft/color"
	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/common/minecraft/component/codec/legacy"
	"go.minekube.com/gate/pkg/command"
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

// LiteralCmd renders text as a literal Component without interpreting legacy
// color codes, so example commands containing sequences like "&a[VIP] " keep
// showing the literal characters to the user instead of colored output.
func LiteralCmd(content string, clr color.Color) c.Component {
	return &c.Text{Content: content, S: c.Style{Color: clr}}
}

// ClickableCmd creates a text component with a hover tooltip and click event to insert the command into chat.
func ClickableCmd(displayCmd, insertCmd, description string) c.Component {
	return ClickableCmdComponent(MsgPlain(displayCmd), insertCmd, description)
}

// ClickableCmdComponent is ClickableCmd for a pre-built display component.
// The command text is never passed through the legacy codec, so example
// commands containing literal "&" sequences (like "&a[VIP] ") are preserved
// verbatim in both the rendered line and the hover tooltip.
func ClickableCmdComponent(displayComp c.Component, insertCmd, description string) c.Component {
	hoverText := &c.Text{Extra: []c.Component{
		MsgPlain("&eClick to insert into chat:\n&b"),
		LiteralCmd(insertCmd, color.Aqua),
		MsgPlain("&r\n&7"),
		LiteralCmd(description, color.Gray),
		MsgPlain("&r"),
	}}

	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.SuggestCommand(insertCmd)
			st.HoverEvent = c.ShowText(hoverText)
		}
	}

	applyStyle(displayComp)
	for _, child := range displayComp.Children() {
		applyStyle(child)
	}

	return &c.Text{
		Extra: []c.Component{
			MsgPlain("  "),
			displayComp,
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
	return ClickableURLWithPrefixForAudience(isPlayer, "", buttonLabel, targetURL, hoverHint)
}

// ClickableURLWithPrefixForAudience renders an optional inline prefix followed by
// a clickable URL (or compact button + [Copy URL] for portable #data= URLs) on
// one chat line for players, or "<plainPrefix> <url>" for console senders.
func ClickableURLWithPrefixForAudience(isPlayer bool, prefix, buttonLabel, targetURL, hoverHint string) c.Component {
	if !isPlayer {
		if strings.TrimSpace(prefix) == "" {
			return ClickableURL("&b&n"+targetURL+"&r", targetURL, hoverHint)
		}
		return MsgPlain(strings.TrimSpace(stripColor(prefix)) + " " + targetURL)
	}

	compact := isCompactURL(targetURL)
	display := "&b&n" + targetURL + "&r"
	copyLabel := "&7[Copy]&r"
	if compact {
		label := strings.TrimSpace(buttonLabel)
		if label == "" {
			label = "Open Link"
		}
		display = "&b&n[" + label + "]&r"
		copyLabel = "&e[Copy URL]&r"
	}

	openComp := MsgPlain(display)
	openHover := MsgPlain(fmt.Sprintf("&e%s\n&8%s", hoverHint, compactURLPreview(targetURL)))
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

	lead := MsgPlain("  ")
	if strings.TrimSpace(prefix) != "" {
		lead = MsgPlain(prefix + " ")
	}
	return &c.Text{
		Extra: []c.Component{
			lead,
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

// ChatButton describes one clickable button in an interactive chat row such as
// a topic strip, pagination footer, or error help chip. When Command is blank
// the button renders as disabled; when Active is set it renders as the current
// (non-clickable) selection.
type ChatButton struct {
	Label      string
	Command    string
	Hover      string
	RunOnClick bool
	Active     bool
}

// CommandExample is a concrete runnable example command paired with a short
// description, used by help topic pages and inline error hints.
type CommandExample struct {
	Command     string
	Description string
}

// plainCommandLine renders a command entry for console senders: indented plain
// text with no clickable brackets of any kind.
func plainCommandLine(displayCmd, description string) c.Component {
	if strings.TrimSpace(description) == "" {
		return MsgPlain("  " + displayCmd)
	}
	return MsgPlain("  " + displayCmd + " &7- " + description + "&r")
}

// ClickableCmdForAudience renders a SuggestCommand example line for in-game
// players and clean bracket-free plain text for console senders.
func ClickableCmdForAudience(isPlayer bool, displayCmd, insertCmd, description string) c.Component {
	if !isPlayer {
		return plainCommandLine(displayCmd, description)
	}
	return ClickableCmd(displayCmd, insertCmd, description)
}

// ClickableRunCmdForAudience renders a RunCommand line for in-game players and
// clean bracket-free plain text for console senders.
func ClickableRunCmdForAudience(isPlayer bool, displayCmd, runCmd, description string) c.Component {
	if !isPlayer {
		return plainCommandLine(displayCmd, description)
	}
	return ClickableRunCmd(displayCmd, runCmd, description)
}

// chatButtonComponent renders a single button of a ButtonRowForAudience row.
func chatButtonComponent(btn ChatButton) c.Component {
	if btn.Active {
		return MsgPlain("&e&l[" + btn.Label + "]&r")
	}
	if strings.TrimSpace(btn.Command) == "" {
		return MsgPlain("&8[" + btn.Label + "]&r")
	}
	if btn.RunOnClick {
		return PageButton("&b["+btn.Label+"]&r", btn.Command, btn.Hover)
	}

	comp := MsgPlain("&b[" + btn.Label + "]&r")
	applyStyle := func(target c.Component) {
		if st := target.Style(); st != nil {
			st.ClickEvent = c.SuggestCommand(btn.Command)
			if strings.TrimSpace(btn.Hover) != "" {
				st.HoverEvent = c.ShowText(MsgPlain(btn.Hover))
			}
		}
	}
	applyStyle(comp)
	for _, child := range comp.Children() {
		applyStyle(child)
	}
	return comp
}

// ButtonRowForAudience renders an inline row of buttons for in-game players and
// falls back to clean consoleFallback plain text (never bracket spam) for
// console senders. When consoleFallback is blank the prefix is emitted instead.
func ButtonRowForAudience(isPlayer bool, prefix string, buttons []ChatButton, consoleFallback string) c.Component {
	if !isPlayer {
		if strings.TrimSpace(consoleFallback) != "" {
			return MsgPlain(consoleFallback)
		}
		if strings.TrimSpace(prefix) != "" {
			return MsgPlain(prefix)
		}
		return MsgPlain("")
	}

	extra := make([]c.Component, 0, len(buttons)+1)
	if strings.TrimSpace(prefix) != "" {
		extra = append(extra, MsgPlain(prefix))
	}
	for i, btn := range buttons {
		if i > 0 {
			extra = append(extra, MsgPlain(" "))
		}
		extra = append(extra, chatButtonComponent(btn))
	}
	return &c.Text{Extra: extra}
}

// paginationPageWindow returns the page numbers to render in a pagination
// footer. When more than 7 pages exist it returns a compact window
// (1, ..., page-1, page, page+1, ..., totalPages); otherwise every page.
func paginationPageWindow(currentPage, totalPages int) []int {
	if totalPages <= 7 {
		pages := make([]int, 0, totalPages)
		for p := 1; p <= totalPages; p++ {
			pages = append(pages, p)
		}
		return pages
	}
	wanted := map[int]bool{
		1:               true,
		totalPages:      true,
		currentPage - 1: true,
		currentPage:     true,
		currentPage + 1: true,
	}
	pages := make([]int, 0, 7)
	for p := 1; p <= totalPages; p++ {
		if wanted[p] {
			pages = append(pages, p)
		}
	}
	return pages
}

// PaginationForAudience renders a single inline pagination bar
// ([◀ Prev] [1] [2] ... [Next ▶], windowed when totalPages > 7) for in-game
// players. Console senders receive one clean plain hint line with zero
// bracketed buttons.
func PaginationForAudience(isPlayer bool, baseCmd string, currentPage, totalPages int) c.Component {
	if totalPages < 1 {
		totalPages = 1
	}
	if currentPage < 1 {
		currentPage = 1
	}
	if currentPage > totalPages {
		currentPage = totalPages
	}

	if !isPlayer {
		if totalPages <= 1 {
			return MsgPlain("")
		}
		hint := fmt.Sprintf("Page %d/%d", currentPage, totalPages)
		if currentPage < totalPages {
			hint += fmt.Sprintf(" - run %s %d for more.", baseCmd, currentPage+1)
		}
		return MsgPlain("&7" + hint + "&r")
	}

	extra := make([]c.Component, 0, totalPages*2+6)
	if currentPage > 1 {
		extra = append(extra,
			PageButton("&b[◀ Prev]&r", fmt.Sprintf("%s %d", baseCmd, currentPage-1), fmt.Sprintf("&eClick to go to page %d", currentPage-1)),
			MsgPlain(" "))
	} else {
		extra = append(extra, MsgPlain("&8[◀ Prev]&r "))
	}

	pages := paginationPageWindow(currentPage, totalPages)
	prev := 0
	for _, p := range pages {
		// Separator spaces live outside the clickable button components so no
		// clickable space or double space renders before the next button.
		if prev > 0 {
			extra = append(extra, MsgPlain(" "))
			if p-prev > 1 {
				extra = append(extra, MsgPlain("&8...&r"), MsgPlain(" "))
			}
		}
		if p == currentPage {
			extra = append(extra, MsgPlain(fmt.Sprintf("&e&l[%d]&r", p)))
		} else {
			extra = append(extra, PageButton(fmt.Sprintf("&b[%d]&r", p), fmt.Sprintf("%s %d", baseCmd, p), fmt.Sprintf("&eClick to open page %d", p)))
		}
		prev = p
	}

	if currentPage < totalPages {
		extra = append(extra,
			MsgPlain(" "),
			PageButton("&b[Next ▶]&r", fmt.Sprintf("%s %d", baseCmd, currentPage+1), fmt.Sprintf("&eClick to go to page %d", currentPage+1)))
	} else {
		extra = append(extra, MsgPlain(" &8[Next ▶]&r"))
	}

	return &c.Text{Extra: extra}
}

// SendErrorWithHint emits the primary error line first, then audience-aware
// recovery hints: in-game players receive clickable SuggestCommand example
// lines plus a [Help: <topic>] chip, while console senders receive clean
// "Try:" / "See:" plain text lines with zero bracketed buttons.
func SendErrorWithHint(src command.Source, errMsg, helpTopic string, examples []CommandExample) error {
	if err := src.SendMessage(Msg(Prefix + "&c" + errMsg + "&r")); err != nil {
		return err
	}

	if isPlayerSource(src) {
		for _, ex := range examples {
			// Keep the example command literal: example.Command may contain
			// typed color codes like "&a[VIP] " that must not be decoded.
			hoverText := &c.Text{Extra: []c.Component{
				MsgPlain("&eClick to insert into chat:\n&b"),
				LiteralCmd(ex.Command, color.Aqua),
				MsgPlain("&r\n&7"),
				LiteralCmd(ex.Description, color.Gray),
				MsgPlain("&r"),
			}}
			cmdComp := LiteralCmd(ex.Command, color.Aqua)
			cmdComp.Style().ClickEvent = c.SuggestCommand(ex.Command)
			cmdComp.Style().HoverEvent = c.ShowText(hoverText)
			if err := src.SendMessage(&c.Text{Extra: []c.Component{
				MsgPlain("  &7Try:&r "),
				cmdComp,
			}}); err != nil {
				return err
			}
		}
		if strings.TrimSpace(helpTopic) != "" {
			return src.SendMessage(ButtonRowForAudience(true, "", []ChatButton{{
				Label:      "Help: " + helpTopic,
				Command:    "/spg help " + helpTopic,
				Hover:      "&eClick to open the &b" + helpTopic + "&e help topic",
				RunOnClick: true,
			}}, ""))
		}
		return nil
	}

	for _, ex := range examples {
		// Keep the example command literal: example.Command may contain
		// typed color codes like "&a[VIP] " that must not be decoded.
		if err := src.SendMessage(&c.Text{Extra: []c.Component{
			MsgPlain("&7  Try: "),
			LiteralCmd(ex.Command, color.Aqua),
		}}); err != nil {
			return err
		}
	}
	if strings.TrimSpace(helpTopic) != "" {
		return src.SendMessage(MsgPlain(fmt.Sprintf("&7  See: &b/spg help %s&r", helpTopic)))
	}
	return nil
}
