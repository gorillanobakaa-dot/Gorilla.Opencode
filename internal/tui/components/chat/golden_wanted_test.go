package chat

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

// Plan row B3.2: the layout in the owner's wanted pictures (wanted/10.png to
// 14.png), checked on the text with its ANSI colour codes at 80, 120 and 160
// columns.

const wantedAnswerMD = "## 🎨 Rolurile în clan\n\n" +
	"- 🟢 Kibo (Silverback) — decide traseul zilnic, aplanează conflictele.\n" +
	"- 🔵 Zuri (Matriarhă) — cunoaște cele mai bune locuri cu fructe sălbatice.\n\n" +
	"## ✅ Lista de verificare\n\n" +
	"- ✅ Micul dejun în pădurea de bambus — 15 kg de lăstari\n" +
	"- ☐ Paza de noapte — începe imediat ce se lasă întunericul.\n\n" +
	"## 📊 Membrii clanului\n\n" +
	"| Nume | Rol | Vârstă | Greutate | Activitate preferată |\n" +
	"| --- | --- | ---: | ---: | --- |\n" +
	"| Kibo | Lider (*Silverback*) | 18 ani | 190 kg | Supraveghere și bătut în piept |\n" +
	"| Zuri | Ghid de hrană | 14 ani | 92 kg | Cules fructe de pădure |\n\n" +
	"> Notă de final: Când ploaia caldă de seară începe să cadă, clanul este deja la adăpost. Kibo mai aruncă o ultimă privire spre vale.\n"

// Columns are padded to share the window (wanted/10.png), so a row has spaces
// before its cell separator.
var (
	reKiboRow = regexp.MustCompile(`Kibo\s+\| Lider`)
	reZuriRow = regexp.MustCompile(`Zuri\s+\| Ghid`)
	reFooter  = regexp.MustCompile(`^\s*\(\d+s\)\s*$`)
)

var reBoldSGR = regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?1(?:;[0-9;]*)?m`)

func TestWantedPicturesGoldenAt80_120_160(t *testing.T) {
	setupCompactTest(t)
	origProfile := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(origProfile) })
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	const at int64 = 1785228300

	probe := lipgloss.NewStyle().Foreground(theme.CurrentTheme().Secondary()).Render("x")
	userSGR := probe[:strings.Index(probe, "x")]

	for _, width := range []int{80, 120, 160} {
		msgs := []message.Message{
			userMsgID("u1", "First question", at),
			finishedAssistant("a1", wantedAnswerMD, at+1),
			userMsgID("u2", "Second question", at+2),
		}
		raw := renderConversationViaPrinter(t, width, msgs)
		plain := ansi.Strip(raw)
		lines := strings.Split(plain, "\n")
		rawLines := strings.Split(raw, "\n")

		// Nothing the layout draws is bold (system lines, headings, table header).
		if reBoldSGR.MatchString(raw) {
			t.Errorf("width %d: bold escape found in output: %q", width, raw)
		}

		// Tables are as wide as the window (wanted/10.png), header and rows alike.
		tableRows := 0
		for _, l := range lines {
			if strings.Contains(l, "Nume") && strings.Contains(l, "Rol") ||
				reKiboRow.MatchString(l) || reZuriRow.MatchString(l) {
				tableRows++
				if w := lipgloss.Width(l); w != width {
					t.Errorf("width %d: table line is %d wide, want the full window: %q", width, w, l)
				}
			}
		}
		if tableRows != 3 {
			t.Errorf("width %d: found %d table lines, want 3:\n%s", width, tableRows, plain)
		}

		// Colored bullets and check marks keep their text in one column.
		checkCol, boxCol := -1, -1
		for _, l := range lines {
			if i := strings.Index(l, "Micul"); i >= 0 {
				checkCol = lipgloss.Width(l[:i])
			}
			if i := strings.Index(l, "Paza"); i >= 0 {
				boxCol = lipgloss.Width(l[:i])
			}
			if strings.Contains(l, "Kibo (Silverback)") && !strings.Contains(l, "🟢") {
				t.Errorf("width %d: colored bullet lost: %q", width, l)
			}
		}
		if checkCol < 0 || checkCol != boxCol {
			t.Errorf("width %d: check mark text column %d != box text column %d", width, checkCol, boxCol)
		}

		// Quote: a thin bar on every line of the quote, wrapped or not.
		inQuote, quoteLines := false, 0
		for _, l := range lines {
			if strings.Contains(l, "Notă de final") {
				inQuote = true
			}
			if inQuote && strings.TrimSpace(l) != "" && !strings.HasPrefix(l, "-") && !strings.HasPrefix(l, ">") && !reFooter.MatchString(l) {
				quoteLines++
				if !strings.HasPrefix(strings.TrimLeft(l, " "), "| ") {
					t.Errorf("width %d: quote line without bar: %q\nfull picture:\n%s", width, l, plain)
				}
			}
		}
		if quoteLines == 0 {
			t.Errorf("width %d: quote not found", width)
		}

		// The user's text is in the user color, and the rule above the second
		// question is a thin line of at most 60 columns with a blank line above it.
		for i, l := range lines {
			if strings.HasPrefix(l, "> ") && !strings.Contains(rawLines[i], userSGR) {
				t.Errorf("width %d: user line not in the user color: %q", width, rawLines[i])
			}
			if strings.HasPrefix(l, "> Second question") && i >= 2 {
				rule := lines[i-1]
				if strings.Trim(rule, "-") != "" || len(rule) < 10 || len(rule) > 60 {
					t.Errorf("width %d: separator above the question is %q", width, rule)
				}
				if strings.TrimSpace(lines[i-2]) != "" {
					t.Errorf("width %d: no blank line above the separator", width)
				}
			}
		}
	}
}
