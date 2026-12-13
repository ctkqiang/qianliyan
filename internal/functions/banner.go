package functions

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

var mottos = []string{
	"THE ALL-SEEING EYE NEVER BLINKS.",
	"KNOW FIRST. SEE EVERYTHING. REPORT TRUTH.",
	"SENSOR FUSION IS A DISCIPLINE, NOT A FEATURE.",
	"ALL DOMAINS. ONE TERMINAL.",
	"THE PICTURE IS NEVER COMPLETE. KEEP LOOKING.",
	"QUIET HANDS. SHARP EYES.",
}

const bannerArt = ` ██████╗ ██╗  █████╗  ███╗   ██╗ ██╗       ██╗ ██╗   ██╗  █████╗  ███╗   ██╗
██╔═══██╗██║ ██╔══██╗ ████╗  ██║ ██║       ██║ ╚██╗ ██╔╝ ██╔══██╗ ████╗  ██║
██║   ██║██║ ███████║ ██╔██╗ ██║ ██║       ██║  ╚████╔╝  ███████║ ██╔██╗ ██║
██║▄▄ ██║██║ ██╔══██║ ██║╚██╗██║ ██║       ██║   ╚██╔╝   ██╔══██║ ██║╚██╗██║
╚██████╔╝██║ ██║  ██║ ██║ ╚████║ ███████╗  ██║    ██║    ██║  ██║ ██║ ╚████║
 ╚══▀▀═╝ ╚═╝ ╚═╝  ╚═╝ ╚═╝  ╚═══╝ ╚══════╝  ╚═╝    ╚═╝    ╚═╝  ╚═╝ ╚═╝  ╚═══╝`

// PrintBanner is intentionally decorative and therefore only called on an
// interactive stdout. Scripts and pipes get clean data.
func PrintBanner() {
	if utilities.LayoutWidth() >= 80 {
		utilities.Println(utilities.Cyan(strings.ReplaceAll("\n"+bannerArt, "\n", "\n  ")))
	} else {
		utilities.Println(utilities.Cyan("  QIANLIYAN // 千里眼"))
	}

	title := utilities.Bold("QIANLIYAN // 千里眼")
	tag := utilities.Dim(constants.TAGLINE)
	version := utilities.Paint(constants.VersionLabel(), constants.ColorGreen)

	lineWidth := 68
	utilities.Printf("  %s  %s  %s\n", title, version, tag)
	utilities.Printf("  %s\n", utilities.Dim(strings.Repeat("─", lineWidth)))
	utilities.Printf("  %s  %s\n",
		utilities.Dim("PUBLIC OSINT · 11 FUSED LAYERS · TERMINAL-NATIVE"),
		utilities.Dim("© "+constants.DeveloperMetadata.Organisation))

	motto := mottos[rand.Intn(len(mottos))]
	utilities.Printf("  %s\n", utilities.Paint("› "+motto, constants.ColorYellow))
	utilities.Println()
}

// motdForBrief is used in non-interactive command output when a single line of
// identity is still useful without the full banner.
func identityLine() string {
	return fmt.Sprintf("%s // %s %s", constants.CODENAME, constants.DISPLAY, constants.VersionLabel())
}
