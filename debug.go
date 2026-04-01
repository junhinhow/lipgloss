package lipgloss

import (
	"fmt"
	"strings"
)

// Debug returns a human-readable string describing all the properties that
// have been set on a Style. This is useful for debugging style issues.
//
// Example:
//
//	s := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).Padding(1, 2)
//	fmt.Println(lipgloss.Debug(s))
//	// Bold: true
//	// Foreground: 212
//	// PaddingTop: 1
//	// PaddingRight: 2
//	// PaddingBottom: 1
//	// PaddingLeft: 2
func Debug(s Style) string {
	var parts []string

	add := func(name string, value any) {
		parts = append(parts, fmt.Sprintf("  %s: %v", name, value))
	}

	if s.isSet(boldKey) {
		add("Bold", s.getAsBool(boldKey, false))
	}
	if s.isSet(italicKey) {
		add("Italic", s.getAsBool(italicKey, false))
	}
	if s.isSet(underlineKey) {
		add("Underline", s.ul)
	}
	if s.isSet(strikethroughKey) {
		add("Strikethrough", s.getAsBool(strikethroughKey, false))
	}
	if s.isSet(reverseKey) {
		add("Reverse", s.getAsBool(reverseKey, false))
	}
	if s.isSet(blinkKey) {
		add("Blink", s.getAsBool(blinkKey, false))
	}
	if s.isSet(faintKey) {
		add("Faint", s.getAsBool(faintKey, false))
	}
	if s.isSet(foregroundKey) {
		add("Foreground", s.fgColor)
	}
	if s.isSet(backgroundKey) {
		add("Background", s.bgColor)
	}
	if s.isSet(widthKey) {
		add("Width", s.width)
	}
	if s.isSet(heightKey) {
		add("Height", s.height)
	}
	if s.isSet(maxWidthKey) {
		add("MaxWidth", s.maxWidth)
	}
	if s.isSet(maxHeightKey) {
		add("MaxHeight", s.maxHeight)
	}
	if s.isSet(paddingTopKey) {
		add("PaddingTop", s.paddingTop)
	}
	if s.isSet(paddingRightKey) {
		add("PaddingRight", s.paddingRight)
	}
	if s.isSet(paddingBottomKey) {
		add("PaddingBottom", s.paddingBottom)
	}
	if s.isSet(paddingLeftKey) {
		add("PaddingLeft", s.paddingLeft)
	}
	if s.isSet(marginTopKey) {
		add("MarginTop", s.marginTop)
	}
	if s.isSet(marginRightKey) {
		add("MarginRight", s.marginRight)
	}
	if s.isSet(marginBottomKey) {
		add("MarginBottom", s.marginBottom)
	}
	if s.isSet(marginLeftKey) {
		add("MarginLeft", s.marginLeft)
	}
	if s.isSet(borderStyleKey) {
		add("BorderStyle", "(set)")
	}
	if s.isSet(alignHorizontalKey) {
		add("AlignHorizontal", s.alignHorizontal)
	}
	if s.isSet(alignVerticalKey) {
		add("AlignVertical", s.alignVertical)
	}

	if len(parts) == 0 {
		return "Style{} (no properties set)"
	}
	return "Style{\n" + strings.Join(parts, "\n") + "\n}"
}
