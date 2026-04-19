package diff

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	sidebarWidth     = 28
	maxDiffSizeBytes = 2 * 1024 * 1024
)

type DiffViewer struct {
	files        []FileDiff
	fileIndex    int
	scrollY      int
	hunkIndex    int
	width        int
	height       int
	errMsg       string
	oversized    bool
	diffSize     int
	baseRef      string
	worktreePath string
}

func NewDiffViewer(files []FileDiff, baseRef, worktreePath string, diffSize int) *DiffViewer {
	oversized := diffSize > maxDiffSizeBytes
	return &DiffViewer{
		files:        files,
		baseRef:      baseRef,
		worktreePath: worktreePath,
		diffSize:     diffSize,
		oversized:    oversized,
	}
}

func NewDiffViewerError(errMsg string) *DiffViewer {
	return &DiffViewer{errMsg: errMsg}
}

func (v *DiffViewer) SetSize(width, height int) {
	v.width = width
	v.height = height
}

func (v *DiffViewer) HandleKey(key string) {
	if v.errMsg != "" {
		return
	}

	if v.oversized {
		return
	}

	switch key {
	case "j", "down":
		v.scrollY++
	case "k", "up":
		v.scrollY = max(v.scrollY-1, 0)
	case "g":
		v.scrollY = 0
	case "G":
		v.scrollToEnd()
	case "]h":
		v.nextHunk()
	case "[h":
		v.prevHunk()
	case "J":
		v.scrollY += v.visibleLines()
	case "K":
		v.scrollY = max(v.scrollY-v.visibleLines(), 0)
	case "tab":
		v.fileIndex++
		if v.fileIndex >= len(v.files) {
			v.fileIndex = 0
		}
		v.scrollY = 0
		v.hunkIndex = 0
	case "shift+tab":
		v.fileIndex--
		if v.fileIndex < 0 {
			v.fileIndex = len(v.files) - 1
		}
		v.scrollY = 0
		v.hunkIndex = 0
	}
}

func (v *DiffViewer) View(colors UiColors) string {
	if v.errMsg != "" {
		return v.renderError(colors)
	}

	if len(v.files) == 0 {
		return v.renderNoChanges(colors)
	}

	if v.oversized {
		return v.renderOversized(colors)
	}

	sidebar := v.renderSidebar(colors)
	main := v.renderMain(colors)

	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
}

type UiColors struct {
	Base      lipgloss.Color
	Surface   lipgloss.Color
	Overlay   lipgloss.Color
	Text      lipgloss.Color
	Subtext   lipgloss.Color
	Muted     lipgloss.Color
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Success   lipgloss.Color
	Warning   lipgloss.Color
	Error     lipgloss.Color
	Info      lipgloss.Color
}

func (v *DiffViewer) renderError(colors UiColors) string {
	errStyle := lipgloss.NewStyle().
		Foreground(colors.Error).
		Bold(true)

	content := errStyle.Render("⚠ Diff Error") + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Text).Render(v.errMsg) + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Muted).Render("[Esc] Back to board")

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colors.Error).
		Padding(1, 2).
		Width(min(60, v.width-4)).
		Render(content)
}

func (v *DiffViewer) renderNoChanges(colors UiColors) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colors.Success).
		Bold(true)

	content := titleStyle.Render("✓ No Changes") + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Text).Render(
			fmt.Sprintf("No differences found between current state and %s", v.baseRef)) + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Muted).Render("[Esc] Back to board")

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colors.Success).
		Padding(1, 2).
		Width(min(60, v.width-4)).
		Render(content)
}

func (v *DiffViewer) renderOversized(colors UiColors) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colors.Warning).
		Bold(true)

	sizeMB := float64(v.diffSize) / 1024 / 1024
	limitMB := float64(maxDiffSizeBytes) / 1024 / 1024

	content := titleStyle.Render("⚠ Diff Too Large") + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Text).Render(
			fmt.Sprintf("Diff size: %.1f MB (limit: %.0f MB)", sizeMB, limitMB)) + "\n" +
		lipgloss.NewStyle().Foreground(colors.Muted).Render(
			"Rendering is disabled to prevent performance issues.") + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Info).Render(
			fmt.Sprintf("Run manually: git -C %s diff %s", v.worktreePath, v.baseRef)) + "\n\n" +
		lipgloss.NewStyle().Foreground(colors.Muted).Render("[Esc] Back to board")

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colors.Warning).
		Padding(1, 2).
		Width(min(70, v.width-4)).
		Render(content)
}

func (v *DiffViewer) renderSidebar(colors UiColors) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colors.Primary).
		Bold(true)

	selectedStyle := lipgloss.NewStyle().
		Foreground(colors.Base).
		Background(colors.Primary).
		Padding(0, 1).
		Width(sidebarWidth - 2)

	normalStyle := lipgloss.NewStyle().
		Foreground(colors.Text).
		Padding(0, 1).
		Width(sidebarWidth - 2)

	addStyle := lipgloss.NewStyle().Foreground(colors.Success)
	delStyle := lipgloss.NewStyle().Foreground(colors.Error)

	var lines []string
	lines = append(lines, titleStyle.Render("Files Changed"))
	lines = append(lines, "")

	maxVisible := v.height - 4
	if maxVisible < 1 {
		maxVisible = 1
	}

	startIdx := 0
	if v.fileIndex >= maxVisible {
		startIdx = v.fileIndex - maxVisible + 1
	}
	endIdx := min(startIdx+maxVisible, len(v.files))

	if startIdx > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(colors.Muted).
			Width(sidebarWidth).Align(lipgloss.Center).
			Render(fmt.Sprintf("▲ %d more", startIdx)))
	}

	for i := startIdx; i < endIdx; i++ {
		f := v.files[i]
		name := f.Path
		if len(name) > sidebarWidth-10 {
			parts := strings.Split(name, "/")
			if len(parts) > 1 {
				name = strings.Join(parts[:1], "/") + "/…/" + parts[len(parts)-1]
			}
			if len(name) > sidebarWidth-10 {
				name = "…" + name[len(name)-(sidebarWidth-12):]
			}
		}

		counts := addStyle.Render(fmt.Sprintf("+%d", f.AddCount)) + " " + delStyle.Render(fmt.Sprintf("-%d", f.DelCount))
		label := fmt.Sprintf("%s  %s", name, counts)

		if i == v.fileIndex {
			lines = append(lines, selectedStyle.Render(label))
		} else {
			lines = append(lines, normalStyle.Render(label))
		}
	}

	if endIdx < len(v.files) {
		remaining := len(v.files) - endIdx
		lines = append(lines, lipgloss.NewStyle().Foreground(colors.Muted).
			Width(sidebarWidth).Align(lipgloss.Center).
			Render(fmt.Sprintf("▼ %d more", remaining)))
	}

	content := strings.Join(lines, "\n")

	return lipgloss.NewStyle().
		Width(sidebarWidth).
		Height(v.height).
		BorderRight(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colors.Surface).
		PaddingTop(1).
		PaddingRight(1).
		Render(content)
}

func (v *DiffViewer) renderMain(colors UiColors) string {
	if v.fileIndex >= len(v.files) {
		return ""
	}

	f := v.files[v.fileIndex]
	mainWidth := v.width - sidebarWidth - 3
	if mainWidth < 20 {
		mainWidth = 20
	}

	headerStyle := lipgloss.NewStyle().
		Foreground(colors.Info).
		Bold(true)

	addStyle := lipgloss.NewStyle().Foreground(colors.Success)
	delStyle := lipgloss.NewStyle().Foreground(colors.Error)
	hunkHeaderStyle := lipgloss.NewStyle().Foreground(colors.Info)
	lineNumStyle := lipgloss.NewStyle().Foreground(colors.Muted)

	var allLines []string

	allLines = append(allLines, headerStyle.Render(f.Path))

	if f.IsBinary {
		allLines = append(allLines, lipgloss.NewStyle().Foreground(colors.Muted).Render("  Binary file changed"))
	} else {
		for hi, hunk := range f.Hunks {
			allLines = append(allLines, hunkHeaderStyle.Render("  "+hunk.Header))

			for _, dl := range hunk.Lines {
				oldNum := fmt.Sprintf("%4d", dl.OldLine)
				newNum := fmt.Sprintf("%4d", dl.NewLine)
				lineNums := lineNumStyle.Render(oldNum + " " + newNum + " │")

				switch dl.Type {
				case LineAdd:
					content := addStyle.Render("+" + dl.Content)
					allLines = append(allLines, lineNums+" "+content)
				case LineDel:
					content := delStyle.Render("-" + dl.Content)
					allLines = append(allLines, lineNums+" "+content)
				case LineContext:
					allLines = append(allLines, lineNums+"  "+dl.Content)
				}
			}

			if hi < len(f.Hunks)-1 {
				allLines = append(allLines, "")
			}
		}
	}

	if v.scrollY > len(allLines) {
		v.scrollY = len(allLines)
	}

	totalLines := len(allLines)
	visible := v.height - 2
	if visible < 1 {
		visible = 1
	}

	if v.scrollY+visible > totalLines {
		if totalLines > visible {
			v.scrollY = totalLines - visible
		} else {
			v.scrollY = 0
		}
	}

	endIdx := min(v.scrollY+visible, totalLines)
	var visibleLines []string
	if v.scrollY < totalLines {
		visibleLines = allLines[v.scrollY:endIdx]
	}

	content := strings.Join(visibleLines, "\n")

	footer := v.renderFooter(colors, mainWidth, totalLines)

	return lipgloss.NewStyle().
		Width(mainWidth).
		Height(v.height).
		PaddingTop(1).
		PaddingLeft(1).
		Render(content + "\n" + footer)
}

func (v *DiffViewer) renderFooter(colors UiColors, width, totalLines int) string {
	hintStyle := lipgloss.NewStyle().Foreground(colors.Info)
	dimStyle := lipgloss.NewStyle().Foreground(colors.Muted)

	var nav string
	if v.fileIndex < len(v.files) {
		f := v.files[v.fileIndex]
		nav = fmt.Sprintf("%s (%d/%d)  ", f.Path, v.fileIndex+1, len(v.files))
	}

	scrollInfo := fmt.Sprintf("Ln %d/%d  ", v.scrollY+1, totalLines)

	hints := hintStyle.Render("j/k") + dimStyle.Render(" scroll  ") +
		hintStyle.Render("]h/[h") + dimStyle.Render(" hunks  ") +
		hintStyle.Render("Tab") + dimStyle.Render(" files  ") +
		hintStyle.Render("Esc") + dimStyle.Render(" back") +
		dimStyle.Render("  ") +
		dimStyle.Render("a (approve) r (reject) i (iterate) — coming soon")

	left := nav + scrollInfo
	spacing := width - len(left) - len(hints)
	if spacing < 0 {
		spacing = 0
	}

	return left + strings.Repeat(" ", spacing) + hints
}

func (v *DiffViewer) visibleLines() int {
	visible := v.height - 2
	if visible < 1 {
		visible = 1
	}
	return visible
}

func (v *DiffViewer) scrollToEnd() {
	if v.files == nil || v.fileIndex >= len(v.files) {
		return
	}

	total := v.countLines()
	visible := v.visibleLines()
	if total > visible {
		v.scrollY = total - visible
	} else {
		v.scrollY = 0
	}
}

func (v *DiffViewer) countLines() int {
	if v.fileIndex >= len(v.files) {
		return 0
	}

	f := v.files[v.fileIndex]
	count := 1
	if f.IsBinary {
		return count + 1
	}
	for _, hunk := range f.Hunks {
		count++ // hunk header
		count += len(hunk.Lines)
		count++ // blank between hunks
	}
	return count
}

func (v *DiffViewer) nextHunk() {
	if v.fileIndex >= len(v.files) {
		return
	}

	v.hunkIndex++
	if v.hunkIndex >= len(v.files[v.fileIndex].Hunks) {
		v.hunkIndex = len(v.files[v.fileIndex].Hunks) - 1
	}

	v.scrollToHunk()
}

func (v *DiffViewer) prevHunk() {
	v.hunkIndex--
	if v.hunkIndex < 0 {
		v.hunkIndex = 0
	}

	v.scrollToHunk()
}

func (v *DiffViewer) scrollToHunk() {
	if v.fileIndex >= len(v.files) {
		return
	}

	f := v.files[v.fileIndex]
	if v.hunkIndex >= len(f.Hunks) {
		return
	}

	lineOffset := 1 // file path header
	for i := 0; i < v.hunkIndex; i++ {
		lineOffset++ // hunk header
		lineOffset += len(f.Hunks[i].Lines)
		lineOffset++ // blank
	}

	visible := v.visibleLines()
	if lineOffset < v.scrollY || lineOffset >= v.scrollY+visible {
		v.scrollY = lineOffset
	}
}
